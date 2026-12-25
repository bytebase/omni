package catalog

import (
	"fmt"
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// CreateSchemaCommand creates a new schema in the catalog.
//
// pg: src/backend/commands/schemacmds.c — CreateSchemaCommand
func (c *Catalog) CreateSchemaCommand(stmt *nodes.CreateSchemaStmt) error {
	schemaName := stmt.Schemaname

	// If AUTHORIZATION is specified and no explicit schema name, use the role name.
	// pg: src/backend/commands/schemacmds.c — CreateSchemaCommand (authId / schemaName logic)
	// The AUTHORIZATION role is looked up first: PUBLIC is no role.
	// pg: src/backend/commands/schemacmds.c — CreateSchemaCommand (get_rolespec_oid)
	var ownerName string
	if stmt.Authrole != nil {
		if isPublicRoleSpec(stmt.Authrole) {
			return errUndefinedObject("role", "public")
		}
		ownerName = c.ownerRoleName(stmt.Authrole)
		if err := c.checkRole(ownerName); err != nil {
			return err
		}
		if schemaName == "" {
			schemaName = ownerName
		}
	}

	// Reject reserved schema name prefix.
	// pg: src/backend/commands/schemacmds.c — CreateSchemaCommand (pg_ prefix check)
	if strings.HasPrefix(schemaName, "pg_") {
		return &Error{
			Code:    CodeReservedName,
			Message: "unacceptable schema name \"" + schemaName + "\"\nDetail: The prefix \"pg_\" is reserved for system schemas.",
		}
	}

	if _, exists := c.schemaByName[schemaName]; exists {
		if stmt.IfNotExists {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("schema %q already exists, skipping", schemaName))
			return nil
		}
		return errDuplicateSchema(schemaName)
	}
	// Parse analysis gives each element the schema being created, and
	// refuses one that names another, before any element runs.
	// pg: src/backend/parser/parse_utilcmd.c — transformCreateSchemaStmtElements, setSchemaName
	if stmt.SchemaElts != nil {
		for _, elt := range stmt.SchemaElts.Items {
			if named := schemaElementSchema(elt); named != "" && named != schemaName {
				return &Error{Code: CodeInvalidSchemaDefinition,
					Message: fmt.Sprintf("CREATE specifies a schema (%s) different from the one being created (%s)", named, schemaName)}
			}
		}
	}
	var saved *Catalog
	if stmt.SchemaElts != nil {
		saved = c.Clone()
	}

	effectiveOwner := ownerName
	if effectiveOwner == "" {
		effectiveOwner = c.currentOwner()
	}
	oid := c.oidGen.Next()
	s := &Schema{
		OID:       oid,
		Name:      schemaName,
		Owner:     ownerName,
		OwnerName: effectiveOwner,
		Relations: make(map[string]*Relation),
		Indexes:   make(map[string]*Index),
		Sequences: make(map[string]*Sequence),
	}
	c.schemas[oid] = s
	c.schemaByName[schemaName] = s

	// Process schema elements (CREATE TABLE, CREATE VIEW, etc. inside CREATE SCHEMA).
	// pg: src/backend/commands/schemacmds.c — CreateSchemaCommand (schemaElts loop)
	if stmt.SchemaElts != nil {
		// Temporarily prepend the new schema to the search path so that
		// unqualified DDL targets land in the newly created schema, and run
		// under AUTHORIZATION role when specified.
		prevSearchPath := c.searchPath
		prevCurrentUser := c.currentUser
		c.searchPath = append([]string{schemaName}, prevSearchPath...)
		if ownerName != "" {
			c.currentUser = ownerName
		}

		for _, elt := range stmt.SchemaElts.Items {
			if elt == nil {
				continue
			}
			if err := c.ProcessUtility(elt); err != nil {
				*c = *saved
				return err
			}
		}
		c.searchPath = prevSearchPath
		c.currentUser = prevCurrentUser
	}

	// A role a snapshot does not hold, which checkRole takes there, is
	// recorded as observed once the whole statement succeeded, as a
	// rollback would discard it.
	if ownerName != "" {
		c.roles[ownerName] = true
	}

	return nil
}

// schemaElementSchema returns the schema a CREATE SCHEMA element names for
// what it creates or the relation it is on: a sequence's, a table's, a
// view's, or an index's or trigger's table's; "" for none.
//
// pg: src/backend/parser/parse_utilcmd.c — transformCreateSchemaStmtElements
func schemaElementSchema(elt nodes.Node) string {
	var rv *nodes.RangeVar
	switch e := elt.(type) {
	case *nodes.CreateSeqStmt:
		rv = e.Sequence
	case *nodes.CreateStmt:
		rv = e.Relation
	case *nodes.ViewStmt:
		rv = e.View
	case *nodes.IndexStmt:
		rv = e.Relation
	case *nodes.CreateTrigStmt:
		rv = e.Relation
	}
	if rv == nil {
		return ""
	}
	return rv.Schemaname
}

// RemoveSchemas drops one or more schemas from the catalog.
// Called from RemoveObjects when the drop target is OBJECT_SCHEMA.
//
// pg: src/backend/commands/schemacmds.c — (drop case in RemoveObjects via dropcmds.c)
func (c *Catalog) RemoveSchemas(stmt *nodes.DropStmt) error {
	cascade := stmt.Behavior == int(nodes.DROP_CASCADE)
	if stmt.Objects == nil {
		return nil
	}

	var targets []*Schema
	seen := map[uint32]bool{}
	for _, obj := range stmt.Objects.Items {
		// Schema names may be a *nodes.String or a *nodes.List wrapping one.
		_, schemaName := extractDropObjectName(obj)

		s := c.schemaByName[schemaName]
		if s == nil {
			if stmt.Missing_ok {
				c.addWarning(CodeWarningSkip, fmt.Sprintf("schema %q does not exist, skipping", schemaName))
				continue
			}
			if c.snapshotMayHoldSchema(schemaName) {
				continue
			}
			return errUndefinedSchema(schemaName)
		}

		// initdb pins pg_catalog and pg_toast.
		// pg: src/backend/catalog/dependency.c — findDependentObjects (IsPinnedObject)
		if s.OID == PGCatalogNamespace || s.OID == PGToastNamespace {
			return &Error{Code: CodeDependentObjects, Message: fmt.Sprintf("cannot drop schema %s because it is required by the database system", schemaName)}
		}
		if c.isExtensionMember(s.OID) {
			return errDependentObjects("extension", c.extensionMembers[s.OID])
		}

		if !seen[s.OID] {
			seen[s.OID] = true
			targets = append(targets, s)
		}
	}

	for _, s := range targets {
		if err := c.refusePinnedNsObjectIn(s); err != nil {
			return err
		}
	}
	if !cascade {
		for _, s := range targets {
			if c.schemaHasObjects(s) {
				return errSchemaNotEmpty(s.Name)
			}
		}
	}

	// CASCADE: drop all contained objects. Extensions go first, through the
	// extension CASCADE path, so their dependents elsewhere (an index on
	// their operator class, a table using their type) are found before the
	// generic removal erases the member and its dependency edges. They go
	// in one drop, which refuses before it changes anything.
	if cascade {
		if err := c.dropSchemaExtensions(targets); err != nil {
			return err
		}
	}
	for _, s := range targets {
		if cascade {
			if err := c.cascadeDropSchemaContents(s); err != nil {
				return err
			}
		}
		c.deleteSchemaRecord(s)
	}
	return nil
}

// dropSchemaExtensions drops, with CASCADE, the extensions the schemas hold.
func (c *Catalog) dropSchemaExtensions(schemas []*Schema) error {
	in := map[uint32]bool{}
	for _, s := range schemas {
		if s != nil {
			in[s.OID] = true
		}
	}
	var exts []*Extension
	for _, ext := range c.extensions {
		if in[ext.SchemaOID] {
			exts = append(exts, ext)
		}
	}
	if len(exts) == 0 {
		return nil
	}
	sort.Slice(exts, func(i, j int) bool { return exts[i].OID < exts[j].OID })
	names := &nodes.List{}
	for _, ext := range exts {
		names.Items = append(names.Items, &nodes.String{Str: ext.Name})
	}
	return c.removeExtensionObjects(&nodes.DropStmt{
		RemoveType: int(nodes.OBJECT_EXTENSION),
		Objects:    names,
		Behavior:   int(nodes.DROP_CASCADE),
	})
}

func (c *Catalog) cascadeDropSchemaContents(s *Schema) error {
	if s == nil || c.schemas[s.OID] == nil {
		return nil
	}
	if err := c.dropSchemaExtensions([]*Schema{s}); err != nil {
		return err
	}
	if c.schemas[s.OID] == nil {
		return nil
	}
	var rels []*Relation
	for _, rel := range s.Relations {
		rels = append(rels, rel)
	}
	sort.Slice(rels, func(i, j int) bool { return rels[i].OID < rels[j].OID })
	for _, rel := range rels {
		if c.relationByOID[rel.OID] != nil {
			c.cascadeDropRelation(rel)
		}
	}
	var idxs []*Index
	for _, idx := range s.Indexes {
		idxs = append(idxs, idx)
	}
	sort.Slice(idxs, func(i, j int) bool { return idxs[i].OID < idxs[j].OID })
	for _, idx := range idxs {
		if c.indexes[idx.OID] == idx {
			c.dropDependentObject('i', idx.OID)
		}
	}
	var seqs []*Sequence
	for _, seq := range s.Sequences {
		seqs = append(seqs, seq)
	}
	sort.Slice(seqs, func(i, j int) bool { return seqs[i].OID < seqs[j].OID })
	for _, seq := range seqs {
		if c.sequenceByOID[seq.OID] != nil {
			c.dropDependents('s', seq.OID)
			if c.sequenceByOID[seq.OID] != nil {
				c.removeSequence(s, seq)
			}
		}
	}
	c.removeFunctionsInSchema(s)
	c.removeTypesInSchema(s)
	var opOIDs []uint32
	for oid, nsOID := range c.operatorSchemas {
		if nsOID == s.OID {
			opOIDs = append(opOIDs, oid)
		}
	}
	sort.Slice(opOIDs, func(i, j int) bool { return opOIDs[i] < opOIDs[j] })
	for _, oid := range opOIDs {
		c.dropDependents('O', oid)
		c.removeOperator(oid)
	}
	opcOIDs := make([]uint32, 0, len(c.opClasses))
	for oid, opc := range c.opClasses {
		if opc.Schema == s.OID {
			opcOIDs = append(opcOIDs, oid)
		}
	}
	sort.Slice(opcOIDs, func(i, j int) bool { return opcOIDs[i] < opcOIDs[j] })
	for _, oid := range opcOIDs {
		c.cascadeDropOpClass(oid)
	}
	famOIDs := make([]uint32, 0, len(c.opFamilies))
	for oid, fam := range c.opFamilies {
		if fam.Schema == s.OID {
			famOIDs = append(famOIDs, oid)
		}
	}
	sort.Slice(famOIDs, func(i, j int) bool { return famOIDs[i] < famOIDs[j] })
	for _, oid := range famOIDs {
		c.cascadeDropOpFamily(oid)
	}
	c.dropNsObjectsIn(s)
	if len(s.Collations) > 0 {
		type collEntry struct {
			name string
			oid  uint32
		}
		colls := make([]collEntry, 0, len(s.Collations))
		for name, uc := range s.Collations {
			if uc != nil {
				colls = append(colls, collEntry{name: name, oid: uc.OID})
			}
		}
		sort.Slice(colls, func(i, j int) bool { return colls[i].oid < colls[j].oid })
		for _, ce := range colls {
			if uc := s.Collations[ce.name]; uc != nil && uc.OID == ce.oid {
				if err := c.cascadeDropCollation(s, ce.name, ce.oid); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (c *Catalog) deleteSchemaRecord(s *Schema) {
	if s == nil {
		return
	}
	delete(c.extensionMembers, s.OID)
	c.removeGrantsForObject('n', s.OID)
	c.removeComments('n', s.OID)
	c.removeDepsOf('n', s.OID)
	c.removeDepsOn('n', s.OID)
	delete(c.schemas, s.OID)
	if c.schemaByName[s.Name] == s {
		delete(c.schemaByName, s.Name)
	}
}
