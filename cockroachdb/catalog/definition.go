// Package catalog renders CockroachDB schema definitions from a synced
// metadata snapshot and generates the migration between two snapshots.
//
// It began as a copy of the parts of pg/catalog that render definitions, and
// differs where CockroachDB does. A primary key is part of CREATE TABLE,
// because CockroachDB gives a table created without one a hidden rowid key. A
// secondary index renders from its synced definition through CockroachDB's own
// formatter, which keeps STORING, hash sharding, inverted and partial indexes.
// The columns CockroachDB adds itself (the hidden rowid, a hash-sharded
// index's shard column) are left out. CockroachDB stores the relations of a
// view, an index and a SQL routine body under their database's name, which the
// rendering drops so a definition replays on a database of any name.
// CockroachDB holds no comment on a view, materialized view, sequence or
// routine, so none is written.
//
// CockroachDB's syntax is parsed with its own parser, never pg's.
package catalog

import (
	"fmt"
	"maps"
	"regexp"
	"strconv"

	"slices"
	"strings"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/sem/tree"
	"google.golang.org/protobuf/proto"

	metadatapb "github.com/bytebase/omni/metadata"
)

type metadataIndex = metadatapb.IndexMetadata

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
	// PrintHeader prefixes the restore script with session settings and sets
	// the default tablespace before the first table.
	PrintHeader bool
	// SDLFormat renders the declarative form instead of the restore script.
	// It ignores PrintHeader.
	SDLFormat bool
}

// DatabaseDefinition renders a synced database snapshot as a restore script,
// or with opts.SDLFormat as SDL.
func DatabaseDefinition(metadata *metadatapb.DatabaseSchemaMetadata, opts DefinitionOptions) (string, error) {
	if len(metadata.GetSchemas()) == 0 {
		return "", nil
	}
	if opts.SDLFormat {
		return databaseSDL(metadata), nil
	}
	r := newRenderer(metadata.Name, metadata.Schemas)
	var buf strings.Builder
	if opts.PrintHeader {
		buf.WriteString(header)
	}
	writeSessionSettings(&buf, metadata.Schemas)
	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}
		writeSchema(&buf, schema)
		writeSchemaOwnerAndComment(&buf, schema)
	}
	for _, extension := range metadata.Extensions {
		writeExtension(&buf, extension)
	}
	r.writeTypes(&buf, collectTypes(metadata.Schemas, true))
	for _, schema := range metadata.Schemas {
		if schema.SkipDump {
			continue
		}
		for _, sequence := range schema.Sequences {
			if sequence.SkipDump || isIdentitySequence(schema, sequence) {
				continue
			}
			writeCreateSequence(&buf, schema.Name, sequence)
		}
	}
	if opts.PrintHeader {
		buf.WriteString(setDefaultTableSpace)
	}
	var schemas []*metadatapb.SchemaMetadata
	for _, schema := range metadata.Schemas {
		if !schema.SkipDump {
			schemas = append(schemas, schema)
		}
	}
	r.writeObjects(&buf, schemas)
	for _, schema := range schemas {
		for _, sequence := range schema.Sequences {
			if !sequence.SkipDump && sequence.OwnerTable != "" && sequence.OwnerColumn != "" && !isIdentitySequence(schema, sequence) {
				writeAlterSequenceOwnedBy(&buf, schema.Name, sequence)
			}
		}
	}
	for _, schema := range schemas {
		writeSchemaForeignKeys(&buf, schema)
	}
	for _, schema := range schemas {
		writeSchemaGuards(&buf, schema)
	}
	r.writeLocks(&buf)
	return buf.String(), nil
}

// SchemaDefinition renders one schema and the objects in it.
func SchemaDefinition(schema *metadatapb.SchemaMetadata) (string, error) {
	var buf strings.Builder
	writeSessionSettings(&buf, []*metadatapb.SchemaMetadata{schema})
	writeSchema(&buf, schema)
	writeSchemaOwnerAndComment(&buf, schema)
	r := newRenderer("", []*metadatapb.SchemaMetadata{schema})
	r.writeTypes(&buf, collectTypes([]*metadatapb.SchemaMetadata{schema}, false))
	for _, sequence := range schema.Sequences {
		if !sequence.SkipDump && !isIdentitySequence(schema, sequence) {
			writeCreateSequence(&buf, schema.Name, sequence)
		}
	}
	r.writeObjects(&buf, []*metadatapb.SchemaMetadata{schema})
	for _, sequence := range schema.Sequences {
		if !sequence.SkipDump && sequence.OwnerTable != "" && sequence.OwnerColumn != "" && !isIdentitySequence(schema, sequence) {
			writeAlterSequenceOwnedBy(&buf, schema.Name, sequence)
		}
	}
	writeSchemaForeignKeys(&buf, schema)
	writeSchemaGuards(&buf, schema)
	r.writeLocks(&buf)
	return buf.String(), nil
}

// TableDefinition renders one table, its indexes, its foreign keys, its
// row-level security and its triggers.
func TableDefinition(schema string, table *metadatapb.TableMetadata, sequences []*metadatapb.SequenceMetadata) (string, error) {
	var buf strings.Builder
	owner := &metadatapb.SchemaMetadata{Name: schema, Tables: []*metadatapb.TableMetadata{table}, Sequences: sequences}
	r := newRenderer("", []*metadatapb.SchemaMetadata{owner})
	writeSessionSettings(&buf, []*metadatapb.SchemaMetadata{owner})
	r.writeTable(&buf, schema, table)
	for _, d := range r.flushDefaults() {
		buf.WriteString(d.sql + ";\n\n")
	}
	for _, sequence := range sequences {
		if sequence.OwnerTable == table.Name && sequence.OwnerColumn != "" && !isIdentitySequence(owner, sequence) {
			writeAlterSequenceOwnedBy(&buf, schema, sequence)
		}
	}
	for _, fk := range table.ForeignKeys {
		writeForeignKey(&buf, schema, table.Name, fk)
		if fk.Comment != "" {
			writeConstraintComment(&buf, schema, table.Name, fk.Name, fk.Comment)
		}
	}
	writeGuards(&buf, schema, table)
	r.writeLocks(&buf)
	return buf.String(), nil
}

// ViewDefinition renders one view.
func ViewDefinition(schema string, view *metadatapb.ViewMetadata) (string, error) {
	var buf strings.Builder
	renderer{}.writeView(&buf, schema, view)
	return buf.String(), nil
}

// MaterializedViewDefinition renders one materialized view and its indexes.
func MaterializedViewDefinition(schema string, view *metadatapb.MaterializedViewMetadata) (string, error) {
	var buf strings.Builder
	renderer{}.writeMaterializedView(&buf, schema, view)
	return buf.String(), nil
}

// FunctionDefinition renders one function or procedure.
func FunctionDefinition(schema string, function *metadatapb.FunctionMetadata) (string, error) {
	var buf strings.Builder
	renderer{}.writeFunction(&buf, schema, function)
	return buf.String(), nil
}

// SequenceDefinition renders one sequence.
func SequenceDefinition(schema string, sequence *metadatapb.SequenceMetadata) (string, error) {
	var buf strings.Builder
	writeCreateSequence(&buf, schema, sequence)
	if sequence.OwnerColumn != "" && sequence.OwnerTable != "" {
		writeAlterSequenceOwnedBy(&buf, schema, sequence)
	}
	return buf.String(), nil
}

// renderer writes the objects of one database. database is the database's
// own name, dropped from the relations a definition names; it is empty when
// one object is rendered alone, which then keeps its names as stored.
type renderer struct {
	database string
	// userTypes maps an enum or composite type as the sync states a column
	// of it, schema and name unquoted, to the name a definition writes.
	userTypes map[string]string
	// identities maps an identity column, by identityKey, to the sequence it
	// owns, whose options its GENERATED AS IDENTITY states.
	identities map[string]*metadatapb.SequenceMetadata
	// sequences holds the relations that exist where the next table is
	// written, as schema\x00name: every sequence no identity owns, and the
	// tables and identity sequences written so far, whose names an identity's
	// sequence cannot take.
	sequences map[string]bool
	// identityNames maps the identities' sequences, by sequenceKey, to their
	// schema and name; pendingRoutines holds the routines still to be
	// written, by object ID, and routinesByName their IDs by name and
	// schema.name; deferred holds the defaults that call either before it
	// exists, which flushDefaults writes once all do.
	identityNames   map[string][2]string
	pendingRoutines map[string]bool
	routinesByName  map[string][]string
	deferred        *[]deferredDefault
	// locks maps the tables written that were locked, by object ID, to the
	// lock flushLocks sets again.
	locks map[string]tableLock
}

// tableLock is the statement that locks a table's schema.
type tableLock struct {
	schema, table, sql string
}

// deferredDefault is a column default set after CREATE TABLE.
type deferredDefault struct {
	schema, table, column, sql string
}

// newRenderer builds the renderer of schemas. Where two schemas hold the same
// identity column, as a migration's target and source do, the first wins.
func newRenderer(database string, schemas []*metadatapb.SchemaMetadata) renderer {
	r := renderer{database: database, userTypes: make(map[string]string), identities: make(map[string]*metadatapb.SequenceMetadata), sequences: make(map[string]bool), identityNames: make(map[string][2]string), pendingRoutines: make(map[string]bool), routinesByName: make(map[string][]string), deferred: new([]deferredDefault), locks: make(map[string]tableLock)}
	for _, schema := range schemas {
		for _, t := range collectTypes([]*metadatapb.SchemaMetadata{schema}, false) {
			r.userTypes[schema.Name+"."+t.name()] = quoteIdent(schema.Name) + "." + quoteIdent(t.name())
		}
		for _, sequence := range schema.Sequences {
			key := identityKey(schema.Name, sequence.OwnerTable, sequence.OwnerColumn)
			if !isIdentitySequence(schema, sequence) {
				r.sequences[schema.Name+"\x00"+sequence.Name] = true
			} else if _, ok := r.identities[key]; !ok {
				r.identities[key] = sequence
				r.identityNames[sequenceKey(schema.Name, sequence.Name)] = [2]string{schema.Name, sequence.Name}
			}
		}
	}
	return r
}

func identityKey(schema, table, column string) string {
	return schema + "\x00" + table + "\x00" + column
}

// isIdentitySequence reports whether sequence is the one an identity column
// of schema owns. The column's GENERATED AS IDENTITY creates and drops it.
func isIdentitySequence(schema *metadatapb.SchemaMetadata, sequence *metadatapb.SequenceMetadata) bool {
	if sequence.OwnerTable == "" || sequence.OwnerColumn == "" {
		return false
	}
	table := schemaTable(schema, sequence.OwnerTable)
	if table == nil {
		return false
	}
	column := findColumn(table, sequence.OwnerColumn)
	return column != nil && column.IdentityGeneration != metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED
}

// identityOptions writes the options of an identity column's sequence that
// differ from those CREATE TABLE derives for it, in parentheses.
func identityOptions(column *metadatapb.ColumnMetadata, sequence *metadatapb.SequenceMetadata) string {
	if sequence == nil {
		return ""
	}
	sequence = createdIdentitySequence(column, sequence)
	derived := &metadatapb.SequenceMetadata{DataType: sequence.DataType, Increment: sequence.Increment}
	_ = applySequenceOptions(derived, nil, true)
	// The derived start follows the bounds the sequence states.
	start := &metadatapb.SequenceMetadata{DataType: sequence.DataType, Increment: sequence.Increment, MinValue: sequence.MinValue, MaxValue: sequence.MaxValue}
	_ = applySequenceOptions(start, nil, true)
	var options []string
	for _, option := range [][3]string{
		{"START WITH", sequence.Start, start.Start},
		{"INCREMENT BY", derived.Increment, "1"},
		{"MINVALUE", sequence.MinValue, derived.MinValue},
		{"MAXVALUE", sequence.MaxValue, derived.MaxValue},
		{"CACHE", cacheSize(sequence.CacheSize), "1"},
		{"PER NODE CACHE", cacheSize(sequence.NodeCacheSize), "1"},
	} {
		if option[1] != option[2] {
			options = append(options, option[0]+" "+option[1])
		}
	}
	if sequence.Virtual {
		options = append(options, "VIRTUAL")
	}
	if sequence.Cycle {
		options = append(options, "CYCLE")
	}
	if len(options) == 0 {
		return ""
	}
	return " (" + strings.Join(options, " ") + ")"
}

// createdIdentitySequence is an identity column's sequence as CREATE TABLE
// makes it: of the column's integer type. ALTER TABLE makes it INT8 whatever
// the column's type, so a bound at INT8's limit is the column type's.
func createdIdentitySequence(column *metadatapb.ColumnMetadata, sequence *metadatapb.SequenceMetadata) *metadatapb.SequenceMetadata {
	typ := identityType(column.Type)
	if sequence.DataType == typ {
		return sequence
	}
	// A bound or start past the column type's limit admits no other value of
	// the column, and CREATE TABLE takes none past it, so it becomes the
	// limit.
	created := proto.CloneOf(sequence)
	created.DataType = typ
	limit := sequenceLimit(typ)
	for _, value := range []*string{&created.MinValue, &created.MaxValue, &created.Start} {
		if v, err := strconv.ParseInt(*value, 10, 64); err == nil {
			*value = strconv.FormatInt(min(max(v, -limit-1), limit), 10)
		}
	}
	return created
}

// writeIdentityRenames renames each identity's sequence renamed since its
// table was created, from the name CREATE TABLE gives it.
func (r renderer) writeIdentityRenames(buf *strings.Builder, schema, table string, columns []*metadatapb.ColumnMetadata) {
	var renames [][2]string
	for _, column := range columns {
		sequence := r.identities[identityKey(schema, table, column.Name)]
		if sequence == nil {
			continue
		}
		created := r.createdSequenceName(schema, table, column.Name)
		r.sequences[schema+"\x00"+created] = true
		if created != sequence.Name {
			renames = append(renames, [2]string{created, sequence.Name})
		}
	}
	taken := func(name string) bool { return r.sequences[schema+"\x00"+name] }
	for _, rename := range orderRenames(renames, taken) {
		fmt.Fprintf(buf, "ALTER SEQUENCE %s.%s RENAME TO %s.%s;\n\n", quoteIdent(schema), quoteIdent(rename[0]), quoteIdent(schema), quoteIdent(rename[1]))
		delete(r.sequences, schema+"\x00"+rename[0])
		r.sequences[schema+"\x00"+rename[1]] = true
	}
}

// orderRenames orders sequence renames, from and to, so that none renames to
// a name another still holds, moving one of a cycle aside to a free name.
func orderRenames(renames [][2]string, taken func(string) bool) [][2]string {
	var ordered [][2]string
	pending := slices.Clone(renames)
	// An aside name is free of the namespace and of every name a rename of
	// the batch holds or takes.
	used := func(name string) bool {
		return taken(name) || slices.ContainsFunc(renames, func(r [2]string) bool { return r[0] == name || r[1] == name }) ||
			slices.ContainsFunc(ordered, func(r [2]string) bool { return r[1] == name })
	}
	for len(pending) > 0 {
		i := slices.IndexFunc(pending, func(p [2]string) bool {
			return !slices.ContainsFunc(pending, func(q [2]string) bool { return q[0] == p[1] })
		})
		if i < 0 {
			aside := pending[0][0] + "_renaming"
			for n := 1; used(aside); n++ {
				aside = pending[0][0] + "_renaming" + strconv.Itoa(n)
			}
			ordered = append(ordered, [2]string{pending[0][0], aside})
			pending[0][0] = aside
			continue
		}
		ordered = append(ordered, pending[i])
		pending = slices.Delete(pending, i, i+1)
	}
	return ordered
}

// created records a relation written, whose name an identity's sequence
// written later cannot take.
func (r renderer) created(schema, name string) {
	if r.sequences != nil {
		r.sequences[schema+"\x00"+name] = true
	}
}

// createdSequenceName is the name CREATE TABLE gives the sequence of an
// identity column: <table>_<column>_seq, numbered past a name a sequence that
// exists holds.
func (r renderer) createdSequenceName(schema, table, column string) string {
	base := table + "_" + column + "_seq"
	name := base
	for n := 1; r.sequences[schema+"\x00"+name]; n++ {
		name = base + strconv.Itoa(n)
	}
	return name
}

// identityType is the type of the sequence CREATE TABLE makes for an identity
// column of the integer type typ, as the sync or SDL states it.
func identityType(typ string) string {
	switch strings.ToUpper(typ) {
	case "SMALLINT", "INT2":
		return "INT2"
	case "INTEGER", "INT4":
		return "INT4"
	}
	return "INT8"
}

func identityGeneration(column *metadatapb.ColumnMetadata) string {
	if column.IdentityGeneration == metadatapb.ColumnMetadata_ALWAYS {
		return "ALWAYS"
	}
	return "BY DEFAULT"
}

// tableFamilies returns the column families of a table over columns, the
// columns CREATE TABLE declares: one family named primary when the table
// states none, and every column no family names in the first family, where
// CockroachDB puts it.
func tableFamilies(table *metadatapb.TableMetadata, columns []*metadatapb.ColumnMetadata) []*metadatapb.ColumnFamilyMetadata {
	// A virtual computed column is stored in no family.
	declared := make(map[string]bool)
	for _, column := range columns {
		declared[column.Name] = !isVirtual(column)
	}
	families := []*metadatapb.ColumnFamilyMetadata{{Name: "primary"}}
	if len(table.ColumnFamilies) > 0 {
		families = nil
		for _, family := range table.ColumnFamilies {
			f := &metadatapb.ColumnFamilyMetadata{Name: family.Name}
			for _, column := range family.Columns {
				if declared[column] {
					f.Columns = append(f.Columns, column)
					delete(declared, column)
				}
			}
			families = append(families, f)
		}
	}
	for _, column := range columns {
		if declared[column.Name] {
			families[0].Columns = append(families[0].Columns, column.Name)
		}
	}
	return families
}

func isVirtual(column *metadatapb.ColumnMetadata) bool {
	return column.Generation != nil && column.Generation.Type == metadatapb.GenerationMetadata_TYPE_VIRTUAL
}

// familyClauses returns the FAMILY clauses of a CREATE TABLE declaring
// columns, none for a table with one family named primary.
func familyClauses(table *metadatapb.TableMetadata, columns []*metadatapb.ColumnMetadata) []string {
	if len(table.ColumnFamilies) == 0 {
		return nil
	}
	// The first family outlives its last column, but v25.2.3 takes no empty
	// FAMILY f () it states, so an empty family is left out.
	var clauses []string
	for _, family := range tableFamilies(table, columns) {
		if len(family.Columns) > 0 {
			clauses = append(clauses, fmt.Sprintf("FAMILY %s (%s)", quoteIdent(family.Name), quoteList(family.Columns)))
		}
	}
	return clauses
}

// typeName returns a synced column type as a definition writes it. The sync
// states a user-defined type as schema.name, unquoted, so a name that needs
// quoting is quoted from the snapshot's own types.
func (r renderer) typeName(t string) string {
	if quoted, ok := r.userTypes[t]; ok {
		return quoted
	}
	if element, ok := strings.CutSuffix(t, "[]"); ok {
		if quoted, ok := r.userTypes[element]; ok {
			return quoted + "[]"
		}
	}
	// Rendered without its snapshot, as TableDefinition renders, a schema.name
	// type is quoted part by part where a part needs it.
	if schema, name, ok := strings.Cut(t, "."); ok && !strings.ContainsAny(t, `"()`) && !strings.Contains(name, ".") {
		array := ""
		if element, ok := strings.CutSuffix(name, "[]"); ok {
			name, array = element, "[]"
		}
		// CockroachDB's encoding quotes what needs it: case, spaces and
		// reserved words such as select.
		return tree.NameString(schema) + "." + tree.NameString(name) + array
	}
	return columnType(t)
}

// writeObjects writes the functions, tables, views and materialized views of
// schemas, each after the objects it depends on.
func (r renderer) writeObjects(buf *strings.Builder, schemas []*metadatapb.SchemaMetadata) {
	r.awaitRoutines(schemas)
	for _, object := range orderObjects(schemas) {
		switch {
		case object.function != nil:
			r.writeFunction(buf, object.schema, object.function)
		case object.table != nil:
			r.writeTable(buf, object.schema, object.table)
		case object.view != nil:
			r.writeView(buf, object.schema, object.view)
		case object.materializedView != nil:
			r.writeMaterializedView(buf, object.schema, object.materializedView)
		}
	}
	for _, d := range r.flushDefaults() {
		buf.WriteString(d.sql + ";\n\n")
	}
}

// awaitRoutines records the routines of schemas as still to be written.
func (r renderer) awaitRoutines(schemas []*metadatapb.SchemaMetadata) {
	for _, schema := range schemas {
		for _, function := range schema.Functions {
			if !function.SkipDump {
				id := getObjectID(schema.Name, metadataFuncIdentity(function))
				r.pendingRoutines[id] = true
				r.routinesByName[function.Name] = append(r.routinesByName[function.Name], id)
				r.routinesByName[schema.Name+"."+function.Name] = append(r.routinesByName[schema.Name+"."+function.Name], id)
			}
		}
	}
}

// flushDefaults returns the deferred defaults and forgets them.
func (r renderer) flushDefaults() []deferredDefault {
	deferred := *r.deferred
	*r.deferred = nil
	return deferred
}

// objectRef is one function, table, view or materialized view of a schema.
type objectRef struct {
	schema           string
	function         *metadatapb.FunctionMetadata
	table            *metadatapb.TableMetadata
	view             *metadatapb.ViewMetadata
	materializedView *metadatapb.MaterializedViewMetadata
}

// orderObjects returns the functions, tables, views and materialized views of
// schemas, each after the objects it depends on.
func orderObjects(schemas []*metadatapb.SchemaMetadata) []objectRef {
	graph := newDefinitionGraph()
	functions := make(map[string]*metadatapb.FunctionMetadata)
	tables := make(map[string]*metadatapb.TableMetadata)
	views := make(map[string]*metadatapb.ViewMetadata)
	materializedViews := make(map[string]*metadatapb.MaterializedViewMetadata)
	functionsByName := make(map[string][]string)
	// An identity column's table creates its sequence, so what calls the
	// sequence follows the table.
	identityOwners := make(map[string]string)
	for _, schema := range schemas {
		for _, sequence := range schema.Sequences {
			if isIdentitySequence(schema, sequence) {
				identityOwners[sequenceKey(schema.Name, sequence.Name)] = getObjectID(schema.Name, sequence.OwnerTable)
			}
		}
		for _, function := range schema.Functions {
			if function.SkipDump {
				continue
			}
			id := getObjectID(schema.Name, metadataFuncIdentity(function))
			functions[id] = function
			graph.AddNode(id)
			functionsByName[schema.Name+"."+function.Name] = append(functionsByName[schema.Name+"."+function.Name], id)
			functionsByName[function.Name] = append(functionsByName[function.Name], id)
		}
	}
	for _, schema := range schemas {
		for _, table := range schema.Tables {
			if table.SkipDump {
				continue
			}
			id := getObjectID(schema.Name, table.Name)
			tables[id] = table
			graph.AddNode(id)
			// A column default, ON UPDATE or check that calls a function or
			// an identity's sequence follows it. A default or ON UPDATE that
			// would close a cycle drops its edge: writeCreateTable sets it
			// once what it calls exists.
			var exprs []string
			deferrable := make(map[int]bool)
			for _, column := range table.Columns {
				deferrable[len(exprs)], deferrable[len(exprs)+1] = true, true
				exprs = append(exprs, column.Default, column.OnUpdate)
			}
			for _, check := range table.CheckConstraints {
				exprs = append(exprs, check.Expression)
			}
			for i, expr := range exprs {
				for _, sequence := range usedSequences(expr) {
					if owner, ok := identityOwners[sequence]; ok && owner != id {
						if deferrable[i] {
							graph.AddSoftEdge(owner, id)
						} else {
							graph.AddEdge(owner, id)
						}
					}
				}
				for _, call := range expressionCalls(expr) {
					called, ambiguous := calledOverloads(call, functionsByName)
					for _, functionID := range called {
						if ambiguous || deferrable[i] {
							graph.AddSoftEdge(functionID, id)
						} else {
							graph.AddEdge(functionID, id)
						}
					}
				}
			}
		}
		for _, view := range schema.Views {
			if view.SkipDump {
				continue
			}
			id := getObjectID(schema.Name, view.Name)
			views[id] = view
			graph.AddNode(id)
			for _, dependency := range view.DependencyColumns {
				graph.AddEdge(getObjectID(dependency.Schema, dependency.Table), id)
			}
			for _, sequence := range sequenceCalls(view.Definition) {
				if owner, ok := identityOwners[sequence]; ok {
					graph.AddEdge(owner, id)
				}
			}
			// The sync states a dependency per column read, so a relation the
			// query reads without naming a column comes from the query.
			for _, relation := range queryRelations(view.Definition) {
				graph.AddEdge(relation, id)
			}
		}
		for _, view := range schema.MaterializedViews {
			if view.SkipDump {
				continue
			}
			id := getObjectID(schema.Name, view.Name)
			materializedViews[id] = view
			graph.AddNode(id)
			for _, dependency := range view.DependencyColumns {
				graph.AddEdge(getObjectID(dependency.Schema, dependency.Table), id)
			}
			for _, sequence := range sequenceCalls(view.Definition) {
				if owner, ok := identityOwners[sequence]; ok {
					graph.AddEdge(owner, id)
				}
			}
			// The sync states a dependency per column read, so a relation the
			// query reads without naming a column comes from the query.
			for _, relation := range queryRelations(view.Definition) {
				graph.AddEdge(relation, id)
			}
		}
	}
	// CockroachDB resolves what a routine body names when it creates the
	// routine, and the sync records no routine dependencies, so a routine
	// follows the relations its body reads and the routines it calls, read on
	// CockroachDB's tree.
	for _, functionID := range sortedMapIDs(functions) {
		function := functions[functionID]
		for _, relation := range routineRelations(function.Definition) {
			graph.AddEdge(relation, functionID)
		}
		for _, sequence := range routineSequences(function.Definition) {
			if owner, ok := identityOwners[sequence]; ok {
				graph.AddEdge(owner, functionID)
			}
		}
		for _, call := range routineCalls(function.Definition) {
			called, ambiguous := calledOverloads(call, functionsByName)
			for _, calledID := range called {
				if ambiguous {
					graph.AddSoftEdge(calledID, functionID)
				} else {
					graph.AddEdge(calledID, functionID)
				}
			}
		}
	}
	ordered, err := graph.Sort()
	if err != nil {
		// A cycle falls back to tables, views, materialized views, functions.
		ordered = nil
		ordered = append(ordered, sortedMapIDs(tables)...)
		ordered = append(ordered, sortedMapIDs(views)...)
		ordered = append(ordered, sortedMapIDs(materializedViews)...)
		ordered = append(ordered, sortedMapIDs(functions)...)
	}
	var objects []objectRef
	for _, id := range ordered {
		object := objectRef{
			schema:           getSchemaNameFromID(id),
			function:         functions[id],
			table:            tables[id],
			view:             views[id],
			materializedView: materializedViews[id],
		}
		if object.function != nil || object.table != nil || object.view != nil || object.materializedView != nil {
			objects = append(objects, object)
		}
	}
	return objects
}

// writeTable writes CREATE TABLE with its primary key and checks, the table's
// comments, and its secondary indexes.
func (r renderer) writeTable(buf *strings.Builder, schema string, table *metadatapb.TableMetadata) {
	r.created(schema, table.Name)
	columns, primary, checks := tableShape(table)
	r.writeCreateTable(buf, schema, table, columns, primary, checks)
	buf.WriteString(tablePartitions(table))
	unlocked, locked := withoutSchemaLock(table)
	writeStorageParams(buf, unlocked)
	writeLocality(buf, table)
	buf.WriteString(";\n\n")
	r.writeIdentityRenames(buf, schema, table.Name, columns)
	if table.Owner != "" {
		fmt.Fprintf(buf, "ALTER TABLE %s.%s OWNER TO %s;\n\n", quoteIdent(schema), quoteIdent(table.Name), quoteIdent(table.Owner))
	}
	if table.Comment != "" {
		writeRelationComment(buf, "TABLE", schema, table.Name, table.Comment)
	}
	for _, column := range columns {
		if column.Comment != "" {
			writeColumnComment(buf, schema, table.Name, column)
		}
	}
	writeHiddenKeyComment(buf, schema, table, columns)
	for _, unique := range table.UniqueConstraints {
		if unique.NotValidated {
			fmt.Fprintf(buf, "ALTER TABLE %s.%s ADD %s;\n\n", quoteIdent(schema), quoteIdent(table.Name), addUniqueClause(unique))
		}
		if unique.Comment != "" {
			writeConstraintComment(buf, schema, table.Name, unique.Name, unique.Comment)
		}
	}
	for _, check := range checks {
		if check.NotValidated {
			fmt.Fprintf(buf, "ALTER TABLE %s.%s ADD %s;\n\n", quoteIdent(schema), quoteIdent(table.Name), checkClause(check))
		}
		if check.Comment != "" {
			writeConstraintComment(buf, schema, table.Name, check.Name, check.Comment)
		}
	}
	r.writeIndexes(buf, schema, table.Name, table.Indexes)
	if locked {
		r.locks[getObjectID(schema, table.Name)] = tableLock{schema, table.Name, fmt.Sprintf("ALTER TABLE %s.%s SET (%s = true)", quoteIdent(schema), quoteIdent(table.Name), schemaLocked)}
	}
}

// schemaLocked is the storage parameter that locks a table's schema. CockroachDB
// 24.1 refuses every index, foreign key and default a locked table is given.
const schemaLocked = "schema_locked"

// withoutSchemaLock returns a table without schema_locked, and whether it was
// locked.
func withoutSchemaLock(table *metadatapb.TableMetadata) (*metadatapb.TableMetadata, bool) {
	if !strings.Contains(table.CreateOptions, schemaLocked) {
		return table, false
	}
	params, err := storageParams(table.CreateOptions)
	if err != nil {
		return table, false
	}
	lock := params.GetVal(schemaLocked)
	if lock == nil || storageParamKey(lock) != "true" {
		return table, false
	}
	unlocked := &metadatapb.TableMetadata{CreateOptions: formatStorageParams(slices.DeleteFunc(params, func(param tree.StorageParam) bool {
		return param.Key == schemaLocked
	}))}
	return unlocked, true
}

// flushLocks returns the locks of the tables written, to set once nothing else
// changes the tables.
func (r renderer) flushLocks() []tableLock {
	var locks []tableLock
	for _, id := range slices.Sorted(maps.Keys(r.locks)) {
		locks = append(locks, r.locks[id])
	}
	clear(r.locks)
	return locks
}

func (r renderer) writeLocks(buf *strings.Builder) {
	for _, lock := range r.flushLocks() {
		buf.WriteString(lock.sql + ";\n\n")
	}
}

// checkClause renders a check as the constraint ALTER TABLE adds.
func checkClause(check *metadatapb.CheckConstraintMetadata) string {
	clause := fmt.Sprintf("CONSTRAINT %s CHECK %s", quoteIdent(check.Name), check.Expression)
	if check.NotValidated {
		clause += " NOT VALID"
	}
	return clause
}

// writeIndexes writes the secondary indexes of a table or materialized view
// and every comment on an index or on the constraint it backs, the primary
// key's included.
func (r renderer) writeIndexes(buf *strings.Builder, schema, table string, indexes []*metadatapb.IndexMetadata) {
	for _, index := range indexes {
		if !index.Primary {
			buf.WriteString(indexStatement(schema, table, index))
			buf.WriteString(";\n\n")
		}
		if index.Comment != "" {
			writeIndexComment(buf, schema, table, index)
		}
		if index.ConstraintComment != "" {
			writeConstraintComment(buf, schema, table, index.Name, index.ConstraintComment)
		}
	}
}

// writeHiddenKeyComment writes the comment on the hidden rowid of a table
// whose definition leaves the column out of columns.
func writeHiddenKeyComment(buf *strings.Builder, schema string, table *metadatapb.TableMetadata, columns []*metadatapb.ColumnMetadata) {
	if column, _ := hiddenKey(table); column.GetComment() != "" && findColumnIn(columns, column.Name) == nil {
		writeColumnComment(buf, schema, table.Name, column)
	}
}

// tableShape returns the columns, primary key and checks CREATE TABLE
// declares, leaving out what CockroachDB adds itself: the hidden rowid key of a
// table created without one, and the hidden shard column of a hash-sharded
// index with the check that bounds it, which the index creates again.
func tableShape(table *metadatapb.TableMetadata) ([]*metadatapb.ColumnMetadata, *metadatapb.IndexMetadata, []*metadatapb.CheckConstraintMetadata) {
	return tableShapeKeeping(table, holdsFirstFamily(table))
}

// tableShapeKeeping is tableShape keeping the hidden key with keepKey, as a
// migration does on both sides when either needs it.
func tableShapeKeeping(table *metadatapb.TableMetadata, keepKey bool) ([]*metadatapb.ColumnMetadata, *metadatapb.IndexMetadata, []*metadatapb.CheckConstraintMetadata) {
	var primary *metadatapb.IndexMetadata
	for _, index := range table.Indexes {
		if index.Primary {
			primary = index
			break
		}
	}
	implicit := ""
	if primary != nil && len(primary.Expressions) == 1 {
		for _, column := range table.Columns {
			if column.Name == primary.Expressions[0] && isImplicitRowID(column) && !keepKey {
				implicit = column.Name
				primary = nil
				break
			}
		}
	}
	columns := make([]*metadatapb.ColumnMetadata, 0, len(table.Columns))
	shardChecks := make(map[string]bool)
	for _, column := range table.Columns {
		if isShardColumn(column) {
			shardChecks["check_"+column.Name] = true
			continue
		}
		if column.Name != implicit {
			columns = append(columns, column)
		}
	}
	checks := make([]*metadatapb.CheckConstraintMetadata, 0, len(table.CheckConstraints))
	for _, check := range table.CheckConstraints {
		if !shardChecks[check.Name] {
			checks = append(checks, check)
		}
	}
	return columns, primary, checks
}

// holdsFirstFamily reports whether the hidden key is the only column of the
// table's first family besides shard columns. Left out, it would leave the
// family empty, and a definition without the family puts the key elsewhere.
func holdsFirstFamily(table *metadatapb.TableMetadata) bool {
	if len(table.ColumnFamilies) == 0 {
		return false
	}
	for _, name := range table.ColumnFamilies[0].Columns {
		if column := findColumn(table, name); column == nil || !isImplicitRowID(column) && !isShardColumn(column) {
			return false
		}
	}
	return true
}

// isImplicitRowID reports whether column is the hidden key CockroachDB gives a
// table created without a primary key.
func isImplicitRowID(column *metadatapb.ColumnMetadata) bool {
	return column.IsInvisible && implicitRowID.MatchString(column.Name) && column.Default == "unique_rowid()"
}

// implicitRowID matches the names CockroachDB gives the key it adds: rowid,
// or rowid_N when a column already holds the name.
var implicitRowID = regexp.MustCompile(`^rowid(_[0-9]+)?$`)

// isShardColumn reports whether column is the hidden column of a hash-sharded
// index or primary key.
func isShardColumn(column *metadatapb.ColumnMetadata) bool {
	return column.IsInvisible && strings.HasPrefix(column.Name, "crdb_internal_")
}

func (r renderer) writeCreateTable(buf *strings.Builder, schema string, table *metadatapb.TableMetadata, columns []*metadatapb.ColumnMetadata, primary *metadatapb.IndexMetadata, checks []*metadatapb.CheckConstraintMetadata) {
	fmt.Fprintf(buf, "CREATE TABLE %s.%s (", quoteIdent(schema), quoteIdent(table.Name))
	first := true
	sep := func() {
		if first {
			first = false
			buf.WriteString("\n    ")
			return
		}
		buf.WriteString(",\n    ")
	}
	for _, column := range columns {
		sep()
		// A default or ON UPDATE calling an identity's sequence or a routine
		// not created yet, as in a cycle through the table's own identity,
		// is set once every object exists.
		pending := func(expr string) bool {
			return slices.ContainsFunc(usedSequences(expr), func(name string) bool {
				id, ok := r.identityNames[name]
				return ok && !r.sequences[id[0]+"\x00"+id[1]]
			}) || slices.ContainsFunc(expressionCalls(expr), func(call routineCall) bool {
				called, _ := calledOverloads(call, r.routinesByName)
				return slices.ContainsFunc(called, func(id string) bool { return r.pendingRoutines[id] })
			})
		}
		for _, clause := range []struct {
			text *string
			set  string
		}{{&column.Default, "SET DEFAULT"}, {&column.OnUpdate, "SET ON UPDATE"}} {
			if *clause.text == "" || !pending(*clause.text) {
				continue
			}
			*r.deferred = append(*r.deferred, deferredDefault{schema: schema, table: table.Name, column: column.Name,
				sql: fmt.Sprintf("ALTER TABLE %s.%s ALTER COLUMN %s %s %s", quoteIdent(schema), quoteIdent(table.Name), quoteIdent(column.Name), clause.set, defaultExpression(*clause.text))})
		}
		written := column
		if column.Default != "" && pending(column.Default) || column.OnUpdate != "" && pending(column.OnUpdate) {
			written = proto.CloneOf(column)
			if pending(column.Default) {
				written.Default = ""
			}
			if pending(column.OnUpdate) {
				written.OnUpdate = ""
			}
		}
		r.writeColumnDefinition(buf, schema, table.Name, written)
	}
	if primary != nil {
		sep()
		buf.WriteString(primaryKeyClause(primary))
	}
	for _, check := range checks {
		if check.NotValidated {
			// CREATE TABLE reads NOT VALID and validates the check anyway.
			continue
		}
		sep()
		buf.WriteString(checkClause(check))
	}
	for _, unique := range table.UniqueConstraints {
		if !unique.NotValidated {
			sep()
			buf.WriteString(uniqueClause(unique))
		}
	}
	for _, family := range familyClauses(table, columns) {
		sep()
		buf.WriteString(family)
	}
	buf.WriteString("\n)")
}

func (r renderer) writeColumnDefinition(buf *strings.Builder, schema, table string, column *metadatapb.ColumnMetadata) {
	fmt.Fprintf(buf, "%s %s", quoteIdent(column.Name), r.typeName(column.Type))
	if column.Collation != "" {
		fmt.Fprintf(buf, " COLLATE %s", quoteIdent(column.Collation))
	}
	if column.IsInvisible {
		buf.WriteString(" NOT VISIBLE")
	}
	if column.IdentityGeneration != metadatapb.ColumnMetadata_IDENTITY_GENERATION_UNSPECIFIED {
		fmt.Fprintf(buf, " GENERATED %s AS IDENTITY%s", identityGeneration(column), identityOptions(column, r.identities[identityKey(schema, table, column.Name)]))
	} else if column.Generation != nil {
		storage := "STORED"
		if column.Generation.Type == metadatapb.GenerationMetadata_TYPE_VIRTUAL {
			storage = "VIRTUAL"
		}
		fmt.Fprintf(buf, " AS (%s) %s", column.Generation.Expression, storage)
	} else if column.Default != "" {
		buf.WriteString(" DEFAULT ")
		buf.WriteString(defaultExpression(column.Default))
	}
	if column.OnUpdate != "" {
		buf.WriteString(" ON UPDATE ")
		buf.WriteString(defaultExpression(column.OnUpdate))
	}
	if !column.Nullable {
		buf.WriteString(" NOT NULL")
	}
}

// writeStorageParams writes a table's storage parameters, row-level TTL among
// them, which the sync keeps in CreateOptions as CockroachDB lists them.
func writeStorageParams(buf *strings.Builder, table *metadatapb.TableMetadata) {
	if table.CreateOptions != "" {
		fmt.Fprintf(buf, " WITH (%s)", table.CreateOptions)
	}
}

func writeSchemaForeignKeys(buf *strings.Builder, schema *metadatapb.SchemaMetadata) {
	for _, table := range schema.Tables {
		if table.SkipDump {
			continue
		}
		for _, fk := range table.ForeignKeys {
			writeForeignKey(buf, schema.Name, table.Name, fk)
			if fk.Comment != "" {
				writeConstraintComment(buf, schema.Name, table.Name, fk.Name, fk.Comment)
			}
		}
	}
}

func writeForeignKey(buf *strings.Builder, schema, table string, fk *metadatapb.ForeignKeyMetadata) {
	fmt.Fprintf(buf, "ALTER TABLE %s.%s\n    ADD CONSTRAINT %s FOREIGN KEY (%s)\n    REFERENCES %s.%s (%s)",
		quoteIdent(schema), quoteIdent(table), quoteIdent(fk.Name), quoteList(fk.Columns),
		quoteIdent(fk.ReferencedSchema), quoteIdent(fk.ReferencedTable), quoteList(fk.ReferencedColumns))
	// MATCH SIMPLE is the default and is omitted.
	if fk.MatchType == "FULL" {
		buf.WriteString("\n    MATCH FULL")
	}
	if fk.OnDelete != "" && fk.OnDelete != "NO ACTION" {
		buf.WriteString("\n    ON DELETE " + fk.OnDelete)
	}
	if fk.OnUpdate != "" && fk.OnUpdate != "NO ACTION" {
		buf.WriteString("\n    ON UPDATE " + fk.OnUpdate)
	}
	if fk.NotValidated {
		buf.WriteString("\n    NOT VALID")
	}
	buf.WriteString(";\n\n")
}

func quoteList(names []string) string {
	quoted := make([]string, len(names))
	for i, name := range names {
		quoted[i] = quoteIdent(name)
	}
	return strings.Join(quoted, ", ")
}

func (r renderer) writeView(buf *strings.Builder, schema string, view *metadatapb.ViewMetadata) {
	r.created(schema, view.Name)
	fmt.Fprintf(buf, "CREATE VIEW %s.%s%s AS \n%s;\n\n", quoteIdent(schema), quoteIdent(view.Name), columnList(view.Columns), r.query(view.Definition))
}

func (r renderer) writeMaterializedView(buf *strings.Builder, schema string, view *metadatapb.MaterializedViewMetadata) {
	r.created(schema, view.Name)
	// Not WITH NO DATA: CockroachDB indexes only a populated materialized view.
	fmt.Fprintf(buf, "CREATE MATERIALIZED VIEW %s.%s%s AS \n%s;\n\n", quoteIdent(schema), quoteIdent(view.Name), columnList(view.Columns), r.query(view.Definition))
	r.writeIndexes(buf, schema, view.Name, materializedViewIndexes(view))
}

// columnList is a view's synced output names as CREATE VIEW lists them,
// leaving out a hidden column (a materialized view's rowid). CockroachDB keeps
// the list out of the query it stores, so it is written from the columns.
func columnList(columns []*metadatapb.ColumnMetadata) string {
	var names []string
	for _, column := range columns {
		if !column.IsInvisible {
			names = append(names, column.Name)
		}
	}
	if len(names) == 0 {
		return ""
	}
	return " (" + quoteList(names) + ")"
}

// materializedViewIndexes leaves out the hidden rowid key CockroachDB gives
// every materialized view.
func materializedViewIndexes(view *metadatapb.MaterializedViewMetadata) []*metadatapb.IndexMetadata {
	var indexes []*metadatapb.IndexMetadata
	for _, index := range view.Indexes {
		if index.Primary && len(index.Expressions) == 1 && strings.HasPrefix(index.Expressions[0], "rowid") {
			continue
		}
		indexes = append(indexes, index)
	}
	return indexes
}

func (r renderer) query(definition string) string {
	if r.database == "" {
		return strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(definition), ";"))
	}
	return relationQuery(definition, r.database)
}

func (r renderer) writeFunction(buf *strings.Builder, schema string, function *metadatapb.FunctionMetadata) {
	if r.pendingRoutines != nil {
		delete(r.pendingRoutines, getObjectID(schema, metadataFuncIdentity(function)))
	}
	definition := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(function.Definition), ";"))
	if r.database != "" {
		definition = routineDefinition(definition, r.database)
	}
	buf.WriteString(definition)
	buf.WriteString(";\n\n")
}

func writeSchema(buf *strings.Builder, schema *metadatapb.SchemaMetadata) {
	if schema.Name == "public" {
		return
	}
	fmt.Fprintf(buf, "CREATE SCHEMA IF NOT EXISTS %s;\n\n", quoteIdent(schema.Name))
}

// writeSchemaOwnerAndComment restores a schema's owner and comment. The public
// schema already exists and keeps its owner, so only its comment is written.
func writeSchemaOwnerAndComment(buf *strings.Builder, schema *metadatapb.SchemaMetadata) {
	if schema.Name != "public" && schema.Owner != "" {
		fmt.Fprintf(buf, "ALTER SCHEMA %s OWNER TO %s;\n\n", quoteIdent(schema.Name), quoteIdent(schema.Owner))
	}
	if schema.Comment != "" {
		fmt.Fprintf(buf, "COMMENT ON SCHEMA %s IS '%s';\n\n", quoteIdent(schema.Name), escapeSingleQuote(schema.Comment))
	}
}

func writeExtension(buf *strings.Builder, extension *metadatapb.ExtensionMetadata) {
	fmt.Fprintf(buf, "CREATE EXTENSION IF NOT EXISTS %s", quoteIdent(extension.Name))
	if extension.Schema != "" {
		fmt.Fprintf(buf, " WITH SCHEMA %s", quoteIdent(extension.Schema))
	}
	if extension.Version != "" {
		fmt.Fprintf(buf, " VERSION '%s'", extension.Version)
	}
	buf.WriteString(";\n\n")
	if extension.Description != "" {
		fmt.Fprintf(buf, "COMMENT ON EXTENSION %s IS '%s';\n\n", quoteIdent(extension.Name), escapeSingleQuote(extension.Description))
	}
}

func writeCreateSequence(buf *strings.Builder, schema string, sequence *metadatapb.SequenceMetadata) {
	fmt.Fprintf(buf, "CREATE SEQUENCE %s.%s\n    AS %s\n\tSTART WITH %s\n\tINCREMENT BY %s\n\tMINVALUE %s\n\tMAXVALUE %s",
		quoteIdent(schema), quoteIdent(sequence.Name), sequence.DataType, sequence.Start, sequence.Increment, sequence.MinValue, sequence.MaxValue)
	if sequence.CacheSize != "" {
		fmt.Fprintf(buf, "\n\tCACHE %s", sequence.CacheSize)
	}
	if sequence.NodeCacheSize != "" {
		fmt.Fprintf(buf, "\n\tPER NODE CACHE %s", sequence.NodeCacheSize)
	}
	if sequence.Virtual {
		buf.WriteString("\n\tVIRTUAL")
	}
	if sequence.Cycle {
		buf.WriteString("\n\tCYCLE")
	} else {
		buf.WriteString("\n\tNO CYCLE")
	}
	buf.WriteString(";\n\n")
}

func writeAlterSequenceOwnedBy(buf *strings.Builder, schema string, sequence *metadatapb.SequenceMetadata) {
	fmt.Fprintf(buf, "ALTER SEQUENCE %s.%s OWNED BY %s.%s.%s;\n\n", quoteIdent(schema), quoteIdent(sequence.Name), quoteIdent(schema), quoteIdent(sequence.OwnerTable), quoteIdent(sequence.OwnerColumn))
}

// qualifiedType is an enum or composite type of a schema.
type qualifiedType struct {
	schema    string
	enum      *metadatapb.EnumTypeMetadata
	composite *metadatapb.CompositeTypeMetadata
}

func (t qualifiedType) name() string {
	if t.enum != nil {
		return t.enum.Name
	}
	return t.composite.Name
}

func collectTypes(schemas []*metadatapb.SchemaMetadata, skipDumped bool) []qualifiedType {
	var types []qualifiedType
	for _, schema := range schemas {
		if skipDumped && schema.SkipDump {
			continue
		}
		for _, enum := range schema.EnumTypes {
			if !enum.SkipDump {
				types = append(types, qualifiedType{schema: schema.Name, enum: enum})
			}
		}
		for _, composite := range schema.CompositeTypes {
			if !composite.SkipDump {
				types = append(types, qualifiedType{schema: schema.Name, composite: composite})
			}
		}
	}
	return orderTypes(types)
}

// orderTypes puts each composite type after the types its attributes use.
func orderTypes(types []qualifiedType) []qualifiedType {
	graph := newDefinitionGraph()
	byID := make(map[string]qualifiedType)
	byName := make(map[string]string)
	for _, t := range types {
		id := getObjectID(t.schema, t.name())
		byID[id] = t
		graph.AddNode(id)
		byName[t.schema+"."+t.name()] = id
	}
	for _, t := range types {
		if t.composite == nil {
			continue
		}
		id := getObjectID(t.schema, t.name())
		for _, attribute := range t.composite.Attributes {
			name := strings.TrimSuffix(strings.ReplaceAll(attribute.Type, `"`, ""), "[]")
			if dep, ok := byName[name]; ok && dep != id {
				graph.AddEdge(dep, id)
			} else if dep, ok := byName[t.schema+"."+name]; ok && dep != id {
				graph.AddEdge(dep, id)
			}
		}
	}
	ordered, err := graph.TopologicalSort()
	if err != nil {
		return types
	}
	out := make([]qualifiedType, 0, len(types))
	for _, id := range ordered {
		out = append(out, byID[id])
	}
	return out
}

func (r renderer) writeTypes(buf *strings.Builder, types []qualifiedType) {
	for _, t := range types {
		if t.enum != nil {
			writeEnum(buf, t.schema, t.enum)
			buf.WriteString(";\n\n")
			if t.enum.Comment != "" {
				writeRelationComment(buf, "TYPE", t.schema, t.enum.Name, t.enum.Comment)
			}
			continue
		}
		r.writeCompositeType(buf, t.schema, t.composite)
		buf.WriteString(";\n\n")
		if t.composite.Comment != "" {
			writeRelationComment(buf, "TYPE", t.schema, t.composite.Name, t.composite.Comment)
		}
	}
}

func writeEnum(buf *strings.Builder, schema string, enum *metadatapb.EnumTypeMetadata) {
	fmt.Fprintf(buf, "CREATE TYPE %s.%s AS ENUM (\n", quoteIdent(schema), quoteIdent(enum.Name))
	for i, value := range enum.Values {
		if i > 0 {
			buf.WriteString(",\n")
		}
		fmt.Fprintf(buf, "    '%s'", escapeSingleQuote(value))
	}
	buf.WriteString("\n)")
}

func (r renderer) writeCompositeType(buf *strings.Builder, schema string, composite *metadatapb.CompositeTypeMetadata) {
	fmt.Fprintf(buf, "CREATE TYPE %s.%s AS (\n", quoteIdent(schema), quoteIdent(composite.Name))
	for i, attribute := range composite.Attributes {
		if i > 0 {
			buf.WriteString(",\n")
		}
		fmt.Fprintf(buf, "    %s %s", quoteIdent(attribute.Name), r.typeName(attribute.Type))
		if attribute.Collation != "" {
			fmt.Fprintf(buf, " COLLATE %s", attribute.Collation)
		}
	}
	buf.WriteString("\n)")
}

func writeRelationComment(buf *strings.Builder, kind, schema, name, comment string) {
	fmt.Fprintf(buf, "COMMENT ON %s %s.%s IS '%s';\n\n", kind, quoteIdent(schema), quoteIdent(name), escapeSingleQuote(comment))
}

func writeColumnComment(buf *strings.Builder, schema, table string, column *metadatapb.ColumnMetadata) {
	fmt.Fprintf(buf, "COMMENT ON COLUMN %s.%s.%s IS '%s';\n\n", quoteIdent(schema), quoteIdent(table), quoteIdent(column.Name), escapeSingleQuote(column.Comment))
}

func writeConstraintComment(buf *strings.Builder, schema, table, name, comment string) {
	fmt.Fprintf(buf, "COMMENT ON CONSTRAINT %s ON %s.%s IS '%s';\n\n", quoteIdent(name), quoteIdent(schema), quoteIdent(table), escapeSingleQuote(comment))
}

// writeIndexComment names the index through its table, the form CockroachDB
// reads in every database.
func writeIndexComment(buf *strings.Builder, schema, table string, index *metadatapb.IndexMetadata) {
	fmt.Fprintf(buf, "COMMENT ON INDEX %s.%s@%s IS '%s';\n\n", quoteIdent(schema), quoteIdent(table), quoteIdent(index.Name), escapeSingleQuote(index.Comment))
}

func escapeSingleQuote(s string) string {
	return strings.ReplaceAll(s, "'", "''")
}

// objectIDSeparator joins schema and object into a graph key. NUL cannot
// appear in an identifier, so a name holding a dot stays unambiguous.
const objectIDSeparator = "\x00"

func getObjectID(schema, object string) string {
	return schema + objectIDSeparator + object
}

func getSchemaNameFromID(id string) string {
	schema, _, _ := strings.Cut(id, objectIDSeparator)
	return schema
}

// metadataFuncIdentity returns a function's identity, its signature where the
// sync states one, so overloads stay apart. It begins with routineNamespace,
// so a routine's object ID never equals a relation's, even one quoted to read
// like a signature ("f()").
func metadataFuncIdentity(f *metadatapb.FunctionMetadata) string {
	if f.Signature != "" {
		return routineNamespace + f.Signature
	}
	return routineNamespace + f.Name
}

// routineNamespace begins every routine identity; no identifier holds it.
const routineNamespace = "\x02"

func sortedMapIDs[V any](m map[string]V) []string {
	ids := make([]string, 0, len(m))
	for id := range m {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}
