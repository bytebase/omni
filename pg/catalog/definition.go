package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"io"
	"maps"
	"regexp"
	"slices"
	"strings"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/ast"
	nodes "github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/parser"
	"google.golang.org/protobuf/proto"
)

const (
	header = `
SET statement_timeout = 0;
SET lock_timeout = 0;
SET idle_in_transaction_session_timeout = 0;
SET client_encoding = 'UTF8';
SET standard_conforming_strings = on;
SELECT pg_catalog.set_config('search_path', '', false);
SET check_function_bodies = false;
SET xmloption = content;
SET client_min_messages = warning;
SET row_security = off;

`

	setDefaultTableSpace = "SET default_tablespace = '';\n\n"
)

// DefinitionOptions selects the form DatabaseDefinition renders.
type DefinitionOptions struct {
	// PrintHeader prefixes the restore script with pg_dump's session settings
	// and sets the default tablespace before the first table.
	PrintHeader bool
	// SDLFormat renders the declarative form instead of the restore script.
	// It ignores PrintHeader.
	SDLFormat bool
}

// DatabaseDefinition renders a synced database snapshot as a pg_dump-style
// restore script, or with opts.SDLFormat as SDL.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata, opts DefinitionOptions) (string, error) {
	if len(metadata.Schemas) == 0 && len(metadata.ForeignDataWrappers) == 0 && len(metadata.ForeignServers) == 0 {
		return "", nil
	}

	var buf strings.Builder

	if opts.SDLFormat {
		return databaseSDL(metadata)
	}

	if opts.PrintHeader {
		if _, err := buf.WriteString(header); err != nil {
			return "", err
		}
	}

	// Construct schemas.
	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}
		if err := writeSchema(&buf, schema); err != nil {
			return "", err
		}
		if err := writeSchemaOwnerAndComment(&buf, schema); err != nil {
			return "", err
		}
	}

	// Construct extensions.
	for _, extension := range metadata.Extensions {
		if err := writeExtension(&buf, extension); err != nil {
			return "", err
		}
	}

	// Construct user-defined collations, before the columns that sort with
	// them.
	for _, schema := range metadata.Schemas {
		for _, collation := range schema.Collations {
			if collation.SkipDump {
				continue
			}
			if err := writeCollation(&buf, schema.Name, collation); err != nil {
				return "", err
			}
		}
	}

	// Construct enums, composite types and range types, each after the types it
	// is declared over.
	var deferredDomains strings.Builder
	types, rowTypeDomains := splitRowTypeDomains(collectTypes(metadata.Schemas), metadata.Schemas)
	late := lateTypeNames(metadata.Schemas, rowTypeDomains)
	if err := writeTypesSection(&buf, types, &deferredDomains, late); err != nil {
		return "", err
	}

	// Build the graph for topological sort.
	graph := newDefinitionGraph()
	functionMap := make(map[string]*metadatapb.FunctionMetadata)
	tableMap := make(map[string]*metadatapb.TableMetadata)
	viewMap := make(map[string]*metadatapb.ViewMetadata)
	materializedViewMap := make(map[string]*metadatapb.MaterializedViewMetadata)
	foreignTableMap := make(map[string]*metadatapb.ExternalTableMetadata)
	foreignDataWrapperMap := make(map[string]*metadatapb.ForeignDataWrapperMetadata)
	foreignServerMap := make(map[string]*metadatapb.ForeignServerMetadata)
	externalTables := collectExternalTables(metadata.Schemas)
	foreignPartitions := collectForeignPartitionIDs(metadata.Schemas, externalTables)
	partitionParents := collectPartitionParents(metadata.Schemas)

	// Construct functions.
	functionIDsByName := make(map[string][]string)
	for _, schema := range metadata.Schemas {
		for _, function := range schema.Functions {
			if function.SkipDump {
				continue
			}
			funcID := getObjectID(schema.Name, metadataFuncIdentity(function))
			functionMap[funcID] = function
			qualified := schema.Name + "." + function.Name
			functionIDsByName[qualified] = append(functionIDsByName[qualified], funcID)
			functionIDsByName[function.Name] = append(functionIDsByName[function.Name], funcID)
			graph.AddNode(funcID)
			for _, dependency := range function.DependencyTables {
				dependencyID := getObjectID(dependency.Schema, dependency.Table)
				if parentID, ok := partitionParents[dependencyID]; ok {
					dependencyID = parentID
				}
				graph.AddEdge(dependencyID, funcID)
			}
		}
	}

	// A wrapper the database declares itself follows the functions its handler
	// and validator name; an extension-provided wrapper is already written.
	wrapperIDsByName := make(map[string]string)
	for _, wrapper := range metadata.ForeignDataWrappers {
		wrapperID := getObjectID("\x00fdw", wrapper.Name)
		foreignDataWrapperMap[wrapperID] = wrapper
		wrapperIDsByName[wrapper.Name] = wrapperID
		graph.AddNode(wrapperID)
		addFunctionNameEdges(graph, functionMap, functionIDsByName, wrapper.Handler, nil, wrapperID)
		addFunctionNameEdges(graph, functionMap, functionIDsByName, wrapper.Validator, []string{"text[]", "oid"}, wrapperID)
	}
	serverIDsByName := make(map[string]string)
	for _, server := range metadata.ForeignServers {
		serverID := getObjectID("\x00server", server.Name)
		foreignServerMap[serverID] = server
		serverIDsByName[server.Name] = serverID
		graph.AddNode(serverID)
		if wrapperID := wrapperIDsByName[server.Fdw]; wrapperID != "" {
			graph.AddEdge(wrapperID, serverID)
		}
	}

	// Create non-identity sequences before tables to prevent errors when tables reference
	// sequences owned by other tables. Identity sequences are created via writeColumnIdentityGeneration.
	// Build identity column map once for O(m*c) instead of O(s*m*c) when checking each sequence.
	identityColumnMap := buildIdentityColumnMap(metadata)

	sequenceOwnershipMap := make(map[string][]*metadatapb.SequenceMetadata)
	for _, schema := range metadata.Schemas {
		for _, sequence := range schema.Sequences {
			if sequence.SkipDump {
				continue
			}
			// Check if this sequence belongs to an identity column using the prebuilt map
			isIdentity := false
			if sequence.OwnerTable != "" && sequence.OwnerColumn != "" {
				key := schema.Name + "." + sequence.OwnerTable + "." + sequence.OwnerColumn
				isIdentity = identityColumnMap[key]
			}

			if isIdentity {
				tableID := getObjectID(schema.Name, sequence.OwnerTable)
				sequenceOwnershipMap[tableID] = append(sequenceOwnershipMap[tableID], sequence)
				continue
			}
			if err := writeCreateSequence(&buf, schema.Name, sequence); err != nil {
				return "", err
			}
			if sequence.OwnerTable != "" && sequence.OwnerColumn != "" {
				tableID := getObjectID(schema.Name, sequence.OwnerTable)
				sequenceOwnershipMap[tableID] = append(sequenceOwnershipMap[tableID], sequence)
			}
		}
	}

	if opts.PrintHeader {
		if _, err := buf.WriteString(setDefaultTableSpace); err != nil {
			return "", err
		}
	}

	// Construct tables, views and materialized views.
	for _, schema := range metadata.Schemas {
		for _, table := range schema.Tables {
			if table.SkipDump {
				continue
			}
			tableID := getObjectID(schema.Name, table.Name)
			tableMap[tableID] = table
			graph.AddNode(tableID)
			for _, parent := range table.Inherits {
				graph.AddEdge(getObjectID(parent.Schema, parent.Table), tableID)
			}
			addColumnFunctionEdges(graph, functionMap, functionIDsByName, schema.Name, table)
			addForeignPartitionEdges(graph, functionMap, functionIDsByName, schema.Name, table, externalTables, serverIDsByName)
		}

		for _, externalTable := range schema.ExternalTables {
			if externalTable.SkipDump {
				continue
			}
			externalTableID := getObjectID(schema.Name, externalTable.Name)
			if foreignPartitions[externalTableID] {
				// A foreign partition is created with its parent, so it is not a
				// node of its own.
				continue
			}
			foreignTableMap[externalTableID] = externalTable
			graph.AddNode(externalTableID)
			addColumnFunctionEdges(graph, functionMap, functionIDsByName, schema.Name, &metadatapb.TableMetadata{
				Name:    externalTable.Name,
				Columns: externalTable.Columns,
			})
			addCheckFunctionEdges(graph, functionMap, functionIDsByName, schema.Name, externalTable.Name, externalTable.CheckConstraints)
			if serverID := serverIDsByName[externalTable.ExternalServerName]; serverID != "" {
				graph.AddEdge(serverID, externalTableID)
			}
		}

		for _, view := range schema.Views {
			if view.SkipDump {
				continue
			}
			viewID := getObjectID(schema.Name, view.Name)
			viewMap[viewID] = view
			graph.AddNode(viewID)
			for _, dependency := range view.DependencyColumns {
				dependencyID := getObjectID(dependency.Schema, dependency.Table)
				if parentID, ok := partitionParents[dependencyID]; ok {
					dependencyID = parentID
				}
				graph.AddEdge(dependencyID, viewID)
			}
		}

		for _, view := range schema.MaterializedViews {
			if view.SkipDump {
				continue
			}
			viewID := getObjectID(schema.Name, view.Name)
			materializedViewMap[viewID] = view
			graph.AddNode(viewID)
			for _, dependency := range view.DependencyColumns {
				dependencyID := getObjectID(dependency.Schema, dependency.Table)
				if parentID, ok := partitionParents[dependencyID]; ok {
					dependencyID = parentID
				}
				graph.AddEdge(dependencyID, viewID)
			}
		}
	}

	relationIDs := make(map[string]bool)
	for id := range tableMap {
		relationIDs[id] = true
	}
	for id := range foreignTableMap {
		relationIDs[id] = true
	}
	for id := range viewMap {
		relationIDs[id] = true
	}
	for id := range materializedViewMap {
		relationIDs[id] = true
	}
	// A domain over a row type, and a type over such a domain, follows what
	// it is declared over and precedes the relations that use it, as a row
	// type would.
	for id := range rowTypeDomains {
		relationIDs[id] = true
	}
	for _, id := range sortedMapIDs(rowTypeDomains) {
		graph.AddNode(id)
		for _, ref := range typeReferences(rowTypeDomains[id]) {
			addTypeRefEdge(graph, id, ref, relationIDs, partitionParents)
		}
	}
	addFunctionTypeEdges(graph, functionMap, rowTypeDomains)
	addRelationTypeEdges(graph, foreignTableMap, tableMap, relationIDs, partitionParents)
	addPartitionRelationTypeEdges(graph, externalTables, partitionParents, relationIDs)

	orderedList, err := graph.TopologicalSort()
	if err != nil {
		// If topological sort fails (e.g., due to circular dependencies),
		// fall back to a safe dependency order: tables -> views -> materialized views -> functions
		orderedList = make([]string, 0, len(functionMap)+len(tableMap)+len(viewMap)+len(materializedViewMap)+len(foreignTableMap)+len(foreignDataWrapperMap)+len(foreignServerMap))

		// Add wrappers and servers first, then tables.
		var wrapperIDs []string
		for id := range foreignDataWrapperMap {
			wrapperIDs = append(wrapperIDs, id)
		}
		slices.Sort(wrapperIDs)
		orderedList = append(orderedList, wrapperIDs...)
		var serverIDs []string
		for id := range foreignServerMap {
			serverIDs = append(serverIDs, id)
		}
		slices.Sort(serverIDs)
		orderedList = append(orderedList, serverIDs...)

		// Add tables first (sorted alphabetically within each category)
		var tableIDs []string
		for id := range tableMap {
			tableIDs = append(tableIDs, id)
		}
		slices.Sort(tableIDs)
		orderedList = append(orderedList, sortedMapIDs(rowTypeDomains)...)
		orderedList = append(orderedList, tableIDs...)

		// Add foreign tables, whose defaults may call functions, before views.
		var foreignTableIDs []string
		for id := range foreignTableMap {
			foreignTableIDs = append(foreignTableIDs, id)
		}
		slices.Sort(foreignTableIDs)
		orderedList = append(orderedList, foreignTableIDs...)

		// Add views second
		var viewIDs []string
		for id := range viewMap {
			viewIDs = append(viewIDs, id)
		}
		slices.Sort(viewIDs)
		orderedList = append(orderedList, viewIDs...)

		// Add materialized views third
		var materializedViewIDs []string
		for id := range materializedViewMap {
			materializedViewIDs = append(materializedViewIDs, id)
		}
		slices.Sort(materializedViewIDs)
		orderedList = append(orderedList, materializedViewIDs...)

		// Add functions last
		var functionIDs []string
		for id := range functionMap {
			functionIDs = append(functionIDs, id)
		}
		slices.Sort(functionIDs)
		orderedList = append(orderedList, functionIDs...)
	}

	// Construct functions, wrappers, servers, tables, views and materialized
	// views in order.
	inh := newInheritance(tableMap)
	for _, objectID := range orderedList {
		if t, ok := rowTypeDomains[objectID]; ok {
			if err := writeTypesSection(&buf, []qualifiedType{t}, &deferredDomains, late); err != nil {
				return "", err
			}
			continue
		}
		if wrapper, ok := foreignDataWrapperMap[objectID]; ok {
			if err := writeForeignDataWrapper(&buf, wrapper); err != nil {
				return "", err
			}
			continue
		}
		if server, ok := foreignServerMap[objectID]; ok {
			if err := writeForeignServer(&buf, server); err != nil {
				return "", err
			}
			continue
		}
		if function, ok := functionMap[objectID]; ok {
			if err := writeFunction(&buf, getSchemaNameFromID(objectID), function); err != nil {
				return "", err
			}
			continue
		}
		if table, ok := tableMap[objectID]; ok {
			schemaName := getSchemaNameFromID(objectID)
			if err := writeTable(&buf, schemaName, table, sequenceOwnershipMap[objectID], externalTables, inh); err != nil {
				return "", err
			}
			if err := writeForeignPartitionSequences(&buf, schemaName, table, externalTables, sequenceOwnershipMap); err != nil {
				return "", err
			}
		}
		if externalTable, ok := foreignTableMap[objectID]; ok {
			if err := writeForeignTable(&buf, getSchemaNameFromID(objectID), externalTable, externalTable.CheckConstraints, false); err != nil {
				return "", err
			}
			if err := writeForeignTableComment(&buf, getSchemaNameFromID(objectID), externalTable); err != nil {
				return "", err
			}
			for _, sequence := range sequenceOwnershipMap[objectID] {
				if err := writeAlterSequenceOwnedBy(&buf, getSchemaNameFromID(objectID), sequence); err != nil {
					return "", err
				}
			}
			foreignSchema := getSchemaNameFromID(objectID)
			for _, column := range externalTable.Columns {
				if len(column.Comment) > 0 {
					if err := writeColumnComment(&buf, foreignSchema, externalTable.Name, column); err != nil {
						return "", err
					}
				}
			}
			for _, check := range externalTable.CheckConstraints {
				if len(check.Comment) > 0 {
					if err := writeConstraintComment(&buf, foreignSchema, externalTable.Name, check.Name, check.Comment); err != nil {
						return "", err
					}
				}
			}
			if err := writeNotNullComments(&buf, foreignSchema, externalTable.Name, externalTable.Columns, nil); err != nil {
				return "", err
			}
		}
		if view, ok := viewMap[objectID]; ok {
			if err := writeView(&buf, getSchemaNameFromID(objectID), view); err != nil {
				return "", err
			}
			continue
		}
		if view, ok := materializedViewMap[objectID]; ok {
			if err := writeMaterializedView(&buf, getSchemaNameFromID(objectID), view); err != nil {
				return "", err
			}
		}
	}

	if err := inh.writeDeferredNotValidChecks(&buf, orderedList); err != nil {
		return "", err
	}
	buf.WriteString(deferredDomains.String())

	// Construct triggers.
	for _, schema := range metadata.Schemas {
		if err := writeSchemaTriggers(&buf, schema, true); err != nil {
			return "", err
		}
	}

	// Construct rules.
	for _, schema := range metadata.Schemas {
		if err := writeSchemaRules(&buf, schema); err != nil {
			return "", err
		}
	}

	// Construct foreign keys.
	tablesMissingColumns := collectTables(metadata.Schemas, tableMissingColumnMetadata)
	for _, schema := range metadata.Schemas {
		if err := writeSchemaForeignKeys(&buf, schema, tablesMissingColumns, collectTableMap(metadata.Schemas)); err != nil {
			return "", err
		}
	}

	// Construct row-level security, whose policies can read any table or function.
	for _, schema := range metadata.Schemas {
		if err := writeSchemaRowSecurity(&buf, schema); err != nil {
			return "", err
		}
	}

	// Construct event triggers (last, as they depend on functions).
	for _, eventTrigger := range metadata.EventTriggers {
		if eventTrigger.SkipDump {
			continue
		}
		if err := writeEventTrigger(&buf, eventTrigger); err != nil {
			return "", err
		}
	}

	return buf.String(), nil
}

func SchemaDefinition(schema *metadatapb.SchemaMetadata) (string, error) {
	var buf strings.Builder
	if err := writeSchema(&buf, schema); err != nil {
		return "", err
	}
	if err := writeSchemaOwnerAndComment(&buf, schema); err != nil {
		return "", err
	}

	// Construct user-defined collations, before the columns that sort with them.
	for _, collation := range schema.Collations {
		if collation.SkipDump {
			continue
		}
		if err := writeCollation(&buf, schema.Name, collation); err != nil {
			return "", err
		}
	}

	// Construct enums, composite types and range types, each after the types it
	// is declared over. The schema-level SkipDump filter does not apply here:
	// the caller asked for this specific schema's definition.
	var deferredDomains strings.Builder
	schemas := []*metadatapb.SchemaMetadata{schema}
	types, rowTypeDomains := splitRowTypeDomains(collectSchemaTypes(schema), schemas)
	late := lateTypeNames(schemas, rowTypeDomains)
	if err := writeTypesSection(&buf, types, &deferredDomains, late); err != nil {
		return "", err
	}

	// Build the graph for topological sort.
	graph := newDefinitionGraph()
	functionMap := make(map[string]*metadatapb.FunctionMetadata)
	tableMap := make(map[string]*metadatapb.TableMetadata)
	viewMap := make(map[string]*metadatapb.ViewMetadata)
	materializedViewMap := make(map[string]*metadatapb.MaterializedViewMetadata)

	// Construct functions.
	for _, function := range schema.Functions {
		if function.SkipDump {
			continue
		}
		funcID := getObjectID(schema.Name, metadataFuncIdentity(function))
		functionMap[funcID] = function
		graph.AddNode(funcID)
		for _, dependency := range function.DependencyTables {
			dependencyID := getObjectID(dependency.Schema, dependency.Table)
			graph.AddEdge(dependencyID, funcID)
		}
	}

	// Create non-identity sequences before tables to prevent errors when tables reference
	// sequences owned by other tables. Identity sequences are created via writeColumnIdentityGeneration.
	// Build identity column map once for O(m*c) instead of O(s*m*c) when checking each sequence.
	identityColumnMap := buildIdentityColumnMapForSchema(schema)

	sequenceOwnershipMap := make(map[string][]*metadatapb.SequenceMetadata)
	for _, sequence := range schema.Sequences {
		if sequence.SkipDump {
			continue
		}
		// Check if this sequence belongs to an identity column using the prebuilt map
		isIdentity := false
		if sequence.OwnerTable != "" && sequence.OwnerColumn != "" {
			key := sequence.OwnerTable + "." + sequence.OwnerColumn
			isIdentity = identityColumnMap[key]
		}

		if isIdentity {
			tableID := getObjectID(schema.Name, sequence.OwnerTable)
			sequenceOwnershipMap[tableID] = append(sequenceOwnershipMap[tableID], sequence)
			continue
		}
		if err := writeCreateSequence(&buf, schema.Name, sequence); err != nil {
			return "", err
		}
		if sequence.OwnerTable != "" && sequence.OwnerColumn != "" {
			tableID := getObjectID(schema.Name, sequence.OwnerTable)
			sequenceOwnershipMap[tableID] = append(sequenceOwnershipMap[tableID], sequence)
		}
	}

	// Construct tables, views and materialized views.
	for _, table := range schema.Tables {
		if table.SkipDump {
			continue
		}
		tableID := getObjectID(schema.Name, table.Name)
		tableMap[tableID] = table
		graph.AddNode(tableID)
		for _, parent := range table.Inherits {
			graph.AddEdge(getObjectID(parent.Schema, parent.Table), tableID)
		}
	}

	for _, view := range schema.Views {
		if view.SkipDump {
			continue
		}
		viewID := getObjectID(schema.Name, view.Name)
		viewMap[viewID] = view
		graph.AddNode(viewID)
		for _, dependency := range view.DependencyColumns {
			dependencyID := getObjectID(dependency.Schema, dependency.Table)
			graph.AddEdge(dependencyID, viewID)
		}
	}

	for _, view := range schema.MaterializedViews {
		if view.SkipDump {
			continue
		}
		viewID := getObjectID(schema.Name, view.Name)
		materializedViewMap[viewID] = view
		graph.AddNode(viewID)
		for _, dependency := range view.DependencyColumns {
			dependencyID := getObjectID(dependency.Schema, dependency.Table)
			graph.AddEdge(dependencyID, viewID)
		}
	}

	// A domain over a row type follows what it is declared over and precedes
	// the tables that use it.
	for _, id := range sortedMapIDs(rowTypeDomains) {
		graph.AddNode(id)
		for _, ref := range typeReferences(rowTypeDomains[id]) {
			if refSchema, name, ok := parseQualifiedTypeIdent(ref); ok {
				graph.AddEdge(getObjectID(refSchema, name), id)
			}
		}
	}
	for _, id := range sortedMapIDs(tableMap) {
		for _, column := range tableMap[id].Columns {
			if refSchema, name, ok := parseQualifiedTypeIdent(column.Type); ok {
				if _, deferred := rowTypeDomains[getObjectID(refSchema, name)]; deferred {
					graph.AddEdge(getObjectID(refSchema, name), id)
				}
			}
		}
	}
	addFunctionTypeEdges(graph, functionMap, rowTypeDomains)

	orderedList, err := graph.TopologicalSort()
	if err != nil {
		// If topological sort fails (e.g., due to circular dependencies),
		// fall back to a safe dependency order: tables -> views -> materialized views -> functions
		orderedList = make([]string, 0, len(functionMap)+len(tableMap)+len(viewMap)+len(materializedViewMap))

		// Add tables first (sorted alphabetically within each category)
		var tableIDs []string
		for id := range tableMap {
			tableIDs = append(tableIDs, id)
		}
		slices.Sort(tableIDs)
		orderedList = append(orderedList, sortedMapIDs(rowTypeDomains)...)
		orderedList = append(orderedList, tableIDs...)

		// Add views second
		var viewIDs []string
		for id := range viewMap {
			viewIDs = append(viewIDs, id)
		}
		slices.Sort(viewIDs)
		orderedList = append(orderedList, viewIDs...)

		// Add materialized views third
		var materializedViewIDs []string
		for id := range materializedViewMap {
			materializedViewIDs = append(materializedViewIDs, id)
		}
		slices.Sort(materializedViewIDs)
		orderedList = append(orderedList, materializedViewIDs...)

		// Add functions last
		var functionIDs []string
		for id := range functionMap {
			functionIDs = append(functionIDs, id)
		}
		slices.Sort(functionIDs)
		orderedList = append(orderedList, functionIDs...)
	}

	// Construct functions, tables, views and materialized views in order.
	inh := newInheritance(tableMap)
	for _, objectID := range orderedList {
		if t, ok := rowTypeDomains[objectID]; ok {
			if err := writeTypesSection(&buf, []qualifiedType{t}, &deferredDomains, late); err != nil {
				return "", err
			}
			continue
		}
		if function, ok := functionMap[objectID]; ok {
			if err := writeFunction(&buf, getSchemaNameFromID(objectID), function); err != nil {
				return "", err
			}
			continue
		}
		if table, ok := tableMap[objectID]; ok {
			if err := writeTable(&buf, getSchemaNameFromID(objectID), table, sequenceOwnershipMap[objectID], collectExternalTables([]*metadatapb.SchemaMetadata{schema}), inh); err != nil {
				return "", err
			}
		}
		if view, ok := viewMap[objectID]; ok {
			if err := writeView(&buf, getSchemaNameFromID(objectID), view); err != nil {
				return "", err
			}
			continue
		}
		if view, ok := materializedViewMap[objectID]; ok {
			if err := writeMaterializedView(&buf, getSchemaNameFromID(objectID), view); err != nil {
				return "", err
			}
		}
	}

	if err := inh.writeDeferredNotValidChecks(&buf, orderedList); err != nil {
		return "", err
	}
	buf.WriteString(deferredDomains.String())

	// Construct triggers.
	if err := writeSchemaTriggers(&buf, schema, false); err != nil {
		return "", err
	}

	// Construct rules.
	if err := writeSchemaRules(&buf, schema); err != nil {
		return "", err
	}

	// Construct foreign keys.
	if err := writeSchemaForeignKeys(&buf, schema, collectTables([]*metadatapb.SchemaMetadata{schema}, tableMissingColumnMetadata), collectTableMap([]*metadatapb.SchemaMetadata{schema})); err != nil {
		return "", err
	}
	if err := writeSchemaRowSecurity(&buf, schema); err != nil {
		return "", err
	}

	return buf.String(), nil
}

func TableDefinition(schema string, table *metadatapb.TableMetadata, sequences []*metadatapb.SequenceMetadata) (string, error) {
	var buf strings.Builder
	if err := writeTable(&buf, schema, table, sequences, nil, nil); err != nil {
		return "", err
	}
	// Skip triggers, rules, and foreign keys for a table without column
	// metadata; their definitions can reference the missing columns.
	if tableMissingColumnMetadata(table) {
		return buf.String(), nil
	}
	// Construct triggers.
	for _, trigger := range table.Triggers {
		if trigger.SkipDump {
			continue
		}
		if err := writeTrigger(&buf, schema, table.Name, trigger); err != nil {
			return "", err
		}
	}
	// Construct rules.
	if len(table.Rules) > 0 {
		if err := writeRules(&buf, schema, table.Name, table.Rules); err != nil {
			return "", err
		}
	}
	// Construct foreign keys.
	for _, fk := range table.ForeignKeys {
		if err := writeForeignKey(&buf, schema, table.Name, fk, metadataPeriodFK(fk, map[string]*metadatapb.TableMetadata{getObjectID(schema, table.Name): table})); err != nil {
			return "", err
		}
	}
	if err := writeRowSecurity(&buf, schema, table); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func ViewDefinition(schema string, view *metadatapb.ViewMetadata) (string, error) {
	var buf strings.Builder
	if err := writeView(&buf, schema, view); err != nil {
		return "", err
	}
	// Construct triggers.
	for _, trigger := range view.Triggers {
		if trigger.SkipDump {
			continue
		}
		if err := writeTrigger(&buf, schema, view.Name, trigger); err != nil {
			return "", err
		}
	}
	// Construct rules (non-SELECT rules only, as SELECT rules are part of the view definition).
	var nonSelectRules []*metadatapb.RuleMetadata
	for _, rule := range view.Rules {
		if rule.Event != "SELECT" {
			nonSelectRules = append(nonSelectRules, rule)
		}
	}
	if len(nonSelectRules) > 0 {
		if err := writeRules(&buf, schema, view.Name, nonSelectRules); err != nil {
			return "", err
		}
	}
	return buf.String(), nil
}

func MaterializedViewDefinition(schema string, view *metadatapb.MaterializedViewMetadata) (string, error) {
	var buf strings.Builder
	if err := writeMaterializedView(&buf, schema, view); err != nil {
		return "", err
	}
	// Construct triggers.
	for _, trigger := range view.Triggers {
		if trigger.SkipDump {
			continue
		}
		if err := writeTrigger(&buf, schema, view.Name, trigger); err != nil {
			return "", err
		}
	}
	return buf.String(), nil
}

func FunctionDefinition(schema string, function *metadatapb.FunctionMetadata) (string, error) {
	var buf strings.Builder
	if err := writeFunction(&buf, schema, function); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func SequenceDefinition(schema string, sequence *metadatapb.SequenceMetadata) (string, error) {
	var buf strings.Builder
	if err := writeCreateSequence(&buf, schema, sequence); err != nil {
		return "", err
	}
	if sequence.OwnerColumn != "" && sequence.OwnerTable != "" {
		if err := writeAlterSequenceOwnedBy(&buf, schema, sequence); err != nil {
			return "", err
		}
	}
	return buf.String(), nil
}

func writeTrigger(out io.Writer, schema string, table string, trigger *metadatapb.TriggerMetadata) error {
	if _, err := io.WriteString(out, trigger.Body); err != nil {
		return err
	}
	if _, err := io.WriteString(out, ";\n\n"); err != nil {
		return err
	}

	if len(trigger.Comment) > 0 {
		if err := writeTriggerComment(out, schema, table, trigger); err != nil {
			return err
		}
	}

	return nil
}

func writeTriggerComment(out io.Writer, schema string, table string, trigger *metadatapb.TriggerMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON TRIGGER "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(trigger.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" ON "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(table)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeSingleQuote(trigger.Comment)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}

	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeEventTrigger(out io.Writer, eventTrigger *metadatapb.EventTriggerMetadata) error {
	// Use the stored definition if available
	if eventTrigger.Definition != "" {
		if _, err := io.WriteString(out, eventTrigger.Definition); err != nil {
			return err
		}
		if _, err := io.WriteString(out, ";\n\n"); err != nil {
			return err
		}
	} else {
		// Build the CREATE EVENT TRIGGER statement
		if _, err := io.WriteString(out, `CREATE EVENT TRIGGER "`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, escapeIdentifier(eventTrigger.Name)); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `" ON `); err != nil {
			return err
		}
		if _, err := io.WriteString(out, eventTrigger.Event); err != nil {
			return err
		}

		// Add WHEN TAG IN clause if tags are specified
		if len(eventTrigger.Tags) > 0 {
			if _, err := io.WriteString(out, "\n  WHEN TAG IN ("); err != nil {
				return err
			}
			for i, tag := range eventTrigger.Tags {
				if i > 0 {
					if _, err := io.WriteString(out, ", "); err != nil {
						return err
					}
				}
				if _, err := io.WriteString(out, "'"); err != nil {
					return err
				}
				if _, err := io.WriteString(out, tag); err != nil {
					return err
				}
				if _, err := io.WriteString(out, "'"); err != nil {
					return err
				}
			}
			if _, err := io.WriteString(out, ")"); err != nil {
				return err
			}
		}

		// Add EXECUTE FUNCTION clause
		if _, err := io.WriteString(out, "\n  EXECUTE FUNCTION "); err != nil {
			return err
		}
		if eventTrigger.FunctionSchema != "" {
			if _, err := io.WriteString(out, `"`); err != nil {
				return err
			}
			if _, err := io.WriteString(out, escapeIdentifier(eventTrigger.FunctionSchema)); err != nil {
				return err
			}
			if _, err := io.WriteString(out, `".`); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, escapeIdentifier(eventTrigger.FunctionName)); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `"();\n\n`); err != nil {
			return err
		}
	}

	// A disabled event trigger is created enabled; restore its disabled state.
	if !eventTrigger.Enabled {
		if _, err := fmt.Fprintf(out, "ALTER EVENT TRIGGER \"%s\" DISABLE;\n\n", escapeIdentifier(eventTrigger.Name)); err != nil {
			return err
		}
	}

	// Write event trigger comment if present
	if eventTrigger.Comment != "" {
		if err := writeEventTriggerComment(out, eventTrigger); err != nil {
			return err
		}
	}

	return nil
}

func writeEventTriggerComment(out io.Writer, eventTrigger *metadatapb.EventTriggerMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON EVENT TRIGGER "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(eventTrigger.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeSingleQuote(eventTrigger.Comment)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}

	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeEnum(out io.Writer, schema string, enum *metadatapb.EnumTypeMetadata) error {
	if _, err := io.WriteString(out, `CREATE TYPE "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(enum.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\" AS ENUM (\n"); err != nil {
		return err
	}
	for i, value := range enum.Values {
		if i > 0 {
			if _, err := io.WriteString(out, ",\n"); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(out, `    '`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, escapeSingleQuote(value)); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `'`); err != nil {
			return err
		}
	}

	if _, err := io.WriteString(out, "\n)"); err != nil {
		return err
	}

	return nil
}

func escapeSingleQuote(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// escapeIdentifier doubles the double quotes in a name so it is safe inside a
// quoted identifier, as a role name with a double quote would otherwise be.
func escapeIdentifier(s string) string {
	return strings.ReplaceAll(s, `"`, `""`)
}

func writeCompositeType(out io.Writer, schema string, composite *metadatapb.CompositeTypeMetadata) error {
	if _, err := io.WriteString(out, `CREATE TYPE "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(composite.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\" AS (\n"); err != nil {
		return err
	}
	for i, attribute := range composite.Attributes {
		if i > 0 {
			if _, err := io.WriteString(out, ",\n"); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(out, `    "`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, escapeIdentifier(attribute.Name)); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `" `); err != nil {
			return err
		}
		if _, err := io.WriteString(out, attribute.Type); err != nil {
			return err
		}
		// The collation is stored as an emit-ready identifier reference
		// (quoted as needed, schema-qualified outside pg_catalog).
		if attribute.Collation != "" {
			if _, err := io.WriteString(out, ` COLLATE `); err != nil {
				return err
			}
			if _, err := io.WriteString(out, attribute.Collation); err != nil {
				return err
			}
		}
	}

	if _, err := io.WriteString(out, "\n)"); err != nil {
		return err
	}

	return nil
}

func compositeTypeHasComments(composite *metadatapb.CompositeTypeMetadata) bool {
	if composite.Comment != "" {
		return true
	}
	for _, attribute := range composite.Attributes {
		if attribute.Comment != "" {
			return true
		}
	}
	return false
}

func writeCompositeTypeComments(out io.Writer, schema string, composite *metadatapb.CompositeTypeMetadata) error {
	if composite.Comment != "" {
		if _, err := fmt.Fprintf(out, "COMMENT ON TYPE \"%s\".\"%s\" IS '%s';\n\n", escapeIdentifier(schema), escapeIdentifier(composite.Name), escapeSingleQuote(composite.Comment)); err != nil {
			return err
		}
	}
	for _, attribute := range composite.Attributes {
		if attribute.Comment == "" {
			continue
		}
		if _, err := fmt.Fprintf(out, "COMMENT ON COLUMN \"%s\".\"%s\".\"%s\" IS '%s';\n\n", escapeIdentifier(schema), escapeIdentifier(composite.Name), escapeIdentifier(attribute.Name), escapeSingleQuote(attribute.Comment)); err != nil {
			return err
		}
	}
	return nil
}

// qualifiedCompositeType pairs a composite type with its schema for
// cross-schema ordering.
type qualifiedCompositeType struct {
	Schema    string
	Composite *metadatapb.CompositeTypeMetadata
}

// collectCompositeTypes gathers the dumpable composite types of the given
// schemas. Schemas with SkipDump never get a CREATE SCHEMA statement, so
// their types must not be emitted either.
// qualifiedType is one enum, composite type or range type of the dumpable
// snapshot, with the schema it lives in so the types it names can be resolved.
type qualifiedType struct {
	Schema    string
	Enum      *metadatapb.EnumTypeMetadata
	Composite *metadatapb.CompositeTypeMetadata
	RangeType *metadatapb.RangeTypeMetadata
	Domain    *metadatapb.DomainMetadata
}

const (
	typeKindEnum = iota
	typeKindComposite
	typeKindRange
	typeKindDomain
)

func (t qualifiedType) kind() int {
	switch {
	case t.Enum != nil:
		return typeKindEnum
	case t.Composite != nil:
		return typeKindComposite
	case t.Domain != nil:
		return typeKindDomain
	default:
		return typeKindRange
	}
}

// name is the type's own name in its schema.
func (t qualifiedType) name() string {
	switch {
	case t.Enum != nil:
		return t.Enum.Name
	case t.Composite != nil:
		return t.Composite.Name
	case t.Domain != nil:
		return t.Domain.Name
	default:
		return t.RangeType.Name
	}
}

// skipDump reports whether creating the type is another statement's work: an
// extension's, or a schema's the dump never creates.
func (t qualifiedType) skipDump() bool {
	switch {
	case t.Enum != nil:
		return t.Enum.SkipDump
	case t.Composite != nil:
		return t.Composite.SkipDump
	case t.Domain != nil:
		return t.Domain.SkipDump
	default:
		return t.RangeType.SkipDump
	}
}

// collectTypes gathers the dumpable enums, composite types and range types of
// the given schemas. Schemas with SkipDump never get a CREATE SCHEMA statement,
// so their types must not be emitted either.
func collectTypes(schemas []*metadatapb.SchemaMetadata) []qualifiedType {
	var kept []qualifiedType
	for _, schema := range schemas {
		if schema.SkipDump {
			continue
		}
		kept = append(kept, collectSchemaTypes(schema)...)
	}
	return kept
}

// collectSchemaTypes gathers one schema's dumpable types whether or not the
// schema itself is dumped: a caller that asked for this schema's definition gets
// it, though a type an extension owns is still left out.
func collectSchemaTypes(schema *metadatapb.SchemaMetadata) []qualifiedType {
	var types []qualifiedType
	for _, enum := range schema.EnumTypes {
		types = append(types, qualifiedType{Schema: schema.Name, Enum: enum})
	}
	for _, composite := range schema.CompositeTypes {
		types = append(types, qualifiedType{Schema: schema.Name, Composite: composite})
	}
	for _, rangeType := range schema.RangeTypes {
		types = append(types, qualifiedType{Schema: schema.Name, RangeType: rangeType})
	}
	for _, domain := range schema.Domains {
		types = append(types, qualifiedType{Schema: schema.Name, Domain: domain})
	}
	kept := types[:0]
	for _, t := range types {
		if !t.skipDump() {
			kept = append(kept, t)
		}
	}
	return kept
}

// orderTypes orders the types so that each comes after the types it is declared
// over: a composite attribute's type, a domain's base type, and a range's
// subtype, which may be another range's multirange type. A type the list does
// not hold adds no edge, since a pg_catalog type needs no statement. Ties go to
// enums, then composite types, then range types, then domains, in name order,
// so the section reads the way it did before the types could depend on each
// other. A cycle cannot reach the server; the rest of the list follows in that
// order if one did.
func orderTypes(types []qualifiedType) []qualifiedType {
	key := func(schema, name string) string { return schema + "\x00" + name }
	nodes := make(map[string]qualifiedType, len(types))
	for _, t := range types {
		nodes[key(t.Schema, t.name())] = t
	}
	// A range's multirange type is made by the range's own CREATE, so a subtype
	// that names it depends on that range.
	multiranges := make(map[string]string, len(nodes))
	for k, t := range nodes {
		if t.RangeType == nil || t.RangeType.MultirangeName == "" {
			continue
		}
		schema, name, ok := parseQualifiedTypeIdent(t.RangeType.MultirangeName)
		if !ok {
			schema, name = t.Schema, t.RangeType.MultirangeName
		}
		multiranges[key(schema, name)] = k
	}
	inDegree := make(map[string]int, len(nodes))
	dependents := make(map[string][]string, len(nodes))
	for k := range nodes {
		inDegree[k] = 0
	}
	addEdges := func(k string, references []string) {
		for _, reference := range references {
			depSchema, depName, ok := parseQualifiedTypeIdent(reference)
			if !ok {
				continue
			}
			depKey := key(depSchema, depName)
			if owner, isMultirange := multiranges[depKey]; isMultirange {
				depKey = owner
			}
			if depKey == k {
				continue
			}
			if _, exists := nodes[depKey]; !exists {
				continue
			}
			dependents[depKey] = append(dependents[depKey], k)
			inDegree[k]++
		}
	}
	for k, t := range nodes {
		switch {
		case t.Composite != nil:
			var attributes []string
			for _, attribute := range t.Composite.Attributes {
				attributes = append(attributes, attribute.Type)
			}
			addEdges(k, attributes)
		case t.RangeType != nil:
			addEdges(k, []string{t.RangeType.Subtype})
		case t.Domain != nil:
			addEdges(k, []string{t.Domain.BaseType})
		}
	}

	ready := make([]string, 0, len(nodes))
	for k, d := range inDegree {
		if d == 0 {
			ready = append(ready, k)
		}
	}
	sortTypeKeys(ready, nodes)

	ordered := make([]qualifiedType, 0, len(nodes))
	for len(ready) > 0 {
		k := ready[0]
		ready = ready[1:]
		ordered = append(ordered, nodes[k])
		delete(inDegree, k)
		for _, dependent := range dependents[k] {
			if _, remaining := inDegree[dependent]; !remaining {
				continue
			}
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				ready = append(ready, dependent)
			}
		}
		sortTypeKeys(ready, nodes)
	}

	if len(ordered) < len(nodes) {
		var rest []string
		for k := range inDegree {
			rest = append(rest, k)
		}
		sortTypeKeys(rest, nodes)
		for _, k := range rest {
			ordered = append(ordered, nodes[k])
		}
	}

	return ordered
}

// sortTypeKeys orders type keys by kind, then name, so independent types keep a
// stable order across runs.
func sortTypeKeys(keys []string, nodes map[string]qualifiedType) {
	slices.SortFunc(keys, func(a, b string) int {
		if c := cmp.Compare(nodes[a].kind(), nodes[b].kind()); c != 0 {
			return c
		}
		return strings.Compare(a, b)
	})
}

// writeTypesSection emits the enums, composite types, range types and domains
// in dependency order, each with its comments. A domain default or CHECK that
// names a user function or sequence, one of the types or one of relations
// (keyed "schema.name") goes to deferred, which the caller writes once those
// exist.
func writeTypesSection(out io.Writer, types []qualifiedType, deferred io.Writer, relations map[string]bool) error {
	late := maps.Clone(relations)
	if late == nil {
		late = make(map[string]bool)
	}
	for _, t := range types {
		for _, name := range typeNames(t) {
			late[name] = true
		}
	}
	for _, t := range orderTypes(types) {
		switch {
		case t.Enum != nil:
			if err := writeEnum(out, t.Schema, t.Enum); err != nil {
				return err
			}
			if _, err := io.WriteString(out, ";\n\n"); err != nil {
				return err
			}
			if t.Enum.Comment != "" {
				if err := writeEnumComment(out, t.Schema, t.Enum); err != nil {
					return err
				}
			}
		case t.Composite != nil:
			if err := writeCompositeType(out, t.Schema, t.Composite); err != nil {
				return err
			}
			if _, err := io.WriteString(out, ";\n\n"); err != nil {
				return err
			}
			if compositeTypeHasComments(t.Composite) {
				if err := writeCompositeTypeComments(out, t.Schema, t.Composite); err != nil {
					return err
				}
			}
		case t.Domain != nil:
			if err := writeDomain(out, deferred, t.Schema, t.Domain, late); err != nil {
				return err
			}
		default:
			if err := writeRangeType(out, t.Schema, t.RangeType, false); err != nil {
				return err
			}
		}
	}
	return nil
}

// addFunctionTypeEdges orders each function after the deferred types its
// parameters and result name.
func addFunctionTypeEdges(graph *definitionGraph, functions map[string]*metadatapb.FunctionMetadata, deferred map[string]qualifiedType) {
	if len(deferred) == 0 {
		return
	}
	for _, id := range sortedMapIDs(functions) {
		stmt, err := parseStatement[*nodes.CreateFunctionStmt](functions[id].Definition)
		if err != nil {
			continue
		}
		typeNames := []*nodes.TypeName{stmt.ReturnType}
		if stmt.Parameters != nil {
			for _, item := range stmt.Parameters.Items {
				if p, ok := item.(*nodes.FunctionParameter); ok {
					typeNames = append(typeNames, p.ArgType)
				}
			}
		}
		for _, tn := range typeNames {
			if tn == nil {
				continue
			}
			if schema, name := typeNameParts(tn); schema != "" {
				if _, ok := deferred[getObjectID(schema, name)]; ok {
					graph.AddEdge(getObjectID(schema, name), id)
				}
			}
		}
	}
}

// typeReferences names the types t is declared over.
func typeReferences(t qualifiedType) []string {
	switch {
	case t.Composite != nil:
		var refs []string
		for _, attribute := range t.Composite.Attributes {
			refs = append(refs, attribute.Type)
		}
		return refs
	case t.Domain != nil:
		return []string{t.Domain.BaseType}
	case t.RangeType != nil:
		return []string{t.RangeType.Subtype}
	default:
		return nil
	}
}

// lateTypeNames keys the relations of schemas and the deferred types as
// "schema.name": the types section precedes them all.
func lateTypeNames(schemas []*metadatapb.SchemaMetadata, deferred map[string]qualifiedType) map[string]bool {
	names := relationNames(schemas)
	for _, t := range deferred {
		for _, name := range typeNames(t) {
			names[name] = true
		}
	}
	return names
}

// typeNames keys the types t creates as "schema.name": a range's multirange
// type besides itself.
func typeNames(t qualifiedType) []string {
	names := []string{t.Schema + "." + t.name()}
	if t.RangeType != nil && t.RangeType.MultirangeName != "" {
		if schema, name, ok := parseQualifiedTypeIdent(t.RangeType.MultirangeName); ok {
			names = append(names, schema+"."+name)
		}
	}
	return names
}

// relationNames keys the tables, foreign tables, views and materialized views
// of schemas as "schema.name".
func relationNames(schemas []*metadatapb.SchemaMetadata) map[string]bool {
	names := make(map[string]bool)
	for _, schema := range schemas {
		for _, t := range schema.Tables {
			names[schema.Name+"."+t.Name] = true
		}
		for _, t := range schema.ExternalTables {
			names[schema.Name+"."+t.Name] = true
		}
		for _, v := range schema.Views {
			names[schema.Name+"."+v.Name] = true
		}
		for _, v := range schema.MaterializedViews {
			names[schema.Name+"."+v.Name] = true
		}
	}
	return names
}

// splitRowTypeDomains takes out of types the domains over a relation's row
// type and the types declared over those, keyed by getObjectID: the types
// section precedes every relation.
func splitRowTypeDomains(types []qualifiedType, schemas []*metadatapb.SchemaMetadata) ([]qualifiedType, map[string]qualifiedType) {
	relations := make(map[string]bool)
	for _, schema := range schemas {
		for _, t := range schema.Tables {
			relations[getObjectID(schema.Name, t.Name)] = true
		}
		for _, t := range schema.ExternalTables {
			relations[getObjectID(schema.Name, t.Name)] = true
		}
		for _, v := range schema.Views {
			relations[getObjectID(schema.Name, v.Name)] = true
		}
		for _, v := range schema.MaterializedViews {
			relations[getObjectID(schema.Name, v.Name)] = true
		}
	}
	rowTypeDomains := make(map[string]qualifiedType)
	names := func(ref string) string {
		schema, name, ok := parseQualifiedTypeIdent(ref)
		if !ok {
			return ""
		}
		return getObjectID(schema, name)
	}
	kept := types
	for moved := true; moved; {
		moved = false
		var rest []qualifiedType
		for _, t := range kept {
			deferred := false
			for _, ref := range typeReferences(t) {
				id := names(ref)
				_, isDeferred := rowTypeDomains[id]
				if id != "" && (isDeferred || t.Domain != nil && relations[id]) {
					deferred = true
				}
			}
			if deferred {
				rowTypeDomains[getObjectID(t.Schema, t.name())] = t
				moved = true
				continue
			}
			rest = append(rest, t)
		}
		kept = rest
	}
	return kept, rowTypeDomains
}

// writeDomain writes CREATE DOMAIN with its comments. CREATE DOMAIN validates
// every constraint it declares, so a NOT VALID check is added after it, and a
// default or check that names a user object is added to deferred.
// late names the types and relations the dump may create after the domain,
// as "schema.name".
func writeDomain(out, deferred io.Writer, schema string, domain *metadatapb.DomainMetadata, late map[string]bool) error {
	name := fmt.Sprintf(`"%s"."%s"`, escapeIdentifier(schema), escapeIdentifier(domain.Name))
	created := proto.CloneOf(domain)
	created.Default = ""
	created.CheckConstraints = nil
	var later strings.Builder
	if referencesUserObject(domain.Default, late) {
		fmt.Fprintf(&later, "ALTER DOMAIN %s SET DEFAULT %s;\n\n", name, domain.Default)
	} else {
		created.Default = domain.Default
	}
	var notValid strings.Builder
	for _, check := range domain.CheckConstraints {
		switch {
		case referencesUserObject(strings.TrimSuffix(check.Expression, " NOT VALID"), late):
			fmt.Fprintf(&later, "ALTER DOMAIN %s ADD CONSTRAINT \"%s\" CHECK %s;\n\n", name, escapeIdentifier(check.Name), check.Expression)
		case isNotValidCheck(check):
			fmt.Fprintf(&notValid, "ALTER DOMAIN %s ADD CONSTRAINT \"%s\" CHECK %s;\n\n", name, escapeIdentifier(check.Name), check.Expression)
		default:
			created.CheckConstraints = append(created.CheckConstraints, check)
		}
	}
	var b strings.Builder
	writeCreateDomain(&b, name, created, false)
	b.WriteString(";\n\n")
	b.WriteString(notValid.String())
	if later.Len() == 0 {
		writeDomainComments(&b, name, domain)
	} else {
		writeDomainComments(&later, name, domain)
	}
	if _, err := io.WriteString(out, b.String()); err != nil {
		return err
	}
	_, err := io.WriteString(deferred, later.String())
	return err
}

var objectAliasCast = regexp.MustCompile(`::(pg_catalog\.)?reg(class|proc|procedure|type|oper|operator|namespace|collation|config|dictionary|role)\b`)

// referencesUserObject reports whether an expression sync read calls a
// function outside pg_catalog, names a type of late, or draws from a
// sequence: under sync's empty search path such a function is
// schema-qualified.
func referencesUserObject(expr string, late map[string]bool) bool {
	if expr == "" {
		return false
	}
	// An OID alias constant such as 'app.s'::regclass names its object in a
	// string the parser cannot see into.
	if objectAliasCast.MatchString(expr) {
		return true
	}
	node, err := parseScalar("SELECT " + expr)
	if err != nil {
		return false
	}
	funcRefs, relRefs, typeRefs := collectExprDeps(node)
	for _, ref := range funcRefs {
		if strings.Contains(ref, ".") && !strings.HasPrefix(ref, "pg_catalog.") || ref == "nextval" || ref == "pg_catalog.nextval" {
			return true
		}
	}
	for _, ref := range typeRefs {
		if late[ref] {
			return true
		}
	}
	return len(relRefs) > 0
}

// writeCreateDomain writes the CREATE DOMAIN statement itself and leaves out
// its NOT VALID checks, unless inlineNotValid declares them as valid ones: SDL
// has no ALTER DOMAIN to add them with.
func writeCreateDomain(b *strings.Builder, name string, domain *metadatapb.DomainMetadata, inlineNotValid bool) {
	fmt.Fprintf(b, "CREATE DOMAIN %s AS %s", name, domain.BaseType)
	if domain.Collation != "" {
		fmt.Fprintf(b, " COLLATE %s", domain.Collation)
	}
	if domain.Default != "" {
		fmt.Fprintf(b, " DEFAULT %s", domain.Default)
	}
	if domain.NotNull {
		b.WriteString(" NOT NULL")
	}
	for _, check := range domain.CheckConstraints {
		expression := check.Expression
		if isNotValidCheck(check) {
			if !inlineNotValid {
				continue
			}
			expression = strings.TrimSpace(expression)
			expression = strings.TrimSpace(expression[:len(expression)-len(" NOT VALID")])
		}
		fmt.Fprintf(b, "\n    CONSTRAINT \"%s\" CHECK %s", escapeIdentifier(check.Name), expression)
	}
}

func writeDomainComments(b *strings.Builder, name string, domain *metadatapb.DomainMetadata) {
	if domain.Comment != "" {
		fmt.Fprintf(b, "COMMENT ON DOMAIN %s IS '%s';\n\n", name, escapeSingleQuote(domain.Comment))
	}
	for _, check := range domain.CheckConstraints {
		if check.Comment != "" {
			fmt.Fprintf(b, "COMMENT ON CONSTRAINT \"%s\" ON DOMAIN %s IS '%s';\n\n", escapeIdentifier(check.Name), name, escapeSingleQuote(check.Comment))
		}
	}
}

func collectCompositeTypes(schemas []*metadatapb.SchemaMetadata) []qualifiedCompositeType {
	var compositeTypes []qualifiedCompositeType
	for _, schema := range schemas {
		if schema.SkipDump {
			continue
		}
		for _, composite := range schema.CompositeTypes {
			if composite.SkipDump {
				continue
			}
			compositeTypes = append(compositeTypes, qualifiedCompositeType{Schema: schema.Name, Composite: composite})
		}
	}
	return compositeTypes
}

// writeCompositeTypesSection emits the composite types with their comments,
// ordered so referenced composites come first.
func writeCompositeTypesSection(buf *strings.Builder, compositeTypes []qualifiedCompositeType) error {
	for _, t := range sortCompositeTypesTopologically(compositeTypes) {
		if err := writeCompositeType(buf, t.Schema, t.Composite); err != nil {
			return err
		}
		if _, err := buf.WriteString(";\n\n"); err != nil {
			return err
		}
		if compositeTypeHasComments(t.Composite) {
			if err := writeCompositeTypeComments(buf, t.Schema, t.Composite); err != nil {
				return err
			}
		}
	}
	return nil
}

// parseQualifiedTypeIdent splits a type reference produced by the sync layer
// (format_type output, schema-qualified for user-defined types) into
// (schema, name), ignoring any typmod or array suffix. It returns ok=false
// for unqualified references — built-in types are never schema-qualified.
func parseQualifiedTypeIdent(s string) (string, string, bool) {
	var parts []string
	for i := 0; i < len(s); {
		if s[i] == '"' {
			var b strings.Builder
			i++
			for i < len(s) {
				if s[i] == '"' {
					if i+1 < len(s) && s[i+1] == '"' {
						b.WriteByte('"')
						i += 2
						continue
					}
					i++
					break
				}
				b.WriteByte(s[i])
				i++
			}
			parts = append(parts, b.String())
		} else {
			start := i
			for i < len(s) && s[i] != '.' && s[i] != '(' && s[i] != '[' {
				i++
			}
			parts = append(parts, strings.TrimSpace(s[start:i]))
		}
		if i < len(s) && s[i] == '.' {
			i++
			continue
		}
		break
	}
	if len(parts) == 2 && parts[0] != "" && parts[1] != "" {
		return parts[0], parts[1], true
	}
	return "", "", false
}

// sortCompositeTypesTopologically orders composite types so that a composite
// referenced by another composite's attribute is emitted first. PostgreSQL
// rejects self-containment, so the graph is acyclic; any leftover on an
// unexpected cycle falls back to (schema, name) order. A composite attribute
// typed with a table or view row type is not reordered here — that requires
// catalog-grade dependency data (see pg_dump's pg_depend-driven sort).
func sortCompositeTypesTopologically(types []qualifiedCompositeType) []qualifiedCompositeType {
	key := func(schema, name string) string { return schema + "\x00" + name }
	nodes := make(map[string]qualifiedCompositeType, len(types))
	for _, t := range types {
		nodes[key(t.Schema, t.Composite.Name)] = t
	}
	inDegree := make(map[string]int, len(nodes))
	dependents := make(map[string][]string, len(nodes))
	for k := range nodes {
		inDegree[k] = 0
	}
	for k, t := range nodes {
		for _, attribute := range t.Composite.Attributes {
			depSchema, depName, ok := parseQualifiedTypeIdent(attribute.Type)
			if !ok {
				continue
			}
			depKey := key(depSchema, depName)
			if depKey == k {
				continue
			}
			if _, exists := nodes[depKey]; !exists {
				continue
			}
			dependents[depKey] = append(dependents[depKey], k)
			inDegree[k]++
		}
	}

	var ready []string
	for k, d := range inDegree {
		if d == 0 {
			ready = append(ready, k)
		}
	}
	slices.Sort(ready)

	ordered := make([]qualifiedCompositeType, 0, len(nodes))
	for len(ready) > 0 {
		k := ready[0]
		ready = ready[1:]
		ordered = append(ordered, nodes[k])
		delete(inDegree, k)
		for _, dependent := range dependents[k] {
			if _, remaining := inDegree[dependent]; !remaining {
				continue
			}
			inDegree[dependent]--
			if inDegree[dependent] == 0 {
				ready = append(ready, dependent)
			}
		}
		slices.Sort(ready)
	}

	if len(ordered) < len(nodes) {
		var rest []string
		for k := range inDegree {
			rest = append(rest, k)
		}
		slices.Sort(rest)
		for _, k := range rest {
			ordered = append(ordered, nodes[k])
		}
	}

	return ordered
}

// functionCommentTarget returns a synced routine's quoted name and argument
// types. Its signature holds the name as it is, unquoted.
func functionCommentTarget(function *metadatapb.FunctionMetadata) string {
	args, ok := strings.CutPrefix(function.Signature, function.Name)
	if !ok {
		return signatureTypesOnly(function.Signature)
	}
	return `"` + escapeIdentifier(function.Name) + `"` + strings.TrimPrefix(signatureTypesOnly("f"+args), "f")
}

// signatureTypesOnly strips parameter names from a function/procedure signature,
// keeping only types. PostgreSQL's COMMENT ON FUNCTION/PROCEDURE requires
// type-only signatures: "func(integer, text)" not "func(id integer, name text)".
//
// It works by wrapping the signature in a CREATE FUNCTION statement, parsing it
// with omni to discover parameter names, then removing those names from the
// original signature text to preserve the original type spelling.
func signatureTypesOnly(signature string) string {
	openParen := strings.Index(signature, "(")
	if openParen < 0 {
		return signature
	}
	closeParen := strings.LastIndex(signature, ")")
	if closeParen <= openParen {
		return signature
	}
	funcName := signature[:openParen]
	paramStr := signature[openParen+1 : closeParen]
	if strings.TrimSpace(paramStr) == "" {
		return signature
	}

	// Parse the signature as a CREATE FUNCTION to extract param names from AST.
	// The signature comes from a synced function, so a parse failure keeps it
	// unchanged rather than failing the dump.
	sql := fmt.Sprintf("CREATE FUNCTION %s RETURNS void LANGUAGE sql AS 'SELECT 1'", signature)
	stmts, err := parseDefinition(sql)
	if err != nil {
		return signature
	}
	fn, ok := stmts[0].(*ast.CreateFunctionStmt)
	if !ok || fn.Parameters == nil {
		return signature
	}

	// Collect parameter names from AST.
	var paramNames []string
	for _, item := range fn.Parameters.Items {
		if fp, ok := item.(*ast.FunctionParameter); ok && fp.Name != "" {
			paramNames = append(paramNames, fp.Name)
		}
	}

	// Strip parameter names from the original text, preserving original type spelling.
	rawParams := strings.Split(paramStr, ",")
	var typesOnly []string
	nameIdx := 0
	for _, raw := range rawParams {
		param := strings.TrimSpace(raw)
		words := strings.Fields(param)
		if len(words) == 0 {
			continue
		}
		// Skip mode keywords (IN, OUT, INOUT, VARIADIC).
		startIdx := 0
		for startIdx < len(words) {
			w := strings.ToLower(words[startIdx])
			if w == "in" || w == "out" || w == "inout" || w == "variadic" {
				startIdx++
			} else {
				break
			}
		}
		// Check if first non-mode word matches a known param name from AST.
		if startIdx < len(words) && nameIdx < len(paramNames) && words[startIdx] == paramNames[nameIdx] {
			typesOnly = append(typesOnly, strings.Join(words[startIdx+1:], " "))
			nameIdx++
		} else {
			typesOnly = append(typesOnly, strings.Join(words[startIdx:], " "))
		}
	}

	return funcName + "(" + strings.Join(typesOnly, ", ") + ")"
}

// writeForeignDataWrapper writes CREATE FOREIGN DATA WRAPPER and the handler,
// validator and options it states. It is written before the servers that use it.
func writeForeignDataWrapper(out io.Writer, wrapper *metadatapb.ForeignDataWrapperMetadata) error {
	if _, err := fmt.Fprintf(out, "CREATE FOREIGN DATA WRAPPER \"%s\"", escapeIdentifier(wrapper.Name)); err != nil {
		return err
	}
	if wrapper.Handler != "" {
		if _, err := fmt.Fprintf(out, " HANDLER %s", wrapper.Handler); err != nil {
			return err
		}
	}
	if wrapper.Validator != "" {
		if _, err := fmt.Fprintf(out, " VALIDATOR %s", wrapper.Validator); err != nil {
			return err
		}
	}
	if err := writeForeignOptions(out, wrapper.Options); err != nil {
		return err
	}
	_, err := io.WriteString(out, ";\n\n")
	return err
}

// writeForeignServer writes CREATE SERVER. It is written after extensions,
// which provide the wrapper, and before every foreign table that names it.
func writeForeignServer(out io.Writer, server *metadatapb.ForeignServerMetadata) error {
	if _, err := fmt.Fprintf(out, "CREATE SERVER \"%s\"", escapeIdentifier(server.Name)); err != nil {
		return err
	}
	if server.Type != nil {
		if _, err := fmt.Fprintf(out, " TYPE '%s'", escapeSingleQuote(*server.Type)); err != nil {
			return err
		}
	}
	if server.Version != nil {
		if _, err := fmt.Fprintf(out, " VERSION '%s'", escapeSingleQuote(*server.Version)); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintf(out, " FOREIGN DATA WRAPPER \"%s\"", escapeIdentifier(server.Fdw)); err != nil {
		return err
	}
	if err := writeForeignOptions(out, server.Options); err != nil {
		return err
	}
	_, err := io.WriteString(out, ";\n\n")
	return err
}

// writeForeignTable writes CREATE FOREIGN TABLE with the columns the sync read,
// any check constraints a partition carries, and the options the table states
// itself. The server must already exist. A NOT VALID NOT NULL constraint is
// added after the table, or, in an SDL, which holds no ALTER, declared in it
// as a table constraint (sdlNotValidNotNulls).
func writeForeignTable(out io.Writer, schema string, table *metadatapb.ExternalTableMetadata, checks []*metadatapb.CheckConstraintMetadata, sdl bool) error {
	if _, err := fmt.Fprintf(out, "CREATE FOREIGN TABLE \"%s\".\"%s\" (",
		escapeIdentifier(schema), escapeIdentifier(table.Name)); err != nil {
		return err
	}
	first := true
	writeSeparator := func() error {
		separator := ",\n    "
		if first {
			separator = "\n    "
			first = false
		}
		_, err := io.WriteString(out, separator)
		return err
	}
	for _, column := range table.Columns {
		if err := writeSeparator(); err != nil {
			return err
		}
		if err := writeColumnDefinition(out, column, notNullStyle{table: table.Name}); err != nil {
			return err
		}
	}
	if sdl {
		for _, constraint := range sdlNotValidNotNulls(table.Columns) {
			if err := writeSeparator(); err != nil {
				return err
			}
			if _, err := io.WriteString(out, constraint); err != nil {
				return err
			}
		}
	}
	for _, check := range checks {
		if err := writeSeparator(); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, "CONSTRAINT \"%s\" CHECK %s", escapeIdentifier(check.Name), check.Expression); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, "\n)"); err != nil {
		return err
	}
	if table.ExternalServerName != "" {
		if _, err := fmt.Fprintf(out, " SERVER \"%s\"", escapeIdentifier(table.ExternalServerName)); err != nil {
			return err
		}
	}
	if err := writeForeignOptions(out, table.Options); err != nil {
		return err
	}
	if _, err := io.WriteString(out, ";\n\n"); err != nil {
		return err
	}
	if sdl {
		return nil
	}
	return writeNotValidNotNulls(out, "ALTER FOREIGN TABLE", schema, table.Name, table.Columns)
}

// writeForeignOptions writes an OPTIONS list from the entries pg_catalog stores
// as "key=value". A value is a string; a key that is not a simple identifier is
// quoted.
func writeForeignOptions(out io.Writer, options []string) error {
	if len(options) == 0 {
		return nil
	}
	if _, err := io.WriteString(out, " OPTIONS ("); err != nil {
		return err
	}
	for i, option := range options {
		if i != 0 {
			if _, err := io.WriteString(out, ", "); err != nil {
				return err
			}
		}
		key, value, ok := strings.Cut(option, "=")
		if !ok {
			key, value = option, ""
		}
		if err := writeForeignOptionName(out, key); err != nil {
			return err
		}
		if _, err := fmt.Fprintf(out, " '%s'", escapeSingleQuote(value)); err != nil {
			return err
		}
	}
	_, err := io.WriteString(out, ")")
	return err
}

func writeForeignOptionName(out io.Writer, name string) error {
	// An unquoted PostgreSQL identifier folds to lower case, so an upper-case
	// character in an option name has to be quoted to keep its spelling.
	simple := name != ""
	for i, r := range name {
		if r == '_' || r >= 'a' && r <= 'z' || i > 0 && r >= '0' && r <= '9' {
			continue
		}
		simple = false
		break
	}
	if simple {
		_, err := io.WriteString(out, name)
		return err
	}
	_, err := fmt.Fprintf(out, "\"%s\"", escapeIdentifier(name))
	return err
}

// writeCollation writes a user-defined collation and its comment. The provider
// decides which locale fields PostgreSQL takes: ICU and builtin take a locale,
// libc takes the pair it sorts and classifies with.
func writeCollation(out io.Writer, schema string, collation *metadatapb.CollationMetadata) error {
	var provider, locale string
	switch collation.Provider {
	case "i":
		provider, locale = "icu", fmt.Sprintf("locale = '%s'", escapeSingleQuote(collation.Locale))
	case "c":
		provider = "libc"
		locale = fmt.Sprintf("lc_collate = '%s', lc_ctype = '%s'", escapeSingleQuote(collation.LcCollate), escapeSingleQuote(collation.LcCtype))
	case "b":
		provider, locale = "builtin", fmt.Sprintf("locale = '%s'", escapeSingleQuote(collation.Locale))
	default:
		// A collation with no provider to state is one the server derives, which
		// a restore cannot create.
		return nil
	}
	if _, err := fmt.Fprintf(out, "CREATE COLLATION \"%s\".\"%s\" (provider = %s, %s",
		escapeIdentifier(schema), escapeIdentifier(collation.Name), provider, locale); err != nil {
		return err
	}
	if collation.Rules != "" {
		if _, err := fmt.Fprintf(out, ", rules = '%s'", escapeSingleQuote(collation.Rules)); err != nil {
			return err
		}
	}
	if collation.Deterministic != nil {
		if _, err := fmt.Fprintf(out, ", deterministic = %t", *collation.Deterministic); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, ");\n\n"); err != nil {
		return err
	}
	if collation.Comment != "" {
		if _, err := fmt.Fprintf(out, "COMMENT ON COLLATION \"%s\".\"%s\" IS '%s';\n\n",
			escapeIdentifier(schema), escapeIdentifier(collation.Name), escapeSingleQuote(collation.Comment)); err != nil {
			return err
		}
	}
	return nil
}

// writeRangeType writes CREATE TYPE ... AS RANGE and its comment. The subtype
// is written as the server states it; the clauses it left out are the ones the
// server derives, so writing only what pg_range filled keeps the restore to
// what the source declared. canonical and subtype_diff are not written: a range
// that declares one is created from a shell type, then the function, then the
// full type, and that function's definition is a C symbol in a LANGUAGE
// internal function, which a dump cannot write. The metadata carries both, so a
// range that declares one shows the loss in the restored snapshot rather than
// restoring a type that compares differently. SDL states subtype_diff, which
// needs no shell type, because its loader creates the function first.
func writeRangeType(out io.Writer, schema string, rangeType *metadatapb.RangeTypeMetadata, withSubtypeDiff bool) error {
	subtypeDiff := ""
	if withSubtypeDiff {
		subtypeDiff = rangeType.SubtypeDiff
	}
	var b strings.Builder
	fmt.Fprintf(&b, "CREATE TYPE \"%s\".\"%s\" AS RANGE (\n    subtype = %s",
		escapeIdentifier(schema), escapeIdentifier(rangeType.Name), rangeType.Subtype)
	for _, clause := range []struct{ key, value string }{
		{"subtype_opclass", rangeType.SubtypeOpclass},
		{"collation", rangeType.Collation},
		{"subtype_diff", subtypeDiff},
		{"multirange_type_name", rangeType.MultirangeName},
	} {
		if clause.value == "" {
			continue
		}
		fmt.Fprintf(&b, ",\n    %s = %s", clause.key, clause.value)
	}
	b.WriteString("\n);\n\n")
	if _, err := io.WriteString(out, b.String()); err != nil {
		return err
	}
	if rangeType.Comment != "" {
		if _, err := fmt.Fprintf(out, "COMMENT ON TYPE \"%s\".\"%s\" IS '%s';\n\n",
			escapeIdentifier(schema), escapeIdentifier(rangeType.Name), escapeSingleQuote(rangeType.Comment)); err != nil {
			return err
		}
	}
	return nil
}

func writeEnumComment(out io.Writer, schema string, enum *metadatapb.EnumTypeMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON TYPE "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(enum.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeSingleQuote(enum.Comment)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}

	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeMaterializedView(out io.Writer, schema string, view *metadatapb.MaterializedViewMetadata) error {
	if _, err := io.WriteString(out, `CREATE MATERIALIZED VIEW "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(view.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\""+formatWithClause(view.StorageParameters)+" AS \n"); err != nil {
		return err
	}
	if _, err := io.WriteString(out, strings.TrimRight(view.Definition, ";")); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\n  WITH NO DATA;\n\n"); err != nil {
		return err
	}

	for _, index := range view.Indexes {
		if err := writeIndex(out, schema, view.Name, index, false); err != nil {
			return err
		}
	}

	if len(view.Comment) > 0 {
		if err := writeMaterializedViewComment(out, schema, view); err != nil {
			return err
		}
	}
	for _, column := range view.Columns {
		if len(column.Comment) > 0 {
			if err := writeColumnComment(out, schema, view.Name, column); err != nil {
				return err
			}
		}
	}

	return nil
}

func writeMaterializedViewComment(out io.Writer, schema string, view *metadatapb.MaterializedViewMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON MATERIALIZED VIEW "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(view.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeSingleQuote(view.Comment)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}

	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeView(out io.Writer, schema string, view *metadatapb.ViewMetadata) error {
	if _, err := io.WriteString(out, `CREATE VIEW "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(view.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\" AS \n"); err != nil {
		return err
	}
	definition := view.Definition
	if view.CheckOption != "" {
		definition = strings.TrimRight(definition, " \t\n;") + "\n  WITH " + view.CheckOption + " CHECK OPTION;"
	}
	if _, err := io.WriteString(out, definition); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\n\n"); err != nil {
		return err
	}

	if len(view.Comment) > 0 {
		if err := writeViewComment(out, schema, view); err != nil {
			return err
		}
	}
	for _, column := range view.Columns {
		if len(column.Comment) > 0 {
			if err := writeColumnComment(out, schema, view.Name, column); err != nil {
				return err
			}
		}
	}

	return nil
}

func writeViewComment(out io.Writer, schema string, view *metadatapb.ViewMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON VIEW "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(view.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeSingleQuote(view.Comment)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}

	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeRules(out io.Writer, _ string, _ string, rules []*metadatapb.RuleMetadata) error {
	for _, rule := range rules {
		// Write the full rule definition
		if _, err := io.WriteString(out, rule.Definition); err != nil {
			return err
		}
		if _, err := io.WriteString(out, "\n\n"); err != nil {
			return err
		}
	}
	return nil
}

// objectIDSeparator joins schema + object into a map/graph key. NUL cannot
// legally appear in a PostgreSQL identifier, so this avoids ambiguity when
// either half itself contains a dot (e.g. a table literally named "a.b").
const objectIDSeparator = "\x00"

func getSchemaNameFromID(id string) string {
	if schema, _, ok := strings.Cut(id, objectIDSeparator); ok {
		return schema
	}
	return ""
}

func writeColumnIdentityGeneration(out io.Writer, schema string, generationTypes metadatapb.ColumnMetadata_IdentityGeneration, sequence *metadatapb.SequenceMetadata) error {
	if _, err := io.WriteString(out, `ALTER TABLE "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(sequence.OwnerTable)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" ALTER COLUMN "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(sequence.OwnerColumn)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" ADD GENERATED `); err != nil {
		return err
	}
	if generationTypes == metadatapb.ColumnMetadata_ALWAYS {
		if _, err := io.WriteString(out, "ALWAYS "); err != nil {
			return err
		}
	} else {
		if _, err := io.WriteString(out, "BY DEFAULT "); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, "AS IDENTITY (\n"); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "    SEQUENCE NAME \""); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(sequence.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\"\n"); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "    START WITH "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, sequence.Start); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\n    INCREMENT BY "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, sequence.Increment); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\n    MINVALUE "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, sequence.MinValue); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\n    MAXVALUE "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, sequence.MaxValue); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\n    CACHE "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, sequence.CacheSize); err != nil {
		return err
	}
	if sequence.Cycle {
		if _, err := io.WriteString(out, "\n    CYCLE"); err != nil {
			return err
		}
	}
	_, err := io.WriteString(out, "\n);\n\n")
	return err
}

func writeCreateSequence(out io.Writer, schema string, sequence *metadatapb.SequenceMetadata) error {
	create := `CREATE SEQUENCE "`
	if sequence.Unlogged {
		create = `CREATE UNLOGGED SEQUENCE "`
	}
	if _, err := io.WriteString(out, create); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(sequence.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\"\n    "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "AS "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, sequence.DataType); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\n	START WITH "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, sequence.Start); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\n	INCREMENT BY "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, sequence.Increment); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\n	MINVALUE "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, sequence.MinValue); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\n	MAXVALUE "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, sequence.MaxValue); err != nil {
		return err
	}
	if sequence.CacheSize != "" {
		if _, err := io.WriteString(out, "\n	CACHE "); err != nil {
			return err
		}
		if _, err := io.WriteString(out, sequence.CacheSize); err != nil {
			return err
		}
	}
	if sequence.Cycle {
		if _, err := io.WriteString(out, "\n	CYCLE"); err != nil {
			return err
		}
	} else {
		if _, err := io.WriteString(out, "\n	NO CYCLE"); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, ";\n\n"); err != nil {
		return err
	}

	if len(sequence.Comment) > 0 {
		if err := writeSequenceComment(out, schema, sequence); err != nil {
			return err
		}
	}

	return nil
}

func writeSequenceComment(out io.Writer, schema string, sequence *metadatapb.SequenceMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON SEQUENCE "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(sequence.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeSingleQuote(sequence.Comment)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}

	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeAlterSequenceOwnedBy(out io.Writer, schema string, sequence *metadatapb.SequenceMetadata) error {
	if _, err := io.WriteString(out, `ALTER SEQUENCE "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(sequence.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\" OWNED BY \""); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(sequence.OwnerTable)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(sequence.OwnerColumn)); err != nil {
		return err
	}
	_, err := io.WriteString(out, "\";\n\n")
	return err
}

// metadataFuncIdentity returns the unique identity for a function, preferring
// the full signature (name + parameter types) to support overloaded functions.
func metadataFuncIdentity(f *metadatapb.FunctionMetadata) string {
	if f.Signature != "" {
		return f.Signature
	}
	return f.Name
}

// addColumnFunctionEdges adds an edge from each user function a column's
// default or generation expression calls to the column's table, so the
// function is created first. A STORED generated column's expression and a
// column default are validated against their functions at CREATE TABLE time,
// and TopologicalSort otherwise orders a table before a function it needs
// whenever the table's id sorts first. Built-in functions and unparsable
// expressions add no edge.
//
// The call's exact overload is not resolved, so an edge is added for every
// function sharing the referenced name — except an overload that itself
// depends on this table (for example one taking the table's row type), which
// the referenced overload never is and which would make a cycle that drops
// the sort to its all-tables-then-all-functions fallback.
func addColumnFunctionEdges(graph *definitionGraph, functionMap map[string]*metadatapb.FunctionMetadata, functionIDsByName map[string][]string, schema string, table *metadatapb.TableMetadata) {
	addColumnFunctionEdgesTo(graph, functionMap, functionIDsByName, schema, table.Name, getObjectID(schema, table.Name), table.Columns)
}

// addColumnFunctionEdgesTo adds the edges for columns of a relation named
// relation that is written as targetID. A foreign partition is written by its
// parent, so its overload dependencies are checked against the partition while
// the edge points at the parent.
func addColumnFunctionEdgesTo(graph *definitionGraph, functionMap map[string]*metadatapb.FunctionMetadata, functionIDsByName map[string][]string, schema, relation, targetID string, columns []*metadatapb.ColumnMetadata) {
	for _, column := range columns {
		var exprs []string
		if column.Default != "" {
			exprs = append(exprs, column.Default)
		}
		if column.Generation != nil && column.Generation.Expression != "" {
			exprs = append(exprs, column.Generation.Expression)
		}
		for _, expr := range exprs {
			node, err := parseScalar("SELECT " + expr)
			if err != nil {
				continue
			}
			funcRefs, _, _ := collectExprDeps(node)
			for _, ref := range funcRefs {
				for _, funcID := range functionIDsByName[ref] {
					if functionDependsOnTable(functionMap[funcID], schema, relation) {
						continue
					}
					graph.AddEdge(funcID, targetID)
				}
			}
		}
	}
}

// checkExpressionForDependencies drops the constraint suffixes that are not
// part of the expression, so the rest parses as a SELECT.
func checkExpressionForDependencies(expression string) string {
	for {
		trimmed := strings.TrimSpace(expression)
		upper := strings.ToUpper(trimmed)
		switch {
		case strings.HasSuffix(upper, " NO INHERIT"):
			expression = trimmed[:len(trimmed)-len(" NO INHERIT")]
		case strings.HasSuffix(upper, " NOT VALID"):
			expression = trimmed[:len(trimmed)-len(" NOT VALID")]
		case strings.HasSuffix(upper, " NOT ENFORCED"):
			expression = trimmed[:len(trimmed)-len(" NOT ENFORCED")]
		default:
			return trimmed
		}
	}
}

// orderPartitionsForCreation orders a parent's partitions so a foreign
// partition whose column or CHECK names a sibling's row type follows it.
func orderPartitionsForCreation(parentSchema string, partitions []*metadatapb.TablePartitionMetadata, externalTables map[string]*metadatapb.ExternalTableMetadata) []*metadatapb.TablePartitionMetadata {
	if len(partitions) < 2 {
		return partitions
	}
	byID := make(map[string]*metadatapb.TablePartitionMetadata, len(partitions))
	ids := make([]string, 0, len(partitions))
	for _, partition := range partitions {
		id := getObjectID(partitionSchemaName(parentSchema, partition), partition.Name)
		byID[id] = partition
		ids = append(ids, id)
	}
	inDegree := make(map[string]int, len(ids))
	for _, id := range ids {
		inDegree[id] = 0
	}
	edges := make(map[string][]string)
	seen := make(map[string]bool)
	for _, id := range ids {
		externalTable := externalTables[id]
		if externalTable == nil {
			continue
		}
		for _, ref := range externalTableRelationTypeRefs(externalTable) {
			schema, name, ok := strings.Cut(ref, ".")
			if !ok {
				continue
			}
			names := []string{name}
			if strings.HasPrefix(name, "_") {
				names = append(names, name[1:])
			}
			for _, relationName := range names {
				targetID := getObjectID(schema, relationName)
				if _, ok := byID[targetID]; !ok || targetID == id {
					continue
				}
				key := targetID + "\x00" + id
				if !seen[key] {
					seen[key] = true
					edges[targetID] = append(edges[targetID], id)
					inDegree[id]++
				}
				break
			}
		}
	}
	if len(edges) == 0 {
		return partitions
	}
	var queue []string
	for _, id := range ids {
		if inDegree[id] == 0 {
			queue = append(queue, id)
		}
	}
	slices.Sort(queue)
	ordered := make([]*metadatapb.TablePartitionMetadata, 0, len(partitions))
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		ordered = append(ordered, byID[id])
		for _, next := range edges[id] {
			inDegree[next]--
			if inDegree[next] == 0 {
				queue = append(queue, next)
			}
		}
		slices.Sort(queue)
	}
	if len(ordered) != len(partitions) {
		return partitions
	}
	return ordered
}

func externalTableRelationTypeRefs(table *metadatapb.ExternalTableMetadata) []string {
	var refs []string
	addExpr := func(expression string) {
		if expression == "" {
			return
		}
		node, err := parseScalar("SELECT " + expression)
		if err != nil {
			return
		}
		_, _, typeRefs := collectExprDeps(node)
		refs = append(refs, typeRefs...)
	}
	for _, column := range table.Columns {
		refs = append(refs, column.Type)
		addExpr(column.Default)
		if column.Generation != nil {
			addExpr(column.Generation.Expression)
		}
	}
	for _, check := range table.CheckConstraints {
		addExpr(checkExpressionForDependencies(check.Expression))
	}
	return refs
}

// addRelationTypeEdges makes a relation follow the relation whose row type one
// of its columns uses. PostgreSQL row types are not composite types, so the
// type section does not create them; a foreign table can name another foreign
// table's row type, and the table that defines it must exist first.
func addRelationTypeEdges(graph *definitionGraph, foreignTableMap map[string]*metadatapb.ExternalTableMetadata, tableMap map[string]*metadatapb.TableMetadata, relationIDs map[string]bool, partitionParents map[string]string) {
	for _, id := range sortedMapIDs(foreignTableMap) {
		table := foreignTableMap[id]
		addRelationTypeEdgesFor(graph, id, table.Columns, table.CheckConstraints, relationIDs, partitionParents)
	}
	for _, id := range sortedMapIDs(tableMap) {
		table := tableMap[id]
		addRelationTypeEdgesFor(graph, id, table.Columns, table.CheckConstraints, relationIDs, partitionParents)
	}
}

func sortedMapIDs[V any](m map[string]V) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

func addRelationTypeEdgesFor(graph *definitionGraph, id string, columns []*metadatapb.ColumnMetadata, checks []*metadatapb.CheckConstraintMetadata, relationIDs map[string]bool, partitionParents map[string]string) {
	for _, column := range columns {
		addColumnRelationTypeEdges(graph, id, column, relationIDs, partitionParents)
	}
	for _, check := range checks {
		addCheckRelationTypeEdges(graph, id, check, relationIDs, partitionParents)
	}
}

func addColumnRelationTypeEdges(graph *definitionGraph, id string, column *metadatapb.ColumnMetadata, relationIDs map[string]bool, partitionParents map[string]string) {
	addTypeRefEdge(graph, id, column.Type, relationIDs, partitionParents)
	if column.Default != "" {
		addExprRelationTypeEdges(graph, id, column.Default, relationIDs, partitionParents)
	}
	if column.Generation != nil && column.Generation.Expression != "" {
		addExprRelationTypeEdges(graph, id, column.Generation.Expression, relationIDs, partitionParents)
	}
}

func addCheckRelationTypeEdges(graph *definitionGraph, id string, check *metadatapb.CheckConstraintMetadata, relationIDs map[string]bool, partitionParents map[string]string) {
	addExprRelationTypeEdges(graph, id, checkExpressionForDependencies(check.Expression), relationIDs, partitionParents)
}

func addExprRelationTypeEdges(graph *definitionGraph, id, expression string, relationIDs map[string]bool, partitionParents map[string]string) {
	node, err := parseScalar("SELECT " + expression)
	if err != nil {
		return
	}
	_, _, typeRefs := collectExprDeps(node)
	for _, typeRef := range typeRefs {
		addTypeRefEdge(graph, id, typeRef, relationIDs, partitionParents)
	}
}

func addTypeRefEdge(graph *definitionGraph, id, typeName string, relationIDs map[string]bool, partitionParents map[string]string) {
	schema, name, ok := parseQualifiedTypeIdent(typeName)
	if !ok {
		return
	}
	// An array of a row type is named _<relation>, as in public._z.
	names := []string{name}
	if strings.HasPrefix(name, "_") {
		names = append(names, name[1:])
	}
	for _, relationName := range names {
		dependencyID := getObjectID(schema, relationName)
		if parentID, ok := partitionParents[dependencyID]; ok {
			dependencyID = parentID
		}
		if dependencyID == id {
			return
		}
		if relationIDs[dependencyID] {
			graph.AddEdge(dependencyID, id)
			return
		}
	}
}

// addPartitionRelationTypeEdges adds the relation-type edges of a foreign
// partition's columns and checks to the parent that creates the partition.
func addPartitionRelationTypeEdges(graph *definitionGraph, externalTables map[string]*metadatapb.ExternalTableMetadata, partitionParents map[string]string, relationIDs map[string]bool) {
	for _, id := range sortedMapIDs(externalTables) {
		table := externalTables[id]
		parentID, ok := partitionParents[id]
		if !ok {
			continue
		}
		for _, column := range table.Columns {
			addColumnRelationTypeEdges(graph, parentID, column, relationIDs, partitionParents)
		}
		for _, check := range table.CheckConstraints {
			addCheckRelationTypeEdges(graph, parentID, check, relationIDs, partitionParents)
		}
	}
}

// addCheckFunctionEdges adds an edge from each user function a check expression
// calls to the relation that states the check, so the function exists first.
func addCheckFunctionEdges(graph *definitionGraph, functionMap map[string]*metadatapb.FunctionMetadata, functionIDsByName map[string][]string, schema, table string, checks []*metadatapb.CheckConstraintMetadata) {
	addCheckFunctionEdgesTo(graph, functionMap, functionIDsByName, schema, table, getObjectID(schema, table), checks)
}

func addCheckFunctionEdgesTo(graph *definitionGraph, functionMap map[string]*metadatapb.FunctionMetadata, functionIDsByName map[string][]string, schema, relation, targetID string, checks []*metadatapb.CheckConstraintMetadata) {
	for _, check := range checks {
		node, err := parseScalar("SELECT " + checkExpressionForDependencies(check.Expression))
		if err != nil {
			continue
		}
		funcRefs, _, _ := collectExprDeps(node)
		for _, ref := range funcRefs {
			for _, funcID := range functionIDsByName[ref] {
				if functionDependsOnTable(functionMap[funcID], schema, relation) {
					continue
				}
				graph.AddEdge(funcID, targetID)
			}
		}
	}
}

// functionDependsOnTable reports whether function lists (schema, table) among
// its dependency tables.
func functionDependsOnTable(function *metadatapb.FunctionMetadata, schema, table string) bool {
	if function == nil {
		return false
	}
	for _, dependency := range function.DependencyTables {
		if dependency.Schema == schema && dependency.Table == table {
			return true
		}
	}
	return false
}

// collectExternalTables indexes every foreign table by object ID.
func collectExternalTables(schemas []*metadatapb.SchemaMetadata) map[string]*metadatapb.ExternalTableMetadata {
	externalTables := make(map[string]*metadatapb.ExternalTableMetadata)
	for _, schema := range schemas {
		for _, externalTable := range schema.ExternalTables {
			externalTables[getObjectID(schema.Name, externalTable.Name)] = externalTable
		}
	}
	return externalTables
}

// collectForeignPartitionIDs names the foreign tables that a table's partition
// list also holds, so they are rendered with their parent rather than twice.
func collectForeignPartitionIDs(schemas []*metadatapb.SchemaMetadata, externalTables map[string]*metadatapb.ExternalTableMetadata) map[string]bool {
	ids := make(map[string]bool)
	for _, schema := range schemas {
		for _, table := range schema.Tables {
			walkPartitions(schema.Name, table.Partitions, func(partitionSchema string, partition *metadatapb.TablePartitionMetadata) {
				id := getObjectID(partitionSchema, partition.Name)
				if externalTables[id] != nil {
					ids[id] = true
				}
			})
		}
	}
	return ids
}

// collectPartitionParents maps a partition's ID to the table that creates and
// attaches it, so a consumer of the partition waits for the parent rather than
// for a node of its own.
func collectPartitionParents(schemas []*metadatapb.SchemaMetadata) map[string]string {
	parents := make(map[string]string)
	for _, schema := range schemas {
		for _, table := range schema.Tables {
			parentID := getObjectID(schema.Name, table.Name)
			walkPartitions(schema.Name, table.Partitions, func(partitionSchema string, partition *metadatapb.TablePartitionMetadata) {
				parents[getObjectID(partitionSchema, partition.Name)] = parentID
			})
		}
	}
	return parents
}

func walkPartitions(schema string, partitions []*metadatapb.TablePartitionMetadata, visit func(string, *metadatapb.TablePartitionMetadata)) {
	for _, partition := range partitions {
		partitionSchema := partitionSchemaName(schema, partition)
		visit(partitionSchema, partition)
		walkPartitions(partitionSchema, partition.Subpartitions, visit)
	}
}

// addFunctionNameEdges makes every function a name resolves to precede node.
// regproc writes a name that needs quoting quoted, so the map's unquoted keys
// are tried too.
func addFunctionNameEdges(graph *definitionGraph, functionMap map[string]*metadatapb.FunctionMetadata, functionIDsByName map[string][]string, name string, expectedArgs []string, node string) {
	if name == "" {
		return
	}
	seen := make(map[string]bool)
	for _, key := range functionNameKeys(name) {
		for _, functionID := range functionIDsByName[key] {
			if seen[functionID] {
				continue
			}
			if !functionSignatureMatches(functionMap[functionID], expectedArgs) {
				continue
			}
			seen[functionID] = true
			graph.AddEdge(functionID, node)
		}
	}
}

// functionSignatureMatches reports whether a function's identity arguments are
// the ones a handler or validator has. A function map from a snapshot without
// a signature matches nothing, so only the function the catalog can name is
// ordered.
func functionSignatureMatches(function *metadatapb.FunctionMetadata, expected []string) bool {
	if function == nil {
		return false
	}
	return routineSignatureMatches(function.Name, function.Signature, expected)
}

// routineSignatureMatches reports whether a routine signature as sync writes
// it, name(identity arguments), takes the expected input argument types.
func routineSignatureMatches(name, signature string, expected []string) bool {
	if signature == "" {
		return false
	}
	args, ok := signatureArguments(signature, name)
	if !ok {
		return false
	}
	actual := inputSignatureArguments(splitSignatureArguments(args))
	if len(actual) != len(expected) {
		return false
	}
	for i := range actual {
		if !signatureArgumentMatches(actual[i], expected[i]) {
			return false
		}
	}
	return true
}

// signatureArgumentMatches reports whether an argument states the expected
// type. pg_get_function_identity_arguments may keep an argument's name and
// mode, so the whole argument and each suffix after a top-level space are
// candidates; a quoted name's spaces are not boundaries.
func signatureArgumentMatches(arg, expected string) bool {
	expected = normalizeSignatureType(expected)
	for i := 0; ; {
		if normalizeSignatureType(arg[i:]) == expected {
			return true
		}
		next := nextSignatureSpace(arg, i)
		if next < 0 {
			return false
		}
		i = next + 1
	}
}

func nextSignatureSpace(arg string, start int) int {
	inQuote := false
	for i := start; i < len(arg); i++ {
		switch arg[i] {
		case '"':
			if inQuote && i+1 < len(arg) && arg[i+1] == '"' {
				i++
				continue
			}
			inQuote = !inQuote
		case ' ', '\t':
			if !inQuote {
				return i
			}
		}
	}
	return -1
}

// signatureArguments returns the text between a signature's argument-list
// parentheses. The function name may itself contain a quoted parenthesis.
func signatureArguments(signature, name string) (string, bool) {
	// getFunctions builds the signature as name(arguments), so a name that
	// itself ends in a parenthesis still has its argument list right after it.
	if name != "" && strings.HasPrefix(signature, name) {
		rest := signature[len(name):]
		if strings.HasPrefix(rest, "(") && strings.HasSuffix(rest, ")") {
			return rest[1 : len(rest)-1], true
		}
	}
	inQuote := false
	for i := 0; i < len(signature); i++ {
		switch signature[i] {
		case '"':
			if inQuote && i+1 < len(signature) && signature[i+1] == '"' {
				i++
				continue
			}
			inQuote = !inQuote
		case '(':
			if inQuote {
				continue
			}
			close := strings.LastIndex(signature, ")")
			if close < i {
				return "", false
			}
			return signature[i+1 : close], true
		}
	}
	return "", false
}

// inputSignatureArguments drops OUT-only parameters, which do not take part in
// resolving the function a wrapper names.
func inputSignatureArguments(args []string) []string {
	out := args[:0]
	for _, arg := range args {
		if signatureArgumentMode(arg) == "OUT" {
			continue
		}
		out = append(out, arg)
	}
	return out
}

func signatureArgumentMode(arg string) string {
	i := 0
	for i < len(arg) && (arg[i] == ' ' || arg[i] == '\t') {
		i++
	}
	j := i
	for j < len(arg) && arg[j] != ' ' && arg[j] != '\t' && arg[j] != '(' && arg[j] != '"' {
		j++
	}
	return strings.ToUpper(arg[i:j])
}

func splitSignatureArguments(args string) []string {
	args = strings.TrimSpace(args)
	if args == "" {
		return nil
	}
	var parts []string
	depth := 0
	start := 0
	inQuote := false
	for i := 0; i < len(args); i++ {
		if inQuote {
			if args[i] != '"' {
				continue
			}
			if i+1 < len(args) && args[i+1] == '"' {
				i++
				continue
			}
			inQuote = false
			continue
		}
		switch args[i] {
		case '"':
			inQuote = true
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, args[start:i])
				start = i + 1
			}
		}
	}
	return append(parts, args[start:])
}

func normalizeSignatureType(t string) string {
	t = strings.TrimSpace(t)
	t = strings.ReplaceAll(t, "pg_catalog.", "")
	return strings.ReplaceAll(t, " ", "")
}

// functionNameKeys is a SQL-qualified name's unquoted forms: its qualified name
// and its bare name. regproc writes app."MyHandler" where the function map holds
// app.MyHandler.
func functionNameKeys(name string) []string {
	parts, ok := splitQualifiedIdentifier(name)
	if !ok {
		return []string{name}
	}
	if len(parts) == 1 {
		return parts
	}
	return []string{strings.Join(parts, ".")}
}

func splitQualifiedIdentifier(name string) ([]string, bool) {
	var parts []string
	var b strings.Builder
	inQuote := false
	for i := 0; i < len(name); i++ {
		c := name[i]
		if inQuote {
			if c != '"' {
				b.WriteByte(c)
				continue
			}
			if i+1 < len(name) && name[i+1] == '"' {
				b.WriteByte('"')
				i++
				continue
			}
			inQuote = false
			continue
		}
		switch c {
		case '"':
			inQuote = true
		case '.':
			parts = append(parts, b.String())
			b.Reset()
		case ' ', '\t':
		default:
			b.WriteByte(c)
		}
	}
	if inQuote {
		return nil, false
	}
	return append(parts, b.String()), true
}

// addForeignPartitionEdges makes the functions a foreign partition's columns
// call, and its server, precede the parent table that creates the partition.
func addForeignPartitionEdges(graph *definitionGraph, functionMap map[string]*metadatapb.FunctionMetadata, functionIDsByName map[string][]string, schema string, table *metadatapb.TableMetadata, externalTables map[string]*metadatapb.ExternalTableMetadata, serverIDsByName map[string]string) {
	parentID := getObjectID(schema, table.Name)
	walkPartitions(schema, table.Partitions, func(partitionSchema string, partition *metadatapb.TablePartitionMetadata) {
		externalTable := externalTables[getObjectID(partitionSchema, partition.Name)]
		if externalTable == nil {
			return
		}
		addColumnFunctionEdgesTo(graph, functionMap, functionIDsByName, partitionSchema, partition.Name, parentID, externalTable.Columns)
		addCheckFunctionEdgesTo(graph, functionMap, functionIDsByName, partitionSchema, partition.Name, parentID, externalTable.CheckConstraints)
		if serverID := serverIDsByName[externalTable.ExternalServerName]; serverID != "" {
			graph.AddEdge(serverID, parentID)
		}
	})
}

func getObjectID(schema string, object string) string {
	var buf strings.Builder
	_, _ = buf.WriteString(schema)
	_, _ = buf.WriteString(objectIDSeparator)
	_, _ = buf.WriteString(object)
	return buf.String()
}

// writeColumnDefinition writes one column of a relation, after the separator
// that begins its line: its name, type, collation, generation or default, and
// nullability.
func writeColumnDefinition(out io.Writer, column *metadatapb.ColumnMetadata, notNull notNullStyle) error {
	if _, err := io.WriteString(out, `"`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(column.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" `); err != nil {
		return err
	}

	if _, err := io.WriteString(out, column.Type); err != nil {
		return err
	}

	// A foreign table's column options map its name for the wrapper.
	if err := writeForeignOptions(out, column.Options); err != nil {
		return err
	}

	// A user-defined collation is written with its schema: the dump restores
	// under an empty search_path, so its bare name reaches only the collations
	// pg_catalog holds.
	if column.Collation != "" {
		if column.CollationSchema != "" {
			if _, err := fmt.Fprintf(out, ` COLLATE "%s"."%s"`, escapeIdentifier(column.CollationSchema), escapeIdentifier(column.Collation)); err != nil {
				return err
			}
		} else if _, err := fmt.Fprintf(out, ` COLLATE "%s"`, escapeIdentifier(column.Collation)); err != nil {
			return err
		}
	}

	// A generated column carries its expression in place of a default.
	if column.Generation != nil {
		storage := "STORED"
		if column.Generation.Type == metadatapb.GenerationMetadata_TYPE_VIRTUAL {
			storage = "VIRTUAL"
		}
		if _, err := fmt.Fprintf(out, " GENERATED ALWAYS AS (%s) %s", column.Generation.Expression, storage); err != nil {
			return err
		}
	} else if column.Default != "" {
		if _, err := io.WriteString(out, ` DEFAULT `); err != nil {
			return err
		}
		if _, err := io.WriteString(out, column.Default); err != nil {
			return err
		}
	}

	_, err := io.WriteString(out, notNull.columnClause(column))
	return err
}

// notNullStyle is how a table's definition writes its columns' NOT NULL
// constraints. table is the table's name; keys are the columns a key the
// definition adds after the table covers. A partition's columns are its
// parent's, whose constraints the partition does not hold: legacy writes them
// as a snapshot without constraint names reads.
type notNullStyle struct {
	table  string
	keys   map[string]bool
	legacy bool
}

// columnClause is the NOT NULL column clause of column, as pg_dump 18 writes
// it (dumpTableSchema): CONSTRAINT and the name unless it is the default one,
// and NO INHERIT. A constraint the table only inherits is left to INHERITS,
// and a NOT VALID one to writeNotValidNotNulls after the table, since CREATE
// TABLE validates what it declares. A key's column takes its NO INHERIT once
// the key is added (writeNoInheritKeyNotNulls): ADD PRIMARY KEY refuses a NO
// INHERIT constraint (55000). A snapshot that records no constraint name, or
// synced before PostgreSQL 18, writes a bare NOT NULL.
func (s notNullStyle) columnClause(column *metadatapb.ColumnMetadata) string {
	if column.Nullable {
		return ""
	}
	name := column.NotNullConstraintName
	if name == "" || s.legacy {
		return " NOT NULL"
	}
	if column.NotNullInherited || column.NotNullNotValidated {
		return ""
	}
	return notNullConstraintClause(s.table, column, " NOT NULL", column.NotNullNoInherit && !s.keys[column.Name])
}

// notNullConstraintClause writes body (" NOT NULL" or " NOT NULL col") named
// as column's constraint is, unless the name is the default the table gives
// it, with NO INHERIT when noInherit.
func notNullConstraintClause(table string, column *metadatapb.ColumnMetadata, body string, noInherit bool) string {
	clause := body
	if name := column.NotNullConstraintName; name != "" && name != makePGObjectName(table, column.Name, "not_null") {
		clause = fmt.Sprintf(` CONSTRAINT "%s"%s`, escapeIdentifier(name), body)
	}
	if noInherit {
		clause += " NO INHERIT"
	}
	return clause
}

// ownNotNullsOfInheritedColumns are the table constraints a table's CREATE
// TABLE writes for the columns it only inherits but whose NOT NULL
// constraint is its own, as pg_dump 18 does: [CONSTRAINT name] NOT NULL col,
// syntax PostgreSQL 18 added. The column itself comes from INHERITS. A NOT
// VALID one is added after the table. named writes a default name too, as
// SDL names every table constraint. A restore script, which has ALTER TABLE,
// leaves out the ones writeInheritedColumnChanges sets in the syntax
// PostgreSQL 12 to 17 take (setNotNullKeepsName); SDL has no ALTER TABLE for
// them, and declaring the column instead would make it the table's own
// (attislocal), another schema.
func ownNotNullsOfInheritedColumns(table *metadatapb.TableMetadata, declared []*metadatapb.ColumnMetadata, tables map[string]*metadatapb.TableMetadata, named bool) []string {
	written := make(map[string]bool, len(declared))
	for _, column := range declared {
		written[column.Name] = true
	}
	var clauses []string
	for _, column := range table.Columns {
		if written[column.Name] || column.Nullable || column.NotNullConstraintName == "" || column.NotNullInherited || column.NotNullNotValidated {
			continue
		}
		body := fmt.Sprintf(` NOT NULL "%s"`, escapeIdentifier(column.Name))
		switch {
		case named:
			clauses = append(clauses, namedNotNullConstraint(column, body, column.NotNullNoInherit))
		case setNotNullKeepsName(table, column, tables):
		default:
			clauses = append(clauses, strings.TrimPrefix(notNullConstraintClause(table.Name, column, body, column.NotNullNoInherit), " "))
		}
	}
	return clauses
}

// setNotNullKeepsName reports whether ALTER TABLE ONLY ... ALTER COLUMN ...
// SET NOT NULL, which PostgreSQL 12 to 17 take, makes the NOT NULL
// constraint a table holds as its own on a column it only inherits: valid,
// inheritable, and under the name PostgreSQL 18 gives it. 18 makes the
// constraint the column inherits the table's own, under the name it has,
// which the first parent holding an inheritable one gives (MergeAttributes);
// where no parent does, it adds one under the table's default name. Where a
// parent is not in tables, as for a table's definition on its own, the name
// the statement makes is not known, and it reports false: a child's own
// constraint under its default name may be one on a column its parent
// leaves nullable or one over its parent's, and one under its parent's
// default name may have outlived the parent's.
//
// pg: src/backend/commands/tablecmds.c — ATExecSetNotNull
func setNotNullKeepsName(table *metadatapb.TableMetadata, column *metadatapb.ColumnMetadata, tables map[string]*metadatapb.TableMetadata) bool {
	if column.Nullable || column.NotNullConstraintName == "" || column.NotNullInherited || column.NotNullNoInherit || column.NotNullNotValidated {
		return false
	}
	name, known, plain := inheritedNotNullName(table.Inherits, column.Name, tables)
	switch {
	case !plain || !known:
		return false
	case name == "":
		return column.NotNullConstraintName == makePGObjectName(table.Name, column.Name, "not_null")
	default:
		return column.NotNullConstraintName == name
	}
}

// inheritedNotNullName is the name of the NOT NULL constraint a table takes
// on the column from the first of its parents that holds an inheritable one,
// "" for none. known is false when a parent is not in tables, or records no
// constraint names. plain is false when the parent's constraint is NOT
// VALID, which SET NOT NULL does not leave as it is.
func inheritedNotNullName(parents []*metadatapb.DependencyTable, name string, tables map[string]*metadatapb.TableMetadata) (constraint string, known, plain bool) {
	for _, parent := range parents {
		table, ok := tables[getObjectID(parent.Schema, parent.Table)]
		if !ok {
			return "", false, true
		}
		for _, column := range table.Columns {
			if column.Name != name || column.Nullable || column.NotNullNoInherit {
				continue
			}
			if column.NotNullNotValidated {
				return "", false, false
			}
			if column.NotNullConstraintName == "" {
				return "", false, true
			}
			return column.NotNullConstraintName, true, true
		}
	}
	return "", true, true
}

// namedNotNullConstraint is a NOT NULL table constraint with its name,
// default or not: CONSTRAINT name NOT NULL col [NO INHERIT].
func namedNotNullConstraint(column *metadatapb.ColumnMetadata, body string, noInherit bool) string {
	clause := fmt.Sprintf(`CONSTRAINT "%s"%s`, escapeIdentifier(column.NotNullConstraintName), body)
	if noInherit {
		clause += " NO INHERIT"
	}
	return clause
}

// keyColumns are the columns of the primary key among a table's or a
// partition's indexes.
func keyColumns(indexes []*metadatapb.IndexMetadata) map[string]bool {
	keys := make(map[string]bool)
	for _, index := range indexes {
		if !index.Primary {
			continue
		}
		for _, expression := range index.Expressions {
			keys[unquoteIdent(expression)] = true
		}
	}
	return keys
}

// writeNotValidNotNulls adds the NOT VALID NOT NULL constraints of a table's
// columns (PostgreSQL 18) after the table, as pg_dump 18 does: CREATE TABLE
// validates the constraints it declares. alter is ALTER TABLE or ALTER
// FOREIGN TABLE. One the table only inherits comes with its parent's.
//
// pg: src/bin/pg_dump/pg_dump.c — dumpConstraint (an invalid not-null)
func writeNotValidNotNulls(out io.Writer, alter, schema, table string, columns []*metadatapb.ColumnMetadata) error {
	for _, column := range columns {
		if column.Nullable || column.NotNullConstraintName == "" || !column.NotNullNotValidated || column.NotNullInherited {
			continue
		}
		noInherit := ""
		if column.NotNullNoInherit {
			noInherit = " NO INHERIT"
		}
		if _, err := fmt.Fprintf(out, "%s \"%s\".\"%s\" ADD CONSTRAINT \"%s\" NOT NULL \"%s\"%s NOT VALID;\n\n",
			alter, escapeIdentifier(schema), escapeIdentifier(table), escapeIdentifier(column.NotNullConstraintName), escapeIdentifier(column.Name), noInherit); err != nil {
			return err
		}
	}
	return nil
}

// writeNoInheritKeyNotNulls makes NO INHERIT the NOT NULL constraints of the
// key columns columnClause wrote inheritable, once the key exists.
func writeNoInheritKeyNotNulls(out io.Writer, schema string, table *metadatapb.TableMetadata) error {
	keys := keyColumns(table.Indexes)
	for _, column := range table.Columns {
		if !keys[column.Name] || column.Nullable || column.NotNullConstraintName == "" || !column.NotNullNoInherit || column.NotNullNotValidated || column.NotNullInherited {
			continue
		}
		if _, err := fmt.Fprintf(out, "ALTER TABLE \"%s\".\"%s\" ALTER CONSTRAINT \"%s\" NO INHERIT;\n\n",
			escapeIdentifier(schema), escapeIdentifier(table.Name), escapeIdentifier(column.NotNullConstraintName)); err != nil {
			return err
		}
	}
	return nil
}

func writeCreateTable(out io.Writer, schema string, tableName string, unlogged bool, columns []*metadatapb.ColumnMetadata, checks []*metadatapb.CheckConstraintMetadata, excludes []*metadatapb.ExcludeConstraintMetadata, notNull notNullStyle, notNullConstraints []string) error {
	create := `CREATE TABLE "`
	if unlogged {
		create = `CREATE UNLOGGED TABLE "`
	}
	if _, err := io.WriteString(out, create); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(tableName)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" (`); err != nil {
		return err
	}

	// first tracks whether we've written any element inside the parens yet so
	// the leading comma on constraints is suppressed when there are no columns
	// (e.g. tables that only carry CHECK constraints).
	first := true
	writeItemSep := func() error {
		if first {
			first = false
			_, err := io.WriteString(out, "\n    ")
			return err
		}
		_, err := io.WriteString(out, ",\n    ")
		return err
	}

	for _, column := range columns {
		if err := writeItemSep(); err != nil {
			return err
		}
		if err := writeColumnDefinition(out, column, notNull); err != nil {
			return err
		}
	}

	for _, constraint := range notNullConstraints {
		if err := writeItemSep(); err != nil {
			return err
		}
		if _, err := io.WriteString(out, constraint); err != nil {
			return err
		}
	}

	for _, check := range checks {
		if isNotValidCheck(check) {
			continue
		}
		if err := writeItemSep(); err != nil {
			return err
		}
		_, _ = io.WriteString(out, `CONSTRAINT "`)
		_, _ = io.WriteString(out, escapeIdentifier(check.Name))
		_, _ = io.WriteString(out, `" CHECK `)
		_, _ = io.WriteString(out, check.Expression)
	}

	for _, exclude := range excludes {
		if err := writeItemSep(); err != nil {
			return err
		}
		_, _ = io.WriteString(out, `CONSTRAINT "`)
		_, _ = io.WriteString(out, escapeIdentifier(exclude.Name))
		_, _ = io.WriteString(out, `" `)
		_, _ = io.WriteString(out, exclude.Expression) // Already includes "EXCLUDE USING ..."
	}

	_, err := io.WriteString(out, "\n)")
	return err
}

// declaredColumns leaves out the columns a table has only from the tables it
// inherits from, which INHERITS creates, unless its parents' defaults for one
// have come to differ: INHERITS refuses such a column unless the table
// declares it.
func declaredColumns(table *metadatapb.TableMetadata, tables map[string]*metadatapb.TableMetadata) []*metadatapb.ColumnMetadata {
	var columns []*metadatapb.ColumnMetadata
	for _, column := range table.Columns {
		if column.Inherited && len(table.Inherits) > 0 && !parentDefaultsConflict(table.Inherits, column.Name, tables) {
			continue
		}
		columns = append(columns, withoutInheritedDefault(table, column, tables))
	}
	return columns
}

// withoutInheritedDefault states a declared column's lack of a default as
// DEFAULT NULL where a parent has one: a declaration without a default takes
// the parent's.
func withoutInheritedDefault(table *metadatapb.TableMetadata, column *metadatapb.ColumnMetadata, tables map[string]*metadatapb.TableMetadata) *metadatapb.ColumnMetadata {
	if column.Default != "" || column.Generation != nil || isIdentityColumn(column) || len(table.Inherits) == 0 {
		return column
	}
	if parentDefault, _, _ := inheritedColumnProperties(table.Inherits, column.Name, tables); parentDefault == "" {
		return column
	}
	column = proto.CloneOf(column)
	column.Default = "NULL"
	return column
}

// parentDefaultsConflict reports whether two parents in tables give the
// column different defaults or generation expressions.
func parentDefaultsConflict(parents []*metadatapb.DependencyTable, name string, tables map[string]*metadatapb.TableMetadata) bool {
	seen := false
	var first string
	for _, parent := range parents {
		table, ok := tables[getObjectID(parent.Schema, parent.Table)]
		if !ok {
			continue
		}
		for _, column := range table.Columns {
			if column.Name != name {
				continue
			}
			value := column.Default
			if column.Generation != nil {
				value = "generated " + column.Generation.Expression
			}
			if seen && value != first {
				return true
			}
			seen, first = true, value
		}
	}
	return false
}

// localChecks leaves out the checks a table has only from the tables it
// inherits from.
func localChecks(checks []*metadatapb.CheckConstraintMetadata) []*metadatapb.CheckConstraintMetadata {
	return slices.DeleteFunc(slices.Clone(checks), func(c *metadatapb.CheckConstraintMetadata) bool { return c.Inherited })
}

func writeInheritsClause(out io.Writer, parents []*metadatapb.DependencyTable) error {
	if len(parents) == 0 {
		return nil
	}
	names := make([]string, 0, len(parents))
	for _, parent := range parents {
		names = append(names, fmt.Sprintf(`"%s"."%s"`, escapeIdentifier(parent.Schema), escapeIdentifier(parent.Table)))
	}
	_, err := fmt.Fprintf(out, " INHERITS (%s)", strings.Join(names, ", "))
	return err
}

// writeInheritedColumnChanges restores what a table changed on a column it
// only inherits, as pg_dump does: INHERITS gives the column its parents'
// default and NOT NULL.
func writeInheritedColumnChanges(out io.Writer, schema string, table *metadatapb.TableMetadata, tables map[string]*metadatapb.TableMetadata) error {
	for _, column := range table.Columns {
		if !column.Inherited || isIdentityColumn(column) || parentDefaultsConflict(table.Inherits, column.Name, tables) {
			continue
		}
		parentDefault, parentNotNull, known := inheritedColumnProperties(table.Inherits, column.Name, tables)
		alter := fmt.Sprintf(`ALTER TABLE ONLY "%s"."%s" ALTER COLUMN "%s"`, escapeIdentifier(schema), escapeIdentifier(table.Name), escapeIdentifier(column.Name))
		switch {
		case column.Generation != nil:
			// The parent's generation comes with the column, unless the table
			// changed it (PostgreSQL 17's SET EXPRESSION).
			if expr := parentGeneration(table.Inherits, column.Name, tables); expr != "" && expr != column.Generation.Expression {
				if _, err := fmt.Fprintf(out, "%s SET EXPRESSION AS (%s);\n\n", alter, column.Generation.Expression); err != nil {
					return err
				}
			}
		case column.Default != "" && (!known || column.Default != parentDefault):
			if _, err := fmt.Fprintf(out, "%s SET DEFAULT %s;\n\n", alter, column.Default); err != nil {
				return err
			}
		case column.Default == "" && (!known || parentDefault != ""):
			if _, err := fmt.Fprintf(out, "%s DROP DEFAULT;\n\n", alter); err != nil {
				return err
			}
		default:
		}
		// A NOT NULL constraint the snapshot names comes from INHERITS, is
		// written in the CREATE TABLE (ownNotNullsOfInheritedColumns), or is
		// set here in the syntax PostgreSQL 12 to 17 take, which states it
		// on PostgreSQL 18 (setNotNullKeepsName).
		if !column.Nullable && column.NotNullConstraintName == "" && (!known || !parentNotNull) || setNotNullKeepsName(table, column, tables) {
			if _, err := fmt.Fprintf(out, "%s SET NOT NULL;\n\n", alter); err != nil {
				return err
			}
		}
	}
	return nil
}

// parentGeneration is the generation expression the first parent in tables
// that has the column gives it.
func parentGeneration(parents []*metadatapb.DependencyTable, name string, tables map[string]*metadatapb.TableMetadata) string {
	for _, parent := range parents {
		if table, ok := tables[getObjectID(parent.Schema, parent.Table)]; ok {
			for _, column := range table.Columns {
				if column.Name == name && column.Generation != nil {
					return column.Generation.Expression
				}
			}
		}
	}
	return ""
}

// inheritedColumnProperties is the default and NOT NULL a column takes from
// the parents that have it. known is false when a parent is not in tables.
func inheritedColumnProperties(parents []*metadatapb.DependencyTable, name string, tables map[string]*metadatapb.TableMetadata) (defaultExpr string, notNull, known bool) {
	for _, parent := range parents {
		table, ok := tables[getObjectID(parent.Schema, parent.Table)]
		if !ok {
			return "", false, false
		}
		for _, column := range table.Columns {
			if column.Name != name {
				continue
			}
			if defaultExpr == "" {
				defaultExpr = column.Default
			}
			notNull = notNull || !column.Nullable
		}
	}
	return defaultExpr, notNull, true
}

// isNotValidCheck reports whether a CHECK was added NOT VALID. CREATE TABLE
// validates every constraint it declares, so such a CHECK is added after it.
func isNotValidCheck(check *metadatapb.CheckConstraintMetadata) bool {
	return strings.HasSuffix(strings.ToUpper(strings.TrimSpace(check.Expression)), " NOT VALID")
}

// isNotEnforcedCheck reports whether a CHECK is NOT ENFORCED (PostgreSQL
// 18), which sync records both in its flag and at the end of its expression,
// as pg_get_constraintdef writes it. Such a CHECK is not valid either, and
// CREATE TABLE keeps it so.
func isNotEnforcedCheck(check *metadatapb.CheckConstraintMetadata) bool {
	return check.GetNotEnforced() || strings.HasSuffix(strings.ToUpper(strings.TrimSpace(check.GetExpression())), " NOT ENFORCED")
}

func writeNotValidChecks(out io.Writer, schema, table string, checks []*metadatapb.CheckConstraintMetadata) error {
	for _, check := range checks {
		if !isNotValidCheck(check) {
			continue
		}
		if _, err := fmt.Fprintf(out, "ALTER TABLE \"%s\".\"%s\" ADD CONSTRAINT \"%s\" CHECK %s;\n\n",
			escapeIdentifier(schema), escapeIdentifier(table), escapeIdentifier(check.Name), check.Expression); err != nil {
			return err
		}
	}
	return nil
}

// isIdentityColumn checks if a column is an identity column.
func isIdentityColumn(column *metadatapb.ColumnMetadata) bool {
	return column.IdentityGeneration == metadatapb.ColumnMetadata_ALWAYS ||
		column.IdentityGeneration == metadatapb.ColumnMetadata_BY_DEFAULT
}

// buildIdentityColumnMap builds a map of identity columns for the entire database.
// Key format: "schemaName.tableName.columnName" -> true
// This is O(m*c) which is done once, vs O(s*m*c) when checking each sequence individually.
func buildIdentityColumnMap(metadata *metadatapb.DatabaseSchemaMetadata) map[string]bool {
	identityMap := make(map[string]bool)
	for _, schema := range metadata.Schemas {
		for _, table := range schema.Tables {
			for _, column := range table.Columns {
				if isIdentityColumn(column) {
					key := schema.Name + "." + table.Name + "." + column.Name
					identityMap[key] = true
				}
			}
		}
	}
	return identityMap
}

// buildIdentityColumnMapForSchema builds a map of identity columns for a single schema.
// Key format: "tableName.columnName" -> true
func buildIdentityColumnMapForSchema(schema *metadatapb.SchemaMetadata) map[string]bool {
	identityMap := make(map[string]bool)
	for _, table := range schema.Tables {
		for _, column := range table.Columns {
			if isIdentityColumn(column) {
				key := table.Name + "." + column.Name
				identityMap[key] = true
			}
		}
	}
	return identityMap
}

func splitSequencesByIdentityOrNot(table *metadatapb.TableMetadata, sequences []*metadatapb.SequenceMetadata) ([]metadatapb.ColumnMetadata_IdentityGeneration, []*metadatapb.SequenceMetadata, []*metadatapb.SequenceMetadata) {
	columnMap := make(map[string]*metadatapb.ColumnMetadata)
	for _, column := range table.Columns {
		columnMap[column.Name] = column
	}
	var generationType []metadatapb.ColumnMetadata_IdentityGeneration
	var identitySequences []*metadatapb.SequenceMetadata
	var nonIdentitySequences []*metadatapb.SequenceMetadata
	for _, sequence := range sequences {
		if column, ok := columnMap[sequence.OwnerColumn]; ok {
			if isIdentityColumn(column) {
				generationType = append(generationType, column.IdentityGeneration)
				identitySequences = append(identitySequences, sequence)
				continue
			}
		}
		nonIdentitySequences = append(nonIdentitySequences, sequence)
	}
	return generationType, identitySequences, nonIdentitySequences
}

// tableMissingColumnMetadata reports whether a synced table's column list
// was filtered away. information_schema.columns is privilege-filtered, so a
// sync user without column privileges on a table sees zero columns while the
// pg_catalog-based queries still return the table's constraints, indexes,
// triggers, and rules. DDL referencing the missing columns would make the
// dump non-replayable, so writers skip column-dependent statements for such
// tables.
//
// A genuine zero-column table (CREATE TABLE t ()) is legal in PostgreSQL and
// may carry column-independent objects such as CHECK (1 = 1), but it cannot
// carry primary keys, unique constraints, foreign keys, or a partition key
// (PostgreSQL rejects constant partition-key expressions); indexes on it are
// limited to constant-expression corner cases. Treat zero columns as missing
// metadata only when such objects are present, so genuine zero-column tables
// keep their objects.
func tableMissingColumnMetadata(table *metadatapb.TableMetadata) bool {
	return len(table.Columns) == 0 &&
		(len(table.Indexes) > 0 || len(table.ForeignKeys) > 0 || len(table.Partitions) > 0)
}

// tableHasNoColumns reports an empty synced column list, whether genuinely
// zero-column or privilege-filtered. A sequence cannot be owned by a column
// of such a table, so ALTER SEQUENCE ... OWNED BY is skipped either way.
func tableHasNoColumns(table *metadatapb.TableMetadata) bool {
	return len(table.Columns) == 0
}

// collectTables returns the tables matching include, keyed by
// getObjectID(schema, table).
func collectTables(schemas []*metadatapb.SchemaMetadata, include func(*metadatapb.TableMetadata) bool) map[string]bool {
	set := make(map[string]bool)
	for _, schema := range schemas {
		for _, table := range schema.Tables {
			if include(table) {
				set[getObjectID(schema.Name, table.Name)] = true
			}
		}
	}
	return set
}

// writeSchemaTriggers writes the triggers of every table, view, and
// materialized view in the schema. Triggers on tables without column
// metadata are skipped; their definitions (UPDATE OF, WHEN clauses) can
// reference the missing columns.
func writeSchemaTriggers(out io.Writer, schema *metadatapb.SchemaMetadata, includeForeignTables bool) error {
	for _, table := range schema.Tables {
		if tableMissingColumnMetadata(table) {
			continue
		}
		for _, trigger := range table.Triggers {
			if trigger.SkipDump {
				continue
			}
			if err := writeTrigger(out, schema.Name, table.Name, trigger); err != nil {
				return err
			}
		}
	}

	for _, view := range schema.Views {
		for _, trigger := range view.Triggers {
			if trigger.SkipDump {
				continue
			}
			if err := writeTrigger(out, schema.Name, view.Name, trigger); err != nil {
				return err
			}
		}
	}

	for _, materializedView := range schema.MaterializedViews {
		for _, trigger := range materializedView.Triggers {
			if trigger.SkipDump {
				continue
			}
			if err := writeTrigger(out, schema.Name, materializedView.Name, trigger); err != nil {
				return err
			}
		}
	}

	if includeForeignTables {
		for _, externalTable := range schema.ExternalTables {
			if externalTable.SkipDump {
				continue
			}
			for _, trigger := range externalTable.Triggers {
				if trigger.SkipDump {
					continue
				}
				if err := writeTrigger(out, schema.Name, externalTable.Name, trigger); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// writeSchemaRules writes the rules of every table and the non-SELECT rules
// of every view in the schema (SELECT rules are part of the view
// definition). Rules on tables without column metadata are skipped; their
// definitions can reference the missing columns.
func writeSchemaRules(out io.Writer, schema *metadatapb.SchemaMetadata) error {
	for _, table := range schema.Tables {
		if len(table.Rules) > 0 && !tableMissingColumnMetadata(table) {
			if err := writeRules(out, schema.Name, table.Name, table.Rules); err != nil {
				return err
			}
		}
	}

	for _, view := range schema.Views {
		var nonSelectRules []*metadatapb.RuleMetadata
		for _, rule := range view.Rules {
			if rule.Event != "SELECT" {
				nonSelectRules = append(nonSelectRules, rule)
			}
		}
		if len(nonSelectRules) > 0 {
			if err := writeRules(out, schema.Name, view.Name, nonSelectRules); err != nil {
				return err
			}
		}
	}
	return nil
}

// writeSchemaForeignKeys writes the foreign keys of every table in the
// schema, skipping foreign keys touching a table without column metadata on
// either side; they would reference columns absent from the dump.
func writeSchemaForeignKeys(out io.Writer, schema *metadatapb.SchemaMetadata, tablesMissingColumns map[string]bool, tables map[string]*metadatapb.TableMetadata) error {
	for _, table := range schema.Tables {
		if table.SkipDump || tablesMissingColumns[getObjectID(schema.Name, table.Name)] {
			continue
		}
		for _, fk := range table.ForeignKeys {
			if tablesMissingColumns[getObjectID(fk.ReferencedSchema, fk.ReferencedTable)] {
				continue
			}
			if err := writeForeignKey(out, schema.Name, table.Name, fk, metadataPeriodFK(fk, tables)); err != nil {
				return err
			}
			if len(fk.Comment) > 0 {
				if err := writeConstraintComment(out, schema.Name, table.Name, fk.Name, fk.Comment); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func writeSchemaRowSecurity(out io.Writer, schema *metadatapb.SchemaMetadata) error {
	for _, table := range schema.Tables {
		if table.SkipDump {
			continue
		}
		if err := writeRowSecurity(out, schema.Name, table); err != nil {
			return err
		}
	}
	return nil
}

// writeRowSecurity writes a table's ENABLE and FORCE ROW LEVEL SECURITY and its
// policies, in the form both the restore script and SDL take.
func writeRowSecurity(out io.Writer, schema string, table *metadatapb.TableMetadata) error {
	qualified := fmt.Sprintf(`"%s"."%s"`, escapeIdentifier(schema), escapeIdentifier(table.Name))
	if table.RowLevelSecurity {
		if _, err := fmt.Fprintf(out, "ALTER TABLE %s ENABLE ROW LEVEL SECURITY;\n\n", qualified); err != nil {
			return err
		}
	}
	if table.ForceRowLevelSecurity {
		if _, err := fmt.Fprintf(out, "ALTER TABLE %s FORCE ROW LEVEL SECURITY;\n\n", qualified); err != nil {
			return err
		}
	}
	// Policy expressions can name columns absent from the dump.
	if tableMissingColumnMetadata(table) {
		return nil
	}
	for _, policy := range table.Policies {
		var b strings.Builder
		b.WriteString(policyDefinition(schema, table.Name, policy))
		b.WriteString(";\n\n")
		if policy.Comment != "" {
			fmt.Fprintf(&b, "COMMENT ON POLICY \"%s\" ON %s IS '%s';\n\n", escapeIdentifier(policy.Name), qualified, escapeSingleQuote(policy.Comment))
		}
		if _, err := io.WriteString(out, b.String()); err != nil {
			return err
		}
	}
	return nil
}

// policyDefinition is the CREATE POLICY statement, without its semicolon, that
// creates policy on schema.table.
func policyDefinition(schema, table string, policy *metadatapb.PolicyMetadata) string {
	var b strings.Builder
	fmt.Fprintf(&b, `CREATE POLICY "%s" ON "%s"."%s"`, escapeIdentifier(policy.Name), escapeIdentifier(schema), escapeIdentifier(table))
	if policy.Restrictive {
		b.WriteString(" AS RESTRICTIVE")
	}
	if policy.Command != "" && !strings.EqualFold(policy.Command, "ALL") {
		b.WriteString(" FOR ")
		b.WriteString(strings.ToUpper(policy.Command))
	}
	for i, role := range policy.Roles {
		if i == 0 {
			b.WriteString(" TO ")
		} else {
			b.WriteString(", ")
		}
		if role == "public" {
			b.WriteString("PUBLIC")
		} else {
			fmt.Fprintf(&b, `"%s"`, escapeIdentifier(role))
		}
	}
	if policy.UsingExpression != "" {
		fmt.Fprintf(&b, " USING (%s)", policy.UsingExpression)
	}
	if policy.CheckExpression != "" {
		fmt.Fprintf(&b, " WITH CHECK (%s)", policy.CheckExpression)
	}
	return b.String()
}

// inheritance is what writing one table needs to know of the others.
type inheritance struct {
	// tables, keyed by getObjectID, holds the parents a table inherits from. A
	// parent it lacks has its inherited columns' defaults and NOT NULL restated.
	tables map[string]*metadatapb.TableMetadata
	// parents holds the tables another table inherits from. Their NOT VALID
	// checks are written after every table, so that the tables inheriting them
	// take them NOT VALID too.
	parents map[string]bool
}

func newInheritance(tables map[string]*metadatapb.TableMetadata) *inheritance {
	parents := make(map[string]bool)
	for _, table := range tables {
		for _, parent := range table.Inherits {
			parents[getObjectID(parent.Schema, parent.Table)] = true
		}
	}
	return &inheritance{tables: tables, parents: parents}
}

// parentHoldsNotValid reports whether a parent of table holds the CHECK of
// the name NOT VALID.
func (inh *inheritance) parentHoldsNotValid(table *metadatapb.TableMetadata, name string) bool {
	for _, parent := range table.Inherits {
		if t, ok := inh.tables[getObjectID(parent.Schema, parent.Table)]; ok {
			for _, check := range t.CheckConstraints {
				if check.Name == name && isNotValidCheck(check) {
					return true
				}
			}
		}
	}
	return false
}

// parentHoldsNotValidNotNull reports whether a table table inherits from
// holds its NOT NULL constraint on the column NOT VALID.
func (inh *inheritance) parentHoldsNotValidNotNull(table *metadatapb.TableMetadata, column string) bool {
	for _, parent := range table.Inherits {
		if t, ok := inh.tables[getObjectID(parent.Schema, parent.Table)]; ok {
			for _, c := range t.Columns {
				if c.Name == column && c.NotNullNotValidated && c.NotNullConstraintName != "" {
					return true
				}
			}
		}
	}
	return false
}

// defersComment reports whether a CHECK's comment waits for
// writeDeferredNotValidChecks: a NOT VALID CHECK of a table in an inheritance
// tree may not exist until then.
func (inh *inheritance) defersComment(schema string, table *metadatapb.TableMetadata, check *metadatapb.CheckConstraintMetadata) bool {
	if inh == nil || !inh.parents[getObjectID(schema, table.Name)] && len(table.Inherits) == 0 {
		return false
	}
	return isNotValidCheck(check) || check.Inherited && inh.parentHoldsNotValid(table, check.Name)
}

// defersNotNullComment reports whether the comment on a column's NOT NULL
// constraint waits for writeDeferredNotValidChecks, as a CHECK's does
// (defersComment).
func (inh *inheritance) defersNotNullComment(schema string, table *metadatapb.TableMetadata, column *metadatapb.ColumnMetadata) bool {
	if inh == nil || !inh.parents[getObjectID(schema, table.Name)] && len(table.Inherits) == 0 {
		return false
	}
	return column.NotNullNotValidated || column.NotNullInherited && inh.parentHoldsNotValidNotNull(table, column.Name)
}

// writeDeferredNotValidChecks writes the NOT VALID checks of the parents among
// the ordered tables, then the comments defersComment and
// defersNotNullComment held back.
func (inh *inheritance) writeDeferredNotValidChecks(out io.Writer, orderedIDs []string) error {
	for _, id := range orderedIDs {
		table, ok := inh.tables[id]
		if !ok || !inh.parents[id] {
			continue
		}
		if err := writeNotValidChecks(out, getSchemaNameFromID(id), table.Name, localChecks(table.CheckConstraints)); err != nil {
			return err
		}
		if err := writeNotValidNotNulls(out, "ALTER TABLE", getSchemaNameFromID(id), table.Name, table.Columns); err != nil {
			return err
		}
	}
	// A table that validated a CHECK or NOT NULL its parent holds NOT VALID
	// took it NOT VALID from the parent's ALTER above. Validating it
	// validates the tables inheriting from it too, which PostgreSQL requires
	// to be valid already.
	for _, id := range orderedIDs {
		table, ok := inh.tables[id]
		if !ok {
			continue
		}
		for _, column := range table.Columns {
			if column.NotNullInherited && !column.NotNullNotValidated && column.NotNullConstraintName != "" && inh.parentHoldsNotValidNotNull(table, column.Name) {
				if _, err := fmt.Fprintf(out, "ALTER TABLE \"%s\".\"%s\" VALIDATE CONSTRAINT \"%s\";\n\n",
					escapeIdentifier(getSchemaNameFromID(id)), escapeIdentifier(table.Name), escapeIdentifier(column.NotNullConstraintName)); err != nil {
					return err
				}
			}
		}
		for _, check := range table.CheckConstraints {
			if check.Inherited && !isNotValidCheck(check) && inh.parentHoldsNotValid(table, check.Name) {
				if _, err := fmt.Fprintf(out, "ALTER TABLE \"%s\".\"%s\" VALIDATE CONSTRAINT \"%s\";\n\n",
					escapeIdentifier(getSchemaNameFromID(id)), escapeIdentifier(table.Name), escapeIdentifier(check.Name)); err != nil {
					return err
				}
			}
		}
	}
	for _, id := range orderedIDs {
		table, ok := inh.tables[id]
		if !ok {
			continue
		}
		schema := getSchemaNameFromID(id)
		for _, check := range table.CheckConstraints {
			if check.Comment != "" && inh.defersComment(schema, table, check) {
				if err := writeConstraintComment(out, schema, table.Name, check.Name, check.Comment); err != nil {
					return err
				}
			}
		}
		if err := writeNotNullComments(out, schema, table.Name, table.Columns, func(column *metadatapb.ColumnMetadata) bool {
			return !inh.defersNotNullComment(schema, table, column)
		}); err != nil {
			return err
		}
	}
	return nil
}

func writeTable(out io.Writer, schema string, table *metadatapb.TableMetadata, sequences []*metadatapb.SequenceMetadata, externalTables map[string]*metadatapb.ExternalTableMetadata, inh *inheritance) error {
	if tableMissingColumnMetadata(table) {
		// Emit a bare CREATE TABLE so the table still exists on replay, and
		// skip constraints, indexes, partitions, and sequence ownership —
		// they all reference columns absent from the dump.
		if err := writeCreateTable(out, schema, table.Name, table.Unlogged, nil, nil, nil, notNullStyle{}, nil); err != nil {
			return err
		}
		if _, err := io.WriteString(out, ";\n\n"); err != nil {
			return err
		}
		if len(table.Comment) > 0 {
			return writeTableComment(out, schema, table)
		}
		return nil
	}

	generationTypes, identitySequences, nonIdentitySequences := splitSequencesByIdentityOrNot(table, sequences)

	var tables map[string]*metadatapb.TableMetadata
	if inh != nil {
		tables = inh.tables
	}
	declared := declaredColumns(table, tables)
	notNull := notNullStyle{table: table.Name, keys: keyColumns(table.Indexes)}
	if err := writeCreateTable(out, schema, table.Name, table.Unlogged, declared, localChecks(table.CheckConstraints), table.ExcludeConstraints, notNull, ownNotNullsOfInheritedColumns(table, declared, tables, false)); err != nil {
		return err
	}
	if err := writeInheritsClause(out, table.Inherits); err != nil {
		return err
	}

	if len(table.Partitions) > 0 {
		if err := writePartitionClause(out, table.Partitions[0]); err != nil {
			return err
		}
	}

	if _, err := io.WriteString(out, formatWithClause(table.StorageParameters)+";\n\n"); err != nil {
		return err
	}
	// A partitioned table's NOT VALID NOT NULL constraints are added once its
	// partitions are attached, below.
	partitioned := len(table.Partitions) > 0
	if inh == nil || !inh.parents[getObjectID(schema, table.Name)] {
		if err := writeNotValidChecks(out, schema, table.Name, localChecks(table.CheckConstraints)); err != nil {
			return err
		}
		if !partitioned {
			if err := writeNotValidNotNulls(out, "ALTER TABLE", schema, table.Name, table.Columns); err != nil {
				return err
			}
		}
	}
	if err := writeInheritedColumnChanges(out, schema, table, tables); err != nil {
		return err
	}

	// Skip OWNED BY for a table with no columns; the clause would reference
	// a column absent from the dump.
	if !tableHasNoColumns(table) {
		for _, sequence := range nonIdentitySequences {
			if err := writeAlterSequenceOwnedBy(out, schema, sequence); err != nil {
				return err
			}
		}
	}

	// Set the owner after linking OWNED BY sequences, so the change cascades
	// to them: PostgreSQL requires an owned sequence to share its table's
	// owner. Identity sequences are created below, under this owner.
	if table.Owner != "" {
		if _, err := fmt.Fprintf(out, "ALTER TABLE \"%s\".\"%s\" OWNER TO \"%s\";\n\n", escapeIdentifier(schema), escapeIdentifier(table.Name), escapeIdentifier(table.Owner)); err != nil {
			return err
		}
	}

	// Construct comments.
	if len(table.Comment) > 0 {
		if err := writeTableComment(out, schema, table); err != nil {
			return err
		}
	}

	for _, column := range table.Columns {
		if len(column.Comment) > 0 {
			if err := writeColumnComment(out, schema, table.Name, column); err != nil {
				return err
			}
		}
	}

	for _, check := range table.CheckConstraints {
		if len(check.Comment) > 0 && !inh.defersComment(schema, table, check) {
			if err := writeConstraintComment(out, schema, table.Name, check.Name, check.Comment); err != nil {
				return err
			}
		}
	}
	if err := writeExcludeConstraintComments(out, schema, table.Name, table.ExcludeConstraints); err != nil {
		return err
	}
	if err := writeNotNullComments(out, schema, table.Name, table.Columns, func(column *metadatapb.ColumnMetadata) bool {
		return partitioned && column.NotNullNotValidated || inh.defersNotNullComment(schema, table, column)
	}); err != nil {
		return err
	}

	for i, sequence := range identitySequences {
		if err := writeColumnIdentityGeneration(out, schema, generationTypes[i], sequence); err != nil {
			return err
		}
	}

	// Construct partition tables. A foreign partition is created as a foreign
	// table, and the attach below attaches it to its parent.
	for _, partition := range orderPartitionsForCreation(schema, table.Partitions, externalTables) {
		partitionSchema := partitionSchemaName(schema, partition)
		if externalTable, ok := externalTables[getObjectID(partitionSchema, partition.Name)]; ok {
			if err := writeForeignTable(out, partitionSchema, externalTable, partition.CheckConstraints, false); err != nil {
				return err
			}
			if err := writeForeignPartitionComments(out, partitionSchema, partition); err != nil {
				return err
			}
			if err := writeNotNullComments(out, partitionSchema, externalTable.Name, externalTable.Columns, nil); err != nil {
				return err
			}
			continue
		}
		if err := writePartitionTable(out, schema, table.Columns, columnNotNulls(table.Columns), partition, externalTables); err != nil {
			return err
		}
	}

	for _, partition := range table.Partitions {
		if err := writeAttachPartition(out, schema, table.Name, partition); err != nil {
			return err
		}
	}
	if partitioned {
		// As pg_dump 18 does: a partition holding a NOT VALID copy of the
		// constraint takes it from this statement, and one holding a valid
		// copy keeps it. ATTACH PARTITION would refuse a partition that
		// holds no NOT NULL on a column its parent's NOT VALID constraint
		// covers.
		if err := writeNotValidNotNulls(out, "ALTER TABLE", schema, table.Name, table.Columns); err != nil {
			return err
		}
		if err := writeNotNullComments(out, schema, table.Name, table.Columns, func(column *metadatapb.ColumnMetadata) bool { return !column.NotNullNotValidated }); err != nil {
			return err
		}
		if err := writePartitionNotNullComments(out, schema, table.Partitions, externalTables); err != nil {
			return err
		}
	}

	// Construct Primary Key.
	for _, index := range table.Indexes {
		if index.Primary {
			if err := writePrimaryKey(out, schema, table.Name, index); err != nil {
				return err
			}
		}
	}
	if err := writeNoInheritKeyNotNulls(out, schema, table); err != nil {
		return err
	}

	// Construct Partition table primary key.
	for _, partition := range table.Partitions {
		if err := writePartitionPrimaryKey(out, schema, partition); err != nil {
			return err
		}
	}

	// Construct Unique Key.
	for _, index := range table.Indexes {
		if index.Unique && !index.Primary && index.IsConstraint {
			if err := writeUniqueKey(out, schema, table.Name, index); err != nil {
				return err
			}
		}
	}

	// Construct Partition table unique key.
	for _, partition := range table.Partitions {
		if err := writePartitionUniqueKey(out, schema, partition); err != nil {
			return err
		}
	}

	// Construct Index.
	for _, index := range table.Indexes {
		if !index.Primary && !index.IsConstraint {
			if err := writeIndex(out, schema, table.Name, index, len(table.Partitions) > 0); err != nil {
				return err
			}
		}
	}

	// Construct Partition table index.
	for _, partition := range table.Partitions {
		if err := writePartitionIndex(out, schema, partition); err != nil {
			return err
		}
	}

	// Construct index attach partition.
	for _, partition := range table.Partitions {
		if err := writeAttachPartitionIndex(out, schema, partition); err != nil {
			return err
		}
	}

	return nil
}

func writeForeignKey(out io.Writer, schema string, table string, fk *metadatapb.ForeignKeyMetadata, period bool) error {
	if _, err := io.WriteString(out, `ALTER TABLE "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(table)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\"\n    ADD CONSTRAINT \""); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(fk.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\" FOREIGN KEY ("); err != nil {
		return err
	}
	for i, column := range fk.Columns {
		if i > 0 {
			if _, err := io.WriteString(out, ", "); err != nil {
				return err
			}
			if period && i == len(fk.Columns)-1 {
				if _, err := io.WriteString(out, "PERIOD "); err != nil {
					return err
				}
			}
		}
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, escapeIdentifier(column)); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, ")\n    REFERENCES \""); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(fk.ReferencedSchema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(fk.ReferencedTable)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\" ("); err != nil {
		return err
	}
	for i, column := range fk.ReferencedColumns {
		if i > 0 {
			if _, err := io.WriteString(out, ", "); err != nil {
				return err
			}
			if period && i == len(fk.ReferencedColumns)-1 {
				if _, err := io.WriteString(out, "PERIOD "); err != nil {
					return err
				}
			}
		}
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, escapeIdentifier(column)); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, ")"); err != nil {
		return err
	}

	// MATCH SIMPLE is the default and PostgreSQL omits it; FULL and PARTIAL
	// are written.
	switch fk.MatchType {
	case "FULL":
		if _, err := io.WriteString(out, "\n    MATCH FULL"); err != nil {
			return err
		}
	case "PARTIAL":
		if _, err := io.WriteString(out, "\n    MATCH PARTIAL"); err != nil {
			return err
		}
	}

	// Add ON DELETE clause if specified
	if fk.OnDelete != "" && fk.OnDelete != "NO ACTION" {
		if _, err := io.WriteString(out, "\n    ON DELETE "); err != nil {
			return err
		}
		if _, err := io.WriteString(out, fk.OnDelete); err != nil {
			return err
		}
	}

	// Add ON UPDATE clause if specified
	if fk.OnUpdate != "" && fk.OnUpdate != "NO ACTION" {
		if _, err := io.WriteString(out, "\n    ON UPDATE "); err != nil {
			return err
		}
		if _, err := io.WriteString(out, fk.OnUpdate); err != nil {
			return err
		}
	}

	_, err := io.WriteString(out, deferrableClause(fk.Deferrable, fk.InitiallyDeferred)+notEnforcedClause(fk.GetNotEnforced())+";\n\n")
	return err
}

// notEnforcedClause renders a PostgreSQL 18 foreign key's NOT ENFORCED as
// pg_get_constraintdef writes it, after its DEFERRABLE clause, or "" when the
// key is enforced. A check's sync keeps the clause in its expression.
func notEnforcedClause(notEnforced bool) string {
	if notEnforced {
		return " NOT ENFORCED"
	}
	return ""
}

// keyConstraintTail renders what a primary key or unique constraint states
// after its key list: its index's INCLUDE columns and storage parameters,
// which the index's definition holds, and DEFERRABLE.
func keyConstraintTail(index *metadatapb.IndexMetadata) string {
	tail := ""
	if stmt, err := parseStatement[*ast.IndexStmt](index.GetDefinition()); err == nil {
		var include []string
		if stmt.IndexIncludingParams != nil {
			for _, item := range stmt.IndexIncludingParams.Items {
				if elem, ok := item.(*ast.IndexElem); ok && elem.Name != "" {
					include = append(include, quoteIdentifier(elem.Name))
				}
			}
		}
		if len(include) > 0 {
			tail = " INCLUDE (" + strings.Join(include, ", ") + ")"
		}
		tail += formatWithClause(relOptionStrings(stmt.Options))
	}
	return tail + deferrableClause(index.GetDeferrable(), index.GetInitiallyDeferred())
}

// uniqueKeyword renders a unique constraint's UNIQUE, with NULLS NOT DISTINCT
// when its index's definition states it.
func uniqueKeyword(index *metadatapb.IndexMetadata) string {
	if stmt, err := parseStatement[*ast.IndexStmt](index.GetDefinition()); err == nil && stmt.Nulls_not_distinct {
		return "UNIQUE NULLS NOT DISTINCT"
	}
	return "UNIQUE"
}

// deferrableClause renders a constraint's DEFERRABLE clause as
// pg_get_constraintdef does, or "" when it is not deferrable.
func deferrableClause(deferrable, initiallyDeferred bool) string {
	switch {
	case !deferrable:
		return ""
	case initiallyDeferred:
		return " DEFERRABLE INITIALLY DEFERRED"
	default:
		return " DEFERRABLE"
	}
}

func writeAttachPartitionIndex(out io.Writer, parentSchema string, partition *metadatapb.TablePartitionMetadata) error {
	schema := partitionSchemaName(parentSchema, partition)
	for _, index := range partition.Indexes {
		if err := writeAttachIndex(out, schema, index); err != nil {
			return err
		}
	}

	for _, subpartition := range partition.Subpartitions {
		if err := writeAttachPartitionIndex(out, schema, subpartition); err != nil {
			return err
		}
	}
	return nil
}

func writeAttachIndex(out io.Writer, schema string, index *metadatapb.IndexMetadata) error {
	if len(index.ParentIndexName) == 0 || len(index.ParentIndexSchema) == 0 {
		return nil
	}

	if _, err := io.WriteString(out, `ALTER INDEX "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(index.ParentIndexSchema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(index.ParentIndexName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" ATTACH PARTITION "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(index.Name)); err != nil {
		return err
	}
	_, err := io.WriteString(out, "\";\n\n")
	return err
}

func writePartitionIndex(out io.Writer, parentSchema string, partition *metadatapb.TablePartitionMetadata) error {
	schema := partitionSchemaName(parentSchema, partition)
	for _, index := range partition.Indexes {
		if !index.IsConstraint && !index.Primary {
			if err := writeIndex(out, schema, partition.Name, index, len(partition.Subpartitions) > 0); err != nil {
				return err
			}
		}
	}

	for _, subpartition := range partition.Subpartitions {
		if err := writePartitionIndex(out, schema, subpartition); err != nil {
			return err
		}
	}
	return nil
}

func writeIndex(out io.Writer, schema string, table string, index *metadatapb.IndexMetadata, useOnlyClause bool) error {
	return writeIndexInternal(out, schema, table, index, useOnlyClause, true)
}

// indexKeyOpclassSchemas returns the schema each key's operator class is
// qualified with in a CREATE INDEX definition, "" when unqualified.
// pg_get_indexdef qualifies an operator class outside the search_path, such as
// an extension's installed in a schema of its own, which a restore needs.
func indexKeyOpclassSchemas(definition string) []string {
	if definition == "" {
		return nil
	}
	stmts, err := parseDefinition(definition)
	if err != nil || len(stmts) == 0 {
		return nil
	}
	idx, ok := stmts[0].(*ast.IndexStmt)
	if !ok || idx == nil || idx.IndexParams == nil {
		return nil
	}
	var out []string
	for _, item := range idx.IndexParams.Items {
		if elem, ok := item.(*ast.IndexElem); ok {
			schema := ""
			if elem.Opclass != nil && len(elem.Opclass.Items) == 2 {
				schema = stringVal(elem.Opclass.Items[0])
			}
			out = append(out, schema)
		}
	}
	return out
}

func writeIndexKeyList(out io.Writer, index *metadatapb.IndexMetadata) error {
	if _, err := io.WriteString(out, `(`); err != nil {
		return err
	}

	// NULLS ordering is not stored on IndexMetadata; it is read back from the
	// index definition, which pg_get_indexdef writes only when non-default.
	nulls := indexKeyNulls(index.Definition)
	opclassSchemas := indexKeyOpclassSchemas(index.Definition)

	for i, expression := range index.Expressions {
		if i > 0 {
			if _, err := io.WriteString(out, ", "); err != nil {
				return err
			}
		}

		if _, err := io.WriteString(out, canonicalIndexKeyExpression(expression)); err != nil {
			return err
		}

		// Add opclass if it's not the default
		if i < len(index.OpclassNames) && i < len(index.OpclassDefaults) {
			if !index.OpclassDefaults[i] && index.OpclassNames[i] != "" {
				if _, err := io.WriteString(out, " "); err != nil {
					return err
				}
				opclass := index.OpclassNames[i]
				if i < len(opclassSchemas) && opclassSchemas[i] != "" {
					opclass = quoteIdent(opclassSchemas[i]) + "." + quoteIdent(opclass)
				}
				if _, err := io.WriteString(out, opclass); err != nil {
					return err
				}
			}
		}

		// Add DESC if this column is marked as descending
		if i < len(index.Descending) && index.Descending[i] {
			if _, err := io.WriteString(out, " DESC"); err != nil {
				return err
			}
		}

		if i < len(nulls) {
			switch nulls[i] {
			case ast.SORTBY_NULLS_FIRST:
				if _, err := io.WriteString(out, " NULLS FIRST"); err != nil {
					return err
				}
			case ast.SORTBY_NULLS_LAST:
				if _, err := io.WriteString(out, " NULLS LAST"); err != nil {
					return err
				}
			}
		}
	}

	_, err := io.WriteString(out, ")")
	return err
}

// indexKeyNulls returns the per-key NULLS ordering of a CREATE INDEX
// definition, aligned with its key expressions. A definition that does not
// parse yields no orderings, so the key list renders without them.
func indexKeyNulls(definition string) []ast.SortByNulls {
	if definition == "" {
		return nil
	}
	stmts, err := parseDefinition(definition)
	if err != nil || len(stmts) == 0 {
		return nil
	}
	idx, ok := stmts[0].(*ast.IndexStmt)
	if !ok || idx == nil || idx.IndexParams == nil {
		return nil
	}
	var out []ast.SortByNulls
	for _, item := range idx.IndexParams.Items {
		if elem, ok := item.(*ast.IndexElem); ok {
			out = append(out, elem.NullsOrdering)
		}
	}
	return out
}

func writeIndexComment(out io.Writer, schema string, index *metadatapb.IndexMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON INDEX "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(index.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeSingleQuote(index.Comment)); err != nil {
		return err
	}

	_, err := io.WriteString(out, "';\n\n")
	return err
}

func writePartitionUniqueKey(out io.Writer, parentSchema string, partition *metadatapb.TablePartitionMetadata) error {
	schema := partitionSchemaName(parentSchema, partition)
	for _, index := range partition.Indexes {
		if index.Unique && !index.Primary && index.IsConstraint {
			if err := writeUniqueKey(out, schema, partition.Name, index); err != nil {
				return err
			}
		}
	}

	for _, subpartition := range partition.Subpartitions {
		if err := writePartitionUniqueKey(out, schema, subpartition); err != nil {
			return err
		}
	}
	return nil
}

func writeUniqueKey(out io.Writer, schema string, table string, index *metadatapb.IndexMetadata) error {
	if _, err := io.WriteString(out, `ALTER TABLE ONLY "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(table)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" ADD CONSTRAINT "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(index.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" `+uniqueKeyword(index)+` (`); err != nil {
		return err
	}
	for i, expression := range index.Expressions {
		if i > 0 {
			if _, err := io.WriteString(out, ", "); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(out, expression); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, metadataKeyColumnsEnd(index)+keyConstraintTail(index)+";\n\n"); err != nil {
		return err
	}

	if len(index.Comment) > 0 {
		if err := writeConstraintComment(out, schema, table, index.Name, index.Comment); err != nil {
			return err
		}
	}

	return nil
}

func writePartitionPrimaryKey(out io.Writer, parentSchema string, partition *metadatapb.TablePartitionMetadata) error {
	schema := partitionSchemaName(parentSchema, partition)
	for _, index := range partition.Indexes {
		if index.Primary {
			if err := writePrimaryKey(out, schema, partition.Name, index); err != nil {
				return err
			}
		}
	}
	// A leaf partition's key column can hold a NO INHERIT NOT NULL constraint
	// of its own, which writePartitionTable wrote inheritable, as
	// writeNoInheritKeyNotNulls does a table's.
	keys := keyColumns(partition.Indexes)
	for _, nn := range partition.NotNullConstraints {
		if !keys[nn.Column] || !nn.NoInherit || nn.NotValidated {
			continue
		}
		if _, err := fmt.Fprintf(out, "ALTER TABLE \"%s\".\"%s\" ALTER CONSTRAINT \"%s\" NO INHERIT;\n\n",
			escapeIdentifier(schema), escapeIdentifier(partition.Name), escapeIdentifier(nn.Name)); err != nil {
			return err
		}
	}

	for _, subpartition := range partition.Subpartitions {
		if err := writePartitionPrimaryKey(out, schema, subpartition); err != nil {
			return err
		}
	}
	return nil
}

func writePrimaryKey(out io.Writer, schema string, table string, index *metadatapb.IndexMetadata) error {
	if _, err := io.WriteString(out, `ALTER TABLE ONLY "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(table)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" ADD CONSTRAINT "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(index.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" PRIMARY KEY (`); err != nil {
		return err
	}
	for i, expression := range index.Expressions {
		if i > 0 {
			if _, err := io.WriteString(out, ", "); err != nil {
				return err
			}
		}
		if _, err := io.WriteString(out, expression); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, metadataKeyColumnsEnd(index)+keyConstraintTail(index)+";\n\n"); err != nil {
		return err
	}

	if len(index.Comment) > 0 {
		if err := writeConstraintComment(out, schema, table, index.Name, index.Comment); err != nil {
			return err
		}
	}

	return nil
}

func writeExcludeConstraintComments(out io.Writer, schema, table string, excludes []*metadatapb.ExcludeConstraintMetadata) error {
	for _, exclude := range excludes {
		if exclude.Comment != "" {
			if err := writeConstraintComment(out, schema, table, exclude.Name, exclude.Comment); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeForeignTableComment(out io.Writer, schema string, table *metadatapb.ExternalTableMetadata) error {
	if table.Comment == "" {
		return nil
	}
	_, err := fmt.Fprintf(out, "COMMENT ON FOREIGN TABLE \"%s\".\"%s\" IS '%s';\n\n", escapeIdentifier(schema), escapeIdentifier(table.Name), escapeSingleQuote(table.Comment))
	return err
}

// writeConstraintComment writes COMMENT ON CONSTRAINT for a constraint the
// engine states a comment beside: a key constraint (carried as an index), a
// check constraint or a foreign key.
func writeConstraintComment(out io.Writer, schema string, table string, name string, comment string) error {
	if _, err := io.WriteString(out, `COMMENT ON CONSTRAINT "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" ON "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(table)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeSingleQuote(comment)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}

	_, err := io.WriteString(out, "\n\n")
	return err
}

func writeColumnComment(out io.Writer, schema string, table string, column *metadatapb.ColumnMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON COLUMN "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(table)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(column.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(column.Comment)); err != nil {
		return err
	}
	_, err := io.WriteString(out, "';\n\n")
	return err
}

func writeTableComment(out io.Writer, schema string, table *metadatapb.TableMetadata) error {
	return writeRelationComment(out, schema, table.Name, table.Comment)
}

// writeForeignPartitionSequences writes the ALTER SEQUENCE ... OWNED BY for a
// sequence owned by a foreign partition's column, including subpartitions.
func writeForeignPartitionSequences(out io.Writer, schema string, table *metadatapb.TableMetadata, externalTables map[string]*metadatapb.ExternalTableMetadata, sequenceOwnershipMap map[string][]*metadatapb.SequenceMetadata) error {
	var walk func(string, []*metadatapb.TablePartitionMetadata) error
	walk = func(parentSchema string, partitions []*metadatapb.TablePartitionMetadata) error {
		for _, partition := range partitions {
			partitionSchema := partitionSchemaName(parentSchema, partition)
			id := getObjectID(partitionSchema, partition.Name)
			if externalTables[id] != nil {
				for _, sequence := range sequenceOwnershipMap[id] {
					if err := writeAlterSequenceOwnedBy(out, partitionSchema, sequence); err != nil {
						return err
					}
				}
			}
			if err := walk(partitionSchema, partition.Subpartitions); err != nil {
				return err
			}
		}
		return nil
	}
	return walk(schema, table.Partitions)
}

// writeForeignPartitionComments writes the comments a foreign partition and its
// check constraints carry, which the ordinary partition path writes after its
// CREATE TABLE.
func writeForeignPartitionComments(out io.Writer, schema string, partition *metadatapb.TablePartitionMetadata) error {
	for _, check := range partition.CheckConstraints {
		if len(check.Comment) > 0 {
			if err := writeConstraintComment(out, schema, partition.Name, check.Name, check.Comment); err != nil {
				return err
			}
		}
	}
	if len(partition.Comment) > 0 {
		return writeForeignPartitionComment(out, schema, partition)
	}
	return nil
}

func writeForeignPartitionComment(out io.Writer, schema string, partition *metadatapb.TablePartitionMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON FOREIGN TABLE "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(partition.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(partition.Comment)); err != nil {
		return err
	}
	_, err := io.WriteString(out, "';\n\n")
	return err
}

func writePartitionComment(out io.Writer, schema string, partition *metadatapb.TablePartitionMetadata) error {
	return writeRelationComment(out, schema, partition.Name, partition.Comment)
}

func writeRelationComment(out io.Writer, schema string, table string, text string) error {
	if _, err := io.WriteString(out, `COMMENT ON TABLE "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(table)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeSingleQuote(text)); err != nil {
		return err
	}
	_, err := io.WriteString(out, "';\n\n")
	return err
}

func writePartitionClause(out io.Writer, partition *metadatapb.TablePartitionMetadata) error {
	if _, err := io.WriteString(out, " PARTITION BY "); err != nil {
		return err
	}
	_, err := io.WriteString(out, partition.Expression)
	return err
}

func writeAttachPartition(out io.Writer, parentSchema string, tableName string, partition *metadatapb.TablePartitionMetadata) error {
	if _, err := io.WriteString(out, `ALTER TABLE ONLY "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(parentSchema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(tableName)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `" ATTACH PARTITION "`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(partitionSchemaName(parentSchema, partition))); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(partition.Name)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, "\" "); err != nil {
		return err
	}
	if _, err := io.WriteString(out, partition.Value); err != nil {
		return err
	}
	_, err := io.WriteString(out, ";\n\n")
	return err
}

// writePartitionTable writes a partition and its subpartitions, each as a
// table of its own attached to its parent, as pg_dump 18 does. columns are
// the partitioned table's; parent holds the NOT NULL constraints of the
// partition's parent by column. A partition the snapshot records NOT NULL
// constraints for declares the ones it holds valid, under their names, and
// adds the NOT VALID ones it does not take from its parent once its own
// partitions are attached (writePartitionNotValidNotNulls); one the snapshot
// records none for declares its parent's columns' NOT NULL unnamed.
func writePartitionTable(out io.Writer, parentSchema string, columns []*metadatapb.ColumnMetadata, parent map[string]*metadatapb.NotNullConstraintMetadata, partition *metadatapb.TablePartitionMetadata, externalTables map[string]*metadatapb.ExternalTableMetadata) error {
	schema := partitionSchemaName(parentSchema, partition)
	held := partitionNotNulls(parent, partition)
	declared, notNull := columns, notNullStyle{legacy: true}
	if len(partition.NotNullConstraints) > 0 {
		declared, notNull = partitionColumns(columns, held), notNullStyle{table: partition.Name, keys: keyColumns(partition.Indexes)}
	}
	if err := writeCreateTable(out, schema, partition.Name, false, declared, partition.CheckConstraints, partition.ExcludeConstraints, notNull, nil); err != nil {
		return err
	}

	if len(partition.Subpartitions) > 0 {
		if err := writePartitionClause(out, partition.Subpartitions[0]); err != nil {
			return err
		}
	}

	if _, err := io.WriteString(out, formatWithClause(partition.StorageParameters)+";\n\n"); err != nil {
		return err
	}
	if err := writeNotValidChecks(out, schema, partition.Name, partition.CheckConstraints); err != nil {
		return err
	}

	// A partition's check constraint comment is a statement of its own: written
	// into the CREATE TABLE before its optional PARTITION BY clause, it would
	// not parse.
	for _, check := range partition.CheckConstraints {
		if len(check.Comment) > 0 {
			if err := writeConstraintComment(out, schema, partition.Name, check.Name, check.Comment); err != nil {
				return err
			}
		}
	}
	if err := writeExcludeConstraintComments(out, schema, partition.Name, partition.ExcludeConstraints); err != nil {
		return err
	}

	if len(partition.Comment) > 0 {
		if err := writePartitionComment(out, schema, partition); err != nil {
			return err
		}
	}

	// Construct subpartition tables. A foreign subpartition is created as a
	// foreign table, and the attach below attaches it.
	for _, subpartition := range orderPartitionsForCreation(schema, partition.Subpartitions, externalTables) {
		subpartitionSchema := partitionSchemaName(schema, subpartition)
		if externalTable, ok := externalTables[getObjectID(subpartitionSchema, subpartition.Name)]; ok {
			if err := writeForeignTable(out, subpartitionSchema, externalTable, subpartition.CheckConstraints, false); err != nil {
				return err
			}
			if err := writeForeignPartitionComments(out, subpartitionSchema, subpartition); err != nil {
				return err
			}
			if err := writeNotNullComments(out, subpartitionSchema, externalTable.Name, externalTable.Columns, nil); err != nil {
				return err
			}
			continue
		}
		if err := writePartitionTable(out, schema, columns, held, subpartition, externalTables); err != nil {
			return err
		}
	}

	for _, subpartition := range partition.Subpartitions {
		if err := writeAttachPartition(out, schema, partition.Name, subpartition); err != nil {
			return err
		}
	}

	return writePartitionNotValidNotNulls(out, schema, parent, partition)
}

// columnNotNulls holds the NOT NULL constraints of a table's columns by
// column, as partitionNotNulls does a partition's.
func columnNotNulls(columns []*metadatapb.ColumnMetadata) map[string]*metadatapb.NotNullConstraintMetadata {
	out := make(map[string]*metadatapb.NotNullConstraintMetadata)
	for _, column := range columns {
		if !column.Nullable && column.NotNullConstraintName != "" {
			out[column.Name] = &metadatapb.NotNullConstraintMetadata{
				Column:       column.Name,
				Name:         column.NotNullConstraintName,
				NoInherit:    column.NotNullNoInherit,
				NotValidated: column.NotNullNotValidated,
			}
		}
	}
	return out
}

// partitionNotNulls holds the NOT NULL constraints a partition holds by
// column: the ones the snapshot records for it and, on a column it records
// none for, the copy of its parent's (parent), which a partition takes under
// its parent's name. A sync records each one a partition holds; a write-back
// leaves out a copy whose name the catalog guessed.
func partitionNotNulls(parent map[string]*metadatapb.NotNullConstraintMetadata, partition *metadatapb.TablePartitionMetadata) map[string]*metadatapb.NotNullConstraintMetadata {
	out := make(map[string]*metadatapb.NotNullConstraintMetadata, len(parent)+len(partition.NotNullConstraints))
	for column, nn := range parent {
		if !nn.NoInherit {
			out[column] = &metadatapb.NotNullConstraintMetadata{Column: column, Name: nn.Name, NotValidated: nn.NotValidated}
		}
	}
	for _, nn := range partition.NotNullConstraints {
		out[nn.Column] = nn
	}
	return out
}

// partitionColumns are the columns a partition's own CREATE TABLE declares:
// its parent's, NOT NULL where the partition holds a valid NOT NULL
// constraint (held, from partitionNotNulls), under its name and NO INHERIT as
// it is.
func partitionColumns(columns []*metadatapb.ColumnMetadata, held map[string]*metadatapb.NotNullConstraintMetadata) []*metadatapb.ColumnMetadata {
	out := make([]*metadatapb.ColumnMetadata, 0, len(columns))
	for _, column := range columns {
		declared := proto.CloneOf(column)
		declared.Nullable = true
		declared.NotNullConstraintName, declared.NotNullNoInherit, declared.NotNullNotValidated, declared.NotNullInherited, declared.NotNullConstraintComment = "", false, false, false, ""
		if nn, ok := held[column.Name]; ok && !nn.NotValidated {
			declared.Nullable = false
			declared.NotNullConstraintName, declared.NotNullNoInherit = nn.Name, nn.NoInherit
		}
		out = append(out, declared)
	}
	return out
}

// writePartitionNotValidNotNulls adds a partition's NOT VALID NOT NULL
// constraints, but for a copy of its parent's NOT VALID one, which the
// parent's ALTER TABLE gives it once the partition is attached. It runs before
// the partition is attached: ATTACH PARTITION refuses a partition holding no
// NOT NULL where its parent holds one.
func writePartitionNotValidNotNulls(out io.Writer, schema string, parent map[string]*metadatapb.NotNullConstraintMetadata, partition *metadatapb.TablePartitionMetadata) error {
	for _, nn := range partition.NotNullConstraints {
		if !nn.NotValidated {
			continue
		}
		if p, ok := parent[nn.Column]; ok && p.Name == nn.Name && p.NotValidated {
			continue
		}
		noInherit := ""
		if nn.NoInherit {
			noInherit = " NO INHERIT"
		}
		if _, err := fmt.Fprintf(out, "ALTER TABLE \"%s\".\"%s\" ADD CONSTRAINT \"%s\" NOT NULL \"%s\"%s NOT VALID;\n\n",
			escapeIdentifier(schema), escapeIdentifier(partition.Name), escapeIdentifier(nn.Name), escapeIdentifier(nn.Column), noInherit); err != nil {
			return err
		}
	}
	return nil
}

// writePartitionNotNullComments writes the comments on the NOT NULL
// constraints of partitions and their subpartitions, once every constraint
// exists. A foreign partition's are written with it.
func writePartitionNotNullComments(out io.Writer, parentSchema string, partitions []*metadatapb.TablePartitionMetadata, externalTables map[string]*metadatapb.ExternalTableMetadata) error {
	for _, partition := range partitions {
		schema := partitionSchemaName(parentSchema, partition)
		if _, ok := externalTables[getObjectID(schema, partition.Name)]; ok {
			continue
		}
		for _, nn := range partition.NotNullConstraints {
			if nn.Comment != "" {
				if err := writeConstraintComment(out, schema, partition.Name, nn.Name, nn.Comment); err != nil {
					return err
				}
			}
		}
		if err := writePartitionNotNullComments(out, schema, partition.Subpartitions, externalTables); err != nil {
			return err
		}
	}
	return nil
}

// writeNotNullComments writes the comment on each column's NOT NULL
// constraint (PostgreSQL 18), but for the columns skip holds back.
func writeNotNullComments(out io.Writer, schema, table string, columns []*metadatapb.ColumnMetadata, skip func(*metadatapb.ColumnMetadata) bool) error {
	for _, column := range columns {
		if column.Nullable || column.NotNullConstraintName == "" || column.NotNullConstraintComment == "" || skip != nil && skip(column) {
			continue
		}
		if err := writeConstraintComment(out, schema, table, column.NotNullConstraintName, column.NotNullConstraintComment); err != nil {
			return err
		}
	}
	return nil
}

func writeFunction(out io.Writer, schema string, function *metadatapb.FunctionMetadata) error {
	if _, err := io.WriteString(out, function.Definition); err != nil {
		return err
	}

	if _, err := io.WriteString(out, ";\n\n"); err != nil {
		return err
	}

	if len(function.Comment) > 0 {
		if err := writeFunctionComment(out, schema, function); err != nil {
			return err
		}
	}

	return nil
}

// isDefinitionProcedure checks if the definition string represents a PROCEDURE (not a FUNCTION).
// Uses omni parser: procedures have a DefElem{Defname: "isProcedure"} in Options.
func isDefinitionProcedure(definition string) bool {
	if definition == "" {
		return false
	}
	// The definition comes from a synced function; one that does not parse is
	// treated as a function.
	stmts, err := parseDefinition(definition)
	if err != nil || len(stmts) == 0 {
		return false
	}
	fn, ok := stmts[0].(*ast.CreateFunctionStmt)
	if !ok || fn == nil || fn.Options == nil {
		return false
	}
	for _, item := range fn.Options.Items {
		if def, ok := item.(*ast.DefElem); ok && def.Defname == "isProcedure" {
			return true
		}
	}
	return false
}

func writeFunctionComment(out io.Writer, schema string, function *metadatapb.FunctionMetadata) error {
	// Determine if this is a PROCEDURE or FUNCTION by checking the definition
	objectType := "FUNCTION"
	if isDefinitionProcedure(function.Definition) {
		objectType = "PROCEDURE"
	}

	if _, err := io.WriteString(out, "COMMENT ON "+objectType+" \""); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `".`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, functionCommentTarget(function)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, ` IS '`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeSingleQuote(function.Comment)); err != nil {
		return err
	}

	_, err := io.WriteString(out, "';\n\n")
	return err
}

func writeExtension(out io.Writer, extension *metadatapb.ExtensionMetadata) error {
	if _, err := io.WriteString(out, `CREATE EXTENSION IF NOT EXISTS "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(extension.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `"`); err != nil {
		return err
	}

	// Add WITH SCHEMA clause if schema is specified and not empty
	if extension.Schema != "" {
		if _, err := io.WriteString(out, ` WITH SCHEMA "`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, escapeIdentifier(extension.Schema)); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `"`); err != nil {
			return err
		}
	}

	// Add VERSION clause if version is specified
	if extension.Version != "" {
		if _, err := io.WriteString(out, ` VERSION '`); err != nil {
			return err
		}
		if _, err := io.WriteString(out, extension.Version); err != nil {
			return err
		}
		if _, err := io.WriteString(out, `'`); err != nil {
			return err
		}
	}

	if _, err := io.WriteString(out, `;`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, "\n"); err != nil {
		return err
	}

	// Write extension description (comment) if present
	if extension.Description != "" {
		if _, err := io.WriteString(out, "\n"); err != nil {
			return err
		}
		if err := writeExtensionComment(out, extension); err != nil {
			return err
		}
	} else {
		// Add blank line even if no description
		if _, err := io.WriteString(out, "\n"); err != nil {
			return err
		}
	}

	return nil
}

func writeExtensionComment(out io.Writer, extension *metadatapb.ExtensionMetadata) error {
	if _, err := io.WriteString(out, `COMMENT ON EXTENSION "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(extension.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `" IS '`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeSingleQuote(extension.Description)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `';`); err != nil {
		return err
	}

	_, err := io.WriteString(out, "\n\n")
	return err
}

// writeIndexInternal is the core index writing function with options for different modes
func writeIndexInternal(out io.Writer, schema string, table string, index *metadatapb.IndexMetadata, useOnlyClause bool, includeTerminatorAndComment bool) error {
	if index.Unique {
		if _, err := io.WriteString(out, `CREATE UNIQUE INDEX "`); err != nil {
			return err
		}
	} else {
		if _, err := io.WriteString(out, `CREATE INDEX "`); err != nil {
			return err
		}
	}
	if _, err := io.WriteString(out, escapeIdentifier(index.Name)); err != nil {
		return err
	}

	// TODO: useOnlyClause assumes partition-structured metadata. If legacy
	// PostgreSQL table inheritance support is ever needed, revisit with
	// definition-driven ONLY extraction.
	if useOnlyClause {
		if _, err := io.WriteString(out, `" ON ONLY "`); err != nil {
			return err
		}
	} else {
		if _, err := io.WriteString(out, `" ON "`); err != nil {
			return err
		}
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"."`); err != nil {
		return err
	}
	if _, err := io.WriteString(out, escapeIdentifier(table)); err != nil {
		return err
	}
	if _, err := io.WriteString(out, `"`); err != nil {
		return err
	}

	// Add USING clause for non-btree indexes
	if index.Type != "" && index.Type != "btree" {
		if _, err := fmt.Fprintf(out, " USING %s", strings.ToUpper(index.Type)); err != nil {
			return err
		}
	}

	if _, err := io.WriteString(out, ` `); err != nil {
		return err
	}
	if err := writeIndexKeyList(out, index); err != nil {
		return err
	}

	// Write INCLUDE, NULLS NOT DISTINCT, WITH and WHERE clauses from the full
	// index definition (from pg_get_indexdef), in that order.
	if index.Definition != "" {
		includeClause, whereClause, nullsNotDistinct := extractIndexClauses(index.Definition)
		if includeClause != "" {
			if _, err := fmt.Fprintf(out, " %s", includeClause); err != nil {
				return err
			}
		}
		if nullsNotDistinct {
			if _, err := io.WriteString(out, " NULLS NOT DISTINCT"); err != nil {
				return err
			}
		}
		if withClause := extractIndexWith(index.Definition); withClause != "" {
			if _, err := fmt.Fprintf(out, " %s", withClause); err != nil {
				return err
			}
		}
		if whereClause != "" {
			if _, err := fmt.Fprintf(out, " WHERE %s", whereClause); err != nil {
				return err
			}
		}
	}

	if includeTerminatorAndComment {
		if _, err := io.WriteString(out, ";\n\n"); err != nil {
			return err
		}

		if len(index.Comment) > 0 {
			if err := writeIndexComment(out, schema, index); err != nil {
				return err
			}
		}
	}

	return nil
}

func writeSchema(out io.Writer, schema *metadatapb.SchemaMetadata) error {
	if schema.Name == "public" {
		return nil
	}

	if _, err := io.WriteString(out, `CREATE SCHEMA IF NOT EXISTS "`); err != nil {
		return err
	}

	if _, err := io.WriteString(out, escapeIdentifier(schema.Name)); err != nil {
		return err
	}

	if _, err := io.WriteString(out, `";`); err != nil {
		return err
	}

	_, err := io.WriteString(out, "\n\n")
	return err
}

// writeSchemaOwnerAndComment restores a schema's owner and comment in a dump.
// The public schema already exists and keeps its owner, so only its comment
// is written.
func writeSchemaOwnerAndComment(out io.Writer, schema *metadatapb.SchemaMetadata) error {
	if schema.Name != "public" && schema.Owner != "" {
		if _, err := fmt.Fprintf(out, "ALTER SCHEMA \"%s\" OWNER TO \"%s\";\n\n", escapeIdentifier(schema.Name), escapeIdentifier(schema.Owner)); err != nil {
			return err
		}
	}
	if schema.Comment != "" {
		if _, err := fmt.Fprintf(out, "COMMENT ON SCHEMA \"%s\" IS '%s';\n\n", escapeIdentifier(schema.Name), escapeSingleQuote(schema.Comment)); err != nil {
			return err
		}
	}
	return nil
}

// extractIndexClauses parses a CREATE INDEX statement using the omni parser and
// extracts the INCLUDE clause and WHERE clause as strings, and whether the
// index has NULLS NOT DISTINCT.
func extractIndexClauses(definition string) (includeClause, whereClause string, nullsNotDistinct bool) {
	// The definition comes from a synced index; one that does not parse renders
	// without INCLUDE, NULLS NOT DISTINCT and WHERE clauses.
	stmts, err := parseDefinition(definition)
	if err != nil || len(stmts) == 0 {
		return "", "", false
	}
	idx, ok := stmts[0].(*ast.IndexStmt)
	if !ok || idx == nil {
		return "", "", false
	}
	nullsNotDistinct = idx.Nulls_not_distinct

	// Extract INCLUDE columns using Loc to preserve original quoting.
	if idx.IndexIncludingParams != nil {
		var cols []string
		for _, item := range idx.IndexIncludingParams.Items {
			if elem, ok := item.(*ast.IndexElem); ok && elem.Loc.Start >= 0 && elem.Loc.End > elem.Loc.Start {
				cols = append(cols, definition[elem.Loc.Start:elem.Loc.End])
			}
		}
		if len(cols) > 0 {
			includeClause = "INCLUDE (" + strings.Join(cols, ", ") + ")"
		}
	}

	// Extract WHERE clause using AST node Loc for precise extraction.
	if idx.WhereClause != nil {
		loc := ast.NodeLoc(idx.WhereClause)
		if loc.Start >= 0 && loc.End > loc.Start && loc.End <= len(definition) {
			raw := definition[loc.Start:loc.End]
			// Strip outer parentheses if the entire predicate is wrapped.
			if strings.HasPrefix(raw, "(") && strings.HasSuffix(raw, ")") {
				inner := raw[1 : len(raw)-1]
				// Only strip if parentheses are balanced.
				if isBalancedParens(inner) {
					raw = inner
				}
			}
			whereClause = strings.TrimSpace(raw)
		}
	}

	return includeClause, whereClause, nullsNotDistinct
}

// extractIndexWith returns the storage-parameter clause of a CREATE INDEX
// definition, such as `WITH (pages_per_range='16')`, or "" when the index has
// none. It reads the clause verbatim from the definition, which
// pg_get_indexdef writes between the key list and any WHERE clause. The clause
// is the `WITH (` keyword at bracket depth zero and outside any quotes, so a
// `WITH (` inside the quoted index name, a key expression, or an INCLUDE
// column is not mistaken for it.
func extractIndexWith(definition string) string {
	stmts, err := parseDefinition(definition)
	if err != nil || len(stmts) == 0 {
		return ""
	}
	idx, ok := stmts[0].(*ast.IndexStmt)
	if !ok || idx == nil || idx.Options == nil || len(idx.Options.Items) == 0 {
		return ""
	}
	inSingle, inDouble, depth := false, false, 0
	for i := 0; i < len(definition); i++ {
		c := definition[i]
		switch {
		case inSingle:
			if c == '\'' {
				inSingle = false
			}
		case inDouble:
			if c == '"' {
				inDouble = false
			}
		case c == '\'':
			inSingle = true
		case c == '"':
			inDouble = true
		case c == '(':
			depth++
		case c == ')':
			if depth > 0 {
				depth--
			}
		case depth == 0 && (c == 'W' || c == 'w') && (i == 0 || definition[i-1] == ' ') && strings.HasPrefix(definition[i:], "WITH ("):
			return indexWithClause(definition, i)
		}
	}
	return ""
}

// indexWithClause returns the `WITH (...)` clause of definition that begins at
// start, with its parentheses balanced and single-quoted values skipped.
func indexWithClause(definition string, start int) string {
	open := start + len("WITH ") // the '(' of the clause
	depth, inSingle := 0, false
	for j := open; j < len(definition); j++ {
		c := definition[j]
		switch {
		case inSingle:
			if c == '\'' {
				inSingle = false
			}
		case c == '\'':
			inSingle = true
		case c == '(':
			depth++
		case c == ')':
			depth--
			if depth == 0 {
				return definition[start : j+1]
			}
		}
	}
	return ""
}

// isBalancedParens checks if a string has balanced parentheses.
func isBalancedParens(s string) bool {
	depth := 0
	for _, c := range s {
		switch c {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return false
			}
		default:
		}
	}
	return depth == 0
}

// parseDefinition parses sql and returns each statement's node in order.
func parseDefinition(sql string) ([]ast.Node, error) {
	list, err := parser.Parse(sql)
	if err != nil {
		return nil, err
	}
	if list == nil {
		return nil, nil
	}
	var stmts []ast.Node
	for _, item := range list.Items {
		if raw, ok := item.(*ast.RawStmt); ok {
			stmts = append(stmts, raw.Stmt)
		}
	}
	return stmts, nil
}

// definitionGraph orders object IDs so that each object follows the objects it
// depends on. Ties break by ID.
type definitionGraph struct {
	nodes map[string]bool
	edges [][2]string
}

func newDefinitionGraph() *definitionGraph {
	return &definitionGraph{nodes: make(map[string]bool)}
}

func (g *definitionGraph) AddNode(id string) {
	g.nodes[id] = true
}

func (g *definitionGraph) AddEdge(start, end string) {
	g.nodes[start] = true
	g.nodes[end] = true
	g.edges = append(g.edges, [2]string{start, end})
}

// TopologicalSort returns the IDs in dependency order, or an error when the
// graph has a cycle.
func (g *definitionGraph) TopologicalSort() ([]string, error) {
	inDegree := make(map[string]int)
	outEdges := make(map[string][]string)
	for _, edge := range g.edges {
		inDegree[edge[1]]++
		outEdges[edge[0]] = append(outEdges[edge[0]], edge[1])
	}

	var queue []string
	for id := range g.nodes {
		if inDegree[id] == 0 {
			queue = append(queue, id)
		}
	}
	slices.Sort(queue)

	var result []string
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for _, end := range outEdges[node] {
			inDegree[end]--
			if inDegree[end] == 0 {
				queue = append(queue, end)
			}
		}
		result = append(result, node)
	}
	if len(result) != len(g.nodes) {
		return nil, errors.New("graph has cycle")
	}
	return result, nil
}
