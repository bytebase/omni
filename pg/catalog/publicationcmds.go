package catalog

import (
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// The catalog keeps no publications, and a synced schema holds none, so
// CREATE PUBLICATION and ALTER PUBLICATION change nothing here. They are
// checked for what PostgreSQL refuses from the statement and from the
// relations, schemas and columns it names. What depends on the publications
// that exist and what they hold is not judged, and the statement is taken:
// whether the publication exists or its name is taken, whether a table or
// schema is a member already or not one, whether it is FOR ALL TABLES or
// publishes through the partition root, and whether it holds a schema or a
// column list.

// CreatePublication checks a CREATE PUBLICATION: its options, then the
// schemas it names, then its tables, their row filters and column lists,
// then its schemas again, as PostgreSQL runs them.
//
// pg: src/backend/commands/publicationcmds.c — CreatePublication
func (c *Catalog) CreatePublication(stmt *nodes.CreatePublicationStmt) error {
	opts, err := c.parsePublicationOptions(stmt.Options)
	if err != nil {
		return err
	}
	if stmt.ForAllTables {
		return nil
	}
	tables, schemas, err := c.publicationObjects(stmt.Pubobjects)
	if err != nil {
		return err
	}
	rels, err := c.openPublicationTables(tables)
	if err != nil {
		return err
	}
	if err := c.transformPublicationWhereClauses(rels, &opts.viaRoot); err != nil {
		return err
	}
	if err := checkPublicationColumnLists(rels, len(schemas) > 0, &opts.viaRoot); err != nil {
		return err
	}
	for _, r := range rels {
		if err := c.publicationAddRelation(r, false); err != nil {
			return err
		}
	}
	for _, s := range schemas {
		if err := checkPublicationAddSchema(s); err != nil {
			return err
		}
	}
	return nil
}

// AlterPublication checks an ALTER PUBLICATION: SET (options) reads its
// options; ADD and SET check the tables and schemas they name as CREATE
// PUBLICATION does, less what the publication's own settings decide; DROP
// refuses a table with a column list or a row filter, and a schema no
// publication can hold.
//
// pg: src/backend/commands/publicationcmds.c — AlterPublication
func (c *Catalog) AlterPublication(stmt *nodes.AlterPublicationStmt) error {
	if stmt.Options != nil && len(stmt.Options.Items) > 0 {
		_, err := c.parsePublicationOptions(stmt.Options)
		return err
	}
	tables, schemas, err := c.publicationObjects(stmt.Pubobjects)
	if err != nil {
		return err
	}
	rels, err := c.openPublicationTables(tables)
	if err != nil {
		return err
	}
	if stmt.Action == nodes.DEFELEM_DROP {
		// pg: src/backend/commands/publicationcmds.c — PublicationDropTables
		// PostgreSQL finds each table among the publication's first, and
		// refuses one it does not hold (42704) before its row filter; a table
		// named with either is refused all the same.
		for _, r := range rels {
			if r.columns != nil {
				return &Error{Code: CodeSyntaxError, Message: "column list must not be specified in ALTER PUBLICATION ... DROP"}
			}
			if r.where != nil {
				return &Error{Code: CodeSyntaxError, Message: "cannot use a WHERE clause when removing a table from a publication"}
			}
		}
		// pg: src/backend/commands/publicationcmds.c — PublicationDropSchemas
		for _, s := range schemas {
			if checkPublicationAddSchema(s) != nil {
				return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("tables from schema %q are not part of the publication", s.name)}
			}
		}
		return nil
	}
	// Whether the publication publishes through the partition root, and for
	// ADD whether it holds a schema, are its own settings.
	if err := c.transformPublicationWhereClauses(rels, nil); err != nil {
		return err
	}
	if err := checkPublicationColumnLists(rels, len(schemas) > 0, nil); err != nil {
		return err
	}
	set := stmt.Action == nodes.DEFELEM_SET
	for _, r := range rels {
		if err := c.publicationAddRelation(r, set); err != nil {
			return err
		}
	}
	for _, s := range schemas {
		if err := checkPublicationAddSchema(s); err != nil {
			return err
		}
	}
	return nil
}

// publicationOptions are the options of a publication that its checks read.
type publicationOptions struct {
	viaRoot bool // publish_via_partition_root
}

// parsePublicationOptions reads a publication's WITH options, refusing an
// option it does not know, one given twice and a value it does not take.
//
// pg: src/backend/commands/publicationcmds.c — parse_publication_options
func (c *Catalog) parsePublicationOptions(options *nodes.List) (publicationOptions, error) {
	var out publicationOptions
	if options == nil {
		return out, nil
	}
	conflicting := &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
	var publishGiven, viaRootGiven, genColsGiven bool
	for _, item := range options.Items {
		d, ok := item.(*nodes.DefElem)
		if !ok {
			continue
		}
		switch {
		case d.Defname == "publish":
			if publishGiven {
				return out, conflicting
			}
			publishGiven = true
			value, err := publicationOptionString(d)
			if err != nil {
				return out, err
			}
			actions, ok := splitIdentifierString(value, ',')
			if !ok {
				return out, &Error{Code: CodeSyntaxError, Message: `invalid list syntax in parameter "publish"`}
			}
			for _, a := range actions {
				switch a {
				case "insert", "update", "delete", "truncate":
				default:
					return out, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf(`unrecognized value for publication option "publish": %q`, a)}
				}
			}
		case d.Defname == "publish_via_partition_root" && c.release.publishPartitionedTables:
			if viaRootGiven {
				return out, conflicting
			}
			viaRootGiven = true
			v, err := publicationOptionBool(d)
			if err != nil {
				return out, err
			}
			out.viaRoot = v
		case d.Defname == "publish_generated_columns" && c.release.publishGeneratedColumns:
			if genColsGiven {
				return out, conflicting
			}
			genColsGiven = true
			// pg: src/backend/commands/publicationcmds.c — defGetGeneratedColsOption
			value := ""
			if d.Arg != nil {
				value, _ = publicationOptionString(d)
			}
			if v := strings.ToLower(value); d.Arg == nil || v != "none" && v != "stored" {
				return out, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("invalid value for publication parameter %q: %q", d.Defname, value)}
			}
		default:
			return out, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("unrecognized publication parameter: %q", d.Defname)}
		}
	}
	return out, nil
}

// publicationOptionString reads an option's value as text, a type name or
// an operator name as PostgreSQL prints it, so that a qualified one is not
// read as its last part.
//
// pg: src/backend/commands/define.c — defGetString
// pg: src/backend/parser/parse_type.c — appendTypeNameToBuffer
func publicationOptionString(d *nodes.DefElem) (string, error) {
	switch v := d.Arg.(type) {
	case nil:
		return "", &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s requires a parameter", d.Defname)}
	case *nodes.TypeName:
		var b strings.Builder
		if v.Names != nil {
			for i, n := range v.Names.Items {
				if i > 0 {
					b.WriteByte('.')
				}
				b.WriteString(stringVal(n))
			}
		}
		if v.PctType {
			b.WriteString("%TYPE")
		}
		if v.ArrayBounds != nil && len(v.ArrayBounds.Items) > 0 {
			b.WriteString("[]")
		}
		return b.String(), nil
	case *nodes.List:
		parts := make([]string, 0, len(v.Items))
		for _, n := range v.Items {
			parts = append(parts, stringVal(n))
		}
		return strings.Join(parts, "."), nil
	}
	return defGetString(d), nil
}

// publicationOptionBool reads a Boolean option: no value is true, and
// otherwise 0, 1, true, false, on or off.
//
// pg: src/backend/commands/define.c — defGetBoolean
func publicationOptionBool(d *nodes.DefElem) (bool, error) {
	if d.Arg == nil {
		return true, nil
	}
	if i, ok := d.Arg.(*nodes.Integer); ok {
		switch i.Ival {
		case 0:
			return false, nil
		case 1:
			return true, nil
		}
	} else {
		s, _ := publicationOptionString(d)
		switch strings.ToLower(s) {
		case "true", "on":
			return true, nil
		case "false", "off":
			return false, nil
		}
	}
	return false, &Error{Code: CodeSyntaxError, Message: fmt.Sprintf("%s requires a Boolean value", d.Defname)}
}

// splitIdentifierString splits a list of names at sep: a quoted name as
// written, any other with its ASCII letters in lower case, with space allowed
// around each. It reports false for text that is not such a list; empty
// text is an empty list.
//
// pg: src/backend/utils/adt/varlena.c — SplitIdentifierString
func splitIdentifierString(s string, sep byte) ([]string, bool) {
	const space = " \t\n\r\f\v"
	s = strings.TrimLeft(s, space)
	if s == "" {
		return nil, true
	}
	var out []string
	for {
		var name string
		if quoted, ok := strings.CutPrefix(s, `"`); ok {
			end := 0
			for {
				n := strings.IndexByte(quoted[end:], '"')
				if n < 0 {
					return nil, false
				}
				end += n
				if !strings.HasPrefix(quoted[end+1:], `"`) {
					break
				}
				end += 2
			}
			name, s = strings.ReplaceAll(quoted[:end], `""`, `"`), quoted[end+1:]
		} else {
			end := strings.IndexFunc(s, func(r rune) bool { return r == rune(sep) || strings.ContainsRune(space, r) })
			if end < 0 {
				end = len(s)
			}
			if end == 0 {
				return nil, false
			}
			name, s = strings.Map(func(r rune) rune {
				if 'A' <= r && r <= 'Z' {
					return r + 'a' - 'A'
				}
				return r
			}, s[:end]), s[end:]
		}
		out = append(out, name)
		s = strings.TrimLeft(s, space)
		if s == "" {
			return out, true
		}
		if s[0] != sep {
			return nil, false
		}
		s = strings.TrimLeft(s[1:], space)
	}
}

// A publicationSchema is a schema a publication names: the temporary schema,
// which PostgreSQL makes for CURRENT_SCHEMA when the search path starts with
// pg_temp, or one that exists.
type publicationSchema struct {
	name string
	temp bool
}

// publicationObjects reads a publication's object list, a name continuing
// the kind of object before it, into its tables and the schemas it names,
// looking each schema up in order.
//
// pg: src/backend/parser/gram.y — preprocess_pubobj_list
// pg: src/backend/commands/publicationcmds.c — ObjectsInPublicationToOids
func (c *Catalog) publicationObjects(list *nodes.List) ([]*nodes.PublicationTable, []publicationSchema, error) {
	if list == nil {
		return nil, nil, nil
	}
	var tables []*nodes.PublicationTable
	var schemas []publicationSchema
	prev := nodes.PUBLICATIONOBJ_CONTINUATION
	for _, item := range list.Items {
		obj, ok := item.(*nodes.PublicationObjSpec)
		if !ok {
			continue
		}
		kind, name := obj.Pubobjtype, obj.Name
		if kind == nodes.PUBLICATIONOBJ_CONTINUATION {
			kind = prev
			if kind != nodes.PUBLICATIONOBJ_TABLE {
				// A bare name continues a list of schemas as one, and a bare
				// CURRENT_SCHEMA, which has no table, as the current one.
				kind = nodes.PUBLICATIONOBJ_TABLES_IN_CUR_SCHEMA
				if obj.Pubtable != nil && obj.Pubtable.Relation != nil {
					kind, name = nodes.PUBLICATIONOBJ_TABLES_IN_SCHEMA, obj.Pubtable.Relation.Relname
				}
			}
		}
		prev = kind
		switch kind {
		case nodes.PUBLICATIONOBJ_TABLE:
			if obj.Pubtable != nil {
				tables = append(tables, obj.Pubtable)
			}
		case nodes.PUBLICATIONOBJ_TABLES_IN_SCHEMA:
			// pg_temp names the temporary schema only where a relation's
			// name is looked up; no schema is called that.
			if !c.publicationSchemaExists(name) || name == "pg_temp" {
				return nil, nil, errUndefinedSchema(name)
			}
			schemas = append(schemas, publicationSchema{name: name, temp: isTempSchemaName(name)})
		case nodes.PUBLICATIONOBJ_TABLES_IN_CUR_SCHEMA:
			s, err := c.publicationCurrentSchema()
			if err != nil {
				return nil, nil, err
			}
			schemas = append(schemas, s)
		}
	}
	return tables, schemas, nil
}

// publicationCurrentSchema returns the schema CURRENT_SCHEMA names: the
// first of the search path that exists, pg_temp among them.
//
// pg: src/backend/catalog/namespace.c — fetch_search_path, recomputeNamespacePath
func (c *Catalog) publicationCurrentSchema() (publicationSchema, error) {
	for _, name := range c.searchPath {
		if name == "$user" {
			if c.currentUser == "" {
				continue
			}
			name = c.currentUser
		}
		if name == "pg_temp" {
			// fetch_search_path makes the session's temporary schema when
			// it would come first.
			return publicationSchema{name: name, temp: true}, nil
		}
		if c.publicationSchemaExists(name) {
			return publicationSchema{name: name, temp: isTempSchemaName(name)}, nil
		}
	}
	return publicationSchema{}, &Error{Code: CodeUndefinedSchema, Message: "no schema has been selected for CURRENT_SCHEMA"}
}

// publicationSchemaExists reports whether schema name exists: one the
// catalog holds, or information_schema, which every database has and the
// catalog keeps as no schema.
func (c *Catalog) publicationSchemaExists(name string) bool {
	return c.schemaByName[name] != nil || name == "information_schema"
}

// checkPublicationAddSchema refuses a schema no publication may hold: a
// system schema or a temporary one.
//
// pg: src/backend/catalog/pg_publication.c — check_publication_add_schema
func checkPublicationAddSchema(s publicationSchema) error {
	if s.name == "pg_catalog" || s.name == "pg_toast" || strings.HasPrefix(s.name, "pg_toast_temp_") || s.temp {
		return errInvalidParameterValue(fmt.Sprintf("cannot add schema %q to publication", s.name))
	}
	return nil
}

// A publicationRel is a relation a publication statement names, or a child
// of one it names, with the row filter and column list written for it.
type publicationRel struct {
	rel      *Relation
	where    nodes.Node
	columns  *nodes.List
	analyzed AnalyzedExpr // where, analyzed
}

// openPublicationTables opens each table a publication statement names and
// the inheritance children of each it names without ONLY. A table named
// again is taken once, unless one of its mentions, or a parent's, has a row
// filter or a column list.
//
// pg: src/backend/commands/publicationcmds.c — OpenTableList
func (c *Catalog) openPublicationTables(tables []*nodes.PublicationTable) ([]*publicationRel, error) {
	var out []*publicationRel
	seen := map[uint32]bool{}
	withWhere := map[uint32]bool{}
	withColumns := map[uint32]bool{}
	conflict := func(what string, rel *Relation) error {
		return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("conflicting or redundant %s for table %q", what, rel.Name)}
	}
	add := func(rel *Relation, t *nodes.PublicationTable) {
		out = append(out, &publicationRel{rel: rel, where: t.WhereClause, columns: t.Columns})
		seen[rel.OID] = true
		withWhere[rel.OID] = t.WhereClause != nil
		withColumns[rel.OID] = t.Columns != nil
	}
	for _, t := range tables {
		if t.Relation == nil {
			continue
		}
		rel, err := c.openPublicationTable(t.Relation)
		if err != nil {
			return nil, err
		}
		if seen[rel.OID] {
			if t.WhereClause != nil || withWhere[rel.OID] {
				return nil, conflict("WHERE clauses", rel)
			}
			if t.Columns != nil || withColumns[rel.OID] {
				return nil, conflict("column lists", rel)
			}
			continue
		}
		add(rel, t)
		// A partitioned table publishes its partitions' changes itself
		// (PostgreSQL 13), so its partitions are not added.
		if !t.Relation.Inh || rel.RelKind == 'p' && c.release.publishPartitionedTables {
			continue
		}
		for _, child := range c.findAllInheritors(rel) {
			if seen[child.rel.OID] {
				if t.WhereClause != nil || withWhere[child.rel.OID] {
					return nil, conflict("WHERE clauses", rel)
				}
				if t.Columns != nil || withColumns[child.rel.OID] {
					return nil, conflict("column lists", rel)
				}
				continue
			}
			add(child.rel, t)
		}
	}
	return out, nil
}

// openPublicationTable opens the relation a publication statement names:
// any relation but an index or a composite type, which are refused.
//
// pg: src/backend/access/table/table.c — table_openrv
func (c *Catalog) openPublicationTable(rv *nodes.RangeVar) (*Relation, error) {
	rel, err := c.readRangeVar(rv)
	if err != nil {
		return nil, err
	}
	if rel.RelKind == 'c' {
		return nil, errWrongObjectType(rel.Name, "a table")
	}
	return rel, nil
}

// transformPublicationWhereClauses analyzes the row filter of each relation
// against it alone, and refuses one that is not a simple expression. A
// partitioned table takes a row filter only when the publication publishes
// through the partition root; viaRoot is nil when the statement does not
// say whether it does.
//
// pg: src/backend/commands/publicationcmds.c — TransformPubWhereClauses
func (c *Catalog) transformPublicationWhereClauses(rels []*publicationRel, viaRoot *bool) error {
	for _, r := range rels {
		if r.where == nil {
			continue
		}
		if viaRoot != nil && !*viaRoot && r.rel.RelKind == 'p' {
			return errInvalidParameterValue(fmt.Sprintf("cannot use publication WHERE clause for relation %q", r.rel.Name))
		}
		ac := &analyzeCtx{
			catalog:       c,
			query:         &Query{RangeTable: []*RangeTableEntry{c.buildRelationRTE(r.rel)}},
			opts:          AnalyzeOptions{DisallowParams: true, OpaqueUnknownFunctions: c.snapshot},
			systemColumns: true,
		}
		analyzed, err := ac.transformCondition(r.where, clauseWhere, "PUBLICATION WHERE")
		if err != nil {
			return err
		}
		if err := c.checkSimpleRowFilter(analyzed); err != nil {
			return err
		}
		r.analyzed = analyzed
	}
	return nil
}

// checkSimpleRowFilter refuses a row filter that reads a system column, or
// holds an expression other than a column, a constant, a built-in operator
// or an immutable built-in function and the few constructs that combine
// them, or a type or collation a user defined. A function or operator the
// catalog does not know is taken.
//
// pg: src/backend/commands/publicationcmds.c — check_simple_rowfilter_expr_walker
func (c *Catalog) checkSimpleRowFilter(expr AnalyzedExpr) error {
	invalid := &Error{Code: CodeFeatureNotSupported, Message: "invalid publication WHERE expression"}
	userOrMutable := func(funcOID uint32) bool {
		if funcOID == 0 {
			return false
		}
		if funcOID >= FirstNormalObjectId {
			return true
		}
		proc := c.procByOID[funcOID]
		return proc != nil && proc.Volatile != 'i'
	}
	operatorRefused := func(opOID uint32) bool {
		if opOID >= FirstNormalObjectId {
			return true
		}
		op := c.operByOID[opOID]
		return op != nil && userOrMutable(op.Code)
	}
	refusedNode := func(e AnalyzedExpr) bool {
		switch v := e.(type) {
		case *VarExpr:
			if v.LevelsUp == 0 && v.AttNum < 0 {
				return true
			}
		case *OpExpr:
			if operatorRefused(v.OpOID) {
				return true
			}
		case *DistinctExprQ:
			if operatorRefused(v.OpOID) {
				return true
			}
		case *NullIfExprQ:
			if operatorRefused(v.OpOID) {
				return true
			}
		case *ScalarArrayOpExpr:
			if operatorRefused(v.OpOID) {
				return true
			}
		case *RowCompareExprQ:
			if slices.ContainsFunc(v.OpNos, operatorRefused) {
				return true
			}
		case *FuncCallExpr:
			if userOrMutable(v.FuncOID) {
				return true
			}
		case *ConstExpr, *BoolExprQ, *RelabelExpr, *CollateExprQ, *CaseExprQ,
			*ArrayExprQ, *RowExprQ, *CoalesceExprQ, *MinMaxExprQ, *XmlExprQ,
			*NullTestExpr, *BooleanTestExpr:
		default:
			return true
		}
		return e.exprType() >= FirstNormalObjectId || e.exprCollation() >= FirstNormalObjectId
	}
	var refused bool
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		refused = refused || refusedNode(e)
		return !refused
	})
	if refused {
		return invalid
	}
	return nil
}

// checkPublicationColumnLists refuses a column list where the publication
// holds a schema, which a statement that names one says, and on a
// partitioned table when the publication does not publish through the
// partition root; viaRoot is nil when the statement does not say.
//
// pg: src/backend/commands/publicationcmds.c — CheckPubRelationColumnList
func checkPublicationColumnLists(rels []*publicationRel, publishSchema bool, viaRoot *bool) error {
	for _, r := range rels {
		if r.columns == nil {
			continue
		}
		if publishSchema || viaRoot != nil && !*viaRoot && r.rel.RelKind == 'p' {
			return errInvalidParameterValue(fmt.Sprintf("cannot use column list for relation %q", r.rel.Schema.Name+"."+r.rel.Name))
		}
	}
	return nil
}

// publicationAddRelation checks a relation a publication adds: that it is a
// table a publication may hold, its column list, and the constants of its row
// filter. set marks ALTER PUBLICATION ... SET, which on a release before 18
// keeps a table the publication holds with the same columns and row filter
// without checking its column list again.
//
// pg: src/backend/catalog/pg_publication.c — publication_add_relation
func (c *Catalog) publicationAddRelation(r *publicationRel, set bool) error {
	if err := c.checkPublicationAddRelation(r.rel); err != nil {
		return err
	}
	if err := c.checkPublicationColumns(r.rel, r.columns, set && !c.release.publicationSetChecksColumnLists); err != nil {
		return err
	}
	// pg: src/backend/catalog/dependency.c — find_expr_references_walker
	var regrole bool
	WalkAnalyzedExpr(r.analyzed, func(e AnalyzedExpr) bool {
		if k, ok := e.(*ConstExpr); ok && k.TypeOID == REGROLEOID && !k.IsNull {
			regrole = true
		}
		return !regrole
	})
	if regrole {
		return &Error{Code: CodeFeatureNotSupported, Message: "constant of the type regrole cannot be used here"}
	}
	return nil
}

// checkPublicationAddRelation refuses a relation no publication may hold: one
// that is not a table, a system catalog, and a temporary or unlogged table.
//
// pg: src/backend/catalog/pg_publication.c — check_publication_add_relation
func (c *Catalog) checkPublicationAddRelation(rel *Relation) error {
	if rel.RelKind == 'p' && !c.release.publishPartitionedTables {
		return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("%q is a partitioned table", rel.Name)}
	}
	cannot := errInvalidParameterValue(fmt.Sprintf("cannot add relation %q to publication", rel.Name))
	if rel.RelKind != 'r' && rel.RelKind != 'p' {
		return cannot
	}
	// The tables of information_schema are made after the system catalogs,
	// with OIDs IsCatalogRelation does not count.
	if rel.Schema != nil && rel.Schema.Name == "pg_catalog" && c.systemRelations().byOID[rel.OID] == rel {
		return cannot
	}
	if rel.Persistence == 't' || rel.Persistence == 'u' {
		return cannot
	}
	return nil
}

// checkPublicationColumns checks a publication's column list for rel: each
// name is a column of rel, not a system column, not a generated column it
// may not publish, and named once. unchecked marks a list PostgreSQL checks
// only when the table is not kept as it was, so a repeated column, the one
// fault such a table's list can have, is taken.
//
// pg: src/backend/catalog/pg_publication.c — pub_collist_validate
func (c *Catalog) checkPublicationColumns(rel *Relation, columns *nodes.List, unchecked bool) error {
	if columns == nil {
		return nil
	}
	seen := map[int16]bool{}
	var repeated error
	for _, item := range columns.Items {
		name := stringVal(item)
		var col *Column
		for _, cand := range rel.Columns {
			if cand.Name == name {
				col = cand
				break
			}
		}
		var fault error
		switch {
		case col == nil && systemColumnAttNum(rel, name) < 0:
			fault = &Error{Code: CodeInvalidColumnReference, Message: fmt.Sprintf("cannot use system column %q in publication column list", name)}
		case col == nil:
			fault = &Error{Code: CodeUndefinedColumn, Message: fmt.Sprintf("column %q of relation %q does not exist", name, rel.Name)}
		case col.Generated == 'v' || col.Generated != 0 && !c.release.publishGeneratedColumns:
			fault = &Error{Code: CodeInvalidColumnReference, Message: fmt.Sprintf("cannot use generated column %q in publication column list", name)}
		}
		if fault != nil {
			if repeated != nil {
				return repeated
			}
			return fault
		}
		if seen[col.AttNum] && repeated == nil {
			repeated = &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("duplicate column %q in publication column list", name)}
			if !unchecked {
				return repeated
			}
		}
		seen[col.AttNum] = true
	}
	if unchecked {
		return nil
	}
	return repeated
}
