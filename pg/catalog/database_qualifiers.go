package catalog

import (
	"fmt"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// checkDatabaseQualifiers refuses a statement that names an object of another
// database, or names one with more dotted parts than PostgreSQL decodes. Every
// lookup and creation PostgreSQL makes by name decodes the name first, so a
// statement fails on such a name whatever else it does: ALTER TABLE
// other_db.s.t, CREATE DOMAIN other_db.s.d, a column of type other_db.s.ty,
// COMMENT ON COLLATION a.b.c.d and DROP TABLE other_db.s.t alike.
//
// A name of a relation decodes as makeRangeVarFromNameList and
// RangeVarGetRelidExtended do, any other qualified name as
// DeconstructQualifiedName does, and an object list of COMMENT, DROP, ALTER
// ... RENAME and the like by its object type, as get_object_address does.
//
// pg: src/backend/catalog/namespace.c — DeconstructQualifiedName, makeRangeVarFromNameList, RangeVarGetRelidExtended
// pg: src/backend/catalog/objectaddress.c — get_object_address
func (c *Catalog) checkDatabaseQualifiers(stmt nodes.Node) error {
	if rv := c.stopsBeforeNestedNames(stmt); rv != nil {
		return c.checkRangeVarDatabase(rv.Catalogname, rv.Schemaname, rv.Relname)
	}
	skipped := c.skippedColumns(stmt)
	var err error
	var visit func(n nodes.Node) bool
	visit = func(n nodes.Node) bool {
		if err != nil {
			return false
		}
		switch n := n.(type) {
		case *nodes.DefElem:
			return c.checkOptionName(n, &err)
		case *nodes.AlterTableCmd:
			if cd := skipped[n]; cd != nil {
				// An ADD COLUMN IF NOT EXISTS of a column the relation has.
				if !c.release.addColumnTransformedAtRun {
					for _, part := range skippedColumnNames(cd) {
						nodes.Inspect(part, visit)
					}
				}
				return false
			}
		}
		err = c.checkNodeQualifiers(n)
		return err == nil
	}
	nodes.Inspect(stmt, visit)
	return err
}

// skippedColumns returns the ADD COLUMN IF NOT EXISTS subcommands of an
// ALTER TABLE whose column the relation has when the subcommand runs:
// already, or by an ADD COLUMN before it in the statement. Each is skipped
// with a notice.
//
// pg: src/backend/commands/tablecmds.c — ATExecAddColumn (check_for_column_name_collision)
func (c *Catalog) skippedColumns(stmt nodes.Node) map[*nodes.AlterTableCmd]*nodes.ColumnDef {
	s, ok := stmt.(*nodes.AlterTableStmt)
	if !ok || s.Relation == nil || s.Cmds == nil {
		return nil
	}
	_, rel, err := c.findRelation(s.Relation.Schemaname, s.Relation.Relname)
	if err != nil {
		return nil
	}
	added := map[string]bool{}
	var out map[*nodes.AlterTableCmd]*nodes.ColumnDef
	for _, item := range s.Cmds.Items {
		cmd, ok := item.(*nodes.AlterTableCmd)
		if !ok || nodes.AlterTableType(cmd.Subtype) != nodes.AT_AddColumn {
			continue
		}
		cd, ok := cmd.Def.(*nodes.ColumnDef)
		if !ok {
			continue
		}
		if _, has := rel.colByName[cd.Colname]; cmd.Missing_ok && (has || added[cd.Colname]) {
			if out == nil {
				out = map[*nodes.AlterTableCmd]*nodes.ColumnDef{}
			}
			out[cmd] = cd
			continue
		}
		added[cd.Colname] = true
	}
	return out
}

// skippedColumnNames are the parts of a column ADD COLUMN IF NOT EXISTS
// skips whose names a release that transforms every subcommand first still
// looks up: its type, its collation, and its CHECK and FOREIGN KEY
// constraints (addColumnTransformedAtRun).
//
// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition, transformColumnType
func skippedColumnNames(cd *nodes.ColumnDef) []nodes.Node {
	var out []nodes.Node
	if cd.TypeName != nil {
		out = append(out, cd.TypeName)
	}
	if cd.CollClause != nil {
		out = append(out, cd.CollClause)
	}
	if cd.Constraints != nil {
		for _, item := range cd.Constraints.Items {
			if con, ok := item.(*nodes.Constraint); ok && (con.Contype == nodes.CONSTR_CHECK || con.Contype == nodes.CONSTR_FOREIGN) {
				out = append(out, con)
			}
		}
	}
	return out
}

// stopsBeforeNestedNames returns the relation a statement names when
// PostgreSQL ends the statement having decoded that name alone: CREATE TABLE
// or CREATE FOREIGN TABLE when the schema to create in is missing (3F000) or
// refuses the relation's persistence (42P16),
// those and CREATE SEQUENCE with IF NOT EXISTS when the schema is missing or
// a relation holds the name, and ALTER TABLE and ALTER SEQUENCE IF EXISTS
// when no relation does (a notice).
//
// pg: src/backend/parser/parse_utilcmd.c — transformCreateStmt
// pg: src/backend/commands/sequence.c — DefineSequence
// pg: src/backend/tcop/utility.c — ProcessUtilitySlow (T_AlterTableStmt)
// pg: src/backend/commands/sequence.c — AlterSequence
func (c *Catalog) stopsBeforeNestedNames(stmt nodes.Node) *nodes.RangeVar {
	var rv *nodes.RangeVar
	var ifNotExists, isTable bool
	switch s := stmt.(type) {
	case *nodes.AlterTableStmt:
		if s.Missing_ok && s.Relation != nil && !c.relationFound(s.Relation) {
			return s.Relation
		}
		return nil
	case *nodes.AlterSeqStmt:
		if s.MissingOk && s.Sequence != nil && !c.relationFound(s.Sequence) {
			return s.Sequence
		}
		return nil
	case *nodes.CreateStmt:
		rv, ifNotExists, isTable = s.Relation, s.IfNotExists, true
	case *nodes.CreateForeignTableStmt:
		rv, ifNotExists, isTable = s.Base.Relation, s.Base.IfNotExists, true
	case *nodes.CreateSeqStmt:
		rv, ifNotExists = s.Sequence, s.IfNotExists
	}
	if rv == nil || !isTable && !ifNotExists {
		return nil
	}
	// The creation lookup of the relation's schema comes first: a temporary
	// schema it makes holds no relation yet, and one it refuses stops there.
	schema, err := c.relationCreationTarget(rv)
	if err != nil {
		return rv
	}
	if schema == nil {
		return nil
	}
	if _, exists := relationNamespaceKind(schema, rv.Relname); ifNotExists && exists {
		return rv
	}
	return nil
}

// relationFound reports whether a relation of any kind holds the name rv
// gives, as RangeVarGetRelidExtended finds it.
func (c *Catalog) relationFound(rv *nodes.RangeVar) bool {
	schema := c.relationSchema(rv.Schemaname, rv.Relname)
	if c.systemRelations().byName[[2]string{schema, rv.Relname}] != nil {
		return true
	}
	s := c.schemaByName[schema]
	if s == nil {
		return false
	}
	_, ok := relationNamespaceKind(s, rv.Relname)
	return ok
}

// nameOptions are the options of CREATE AGGREGATE, OPERATOR, TYPE,
// COLLATION, TEXT SEARCH ..., ALTER TYPE and ALTER OPERATOR ... SET, of a
// range type, of a foreign-data wrapper, of a sequence and of a function
// whose value names an object. Any other option's value is text however it is written
// (INITCOND = a.b.c, ALIGNMENT = int4, a reloption), which PostgreSQL never
// looks up.
//
// pg: src/backend/commands/define.c — defGetString, defGetQualifiedName, defGetTypeName
var nameOptions = map[string]bool{
	// CREATE AGGREGATE
	"sfunc": true, "stype": true, "finalfunc": true, "combinefunc": true, "serialfunc": true,
	"deserialfunc": true, "msfunc": true, "minvfunc": true, "mstype": true, "mfinalfunc": true,
	"sortop": true, "basetype": true,
	// CREATE OPERATOR, ALTER OPERATOR ... SET
	"leftarg": true, "rightarg": true, "function": true, "procedure": true, "commutator": true,
	"negator": true, "restrict": true, "join": true,
	// CREATE TYPE, ALTER TYPE ... SET
	"input": true, "output": true, "receive": true, "send": true, "typmod_in": true,
	"typmod_out": true, "analyze": true, "subscript": true, "element": true, "like": true,
	// CREATE COLLATION ... FROM
	"from": true,
	// CREATE TEXT SEARCH PARSER, DICTIONARY, TEMPLATE, CONFIGURATION
	"start": true, "gettoken": true, "end": true, "headline": true, "lextypes": true,
	"template": true, "init": true, "lexize": true, "parser": true, "copy": true,
	// CREATE TYPE ... AS RANGE
	"subtype": true, "subtype_opclass": true, "collation": true, "canonical": true,
	"subtype_diff": true, "multirange_type_name": true,
	// CREATE FOREIGN DATA WRAPPER
	"handler": true, "validator": true,
	// CREATE SEQUENCE ... AS
	"as": true,
	// CREATE FUNCTION ... SUPPORT
	"support": true,
}

// checkOptionName checks an option whose value names an object, and reports
// whether the walk descends into the value: only for such an option written
// as a type name. A name list is checked here.
func (c *Catalog) checkOptionName(d *nodes.DefElem, err *error) bool {
	if !nameOptions[strings.ToLower(d.Defname)] {
		return false
	}
	switch arg := d.Arg.(type) {
	case *nodes.TypeName:
		return true
	case *nodes.List:
		// A function's AS 'obj_file', 'link_symbol' is text, as is any
		// list under AS.
		if strings.EqualFold(d.Defname, "as") {
			return false
		}
		*err = c.checkQualifiedName(arg)
	}
	return false
}

// checkNodeQualifiers checks the names node n holds itself; the walk reaches
// the nodes under it.
func (c *Catalog) checkNodeQualifiers(n nodes.Node) error {
	switch n := n.(type) {
	case *nodes.RangeVar:
		return c.checkRangeVarDatabase(n.Catalogname, n.Schemaname, n.Relname)
	case *nodes.TypeName:
		if n.PctType {
			return c.checkPctTypeName(n.Names)
		}
		return c.checkQualifiedName(n.Names)
	case *nodes.FuncCall:
		return c.checkQualifiedName(n.Funcname)
	case *nodes.A_Expr:
		return c.checkQualifiedName(n.Name)
	case *nodes.CollateClause:
		return c.checkQualifiedName(n.Collname)
	case *nodes.IndexElem:
		return c.checkQualifiedNames(n.Collation, n.Opclass)
	case *nodes.PartitionElem:
		return c.checkQualifiedNames(n.Collation, n.Opclass)
	case *nodes.ObjectWithArgs:
		return c.checkQualifiedName(n.Objname)
	case *nodes.CreateFunctionStmt:
		return c.checkQualifiedName(n.Funcname)
	case *nodes.DefineStmt:
		return c.checkQualifiedName(n.Defnames)
	case *nodes.CreateDomainStmt:
		return c.checkQualifiedName(n.Domainname)
	case *nodes.CreateEnumStmt:
		return c.checkQualifiedName(n.TypeName)
	case *nodes.CreateRangeStmt:
		return c.checkQualifiedName(n.TypeName)
	case *nodes.AlterEnumStmt:
		return c.checkQualifiedName(n.Typname)
	case *nodes.AlterDomainStmt:
		return c.checkQualifiedName(n.Typname)
	case *nodes.AlterTypeStmt:
		return c.checkQualifiedName(n.TypeName)
	case *nodes.CreateConversionStmt:
		return c.checkQualifiedNames(n.ConversionName, n.FuncName)
	case *nodes.CreateStatsStmt:
		return c.checkQualifiedName(n.Defnames)
	case *nodes.AlterStatsStmt:
		return c.checkQualifiedName(n.Defnames)
	case *nodes.CreateOpClassStmt:
		return c.checkQualifiedNames(n.Opclassname, n.Opfamilyname)
	case *nodes.CreateOpFamilyStmt:
		return c.checkQualifiedName(n.Opfamilyname)
	case *nodes.AlterOpFamilyStmt:
		return c.checkQualifiedName(n.Opfamilyname)
	case *nodes.CreateOpClassItem:
		return c.checkQualifiedName(n.OrderFamily)
	case *nodes.AlterTSConfigurationStmt:
		if err := c.checkQualifiedName(n.Cfgname); err != nil {
			return err
		}
		if n.Dicts != nil {
			for _, d := range n.Dicts.Items {
				if l, ok := d.(*nodes.List); ok {
					if err := c.checkQualifiedName(l); err != nil {
						return err
					}
				}
			}
		}
	case *nodes.AlterTSDictionaryStmt:
		return c.checkQualifiedName(n.Dictname)
	case *nodes.AlterCollationStmt:
		return c.checkQualifiedName(n.Collname)
	case *nodes.CreatePLangStmt:
		return c.checkQualifiedNames(n.Plhandler, n.Plinline, n.Plvalidator)
	case *nodes.CreateAmStmt:
		return c.checkQualifiedName(n.HandlerName)
	case *nodes.CreateTrigStmt:
		return c.checkQualifiedName(n.Funcname)
	case *nodes.CreateEventTrigStmt:
		return c.checkQualifiedName(n.Funcname)
	case *nodes.CreateSeqStmt:
		return c.checkOwnedBy(n.Options)
	case *nodes.AlterSeqStmt:
		return c.checkOwnedBy(n.Options)
	case *nodes.DropStmt:
		if n.Objects != nil {
			for _, o := range n.Objects.Items {
				if err := c.checkObjectName(nodes.ObjectType(n.RemoveType), o); err != nil {
					return err
				}
			}
		}
	case *nodes.CommentStmt:
		return c.checkObjectName(n.Objtype, n.Object)
	case *nodes.SecLabelStmt:
		return c.checkObjectName(n.Objtype, n.Object)
	case *nodes.RenameStmt:
		return c.checkObjectName(n.RenameType, n.Object)
	case *nodes.AlterObjectSchemaStmt:
		return c.checkObjectName(n.ObjectType, n.Object)
	case *nodes.AlterOwnerStmt:
		return c.checkObjectName(n.ObjectType, n.Object)
	case *nodes.AlterExtensionContentsStmt:
		return c.checkObjectName(n.Objtype, n.Object)
	case *nodes.AlterObjectDependsStmt:
		return c.checkObjectName(n.ObjectType, n.Object)
	}
	return nil
}

// checkObjectName checks the name list of an object of type objtype that a
// statement names by its address. Any other node (a TypeName, an
// ObjectWithArgs, a bare name) is checked where the walk reaches it.
//
// pg: src/backend/catalog/objectaddress.c — get_object_address
func (c *Catalog) checkObjectName(objtype nodes.ObjectType, object nodes.Node) error {
	names, ok := object.(*nodes.List)
	if !ok || names == nil {
		return nil
	}
	switch objtype {
	case nodes.OBJECT_TABLE, nodes.OBJECT_INDEX, nodes.OBJECT_SEQUENCE, nodes.OBJECT_VIEW,
		nodes.OBJECT_MATVIEW, nodes.OBJECT_FOREIGN_TABLE:
		return c.checkRelationName(names.Items)
	case nodes.OBJECT_COLUMN, nodes.OBJECT_RULE, nodes.OBJECT_TRIGGER, nodes.OBJECT_TABCONSTRAINT,
		nodes.OBJECT_POLICY:
		// The relation, then the column or the object on it.
		if len(names.Items) < 2 {
			return nil
		}
		return c.checkRelationName(names.Items[:len(names.Items)-1])
	case nodes.OBJECT_COLLATION, nodes.OBJECT_CONVERSION, nodes.OBJECT_STATISTIC_EXT,
		nodes.OBJECT_TSPARSER, nodes.OBJECT_TSDICTIONARY, nodes.OBJECT_TSTEMPLATE,
		nodes.OBJECT_TSCONFIGURATION,
		// ALTER TYPE and ALTER DOMAIN name the type by a list, which
		// RenameType, AlterTypeNamespace and AlterTypeOwner make a TypeName.
		nodes.OBJECT_TYPE, nodes.OBJECT_DOMAIN, nodes.OBJECT_DOMCONSTRAINT:
		return c.checkQualifiedName(names)
	case nodes.OBJECT_OPCLASS, nodes.OBJECT_OPFAMILY:
		// The access method, then the qualified name.
		if len(names.Items) < 2 {
			return nil
		}
		return c.checkNameItems(names.Items[1:])
	}
	return nil
}

// checkQualifiedNames checks each list as checkQualifiedName does.
func (c *Catalog) checkQualifiedNames(lists ...*nodes.List) error {
	for _, l := range lists {
		if err := c.checkQualifiedName(l); err != nil {
			return err
		}
	}
	return nil
}

// checkQualifiedName refuses a qualified name as DeconstructQualifiedName
// does: one of another database, or one of more than three parts.
//
// pg: src/backend/catalog/namespace.c — DeconstructQualifiedName
func (c *Catalog) checkQualifiedName(names *nodes.List) error {
	if names == nil {
		return nil
	}
	return c.checkNameItems(names.Items)
}

func (c *Catalog) checkNameItems(items []nodes.Node) error {
	switch {
	case len(items) == 3:
		if c.otherDatabase(stringVal(items[0])) {
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: "cross-database references are not implemented: " + nameItemsString(items),
			}
		}
	case len(items) > 3:
		return &Error{
			Code:    CodeSyntaxError,
			Message: "improper qualified name (too many dotted names): " + nameItemsString(items),
		}
	}
	return nil
}

// checkRelationName refuses a relation's name list as
// makeRangeVarFromNameList and then RangeVarGetRelidExtended do.
//
// pg: src/backend/catalog/namespace.c — makeRangeVarFromNameList
func (c *Catalog) checkRelationName(items []nodes.Node) error {
	switch {
	case len(items) == 3:
		return c.checkRangeVarDatabase(stringVal(items[0]), stringVal(items[1]), stringVal(items[2]))
	case len(items) > 3:
		return &Error{
			Code:    CodeSyntaxError,
			Message: "improper relation name (too many dotted names): " + nameItemsString(items),
		}
	}
	return nil
}

// checkRangeVarDatabase refuses a relation of another database.
//
// pg: src/backend/catalog/namespace.c — RangeVarGetRelidExtended, RangeVarGetCreationNamespace
func (c *Catalog) checkRangeVarDatabase(catalog, schema, rel string) error {
	if !c.otherDatabase(catalog) {
		return nil
	}
	return &Error{
		Code:    CodeFeatureNotSupported,
		Message: fmt.Sprintf("cross-database references are not implemented: \"%s.%s.%s\"", catalog, schema, rel),
	}
}

// checkPctTypeName refuses a %TYPE reference as LookupTypeNameExtended does:
// its last part is a column, and the parts before it a relation.
//
// pg: src/backend/parser/parse_type.c — LookupTypeNameExtended
func (c *Catalog) checkPctTypeName(names *nodes.List) error {
	catalogName, schema, relName, _, err := pctTypeParts(names)
	if err != nil {
		return err
	}
	return c.checkRangeVarDatabase(catalogName, schema, relName)
}

// checkOwnedBy checks a sequence's OWNED BY: a relation's name, then the
// column.
//
// pg: src/backend/commands/sequence.c — process_owned_by
func (c *Catalog) checkOwnedBy(options *nodes.List) error {
	if options == nil {
		return nil
	}
	for _, o := range options.Items {
		if d, ok := o.(*nodes.DefElem); ok && d.Defname == "owned_by" {
			if l, ok := d.Arg.(*nodes.List); ok && l != nil && len(l.Items) > 1 {
				if err := c.checkRelationName(l.Items[:len(l.Items)-1]); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

// nameItemsString joins a name's parts with dots, as NameListToString does.
func nameItemsString(items []nodes.Node) string {
	parts := make([]string, len(items))
	for i, item := range items {
		parts[i] = stringVal(item)
	}
	return strings.Join(parts, ".")
}
