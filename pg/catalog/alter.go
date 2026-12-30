package catalog

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sort"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// transformGenericOptions applies an OPTIONS list to the "name=value"
// options an object holds and returns the options it then holds. A held
// option's name is its text up to the first "=", as PostgreSQL reads the
// stored text back. Every change is applied before any name is checked.
//
// pg: src/backend/commands/foreigncmds.c — transformGenericOptions, optionListToArray
func (c *Catalog) transformGenericOptions(existing []string, opts *nodes.List) ([]string, error) {
	updated := slices.Clone(existing)
	names := make([]string, len(updated))
	for i, entry := range updated {
		names[i], _, _ = strings.Cut(entry, "=")
	}
	for _, item := range opts.Items {
		de, ok := item.(*nodes.DefElem)
		if !ok || de.Defname == "" {
			continue
		}
		idx := slices.Index(names, de.Defname)
		switch nodes.DefElemAction(de.Defaction) {
		case nodes.DEFELEM_DROP:
			if idx < 0 {
				return nil, errUndefinedObject("option", de.Defname)
			}
			updated = slices.Delete(updated, idx, idx+1)
			names = slices.Delete(names, idx, idx+1)
		case nodes.DEFELEM_SET:
			if idx < 0 {
				return nil, errUndefinedObject("option", de.Defname)
			}
			updated[idx] = de.Defname + "=" + defElemString(de)
		default: // DEFELEM_ADD or DEFELEM_UNSPEC
			if idx >= 0 {
				return nil, errDuplicateObject("option", de.Defname)
			}
			updated = append(updated, de.Defname+"="+defElemString(de))
			names = append(names, de.Defname)
		}
	}
	if c.release.genericOptionNamesChecked {
		for _, name := range names {
			if strings.Contains(name, "=") {
				return nil, errInvalidParameterValue(fmt.Sprintf(`invalid option name "%s": must not contain "="`, name))
			}
		}
	}
	return updated, nil
}

// The passes ALTER TABLE runs its subcommands in, in PostgreSQL's order.
//
// pg: src/backend/commands/tablecmds.c — AlterTablePass
const (
	atPassDrop           = iota // DROP (all flavors)
	atPassAlterType             // ALTER COLUMN TYPE
	atPassAddCol                // ADD COLUMN
	atPassSetExpression         // ALTER COLUMN SET EXPRESSION
	atPassOldIndex              // re-add existing indexes
	atPassOldConstr             // re-add existing constraints
	atPassAddConstr             // ADD CONSTRAINT, transformed and queued again
	atPassColAttrs              // column attributes, NOT NULL
	atPassAddIndexConstr        // key, unique and exclusion constraints
	atPassAddIndex              // indexes
	atPassAddOtherConstr        // CHECK and foreign key constraints, defaults
	atPassMisc                  // everything else
	atNumPasses
)

// atCmdPass is the pass a subcommand of ALTER TABLE runs in. An ADD
// CONSTRAINT runs in atPassAddConstr only to be transformed into the pass
// its kind takes (transformAddConstraint).
//
// pg: src/backend/commands/tablecmds.c — ATPrepCmd
func atCmdPass(cmd *nodes.AlterTableCmd) int {
	switch nodes.AlterTableType(cmd.Subtype) {
	case nodes.AT_DropColumn, nodes.AT_DropConstraint, nodes.AT_DropNotNull,
		nodes.AT_DropIdentity, nodes.AT_DropExpression:
		return atPassDrop
	case nodes.AT_ColumnDefault:
		if cmd.Def == nil {
			return atPassDrop
		}
		return atPassAddOtherConstr
	case nodes.AT_AlterColumnType:
		return atPassAlterType
	case nodes.AT_AddColumn:
		return atPassAddCol
	case nodes.AT_SetExpression:
		return atPassSetExpression
	case nodes.AT_AddConstraint:
		return atPassAddConstr
	case nodes.AT_SetNotNull:
		return atPassColAttrs
	case nodes.AT_AddIndexConstraint:
		return atPassAddIndexConstr
	case nodes.AT_AddIndex:
		return atPassAddIndex
	case nodes.AT_AddIdentity:
		return atPassAddOtherConstr
	default:
		return atPassMisc
	}
}

// transformAddConstraint queues an ADD CONSTRAINT in the pass its kind
// runs in, as ATParseTransformCmd does once transformAlterTableStmt has read
// it: a not-null constraint sets a column attribute, a key, unique or
// exclusion constraint builds an index, and a CHECK or foreign key comes
// last. Reading a key that USING INDEX names checks the index there. A
// primary key's columns become not-null first: PostgreSQL 17 queues SET NOT
// NULL on each, and PostgreSQL 18 a not-null constraint on each column of
// the index USING INDEX names (primaryKeyNotNulls queues the others').
//
// pg: src/backend/commands/tablecmds.c — ATParseTransformCmd
// pg: src/backend/parser/parse_utilcmd.c — transformIndexConstraint
func (c *Catalog) transformAddConstraint(schema *Schema, rel *Relation, p pendingATCmd, recurse, foreign bool) ([]pendingATCmd, error) {
	con, ok := p.cmd.Def.(*nodes.Constraint)
	if !ok {
		p.pass = atPassAddOtherConstr
		return []pendingATCmd{p}, nil
	}
	switch con.Contype {
	case nodes.CONSTR_NOTNULL:
		p.pass = atPassColAttrs
		return []pendingATCmd{p}, nil
	case nodes.CONSTR_PRIMARY, nodes.CONSTR_UNIQUE, nodes.CONSTR_EXCLUSION:
	default:
		p.pass = atPassAddOtherConstr
		return []pendingATCmd{p}, nil
	}
	// A foreign table takes no key, unique or exclusion constraint, which
	// parse analysis refuses before it looks at an index USING INDEX names.
	// foreign is the statement's cxt.isforeign (alterTableForeignByRelkind).
	// pg: src/backend/parser/parse_utilcmd.c — transformTableConstraint (cxt->isforeign)
	if foreign {
		t := ConstraintExclude
		switch con.Contype {
		case nodes.CONSTR_PRIMARY:
			t = ConstraintPK
		case nodes.CONSTR_UNIQUE:
			t = ConstraintUnique
		}
		return nil, validateForeignTableConstraintType(t)
	}
	// pg: src/backend/parser/parse_utilcmd.c:904 (REL_12_22) — transformTableConstraint
	if con.Contype == nodes.CONSTR_EXCLUSION && rel.RelKind == 'p' && !c.release.partitionedExclusion {
		return nil, &Error{Code: CodeFeatureNotSupported, Message: "exclusion constraints are not supported on partitioned tables"}
	}
	var out []pendingATCmd
	keys := stringListItems(con.Keys)
	if con.Indexname != "" {
		idx, err := c.usingIndex(schema, rel, con.Indexname)
		if err != nil {
			return nil, err
		}
		keys = nil
		for _, attnum := range indexConstraintAttnums(idx) {
			if ci := indexOfAttNum(rel, attnum); ci >= 0 {
				keys = append(keys, rel.Columns[ci].Name)
			}
		}
	}
	if con.Contype == nodes.CONSTR_PRIMARY && (!c.release.notNullConstraints || con.Indexname != "") {
		for _, key := range keys {
			out = append(out, primaryKeyNotNullCmd(c.release.notNullConstraints, key, false))
		}
	}
	p.pass = atPassAddIndexConstr
	return append(out, p), nil
}

// primaryKeyNotNullCmd is the subcommand that makes a primary key's column
// not-null, run in atPassColAttrs: SET NOT NULL, or an unnamed not-null
// constraint in a release that keeps not-null constraints.
func primaryKeyNotNullCmd(notNullConstraints bool, column string, forceRecurse bool) pendingATCmd {
	cmd := &nodes.AlterTableCmd{Subtype: int(nodes.AT_SetNotNull), Name: column, Loc: nodes.NoLoc()}
	if notNullConstraints {
		cmd = &nodes.AlterTableCmd{Subtype: int(nodes.AT_AddConstraint), Loc: nodes.NoLoc(), Def: &nodes.Constraint{
			Contype:        nodes.CONSTR_NOTNULL,
			Keys:           &nodes.List{Items: []nodes.Node{&nodes.String{Str: column}}},
			InitiallyValid: true,
			Loc:            nodes.NoLoc(),
		}}
	}
	return pendingATCmd{pass: atPassColAttrs, cmd: cmd, forceRecurse: forceRecurse}
}

// primaryKeyNotNulls is PostgreSQL 18's ATPrepAddPrimaryKey, run once the
// ADD CONSTRAINT pass has transformed every subcommand: each column of a
// primary key (not one USING INDEX takes) without a not-null constraint
// gets one, which reaches the children even under ONLY. A column's own
// constraint must be inheritable and valid, and under ONLY each child must
// have one already.
//
// pg: src/backend/commands/tablecmds.c — ATPrepAddPrimaryKey, verifyNotNullPKCompatible
func (c *Catalog) primaryKeyNotNulls(rel *Relation, cmds []pendingATCmd, recurse bool) ([]pendingATCmd, error) {
	if !c.release.notNullConstraints {
		return nil, nil
	}
	var out []pendingATCmd
	for _, p := range cmds {
		con, ok := p.cmd.Def.(*nodes.Constraint)
		if !ok || nodes.AlterTableType(p.cmd.Subtype) != nodes.AT_AddConstraint || con.Contype != nodes.CONSTR_PRIMARY || con.Indexname != "" {
			continue
		}
		for _, key := range stringListItems(con.Keys) {
			if nn := c.notNullConstraintOn(rel, key); nn != nil {
				if err := verifyNotNullPKCompatible(nn, key); err != nil {
					return nil, err
				}
				continue
			}
			if !recurse {
				for _, childOID := range c.findChildRelations(rel.OID) {
					child := c.relationByOID[childOID]
					if child == nil {
						continue
					}
					nn := c.notNullConstraintOn(child, key)
					if nn == nil {
						return nil, &Error{Code: CodeInternalError,
							Message: fmt.Sprintf("column %q of table %q is not marked NOT NULL", key, child.Name)}
					}
					if err := verifyNotNullPKCompatible(nn, key); err != nil {
						return nil, err
					}
				}
			}
			out = append(out, primaryKeyNotNullCmd(true, key, true))
		}
	}
	return out, nil
}

// notNullConstraintOn returns rel's not-null constraint on the column named
// column, or nil.
func (c *Catalog) notNullConstraintOn(rel *Relation, column string) *Constraint {
	idx, ok := rel.colByName[column]
	if !ok {
		return nil
	}
	return c.findNotNullConstraint(rel, rel.Columns[idx].AttNum)
}

// verifyNotNullPKCompatible refuses a not-null constraint a primary key
// cannot rest on: a NO INHERIT or a NOT VALID one.
//
// pg: src/backend/commands/tablecmds.c — verifyNotNullPKCompatible
func verifyNotNullPKCompatible(nn *Constraint, column string) error {
	if nn.ConNoInherit || !nn.Validated {
		return &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("cannot create primary key on column %q", column)}
	}
	return nil
}

// pendingATCmd holds an ALTER TABLE subcommand with its execution pass and original order.
type pendingATCmd struct {
	pass            int
	origIdx         int
	cmd             *nodes.AlterTableCmd
	identityOptions *nodes.List
	// using is the analyzed USING expression of ALTER COLUMN TYPE.
	using AnalyzedExpr
	// forceRecurse makes the subcommand reach the descendants under ONLY
	// too, as a primary key's not-null constraint does.
	forceRecurse bool
	// descendants are the tables an ALTER COLUMN TYPE reaches below the
	// table it names, each with its USING analyzed against it.
	descendants []alterTypeTarget
	// typedRecursion marks the subcommand as run on a typed table of the
	// composite type it names, which takes it as the type's own.
	typedRecursion bool
}

// typedTableDependencies returns the typed tables of the composite type
// rel, in the order they were made. Without CASCADE their existence refuses
// the change.
//
// pg: src/backend/commands/tablecmds.c — find_typed_table_dependencies
func (c *Catalog) typedTableDependencies(rel *Relation, behavior nodes.DropBehavior) ([]*Relation, error) {
	if rel.RelKind != 'c' || rel.RowTypeOID == 0 {
		return nil, nil
	}
	var typed []*Relation
	for _, r := range c.relationByOID {
		if r.OfTypeOID == rel.RowTypeOID {
			typed = append(typed, r)
		}
	}
	if len(typed) == 0 {
		return nil, nil
	}
	if behavior != nodes.DROP_CASCADE {
		return nil, &Error{Code: CodeDependentObjects,
			Message: fmt.Sprintf("cannot alter type %q because it is the type of a typed table", rel.Name)}
	}
	slices.SortFunc(typed, func(a, b *Relation) int { return cmp.Compare(a.OID, b.OID) })
	return typed, nil
}

// altersTypedTables reports whether one of pending reaches a typed table of
// the composite type rel.
func (c *Catalog) altersTypedTables(rel *Relation, pending []pendingATCmd) bool {
	if typed, _ := c.typedTableDependencies(rel, nodes.DROP_CASCADE); len(typed) == 0 {
		return false
	}
	return slices.ContainsFunc(pending, func(p pendingATCmd) bool {
		return typedTableSubcommand(nodes.AlterTableType(p.cmd.Subtype))
	})
}

// alterTypedTables runs a subcommand that ran on the composite type rel on
// each of its typed tables, and on their descendants, as the table's own:
// each typed table takes the column change its type took.
//
// pg: src/backend/commands/tablecmds.c — ATTypedTableRecursion
func (c *Catalog) alterTypedTables(rel *Relation, p pendingATCmd) error {
	subtype := nodes.AlterTableType(p.cmd.Subtype)
	if rel.RelKind != 'c' || !typedTableSubcommand(subtype) {
		return nil
	}
	typed, err := c.typedTableDependencies(rel, nodes.DropBehavior(p.cmd.Behavior))
	if err != nil {
		return err
	}
	for _, t := range typed {
		q := pendingATCmd{pass: p.pass, origIdx: p.origIdx, cmd: p.cmd, identityOptions: p.identityOptions, typedRecursion: true}
		if subtype == nodes.AT_AlterColumnType {
			for _, inh := range c.findAllInheritors(t) {
				q.descendants = append(q.descendants, alterTypeTarget{inheritor: inh})
			}
		}
		if err := c.runAlterTableCmd(t.Schema, t, t.Name, q, true); err != nil {
			return err
		}
	}
	return nil
}

// checkTypeDefined refuses a shell type, which no column may take.
//
// pg: src/backend/parser/parse_type.c — typenameType
func (c *Catalog) checkTypeDefined(typeOID uint32) error {
	if t := c.typeByOID[typeOID]; c.refusedShell(t) {
		return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type %q is only a shell", t.TypeName)}
	}
	return nil
}

// typedTableSubcommand reports whether a subcommand on a composite type
// reaches its typed tables.
//
// pg: src/backend/commands/tablecmds.c — ATPrepAddColumn, ATPrepDropColumn, ATPrepAlterColumnType (ATTypedTableRecursion)
func typedTableSubcommand(subtype nodes.AlterTableType) bool {
	return subtype == nodes.AT_AddColumn || subtype == nodes.AT_DropColumn || subtype == nodes.AT_AlterColumnType
}

// alterTypeTarget is a descendant an ALTER COLUMN TYPE reaches: the table,
// the number of its parents inside the tree, and the USING expression
// analyzed against it.
type alterTypeTarget struct {
	inheritor
	using AnalyzedExpr
}

func alterTableRecurse(rv *nodes.RangeVar) bool {
	if rv == nil {
		return true
	}
	if rv.Inh {
		return true
	}
	// Hand-built tests often omit RangeVar.Inh and Loc, while parser-built
	// ALTER TABLE ONLY has a real source location and Inh=false.
	return rv.Loc.Start == 0 && rv.Loc.End == 0
}

func (c *Catalog) transformAlterTableCmd(atc *nodes.AlterTableCmd) (*nodes.AlterTableCmd, *nodes.List, error) {
	if nodes.AlterTableType(atc.Subtype) != nodes.AT_AddIdentity {
		return atc, nil, nil
	}

	switch def := atc.Def.(type) {
	case *nodes.Constraint:
		if def.Contype != nodes.CONSTR_IDENTITY {
			return nil, nil, fmt.Errorf("AT_AddIdentity: expected identity Constraint")
		}
		transformed := *atc
		transformed.Def = &nodes.ColumnDef{
			Colname:  atc.Name,
			Identity: def.GeneratedWhen,
			Loc:      nodes.NoLoc(),
		}
		return &transformed, def.Options, nil
	case *nodes.ColumnDef:
		return atc, nil, nil
	default:
		return nil, nil, fmt.Errorf("AT_AddIdentity: expected Constraint or ColumnDef")
	}
}

func splitSetIdentityOptions(def nodes.Node) (byte, bool, *nodes.List, error) {
	if def == nil {
		return 0, false, nil, nil
	}
	list, ok := def.(*nodes.List)
	if !ok {
		return 0, false, nil, fmt.Errorf("AT_SetIdentity: expected List")
	}

	var generated byte
	var sawGenerated bool
	var seqOptions []nodes.Node
	for _, item := range list.Items {
		d, ok := item.(*nodes.DefElem)
		if !ok {
			seqOptions = append(seqOptions, item)
			continue
		}
		if d.Defname != "generated" {
			seqOptions = append(seqOptions, item)
			continue
		}
		if sawGenerated {
			return 0, false, nil, &Error{Code: CodeSyntaxError, Message: "conflicting or redundant options"}
		}
		v, ok := defElemInt(d)
		if !ok {
			return 0, false, nil, &Error{Code: CodeSyntaxError, Message: "invalid generated option"}
		}
		generated = byte(v)
		sawGenerated = true
	}

	var seqList *nodes.List
	if len(seqOptions) > 0 {
		seqList = &nodes.List{Items: seqOptions}
	}
	return generated, sawGenerated, seqList, nil
}

// AlterTableStmt applies ALTER TABLE commands from a pgparser AST.
// Commands are sorted into passes before execution (DROP first, then TYPE,
// then ADD, then attribute changes), mirroring PG's multi-pass approach.
//
// pg: src/backend/commands/tablecmds.c — AlterTable
func (c *Catalog) AlterTableStmt(stmt *nodes.AlterTableStmt) error {
	var schemaName, relName string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		relName = stmt.Relation.Relname
	}
	// pg: src/backend/commands/tablecmds.c — RangeVarCallbackForAlterRelation
	if c.protectedSystemCatalog(schemaName, relName) {
		return errSystemCatalog(relName)
	}

	if nodes.ObjectType(stmt.ObjType) == nodes.OBJECT_INDEX {
		return c.AlterIndexStmt(stmt)
	}
	if nodes.ObjectType(stmt.ObjType) == nodes.OBJECT_SEQUENCE {
		seq, err := c.findSequence(schemaName, relName)
		if err != nil {
			if stmt.Missing_ok && missingObject(err) {
				return nil
			}
			return err
		}
		return c.execAlterSequenceTableCmds(seq, relName, stmt.Cmds)
	}

	schema, rel, err := c.findRelation(schemaName, relName)
	if err != nil {
		if stmt.Missing_ok && missingObject(err) {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q does not exist, skipping", relName))
			return nil
		}
		// In PostgreSQL, ALTER TABLE (OBJECT_TABLE) also operates on sequences
		// (OWNER TO, SET LOGGED/UNLOGGED) and indexes (OWNER TO, SET TABLESPACE,
		// SET/RESET reloptions, SET STATISTICS); per-subcommand ATSimplePermissions
		// rejects all other actions with 42809.
		var refusal *Error
		if errors.As(err, &refusal) && refusal.Code == CodeWrongObjectType && stmt.Cmds != nil {
			if nodes.ObjectType(stmt.ObjType) == nodes.OBJECT_TABLE {
				if seq, seqErr := c.findSequence(schemaName, relName); seqErr == nil {
					return c.execAlterSequenceTableCmds(seq, relName, stmt.Cmds)
				}
				if _, idx, idxErr := c.findIndexRelation(schemaName, relName); idxErr == nil && idx != nil {
					return c.execAlterIndexCmds(idx, stmt.Cmds, false)
				}
			}
		}
		return err
	}
	// Validate the object type matches the relation kind.
	// pg: src/backend/commands/tablecmds.c — AlterTableGetRelIdAndLock (relkind check)
	objType := nodes.ObjectType(stmt.ObjType)
	switch objType {
	case nodes.OBJECT_TABLE:
		// PostgreSQL permits ALTER TABLE on views and materialized views for
		// subcommands allowed by ATSimplePermissions.
		if rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'f' && rel.RelKind != 'v' && rel.RelKind != 'm' {
			return &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("%q is not a table", relName)}
		}
	case nodes.OBJECT_VIEW:
		if rel.RelKind != 'v' {
			return &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("%q is not a view", relName)}
		}
	case nodes.OBJECT_MATVIEW:
		if rel.RelKind != 'm' {
			return &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("%q is not a materialized view", relName)}
		}
	case nodes.OBJECT_FOREIGN_TABLE:
		if rel.RelKind != 'f' {
			return &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("%q is not a foreign table", relName)}
		}
	case nodes.OBJECT_TYPE:
		if rel.RelKind != 'c' {
			return &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("%q is not a composite type", relName)}
		}
	default:
		// Legacy/unspecified: allow regular tables and partitioned tables.
		if rel.RelKind != 'r' && rel.RelKind != 'p' {
			return &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("%q is not a table", relName)}
		}
	}

	if stmt.Cmds == nil {
		return nil
	}
	recurse := alterTableRecurse(stmt.Relation)

	// Collect commands with pass numbers.
	var pending []pendingATCmd
	// A column's OPTIONS become an ALTER FOREIGN TABLE of their own, which
	// only a foreign table takes: 12 adds it to the statement, so ATPrepCmd
	// refuses it first; from 13 it runs once the statement's subcommands
	// have.
	// pg: src/backend/parser/parse_utilcmd.c — transformColumnDefinition (fdwoptions)
	columnOptionsRefused := false
	// Whether an earlier subcommand changes the table's persistence or
	// access method, which a later one may not change again.
	changesPersistence, changesAccessMethod := false, false
	if err := c.transformAlterColumnUsing(rel, stmt.Cmds); err != nil {
		return err
	}
	for i, item := range stmt.Cmds.Items {
		atc, ok := item.(*nodes.AlterTableCmd)
		if !ok {
			continue
		}
		if err := c.checkAlterTableCmdRelKind(relName, rel.RelKind, nodes.AlterTableType(atc.Subtype)); err != nil {
			return err
		}
		if !c.release.alterForeignTableByRelKind && rel.RelKind == 'f' && objType != nodes.OBJECT_FOREIGN_TABLE {
			if err := c.checkForeignTableConstraintsAsTable(relName, atc); err != nil {
				return err
			}
		}
		// pg: src/backend/commands/tablecmds.c — ATPrepChangePersistence
		if st := nodes.AlterTableType(atc.Subtype); (st == nodes.AT_SetLogged || st == nodes.AT_SetUnLogged) && rel.Persistence == 't' {
			return &Error{Code: CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot change logged status of table %q because it is temporary", rel.Name)}
		}
		// pg: src/backend/commands/tablecmds.c — ATPrepCmd (AT_SetLogged, AT_SetUnLogged), ATPrepChangePersistence
		if st := nodes.AlterTableType(atc.Subtype); (st == nodes.AT_SetLogged || st == nodes.AT_SetUnLogged) && (rel.RelKind == 'r' || rel.RelKind == 'p') {
			if changesPersistence && c.release.persistenceChangedOnce {
				return &Error{Code: CodeFeatureNotSupported, Message: "cannot change persistence setting twice"}
			}
			changes, err := c.prepChangePersistence(rel, st == nodes.AT_SetLogged)
			if err != nil {
				return err
			}
			changesPersistence = changesPersistence || changes
		}
		// pg: src/backend/commands/tablecmds.c — ATPrepCmd (AT_SetAccessMethod), ATPrepSetAccessMethod
		if nodes.AlterTableType(atc.Subtype) == nodes.AT_SetAccessMethod && (rel.RelKind == 'r' || rel.RelKind == 'p' || rel.RelKind == 'm') {
			if rel.RelKind == 'p' && !c.release.partitionedAccessMethod {
				return &Error{Code: CodeWrongObjectType, Message: "cannot change access method of a partitioned table"}
			}
			if changesAccessMethod {
				return &Error{Code: CodeFeatureNotSupported, Message: "cannot have multiple SET ACCESS METHOD subcommands"}
			}
			target := atc.Name
			if target == "" && rel.RelKind != 'p' {
				target = c.defaultTableAccessMethod
			}
			if err := c.checkTableAccessMethod(target); err != nil {
				return err
			}
			changesAccessMethod = tableAccessMethodName(rel.RelKind, target) != tableAccessMethodName(rel.RelKind, rel.AccessMethod)
		}
		// pg: src/backend/commands/tablecmds.c — ATPrepDropNotNull (12-17)
		if nodes.AlterTableType(atc.Subtype) == nodes.AT_DropNotNull && c.release.partitionedDropOnlyRefused &&
			rel.RelKind == 'p' && !recurse && len(c.findChildRelations(rel.OID)) > 0 {
			return errOnlyPartitionedDrop()
		}
		// pg: src/backend/commands/tablecmds.c:9361 (REL_18_7) — ATPrepDropExpression
		if nodes.AlterTableType(atc.Subtype) == nodes.AT_DropExpression {
			if !recurse && len(c.findChildRelations(rel.OID)) > 0 {
				return &Error{Code: CodeFeatureNotSupported, Message: "ALTER TABLE / DROP EXPRESSION must be applied to child tables too"}
			}
			if ci, ok := rel.colByName[atc.Name]; ok && rel.Columns[ci].InhCount > 0 {
				return &Error{Code: CodeInvalidTableDefinition, Message: "cannot drop generation expression from inherited column"}
			} else if !ok && !hasSystemColumn(rel, atc.Name) {
				return &Error{Code: CodeUndefinedColumn,
					Message: fmt.Sprintf("column %q of relation %q does not exist", atc.Name, rel.Name)}
			}
		}
		// A typed table's columns are its type's.
		// pg: src/backend/commands/tablecmds.c:7773 (REL_18_7) — ATPrepAddColumn
		if nodes.AlterTableType(atc.Subtype) == nodes.AT_AddColumn && rel.OfTypeOID != 0 {
			return &Error{Code: CodeWrongObjectType, Message: "cannot add column to typed table"}
		}
		if cd, ok := atc.Def.(*nodes.ColumnDef); ok && nodes.AlterTableType(atc.Subtype) == nodes.AT_AddColumn &&
			cd.Fdwoptions != nil && len(cd.Fdwoptions.Items) > 0 && rel.RelKind != 'f' {
			if !c.release.addColumnTransformedAtRun {
				return errWrongObjectType(relName, "a foreign table")
			}
			columnOptionsRefused = true
		}
		// pg: src/backend/commands/tablecmds.c — ATPrepDropColumn
		if nodes.AlterTableType(atc.Subtype) == nodes.AT_DropColumn && rel.OfTypeOID != 0 {
			return &Error{Code: CodeWrongObjectType, Message: "cannot drop column from typed table"}
		}
		// A composite type's ADD and DROP ATTRIBUTE reach its typed tables,
		// which only CASCADE lets them alter.
		// pg: src/backend/commands/tablecmds.c — ATPrepAddColumn, ATPrepDropColumn (ATTypedTableRecursion)
		if st := nodes.AlterTableType(atc.Subtype); st == nodes.AT_AddColumn || st == nodes.AT_DropColumn {
			if _, err := c.typedTableDependencies(rel, nodes.DropBehavior(atc.Behavior)); err != nil {
				return err
			}
		}
		transformed, identityOptions, err := c.transformAlterTableCmd(atc)
		if err != nil {
			return err
		}
		pending = append(pending, pendingATCmd{
			pass:            atCmdPass(transformed),
			origIdx:         i,
			cmd:             transformed,
			identityOptions: identityOptions,
		})
	}

	// Validate every tablespace or access method a subcommand names before any
	// subcommand runs, so a later failure cannot leave an earlier mutation behind.
	setsTablespace := false
	for _, p := range pending {
		switch nodes.AlterTableType(p.cmd.Subtype) {
		case nodes.AT_SetTableSpace:
			if rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'm' {
				return errWrongObjectType(relName, "a table, materialized view, or index")
			}
			if err := c.checkRelationTablespace(p.cmd.Name); err != nil {
				return err
			}
			if err := checkTablespaceOnce(&setsTablespace); err != nil {
				return err
			}
		case nodes.AT_SetAccessMethod:
			if rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'm' {
				return errWrongObjectType(relName, "a table or materialized view")
			}
			targetAM := p.cmd.Name
			if targetAM == "" && rel.RelKind != 'p' {
				targetAM = c.defaultTableAccessMethod
			}
			if err := c.checkTableAccessMethod(targetAM); err != nil {
				return err
			}
		case nodes.AT_ChangeOwner:
			if p.cmd.Newowner != nil {
				if err := c.checkRole(c.ownerRoleName(p.cmd.Newowner)); err != nil {
					return err
				}
			}
		}
	}

	// A column whose type one ALTER TYPE changed takes no second one; one
	// that keeps the type and typmod changes nothing.
	// pg: src/backend/commands/tablecmds.c — ATExecAlterColumnType
	typeChangeCols := make(map[string]bool)
	for _, p := range pending {
		if nodes.AlterTableType(p.cmd.Subtype) != nodes.AT_AlterColumnType {
			continue
		}
		if typeChangeCols[p.cmd.Name] {
			return &Error{Code: CodeFeatureNotSupported,
				Message: fmt.Sprintf("cannot alter type of column \"%s\" twice", p.cmd.Name)}
		}
		cd, ok := p.cmd.Def.(*nodes.ColumnDef)
		idx, exists := rel.colByName[p.cmd.Name]
		if !ok || cd.TypeName == nil || !exists {
			continue
		}
		// A type that does not resolve fails in its own subcommand first.
		typeOID, typmod, err := c.alterColumnTypeTarget(cd.TypeName)
		if err != nil {
			continue
		}
		col := rel.Columns[idx]
		typeChangeCols[p.cmd.Name] = typeOID != col.TypeOID || typmod != col.TypeMod
	}

	// Analyze each ALTER COLUMN TYPE ... USING against the table as it stands
	// before any subcommand runs, so one USING may read a column another
	// subcommand retypes.
	// pg: src/backend/commands/tablecmds.c — ATPrepAlterColumnType
	for i, p := range pending {
		if nodes.AlterTableType(p.cmd.Subtype) != nodes.AT_AlterColumnType {
			continue
		}
		using, err := c.prepAlterColumnUsing(rel, rel, p.cmd)
		if err != nil {
			return err
		}
		pending[i].using = using
		if !recurse {
			continue
		}
		// ATPrepAlterColumnType queues the command for each descendant,
		// with the USING expression mapped to that table's columns, which
		// a whole-row reference cannot be; from 13 the descendant reads
		// the expression again, by its own name.
		for _, inh := range c.findAllInheritors(rel) {
			// pg: src/backend/commands/tablecmds.c:15291 (REL_18_7) — ATPrepAlterColumnType
			if ci, ok := inh.rel.colByName[p.cmd.Name]; ok && int(inh.rel.Columns[ci].InhCount) <= inh.numParents &&
				pending[i].using != nil && readsWholeRow(pending[i].using) {
				return &Error{Code: CodeFeatureNotSupported, Message: "cannot convert whole-row table reference\nDetail: USING expression contains a whole-row table reference."}
			}
			named := rel
			if c.release.childUsingReread {
				named = inh.rel
			}
			using, err := c.prepAlterColumnUsing(inh.rel, named, p.cmd)
			if err != nil {
				return err
			}
			pending[i].descendants = append(pending[i].descendants, alterTypeTarget{inh, using})
		}
	}

	// A failed subcommand leaves PostgreSQL's ALTER wholly undone. Snapshot
	// catalog state (preserving pre-existing object pointer identities on
	// restore) whenever multiple subcommands run or a command recurses to
	// child relations.
	needsRollback := len(pending) > 1 || len(c.findChildRelations(rel.OID)) > 0 && (recurse || retypesColumn(pending)) || retypesIdentity(rel, pending) ||
		altersNotNullInheritability(pending) && len(c.findChildRelations(rel.OID)) > 0 || attachesPartition(pending) || addsPrimaryKey(pending) ||
		addsSerialColumn(pending) || c.altersTypedTables(rel, pending) || c.mayRefuseRowRewrite(rel, pending) || c.mayRefuseHeapRewrite(rel, pending) || columnOptionsRefused ||
		detachesConcurrently(pending) || !recurse && addsCheck(pending) && len(c.findChildRelations(rel.OID)) > 0
	// The indexes and constraints ALTER COLUMN TYPE and SET EXPRESSION
	// build again are dropped once their pass has run, which an object that
	// depends on one refuses. What a pass rebuilds is judged on the catalog
	// the passes before it leave, so a DROP in the statement can remove the
	// object that would refuse it; one the statement starts with refuses
	// nothing a later pass meets.
	// pg: src/backend/commands/tablecmds.c — ATRewriteCatalogs (ATPostAlterTypeCleanup)
	rebuildKinds := map[int]nodes.AlterTableType{atPassAlterType: nodes.AT_AlterColumnType, atPassSetExpression: nodes.AT_SetExpression}
	for _, kind := range rebuildKinds {
		needsRollback = needsRollback || c.alterTypeRebuildRefusal(rel, pending, kind) != nil
	}
	needsRollback = needsRollback || c.rebuildsDependents(rel, pending, recurse)
	restore := func() {}
	var before *Catalog
	if needsRollback {
		restore, before = c.snapshotAlterState()
	}
	var rewrites, heapRewrites []*Relation
	savedRewrites, savedHeapRewrites := c.rowRewrites, c.heapRewrites
	c.rowRewrites, c.heapRewrites = &rewrites, &heapRewrites
	defer func() { c.rowRewrites, c.heapRewrites = savedRewrites, savedHeapRewrites }()

	// Execute pass by pass, each pass's subcommands in the order they were
	// queued. Transforming an ADD CONSTRAINT queues it again in the pass
	// its kind runs in, and a primary key queues its columns' not-null
	// constraints once every ADD CONSTRAINT is transformed.
	// pg: src/backend/commands/tablecmds.c — ATRewriteCatalogs, ATParseTransformCmd
	var queues [atNumPasses][]pendingATCmd
	for _, p := range pending {
		queues[p.pass] = append(queues[p.pass], p)
	}
	for pass := range atNumPasses {
		// The indexes and constraints ALTER COLUMN TYPE and SET EXPRESSION
		// build again are built after SET EXPRESSION's pass and before
		// ADD CONSTRAINT's.
		// pg: src/backend/commands/tablecmds.c — AlterTablePass (AT_PASS_OLD_INDEX, AT_PASS_OLD_CONSTR)
		if pass == atPassOldIndex {
			if err := c.checkAlterTypeRebuild(rel, pending, recurse, before); err != nil {
				restore()
				return err
			}
		}
		var rebuildRefusal error
		if kind, ok := rebuildKinds[pass]; ok && needsRollback {
			rebuildRefusal = c.alterTypeRebuildRefusal(rel, queues[pass], kind)
		}
		for i := 0; i < len(queues[pass]); i++ {
			p := queues[pass][i]
			if pass == atPassAddConstr && nodes.AlterTableType(p.cmd.Subtype) == nodes.AT_AddConstraint {
				foreign := nodes.ObjectType(stmt.ObjType) == nodes.OBJECT_FOREIGN_TABLE
				if c.release.alterTableForeignByRelkind {
					foreign = rel.RelKind == 'f'
				}
				queued, err := c.transformAddConstraint(schema, rel, p, recurse, foreign)
				if err != nil {
					restore()
					return err
				}
				for _, q := range queued {
					queues[q.pass] = append(queues[q.pass], q)
				}
				continue
			}
			if err := c.runAlterTableCmd(schema, rel, relName, p, recurse || p.forceRecurse); err != nil {
				restore()
				return err
			}
			if err := c.alterTypedTables(rel, p); err != nil {
				restore()
				return err
			}
		}
		if rebuildRefusal != nil {
			restore()
			return rebuildRefusal
		}
		if pass == atPassAddConstr {
			notNulls, err := c.primaryKeyNotNulls(rel, queues[pass], recurse)
			if err != nil {
				restore()
				return err
			}
			queues[atPassColAttrs] = append(queues[atPassColAttrs], notNulls...)
		}
	}
	if columnOptionsRefused {
		restore()
		return errWrongObjectType(relName, "a foreign table")
	}
	// A table whose rows were rewritten must not have its row type stored
	// in another table's column.
	// pg: src/backend/commands/tablecmds.c — ATRewriteTables
	for _, r := range rewrites {
		if err := c.findCompositeTypeDependencies(r.RowTypeOID, r, ""); err != nil {
			restore()
			return err
		}
	}
	// Logical decoding reads a user catalog table's rows where they are, so
	// it is not rewritten.
	// pg: src/backend/commands/tablecmds.c — ATRewriteTables (RelationIsUsedAsCatalogTable)
	for _, r := range heapRewrites {
		if usedAsCatalogTable(r) {
			restore()
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot rewrite table %q used as a catalog table", r.Name)}
		}
	}
	return nil
}

// noteHeapRewrite records that the running ALTER TABLE certainly rewrites
// rel's rows into new storage: it changes the table's access method or
// persistence, computes a stored generated column again, adds a column
// whose value each row must compute, or changes a column's type through a
// conversion that is not a relabeling.
//
// pg: src/backend/commands/tablecmds.c — ATRewriteTables (tab->rewrite)
func (c *Catalog) noteHeapRewrite(rel *Relation) {
	if c.heapRewrites != nil && (rel.RelKind == 'r' || rel.RelKind == 'm') && !slices.Contains(*c.heapRewrites, rel) {
		*c.heapRewrites = append(*c.heapRewrites, rel)
	}
}

// mayRefuseHeapRewrite reports whether one of pending may rewrite rel or a
// table below it that is a user catalog table, which refuses the statement
// after earlier subcommands ran.
func (c *Catalog) mayRefuseHeapRewrite(rel *Relation, pending []pendingATCmd) bool {
	if !slices.ContainsFunc(pending, func(p pendingATCmd) bool {
		switch nodes.AlterTableType(p.cmd.Subtype) {
		case nodes.AT_AddColumn, nodes.AT_AlterColumnType, nodes.AT_SetExpression,
			nodes.AT_SetLogged, nodes.AT_SetUnLogged, nodes.AT_SetAccessMethod:
			return true
		}
		return false
	}) {
		return false
	}
	if usedAsCatalogTable(rel) {
		return true
	}
	for _, inh := range c.findAllInheritors(rel) {
		if usedAsCatalogTable(inh.rel) {
			return true
		}
	}
	return false
}

// usedAsCatalogTable reports whether rel is a table or materialized view
// whose user_catalog_table storage parameter is on.
//
// pg: src/include/utils/rel.h — RelationIsUsedAsCatalogTable
func usedAsCatalogTable(rel *Relation) bool {
	if rel.RelKind != 'r' && rel.RelKind != 'm' {
		return false
	}
	for _, opt := range rel.Options {
		if name, value, _ := strings.Cut(opt, "="); strings.EqualFold(name, "user_catalog_table") {
			return boolLiteral(value)
		}
	}
	return false
}

// addedColumnRewrites reports whether ADD COLUMN certainly rewrites the
// table for the column col it added: an identity or a stored generated
// column, a domain with constraints, or a default that still calls a
// volatile function once planned, none of which a stored missing value can
// stand for.
//
// pg: src/backend/commands/tablecmds.c:8164 (REL_18_7) — ATExecAddColumn
func (c *Catalog) addedColumnRewrites(rel *Relation, col *Column) bool {
	if rel.RelKind != 'r' {
		return false
	}
	if col.Identity != 0 || col.Generated == 's' || c.domainHasConstraints(col.TypeOID) {
		return true
	}
	if !col.HasDefault || col.Generated != 0 || col.DefaultAnalyzed == nil {
		return false
	}
	// Planning folds what it can and inlines a SQL function's body; a
	// volatile call it keeps leaves no constant to store.
	// pg: src/backend/optimizer/util/clauses.c — contain_volatile_functions (after expression_planner)
	m := newMutability(c)
	kept := m.kept(col.DefaultAnalyzed)
	return m.err == nil && kept.volatile
}

// domainHasConstraints reports whether typeOID is a domain that holds, or
// whose base domains hold, a constraint.
//
// pg: src/backend/utils/cache/typcache.c — DomainHasConstraints
func (c *Catalog) domainHasConstraints(typeOID uint32) bool {
	for dt := c.domainTypes[typeOID]; dt != nil; dt = c.domainTypes[dt.BaseTypeOID] {
		if dt.NotNull || len(dt.Constraints) > 0 {
			return true
		}
	}
	return false
}

// typeChangeRewrites reports whether ALTER COLUMN TYPE from oldOID to newOID
// with no USING certainly rewrites the rows: a column that keeps its type
// keeps its values, a domain with constraints checks each value, and a cast function between two base types computes
// each, but one between timestamp and timestamp with time zone, which the
// TimeZone setting may make a relabeling.
//
// pg: src/backend/commands/tablecmds.c — ATColumnChangeRequiresRewrite
func (c *Catalog) typeChangeRewrites(oldOID, newOID uint32) bool {
	if oldOID == newOID {
		return false
	}
	if c.domainHasConstraints(newOID) {
		return true
	}
	from, to := c.getBaseType(oldOID), c.getBaseType(newOID)
	if from == to || from == TIMESTAMPOID && to == TIMESTAMPTZOID || from == TIMESTAMPTZOID && to == TIMESTAMPOID {
		return false
	}
	cast := c.castIndex[castKey{source: from, target: to}]
	return cast != nil && cast.Method == 'f'
}

// prepChangePersistence checks SET LOGGED or SET UNLOGGED of rel, and
// reports whether it changes rel's persistence. A logged table may not
// reference an unlogged one: a table set logged may reference none, and a
// table set unlogged may be referenced by no logged table but itself.
//
// pg: src/backend/commands/tablecmds.c — ATPrepChangePersistence
func (c *Catalog) prepChangePersistence(rel *Relation, toLogged bool) (bool, error) {
	if toLogged && rel.Persistence == 'p' || !toLogged && rel.Persistence == 'u' {
		return false, nil
	}
	for _, oid := range slices.Sorted(maps.Keys(c.constraints)) {
		con := c.constraints[oid]
		if con.Type != ConstraintFK {
			continue
		}
		if toLogged && con.RelOID == rel.OID && con.FRelOID != rel.OID {
			if other := c.relationByOID[con.FRelOID]; other != nil && other.Persistence != 'p' {
				return false, &Error{Code: CodeInvalidTableDefinition,
					Message: fmt.Sprintf("could not change table %q to logged because it references unlogged table %q", rel.Name, other.Name)}
			}
		}
		if !toLogged && con.FRelOID == rel.OID && con.RelOID != rel.OID {
			if other := c.relationByOID[con.RelOID]; other != nil && other.Persistence == 'p' {
				return false, &Error{Code: CodeInvalidTableDefinition,
					Message: fmt.Sprintf("could not change table %q to unlogged because it references logged table %q", rel.Name, other.Name)}
			}
		}
	}
	return true, nil
}

// tableAccessMethodName names the access method name gives a relation of
// relkind: heap for a table's or materialized view's empty one.
func tableAccessMethodName(relkind byte, name string) string {
	if name == "" && relkind != 'p' {
		return "heap"
	}
	return name
}

// rewritesRows reports whether a subcommand may rewrite a table's rows,
// after which ATRewriteTables checks the table's row type.
func (c *Catalog) rewritesRows(subtype nodes.AlterTableType) bool {
	switch subtype {
	case nodes.AT_AddColumn, nodes.AT_AlterColumnType, nodes.AT_SetExpression:
		return true
	case nodes.AT_SetLogged, nodes.AT_SetUnLogged:
		return c.release.rewriteChecksRowTypeUses
	}
	return false
}

// mayRefuseRowRewrite reports whether one of pending may rewrite the rows
// of rel, of a table below it or of a typed table of it, whose row type
// another relation's column holds, which refuses the statement after
// earlier subcommands ran.
func (c *Catalog) mayRefuseRowRewrite(rel *Relation, pending []pendingATCmd) bool {
	if !slices.ContainsFunc(pending, func(p pendingATCmd) bool { return c.rewritesRows(nodes.AlterTableType(p.cmd.Subtype)) }) {
		return false
	}
	targets := []*Relation{rel}
	typed, _ := c.typedTableDependencies(rel, nodes.DROP_CASCADE)
	for _, r := range append([]*Relation{rel}, typed...) {
		if r != rel {
			targets = append(targets, r)
		}
		for _, inh := range c.findAllInheritors(r) {
			targets = append(targets, inh.rel)
		}
	}
	u := c.buildTypeUses()
	for _, t := range targets {
		if c.findCompositeTypeDependenciesWith(u, t.RowTypeOID, t, "") != nil {
			return true
		}
	}
	return false
}

// noteRowRewrite records that the running ALTER TABLE rewrites the rows of
// rel, when rel stores rows.
func (c *Catalog) noteRowRewrite(rel *Relation) {
	if c.rowRewrites != nil && relKindHasStorage(rel.RelKind) && !slices.Contains(*c.rowRewrites, rel) {
		*c.rowRewrites = append(*c.rowRewrites, rel)
	}
}

// addedColumnValues reports whether a column ATExecAddColumn just added
// takes a value in each existing row that phase 3 computes: an identity,
// a generated value, a default other than a bare NULL, or its domain's
// default or constraints.
//
// pg: src/backend/commands/tablecmds.c — ATExecAddColumn (tab->newvals)
func (c *Catalog) addedColumnValues(col *Column) bool {
	if col.Identity != 0 || col.Generated != 0 {
		return true
	}
	if col.HasDefault && col.DefaultAnalyzed != nil {
		if k, ok := col.DefaultAnalyzed.(*ConstExpr); !ok || !k.IsNull {
			return true
		}
	}
	for oid := col.TypeOID; ; {
		dt := c.domainTypes[oid]
		if dt == nil {
			return false
		}
		if dt.Default != "" || dt.NotNull || len(dt.Constraints) > 0 {
			return true
		}
		oid = dt.BaseTypeOID
	}
}

// runAlterTableCmd runs one subcommand of an ALTER TABLE on rel, and passes
// it on to the descendants it reaches. An ADD COLUMN is transformed first,
// and the descendants add the column as transformed.
func (c *Catalog) runAlterTableCmd(schema *Schema, rel *Relation, relName string, p pendingATCmd, recurse bool) (err error) {
	subtype := nodes.AlterTableType(p.cmd.Subtype)
	if subtype == nodes.AT_AddColumn {
		transformed, seq, terr := c.transformAddColumn(schema, rel, p.cmd)
		if terr != nil {
			return terr
		}
		p.cmd = transformed
		if seq != nil {
			colName := transformed.Def.(*nodes.ColumnDef).Colname
			defer func() {
				if err == nil {
					err = c.ownSerialSequence(seq, rel, colName)
				}
			}()
		}
	}
	beforeCons := len(c.consByRel[rel.OID])
	dropNotNull := false
	dropColWasNotNull := false
	if subtype == nodes.AT_DropConstraint {
		for _, con := range c.consByRel[rel.OID] {
			if con.Name == p.cmd.Name && con.Type == ConstraintNotNull {
				dropNotNull = true
				break
			}
		}
	} else if subtype == nodes.AT_DropColumn {
		if ci, ok := rel.colByName[p.cmd.Name]; ok && rel.Columns[ci].NotNull && !c.isNotNullNoInherit(rel, rel.Columns[ci].AttNum) {
			dropColWasNotNull = true
		}
	}
	if subtype == nodes.AT_AlterColumnType {
		return c.alterColumnTypeTree(schema, rel, relName, p, recurse)
	}
	if err := c.execAlterTableCmd(schema, rel, relName, p.cmd, p.identityOptions, p.using, recurse, false); err != nil {
		return err
	}
	if recurse && simpleRecursion(subtype) {
		// Every table below rel runs the subcommand as its own, once
		// each, after rel.
		// pg: src/backend/commands/tablecmds.c — ATSimpleRecursion
		for _, inh := range c.findAllInheritors(rel) {
			if err := c.execAlterTableCmd(inh.rel.Schema, inh.rel, inh.rel.Name, p.cmd, p.identityOptions, p.using, false, true); err != nil {
				return err
			}
		}
		return nil
	}
	if recurse && shouldRecurse(subtype) {
		if subtype == nodes.AT_AddConstraint && rel.RelKind == 'p' && len(c.consByRel[rel.OID]) > beforeCons {
			// A partitioned table's new key, unique or exclusion
			// constraint, or foreign key, reaches each partition as
			// DefineIndex and addFkRecurseReferencing take it there.
			var parentIdx *Index
			var parentFK *Constraint
			for _, parentCon := range c.consByRel[rel.OID][beforeCons:] {
				if parentCon.IndexOID != 0 && parentCon.Type != ConstraintFK {
					parentIdx = c.indexes[parentCon.IndexOID]
					break
				}
				if parentCon.Type == ConstraintFK {
					parentFK = parentCon
					break
				}
			}
			if parentIdx != nil || parentFK != nil {
				for _, childOID := range c.findPartitionChildRelations(rel.OID) {
					child := c.relationByOID[childOID]
					if child == nil {
						continue
					}
					var err error
					if parentIdx != nil {
						err = c.ensurePartitionIndex(rel, parentIdx, child, false, !c.release.indexClonedOntoPartitions)
					} else {
						err = c.cloneForeignKeyToPartition(rel, parentFK, child)
					}
					if err != nil {
						return err
					}
				}
				return nil
			}
		}
		if subtype == nodes.AT_DropConstraint && (rel.RelKind == 'p' || dropNotNull) {
			// atDropConstraint already follows ConParentID links for partition
			// constraints and propagates NOT NULL drops to descendants by column.
			return nil
		}
		if (subtype == nodes.AT_SetNotNull || subtype == nodes.AT_DropNotNull) && c.release.notNullConstraints {
			// PG 18 SET/DROP NOT NULL propagates through setNotNullTree /
			// dropNotNullConstraintTree with ConIsLocal and ConInhCount tracking.
			return nil
		}
		if con, ok := p.cmd.Def.(*nodes.Constraint); ok && subtype == nodes.AT_AddConstraint && con.Contype != nodes.CONSTR_CHECK {
			// atAddNotNullConstraint passed a not-null constraint on. A key,
			// unique or exclusion constraint reaches only partitions
			// (DefineIndex), and so does a foreign key
			// (addFkRecurseReferencing): an inheritance child takes none.
			return nil
		}
		if subtype == nodes.AT_DropColumn {
			cascade := p.cmd.Behavior == int(nodes.DROP_CASCADE)
			for _, childOID := range c.findChildRelations(rel.OID) {
				childRel := c.relationByOID[childOID]
				if childRel == nil {
					continue
				}
				if err := c.atDropColumnWithParentNotNull(childRel.Schema, childRel, p.cmd.Name, cascade, p.cmd.Missing_ok, true, dropColWasNotNull); err != nil {
					return err
				}
			}
			return nil
		}
		// Each child runs the command and passes it on to its own
		// children, as PostgreSQL's recursion reaches every descendant.
		// SET and DROP NOT NULL change a table the same way however often
		// they reach it, so each table runs them once.
		visited := make(map[uint32]bool)
		var recurseFrom func(parent *Relation, parentBeforeCons int) error
		recurseFrom = func(parent *Relation, parentBeforeCons int) error {
			for _, childOID := range c.findChildRelations(parent.OID) {
				childRel := c.relationByOID[childOID]
				if childRel == nil {
					continue
				}
				if subtype == nodes.AT_SetNotNull || subtype == nodes.AT_DropNotNull {
					if visited[childOID] {
						continue
					}
					visited[childOID] = true
				}
				childBeforeCons := len(c.consByRel[childRel.OID])
				hadIt := c.relationHasCommandTarget(childRel, p.cmd)
				if err := c.execAlterTableCmd(childRel.Schema, childRel, childRel.Name, p.cmd, p.identityOptions, p.using, recurse, true); err != nil {
					return err
				}
				if subtype == nodes.AT_AddConstraint && parent.RelKind == 'p' && childRel.PartitionOf == parent.OID &&
					len(c.consByRel[parent.OID]) > parentBeforeCons && len(c.consByRel[childRel.OID]) > childBeforeCons {
					parentCon := c.consByRel[parent.OID][len(c.consByRel[parent.OID])-1]
					childCon := c.consByRel[childRel.OID][len(c.consByRel[childRel.OID])-1]
					childCon.ConParentID = parentCon.OID
				}
				// A child that merged an added column or CHECK with its own,
				// or kept or never had a dropped CHECK, does not pass the
				// command on.
				hasIt := c.relationHasCommandTarget(childRel, p.cmd)
				if (subtype == nodes.AT_AddColumn || subtype == nodes.AT_AddConstraint) && hadIt || subtype == nodes.AT_DropConstraint && (hasIt || !hadIt) {
					continue
				}
				if err := recurseFrom(childRel, childBeforeCons); err != nil {
					return err
				}
			}
			return nil
		}
		// A NO INHERIT CHECK reaches no child; an unnamed one reaches each
		// under the name the parent's took, so shared descendants merge it.
		if con, ok := p.cmd.Def.(*nodes.Constraint); ok && subtype == nodes.AT_AddConstraint && con.Contype == nodes.CONSTR_CHECK {
			if con.IsNoInherit {
				return nil
			}
			if con.Conname == "" && len(c.consByRel[rel.OID]) > beforeCons {
				named := *con
				named.Conname = c.consByRel[rel.OID][len(c.consByRel[rel.OID])-1].Name
				cmd := *p.cmd
				cmd.Def = &named
				p.cmd = &cmd
			}
		}
		if subtype == nodes.AT_AddColumn {
			p.cmd = c.nameInlineChecks(rel, beforeCons, p.cmd)
		}
		if err := recurseFrom(rel, beforeCons); err != nil {
			return err
		}
		// The foreign keys an ADD COLUMN made reach the partitions once each
		// has the column, as clones.
		// pg: src/backend/commands/tablecmds.c — addFkRecurseReferencing
		if subtype == nodes.AT_AddColumn && rel.RelKind == 'p' {
			for _, fk := range c.consByRel[rel.OID][min(beforeCons, len(c.consByRel[rel.OID])):] {
				if fk.Type != ConstraintFK {
					continue
				}
				for _, childOID := range c.findPartitionChildRelations(rel.OID) {
					if child := c.relationByOID[childOID]; child != nil {
						if err := c.cloneForeignKeyToPartition(rel, fk, child); err != nil {
							return err
						}
					}
				}
			}
		}
	}
	return nil
}

// nameInlineChecks gives an ADD COLUMN's unnamed CHECKs the names the
// parent's took, in order, so a child reached twice merges them.
func (c *Catalog) nameInlineChecks(rel *Relation, beforeCons int, atc *nodes.AlterTableCmd) *nodes.AlterTableCmd {
	cd, ok := atc.Def.(*nodes.ColumnDef)
	if !ok || cd.Constraints == nil {
		return atc
	}
	var added []string
	for _, con := range c.consByRel[rel.OID][min(beforeCons, len(c.consByRel[rel.OID])):] {
		if con.Type == ConstraintCheck {
			added = append(added, con.Name)
		}
	}
	named := *cd
	named.Constraints = &nodes.List{}
	for _, item := range cd.Constraints.Items {
		if con, ok := item.(*nodes.Constraint); ok && con.Contype == nodes.CONSTR_CHECK && len(added) > 0 {
			copied := *con
			if copied.Conname == "" {
				copied.Conname = added[0]
			}
			added = added[1:]
			item = &copied
		}
		named.Constraints.Items = append(named.Constraints.Items, item)
	}
	cmd := *atc
	cmd.Def = &named
	return &cmd
}

// setNotNullDown makes the column NOT NULL on rel and its descendants, which
// take a new not-null constraint named conName, or a name of their own when
// it is empty.
func (c *Catalog) setNotNullDown(rel *Relation, name, conName string) error {
	if c.release.notNullConstraints {
		return c.setNotNullTreeNamed(rel, name, conName, true, true)
	}
	visited := make(map[uint32]bool)
	var walk func(r *Relation) error
	walk = func(r *Relation) error {
		if _, ok := r.colByName[name]; visited[r.OID] || !ok {
			return nil
		}
		visited[r.OID] = true
		if err := c.atSetNotNull(r, name); err != nil {
			return err
		}
		for _, oid := range c.findChildRelations(r.OID) {
			if child := c.relationByOID[oid]; child != nil {
				if err := walk(child); err != nil {
					return err
				}
			}
		}
		return nil
	}
	return walk(rel)
}

// addCheckToInheritanceTree adds an inherited CHECK to rel and passes it on
// to rel's children, stopping at a table that already has it.
func (c *Catalog) addCheckToInheritanceTree(rel *Relation, con ConstraintDef) error {
	had := con.Name != "" && c.checkConstraintNamed(rel, con.Name) != nil
	if err := c.addConstraint(rel.Schema, rel, con); err != nil {
		return err
	}
	if had {
		return nil
	}
	for _, childOID := range c.findChildRelations(rel.OID) {
		if child := c.relationByOID[childOID]; child != nil {
			if err := c.addCheckToInheritanceTree(child, con); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkConstraintNamed returns rel's CHECK of the name, or nil.
func (c *Catalog) checkConstraintNamed(rel *Relation, name string) *Constraint {
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintCheck && con.Name == name {
			return con
		}
	}
	return nil
}

// relationHasCommandTarget reports whether rel has the column an ADD COLUMN
// adds, or the CHECK an ADD or DROP CONSTRAINT names.
func (c *Catalog) relationHasCommandTarget(rel *Relation, atc *nodes.AlterTableCmd) bool {
	switch nodes.AlterTableType(atc.Subtype) {
	case nodes.AT_AddColumn:
		if cd, ok := atc.Def.(*nodes.ColumnDef); ok {
			_, exists := rel.colByName[cd.Colname]
			return exists
		}
	case nodes.AT_AddConstraint:
		if con, ok := atc.Def.(*nodes.Constraint); ok && con.Contype == nodes.CONSTR_CHECK && con.Conname != "" {
			return c.checkConstraintNamed(rel, con.Conname) != nil
		}
	case nodes.AT_DropConstraint:
		return c.checkConstraintNamed(rel, atc.Name) != nil
	default:
	}
	return false
}

// transformAlterColumnUsing analyzes, before 13, the USING expression of
// each ALTER COLUMN TYPE of an ALTER TABLE against rel, as
// transformAlterTableStmt does before any subcommand's relation kind is
// checked.
//
// pg: src/backend/parser/parse_utilcmd.c:3302 (REL_12_22) — transformAlterTableStmt (AT_AlterColumnType)
func (c *Catalog) transformAlterColumnUsing(rel *Relation, cmds *nodes.List) error {
	if !c.release.alterTableTransformedFirst || cmds == nil {
		return nil
	}
	for _, item := range cmds.Items {
		atc, ok := item.(*nodes.AlterTableCmd)
		if !ok || nodes.AlterTableType(atc.Subtype) != nodes.AT_AlterColumnType {
			continue
		}
		if cd, ok := atc.Def.(*nodes.ColumnDef); ok && cd.RawDefault != nil {
			if _, err := c.analyzeAlterColumnTransform(cd.RawDefault, rel, rel); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkAlterTableCmdRelKind refuses a subcommand on a kind of relation
// ATPrepCmd does not let it alter.
//
// pg: src/backend/commands/tablecmds.c — ATPrepCmd, ATSimplePermissions
func (c *Catalog) checkAlterTableCmdRelKind(relName string, relkind byte, subtype nodes.AlterTableType) error {
	switch subtype {
	case nodes.AT_AttachPartition, nodes.AT_DetachPartition, nodes.AT_DetachPartitionFinalize:
		// 12 transforms the subcommand first, refusing what is not
		// partitioned, and what is no table with an internal error.
		// pg: src/backend/parser/parse_utilcmd.c — transformPartitionCmd (12)
		if c.release.alterTableTransformedFirst {
			if relkind != 'r' && relkind != 'p' {
				return &Error{Code: CodeInternalError, Message: fmt.Sprintf("%q is not a partitioned table or index", relName)}
			}
			return nil
		}
	}
	return c.atSimplePermissions(relName, relkind, subtype)
}

// checkForeignTableConstraintsAsTable refuses, before 13, the key, unique
// and exclusion constraints and the foreign keys ALTER TABLE adds to a
// foreign table it names with the TABLE keyword, which the release
// transforms as a table's: a key, unique or exclusion constraint becomes an
// index, which ATPrepCmd takes on no foreign table, and
// addFkRecurseReferencing refuses a foreign key.
//
// pg: src/backend/parser/parse_utilcmd.c — transformAlterTableStmt (12: cxt.isforeign)
// pg: src/backend/commands/tablecmds.c — ATPrepCmd (AT_AddIndex), addFkRecurseReferencing
func (c *Catalog) checkForeignTableConstraintsAsTable(relName string, atc *nodes.AlterTableCmd) error {
	var cons []nodes.Node
	switch def := atc.Def.(type) {
	case *nodes.Constraint:
		if nodes.AlterTableType(atc.Subtype) == nodes.AT_AddConstraint {
			cons = []nodes.Node{def}
		}
	case *nodes.ColumnDef:
		if nodes.AlterTableType(atc.Subtype) == nodes.AT_AddColumn && def.Constraints != nil {
			cons = def.Constraints.Items
		}
	}
	for _, n := range cons {
		con, ok := n.(*nodes.Constraint)
		if !ok {
			continue
		}
		switch con.Contype {
		case nodes.CONSTR_PRIMARY, nodes.CONSTR_UNIQUE, nodes.CONSTR_EXCLUSION:
			return c.atSimplePermissions(relName, 'f', nodes.AT_AddIndex)
		case nodes.CONSTR_FOREIGN:
			return &Error{Code: CodeWrongObjectType, Message: "foreign key constraints are not supported on foreign tables"}
		}
	}
	return nil
}

func (c *Catalog) snapshotForAlterRollback() func() {
	restore, _ := c.snapshotAlterState()
	return restore
}

// snapshotAlterState is snapshotForAlterRollback that also returns the copy
// of the catalog the rollback takes back, which a caller may read or clone
// but must not change.
func (c *Catalog) snapshotAlterState() (func(), *Catalog) {
	origSchemas := make(map[uint32]*Schema, len(c.schemas))
	for oid, s := range c.schemas {
		origSchemas[oid] = s
	}
	origRels := make(map[uint32]*Relation, len(c.relationByOID))
	origCols := make(map[uint32]map[string]*Column, len(c.relationByOID))
	for oid, r := range c.relationByOID {
		origRels[oid] = r
		cm := make(map[string]*Column, len(r.Columns))
		for _, col := range r.Columns {
			cm[col.Name] = col
		}
		origCols[oid] = cm
	}
	origIndexes := make(map[uint32]*Index, len(c.indexes))
	for oid, idx := range c.indexes {
		origIndexes[oid] = idx
	}
	origCons := make(map[uint32]*Constraint, len(c.constraints))
	for oid, con := range c.constraints {
		origCons[oid] = con
	}
	origSeqs := make(map[uint32]*Sequence, len(c.sequenceByOID))
	for oid, seq := range c.sequenceByOID {
		origSeqs[oid] = seq
	}
	origRules := make(map[uint32]*Rule, len(c.rules))
	for oid, rule := range c.rules {
		origRules[oid] = rule
	}
	snap := c.Clone()

	restore := func() {
		savedWarnings := c.warnings
		*c = *snap
		c.warnings = savedWarnings

		c.schemas = make(map[uint32]*Schema, len(snap.schemas))
		c.schemaByName = make(map[string]*Schema, len(snap.schemaByName))
		for oid, cs := range snap.schemas {
			s := origSchemas[oid]
			if s == nil {
				s = cs
			} else {
				*s = *cs
				s.Relations = make(map[string]*Relation, len(cs.Relations))
				s.Indexes = make(map[string]*Index, len(cs.Indexes))
				s.Sequences = make(map[string]*Sequence, len(cs.Sequences))
			}
			c.schemas[oid] = s
			c.schemaByName[s.Name] = s
		}
		// Functions restored from the snapshot point at its schema copies.
		for _, up := range c.userProcs {
			if up.Schema != nil {
				if s := c.schemas[up.Schema.OID]; s != nil {
					up.Schema = s
				}
			}
		}

		c.relationByOID = make(map[uint32]*Relation, len(snap.relationByOID))
		c.rules = make(map[uint32]*Rule, len(snap.rules))
		for oid, cr := range snap.relationByOID {
			r := origRels[oid]
			if r == nil {
				r = cr
			} else {
				*r = *cr
				if cr.Columns != nil {
					cols := make([]*Column, len(cr.Columns))
					cm := origCols[oid]
					for i, ccol := range cr.Columns {
						if ocol := cm[ccol.Name]; ocol != nil {
							*ocol = *ccol
							cols[i] = ocol
						} else {
							cols[i] = ccol
						}
					}
					r.Columns = cols
				}
			}
			if cr.Rules != nil {
				rm := make(map[string]*Rule, len(cr.Rules))
				for k, crule := range cr.Rules {
					if crule == nil {
						continue
					}
					if orule := origRules[crule.OID]; orule != nil {
						*orule = *crule
						rm[k] = orule
						c.rules[orule.OID] = orule
					} else {
						rm[k] = crule
						if crule.OID != 0 {
							c.rules[crule.OID] = crule
						}
					}
				}
				r.Rules = rm
			}
			r.Schema = c.schemas[cr.Schema.OID]
			c.relationByOID[oid] = r
			r.Schema.Relations[r.Name] = r
		}

		c.indexes = make(map[uint32]*Index, len(snap.indexes))
		c.indexesByRel = make(map[uint32][]*Index, len(snap.indexesByRel))
		for oid, ci := range snap.indexes {
			idx := origIndexes[oid]
			if idx == nil {
				idx = ci
			} else {
				*idx = *ci
			}
			idx.Schema = c.schemas[ci.Schema.OID]
			c.indexes[oid] = idx
			c.indexesByRel[idx.RelOID] = append(c.indexesByRel[idx.RelOID], idx)
			idx.Schema.Indexes[idx.Name] = idx
		}

		c.constraints = make(map[uint32]*Constraint, len(snap.constraints))
		c.consByRel = make(map[uint32][]*Constraint, len(snap.consByRel))
		c.consByName = make(map[string][]*Constraint, len(snap.consByName))
		for oid, cc := range snap.constraints {
			con := origCons[oid]
			if con == nil {
				con = cc
			} else {
				*con = *cc
			}
			c.constraints[oid] = con
			c.consByRel[con.RelOID] = append(c.consByRel[con.RelOID], con)
			c.consByName[con.Name] = append(c.consByName[con.Name], con)
		}

		c.sequenceByOID = make(map[uint32]*Sequence, len(snap.sequenceByOID))
		for oid, cseq := range snap.sequenceByOID {
			seq := origSeqs[oid]
			if seq == nil {
				seq = cseq
			} else {
				*seq = *cseq
			}
			seq.Schema = c.schemas[cseq.Schema.OID]
			c.sequenceByOID[oid] = seq
			seq.Schema.Sequences[seq.Name] = seq
		}
	}
	return restore, snap
}

// AlterIndexStmt applies ALTER INDEX commands.
//
// pg: src/backend/commands/tablecmds.c — AlterTable dispatch for OBJECT_INDEX
func (c *Catalog) AlterIndexStmt(stmt *nodes.AlterTableStmt) error {
	if stmt.Relation == nil {
		return errInvalidParameterValue("ALTER INDEX requires an index name")
	}
	_, parentIdx, err := c.findIndexRelation(stmt.Relation.Schemaname, stmt.Relation.Relname)
	if err != nil {
		if stmt.Missing_ok && missingObject(err) {
			c.addWarning(CodeWarningSkip, fmt.Sprintf("relation %q does not exist, skipping", stmt.Relation.Relname))
			return nil
		}
		return err
	}
	return c.execAlterIndexCmds(parentIdx, stmt.Cmds, true)
}

func (c *Catalog) execAlterIndexCmds(parentIdx *Index, cmds *nodes.List, allowAttachPartition bool) error {
	if cmds == nil {
		return nil
	}

	// An index on a partitioned table is a partitioned index.
	relkind := byte('i')
	if rel := c.findRelByOID(parentIdx.RelOID); rel != nil && rel.RelKind == 'p' {
		relkind = 'I'
	}
	// Validate every subcommand before any of them runs, so a later failure
	// leaves the index as PostgreSQL's statement rollback would.
	setsTablespace := false
	for _, item := range cmds.Items {
		atc, ok := item.(*nodes.AlterTableCmd)
		if !ok {
			continue
		}
		switch subtype := nodes.AlterTableType(atc.Subtype); subtype {
		case nodes.AT_AttachPartition, nodes.AT_DetachPartition, nodes.AT_DetachPartitionFinalize:
			// checkIndexPartitionCmd checks the kind as each release does.
		default:
			// pg: src/backend/commands/tablecmds.c — ATPrepCmd, ATSimplePermissions
			if err := c.atSimplePermissions(parentIdx.Name, relkind, subtype); err != nil {
				return err
			}
		}
		switch nodes.AlterTableType(atc.Subtype) {
		case nodes.AT_SetOptions, nodes.AT_ResetOptions:
			// 12 sets an index column's options as a table column's.
			// pg: src/backend/commands/tablecmds.c — ATExecSetOptions
			if !slices.Contains(c.indexColumnNames(parentIdx), atc.Name) {
				return errUndefinedColumn(atc.Name)
			}
			opts, _ := atc.Def.(*nodes.List)
			if err := c.validateAttributeRelOptions(opts, nodes.AlterTableType(atc.Subtype) == nodes.AT_ResetOptions); err != nil {
				return err
			}
		case nodes.AT_SetTableSpace:
			if err := c.checkRelationTablespace(atc.Name); err != nil {
				return err
			}
			if err := checkTablespaceOnce(&setsTablespace); err != nil {
				return err
			}
		case nodes.AT_ChangeOwner:
			if atc.Newowner != nil {
				if err := c.checkRole(c.ownerRoleName(atc.Newowner)); err != nil {
					return err
				}
			}
			// An index's owner is its table's: a plain index's ALTER warns
			// and changes nothing, a partitioned index's is refused.
			// pg: src/backend/commands/tablecmds.c:16846 (REL_18_7) — ATExecChangeOwner
			if relkind == 'I' {
				return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot change owner of index %q", parentIdx.Name)}
			}
		case nodes.AT_SetRelOptions, nodes.AT_ReplaceRelOptions:
			opts, _ := atc.Def.(*nodes.List)
			if err := c.validateRelOptions(opts, 'i', parentIdx.AccessMethod); err != nil {
				return err
			}
		case nodes.AT_ResetRelOptions:
			opts, _ := atc.Def.(*nodes.List)
			if err := c.validateResetRelOptions(opts, 'i'); err != nil {
				return err
			}
		case nodes.AT_SetStatistics:
			if err := c.validateIndexSetStatistics(parentIdx, atc); err != nil {
				return err
			}
		case nodes.AT_AttachPartition:
			if err := c.checkIndexPartitionCmd(parentIdx, nodes.AT_AttachPartition, allowAttachPartition); err != nil {
				return err
			}
			pc, ok := atc.Def.(*nodes.PartitionCmd)
			if !ok {
				return fmt.Errorf("AT_AttachPartition: expected PartitionCmd")
			}
			if err := c.checkAttachIndexPartition(parentIdx, pc); err != nil {
				return err
			}
		case nodes.AT_DetachPartition, nodes.AT_DetachPartitionFinalize:
			return c.checkIndexPartitionCmd(parentIdx, nodes.AlterTableType(atc.Subtype), allowAttachPartition)
		default:
			return errWrongObjectType(parentIdx.Name, "a table")
		}
	}

	savedTablespace := parentIdx.Tablespace
	savedParent := parentIdx.ParentIndexOID
	savedOptions := parentIdx.Options
	for _, item := range cmds.Items {
		atc, ok := item.(*nodes.AlterTableCmd)
		if !ok {
			continue
		}
		switch nodes.AlterTableType(atc.Subtype) {
		case nodes.AT_SetTableSpace:
			parentIdx.Tablespace = normalizeTablespace(atc.Name)
		case nodes.AT_ChangeOwner:
			c.addWarning(CodeWarning, fmt.Sprintf("cannot change owner of index %q", parentIdx.Name))
		case nodes.AT_SetRelOptions, nodes.AT_ReplaceRelOptions:
			opts, _ := atc.Def.(*nodes.List)
			parentIdx.Options = setRelOptions(parentIdx.Options, opts, false, false)
		case nodes.AT_ResetRelOptions:
			opts, _ := atc.Def.(*nodes.List)
			parentIdx.Options = setRelOptions(parentIdx.Options, opts, true, false)
		case nodes.AT_AttachPartition:
			pc, ok := atc.Def.(*nodes.PartitionCmd)
			if !ok {
				return fmt.Errorf("AT_AttachPartition: expected PartitionCmd")
			}
			if err := c.atExecAttachIndexPartition(parentIdx, pc); err != nil {
				parentIdx.Tablespace = savedTablespace
				parentIdx.ParentIndexOID = savedParent
				parentIdx.Options = savedOptions
				return err
			}
		}
	}
	return nil
}

func (c *Catalog) indexColumnNames(idx *Index) []string {
	if len(idx.ColumnNames) == len(idx.Columns) {
		return idx.ColumnNames
	}
	idx.ColumnNames = defaultIndexColumnNames(c, idx)
	return idx.ColumnNames
}

func (c *Catalog) validateIndexSetStatistics(idx *Index, atc *nodes.AlterTableCmd) error {
	if err := checkStatisticsTarget(atc.Def); err != nil {
		return err
	}
	colNames := c.indexColumnNames(idx)
	if atc.Num != 0 {
		if atc.Num < 1 || int(atc.Num) > len(idx.Columns) {
			return errUndefinedColumn(fmt.Sprintf("column %d", atc.Num))
		}
		if idx.Columns[atc.Num-1] != 0 {
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: fmt.Sprintf("cannot alter statistics on non-expression column %q of index %q", colNames[atc.Num-1], idx.Name),
			}
		}
		return nil
	}
	pos := slices.Index(colNames, atc.Name)
	if pos < 0 {
		return errUndefinedColumn(atc.Name)
	}
	if idx.Columns[pos] != 0 {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: fmt.Sprintf("cannot alter statistics on non-expression column %q of index %q", atc.Name, idx.Name),
		}
	}
	return nil
}

// checkIndexPartitionCmd refuses ATTACH or DETACH PARTITION on index idx,
// but for ATTACH on a partitioned index. alterIndex is true for ALTER INDEX,
// false for ALTER TABLE naming an index, whose ATTACH carries a bound.
//
// pg: src/backend/commands/tablecmds.c — ATPrepCmd (AT_AttachPartition, AT_DetachPartition)
// pg: src/backend/parser/parse_utilcmd.c — transformPartitionCmd
func (c *Catalog) checkIndexPartitionCmd(idx *Index, subtype nodes.AlterTableType, alterIndex bool) error {
	rel := c.findRelByOID(idx.RelOID)
	partitioned := rel != nil && rel.RelKind == 'p'
	if c.release.alterTableTransformedFirst {
		if !partitioned {
			return errInvalidObjectDefinition(fmt.Sprintf("index %q is not partitioned", idx.Name))
		}
		if subtype == nodes.AT_AttachPartition {
			return nil
		}
		return errWrongObjectType(idx.Name, "a table")
	}
	if subtype != nodes.AT_AttachPartition || !partitioned {
		if alterIndex {
			return errWrongObjectType(idx.Name, "a partitioned index")
		}
		return errWrongObjectType(idx.Name, "a table")
	}
	if !alterIndex {
		return errInvalidObjectDefinition(fmt.Sprintf("%q is not a partitioned table", idx.Name))
	}
	return nil
}

func (c *Catalog) checkAttachIndexPartition(parentIdx *Index, pc *nodes.PartitionCmd) error {
	_, _, err := c.resolveAttachIndexPartition(parentIdx, pc)
	return err
}

// resolveAttachIndexPartition resolves the index an ATTACH PARTITION names
// and checks that it may become a partition of parentIdx: an index on a
// partition of parentIdx's table, attached to no other index, beside no
// other index attached to parentIdx, defined as parentIdx is, and backing a
// constraint when parentIdx does. It returns nil for an index attached to
// parentIdx already.
//
// pg: src/backend/commands/tablecmds.c — ATExecAttachPartitionIdx, RangeVarCallbackForAttachIndex, refuseDupeIndexAttach
func (c *Catalog) resolveAttachIndexPartition(parentIdx *Index, pc *nodes.PartitionCmd) (*Index, *Relation, error) {
	if pc == nil || pc.Name == nil {
		return nil, nil, errInvalidParameterValue("ATTACH PARTITION requires an index name")
	}
	parentRel := c.findRelByOID(parentIdx.RelOID)
	if parentRel == nil || parentRel.RelKind != 'p' {
		return nil, nil, errWrongObjectType(parentIdx.Name, "a partitioned index")
	}

	_, childIdx, err := c.findIndexRelation(pc.Name.Schemaname, pc.Name.Relname)
	if err != nil {
		var refusal *Error
		if errors.As(err, &refusal) && refusal.Code == CodeWrongObjectType {
			return nil, nil, errInvalidObjectDefinition(fmt.Sprintf("%q is not an index", pc.Name.Relname))
		}
		return nil, nil, err
	}
	childRel := c.findRelByOID(childIdx.RelOID)
	if childRel == nil {
		return nil, nil, errUndefinedTable(pc.Name.Relname)
	}
	if childIdx.ParentIndexOID == parentIdx.OID {
		return nil, nil, nil
	}
	cannotAttach := func(code, detail string) error {
		return &Error{Code: code, Message: fmt.Sprintf("cannot attach index %q as a partition of index %q\nDetail: %s", childIdx.Name, parentIdx.Name, detail)}
	}
	for _, other := range c.indexesByRel[childRel.OID] {
		if other != childIdx && other.ParentIndexOID == parentIdx.OID {
			return nil, nil, cannotAttach(CodeObjectNotInPrerequisiteState, fmt.Sprintf("Another index is already attached for partition %q.", childRel.Name))
		}
	}
	if childIdx.ParentIndexOID != 0 {
		return nil, nil, cannotAttach(CodeObjectNotInPrerequisiteState, fmt.Sprintf("Index %q is already attached to another index.", childIdx.Name))
	}
	if childRel.PartitionOf != parentRel.OID {
		return nil, nil, cannotAttach(CodeObjectNotInPrerequisiteState, fmt.Sprintf("Index %q is not an index on any partition of table %q.", childIdx.Name, parentRel.Name))
	}
	if !c.partitionIndexesMatch(childRel, childIdx, parentRel, parentIdx) {
		return nil, nil, cannotAttach(CodeInvalidObjectDefinition, "The index definitions do not match.")
	}
	if c.constraints[parentIdx.ConstraintOID] != nil && c.constraints[childIdx.ConstraintOID] == nil {
		return nil, nil, cannotAttach(CodeInvalidObjectDefinition, fmt.Sprintf("The index %q belongs to a constraint in table %q but no constraint exists for index %q.", parentIdx.Name, parentRel.Name, childIdx.Name))
	}
	return childIdx, childRel, nil
}

func (c *Catalog) atExecAttachIndexPartition(parentIdx *Index, pc *nodes.PartitionCmd) error {
	childIdx, _, err := c.resolveAttachIndexPartition(parentIdx, pc)
	if err != nil {
		return err
	}
	if childIdx != nil {
		c.attachPartitionIndex(childIdx, parentIdx)
	}
	// An invalid parent becomes valid once each partition has a valid index
	// attached, whether this one was attached now or already.
	// pg: src/backend/commands/tablecmds.c — ATExecAttachPartitionIdx
	if parentIdx.Invalid {
		c.validatePartitionedIndex(parentIdx)
	}
	return nil
}

// validatePartitionedIndex makes the partitioned index idx valid when each
// partition of its table has a valid index attached to it, and then looks
// at the index idx is attached to in turn.
//
// pg: src/backend/commands/tablecmds.c — validatePartitionedIndex
func (c *Catalog) validatePartitionedIndex(idx *Index) {
	for idx != nil && idx.Invalid {
		valid := 0
		for _, child := range c.indexes {
			if child != nil && child.ParentIndexOID == idx.OID && !child.Invalid {
				valid++
			}
		}
		if valid != len(c.findPartitionChildRelations(idx.RelOID)) {
			return
		}
		idx.Invalid = false
		idx = c.indexes[idx.ParentIndexOID]
	}
}

// execAlterTableCmd executes a single ALTER TABLE subcommand. using is the
// analyzed USING expression of ALTER COLUMN TYPE, nil without one.
func (c *Catalog) execAlterTableCmd(schema *Schema, rel *Relation, relName string, atc *nodes.AlterTableCmd, identityOptions *nodes.List, using AnalyzedExpr, recurse, recursing bool) error {
	cascade := atc.Behavior == int(nodes.DROP_CASCADE)

	switch nodes.AlterTableType(atc.Subtype) {
	case nodes.AT_AddColumn:
		cd, ok := atc.Def.(*nodes.ColumnDef)
		if !ok {
			return fmt.Errorf("AT_AddColumn: expected ColumnDef")
		}
		// A partition's columns are its parent's.
		// pg: src/backend/commands/tablecmds.c — ATExecAddColumn
		if rel.PartitionOf != 0 && !recursing {
			return &Error{Code: CodeWrongObjectType, Message: "cannot add column to a partition"}
		}
		if cd.TypeName != nil && cd.TypeName.Setof && !c.release.addColumnRefusesSetof {
			// The column takes the element type.
			tn := *cd.TypeName
			tn.Setof = false
			elem := *cd
			elem.TypeName = &tn
			cd = &elem
		}
		colDef, inlineCons, err := c.convertColumnDef(cd, relName, schema)
		if err != nil {
			return err
		}
		if c.release.notNullConstraints && recursing && colDef.NotNullNoInherit {
			// A NO INHERIT not-null constraint stays on the parent.
			colDef.NotNull, colDef.NotNullConName, colDef.NotNullNoInherit = false, "", false
		}
		// ALTER TABLE ... ADD COLUMN IF NOT EXISTS on an already-present column is a
		// complete no-op: skip identity validation, the column add, and all of the
		// default/generated/inline-constraint processing below.
		if atc.Missing_ok {
			if _, exists := rel.colByName[colDef.Name]; exists {
				return nil
			}
		}
		if colDef.Identity != 0 && recurse && !recursing && (rel.RelKind != 'p' || !c.release.partitionedIdentity) && len(c.findChildRelations(rel.OID)) > 0 {
			return &Error{Code: CodeInvalidTableDefinition,
				Message: "cannot recursively add identity column to table that has child tables"}
		}
		// A child that has a column of the name already takes the parent's
		// as one more parent's.
		// pg: src/backend/commands/tablecmds.c — ATExecAddColumn
		if idx, exists := rel.colByName[colDef.Name]; recursing && exists {
			existing := rel.Columns[idx]
			typeOID, typmod, err := c.ResolveType(colDef.Type)
			if err != nil {
				return err
			}
			if existing.TypeOID != typeOID || existing.TypeMod != typmod {
				return errDatatypeMismatch(fmt.Sprintf("child table %q has different type for column %q", rel.Name, colDef.Name))
			}
			var userCollOID uint32
			if colDef.CollClause != nil {
				if _, userCollOID, err = c.resolveColumnCollation(colDef.CollClause.Collname, typeOID); err != nil {
					return err
				}
			}
			if existing.Collation != c.effectiveColumnCollation(typeOID, colDef.CollationName, userCollOID) {
				return &Error{Code: CodeCollationMismatch, Message: fmt.Sprintf("child table %q has different collation for column %q", rel.Name, colDef.Name)}
			}
			existing.InhCount++
			// The column's NOT NULL and CHECKs still reach the child and its
			// descendants. From 18 the parent's not-null constraint merges
			// with the child's, which must be inheritable and valid.
			// pg: src/backend/catalog/pg_constraint.c — AdjustNotNullInheritance
			if colDef.NotNull {
				if nn := c.findNotNullConstraint(rel, existing.AttNum); nn != nil && c.release.notNullConstraints {
					if nn.ConNoInherit {
						return &Error{Code: CodeObjectNotInPrerequisiteState,
							Message: fmt.Sprintf("cannot change NO INHERIT status of NOT NULL constraint %q on relation %q", nn.Name, rel.Name)}
					}
					if !nn.Validated {
						return &Error{Code: CodeObjectNotInPrerequisiteState,
							Message: fmt.Sprintf("incompatible NOT VALID constraint %q on relation %q", nn.Name, rel.Name)}
					}
				}
				// The child's new constraint takes the parent's name, as a
				// column the child did not have does.
				var parentName string
				if name := c.inheritedNotNullConstraintName(rel, colDef.Name); name != "" && c.checkConstraintNameFree(rel.OID, name) == nil {
					parentName = name
				}
				if err := c.setNotNullDown(rel, colDef.Name, parentName); err != nil {
					return err
				}
			}
			for _, con := range inlineCons {
				if con.Type == ConstraintCheck && !con.NoInherit {
					con.Inherited = true
					if err := c.addCheckToInheritanceTree(rel, con); err != nil {
						return err
					}
				}
			}
			return nil
		}
		if err := c.atAddColumn(schema, rel, relName, colDef, recursing); err != nil {
			return err
		}
		addedCol := rel.Columns[len(rel.Columns)-1]
		rollbackAddedCol := func(addedCons []*Constraint) {
			for _, con := range addedCons {
				c.removeConstraint(schema, con)
			}
			c.removeNotNullConstraint(schema, rel, addedCol.AttNum)
			for _, seq := range c.sequenceByOID {
				if seq.OwnerRelOID == rel.OID && seq.OwnerAttNum == addedCol.AttNum {
					c.removeSequence(seq.Schema, seq)
				}
			}
			n := 0
			for _, d := range c.deps {
				if (d.ObjType == 'r' && d.ObjOID == rel.OID && d.ObjSubID == int32(addedCol.AttNum)) ||
					(d.RefType == 'r' && d.RefOID == rel.OID && d.RefSubID == int32(addedCol.AttNum)) {
					continue
				}
				c.deps[n] = d
				n++
			}
			c.deps = c.deps[:n]
			delete(rel.colByName, addedCol.Name)
			rel.Columns = rel.Columns[:len(rel.Columns)-1]
		}
		// Analyze column default after column is added to the relation.
		// Coerce to column type to match PG's cookDefault (COERCE_IMPLICIT_CAST format).
		if colDef.RawDefault != nil {
			addedCol.HasDefault = true
			analyzed, err := c.AnalyzeColumnDefaultExpr(colDef.RawDefault, rel)
			if err != nil && c.unknownOnSnapshot(err) {
				read, err := c.writtenReads(colDef.RawDefault, func(n nodes.Node) (AnalyzedExpr, error) {
					return c.AnalyzeColumnDefaultExpr(n, rel)
				})
				if err != nil {
					rollbackAddedCol(nil)
					return err
				}
				c.recordWrittenColumnDeps(rel, addedCol.AttNum, read)
				addedCol.Default = colDef.defaultText
			} else if err != nil {
				rollbackAddedCol(nil)
				return err
			}
			if analyzed != nil {
				coerced, cerr := c.coerceToTargetTypeWithFormat(analyzed, analyzed.exprType(), addedCol.TypeOID, 'a', 'i')
				if cerr != nil {
					rollbackAddedCol(nil)
					return cerr
				}
				if coerced != nil {
					analyzed = coerced
				}
				if err := c.checkExprReferences(analyzed); err != nil {
					rollbackAddedCol(nil)
					return err
				}
				addedCol.DefaultAnalyzed = analyzed
				c.recordDependencyOnSingleRelExprForObject('r', rel.OID, int32(addedCol.AttNum), analyzed, rel.OID,
					DepNormal, DepNormal)
				rte := c.buildRelationRTE(rel)
				addedCol.Default = c.DeparseExpr(analyzed, []*RangeTableEntry{rte}, false)
			}
		}
		if colDef.RawGenExpr != nil && colDef.Generated != 0 {
			if rawExprContainsSubLink(colDef.RawGenExpr) {
				rollbackAddedCol(nil)
				return &Error{Code: CodeFeatureNotSupported,
					Message: "cannot use subquery in column generation expression"}
			}
			analyzed, err := c.analyzeGenerationExpr(colDef.RawGenExpr, rel)
			if err != nil {
				if c.unknownOnSnapshot(err) && addedCol.Generated != 'v' {
					read, err := c.checkWrittenGenerationExpr(colDef.RawGenExpr, rel)
					if err != nil {
						rollbackAddedCol(nil)
						return err
					}
					c.recordGenerationDeps(rel, addedCol.AttNum, read...)
					addedCol.GenerationExpr = c.writtenText(colDef.RawGenExpr)
					addedCol.Default = addedCol.GenerationExpr
				} else if !c.installingSnapshot {
					rollbackAddedCol(nil)
					return err
				}
			} else if analyzed != nil {
				if !c.installingSnapshot {
					if err := c.checkGenerationExpr(rel, analyzed); err != nil {
						rollbackAddedCol(nil)
						return err
					}
				}
				if addedCol.Generated == 'v' && !c.installingSnapshot {
					if err := c.checkVirtualGeneratedSecurity(analyzed); err != nil {
						rollbackAddedCol(nil)
						return err
					}
				}
				coerced, cerr := c.coerceToTargetTypeWithFormat(analyzed, analyzed.exprType(), addedCol.TypeOID, 'a', 'i')
				if cerr != nil {
					if !c.installingSnapshot {
						rollbackAddedCol(nil)
						return cerr
					}
				} else if coerced != nil {
					analyzed = coerced
				}
				if err := c.checkExprReferences(analyzed); err != nil {
					rollbackAddedCol(nil)
					return err
				}
				addedCol.DefaultAnalyzed = analyzed
				c.recordGenerationDeps(rel, addedCol.AttNum, analyzed)
				rte := c.buildRelationRTE(rel)
				genExpr := c.DeparseExpr(analyzed, []*RangeTableEntry{rte}, false)
				addedCol.GenerationExpr = genExpr
				addedCol.Default = genExpr
			}
		}
		// The column is added to every child too, or to none.
		// pg: src/backend/commands/tablecmds.c — ATExecAddColumn
		if !recurse && len(c.findChildRelations(rel.OID)) > 0 {
			rollbackAddedCol(nil)
			return &Error{Code: CodeInvalidTableDefinition, Message: "column must be added to child tables too"}
		}
		var addedCons []*Constraint
		beforeCons := len(c.consByRel[rel.OID])
		c.deferImplicitNotNull = true
		for _, con := range inlineCons {
			if recursing && con.Type == ConstraintCheck {
				if con.NoInherit {
					continue
				}
				con.Inherited = true
			}
			// A foreign key is the table's alone: no inheritance child takes
			// it, and a partition takes a clone of the parent's
			// (runAlterTableCmd).
			// pg: src/backend/parser/parse_utilcmd.c — transformAlterTableStmt (fkconstraints)
			// pg: src/backend/commands/tablecmds.c — ATAddForeignKeyConstraint, addFkRecurseReferencing
			if recursing && con.Type == ConstraintFK {
				continue
			}
			if err := c.addConstraint(schema, rel, con); err != nil {
				c.deferImplicitNotNull = false
				addedCons = append(addedCons, c.consByRel[rel.OID][beforeCons:]...)
				rollbackAddedCol(addedCons)
				return err
			}
		}
		c.deferImplicitNotNull = false
		if addedCol.NotNull {
			isLocal := !recursing
			var inhCount int16
			var conName string
			if recursing {
				inhCount = 1
				if parentName := c.inheritedNotNullConstraintName(rel, addedCol.Name); parentName != "" && c.checkConstraintNameFree(rel.OID, parentName) == nil {
					conName = parentName
				}
			}
			_ = c.ensureNotNullConstraintWithInh(schema, rel, addedCol, conName, isLocal, inhCount)
			c.setNotNullNoInherit(rel, addedCol.AttNum, colDef.NotNullNoInherit)
		}
		if c.addedColumnValues(addedCol) {
			c.noteRowRewrite(rel)
		}
		if c.addedColumnRewrites(rel, addedCol) {
			c.noteHeapRewrite(rel)
		}
		return nil

	case nodes.AT_ColumnDefault:
		if atc.Def != nil {
			rawExpr := atc.Def
			if con, ok := atc.Def.(*nodes.Constraint); ok {
				if con.CookedExpr != "" {
					if err := c.atSetDefault(rel, atc.Name, con.CookedExpr); err != nil {
						return err
					}
					return nil
				}
				if con.RawExpr != nil {
					rawExpr = con.RawExpr
				}
			}
			// Analyze the default expression and coerce to column type.
			// pg: cookDefault uses COERCE_IMPLICIT_CAST ('i') as display format
			idx, col, err := c.columnDefaultTarget(rel, atc.Name)
			if err != nil {
				return err
			}
			analyzed, err := c.AnalyzeColumnDefaultExpr(rawExpr, rel)
			if err != nil {
				if c.unknownOnSnapshot(err) {
					read, err := c.writtenReads(rawExpr, func(n nodes.Node) (AnalyzedExpr, error) {
						return c.AnalyzeColumnDefaultExpr(n, rel)
					})
					if err != nil {
						return err
					}
					c.clearColumnDefaultDeps(rel, col)
					c.recordWrittenColumnDeps(rel, col.AttNum, read)
					col.DefaultAnalyzed = nil
					return c.atSetDefault(rel, atc.Name, c.writtenText(rawExpr))
				}
				return err
			}
			if analyzed != nil {
				coerced, cerr := c.coerceToTargetTypeWithFormat(analyzed, analyzed.exprType(), col.TypeOID, 'a', 'i')
				if cerr != nil {
					return cerr
				}
				if coerced != nil {
					analyzed = coerced
				}
				if err := c.checkExprReferences(analyzed); err != nil {
					return err
				}
				c.clearColumnDefaultDeps(rel, col)
				col.DefaultAnalyzed = analyzed
				c.recordDependencyOnSingleRelExprForObject('r', rel.OID, int32(col.AttNum), analyzed, rel.OID,
					DepNormal, DepNormal)
				rte := c.buildRelationRTE(rel)
				col.HasDefault = true
				col.Default = c.DeparseExpr(analyzed, []*RangeTableEntry{rte}, false)
				rel.Columns[idx] = col
			}
			return nil
		}
		return c.atDropDefault(rel, atc.Name)

	case nodes.AT_DropNotNull:
		if c.release.notNullConstraints && !recursing {
			if notNull, err := c.dropNotNullTopChecks(rel, atc.Name); err != nil || !notNull {
				return err
			}
			return c.dropNotNullConstraintTree(rel, atc.Name, recurse, false)
		}
		return c.atDropNotNull(rel, atc.Name)

	case nodes.AT_SetNotNull:
		if c.release.notNullConstraints && !recursing {
			return c.setNotNullTree(rel, atc.Name, recurse, false)
		}
		if !recurse && !recursing && rel.RelKind == 'p' {
			// ONLY on a partitioned table checks that every partition's
			// column is NOT NULL already, unless the table's is.
			// pg: src/backend/commands/tablecmds.c (REL_17_12) — ATPrepSetNotNull, ATExecCheckNotNull
			if idx, ok := rel.colByName[atc.Name]; ok && !rel.Columns[idx].NotNull {
				for _, inh := range c.findAllInheritors(rel) {
					ci, ok := inh.rel.colByName[atc.Name]
					if !ok {
						return &Error{Code: CodeUndefinedColumn,
							Message: fmt.Sprintf("column %q of relation %q does not exist", atc.Name, inh.rel.Name)}
					}
					if !inh.rel.Columns[ci].NotNull {
						return &Error{Code: CodeInvalidTableDefinition, Message: "constraint must be added to child tables too"}
					}
				}
			}
		}
		return c.atSetNotNull(rel, atc.Name)

	case nodes.AT_DropColumn:
		hadIdx, had := rel.colByName[atc.Name]
		hadNotNull := had && rel.Columns[hadIdx].NotNull && !c.isNotNullNoInherit(rel, rel.Columns[hadIdx].AttNum)
		if had && !recursing {
			if recurse {
				// The drop reaches the children after this relation: refuse
				// it here if a child's part would fail, so a failed statement
				// changes nothing.
				if err := c.checkChildColumnDrops(rel, atc.Name, cascade); err != nil {
					return err
				}
			} else if rel.RelKind == 'p' && len(c.findChildRelations(rel.OID)) > 0 {
				// pg: src/backend/commands/tablecmds.c — ATExecDropColumn
				return &Error{
					Code:    CodeInvalidTableDefinition,
					Message: "cannot drop column from only the partitioned table when partitions exist",
				}
			}
		}
		if err := c.atDropColumn(schema, rel, atc.Name, cascade, atc.Missing_ok, recursing); err != nil {
			return err
		}
		if had && !recurse && !recursing {
			// ALTER TABLE ONLY: the children keep the column as their own.
			// pg: src/backend/commands/tablecmds.c — ATExecDropColumn
			for _, childOID := range c.findChildRelations(rel.OID) {
				child := c.relationByOID[childOID]
				if child == nil {
					continue
				}
				if idx, ok := child.colByName[atc.Name]; ok && child.Columns[idx].InhCount > 0 {
					child.Columns[idx].InhCount--
					child.Columns[idx].IsLocal = true
					if hadNotNull && c.release.notNullConstraints {
						c.decrementNotNullInheritance(child, child.Columns[idx].AttNum)
					}
				}
			}
		}
		return nil

	case nodes.AT_AddConstraint:
		con, ok := atc.Def.(*nodes.Constraint)
		if !ok {
			return fmt.Errorf("AT_AddConstraint: expected Constraint")
		}
		if con.Contype == nodes.CONSTR_NOTNULL {
			// The table's not-null constraint passes itself on to the
			// children.
			if recursing {
				return nil
			}
			return c.atAddNotNullConstraint(rel, con, recurse, false)
		}
		if con.Contype == nodes.CONSTR_FOREIGN && rel.RelKind == 'p' && !recursing {
			// pg: src/backend/commands/tablecmds.c:10750 (REL_18_7) — ATAddForeignKeyConstraint
			if con.Conname != "" {
				if err := c.checkExplicitConstraintNameFree(rel.OID, con.Conname); err != nil {
					return err
				}
			}
			// A system catalog is found too, and refused after these checks.
			if con.Pktable != nil && !c.protectedSystemCatalog(con.Pktable.Schemaname, con.Pktable.Relname) {
				if _, _, err := c.findRelation(con.Pktable.Schemaname, con.Pktable.Relname); err != nil {
					return err
				}
			}
			if !recurse {
				return &Error{Code: CodeWrongObjectType,
					Message: fmt.Sprintf("cannot use ONLY for foreign key on partitioned table %q referencing relation %q", rel.Name, con.Pktable.Relname)}
			}
			// pg: src/backend/commands/tablecmds.c:10286 (REL_17_12) — ATAddForeignKeyConstraint
			if !c.release.notValidPartitionedForeignKeys && con.SkipValidation && !con.InitiallyValid {
				return &Error{Code: CodeWrongObjectType,
					Message: fmt.Sprintf("cannot add NOT VALID foreign key on partitioned table %q referencing relation %q", rel.Name, con.Pktable.Relname)}
			}
		}
		cdef, valid := convertConstraintNode(con)
		if !valid {
			return nil // Unsupported constraint type; skip.
		}
		if recursing && cdef.Type == ConstraintCheck {
			// pg: src/backend/commands/tablecmds.c — ATAddCheckNNConstraint
			// does not recurse with a NO INHERIT constraint.
			if cdef.NoInherit {
				return nil
			}
			cdef.Inherited = true
		}
		before := len(c.consByRel[rel.OID])
		if err := c.addConstraint(schema, rel, cdef); err != nil {
			return err
		}
		// A CHECK added, not merged, to ONLY a table with children would
		// leave them without it.
		// pg: src/backend/commands/tablecmds.c:10660 (REL_18_7) — ATAddCheckNNConstraint
		if cdef.Type == ConstraintCheck && !recurse && !recursing && !cdef.NoInherit &&
			len(c.consByRel[rel.OID]) > before && len(c.findChildRelations(rel.OID)) > 0 {
			return &Error{Code: CodeInvalidTableDefinition, Message: "constraint must be added to child tables too"}
		}
		return nil

	case nodes.AT_DropConstraint:
		if !recursing {
			// A partition's copy of its parent's key, unique, exclusion or
			// foreign key constraint goes only with the parent's, and a
			// child's copy of its parent's CHECK only by recursion from it.
			// (dropNotNullConstraintTree refuses a not-null constraint.)
			// pg: src/backend/commands/tablecmds.c:14756 (REL_18_7) — dropconstraint_internal
			for _, con := range c.consByRel[rel.OID] {
				if con.Name == atc.Name && con.ConInhCount > 0 && con.Type != ConstraintNotNull {
					return &Error{Code: CodeInvalidTableDefinition,
						Message: fmt.Sprintf("cannot drop inherited constraint %q of relation %q", con.Name, rel.Name)}
				}
			}
			// pg: src/backend/commands/tablecmds.c:13326 (REL_17_12) — ATExecDropConstraint
			if con := c.checkConstraintNamed(rel, atc.Name); con != nil && !recurse && c.release.partitionedDropOnlyRefused &&
				rel.RelKind == 'p' && !con.ConNoInherit && len(c.findChildRelations(rel.OID)) > 0 {
				return errOnlyPartitionedDrop()
			}
		}
		if recursing {
			// A child keeps a CHECK it has of its own or from another parent,
			// with one parent fewer.
			// pg: src/backend/commands/tablecmds.c — ATExecDropConstraint
			con := c.checkConstraintNamed(rel, atc.Name)
			if con == nil {
				return nil
			}
			if con.ConIsLocal || con.ConInhCount > 1 {
				con.ConInhCount--
				return nil
			}
		}
		if !recurse {
			// Children keep a CHECK dropped from ONLY their parent, as their
			// own.
			// pg: src/backend/commands/tablecmds.c — ATExecDropConstraint
			if con := c.checkConstraintNamed(rel, atc.Name); con != nil && !con.ConNoInherit {
				for _, childOID := range c.findChildRelations(rel.OID) {
					if child := c.relationByOID[childOID]; child != nil {
						if childCon := c.checkConstraintNamed(child, atc.Name); childCon != nil && childCon.ConInhCount > 0 {
							childCon.ConInhCount--
							childCon.ConIsLocal = true
						}
					}
				}
			}
		}
		return c.atDropConstraint(schema, rel, atc.Name, cascade, atc.Missing_ok, recurse)

	case nodes.AT_AlterColumnType:
		cd, ok := atc.Def.(*nodes.ColumnDef)
		if !ok {
			return fmt.Errorf("AT_AlterColumnType: expected ColumnDef")
		}
		return c.atAlterColumnType(rel, atc.Name, cd, using)

	case nodes.AT_AddIdentity:
		cd, ok := atc.Def.(*nodes.ColumnDef)
		if !ok {
			return fmt.Errorf("AT_AddIdentity: expected ColumnDef")
		}
		return c.atAddIdentity(schema, rel, relName, atc.Name, cd, identityOptions, recurse, recursing)

	case nodes.AT_DropIdentity:
		return c.atDropIdentity(rel, atc.Name, atc.Missing_ok, recurse, recursing)

	case nodes.AT_SetIdentity:
		return c.atSetIdentity(rel, atc.Name, atc.Def, recurse, recursing)

	case nodes.AT_SetStatistics:
		if atc.Num != 0 {
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: "cannot refer to non-index column by number",
			}
		}
		if err := checkStatisticsTarget(atc.Def); err != nil {
			return err
		}
		idx, exists := rel.colByName[atc.Name]
		if !exists {
			return columnNotFound(rel, atc.Name, refuseAlterSystemColumn)
		}
		// ANALYZE skips a virtual column, so it has no statistics target.
		// pg: src/backend/commands/tablecmds.c:9597 (REL_18_7) — ATExecSetStatistics
		if rel.Columns[idx].Generated == 'v' {
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: fmt.Sprintf("cannot alter statistics on virtual generated column %q", atc.Name),
			}
		}
		return nil

	case nodes.AT_SetStorage:
		idx, exists := rel.colByName[atc.Name]
		if !exists {
			return columnNotFound(rel, atc.Name, refuseAlterSystemColumn)
		}
		col := rel.Columns[idx]
		storageName := ""
		if s, ok := atc.Def.(*nodes.String); ok {
			storageName = s.Str
		}
		stor, err := c.resolveColumnStorage(c.typeByOID[col.TypeOID], storageName)
		if err != nil {
			return err
		}
		col.Storage = stor
		return nil

	case nodes.AT_ChangeOwner:
		if atc.Newowner != nil {
			oldOwner := rel.OwnerName
			owner := c.ownerRoleName(atc.Newowner)
			if err := c.checkRole(owner); err != nil {
				return err
			}
			rel.OwnerName = owner
			rel.OwnerExplicit = true
			c.transferACLs('r', rel.OID, oldOwner, owner)
			if rel.RowTypeOID != 0 {
				if _, ok := c.typeOwners[rel.RowTypeOID]; ok {
					c.typeOwners[rel.RowTypeOID] = owner
				}
				c.transferACLs('T', rel.RowTypeOID, oldOwner, owner)
			}
			if rel.ArrayOID != 0 {
				if _, ok := c.typeOwners[rel.ArrayOID]; ok {
					c.typeOwners[rel.ArrayOID] = owner
				}
				c.transferACLs('T', rel.ArrayOID, oldOwner, owner)
			}
			for _, idx := range c.indexesByRel[rel.OID] {
				idx.OwnerName = rel.OwnerName
			}
			for _, seq := range c.sequenceByOID {
				if seq.OwnerRelOID == rel.OID {
					oldSeqOwner := seq.OwnerName
					seq.OwnerName = rel.OwnerName
					c.transferACLs('s', seq.OID, oldSeqOwner, rel.OwnerName)
				}
			}
		}
		return nil

	case nodes.AT_SetRelOptions, nodes.AT_ReplaceRelOptions:
		opts, _ := atc.Def.(*nodes.List)
		if err := c.validateRelOptionsForCols(opts, rel.RelKind, rel.AccessMethod, rel.RelKind != 'p' && columnsNeedToastTable(rel.Columns)); err != nil {
			return err
		}
		if rel.RelKind == 'v' && opts != nil {
			newCO := rel.CheckOption
			barrier, invoker := rel.SecurityBarrier, rel.SecurityInvoker
			if nodes.AlterTableType(atc.Subtype) == nodes.AT_ReplaceRelOptions {
				newCO = 0
				barrier, invoker = false, false
			}
			barrier, invoker = viewSecurityOptions(opts, barrier, invoker)
			// A view keeps its main namespace's parameters only, and
			// ATExecSetRelOptions reads check_option among those.
			// pg: src/backend/commands/tablecmds.c — ATExecSetRelOptions
			for _, item := range opts.Items {
				de, ok := item.(*nodes.DefElem)
				if !ok || de.Defnamespace != "" || !strings.EqualFold(de.Defname, "check_option") {
					continue
				}
				switch strings.ToLower(defElemString(de)) {
				case "local":
					newCO = 'l'
				case "cascaded":
					newCO = 'c'
				}
			}
			if newCO != 0 {
				if err := c.checkViewAutoUpdatable(rel.AnalyzedQuery, true); err != nil {
					return err
				}
			}
			rel.CheckOption = newCO
			rel.SecurityBarrier, rel.SecurityInvoker = barrier, invoker
		}
		if rel.RelKind == 'r' || rel.RelKind == 'm' {
			rel.Options = setRelOptions(rel.Options, opts, false, columnsNeedToastTable(rel.Columns))
		}
		return nil

	case nodes.AT_ResetRelOptions:
		opts, _ := atc.Def.(*nodes.List)
		if err := c.validateResetRelOptions(opts, rel.RelKind); err != nil {
			return err
		}
		if rel.RelKind == 'v' && opts != nil {
			for _, item := range opts.Items {
				de, ok := item.(*nodes.DefElem)
				if !ok || de.Defnamespace != "" {
					continue
				}
				switch strings.ToLower(de.Defname) {
				case "check_option":
					rel.CheckOption = 0
				case "security_barrier":
					rel.SecurityBarrier = false
				case "security_invoker":
					rel.SecurityInvoker = false
				}
			}
		}
		if rel.RelKind == 'r' || rel.RelKind == 'm' {
			rel.Options = setRelOptions(rel.Options, opts, true, columnsNeedToastTable(rel.Columns))
		}
		return nil

	case nodes.AT_EnableTrig:
		return c.enableDisableTrigger(rel, atc.Name, 0, 'O', false, recurse)

	case nodes.AT_EnableAlwaysTrig:
		return c.enableDisableTrigger(rel, atc.Name, 0, 'A', false, recurse)

	case nodes.AT_EnableReplicaTrig:
		return c.enableDisableTrigger(rel, atc.Name, 0, 'R', false, recurse)

	case nodes.AT_DisableTrig:
		return c.enableDisableTrigger(rel, atc.Name, 0, 'D', false, recurse)

	case nodes.AT_EnableTrigAll:
		return c.enableDisableTrigger(rel, "", 0, 'O', false, recurse)

	case nodes.AT_DisableTrigAll:
		return c.enableDisableTrigger(rel, "", 0, 'D', false, recurse)

	case nodes.AT_EnableTrigUser:
		return c.enableDisableTrigger(rel, "", 0, 'O', true, recurse)

	case nodes.AT_DisableTrigUser:
		return c.enableDisableTrigger(rel, "", 0, 'D', true, recurse)

	case nodes.AT_ValidateConstraint:
		if con := c.constraintNamed(rel, atc.Name); con != nil && con.Type == ConstraintNotNull {
			return c.validateNotNullConstraint(rel, con, recurse)
		}
		return c.atValidateConstraint(rel, atc.Name, recurse, false)

	case nodes.AT_EnableRowSecurity:
		rel.RowSecurity = true
		return nil

	case nodes.AT_DisableRowSecurity:
		rel.RowSecurity = false
		return nil

	case nodes.AT_ForceRowSecurity:
		rel.ForceRowSecurity = true
		return nil

	case nodes.AT_NoForceRowSecurity:
		rel.ForceRowSecurity = false
		return nil

	case nodes.AT_SetOptions, nodes.AT_ResetOptions:
		if _, exists := rel.colByName[atc.Name]; !exists {
			return columnNotFound(rel, atc.Name, refuseAlterSystemColumn)
		}
		opts, _ := atc.Def.(*nodes.List)
		return c.validateAttributeRelOptions(opts, nodes.AlterTableType(atc.Subtype) == nodes.AT_ResetOptions)

	case nodes.AT_GenericOptions:
		if rel.RelKind != 'f' {
			return errWrongObjectType(relName, "a foreign table")
		}
		if opts, ok := atc.Def.(*nodes.List); ok && opts != nil {
			updated, err := c.transformGenericOptions(rel.ForeignOptions, opts)
			if err != nil {
				return err
			}
			rel.ForeignOptions = updated
		}
		return nil

	case nodes.AT_AlterColumnGenericOptions:
		if rel.RelKind != 'f' {
			return errWrongObjectType(relName, "a foreign table")
		}
		idx, exists := rel.colByName[atc.Name]
		if !exists {
			return columnNotFound(rel, atc.Name, refuseAlterSystemColumn)
		}
		if opts, ok := atc.Def.(*nodes.List); ok && opts != nil {
			updated, err := c.transformGenericOptions(rel.Columns[idx].ForeignOptions, opts)
			if err != nil {
				return err
			}
			rel.Columns[idx].ForeignOptions = updated
		}
		return nil

	case nodes.AT_AddIndex:
		return nil // Used internally by pg_dump restores: no-op

	case nodes.AT_AddIndexConstraint:
		// Used by pg_dump to add PK/UNIQUE constraints using an existing index.
		// pg: src/backend/commands/tablecmds.c — ATExecAddIndexConstraint
		idxStmt, ok := atc.Def.(*nodes.IndexStmt)
		if !ok {
			return fmt.Errorf("AT_AddIndexConstraint: expected IndexStmt")
		}
		ctype := ConstraintUnique
		if idxStmt.Primary {
			ctype = ConstraintPK
		}
		var colNames []string
		if idxStmt.IndexParams != nil {
			for _, item := range idxStmt.IndexParams.Items {
				if elem, ok := item.(*nodes.IndexElem); ok && elem.Name != "" {
					colNames = append(colNames, elem.Name)
				}
			}
		}
		def := ConstraintDef{
			Name:    idxStmt.Idxname,
			Type:    ctype,
			Columns: colNames,
		}
		if idxStmt.IndexOid != 0 {
			idx := c.indexes[uint32(idxStmt.IndexOid)]
			if idx == nil {
				return errUndefinedObject("index", fmt.Sprintf("%d", idxStmt.IndexOid))
			}
			def.IndexName = idx.Name
		}
		return c.addConstraint(schema, rel, def)

	case nodes.AT_AddInherit:
		rv, ok := atc.Def.(*nodes.RangeVar)
		if !ok {
			return fmt.Errorf("AT_AddInherit: expected RangeVar")
		}
		return c.atAddInherit(rel, rv)

	case nodes.AT_DropInherit:
		rv, ok := atc.Def.(*nodes.RangeVar)
		if !ok {
			return fmt.Errorf("AT_DropInherit: expected RangeVar")
		}
		return c.atDropInherit(rel, rv)

	case nodes.AT_AlterConstraint:
		// pg: src/backend/commands/tablecmds.c — ATExecAlterConstraint
		switch def := atc.Def.(type) {
		case *nodes.ATAlterConstraint:
			return c.atAlterConstraintCmd(rel, def, recurse)
		case *nodes.Constraint:
			return c.atAlterConstraint(rel, def)
		}
		return c.atAlterConstraintByName(rel, atc.Name)

	case nodes.AT_SetExpression:
		return c.atSetExpression(rel, atc.Name, atc.Def)

	case nodes.AT_DropExpression:
		return c.atDropExpression(rel, atc.Name, atc.Missing_ok)

	case nodes.AT_SetTableSpace:
		if rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'm' {
			return errWrongObjectType(relName, "a table, materialized view, or index")
		}
		if err := c.checkRelationTablespace(atc.Name); err != nil {
			return err
		}
		rel.Tablespace = normalizeTablespace(atc.Name)
		return nil

	case nodes.AT_SetAccessMethod:
		if rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'm' {
			return errWrongObjectType(relName, "a table or materialized view")
		}
		targetAM := atc.Name
		if targetAM == "" && rel.RelKind != 'p' {
			targetAM = c.defaultTableAccessMethod
		}
		if err := c.checkTableAccessMethod(targetAM); err != nil {
			return err
		}
		if rel.RelKind != 'p' && tableAccessMethodName(rel.RelKind, rel.AccessMethod) != tableAccessMethodName(rel.RelKind, targetAM) {
			c.noteHeapRewrite(rel)
		}
		if rel.AccessMethod != "" {
			if oldAM := c.accessMethodByName[rel.AccessMethod]; oldAM != nil {
				c.removeDep('r', rel.OID, 'm', oldAM.OID)
			}
		}
		rel.AccessMethod = targetAM
		if targetAM != "" {
			if newAM := c.accessMethodByName[targetAM]; newAM != nil {
				c.recordDependency('r', rel.OID, 0, 'm', newAM.OID, 0, DepNormal)
			}
		}
		return nil

	case nodes.AT_DropOids:
		// No table has OIDs; ATPrepCmd checked the relation's kind.
		return nil

	case nodes.AT_SetLogged:
		if rel.RelKind == 'p' {
			return nil
		}
		if rel.Persistence != 'p' && c.release.rewriteChecksRowTypeUses {
			c.noteRowRewrite(rel)
		}
		if rel.Persistence != 'p' {
			c.noteHeapRewrite(rel)
		}
		rel.Persistence = 'p'
		// From 15 the table's sequences change with it; before, a
		// sequence is always permanent.
		// pg: src/backend/commands/tablecmds.c:5700 (REL_15_20) — ATRewriteTables (SequenceChangePersistence)
		if c.release.unloggedSequences {
			for _, seq := range c.sequenceByOID {
				if seq != nil && seq.OwnerRelOID == rel.OID {
					seq.Persistence = 'p'
				}
			}
		}
		return nil

	case nodes.AT_SetUnLogged:
		if rel.RelKind == 'p' {
			return nil
		}
		if rel.Persistence != 'u' && c.release.rewriteChecksRowTypeUses {
			c.noteRowRewrite(rel)
		}
		if rel.Persistence != 'u' {
			c.noteHeapRewrite(rel)
		}
		rel.Persistence = 'u'
		// From 15 the table's sequences change with it; before, a
		// sequence is always permanent.
		// pg: src/backend/commands/tablecmds.c:5700 (REL_15_20) — ATRewriteTables (SequenceChangePersistence)
		if c.release.unloggedSequences {
			for _, seq := range c.sequenceByOID {
				if seq != nil && seq.OwnerRelOID == rel.OID {
					seq.Persistence = 'u'
				}
			}
		}
		return nil

	case nodes.AT_ClusterOn:
		return c.atClusterOn(rel, atc.Name)

	case nodes.AT_DropCluster:
		return c.atDropCluster(rel)

	case nodes.AT_ReplicaIdentity:
		return c.atReplicaIdentity(rel, atc)

	case nodes.AT_SetCompression:
		compName := "default"
		if s, ok := atc.Def.(*nodes.String); ok && s.Str != "" {
			compName = s.Str
		}
		return c.atSetCompression(rel, atc.Name, compName)

	case nodes.AT_AddOf:
		return c.atAddOf(rel, atc)

	case nodes.AT_DropOf:
		return c.atDropOf(rel)

	case nodes.AT_EnableRule, nodes.AT_DisableRule, nodes.AT_EnableAlwaysRule, nodes.AT_EnableReplicaRule:
		if rel.RelKind != 'r' && rel.RelKind != 'p' {
			return errWrongObjectType(relName, "a table")
		}
		if rel.Rules != nil {
			if rule := rel.Rules[atc.Name]; rule != nil {
				switch nodes.AlterTableType(atc.Subtype) {
				case nodes.AT_DisableRule:
					rule.Mode = 'D'
				case nodes.AT_EnableAlwaysRule:
					rule.Mode = 'A'
				case nodes.AT_EnableReplicaRule:
					rule.Mode = 'R'
				default:
					rule.Mode = 'O'
				}
				return nil
			}
		}
		if c.snapshot {
			return nil
		}
		return &Error{
			Code:    CodeUndefinedObject,
			Message: fmt.Sprintf("rule %q for relation %q does not exist", atc.Name, rel.Name),
		}

	case nodes.AT_AttachPartition:
		pc, ok := atc.Def.(*nodes.PartitionCmd)
		if !ok {
			return fmt.Errorf("AT_AttachPartition: expected PartitionCmd")
		}
		return c.atExecAttachPartition(schema, rel, pc)

	case nodes.AT_DetachPartition:
		pc, ok := atc.Def.(*nodes.PartitionCmd)
		if !ok {
			return fmt.Errorf("AT_DetachPartition: expected PartitionCmd")
		}
		return c.atExecDetachPartition(rel, pc)

	case nodes.AT_DetachPartitionFinalize:
		pc, ok := atc.Def.(*nodes.PartitionCmd)
		if !ok {
			return fmt.Errorf("AT_DetachPartitionFinalize: expected PartitionCmd")
		}
		return c.atExecDetachPartitionFinalize(rel, pc)

	default:
		return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("unsupported ALTER TABLE subcommand %d", atc.Subtype)}
	}
}

// ExecRenameStmt handles RENAME operations from a pgparser AST.
//
// pg: src/backend/commands/alter.c — ExecRenameStmt
func (c *Catalog) ExecRenameStmt(stmt *nodes.RenameStmt) error {
	// A relation's own rename, and the rename of a column, constraint,
	// trigger, rule or policy of one, refuse a system catalog.
	//
	// pg: src/backend/commands/tablecmds.c — RangeVarCallbackForAlterRelation, renameatt_check
	// pg: src/backend/commands/trigger.c — RangeVarCallbackForRenameTrigger
	// pg: src/backend/rewrite/rewriteDefine.c — RangeVarCallbackForRenameRule
	// pg: src/backend/commands/policy.c — RangeVarCallbackForPolicy
	switch stmt.RenameType {
	case nodes.OBJECT_TABLE, nodes.OBJECT_VIEW, nodes.OBJECT_MATVIEW, nodes.OBJECT_FOREIGN_TABLE,
		nodes.OBJECT_INDEX, nodes.OBJECT_SEQUENCE, nodes.OBJECT_COLUMN, nodes.OBJECT_TABCONSTRAINT,
		nodes.OBJECT_TRIGGER, nodes.OBJECT_RULE, nodes.OBJECT_POLICY:
		if stmt.Relation != nil && c.protectedSystemCatalog(stmt.Relation.Schemaname, stmt.Relation.Relname) {
			return errSystemCatalog(stmt.Relation.Relname)
		}
	}
	// Non-relation object types are handled first (don't need Relation lookup).
	switch stmt.RenameType {
	case nodes.OBJECT_SCHEMA:
		return c.renameSchema(stmt)
	case nodes.OBJECT_TYPE, nodes.OBJECT_DOMAIN:
		return c.renameType(stmt)
	case nodes.OBJECT_TABLESPACE:
		return c.RenameTablespace(stmt)
	case nodes.OBJECT_ROLE:
		return c.RenameRole(stmt)
	case nodes.OBJECT_INDEX:
		return c.renameIndex(stmt)
	case nodes.OBJECT_SEQUENCE:
		return c.renameSequence(stmt)
	case nodes.OBJECT_TRIGGER:
		return c.renameTrigger(stmt)
	case nodes.OBJECT_EVENT_TRIGGER:
		return c.renameEventTrigger(stmt)
	case nodes.OBJECT_TABCONSTRAINT:
		return c.renameConstraint(stmt)
	case nodes.OBJECT_FUNCTION, nodes.OBJECT_PROCEDURE, nodes.OBJECT_ROUTINE, nodes.OBJECT_AGGREGATE:
		return c.renameFunction(stmt)
	case nodes.OBJECT_OPCLASS:
		return c.renameOpClass(stmt)
	case nodes.OBJECT_OPFAMILY:
		return c.renameOpFamily(stmt)
	case nodes.OBJECT_POLICY:
		return c.renamePolicy(stmt)
	case nodes.OBJECT_RULE:
		return c.renameRule(stmt)
	case nodes.OBJECT_COLLATION:
		return c.renameCollation(stmt)
	case nodes.OBJECT_FDW:
		return c.renameFdw(stmt)
	case nodes.OBJECT_FOREIGN_SERVER:
		return c.renameForeignServer(stmt)
	case nodes.OBJECT_DOMCONSTRAINT:
		return c.renameDomainConstraint(stmt)
	case nodes.OBJECT_ATTRIBUTE:
		return c.renameAttribute(stmt)
	case nodes.OBJECT_TSCONFIGURATION, nodes.OBJECT_TSDICTIONARY, nodes.OBJECT_TSPARSER, nodes.OBJECT_TSTEMPLATE,
		nodes.OBJECT_CONVERSION:
		return c.renameNsObject(stmt)
	case nodes.OBJECT_STATISTIC_EXT:
		// The catalog keeps no extended statistics; it checks the schema
		// the name gives, and cannot tell whether the new name is free.
		// pg: src/backend/commands/alter.c — ExecRenameStmt, AlterObjectRename_internal
		return c.checkUnkeptObjectSchema(stmt.Object)
	case nodes.OBJECT_LANGUAGE:
		return c.renameLanguage(stmt)
	case nodes.OBJECT_PUBLICATION, nodes.OBJECT_SUBSCRIPTION:
		// The catalog keeps none of these, so it cannot check the rename.
		// pg: src/backend/commands/alter.c — ExecRenameStmt
		return nil
	}

	// Relation-based renames (TABLE, VIEW, MATVIEW, COLUMN).
	var schemaName, relName string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		relName = stmt.Relation.Relname
	}

	schema, rel, err := c.findRelation(schemaName, relName)
	if err != nil {
		// IF EXISTS: PG reports "relation does not exist, skipping" and
		// succeeds, for both relation and column renames, including when
		// the schema itself is missing (RangeVarGetRelidExtended with
		// missing_ok). A name another kind of relation holds is not missing.
		if stmt.MissingOk && missingObject(err) {
			return nil
		}
		var refusal *Error
		if errors.As(err, &refusal) && refusal.Code == CodeWrongObjectType {
			switch stmt.RenameType {
			case nodes.OBJECT_TABLE:
				if idxSchema, idx, idxErr := c.findIndexRelation(schemaName, relName); idxErr == nil && idx != nil {
					return c.renameIndexRelation(idxSchema, idx, stmt.Newname)
				}
				if seq, seqErr := c.findSequence(schemaName, relName); seqErr == nil && seq != nil {
					if _, exists := relationNamespaceKind(seq.Schema, stmt.Newname); exists {
						return errDuplicateTable(stmt.Newname)
					}
					delete(seq.Schema.Sequences, seq.Name)
					seq.Name = stmt.Newname
					seq.Schema.Sequences[stmt.Newname] = seq
					return nil
				}
			case nodes.OBJECT_COLUMN:
				if stmt.RelationType != nodes.OBJECT_FOREIGN_TABLE {
					if _, idx, idxErr := c.findIndexRelation(schemaName, relName); idxErr == nil && idx != nil {
						return c.atRenameIndexColumn(idx, stmt.Subname, stmt.Newname)
					}
				}
			}
		}
		return err
	}

	switch stmt.RenameType {
	case nodes.OBJECT_TABLE:
		if rel.RelKind == 'c' {
			return errWrongObjectType(relName, "a table")
		}
		return c.renameRelation(schema, rel, stmt.Newname)

	case nodes.OBJECT_VIEW:
		if rel.RelKind != 'v' {
			return errWrongObjectType(relName, "a view")
		}
		return c.renameRelation(schema, rel, stmt.Newname)

	case nodes.OBJECT_MATVIEW:
		if rel.RelKind != 'm' {
			return errWrongObjectType(relName, "a materialized view")
		}
		return c.renameRelation(schema, rel, stmt.Newname)

	case nodes.OBJECT_FOREIGN_TABLE:
		if rel.RelKind != 'f' {
			return errWrongObjectType(relName, "a foreign table")
		}
		return c.renameRelation(schema, rel, stmt.Newname)

	case nodes.OBJECT_COLUMN:
		if stmt.RelationType == nodes.OBJECT_FOREIGN_TABLE && rel.RelKind != 'f' {
			return errWrongObjectType(relName, "a foreign table")
		}
		return c.renameColumnTree(rel, stmt.Subname, stmt.Newname, alterTableRecurse(stmt.Relation), stmt.Behavior)

	default:
		return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("unsupported RENAME type %d", stmt.RenameType)}
	}
}

// ensureArrayTypeNameFree implements PostgreSQL's moveArrayTypeName: if nsOID
// already holds an auto-generated array type with arrayName, shift that array
// type to "_" + arrayName recursively; if a non-array type holds arrayName,
// refuse with duplicate type.
func (c *Catalog) ensureArrayTypeNameFree(nsOID uint32, arrayName string) error {
	existing := c.typeByName[typeKey{ns: nsOID, name: arrayName}]
	if existing == nil {
		return nil
	}
	if existing.Category == 'A' && existing.Elem != 0 {
		if elem := c.typeByOID[existing.Elem]; elem != nil && elem.Array == existing.OID {
			if err := c.ensureArrayTypeNameFree(nsOID, "_"+arrayName); err != nil {
				return err
			}
			existing = c.ownType(existing)
			delete(c.typeByName, typeKey{ns: nsOID, name: existing.TypeName})
			existing.TypeName = "_" + arrayName
			c.typeByName[typeKey{ns: nsOID, name: existing.TypeName}] = existing
			return nil
		}
	}
	return errDuplicateObject("type", arrayName)
}

// renameRelation renames a relation (table or view) and updates associated types.
//
// (pgddl helper — generalizes PG's RenameRelationInternal)
func (c *Catalog) renameRelation(schema *Schema, rel *Relation, newName string) error {
	if _, exists := relationNamespaceKind(schema, newName); exists {
		return errDuplicateTable(newName)
	}
	// The row type and its array type follow the relation's name.
	// pg: src/backend/commands/tablecmds.c — RenameRelationInternal
	if rt := c.typeByOID[rel.RowTypeOID]; rt != nil {
		if err := c.renameTypeInternal(rt, newName); err != nil {
			return err
		}
	}

	delete(schema.Relations, rel.Name)
	rel.Name = newName
	schema.Relations[newName] = rel
	return nil
}

// renameSchema renames a schema.
//
// pg: src/backend/commands/alter.c — ExecRenameStmt (OBJECT_SCHEMA case)
func (c *Catalog) renameSchema(stmt *nodes.RenameStmt) error {
	oldName := ""
	if stmt.Object != nil {
		oldName = stringVal(stmt.Object)
	}
	// Fallback: some parser versions put schema name in Subname.
	if oldName == "" {
		oldName = stmt.Subname
	}
	newName := stmt.Newname

	// A snapshot may lack the schema (snapshot_scope.go); the new name is
	// checked all the same, and nothing is kept.
	s := c.schemaByName[oldName]
	if s == nil && !c.snapshotMayHoldSchema(oldName) {
		return errUndefinedSchema(oldName)
	}

	// Prevent renaming built-in schemas.
	if s != nil && (s.OID == PGCatalogNamespace || s.OID == PGToastNamespace) {
		return errInvalidParameterValue("cannot rename schema " + oldName)
	}

	// Reject reserved schema name prefix for the new name.
	// pg: src/backend/commands/schemacmds.c — RenameSchema (pg_ prefix check)
	if strings.HasPrefix(newName, "pg_") {
		return &Error{
			Code:    CodeReservedName,
			Message: "unacceptable schema name \"" + newName + "\"\nDetail: The prefix \"pg_\" is reserved for system schemas.",
		}
	}

	if _, exists := c.schemaByName[newName]; exists {
		return errDuplicateSchema(newName)
	}
	if s == nil {
		return nil
	}

	delete(c.schemaByName, oldName)
	s.Name = newName
	c.schemaByName[newName] = s
	for _, uc := range s.Collations {
		if uc != nil {
			c.syncRenamedUserCollationRefs(uc.OID, newName, uc.Name)
		}
	}
	return nil
}

// renameType renames a user-defined type (enum or domain).
//
// pg: src/backend/commands/alter.c — ExecRenameStmt (OBJECT_TYPE/OBJECT_DOMAIN case)
func (c *Catalog) renameType(stmt *nodes.RenameStmt) error {
	var schemaName, typeName string
	if stmt.Object != nil {
		if list, ok := stmt.Object.(*nodes.List); ok {
			schemaName, typeName = qualifiedName(list)
		} else if tn, ok := stmt.Object.(*nodes.TypeName); ok {
			schemaName, typeName = qualifiedName(tn.Names)
		} else {
			typeName = stringVal(stmt.Object)
		}
	}
	newName := stmt.Newname

	var schema *Schema
	var bt *BuiltinType
	if schemaName != "" {
		var err error
		schema, err = c.resolveTargetSchema(schemaName)
		if err != nil {
			return err
		}
		bt = c.namedType(schema.OID, typeName)
	} else {
		for _, nsOID := range c.searchPathWithCatalog() {
			if found := c.namedType(nsOID, typeName); found != nil {
				bt = found
				schema = c.schemas[nsOID]
				break
			}
		}
	}
	if bt == nil || schema == nil {
		if c.sequenceRowType(schemaName, typeName) != nil {
			return errSequenceRowType(typeName, stmt.RenameType)
		}
		return errUndefinedType(typeName)
	}

	// The type is looked up as one that is not a shell. Any type of any
	// kind may be renamed but a table's row type and an array type, which
	// follow their table and element; a built-in one too, which the
	// catalog renames for itself alone.
	// pg: src/backend/commands/typecmds.c — RenameType
	// pg: src/backend/parser/parse_type.c — typenameTypeId
	if c.refusedShell(bt) {
		return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type \"%s\" is only a shell", writtenName(schemaName, typeName))}
	}
	if stmt.RenameType == nodes.OBJECT_DOMAIN && bt.Type != 'd' {
		return errWrongObjectType(typeName, "a domain")
	}
	if c.isTableRowType(bt) {
		return c.errTableRowType(bt)
	}
	if c.isImplicitArray(bt) {
		return c.errAlterArrayType(bt)
	}

	// A composite type's relation is renamed with it.
	if bt.Type == 'c' {
		rel := c.relationByOID[bt.RelID]
		return c.renameRelation(rel.Schema, rel, newName)
	}

	if err := c.renameTypeInternal(bt, newName); err != nil {
		return err
	}

	if bt.Type == 'r' {
		if rt := c.rangeTypes[bt.OID]; rt != nil {
			rt.Name = newName
		}
	}

	return nil
}

// renameIndex renames an index.
//
// pg: src/backend/commands/alter.c — ExecRenameStmt (OBJECT_INDEX case)
func (c *Catalog) renameIndex(stmt *nodes.RenameStmt) error {
	var schemaName, idxName string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		idxName = stmt.Relation.Relname
	}
	newName := stmt.Newname

	schema, idx, err := c.findIndexRelation(schemaName, idxName)
	if err != nil {
		// ALTER INDEX renames any other relation but a composite type, as
		// ALTER TABLE does: RENAME is the one ALTER INDEX that does not
		// insist on an index.
		// pg: src/backend/commands/tablecmds.c — RangeVarCallbackForAlterRelation
		if !missingObject(err) {
			asTable := *stmt
			asTable.RenameType = nodes.OBJECT_TABLE
			return c.ExecRenameStmt(&asTable)
		}
		if stmt.MissingOk {
			return nil
		}
		return err
	}
	return c.renameIndexRelation(schema, idx, newName)
}

// renameIndexRelation renames an index and the PRIMARY KEY, UNIQUE or
// EXCLUDE constraint it backs, if any. PostgreSQL refuses a name any
// relation of the schema holds, then one another constraint of the table
// holds; both are checked before either object changes.
//
// pg: src/backend/commands/tablecmds.c — RenameRelationInternal (renames the
// index's constraint through RenameConstraintById)
func (c *Catalog) renameIndexRelation(schema *Schema, idx *Index, newName string) error {
	_, isRel := schema.Relations[newName]
	_, isIdx := schema.Indexes[newName]
	_, isSeq := schema.Sequences[newName]
	if isRel || isIdx || isSeq {
		return errDuplicateTable(newName)
	}
	con := c.constraints[idx.ConstraintOID]
	if con != nil {
		if err := c.checkExplicitConstraintNameFree(con.RelOID, newName); err != nil {
			return err
		}
	}

	delete(schema.Indexes, idx.Name)
	idx.Name = newName
	schema.Indexes[newName] = idx
	if con != nil {
		c.nameConstraint(con, newName)
	}
	return nil
}

// checkConstraintNameFree refuses newName when a constraint of the relation
// relOID already holds it.
//
// pg: src/backend/catalog/pg_constraint.c — RenameConstraintById
func (c *Catalog) checkConstraintNameFree(relOID uint32, newName string) error {
	for _, con := range c.consByRel[relOID] {
		if con.Name == newName {
			relName := ""
			if rel := c.relationByOID[relOID]; rel != nil {
				relName = rel.Name
			}
			return &Error{
				Code:    CodeDuplicateObject,
				Message: fmt.Sprintf("constraint %q for relation %q already exists", newName, relName),
			}
		}
	}
	return nil
}

// renameSequence renames a sequence.
//
// pg: src/backend/commands/alter.c — ExecRenameStmt (OBJECT_SEQUENCE case)
func (c *Catalog) renameSequence(stmt *nodes.RenameStmt) error {
	var schemaName, seqName string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		seqName = stmt.Relation.Relname
	}
	newName := stmt.Newname

	seq, err := c.findSequence(schemaName, seqName)
	if err != nil {
		if stmt.MissingOk && missingObject(err) {
			return nil
		}
		return err
	}

	// Check for duplicate name in the relation namespace.
	if _, exists := relationNamespaceKind(seq.Schema, newName); exists {
		return errDuplicateTable(newName)
	}
	// Before 14 the sequence's row type takes the name too: a type of it
	// refuses it, but for an array type its element made, which moves out
	// of the way.
	// pg: src/backend/catalog/pg_type.c (REL_13_23) — RenameTypeInternal
	if c.release.sequenceRowTypes {
		if old := c.typeByName[typeKey{ns: seq.Schema.OID, name: newName}]; old != nil {
			moved := false
			if old.IsDefined {
				var err error
				if moved, err = c.moveArrayTypeName(old, newName, seq.Schema.OID); err != nil {
					return err
				}
			}
			if !moved {
				return errDuplicateObject("type", newName)
			}
		}
	}

	delete(seq.Schema.Sequences, seqName)
	seq.Name = newName
	seq.Schema.Sequences[newName] = seq
	return nil
}

// renameTrigger renames a trigger on a relation.
//
// pg: src/backend/commands/trigger.c — renametrig
func (c *Catalog) renameTrigger(stmt *nodes.RenameStmt) error {
	var schemaName, relName string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		relName = stmt.Relation.Relname
	}

	_, rel, err := c.findRelation(schemaName, relName)
	if err != nil {
		if stmt.MissingOk && missingObject(err) {
			return nil
		}
		return err
	}
	if rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'v' && rel.RelKind != 'f' {
		return errWrongObjectType(relName, "a table or view")
	}

	oldName := stmt.Subname
	newName := stmt.Newname
	errExists := &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("trigger %q for relation %q already exists", newName, rel.Name)}

	var found, taken *Trigger
	for _, trig := range c.triggersByRel[rel.OID] {
		if trig.Name == oldName {
			found = trig
		}
		if trig.Name == newName {
			taken = trig
		}
	}
	// Before 15, the new name is looked for first, the trigger's own
	// included, and the one trigger is renamed, a partition's clone of its
	// parent's too.
	// pg: src/backend/commands/trigger.c:1467 (REL_14_25) — renametrig
	if !c.release.renameTriggerRecurses {
		if taken != nil {
			return errExists
		}
		if found == nil {
			return errUndefinedTrigger(oldName, relName)
		}
		found.Name = newName
		return nil
	}
	if found == nil {
		return errUndefinedTrigger(oldName, relName)
	}
	// pg: src/backend/commands/trigger.c:1580 (REL_15_20) — renametrig
	if found.ParentTriggerOID != 0 {
		code := CodeInternalError
		if c.release.triggerCloneRenameNotSupported {
			code = CodeFeatureNotSupported
		}
		return &Error{Code: code, Message: fmt.Sprintf("cannot rename trigger %q on table %q", oldName, rel.Name)}
	}
	if newName == oldName {
		return nil
	}
	if taken != nil {
		return errExists
	}
	if rel.RelKind == 'p' && found.ForEachRow && !found.IsConstraint {
		if err := c.checkPartitionTriggerName(rel, newName, false); err != nil {
			return err
		}
	}

	c.renameTriggerRecursive(found, newName)
	return nil
}

func (c *Catalog) renameTriggerRecursive(trig *Trigger, newName string) {
	trig.Name = newName
	for _, child := range c.triggers {
		if child.ParentTriggerOID == trig.OID {
			c.renameTriggerRecursive(child, newName)
		}
	}
}

// renameConstraint renames a constraint on a relation.
//
// pg: src/backend/commands/tablecmds.c — RenameConstraint
func (c *Catalog) renameConstraint(stmt *nodes.RenameStmt) error {
	var schemaName, relName string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		relName = stmt.Relation.Relname
	}

	_, rel, err := c.findRelation(schemaName, relName)
	if err != nil {
		if stmt.MissingOk && missingObject(err) {
			return nil
		}
		var refusal *Error
		if errors.As(err, &refusal) && refusal.Code == CodeWrongObjectType {
			if _, idx, idxErr := c.findIndexRelation(schemaName, relName); idxErr == nil && idx != nil {
				return &Error{
					Code:    CodeUndefinedObject,
					Message: fmt.Sprintf("constraint %q of relation %q does not exist", stmt.Subname, relName),
				}
			}
		}
		return err
	}

	// renameatt_check refuses a typed table before the constraint is
	// looked up.
	// pg: src/backend/commands/tablecmds.c — rename_constraint_internal (renameatt_check)
	if rel.OfTypeOID != 0 {
		return &Error{Code: CodeWrongObjectType, Message: "cannot rename column of typed table"}
	}

	oldName := stmt.Subname
	newName := stmt.Newname

	target := c.relationConstraintNamed(rel.OID, oldName)
	if target == nil {
		return &Error{
			Code:    CodeUndefinedObject,
			Message: fmt.Sprintf("constraint %q of relation %q does not exist", oldName, relName),
		}
	}

	// pg: src/backend/commands/tablecmds.c — rename_constraint_internal
	// renames a PRIMARY KEY, UNIQUE or EXCLUDE constraint through its index,
	// which renames both.
	if target.Type == ConstraintPK || target.Type == ConstraintUnique || target.Type == ConstraintExclude {
		if idx := c.indexes[target.IndexOID]; idx != nil {
			return c.renameIndexRelation(idx.Schema, idx, newName)
		}
	}

	// An inheritable CHECK constraint, or from 18 NOT NULL constraint, is
	// renamed in every descendant too, each holding it from as many parents
	// as it has in the tree, and the descendants first. Without recursion
	// (ONLY) a table with children refuses it, and a table that inherits it
	// refuses it either way.
	// pg: src/backend/commands/tablecmds.c — rename_constraint_internal
	toRename := []*Constraint{target}
	if (target.Type == ConstraintCheck || target.Type == ConstraintNotNull) && !target.ConNoInherit {
		recurse := stmt.Relation == nil || stmt.Relation.Inh
		if recurse && target.Type == ConstraintCheck {
			for _, inh := range c.findAllInheritors(rel) {
				childCon := c.relationConstraintNamed(inh.rel.OID, oldName)
				if childCon == nil {
					return &Error{
						Code:    CodeUndefinedObject,
						Message: fmt.Sprintf("constraint %q of relation %q does not exist", oldName, inh.rel.Name),
					}
				}
				if int(childCon.ConInhCount) > inh.numParents {
					return &Error{Code: CodeInvalidTableDefinition, Message: fmt.Sprintf("cannot rename inherited constraint %q", oldName)}
				}
				if err := c.checkExplicitConstraintNameFree(inh.rel.OID, newName); err != nil {
					return err
				}
				toRename = append(toRename, childCon)
			}
		} else if recurse {
			// Inheritable NOT NULL constraints recurse to the children that
			// carry the name; a snapshot guesses the names of the others.
			visited := make(map[uint32]bool)
			var collect func(parentRel *Relation) error
			collect = func(parentRel *Relation) error {
				for _, childOID := range c.findChildRelations(parentRel.OID) {
					if visited[childOID] {
						continue
					}
					visited[childOID] = true
					child := c.relationByOID[childOID]
					if child == nil {
						continue
					}
					var childCon *Constraint
					for _, con := range c.consByRel[child.OID] {
						if con.Type == ConstraintNotNull && con.Name == oldName {
							childCon = con
							break
						}
					}
					if childCon == nil {
						continue
					}
					if err := c.checkExplicitConstraintNameFree(child.OID, newName); err != nil {
						return err
					}
					toRename = append(toRename, childCon)
					if err := collect(child); err != nil {
						return err
					}
				}
				return nil
			}
			if err := collect(rel); err != nil {
				return err
			}
		} else if len(c.findChildRelations(rel.OID)) > 0 {
			return &Error{Code: CodeInvalidTableDefinition,
				Message: fmt.Sprintf("inherited constraint %q must be renamed in child tables too", oldName)}
		}
		if target.ConInhCount > 0 {
			return &Error{Code: CodeInvalidTableDefinition, Message: fmt.Sprintf("cannot rename inherited constraint %q", oldName)}
		}
	}

	if err := c.checkExplicitConstraintNameFree(rel.OID, newName); err != nil {
		return err
	}
	for _, con := range toRename {
		c.nameConstraint(con, newName)
		con.nameGuessed, con.nameChosen = false, false
	}
	return nil
}

// relationConstraintNamed returns the constraint of the relation named
// name, or nil.
//
// pg: src/backend/catalog/pg_constraint.c — get_relation_constraint_oid
func (c *Catalog) relationConstraintNamed(relOID uint32, name string) *Constraint {
	for _, con := range c.consByRel[relOID] {
		if con.Name == name {
			return con
		}
	}
	return nil
}

// renameFunction renames a routine (function, procedure, routine, or aggregate).
//
// pg: src/backend/commands/alter.c — ExecRenameStmt, AlterObjectRename_internal
func (c *Catalog) renameFunction(stmt *nodes.RenameStmt) error {
	newName := stmt.Newname
	if owa, ok := stmt.Object.(*nodes.ObjectWithArgs); ok {
		schema, bp, up, err := c.resolveRoutineTarget(stmt.RenameType, owa)
		if err != nil {
			if c.snapshotLacksAggregate(stmt.RenameType, owa, err) {
				schemaName, _ := qualifiedName(owa.Objname)
				return c.checkLackedRoutineFree(owa, newName, c.schemaByName[schemaName])
			}
			return err
		}
		if err := c.isThereFunctionInNamespace(newName, bp.ArgTypes, schema); err != nil {
			return err
		}
		if up == nil {
			// A built-in routine is shared by every catalog; what changes
			// on one is not kept.
			return nil
		}
		oldName := up.Name
		list := c.procByName[oldName]
		for i, p := range list {
			if p.OID == bp.OID {
				c.procByName[oldName] = append(list[:i], list[i+1:]...)
				break
			}
		}
		if len(c.procByName[oldName]) == 0 {
			delete(c.procByName, oldName)
		}
		bp.Name = newName
		up.Name = newName
		c.procByName[newName] = append(c.procByName[newName], bp)
		c.updateFdwRoutineRefs(up.OID, schema.Name, newName, false)
		c.updateSupportRoutineRefs(up.OID, schema.Name, newName, false)
		return nil
	}

	schemaName, funcName := extractObjectName(stmt.Object)
	schema, err := c.resolveTargetSchema(schemaName)
	if err != nil {
		return err
	}

	procs := c.findUserProcsByName(schema, funcName)
	if len(procs) == 0 {
		return &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("function %s does not exist", funcName)}
	}
	if len(procs) > 1 {
		return errAmbiguousFunction(funcName)
	}
	up := procs[0]
	bp := c.procByOID[up.OID]
	for _, other := range c.findUserProcsByName(schema, newName) {
		if bp != nil && slices.Equal(c.procByOID[other.OID].ArgTypes, bp.ArgTypes) {
			return errDuplicateFunction(newName)
		}
	}
	if bp != nil {
		list := c.procByName[funcName]
		for i, p := range list {
			if p.OID == bp.OID {
				c.procByName[funcName] = append(list[:i], list[i+1:]...)
				break
			}
		}
		if len(c.procByName[funcName]) == 0 {
			delete(c.procByName, funcName)
		}
		bp.Name = newName
		c.procByName[newName] = append(c.procByName[newName], bp)
	}
	up.Name = newName
	c.updateFdwRoutineRefs(up.OID, schema.Name, newName, false)
	c.updateSupportRoutineRefs(up.OID, schema.Name, newName, false)
	return nil
}

// renameDomainConstraint renames a constraint on a domain.
//
// pg: src/backend/commands/tablecmds.c — RenameConstraint (domain path)
func (c *Catalog) renameDomainConstraint(stmt *nodes.RenameStmt) error {
	var schemaName, domainName string
	if stmt.Object != nil {
		if list, ok := stmt.Object.(*nodes.List); ok {
			schemaName, domainName = qualifiedName(list)
		} else if tn, ok := stmt.Object.(*nodes.TypeName); ok {
			schemaName, domainName = qualifiedName(tn.Names)
		} else {
			domainName = stringVal(stmt.Object)
		}
	}
	var bt *BuiltinType
	if schemaName != "" {
		schema, err := c.resolveTargetSchema(schemaName)
		if err != nil {
			return err
		}
		bt = c.namedType(schema.OID, domainName)
	} else {
		for _, nsOID := range c.searchPathWithCatalog() {
			if found := c.namedType(nsOID, domainName); found != nil {
				bt = found
				break
			}
		}
	}
	if bt == nil {
		return errUndefinedType(domainName)
	}
	// pg: src/backend/commands/tablecmds.c — RenameConstraint
	// pg: src/backend/parser/parse_type.c — typenameTypeId
	if c.refusedShell(bt) {
		return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type \"%s\" is only a shell", writtenName(schemaName, domainName))}
	}
	if bt.Type != 'd' {
		return errWrongObjectType(domainName, "a domain")
	}
	dt := c.domainTypes[bt.OID]
	if dt == nil {
		return errUndefinedType(domainName)
	}
	oldName := stmt.Subname
	newName := stmt.Newname
	// From 17 a not-null constraint is found and holds its name too.
	// pg: src/backend/catalog/pg_constraint.c — get_domain_constraint_oid
	target, _ := dt.constraintNamed(oldName)
	if target == nil {
		return errUndefinedObject("constraint", oldName)
	}
	c.yieldGuessedDomainName(bt, dt, newName)
	if dc, _ := dt.constraintNamed(newName); dc != nil {
		return errDuplicateObject("constraint", newName)
	}
	// The name the statement gives is the server's.
	target.Name, target.nameGuessed = newName, false
	return nil
}

// renamePolicy renames a policy on a relation.
//
// pg: src/backend/commands/policy.c — rename_policy
func (c *Catalog) renamePolicy(stmt *nodes.RenameStmt) error {
	var schemaName, relName string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		relName = stmt.Relation.Relname
	}

	_, rel, err := c.findRelation(schemaName, relName)
	if err != nil {
		return err
	}
	if rel.RelKind != 'r' && rel.RelKind != 'p' {
		return errWrongObjectType(relName, "a table")
	}

	oldName := stmt.Subname
	newName := stmt.Newname

	var target *Policy
	for _, p := range c.policiesByRel[rel.OID] {
		if p.Name == oldName {
			target = p
			break
		}
	}
	if target == nil {
		// pg: src/backend/commands/policy.c — rename_policy ignores missing_ok.
		return errUndefinedObject("policy", oldName)
	}

	// Check for duplicate.
	for _, p := range c.policiesByRel[rel.OID] {
		if p.Name == newName {
			return errDuplicateObject("policy", newName)
		}
	}

	target.Name = newName
	return nil
}

// renameAttribute renames a composite type (or relation) attribute.
//
// pg: src/backend/commands/tablecmds.c — renameatt
func (c *Catalog) renameAttribute(stmt *nodes.RenameStmt) error {
	var schemaName, relName string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		relName = stmt.Relation.Relname
	}

	_, rel, err := c.findRelation(schemaName, relName)
	if err != nil {
		if stmt.MissingOk && missingObject(err) {
			return nil
		}
		var refusal *Error
		if errors.As(err, &refusal) && refusal.Code == CodeWrongObjectType {
			if _, idx, idxErr := c.findIndexRelation(schemaName, relName); idxErr == nil && idx != nil {
				return c.atRenameIndexColumn(idx, stmt.Subname, stmt.Newname)
			}
		}
		return err
	}

	// A composite type's attribute is renamed in its typed tables too.
	if rel.RelKind == 'c' {
		return c.renameColumnTree(rel, stmt.Subname, stmt.Newname, false, stmt.Behavior)
	}

	// ALTER TYPE ... RENAME ATTRIBUTE does not recurse to children (inh=false):
	// renaming an inherited column on a child/partition or a column on a table
	// with ordinary inheritance children or partitions fails with 42P16.
	if idx, exists := rel.colByName[stmt.Subname]; exists {
		if rel.Columns[idx].InhCount > 0 {
			return &Error{
				Code:    CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot rename inherited column %q", stmt.Subname),
			}
		}
		if rel.RelKind == 'p' || len(c.findChildRelations(rel.OID)) > 0 {
			return &Error{
				Code:    CodeInvalidTableDefinition,
				Message: fmt.Sprintf("inherited column %q must be renamed in child tables too", stmt.Subname),
			}
		}
	}

	return c.atRenameColumn(rel, stmt.Subname, stmt.Newname)
}

// checkColumnNameCollision refuses a column name rel has, as a column or a
// system column.
//
// pg: src/backend/commands/tablecmds.c — check_for_column_name_collision
func checkColumnNameCollision(rel *Relation, name string) error {
	if hasSystemColumn(rel, name) {
		return &Error{Code: CodeDuplicateColumn,
			Message: fmt.Sprintf("column name %q conflicts with a system column name", name)}
	}
	if _, exists := rel.colByName[name]; exists {
		return errColumnAlreadyExists(name, rel.Name)
	}
	return nil
}

func (c *Catalog) atAddColumn(schema *Schema, rel *Relation, relName string, colDef ColumnDef, recursing bool) error {
	// pg: src/backend/commands/tablecmds.c — ATExecAddColumn (MaxHeapAttributeNumber check)
	if len(rel.Columns) >= MaxHeapAttributeNumber {
		return &Error{Code: CodeTooManyColumns, Message: fmt.Sprintf("tables can have at most %d columns", MaxHeapAttributeNumber)}
	}

	if err := checkColumnNameCollision(rel, colDef.Name); err != nil {
		return err
	}

	typeOID, typmod, err := c.ResolveType(colDef.Type)
	if err != nil {
		return err
	}
	if err := c.checkTypeDefined(typeOID); err != nil {
		return err
	}
	typ := c.typeByOID[typeOID]
	var userCollOID uint32
	collSchema := colDef.CollationSchema
	if colDef.CollClause != nil {
		var cerr error
		_, userCollOID, cerr = c.resolveColumnCollation(colDef.CollClause.Collname, typeOID)
		if cerr != nil {
			return cerr
		}
		collSchema = c.resolvedCollationSchema(colDef.CollClause.Collname, colDef.CollationName, userCollOID)
	}
	stor, err := c.resolveColumnStorage(typ, colDef.StorageName)
	if err != nil {
		return err
	}
	comp, err := c.resolveColumnCompression(typ, colDef.Compression)
	if err != nil {
		return err
	}
	// The column may not make the relation's row type a member of itself.
	// pg: src/backend/commands/tablecmds.c:7963 (REL_18_7) — ATExecAddColumn
	if err := c.checkAttributeType(colDef.Name, typeOID, false, []uint32{rel.RowTypeOID}, colDef.Generated == 'v' && !c.installingSnapshot); err != nil {
		return err
	}
	if c.release.notNullConstraints && (colDef.NotNull || colDef.Identity == 'a' || colDef.Identity == 'd') && colDef.NotNullConName != "" {
		if err := c.checkExplicitConstraintNameFree(rel.OID, colDef.NotNullConName); err != nil {
			return err
		}
	}

	var identitySeq *Sequence
	var identityDefault string
	if colDef.Identity == 'a' || colDef.Identity == 'd' {
		if !recursing {
			seq, seqRV, explicitName, err := c.createIdentitySequence(schema, relName, colDef.Name, rel.OwnerName, typeOID, colDef.IdentityOptions, rel.Persistence)
			if err != nil {
				return err
			}
			colDef.IdentitySequence = seqRV
			identitySeq = seq
			identityDefault = identitySequenceDefault(schema, seq.Schema, seq.Name, explicitName)
		}
		colDef.NotNull = true
	}

	col := &Column{
		AttNum:           int16(len(rel.Columns) + 1),
		Name:             colDef.Name,
		TypeOID:          typeOID,
		TypeMod:          typmod,
		NotNull:          colDef.NotNull,
		Len:              typ.Len,
		ByVal:            typ.ByVal,
		Align:            typ.Align,
		Storage:          stor,
		Compression:      comp,
		Collation:        c.effectiveColumnCollation(typeOID, colDef.CollationName, userCollOID),
		CollationSchema:  collSchema,
		CollationName:    colDef.CollationName,
		UserCollationOID: userCollOID,
		ForeignOptions:   slices.Clone(colDef.ForeignOptions),
		IsLocal:          !recursing,
		Ndims:            colDef.Ndims,
	}
	if recursing {
		col.InhCount = 1
	}
	if colDef.Default != "" || colDef.RawDefault != nil {
		col.HasDefault = true
		col.Default = colDef.Default
	}
	if colDef.Generated != 0 {
		col.Generated = colDef.Generated
		col.HasDefault = true
		col.Default = colDef.GenerationExpr
	}
	if colDef.Identity == 'a' || colDef.Identity == 'd' {
		col.Identity = colDef.Identity
		if !recursing {
			col.HasDefault = true
			col.Default = identityDefault
		}
	}

	rel.Columns = append(rel.Columns, col)
	rel.colByName[col.Name] = len(rel.Columns) - 1
	if userCollOID != 0 {
		c.recordDependency('r', rel.OID, int32(col.AttNum), 'L', userCollOID, 0, DepNormal)
	}
	if identitySeq != nil {
		c.linkIdentitySequence(identitySeq, rel, col.AttNum)
	}
	// Register explicitly named NOT NULL constraints immediately so inline
	// constraints see the reserved name; unnamed/implicit NOT NULL constraints
	// are registered in execAlterTableCmd after inlineCons have reserved theirs.
	if col.NotNull && !recursing && colDef.NotNullConName != "" {
		if err := c.ensureNotNullConstraintWithInh(schema, rel, col, colDef.NotNullConName, true, 0); err != nil {
			return err
		}
		c.setNotNullNoInherit(rel, col.AttNum, colDef.NotNullNoInherit)
	}
	return nil
}

// atDropColumn drops a column from a relation. recursing is set when the
// drop reaches an inheritance child or partition from its parent.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropColumn
// columnDropNeedsCascade reports whether dropping column attNum of rel
// needs CASCADE: something depends normally on it, or on a generated column
// of rel that an automatic entry takes along with it (before 15), which
// reportDependentObjects reports before anything is dropped.
//
// pg: src/backend/catalog/dependency.c — findDependentObjects, reportDependentObjects
func (c *Catalog) columnDropNeedsCascade(rel *Relation, attNum int16, seen map[int16]bool) bool {
	seen[attNum] = true
	deps := c.relationDependents(rel.OID, attNum)
	if hasNormalDependent(deps) {
		return true
	}
	for _, d := range deps {
		if d.ObjType == 'r' && d.ObjOID == rel.OID && d.ObjSubID > 0 && !seen[int16(d.ObjSubID)] &&
			c.columnDropNeedsCascade(rel, int16(d.ObjSubID), seen) {
			return true
		}
	}
	return false
}

func (c *Catalog) atDropColumn(schema *Schema, rel *Relation, colName string, cascade, ifExists, recursing bool) error {
	return c.atDropColumnWithParentNotNull(schema, rel, colName, cascade, ifExists, recursing, false)
}

func (c *Catalog) atDropColumnWithParentNotNull(schema *Schema, rel *Relation, colName string, cascade, ifExists, recursing, parentNotNull bool) error {
	idx, exists := rel.colByName[colName]
	if !exists {
		// The lookup finds a system column, IF EXISTS or not.
		// pg: src/backend/commands/tablecmds.c — ATExecDropColumn
		if hasSystemColumn(rel, colName) {
			return refuseDropSystemColumn.error(colName)
		}
		if ifExists {
			return nil
		}
		return errUndefinedColumn(colName)
	}

	// Don't drop inherited columns, unless recursing. A child column that
	// another parent or a local definition also provides survives the
	// parent's drop with one fewer parent.
	col := rel.Columns[idx]
	if recursing && (col.InhCount > 1 || col.InhCount == 1 && col.IsLocal) {
		col.InhCount--
		if parentNotNull && c.release.notNullConstraints {
			if err := c.dropNotNullConstraintTree(rel, colName, true, true); err != nil {
				return err
			}
		}
		return nil
	}
	if !recursing && col.InhCount > 0 {
		return &Error{
			Code:    CodeInvalidTableDefinition,
			Message: fmt.Sprintf("cannot drop inherited column %q", colName),
		}
	}

	// Cannot drop a column named in partition key.
	// pg: src/backend/commands/tablecmds.c — ATExecDropColumn (partition key check)
	if err := checkNotPartitionKey(rel, col); err != nil {
		return err
	}

	// Drop the objects that depend on this column. Those linked only by
	// NORMAL entries (views, generated columns, foreign keys referencing the
	// column, triggers naming it) need CASCADE; those with an AUTO entry
	// (its indexes, constraints and owned sequences) go with it regardless.
	//
	// pg: src/backend/commands/tablecmds.c — ATExecDropColumn (performDeletion
	// of the column); src/backend/catalog/dependency.c — reportDependentObjects
	deps := c.relationDependents(rel.OID, col.AttNum)
	if !cascade && c.columnDropNeedsCascade(rel, col.AttNum, map[int16]bool{}) {
		return errDependentObjects("column", colName)
	}
	// The column's default goes first, so the sequence it draws on (a
	// serial's, dropped next) no longer has it as a dependent.
	c.clearColumnDefaultDeps(rel, col)
	var depCols []string
	for _, d := range deps {
		if d.ObjType == 'r' && d.ObjOID == rel.OID {
			// A generated column of this table reads the column.
			if d.ObjSubID >= 1 && int(d.ObjSubID) <= len(rel.Columns) {
				depCols = append(depCols, rel.Columns[d.ObjSubID-1].Name)
			}
			continue
		}
		if d.ObjType == 'r' && d.ObjSubID != 0 {
			continue
		}
		c.dropDependentObject(d.ObjType, d.ObjOID)
	}
	// Drop dependent columns by name: each drop renumbers the columns after it.
	// One an automatic entry takes along (a generated column before 15)
	// is refused, as the column is, for what depends on it normally.
	for _, name := range depCols {
		if err := c.atDropColumn(schema, rel, name, cascade, true, recursing); err != nil {
			return err
		}
	}
	idx = rel.colByName[colName]
	col = rel.Columns[idx]
	colWasNotNull := col.NotNull && !c.isNotNullNoInherit(rel, col.AttNum)

	// Drop indexes and constraints that reference this column. Their
	// dependency entries normally cover them; this also catches those that
	// record none on the column (constraints cloned to a partition).
	//
	// pg: src/backend/catalog/dependency.c — reportDependentObjects
	// Indexes and constraints have DEPENDENCY_AUTO on the column.
	// AUTO dependencies are auto-cascaded even under DROP_RESTRICT
	// (only DEPENDENCY_NORMAL blocks RESTRICT). So we drop them
	// unconditionally, matching PG behavior.
	attNum := col.AttNum
	var indexesToDrop []*Index
	for _, ix := range c.indexesByRel[rel.OID] {
		for _, a := range ix.Columns {
			if a == attNum {
				indexesToDrop = append(indexesToDrop, ix)
				break
			}
		}
	}
	for _, ix := range indexesToDrop {
		// If the index backs a constraint, drop the constraint too.
		if ix.ConstraintOID != 0 {
			if con := c.constraints[ix.ConstraintOID]; con != nil {
				c.removeConstraint(schema, con)
			}
		}
		c.removeIndex(schema, ix.Name, ix)
	}

	// Drop non-index-backed constraints (e.g. CHECK) that reference this column.
	// These also have DEPENDENCY_AUTO on the column in pg.
	var consToDrop []*Constraint
	for _, con := range c.consByRel[rel.OID] {
		if con.IndexOID != 0 {
			continue // already handled above
		}
		for _, a := range con.Columns {
			if a == attNum {
				consToDrop = append(consToDrop, con)
				break
			}
		}
	}
	for _, con := range consToDrop {
		c.removeConstraint(schema, con)
	}

	// Remove the column.
	rel.Columns = append(rel.Columns[:idx], rel.Columns[idx+1:]...)
	c.renumberColumns(rel)
	c.shiftAttnumsAfterDrop(rel, attNum)
	c.stripDroppedColumnGrants(rel.OID, colName)

	// AlterTableStmt hands the drop to rel's children; a child passes it on
	// to its own, one level at a time as PostgreSQL does.
	// pg: src/backend/commands/tablecmds.c — ATExecDropColumn (children loop)
	if recursing {
		for _, childOID := range c.findChildRelations(rel.OID) {
			if child := c.relationByOID[childOID]; child != nil {
				if err := c.atDropColumnWithParentNotNull(child.Schema, child, colName, cascade, true, true, colWasNotNull); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (c *Catalog) stripDroppedColumnGrants(relOID uint32, colName string) {
	kept := c.grants[:0]
	for _, g := range c.grants {
		if g.ObjType == 'r' && g.ObjOID == relOID && len(g.Columns) > 0 && slices.Contains(g.Columns, colName) {
			filtered := make([]string, 0, len(g.Columns)-1)
			for _, col := range g.Columns {
				if col != colName {
					filtered = append(filtered, col)
				}
			}
			if len(filtered) == 0 {
				continue
			}
			g.Columns = filtered
		}
		kept = append(kept, g)
	}
	c.grants = kept
}

// atDropConstraint drops a constraint from a relation.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropConstraint
// PG calls performDeletion(&conobj, behavior, 0), which checks
// DEPENDENCY_NORMAL entries against the constraint. The backing index
// has DEPENDENCY_INTERNAL and is always auto-cascaded, so the objects
// that depend on the index are the constraint's dependents too: a
// foreign key referencing a primary key or unique constraint depends on
// its index.
func (c *Catalog) atDropConstraint(schema *Schema, rel *Relation, conName string, cascade, ifExists, recurse bool) error {
	for _, con := range c.consByRel[rel.OID] {
		if con.Name == conName {
			if con.Type == ConstraintNotNull && len(con.Columns) == 1 {
				if ci := indexOfAttNum(rel, con.Columns[0]); ci >= 0 {
					return c.dropNotNullConstraintTree(rel, rel.Columns[ci].Name, recurse, false)
				}
			}
			// Collect this constraint and all descendant partition constraints
			// linked via ConParentID so dependent checks and cascade drops cover
			// the whole partition constraint hierarchy before removing anything.
			dropCons := []*Constraint{con}
			dropConOIDs := map[uint32]bool{con.OID: true}
			dropIdxOIDs := map[uint32]bool{}
			if con.IndexOID != 0 {
				dropIdxOIDs[con.IndexOID] = true
			}
			for changed := true; changed; {
				changed = false
				var added []*Constraint
				for oid, child := range c.constraints {
					if child == nil || dropConOIDs[oid] {
						continue
					}
					matched := child.ConParentID != 0 && dropConOIDs[child.ConParentID]
					if !matched && child.Type == ConstraintCheck {
						if childRel := c.relationByOID[child.RelOID]; childRel != nil && childRel.PartitionOf != 0 {
							for _, dc := range dropCons {
								if dc.Type == ConstraintCheck && dc.RelOID == childRel.PartitionOf && dc.Name == child.Name {
									matched = true
									break
								}
							}
						}
					}
					if matched {
						dropConOIDs[oid] = true
						if child.IndexOID != 0 {
							dropIdxOIDs[child.IndexOID] = true
						}
						added = append(added, child)
						changed = true
					}
				}
				sort.Slice(added, func(i, j int) bool { return added[i].OID < added[j].OID })
				dropCons = append(dropCons, added...)
			}
			if !cascade {
				for _, dc := range dropCons {
					for _, dep := range c.findNormalDependents('c', dc.OID) {
						if dep.ObjType == 'c' && dropConOIDs[dep.ObjOID] {
							continue
						}
						return errDependentObjects("constraint", conName)
					}
					if dc.IndexOID != 0 {
						for _, dep := range c.findNormalDependents('r', dc.IndexOID) {
							if (dep.ObjType == 'c' && dropConOIDs[dep.ObjOID]) ||
								(dep.ObjType == 'i' && dropIdxOIDs[dep.ObjOID]) {
								continue
							}
							return errDependentObjects("constraint", conName)
						}
					}
				}
			} else {
				for _, dc := range dropCons {
					if len(c.findNormalDependents('c', dc.OID)) > 0 {
						c.dropDependents('c', dc.OID)
					}
					if dc.IndexOID != 0 && len(c.findNormalDependents('r', dc.IndexOID)) > 0 {
						c.dropDependents('r', dc.IndexOID)
					}
				}
			}
			for i := len(dropCons) - 1; i >= 0; i-- {
				dc := dropCons[i]
				if c.constraints[dc.OID] == nil {
					continue
				}
				dcSchema := schema
				if dcRel := c.relationByOID[dc.RelOID]; dcRel != nil && dcRel.Schema != nil {
					dcSchema = dcRel.Schema
				}
				c.removeConstraint(dcSchema, dc)
			}
			return nil
		}
	}
	if ifExists {
		return nil
	}
	return &Error{
		Code:    CodeUndefinedObject,
		Message: fmt.Sprintf("constraint %q of relation %q does not exist", conName, rel.Name),
	}
}

// renameColumnTree renames a table's column, and with recurse the column of
// every descendant first, as renameatt_internal does: a typed table's column
// is refused, ONLY refuses a table with children, and a column is refused
// when it is inherited from a parent outside the tree being renamed. A
// composite type's typed tables, which only CASCADE lets it reach, and their
// descendants rename the column too. Every check runs before any table
// changes.
//
// pg: src/backend/commands/tablecmds.c — renameatt_check, renameatt_internal
func (c *Catalog) renameColumnTree(rel *Relation, oldName, newName string, recurse bool, behavior nodes.DropBehavior) error {
	if rel.OfTypeOID != 0 {
		return &Error{Code: CodeWrongObjectType, Message: "cannot rename column of typed table"}
	}
	type target struct {
		rel             *Relation
		expectedParents int
	}
	var targets []target
	if recurse {
		for _, inh := range c.findAllInheritors(rel) {
			targets = append(targets, target{inh.rel, inh.numParents})
		}
	} else if len(c.findChildRelations(rel.OID)) > 0 {
		return &Error{Code: CodeInvalidTableDefinition,
			Message: fmt.Sprintf("inherited column %q must be renamed in child tables too", oldName)}
	}
	// pg: src/backend/commands/tablecmds.c — renameatt_internal (find_typed_table_dependencies)
	typed, err := c.typedTableDependencies(rel, behavior)
	if err != nil {
		return err
	}
	for _, t := range typed {
		for _, inh := range c.findAllInheritors(t) {
			targets = append(targets, target{inh.rel, inh.numParents})
		}
		targets = append(targets, target{t, 0})
	}
	targets = append(targets, target{rel, 0})
	for _, t := range targets {
		idx, exists := t.rel.colByName[oldName]
		if !exists {
			return columnNotFound(t.rel, oldName, refuseRenameSystemColumn)
		}
		if int(t.rel.Columns[idx].InhCount) > t.expectedParents {
			return &Error{Code: CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot rename inherited column %q", oldName)}
		}
		if err := checkColumnNameCollision(t.rel, newName); err != nil {
			return err
		}
	}
	for _, t := range targets {
		if err := c.atRenameColumn(t.rel, oldName, newName); err != nil {
			return err
		}
	}
	return nil
}

func (c *Catalog) atRenameColumn(rel *Relation, oldName, newName string) error {
	idx, exists := rel.colByName[oldName]
	if !exists {
		return columnNotFound(rel, oldName, refuseRenameSystemColumn)
	}
	// pg: src/backend/commands/tablecmds.c — renameatt_internal → check_for_column_name_collision
	if err := checkColumnNameCollision(rel, newName); err != nil {
		return err
	}

	rel.Columns[idx].Name = newName
	delete(rel.colByName, oldName)
	rel.colByName[newName] = idx
	return nil
}

func (c *Catalog) atRenameIndexColumn(idx *Index, oldName, newName string) error {
	colNames := c.indexColumnNames(idx)
	pos := slices.Index(colNames, oldName)
	if pos < 0 {
		return errUndefinedColumn(oldName)
	}
	if slices.Contains(colNames, newName) {
		return errColumnAlreadyExists(newName, idx.Name)
	}
	idx.ColumnNames[pos] = newName
	return nil
}

func (c *Catalog) atSetNotNull(rel *Relation, colName string) error {
	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	rel.Columns[idx].NotNull = true
	c.ensureNotNullConstraint(rel.Schema, rel, rel.Columns[idx], "")
	return nil
}

// checkStatisticsTarget refuses a statistics target below -1, which stands
// for the default.
//
// pg: src/backend/commands/tablecmds.c:9542 (REL_18_7) — ATExecSetStatistics
func checkStatisticsTarget(def nodes.Node) error {
	var target int64
	switch v := def.(type) {
	case *nodes.A_Const:
		if i, ok := v.Val.(*nodes.Integer); ok {
			target = i.Ival
		}
	case *nodes.Integer:
		target = v.Ival
	}
	if target < -1 {
		return &Error{Code: CodeInvalidParameterValue, Message: fmt.Sprintf("statistics target %d is too low", target)}
	}
	return nil
}

// checkTablespaceOnce refuses a second SET TABLESPACE in one statement,
// even one naming the same tablespace.
//
// pg: src/backend/commands/tablecmds.c:17356 (REL_18_7) — ATPrepSetTableSpace
func checkTablespaceOnce(sets *bool) error {
	if *sets {
		return &Error{Code: CodeSyntaxError, Message: "cannot have multiple SET TABLESPACE subcommands"}
	}
	*sets = true
	return nil
}

// errOnlyPartitionedDrop refuses ALTER TABLE ONLY's drop of a constraint the
// partitions of a partitioned table hold too.
//
// pg: src/backend/commands/tablecmds.c — ATPrepDropNotNull, ATExecDropConstraint (12-17)
func errOnlyPartitionedDrop() error {
	return &Error{Code: CodeInvalidTableDefinition,
		Message: "cannot remove constraint from only the partitioned table when partitions exist"}
}

// errIdentityNotNull refuses dropping an identity column's NOT NULL: DROP NOT
// NULL with a syntax error, as SET DEFAULT does, and from 18 the not-null
// constraint's drop, which DROP CONSTRAINT and recursion reach, as a state.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropNotNull, dropconstraint_internal (18)
func errIdentityNotNull(rel *Relation, colName string, code string) error {
	return &Error{Code: code,
		Message: fmt.Sprintf("column %q of relation %q is an identity column", colName, rel.Name)}
}

// dropNotNullTopChecks makes 18's ATExecDropNotNull checks, which the table
// ALTER TABLE names takes before its not-null constraint is dropped: an
// identity column's, and a partition's whose parent holds the column NOT
// NULL. It reports whether the column is NOT NULL to drop.
//
// pg: src/backend/commands/tablecmds.c:8343 (REL_18_7) — ATExecDropNotNull
func (c *Catalog) dropNotNullTopChecks(rel *Relation, colName string) (bool, error) {
	idx, exists := rel.colByName[colName]
	if !exists {
		return false, columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	col := rel.Columns[idx]
	if !col.NotNull {
		return false, nil
	}
	if col.Identity != 0 {
		return false, errIdentityNotNull(rel, colName, CodeSyntaxError)
	}
	return true, c.checkPartitionParentNotNull(rel, colName)
}

// checkPartitionParentNotNull refuses dropping a partition's NOT NULL on a
// column its parent holds NOT NULL.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropNotNull
func (c *Catalog) checkPartitionParentNotNull(rel *Relation, colName string) error {
	if rel.PartitionOf == 0 {
		return nil
	}
	parent := c.relationByOID[rel.PartitionOf]
	if parent == nil {
		return nil
	}
	if pi, ok := parent.colByName[colName]; ok && parent.Columns[pi].NotNull {
		return &Error{Code: CodeInvalidTableDefinition,
			Message: fmt.Sprintf("column %q is marked NOT NULL in parent table", colName)}
	}
	return nil
}

func (c *Catalog) atDropNotNull(rel *Relation, colName string) error {
	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}

	// An identity column keeps its NOT NULL.
	// pg: src/backend/commands/tablecmds.c:8177 (REL_17_12) — ATExecDropNotNull
	col := rel.Columns[idx]
	if col.Identity != 0 && !c.release.notNullConstraints {
		return errIdentityNotNull(rel, colName, CodeSyntaxError)
	}

	// Cannot drop NOT NULL on PK columns.
	// pg: src/backend/commands/tablecmds.c — ATExecDropNotNull
	pk := c.findPKConstraint(rel.OID)
	if pk != nil {
		for _, attnum := range pk.Columns {
			if attnum == col.AttNum {
				return &Error{
					Code:    CodeInvalidTableDefinition,
					Message: fmt.Sprintf("column %q is in a primary key", colName),
				}
			}
		}
	}
	// Nor on a key column of the replica identity index.
	// pg: src/backend/commands/tablecmds.c — ATExecDropNotNull (12-17), dropconstraint_internal (18)
	for _, ri := range c.indexesByRel[rel.OID] {
		if !ri.IsReplicaIdent {
			continue
		}
		keys := ri.Columns
		if ri.NKeyColumns > 0 && ri.NKeyColumns < len(keys) {
			keys = keys[:ri.NKeyColumns]
		}
		if slices.Contains(keys, col.AttNum) {
			return &Error{Code: CodeInvalidTableDefinition, Message: fmt.Sprintf("column %q is in index used as replica identity", colName)}
		}
	}
	// pg: src/backend/commands/tablecmds.c:14827 (REL_18_7) — dropconstraint_internal
	if col.Identity != 0 {
		return errIdentityNotNull(rel, colName, CodeObjectNotInPrerequisiteState)
	}
	if !c.release.notNullConstraints {
		if err := c.checkPartitionParentNotNull(rel, colName); err != nil {
			return err
		}
	}

	col.NotNull = false
	c.removeNotNullConstraint(rel.Schema, rel, col.AttNum)
	return nil
}

// isNotNullNoInherit reports whether rel's PG 18 NOT NULL constraint for attnum
// is marked NO INHERIT.
func (c *Catalog) isNotNullNoInherit(rel *Relation, attnum int16) bool {
	if !c.release.notNullConstraints || rel == nil {
		return false
	}
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == attnum {
			return con.ConNoInherit
		}
	}
	return false
}

// notNullConstraintName returns the name of rel's PG 18 NOT NULL constraint for
// attnum, or "" if none exists.
func (c *Catalog) notNullConstraintName(rel *Relation, attnum int16) string {
	if !c.release.notNullConstraints || rel == nil {
		return ""
	}
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == attnum {
			return con.Name
		}
	}
	// A system catalog's not-null constraints are its primary key's, which
	// ADD PRIMARY KEY named when initdb ran.
	// pg: src/backend/catalog/genbki.pl — system_constraints
	if c.isSystemRelation(rel) && attnum >= 1 && int(attnum) <= len(rel.Columns) && rel.Columns[attnum-1].NotNull {
		return makePGObjectName(rel.Name, rel.Columns[attnum-1].Name, "not_null")
	}
	return ""
}

// inheritedNotNullConstraintName looks up a direct parent's PG 18 NOT NULL
// constraint name for colName on rel (used when ADD COLUMN recurses to children).
func (c *Catalog) inheritedNotNullConstraintName(rel *Relation, colName string) string {
	if !c.release.notNullConstraints || rel == nil {
		return ""
	}
	var parentOIDs []uint32
	if rel.PartitionOf != 0 {
		parentOIDs = append(parentOIDs, rel.PartitionOf)
	}
	parentOIDs = append(parentOIDs, rel.InhParents...)
	for _, poid := range parentOIDs {
		parent := c.relationByOID[poid]
		if parent == nil {
			continue
		}
		if pi, ok := parent.colByName[colName]; ok {
			if name := c.notNullConstraintName(parent, parent.Columns[pi].AttNum); name != "" {
				return name
			}
		}
	}
	return ""
}

// setNotNullTree marks colName NOT NULL on rel and propagates the PG 18
// cataloged NOT NULL constraint down inheritance/partition children, tracking
// ConIsLocal, ConInhCount, ConNoInherit, and inherited constraint name accurately.
//
// pg: src/backend/commands/tablecmds.c — ATExecSetNotNull (PG 18)
func (c *Catalog) setNotNullTree(rel *Relation, colName string, propagate, recursing bool) error {
	return c.setNotNullTreeNamed(rel, colName, "", propagate, recursing)
}

func (c *Catalog) setNotNullTreeNamed(rel *Relation, colName, inheritedName string, propagate, recursing bool) error {
	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	col := rel.Columns[idx]
	wasNotNull := col.NotNull

	var nnCon *Constraint
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == col.AttNum {
			nnCon = con
			break
		}
	}
	if nnCon != nil && nnCon.ConNoInherit && (propagate || recursing) {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: fmt.Sprintf("cannot change NO INHERIT status of NOT NULL constraint %q on relation %q", nnCon.Name, rel.Name),
		}
	}
	if nnCon != nil && !recursing && nnCon.ConIsLocal && !nnCon.Validated {
		// SET NOT NULL validates the column's NOT VALID constraint.
		// pg: src/backend/commands/tablecmds.c — ATExecSetNotNull
		return c.validateNotNullConstraint(rel, nnCon, propagate)
	}
	conName := inheritedName
	if !recursing {
		hasChildren := len(c.findChildRelations(rel.OID)) > 0
		if !propagate && rel.RelKind == 'p' && !wasNotNull && hasChildren {
			return &Error{
				Code:    CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot add NOT NULL constraint to only relation %q when partitions exist", rel.Name),
			}
		}
		col.NotNull = true
		if nnCon != nil {
			nnCon.ConIsLocal = true
			conName = nnCon.Name
		} else {
			// ChooseConstraintName finds a name free in the table's schema;
			// a child in another schema may hold it.
			// pg: src/backend/commands/tablecmds.c — ATExecSetNotNull (ChooseConstraintName)
			conName = c.chooseNotNullConstraintName(rel, col.Name)
			_ = c.ensureNotNullConstraintWithInh(rel.Schema, rel, col, conName, true, 0)
			if nn := c.findNotNullConstraint(rel, col.AttNum); nn != nil {
				nn.nameChosen = !nn.nameGuessed
			}
			if !propagate && rel.RelKind != 'p' && hasChildren {
				for _, con := range c.consByRel[rel.OID] {
					if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == col.AttNum {
						con.ConNoInherit = true
						break
					}
				}
			}
		}
		if wasNotNull || !propagate {
			return nil
		}
	} else {
		col.NotNull = true
		if nnCon != nil {
			nnCon.ConInhCount++
			return nil
		}
		// The child's constraint takes the parent's name, which another of
		// the child's constraints may hold: the parent chose it free in its
		// own schema only.
		// pg: src/backend/catalog/heap.c — AddRelationNewConstraints (ConstraintNameIsUsed)
		if conName != "" {
			if err := c.checkConstraintNameFree(rel.OID, conName); err != nil {
				return err
			}
		}
		_ = c.ensureNotNullConstraintWithInh(rel.Schema, rel, col, conName, false, 1)
		if wasNotNull || !propagate {
			return nil
		}
	}
	for _, childOID := range c.findChildRelations(rel.OID) {
		childRel := c.relationByOID[childOID]
		if childRel == nil {
			continue
		}
		if err := c.setNotNullTreeNamed(childRel, colName, conName, true, true); err != nil {
			return err
		}
	}
	return nil
}

// decrementNotNullInheritance decrements ConInhCount on the PG 18 cataloged
// NOT NULL constraint for attnum on rel, marking it local if ConInhCount hits 0.
func (c *Catalog) decrementNotNullInheritance(rel *Relation, attnum int16) {
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == attnum {
			if con.ConInhCount > 0 {
				con.ConInhCount--
			}
			if con.ConInhCount == 0 {
				con.ConIsLocal = true
			}
			return
		}
	}
}

// dropNotNullConstraintTree drops a PG 18 cataloged NOT NULL constraint on rel
// and propagates the drop down inheritance/partition children, decrementing
// each child's ConInhCount and stopping at any child whose NOT NULL constraint
// is still locally declared or inherited from another parent.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropNotNull / dropconstraint_internal
func (c *Catalog) dropNotNullConstraintTree(rel *Relation, colName string, propagate, recursing bool) error {
	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	col := rel.Columns[idx]
	if !col.NotNull {
		return nil
	}
	var nnCon *Constraint
	for _, con := range c.consByRel[rel.OID] {
		if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == col.AttNum {
			nnCon = con
			break
		}
	}
	if !recursing {
		if nnCon != nil && nnCon.ConInhCount > 0 {
			return &Error{
				Code:    CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot drop inherited constraint %q of relation %q", nnCon.Name, rel.Name),
			}
		}
	} else if nnCon != nil {
		if nnCon.ConInhCount > 0 {
			nnCon.ConInhCount--
		}
		if nnCon.ConIsLocal || nnCon.ConInhCount > 0 {
			return nil
		}
	}
	noInherit := nnCon != nil && nnCon.ConNoInherit
	if err := c.atDropNotNull(rel, colName); err != nil {
		return err
	}
	if noInherit {
		return nil
	}
	if !propagate {
		// Non-recursive drop (ALTER TABLE ONLY p DROP CONSTRAINT / DROP NOT NULL):
		// direct children retain their NOT NULL requirement, but it is no longer
		// inherited from rel.
		for _, childOID := range c.findChildRelations(rel.OID) {
			childRel := c.relationByOID[childOID]
			if childRel == nil {
				continue
			}
			if ci, ok := childRel.colByName[colName]; ok {
				c.decrementNotNullInheritance(childRel, childRel.Columns[ci].AttNum)
			}
		}
		return nil
	}
	for _, childOID := range c.findChildRelations(rel.OID) {
		childRel := c.relationByOID[childOID]
		if childRel == nil {
			continue
		}
		if err := c.dropNotNullConstraintTree(childRel, colName, true, true); err != nil {
			return err
		}
	}
	return nil
}

// atSetDefault sets a column's default expression.
//
// pg: src/backend/commands/tablecmds.c — ATExecColumnDefault
func (c *Catalog) atSetDefault(rel *Relation, colName, expr string) error {
	_, col, err := c.columnDefaultTarget(rel, colName)
	if err != nil {
		return err
	}

	col.HasDefault = true
	col.Default = expr
	return nil
}

func (c *Catalog) columnDefaultTarget(rel *Relation, colName string) (int, *Column, error) {
	idx, exists := rel.colByName[colName]
	if !exists {
		return 0, nil, columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	col := rel.Columns[idx]

	// Cannot set default on identity columns (use SET IDENTITY instead).
	if col.Identity != 0 {
		return 0, nil, &Error{
			Code:    CodeSyntaxError,
			Message: fmt.Sprintf("column %q of relation %q is an identity column", colName, rel.Name)}
	}

	// Cannot set default on generated columns.
	if col.Generated != 0 {
		return 0, nil, &Error{
			Code:    CodeSyntaxError,
			Message: fmt.Sprintf("column %q of relation %q is a generated column", colName, rel.Name)}
	}

	return idx, col, nil
}

// atDropDefault removes a column's default expression.
//
// pg: src/backend/commands/tablecmds.c — ATExecColumnDefault
func (c *Catalog) atDropDefault(rel *Relation, colName string) error {
	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	col := rel.Columns[idx]

	// Cannot drop default on identity columns (use DROP IDENTITY instead).
	if col.Identity != 0 {
		return &Error{
			Code:    CodeSyntaxError,
			Message: fmt.Sprintf("column %q of relation %q is an identity column", colName, rel.Name)}
	}

	// Cannot drop default on generated columns (use DROP EXPRESSION instead).
	if col.Generated != 0 {
		return &Error{
			Code:    CodeSyntaxError,
			Message: fmt.Sprintf("column %q of relation %q is a generated column", colName, rel.Name)}
	}

	c.clearColumnDefaultDeps(rel, col)
	col.HasDefault = false
	col.Default = ""
	col.DefaultAnalyzed = nil
	return nil
}

func (c *Catalog) clearColumnDefaultDeps(rel *Relation, col *Column) {
	if rel == nil || col == nil {
		return
	}
	n := 0
	keptColColl := false
	keptColType := false
	for _, d := range c.deps {
		if d.ObjType == 'r' && d.ObjOID == rel.OID && d.ObjSubID == int32(col.AttNum) {
			if !keptColColl && d.RefType == 'L' && col.UserCollationOID != 0 && d.RefOID == col.UserCollationOID {
				// Keep the single entry for the column's own explicit COLLATE dependency.
				keptColColl = true
			} else if !keptColType && rel.RelKind == 'c' && d.RefType == 't' && col.TypeOID >= FirstNormalObjectId && d.RefOID == col.TypeOID {
				// Keep the single entry for a composite attribute's own user-defined type dependency.
				keptColType = true
			} else {
				continue
			}
		}
		c.deps[n] = d
		n++
	}
	c.deps = c.deps[:n]
}

// prepAlterColumnUsing analyzes the USING expression of an ALTER COLUMN TYPE
// subcommand, or returns nil without one. A missing column or type is left
// for atAlterColumnType to report, as PostgreSQL looks both up first.
//
// pg: src/backend/commands/tablecmds.c — ATPrepAlterColumnType
func (c *Catalog) prepAlterColumnUsing(rel, named *Relation, atc *nodes.AlterTableCmd) (AnalyzedExpr, error) {
	cd, ok := atc.Def.(*nodes.ColumnDef)
	if !ok || cd.RawDefault == nil {
		return nil, nil
	}
	idx, exists := rel.colByName[atc.Name]
	if !exists {
		return nil, nil
	}
	if _, _, err := c.ResolveType(convertTypeNameToInternal(cd.TypeName)); err != nil {
		return nil, nil
	}
	if rel.Columns[idx].Generated != 0 {
		return nil, &Error{Code: CodeInvalidColumnDefinition,
			Message: "cannot specify USING when altering type of generated column"}
	}
	if rel.RelKind != 'r' && rel.RelKind != 'p' {
		return nil, errWrongObjectType(rel.Name, "a table")
	}
	return c.analyzeAlterColumnTransform(cd.RawDefault, rel, named)
}

// readsWholeRow reports whether expr reads the row of the table it is
// analyzed against, which a USING expression cannot map to a child's.
//
// pg: src/backend/rewrite/rewriteManip.c — map_variable_attnos (found_whole_row)
func readsWholeRow(expr AnalyzedExpr) bool {
	found := false
	WalkAnalyzedExpr(expr, func(e AnalyzedExpr) bool {
		if v, ok := e.(*VarExpr); ok && v.AttNum == 0 && v.LevelsUp == 0 {
			found = true
		}
		return !found
	})
	return found
}

// addsPrimaryKey reports whether one of pending adds a primary key, whose
// columns become not-null in a pass of their own before the key's index
// is built.
func addsPrimaryKey(pending []pendingATCmd) bool {
	return slices.ContainsFunc(pending, func(p pendingATCmd) bool {
		con, ok := p.cmd.Def.(*nodes.Constraint)
		return ok && nodes.AlterTableType(p.cmd.Subtype) == nodes.AT_AddConstraint && con.Contype == nodes.CONSTR_PRIMARY
	})
}

// addsCheck reports whether one of pending adds a CHECK constraint.
func addsCheck(pending []pendingATCmd) bool {
	return slices.ContainsFunc(pending, func(p pendingATCmd) bool {
		con, ok := p.cmd.Def.(*nodes.Constraint)
		return ok && nodes.AlterTableType(p.cmd.Subtype) == nodes.AT_AddConstraint && con.Contype == nodes.CONSTR_CHECK
	})
}

// addsSerialColumn reports whether one of pending adds a serial column,
// whose sequence is created before the column is added.
func addsSerialColumn(pending []pendingATCmd) bool {
	return slices.ContainsFunc(pending, func(p pendingATCmd) bool {
		cd, ok := p.cmd.Def.(*nodes.ColumnDef)
		return ok && nodes.AlterTableType(p.cmd.Subtype) == nodes.AT_AddColumn && isSerialType(cd.TypeName) != 0
	})
}

// retypesColumn reports whether one of pending is an ALTER COLUMN TYPE.
func retypesColumn(pending []pendingATCmd) bool {
	return slices.ContainsFunc(pending, func(p pendingATCmd) bool {
		return nodes.AlterTableType(p.cmd.Subtype) == nodes.AT_AlterColumnType
	})
}

// alterColumnTypeTree runs ALTER COLUMN TYPE on rel and the descendants
// prepared for it, as ATPrepAlterColumnType queues it: a typed table's
// column and a column rel inherits are refused, ONLY refuses a table with
// children, and a descendant's column must exist and come from no parent
// outside the tree.
//
// pg: src/backend/commands/tablecmds.c — ATPrepAlterColumnType
func (c *Catalog) alterColumnTypeTree(schema *Schema, rel *Relation, relName string, p pendingATCmd, recurse bool) error {
	colName := p.cmd.Name
	if rel.OfTypeOID != 0 && !p.typedRecursion {
		return &Error{Code: CodeWrongObjectType, Message: "cannot alter column type of typed table"}
	}
	if idx, ok := rel.colByName[colName]; ok && rel.Columns[idx].InhCount > 0 && !p.typedRecursion {
		return &Error{Code: CodeInvalidTableDefinition,
			Message: fmt.Sprintf("cannot alter inherited column %q", colName)}
	}
	if err := c.execAlterTableCmd(schema, rel, relName, p.cmd, p.identityOptions, p.using, recurse, false); err != nil {
		return err
	}
	if !recurse {
		if len(c.findChildRelations(rel.OID)) > 0 {
			return &Error{Code: CodeInvalidTableDefinition,
				Message: fmt.Sprintf("type of inherited column %q must be changed in child tables too", colName)}
		}
		return nil
	}
	for _, d := range p.descendants {
		idx, ok := d.rel.colByName[colName]
		if !ok {
			return &Error{Code: CodeUndefinedColumn,
				Message: fmt.Sprintf("column %q of relation %q does not exist", colName, d.rel.Name)}
		}
		if int(d.rel.Columns[idx].InhCount) > d.numParents {
			return &Error{Code: CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot alter inherited column %q of relation %q", colName, d.rel.Name)}
		}
	}
	for _, d := range p.descendants {
		if err := c.execAlterTableCmd(d.rel.Schema, d.rel, d.rel.Name, p.cmd, p.identityOptions, d.using, false, true); err != nil {
			return err
		}
	}
	return nil
}

// retypesIdentity reports whether one of pending changes the type of an
// identity column, whose sequence then takes the type and may refuse it
// after the column has changed.
func retypesIdentity(rel *Relation, pending []pendingATCmd) bool {
	for _, p := range pending {
		if nodes.AlterTableType(p.cmd.Subtype) != nodes.AT_AlterColumnType {
			continue
		}
		if ci, ok := rel.colByName[p.cmd.Name]; ok && rel.Columns[ci].Identity != 0 {
			return true
		}
	}
	return false
}

// alterColumnTypeTarget resolves the type ALTER COLUMN TYPE names, with its
// modifiers stored as the type's typmodin stores them.
//
// pg: src/backend/parser/parse_type.c — typenameTypeIdAndMod
func (c *Catalog) alterColumnTypeTarget(tn *nodes.TypeName) (uint32, int32, error) {
	internal := convertTypeNameToInternal(tn)
	oid, typmod, err := c.ResolveType(internal)
	if err != nil {
		return 0, -1, err
	}
	if tn != nil {
		if rawMods := extractRawTypmods(tn.Typmods); len(rawMods) > 0 {
			typmod = encodeTypModByName(internal.Name, rawMods)
		}
	}
	return oid, typmod, nil
}

// atAlterColumnType changes the type of a column. using is the analyzed USING
// expression, which must cast to the new type by assignment; without one the
// column itself must.
//
// pg: src/backend/commands/tablecmds.c — ATPrepAlterColumnType, ATExecAlterColumnType
func (c *Catalog) atAlterColumnType(rel *Relation, colName string, cd *nodes.ColumnDef, using AnalyzedExpr) error {
	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}

	col := rel.Columns[idx]

	// Cannot alter type of a column that is part of the partition key.
	// pg: src/backend/commands/tablecmds.c — ATPrepAlterColumnType (has_partition_attrs)
	if rel.PartitionInfo != nil {
		for _, keyAttNum := range rel.PartitionInfo.KeyAttNums {
			if keyAttNum == col.AttNum {
				return &Error{
					Code:    CodeInvalidTableDefinition,
					Message: fmt.Sprintf("cannot alter column %q because it is part of the partition key of relation %q", colName, rel.Name),
				}
			}
		}
	}

	newOID, newMod, err := c.alterColumnTypeTarget(cd.TypeName)
	if err != nil {
		return err
	}
	if err := c.checkTypeDefined(newOID); err != nil {
		return err
	}

	var collSchema, collName string
	var userCollOID uint32
	if cd.CollClause != nil {
		collName, userCollOID, err = c.resolveColumnCollation(cd.CollClause.Collname, newOID)
		if err != nil {
			return err
		}
		collSchema = c.resolvedCollationSchema(cd.CollClause.Collname, collName, userCollOID)
	}

	// The new type may not make the relation's row type a member of itself.
	// pg: src/backend/commands/tablecmds.c:15115 (REL_18_7) — ATPrepAlterColumnType
	if err := c.checkAttributeType(colName, newOID, false, []uint32{rel.RowTypeOID}, col.Generated == 'v'); err != nil {
		return err
	}

	// Only a table's rows are cast to the new type; a foreign table, a
	// composite type and a virtual generated column store none.
	// pg: src/backend/commands/tablecmds.c — ATPrepAlterColumnType
	castsRows := (rel.RelKind == 'r' || rel.RelKind == 'p') && col.Generated != 'v'
	switch {
	case !castsRows:
	case using != nil:
		if src := using.exprType(); src != newOID && src != UNKNOWNOID && !c.CanCoerce(src, newOID, 'a') {
			return errDatatypeMismatch(fmt.Sprintf(
				"result of USING clause for column %q cannot be cast automatically to type %s",
				colName, c.typeName(newOID),
			))
		}
		// A record is coerced field by field, which may refuse it.
		if using.exprType() == RECORDOID && newOID != RECORDOID {
			if _, err := c.coerceToTargetTypeWithFormat(using, RECORDOID, newOID, 'a', 'i'); err != nil {
				return err
			}
		}
		// An untyped literal takes the new type, so it must read as one.
		if k, ok := using.(*ConstExpr); ok && k.TypeOID == UNKNOWNOID && !k.IsNull {
			if err := c.validateLiteralForType(k.Value, newOID); err != nil {
				return err
			}
		}
	case col.TypeOID != newOID && !c.CanCoerce(col.TypeOID, newOID, 'a'):
		oldType := c.typeByOID[col.TypeOID]
		newTyp := c.typeByOID[newOID]
		oldName, newName := "unknown", "unknown"
		if oldType != nil {
			oldName = oldType.TypeName
		}
		if newTyp != nil {
			newName = newTyp.TypeName
		}
		return errDatatypeMismatch(fmt.Sprintf(
			"column %q cannot be cast automatically to type %s from %s",
			colName, newName, oldName,
		))
	}
	// A table's rewritten rows are checked once the statement has run;
	// a relation or column without storage is checked now.
	// pg: src/backend/commands/tablecmds.c — ATPrepAlterColumnType, ATRewriteTables
	if relKindHasStorage(rel.RelKind) && col.Generated != 'v' {
		c.noteRowRewrite(rel)
		if castsRows && using == nil && c.typeChangeRewrites(col.TypeOID, newOID) {
			c.noteHeapRewrite(rel)
		}
	} else if err := c.findCompositeTypeDependencies(rel.RowTypeOID, rel, ""); err != nil {
		return err
	}

	// USING rewrites the rows, not the default or generation expression,
	// which must cast to the new type by assignment on its own.
	// pg: src/backend/commands/tablecmds.c — ATExecAlterColumnType
	if col.HasDefault && col.DefaultAnalyzed != nil {
		if src := stripImplicitCoercions(col.DefaultAnalyzed).exprType(); src != newOID && src != UNKNOWNOID && !c.CanCoerce(src, newOID, 'a') {
			what := "default"
			if col.Generated != 0 {
				what = "generation expression"
			}
			return errDatatypeMismatch(fmt.Sprintf(
				"%s for column %q cannot be cast automatically to type %s",
				what, colName, c.typeName(newOID),
			))
		}
	}

	// Block if a view, a generated column, a trigger or a policy reads this
	// column. Indexes and constraints on it are rebuilt
	// (checkAlterTypeRebuild). ATExecAlterColumnType finds
	// them once ATPrepAlterColumnType has checked the new type and how the
	// column casts to it, and the default.
	// pg: src/backend/commands/tablecmds.c:15494 (REL_18_7) — ATExecAlterColumnType
	for _, d := range c.relationDependents(rel.OID, col.AttNum) {
		switch d.ObjType {
		case 'r':
			if d.ObjOID == rel.OID {
				return c.errAlterTypeUsedByGenerated(rel, d.ObjSubID)
			}
			if dep := c.relationByOID[d.ObjOID]; dep != nil && (dep.RelKind == 'v' || dep.RelKind == 'm') {
				return &Error{
					Code:    CodeFeatureNotSupported,
					Message: "cannot alter type of a column used by a view or rule",
				}
			}
		case 'R':
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: "cannot alter type of a column used by a view or rule",
			}
		case 'g':
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: "cannot alter type of a column used in a trigger definition",
			}
		case 'f':
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: "cannot alter type of a column used by a function or procedure",
			}
		case 'p':
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: "cannot alter type of a column used in a policy definition",
			}
		}
	}

	// An identity column's sequence takes the new type, so it must be an
	// integer type.
	// pg: src/backend/commands/sequence.c — init_params (for_identity)
	if col.Identity != 0 {
		if _, err := identitySequenceTypeOID(newOID); err != nil {
			return err
		}
	}

	// A temporal key on the column is built again over the new type, and asks
	// of it what WITHOUT OVERLAPS asks.
	// pg: src/backend/commands/tablecmds.c — ATPostAlterTypeCleanup
	oldTypeOID := col.TypeOID
	col.TypeOID = newOID
	err = c.recheckTemporalKeys(rel, col.AttNum)
	col.TypeOID = oldTypeOID
	if err != nil {
		return err
	}

	oldUserCollOID := col.UserCollationOID
	col.TypeOID = newOID
	col.TypeMod = newMod
	// pg: src/backend/commands/tablecmds.c — ATExecAlterColumnType (attndims = list_length(typeName->arrayBounds))
	col.Ndims = typeNameNdims(cd.TypeName)
	// pg: ATExecAlterColumnType sets attcollation to the explicit COLLATE OID,
	// or resets to the new type's default collation when COLLATE is omitted.
	col.CollationSchema = collSchema
	col.CollationName = collName
	col.Collation = c.effectiveColumnCollation(newOID, collName, userCollOID)
	col.UserCollationOID = userCollOID
	if rel.RelKind == 'c' && oldTypeOID != newOID {
		if oldTypeOID >= FirstNormalObjectId {
			n := 0
			removed := false
			for _, d := range c.deps {
				if !removed && d.ObjType == 'r' && d.ObjOID == rel.OID && d.ObjSubID == int32(col.AttNum) && d.RefType == 't' && d.RefOID == oldTypeOID {
					removed = true
					continue
				}
				c.deps[n] = d
				n++
			}
			c.deps = c.deps[:n]
		}
		if newOID >= FirstNormalObjectId {
			c.recordDependency('r', rel.OID, int32(col.AttNum), 't', newOID, 0, DepNormal)
		}
	}
	if oldUserCollOID != 0 {
		n := 0
		removed := false
		for _, d := range c.deps {
			if !removed && d.ObjType == 'r' && d.ObjOID == rel.OID && d.ObjSubID == int32(col.AttNum) && d.RefType == 'L' && d.RefOID == oldUserCollOID {
				removed = true
				continue
			}
			c.deps[n] = d
			n++
		}
		c.deps = c.deps[:n]
	}
	if userCollOID != 0 {
		c.recordDependency('r', rel.OID, int32(col.AttNum), 'L', userCollOID, 0, DepNormal)
	}

	typ := c.typeByOID[newOID]
	if typ != nil {
		col.Len = typ.Len
		col.ByVal = typ.ByVal
		col.Align = typ.Align
		col.Storage = typ.Storage
	}
	// pg: ATExecAlterColumnType rebuilds the attribute tuple without preserving attcompression.
	col.Compression = 0

	// An identity column's sequence takes the new type. A partition's
	// column may run its parent's sequence.
	// pg: src/backend/commands/tablecmds.c — ATExecAlterColumnType (attidentity)
	if col.Identity != 0 {
		if err := c.checkOneOwnedSequence(rel, col.AttNum); err != nil {
			return err
		}
	}
	if seq := c.identitySequenceOf(rel, col.AttNum); col.Identity != 0 && seq != nil {
		return c.AlterSequenceStmt(&nodes.AlterSeqStmt{
			Sequence:    &nodes.RangeVar{Schemaname: seq.Schema.Name, Relname: seq.Name},
			Options:     &nodes.List{Items: []nodes.Node{&nodes.DefElem{Defname: "as", Arg: cd.TypeName}}},
			ForIdentity: true,
		})
	}
	return nil
}

// atAddIdentity converts a column to an identity column.
//
// pg: src/backend/commands/tablecmds.c — ATExecAddIdentity
func (c *Catalog) atAddIdentity(schema *Schema, rel *Relation, relName, colName string, cd *nodes.ColumnDef, identityOptions *nodes.List, recurse, recursing bool) error {
	// From 17 a partitioned table's identity is its partitions' too: the
	// change reaches them, and neither ONLY nor a partition takes it alone.
	// pg: src/backend/commands/tablecmds.c — ATExecAddIdentity, ATExecSetIdentity, ATExecDropIdentity (17)
	isPartitioned := rel.RelKind == 'p' && c.release.partitionedIdentity
	if isPartitioned && !recurse {
		return &Error{Code: CodeInvalidTableDefinition,
			Message: "cannot add identity to a column of only the partitioned table"}
	}
	if rel.PartitionOf != 0 && !recursing && c.release.partitionedIdentity {
		return &Error{Code: CodeInvalidTableDefinition,
			Message: "cannot add identity to a column of a partition"}
	}

	idx, exists := rel.colByName[colName]
	if !exists {
		// A system column is found, and the sequence made for it refuses
		// its type, which no system column's is.
		// pg: src/backend/parser/parse_utilcmd.c — transformAlterTableStmt (AT_AddIdentity)
		// pg: src/backend/commands/sequence.c — init_params
		if hasSystemColumn(rel, colName) {
			return errInvalidParameterValue("identity column type must be smallint, integer, or bigint")
		}
		return errUndefinedColumn(colName)
	}
	col := rel.Columns[idx]
	// Parse analysis reads the sequence options once it finds the column.
	// pg: src/backend/parser/parse_utilcmd.c — transformAlterTableStmt (AT_AddIdentity), generateSerialExtraStmts
	if !recursing {
		if _, err := readIdentitySequenceOptions(identityOptions); err != nil {
			return err
		}
	}

	// pg: src/backend/commands/tablecmds.c — ATExecAddIdentity
	// Column type is checked before NOT NULL / existing identity / default.
	if col.TypeOID != INT2OID && col.TypeOID != INT4OID && col.TypeOID != INT8OID {
		return &Error{Code: CodeInvalidParameterValue,
			Message: "identity column type must be smallint, integer, or bigint"}
	}

	if !col.NotNull {
		return &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("column %q of relation %q must be declared NOT NULL before identity can be added", colName, rel.Name)}
	}
	// PostgreSQL 18 refuses identity over a NOT VALID not-null constraint.
	// pg: src/backend/commands/tablecmds.c — ATExecAddIdentity
	if nn := c.findNotNullConstraint(rel, col.AttNum); c.release.notNullConstraints && nn != nil && !nn.Validated {
		return &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("incompatible NOT VALID constraint %q on relation %q", nn.Name, rel.Name)}
	}

	if col.Identity != 0 {
		return &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("column %q of relation %q is already an identity column", colName, rel.Name)}
	}

	if col.HasDefault {
		return &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("column %q of relation %q already has a default value", colName, rel.Name)}
	}

	identity := cd.Identity
	if identity == 0 {
		identity = 'a' // default to ALWAYS
	}

	if !recursing {
		seq, seqRV, explicitName, err := c.createIdentitySequence(schema, relName, colName, rel.OwnerName, col.TypeOID, identityOptions, rel.Persistence)
		if err != nil {
			return err
		}
		cd.IdentitySequence = seqRV
		c.linkIdentitySequence(seq, rel, col.AttNum)

		col.HasDefault = true
		col.Default = identitySequenceDefault(schema, seq.Schema, seq.Name, explicitName)
	}

	col.Identity = identity

	if recurse && isPartitioned {
		for _, childOID := range c.findPartitionChildRelations(rel.OID) {
			childRel := c.relationByOID[childOID]
			if childRel == nil {
				continue
			}
			if err := c.atAddIdentity(childRel.Schema, childRel, childRel.Name, colName, cd, identityOptions, recurse, true); err != nil {
				return err
			}
		}
	}

	return nil
}

// atSetIdentity changes identity generation mode and/or backing sequence options.
//
// pg: src/backend/commands/tablecmds.c — ATExecSetIdentity
func (c *Catalog) atSetIdentity(rel *Relation, colName string, def nodes.Node, recurse, recursing bool) error {
	// From 17 a partitioned table's identity is its partitions' too: the
	// change reaches them, and neither ONLY nor a partition takes it alone.
	// pg: src/backend/commands/tablecmds.c — ATExecAddIdentity, ATExecSetIdentity, ATExecDropIdentity (17)
	isPartitioned := rel.RelKind == 'p' && c.release.partitionedIdentity
	if isPartitioned && !recurse {
		return &Error{Code: CodeInvalidTableDefinition,
			Message: "cannot change identity column of only the partitioned table"}
	}
	if rel.PartitionOf != 0 && !recursing && c.release.partitionedIdentity {
		return &Error{Code: CodeInvalidTableDefinition,
			Message: "cannot change identity column of a partition"}
	}

	generated, sawGenerated, seqOptions, err := splitSetIdentityOptions(def)
	if err != nil {
		return err
	}

	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	col := rel.Columns[idx]
	if col.Identity == 0 {
		return &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("column %q of relation %q is not an identity column", colName, rel.Name)}
	}

	// The sequence options become an ALTER SEQUENCE of the column's identity
	// sequence, found with missing_ok: a column whose sequence another
	// schema's table took (linkIdentitySequence) has none, and the options
	// are dropped.
	// pg: src/backend/parser/parse_utilcmd.c — transformAlterTableStmt (AT_SetIdentity)
	if seq := c.identitySequenceOf(rel, col.AttNum); seqOptions != nil && !recursing && seq != nil {
		if err := c.AlterSequenceStmt(&nodes.AlterSeqStmt{
			Sequence:    &nodes.RangeVar{Schemaname: seq.Schema.Name, Relname: seq.Name},
			Options:     seqOptions,
			ForIdentity: true,
		}); err != nil {
			return err
		}
	}

	if sawGenerated {
		col.Identity = generated
	}

	if sawGenerated && recurse && isPartitioned {
		for _, childOID := range c.findPartitionChildRelations(rel.OID) {
			childRel := c.relationByOID[childOID]
			if childRel == nil {
				continue
			}
			if err := c.atSetIdentity(childRel, colName, def, recurse, true); err != nil {
				return err
			}
		}
	}

	return nil
}

// atDropIdentity removes identity from a column.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropIdentity
func (c *Catalog) atDropIdentity(rel *Relation, colName string, ifExists, recurse, recursing bool) error {
	// From 17 a partitioned table's identity is its partitions' too: the
	// change reaches them, and neither ONLY nor a partition takes it alone.
	// pg: src/backend/commands/tablecmds.c — ATExecAddIdentity, ATExecSetIdentity, ATExecDropIdentity (17)
	isPartitioned := rel.RelKind == 'p' && c.release.partitionedIdentity
	if isPartitioned && !recurse {
		return &Error{Code: CodeInvalidTableDefinition,
			Message: "cannot drop identity from a column of only the partitioned table"}
	}
	if rel.PartitionOf != 0 && !recursing && c.release.partitionedIdentity {
		return &Error{Code: CodeInvalidTableDefinition,
			Message: "cannot drop identity from a column of a partition"}
	}

	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	col := rel.Columns[idx]

	if col.Identity == 0 {
		if ifExists {
			return nil
		}
		return &Error{Code: CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("column %q of relation %q is not an identity column", colName, rel.Name)}
	}

	var seq *Sequence
	if !recursing {
		var err error
		seq, err = c.findIdentitySequence(rel, col.AttNum)
		if err != nil {
			return err
		}
		// The sequence is dropped RESTRICT: what reads it keeps it.
		// pg: src/backend/commands/tablecmds.c — ATExecDropIdentity (performDeletion, DROP_RESTRICT)
		if seq != nil && len(c.findNormalDependents('s', seq.OID)) > 0 {
			return errDependentObjects("sequence", seq.Name)
		}
	}

	col.Identity = 0
	col.HasDefault = false
	col.Default = ""
	col.DefaultAnalyzed = nil

	if recurse && isPartitioned {
		for _, childOID := range c.findPartitionChildRelations(rel.OID) {
			childRel := c.relationByOID[childOID]
			if childRel == nil {
				continue
			}
			if err := c.atDropIdentity(childRel, colName, false, recurse, true); err != nil {
				return err
			}
		}
	}

	if !recursing {
		c.removeSequence(seq.Schema, seq)
	}

	return nil
}

// atAlterConstraint modifies a constraint's deferrable/deferred flags.
//
// pg: src/backend/commands/tablecmds.c — ATExecAlterConstraint
func (c *Catalog) atAlterConstraint(rel *Relation, con *nodes.Constraint) error {
	conName := con.Conname
	for _, existing := range c.consByRel[rel.OID] {
		if existing.Name == conName {
			existing.Deferrable = con.Deferrable
			existing.Deferred = con.Initdeferred
			return nil
		}
	}
	return &Error{
		Code:    CodeUndefinedObject,
		Message: fmt.Sprintf("constraint %q of relation %q does not exist", conName, rel.Name),
	}
}

// atAlterConstraintCmd runs ALTER TABLE ... ALTER CONSTRAINT. PostgreSQL 17
// sets a foreign key's deferrability to what the statement says, a clause it
// leaves out to NOT DEFERRABLE and INITIALLY IMMEDIATE. PostgreSQL 18 changes
// only the properties the statement names: a foreign key's enforceability,
// which validates the key when it becomes enforced, and otherwise its
// deferrability. Either passes the change on to the copies a partitioned
// table's key has on its partitions, and refuses to alter such a copy.
//
// pg: src/backend/commands/tablecmds.c — ATExecAlterConstraint,
// ATExecAlterConstraintInternal, AlterConstrUpdateConstraintEntry
func (c *Catalog) atAlterConstraintCmd(rel *Relation, cmd *nodes.ATAlterConstraint, recurse bool) error {
	clauses := c.release.alterConstraintClauses
	if clauses && rel.RelKind == 'p' && !recurse {
		return &Error{Code: CodeInvalidTableDefinition, Message: "constraint must be altered in child tables too"}
	}
	var con *Constraint
	for _, existing := range c.consByRel[rel.OID] {
		if existing.Name == cmd.Conname {
			con = existing
			break
		}
	}
	if con == nil {
		return &Error{
			Code:    CodeUndefinedObject,
			Message: fmt.Sprintf("constraint %q of relation %q does not exist", cmd.Conname, rel.Name),
		}
	}
	if (!clauses || cmd.AlterDeferrability) && con.Type != ConstraintFK {
		return &Error{
			Code:    CodeWrongObjectType,
			Message: fmt.Sprintf("constraint %q of relation %q is not a foreign key constraint", cmd.Conname, rel.Name),
		}
	}
	if clauses && cmd.AlterEnforceability && con.Type != ConstraintFK {
		return &Error{
			Code:    CodeWrongObjectType,
			Message: fmt.Sprintf("cannot alter enforceability of constraint %q of relation %q", cmd.Conname, rel.Name),
		}
	}
	if clauses && cmd.AlterInheritability {
		if con.Type != ConstraintNotNull {
			return &Error{
				Code:    CodeWrongObjectType,
				Message: fmt.Sprintf("constraint %q of relation %q is not a not-null constraint", cmd.Conname, rel.Name),
			}
		}
		if cmd.Noinherit && rel.RelKind == 'p' {
			return &Error{
				Code:    CodeFeatureNotSupported,
				Message: fmt.Sprintf("not-null constraint %q on partitioned table %q cannot be NO INHERIT", cmd.Conname, rel.Name),
			}
		}
		if cmd.Noinherit && con.ConInhCount > 0 {
			return &Error{
				Code:    CodeObjectNotInPrerequisiteState,
				Message: fmt.Sprintf("cannot alter inherited constraint %q on relation %q", con.Name, rel.Name),
			}
		}
	}
	if con.ConParentID != 0 {
		// PostgreSQL 17 raised it with no SQLSTATE of its own.
		code := CodeObjectNotInPrerequisiteState
		if !clauses {
			code = CodeInternalError
		}
		return &Error{
			Code:    code,
			Message: fmt.Sprintf("cannot alter constraint %q on relation %q", cmd.Conname, rel.Name),
		}
	}
	if clauses && cmd.AlterInheritability {
		// Only a not-null constraint gets here, which no deferrability or
		// enforceability change does.
		return c.alterNotNullInheritability(rel, con, cmd.Noinherit)
	}
	tree := append([]*Constraint{con}, c.constraintCopies(con)...)
	setDeferrability := func(k *Constraint) {
		k.Deferrable, k.Deferred = cmd.Deferrable, cmd.Initdeferred
	}
	if !clauses {
		for _, k := range tree {
			setDeferrability(k)
		}
		return nil
	}
	// A key that becomes enforced, or a copy of a NOT ENFORCED one that is
	// still enforced, takes the new enforceability, and the deferrability
	// the statement names with it.
	if cmd.AlterEnforceability && (con.NotEnforced == cmd.IsEnforced || !cmd.IsEnforced) {
		changed := con.NotEnforced == cmd.IsEnforced
		for _, k := range tree {
			if k.NotEnforced != cmd.IsEnforced {
				continue
			}
			k.NotEnforced = !cmd.IsEnforced
			k.Validated = cmd.IsEnforced
			if cmd.AlterDeferrability {
				setDeferrability(k)
			}
		}
		if changed {
			return nil
		}
	}
	if cmd.AlterDeferrability {
		for _, k := range tree {
			setDeferrability(k)
		}
	}
	return nil
}

// constraintCopies returns the constraints copied from con onto partitions,
// at every level below it.
func (c *Catalog) constraintCopies(con *Constraint) []*Constraint {
	var out []*Constraint
	queue := []uint32{con.OID}
	for len(queue) > 0 {
		parent := queue[0]
		queue = queue[1:]
		var level []*Constraint
		for _, k := range c.constraints {
			if k != nil && k.ConParentID == parent && k.OID != parent {
				level = append(level, k)
			}
		}
		sort.Slice(level, func(i, j int) bool { return level[i].OID < level[j].OID })
		for _, k := range level {
			out = append(out, k)
			queue = append(queue, k.OID)
		}
	}
	return out
}

func (c *Catalog) atAlterConstraintByName(rel *Relation, conName string) error {
	for _, existing := range c.consByRel[rel.OID] {
		if existing.Name == conName {
			if existing.Type != ConstraintFK {
				return &Error{
					Code:    CodeWrongObjectType,
					Message: fmt.Sprintf("constraint %q of relation %q is not a foreign key constraint", conName, rel.Name),
				}
			}
			return nil
		}
	}
	return &Error{
		Code:    CodeUndefinedObject,
		Message: fmt.Sprintf("constraint %q of relation %q does not exist", conName, rel.Name),
	}
}

// enableDisableTrigger sets the firing mode of rel's triggers: the one
// named, or, with no name, every one, ALL, or every one but the system
// ones, USER (skipSystem), ALL taking the internal trigger that checks a
// deferrable key too. With parent set it sets those cloned from that
// trigger. A row trigger of a partitioned table passes the mode on to each
// partition unless ONLY: before 15 to the partition's trigger of the same
// name, which must exist, and from 15 to the triggers cloned from it.
//
// pg: src/backend/commands/trigger.c — EnableDisableTrigger
func (c *Catalog) enableDisableTrigger(rel *Relation, name string, parent uint32, mode byte, skipSystem, recurse bool) error {
	partitions := func() []*Relation {
		if !recurse || rel.RelKind != 'p' {
			return nil
		}
		var out []*Relation
		for _, oid := range c.findPartitionChildRelations(rel.OID) {
			if part := c.relationByOID[oid]; part != nil {
				out = append(out, part)
			}
		}
		return out
	}
	found := false
	for _, trig := range c.triggersByRel[rel.OID] {
		if name != "" && trig.Name != name || parent != 0 && trig.ParentTriggerOID != parent {
			continue
		}
		if skipSystem && c.release.userTriggersSkipClones && trig.ParentTriggerOID != 0 {
			continue
		}
		found = true
		trig.Enabled = mode
		if !trig.ForEachRow {
			continue
		}
		for _, part := range partitions() {
			var err error
			if c.release.enableTriggerByParent {
				err = c.enableDisableTrigger(part, "", trig.OID, mode, skipSystem, recurse)
			} else {
				err = c.enableDisableTrigger(part, trig.Name, 0, mode, skipSystem, recurse)
			}
			if err != nil {
				return err
			}
		}
	}
	if name != "" && !found {
		return errUndefinedTrigger(name, rel.Name)
	}
	if name != "" || parent != 0 || skipSystem {
		return nil
	}
	for _, con := range c.consByRel[rel.OID] {
		if !deferrableKeyTrigger(con) {
			continue
		}
		con.TriggerEnabled = mode
		// Each partition's key checks its rows with a trigger of its own,
		// named for its OID, which a search by name does not find.
		if parts := partitions(); len(parts) > 0 && !c.release.enableTriggerByParent {
			trigName := "Unique_ConstraintTrigger"
			if con.Type == ConstraintPK {
				trigName = "PK_ConstraintTrigger"
			}
			return errUndefinedTrigger(trigName, parts[0].Name)
		}
	}
	return nil
}

// deferrableKeyTrigger reports whether con checks its rows with an
// internal trigger after each insert and update: a deferrable primary key,
// unique or exclusion constraint.
//
// pg: src/backend/catalog/index.c — index_constraint_create
func deferrableKeyTrigger(con *Constraint) bool {
	return con.Deferrable && (con.Type == ConstraintPK || con.Type == ConstraintUnique || con.Type == ConstraintExclude)
}

// atValidateConstraint marks a foreign key or CHECK constraint validated. A
// CHECK is validated on every descendant first, which ONLY refuses.
// (validateNotNullConstraint validates a not-null constraint.)
//
// pg: src/backend/commands/tablecmds.c — ATExecValidateConstraint, QueueCheckConstraintValidation
func (c *Catalog) atValidateConstraint(rel *Relation, conName string, recurse, recursing bool) error {
	con := c.constraintNamed(rel, conName)
	if con == nil {
		return errUndefinedObject("constraint", conName)
	}
	if con.Type != ConstraintFK && con.Type != ConstraintCheck {
		if c.release.notNullConstraints {
			return &Error{Code: CodeWrongObjectType,
				Message: fmt.Sprintf("cannot validate constraint %q of relation %q", conName, rel.Name)}
		}
		return &Error{Code: CodeWrongObjectType,
			Message: fmt.Sprintf("constraint %q of relation %q is not a foreign key or check constraint", conName, rel.Name)}
	}
	if con.NotEnforced {
		return &Error{Code: CodeObjectNotInPrerequisiteState, Message: "cannot validate NOT ENFORCED constraint"}
	}
	if con.Validated {
		return nil
	}
	if con.Type == ConstraintCheck && !recursing && !con.ConNoInherit {
		for _, inh := range c.findAllInheritors(rel) {
			if !recurse {
				return &Error{Code: CodeInvalidTableDefinition, Message: "constraint must be validated on child tables too"}
			}
			if err := c.atValidateConstraint(inh.rel, conName, false, true); err != nil {
				return err
			}
		}
	}
	con.Validated = true
	return nil
}

// atExecAttachPartition attaches a partition to a partitioned table.
//
// pg: src/backend/commands/tablecmds.c — ATExecAttachPartition
func (c *Catalog) atExecAttachPartition(schema *Schema, parent *Relation, pc *nodes.PartitionCmd) error {
	if parent.PartitionInfo == nil {
		return errInvalidObjectDefinition(fmt.Sprintf("table %q is not partitioned", parent.Name))
	}
	if pc.Name == nil {
		return errInvalidParameterValue("ATTACH PARTITION requires a partition name")
	}
	// Parse analysis transforms the bound before the partition is opened.
	// pg: src/backend/parser/parse_utilcmd.c — transformPartitionCmd
	var bound *PartitionBound
	if pc.Bound != nil {
		var err error
		if bound, err = c.newPartitionBound(parent, pc.Bound); err != nil {
			return err
		}
	}

	_, part, err := c.findRelation(pc.Name.Schemaname, pc.Name.Relname)
	if err != nil {
		return err
	}
	if err := c.checkAttachSource(part); err != nil {
		return err
	}

	// Circular inheritance check (including attaching a table to itself).
	// pg: src/backend/commands/tablecmds.c — ATExecAttachPartition
	if part.OID == parent.OID || c.isAncestor(parent.OID, part.OID) {
		return &Error{
			Code:    CodeDuplicateTable,
			Message: "circular inheritance not allowed",
		}
	}
	// A partition is temporary exactly when its parent is.
	// pg: src/backend/commands/tablecmds.c — ATExecAttachPartition
	if parent.Persistence != 't' && part.Persistence == 't' {
		return &Error{Code: CodeWrongObjectType,
			Message: fmt.Sprintf("cannot attach a temporary relation as partition of permanent relation %q", parent.Name)}
	}
	if parent.Persistence == 't' && part.Persistence != 't' {
		return &Error{Code: CodeWrongObjectType,
			Message: fmt.Sprintf("cannot attach a permanent relation as partition of temporary relation %q", parent.Name)}
	}

	// The partition may hold only its parent's columns, and no row trigger
	// with transition tables; its bound must leave room for the parent's
	// other partitions. Then CreateInheritance holds its columns to the
	// parent's (MergeAttributesIntoExisting) and its constraints
	// (MergeConstraintsIntoExisting).
	// pg: src/backend/commands/tablecmds.c — ATExecAttachPartition, CreateInheritance
	if err := c.checkAttachPartitionColumns(parent, part); err != nil {
		return err
	}
	if err := c.checkAttachTriggers(part); err != nil {
		return err
	}
	if err := c.checkNewPartitionBound(part.Name, parent, part.OID, bound); err != nil {
		return err
	}
	if err := c.checkAttachColumns(parent, part); err != nil {
		return err
	}
	if err := c.checkNotNullMerge(parent, part); err != nil {
		return err
	}
	if err := c.checkMergeCheckConstraints(parent, part); err != nil {
		return err
	}

	if err := c.checkAttachClones(parent, part); err != nil {
		return err
	}

	if bound != nil {
		part.PartitionBound = bound
	}
	part.PartitionOf = parent.OID
	part.InhParents = []uint32{parent.OID}
	part.InhCount = 1

	// Record inheritance entry.
	c.inhEntries = append(c.inhEntries, InhEntry{
		InhRelID:  part.OID,
		InhParent: parent.OID,
		InhSeqNo:  1,
	})

	// Record auto-dependency (partition auto-dropped with parent).
	c.recordDependency('r', part.OID, 0, 'r', parent.OID, 0, DepAuto)

	// The partition's CHECKs of its parent's names now come from the
	// parent alone.
	// pg: src/backend/commands/tablecmds.c — MergeConstraintsIntoExisting
	for _, pcon := range c.inheritableChecks(parent) {
		if con := c.checkConstraintNamed(part, pcon.Name); con != nil {
			con.ConInhCount++
			con.ConIsLocal = false
		}
	}

	// Merge parent's PG 18 cataloged NOT NULL constraints before cloning PK
	// indexes so a partition column inherits the parent relationship once
	// (ConIsLocal=false, ConInhCount=1).
	// pg: src/backend/commands/tablecmds.c — MergeConstraintsIntoExisting (partition merge)
	if c.release.notNullConstraints {
		for _, pcol := range parent.Columns {
			if !pcol.NotNull {
				continue
			}
			if ci, ok := part.colByName[pcol.Name]; ok {
				partCol := part.Columns[ci]
				partCol.NotNull = true
				var existing *Constraint
				for _, con := range c.consByRel[part.OID] {
					if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == partCol.AttNum {
						existing = con
						break
					}
				}
				if existing != nil {
					existing.ConIsLocal = false
					existing.ConInhCount = 1
				} else {
					conName := ""
					if parentName := c.notNullConstraintName(parent, pcol.AttNum); parentName != "" && c.checkConstraintNameFree(part.OID, parentName) == nil {
						conName = parentName
					}
					_ = c.ensureNotNullConstraintWithInh(part.Schema, part, partCol, conName, false, 1)
				}
			}
		}
	}

	// Each column now comes from the parent, and from nowhere else.
	// pg: src/backend/commands/tablecmds.c:18309 (REL_18_7) — MergeAttributesIntoExisting
	for _, pcol := range parent.Columns {
		if ci, ok := part.colByName[pcol.Name]; ok {
			part.Columns[ci].InhCount++
			part.Columns[ci].IsLocal = false
		}
	}

	// The partition's matching indexes and foreign keys become copies of the
	// parent's, and it gets a copy of each the parent has that it lacks.
	// pg: src/backend/commands/tablecmds.c:21204 (REL_18_7) — ATExecAttachPartition
	if err := c.cloneIndexesToPartition(parent, part, true); err != nil {
		return err
	}
	if err := c.cloneRowTriggersToPartition(parent, part); err != nil {
		return err
	}
	return c.cloneForeignKeysToPartition(parent, part)
}

// atExecDetachPartition detaches a partition from a partitioned table.
//
// pg: src/backend/commands/tablecmds.c — ATExecDetachPartition
func (c *Catalog) atExecDetachPartition(parent *Relation, pc *nodes.PartitionCmd) error {
	if parent.PartitionInfo == nil {
		return errInvalidObjectDefinition(fmt.Sprintf("table %q is not partitioned", parent.Name))
	}
	if pc.Name == nil {
		return errInvalidParameterValue("DETACH PARTITION requires a partition name")
	}
	// A default partition's constraint would change under a concurrent
	// detach.
	// pg: src/backend/commands/tablecmds.c — ATExecDetachPartition
	if pc.Concurrent {
		for _, oid := range c.findPartitionChildRelations(parent.OID) {
			if p := c.relationByOID[oid]; p != nil && p.PartitionBound != nil && p.PartitionBound.IsDefault {
				return &Error{Code: CodeObjectNotInPrerequisiteState, Message: "cannot detach partitions concurrently when a default partition exists"}
			}
		}
	}

	_, part, err := c.findRelation(pc.Name.Schemaname, pc.Name.Relname)
	if err != nil {
		return err
	}
	if err := openTable(part); err != nil {
		return err
	}

	if part.PartitionOf != parent.OID {
		return &Error{
			Code:    CodeUndefinedTable,
			Message: fmt.Sprintf("relation %q is not a partition of relation %q", part.Name, parent.Name),
		}
	}
	if pc.Concurrent {
		if err := c.checkDetachConstraint(parent, part); err != nil {
			return err
		}
		if err := c.addDetachConstraint(parent, part); err != nil {
			return err
		}
	}

	// Clear partition info and parent links on cloned indexes, constraints, and triggers.
	part.PartitionBound = nil
	part.PartitionOf = 0
	part.InhParents = nil
	part.InhCount = 0
	for _, idx := range c.indexesByRel[part.OID] {
		if parentIdx := c.indexes[idx.ParentIndexOID]; parentIdx != nil && parentIdx.RelOID == parent.OID {
			idx.ParentIndexOID = 0
		}
	}
	// The detached partition's CHECKs of its parent's names are its own
	// once no other parent passes them on.
	// pg: src/backend/commands/tablecmds.c — RemoveInheritance
	for _, pcon := range c.inheritableChecks(parent) {
		if con := c.checkConstraintNamed(part, pcon.Name); con != nil && con.ConInhCount > 0 {
			con.ConInhCount--
			if con.ConInhCount == 0 {
				con.ConIsLocal = true
			}
		}
	}
	for _, con := range c.consByRel[part.OID] {
		if parentCon := c.constraints[con.ConParentID]; parentCon != nil && parentCon.RelOID == parent.OID {
			// The detached partition's copy is its own.
			// pg: src/backend/commands/tablecmds.c — DetachPartitionFinalize
			con.ConParentID = 0
			con.ConIsLocal = true
			con.ConInhCount = 0
		}
		if con.Type == ConstraintNotNull && con.ConInhCount > 0 {
			con.ConIsLocal = true
			con.ConInhCount = 0
		}
	}
	// Remove row triggers cloned from the detached parent.
	// pg: src/backend/commands/tablecmds.c — DetachPartitionFinalize (RemoveTriggerById)
	var clonedTrigs []*Trigger
	for _, trig := range c.triggersByRel[part.OID] {
		if parentTrig := c.triggers[trig.ParentTriggerOID]; parentTrig != nil && parentTrig.RelOID == parent.OID {
			clonedTrigs = append(clonedTrigs, trig)
		}
	}
	for _, trig := range clonedTrigs {
		c.removeTrigger(trig)
	}

	// The parent's columns are the detached table's own.
	// pg: src/backend/commands/tablecmds.c:18735 (REL_18_7) — RemoveInheritance
	for _, pcol := range parent.Columns {
		if ci, ok := part.colByName[pcol.Name]; ok && part.Columns[ci].InhCount > 0 {
			part.Columns[ci].InhCount--
			if part.Columns[ci].InhCount == 0 {
				part.Columns[ci].IsLocal = true
			}
		}
	}

	// Remove inheritance entry between part and parent.
	nInh := 0
	for _, e := range c.inhEntries {
		if e.InhRelID == part.OID && e.InhParent == parent.OID {
			continue
		}
		c.inhEntries[nInh] = e
		nInh++
	}
	c.inhEntries = c.inhEntries[:nInh]

	// Remove only the partition-to-parent relation dependency (preserve column/type/AM deps).
	nDep := 0
	for _, d := range c.deps {
		if d.ObjType == 'r' && d.ObjOID == part.OID && d.RefType == 'r' && d.RefOID == parent.OID {
			continue
		}
		c.deps[nDep] = d
		nDep++
	}
	c.deps = c.deps[:nDep]

	return nil
}

// atExecDetachPartitionFinalize handles ALTER TABLE ... DETACH PARTITION ... FINALIZE.
// PostgreSQL looks up the named child relation and verifies it is a partition
// of parent (reporting 42P01 when not) before detaching.
//
// pg: src/backend/commands/tablecmds.c — ATExecDetachPartitionFinalize
func (c *Catalog) atExecDetachPartitionFinalize(parent *Relation, pc *nodes.PartitionCmd) error {
	if pc.Name == nil {
		return errInvalidParameterValue("DETACH PARTITION requires a partition name")
	}
	_, part, err := c.findRelation(pc.Name.Schemaname, pc.Name.Relname)
	if err != nil {
		return err
	}
	// pg: src/backend/commands/tablecmds.c — ATExecDetachPartitionFinalize (table_openrv)
	if err := openTable(part); err != nil {
		return err
	}
	if parent.PartitionInfo == nil || part.PartitionOf != parent.OID {
		return &Error{
			Code:    CodeUndefinedTable,
			Message: fmt.Sprintf("relation %q is not a partition of relation %q", part.Name, parent.Name),
		}
	}
	return c.atExecDetachPartition(parent, pc)
}

// renumberColumns rebuilds attnums and colByName after a column removal.
func (c *Catalog) renumberColumns(rel *Relation) {
	rel.colByName = make(map[string]int, len(rel.Columns))
	for i, col := range rel.Columns {
		col.AttNum = int16(i + 1)
		rel.colByName[col.Name] = i
	}
}

// checkChildColumnDrops refuses a DROP COLUMN that a descendant of rel would
// refuse: the descendant's column has no other parent or local definition,
// so it goes too, and it is in the descendant's partition key, or something
// depends on it and there is no CASCADE.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropColumn deletes the
// column of every child within the same statement
func (c *Catalog) checkChildColumnDrops(rel *Relation, colName string, cascade bool) error {
	for _, childOID := range c.findChildRelations(rel.OID) {
		child := c.relationByOID[childOID]
		if child == nil {
			continue
		}
		idx, ok := child.colByName[colName]
		if !ok {
			continue
		}
		col := child.Columns[idx]
		if col.InhCount > 1 || col.InhCount == 1 && col.IsLocal {
			continue
		}
		if err := checkNotPartitionKey(child, col); err != nil {
			return err
		}
		if !cascade && hasNormalDependent(c.relationDependents(child.OID, col.AttNum)) {
			return errDependentObjects("column", colName)
		}
		if err := c.checkChildColumnDrops(child, colName, cascade); err != nil {
			return err
		}
	}
	return nil
}

// checkNotPartitionKey refuses dropping a column of rel's partition key.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropColumn (has_partition_attrs)
func checkNotPartitionKey(rel *Relation, col *Column) error {
	if rel.PartitionInfo == nil {
		return nil
	}
	for _, keyAttNum := range rel.PartitionInfo.KeyAttNums {
		if keyAttNum == col.AttNum {
			return &Error{
				Code:    CodeInvalidTableDefinition,
				Message: fmt.Sprintf("cannot drop column %q because it is part of the partition key of relation %q", col.Name, rel.Name),
			}
		}
	}
	return nil
}

// shiftAttnumsAfterDrop moves the stored references to the columns that
// followed the dropped column attnum down by one, as renumberColumns moved
// the columns. PostgreSQL keeps a dropped column's attnum and renumbers
// nothing; the catalog compacts Columns instead, so every attnum it keeps
// for the relation (dependency entries, constraint and index keys, owned
// sequences, trigger columns, the partition key, column comments) must move
// with it. The dropped column's own comment goes with it.
//
// Slices are replaced rather than edited in place: a constraint cloned to a
// partition shares its parent's slices.
func (c *Catalog) shiftAttnumsAfterDrop(rel *Relation, attnum int16) {
	shift := func(a int16) int16 {
		if a > attnum {
			return a - 1
		}
		return a
	}
	shiftAll := func(as []int16) []int16 {
		if as == nil {
			return nil
		}
		out := make([]int16, len(as))
		for i, a := range as {
			out[i] = shift(a)
		}
		return out
	}

	// The dropped column's own entries go: those of its generation
	// expression, and any left on it after its dependents were dropped.
	n := 0
	for _, d := range c.deps {
		if d.ObjType == 'r' && d.ObjOID == rel.OID && d.ObjSubID == int32(attnum) ||
			d.RefType == 'r' && d.RefOID == rel.OID && d.RefSubID == int32(attnum) {
			continue
		}
		if d.RefType == 'r' && d.RefOID == rel.OID && d.RefSubID > int32(attnum) {
			d.RefSubID--
		}
		if d.ObjType == 'r' && d.ObjOID == rel.OID && d.ObjSubID > int32(attnum) {
			d.ObjSubID--
		}
		c.deps[n] = d
		n++
	}
	c.deps = c.deps[:n]
	for _, con := range c.consByRel[rel.OID] {
		con.Columns = shiftAll(con.Columns)
		con.IncludeColumns = shiftAll(con.IncludeColumns)
		con.FKDelSetCols = shiftAll(con.FKDelSetCols)
	}
	for _, con := range c.constraints {
		if con.Type == ConstraintFK && con.FRelOID == rel.OID {
			con.FColumns = shiftAll(con.FColumns)
		}
	}
	for _, idx := range c.indexesByRel[rel.OID] {
		idx.Columns = shiftAll(idx.Columns)
	}
	for _, seq := range c.sequenceByOID {
		if seq.OwnerRelOID == rel.OID {
			seq.OwnerAttNum = shift(seq.OwnerAttNum)
		}
	}
	for _, trig := range c.triggersByRel[rel.OID] {
		trig.Columns = shiftAll(trig.Columns)
	}
	rel.droppedAttNums = append(slices.Clip(rel.droppedAttNums), attnum)
	if rel.PartitionInfo != nil {
		rel.PartitionInfo.KeyAttNums = shiftAll(rel.PartitionInfo.KeyAttNums)
	}

	moved := make(map[commentKey]string)
	for k, text := range c.comments {
		if k.ObjType != 'r' || k.ObjOID != rel.OID || k.SubID < attnum {
			continue
		}
		delete(c.comments, k)
		if k.SubID > attnum {
			k.SubID--
			moved[k] = text
		}
	}
	for k, text := range moved {
		c.comments[k] = text
	}
}

// ExecAlterObjectSchemaStmt moves an object to a different schema (SET SCHEMA).
//
// pg: src/backend/commands/alter.c — ExecAlterObjectSchemaStmt
// checkSetNamespace refuses to move an object into or out of the temporary
// or the TOAST schema.
//
// pg: src/backend/catalog/namespace.c — CheckSetNamespace
func (c *Catalog) checkSetNamespace(oldSchema, newSchema *Schema) error {
	if c.isTempSchema(oldSchema) || c.isTempSchema(newSchema) {
		return &Error{Code: CodeFeatureNotSupported, Message: "cannot move objects into or out of temporary schemas"}
	}
	if (oldSchema != nil && oldSchema.OID == PGToastNamespace) || newSchema.OID == PGToastNamespace {
		return &Error{Code: CodeFeatureNotSupported, Message: "cannot move objects into or out of TOAST schema"}
	}
	return nil
}

func (c *Catalog) ExecAlterObjectSchemaStmt(stmt *nodes.AlterObjectSchemaStmt) error {
	if nodes.ObjectType(stmt.ObjectType) == nodes.OBJECT_EXTENSION {
		return c.alterExtensionNamespace(stmt)
	}
	// pg: src/backend/commands/tablecmds.c — AlterTableNamespace, RangeVarCallbackForAlterRelation
	switch stmt.ObjectType {
	case nodes.OBJECT_TABLE, nodes.OBJECT_VIEW, nodes.OBJECT_MATVIEW, nodes.OBJECT_SEQUENCE, nodes.OBJECT_FOREIGN_TABLE:
		if stmt.Relation != nil && c.protectedSystemCatalog(stmt.Relation.Schemaname, stmt.Relation.Relname) {
			return errSystemCatalog(stmt.Relation.Relname)
		}
	}
	// PostgreSQL resolves the object and checks its kind before it reads the
	// target schema, and IF EXISTS skips a missing object before either. So
	// ALTER SEQUENCE on a table is 42809, not "schema does not exist".
	skip, err := c.checkSchemaMoveObject(stmt)
	if err != nil {
		return err
	}
	if skip {
		return nil
	}

	// The target is looked up as a schema to create in, so pg_temp makes the
	// session's temporary schema, into which nothing moves.
	// pg: src/backend/catalog/namespace.c — LookupCreationNamespace
	newSchema, err := c.creationSchema(stmt.Newschema)
	if err != nil {
		return err
	}

	switch stmt.ObjectType {
	case nodes.OBJECT_TABLE, nodes.OBJECT_VIEW, nodes.OBJECT_MATVIEW, nodes.OBJECT_SEQUENCE, nodes.OBJECT_FOREIGN_TABLE:
		return c.alterRelationNamespace(stmt, newSchema)
	case nodes.OBJECT_FUNCTION, nodes.OBJECT_PROCEDURE, nodes.OBJECT_ROUTINE, nodes.OBJECT_AGGREGATE:
		// checkSchemaMoveObject resolved the routine and gave the notices
		// of a %TYPE argument, which PostgreSQL gives once: those of the
		// move's own lookup are dropped.
		notices := len(c.warnings)
		err := c.alterFunctionNamespace(stmt, newSchema)
		if len(c.warnings) > notices {
			c.warnings = c.warnings[:notices]
		}
		return err
	case nodes.OBJECT_TYPE, nodes.OBJECT_DOMAIN:
		return c.alterTypeNamespace(stmt, newSchema)
	case nodes.OBJECT_OPERATOR:
		return c.alterOperatorNamespace(stmt, newSchema)
	case nodes.OBJECT_OPCLASS:
		return c.alterOpClassNamespace(stmt, newSchema)
	case nodes.OBJECT_OPFAMILY:
		return c.alterOpFamilyNamespace(stmt, newSchema)
	case nodes.OBJECT_COLLATION:
		return c.alterCollationNamespace(stmt, newSchema)
	case nodes.OBJECT_TSCONFIGURATION, nodes.OBJECT_TSDICTIONARY, nodes.OBJECT_TSPARSER, nodes.OBJECT_TSTEMPLATE,
		nodes.OBJECT_CONVERSION:
		return c.alterNsObjectNamespace(stmt, newSchema)
	default:
		// The catalog keeps no object of the other kinds, so it checks only
		// the target of the move.
		if c.isTempSchema(newSchema) {
			return &Error{Code: CodeFeatureNotSupported, Message: "cannot move objects into or out of temporary schemas"}
		}
		return nil
	}
}

// checkUnkeptObjectSchema refuses the qualified name of extended statistics,
// which the catalog does not keep, when the schema it gives does not exist.
// The lookup resolves that schema before anything else, and it is the one
// part of the name the catalog can judge: whether the object exists it
// cannot tell, as Bytebase's metadata may not hold it.
//
// pg: src/backend/catalog/namespace.c — get_statistics_object_oid, LookupExplicitNamespace
func (c *Catalog) checkUnkeptObjectSchema(object nodes.Node) error {
	names, ok := object.(*nodes.List)
	if !ok {
		return nil
	}
	if schemaName, _ := qualifiedName(names); schemaName != "" {
		if _, err := c.resolveTargetSchema(schemaName); err != nil {
			return err
		}
	}
	return nil
}

// checkSchemaMoveObject resolves the object a SET SCHEMA moves and checks
// that its kind is the one the statement names. A missing object under IF
// EXISTS skips the whole statement, before the target schema is read.
// refuseOwnedSequenceMove refuses to move a sequence a column owns, by
// OWNED BY, a serial or an identity, on its own: it moves with its table.
// The check comes before the target schema is looked up.
//
// pg: src/backend/commands/tablecmds.c — AlterTableNamespace (sequenceIsOwned)
func (c *Catalog) refuseOwnedSequenceMove(seq *Sequence) error {
	if seq.OwnerRelOID == 0 {
		return nil
	}
	return &Error{Code: CodeFeatureNotSupported, Message: "cannot move an owned sequence into another schema"}
}

func (c *Catalog) checkSchemaMoveObject(stmt *nodes.AlterObjectSchemaStmt) (skip bool, err error) {
	var schemaName, name string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		name = stmt.Relation.Relname
	}
	switch stmt.ObjectType {
	case nodes.OBJECT_SEQUENCE:
		seq, err := c.findSequence(schemaName, name)
		if err != nil {
			if stmt.MissingOk && missingObject(err) {
				return true, nil
			}
			return false, err
		}
		return false, c.refuseOwnedSequenceMove(seq)
	case nodes.OBJECT_TABLE, nodes.OBJECT_VIEW, nodes.OBJECT_MATVIEW, nodes.OBJECT_FOREIGN_TABLE:
		_, rel, err := c.findRelation(schemaName, name)
		if err != nil {
			if stmt.MissingOk && missingObject(err) {
				return true, nil
			}
			// ALTER TABLE ... SET SCHEMA also operates on sequences.
			if stmt.ObjectType == nodes.OBJECT_TABLE {
				var refusal *Error
				if errors.As(err, &refusal) && refusal.Code == CodeWrongObjectType {
					if seq, seqErr := c.findSequence(schemaName, name); seqErr == nil {
						return false, c.refuseOwnedSequenceMove(seq)
					}
				}
			}
			return false, err
		}
		switch stmt.ObjectType {
		case nodes.OBJECT_TABLE:
			if rel.RelKind != 'r' && rel.RelKind != 'p' && rel.RelKind != 'f' && rel.RelKind != 'v' && rel.RelKind != 'm' {
				return false, errWrongObjectType(name, "a table")
			}
		case nodes.OBJECT_VIEW:
			if rel.RelKind != 'v' {
				return false, errWrongObjectType(name, "a view")
			}
		case nodes.OBJECT_MATVIEW:
			if rel.RelKind != 'm' {
				return false, errWrongObjectType(name, "a materialized view")
			}
		case nodes.OBJECT_FOREIGN_TABLE:
			if rel.RelKind != 'f' {
				return false, errWrongObjectType(name, "a foreign table")
			}
		}
	case nodes.OBJECT_FUNCTION, nodes.OBJECT_PROCEDURE, nodes.OBJECT_ROUTINE, nodes.OBJECT_AGGREGATE:
		if owa, ok := stmt.Object.(*nodes.ObjectWithArgs); ok {
			if _, _, _, err := c.resolveRoutineTarget(stmt.ObjectType, owa); err != nil {
				if stmt.MissingOk && missingObject(err) {
					return true, nil
				}
				if c.snapshotLacksAggregate(stmt.ObjectType, owa, err) {
					return false, nil
				}
				return false, err
			}
		}
	case nodes.OBJECT_TYPE, nodes.OBJECT_DOMAIN:
		sName, tName := extractObjectName(stmt.Object)
		var bt *BuiltinType
		if sName != "" {
			s, err := c.resolveTargetSchema(sName)
			if err != nil {
				if stmt.MissingOk && missingObject(err) {
					return true, nil
				}
				return false, err
			}
			bt = c.namedType(s.OID, tName)
		} else {
			for _, nsOID := range c.searchPathWithCatalog() {
				if found := c.namedType(nsOID, tName); found != nil {
					bt = found
					break
				}
			}
		}
		if bt == nil {
			if c.sequenceRowType(sName, tName) != nil {
				return false, errSequenceRowType(tName, stmt.ObjectType)
			}
			if stmt.MissingOk {
				return true, nil
			}
			return false, errUndefinedType(tName)
		}
		// pg: src/backend/parser/parse_type.c — typenameTypeId
		if c.refusedShell(bt) {
			return false, &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("type \"%s\" is only a shell", writtenName(sName, tName))}
		}
		if stmt.ObjectType == nodes.OBJECT_DOMAIN && bt.Type != 'd' {
			return false, errWrongObjectType(tName, "a domain")
		}
	case nodes.OBJECT_OPERATOR:
		if owa, ok := stmt.Object.(*nodes.ObjectWithArgs); ok {
			if _, err := c.lookupOperWithArgs(owa); err != nil {
				if stmt.MissingOk && missingObject(err) {
					return true, nil
				}
				if opSchema, _ := qualifiedName(owa.Objname); c.snapshotLacks(err, opSchema) {
					return false, nil
				}
				return false, err
			}
		}
	case nodes.OBJECT_OPCLASS:
		amName, opcSchema, opcName := extractOpClassObject(stmt.Object)
		am, err := c.lookupIndexAccessMethod(amName)
		if err != nil {
			if c.snapshotLacks(err, opcSchema) {
				return false, nil
			}
			return false, err
		}
		if _, err := c.lookupOpClass(am, opcSchema, opcName); err != nil {
			if stmt.MissingOk && missingObject(err) {
				return true, nil
			}
			if c.snapshotLacks(err, opcSchema) {
				return false, nil
			}
			return false, err
		}
	case nodes.OBJECT_OPFAMILY:
		amName, famSchema, famName := extractOpClassObject(stmt.Object)
		am, err := c.lookupIndexAccessMethod(amName)
		if err != nil {
			if c.snapshotLacks(err, famSchema) {
				return false, nil
			}
			return false, err
		}
		if _, err := c.lookupOpFamily(am, famSchema, famName); err != nil {
			if stmt.MissingOk && missingObject(err) {
				return true, nil
			}
			if c.snapshotLacks(err, famSchema) {
				return false, nil
			}
			return false, err
		}
	case nodes.OBJECT_COLLATION:
		if _, _, err := c.lookupUserCollation(stmt.Object); err != nil {
			if stmt.MissingOk && missingObject(err) {
				return true, nil
			}
			if collSchema, _ := extractObjectName(stmt.Object); c.snapshotLacks(err, collSchema) {
				return false, nil
			}
			return false, err
		}
	case nodes.OBJECT_TSCONFIGURATION, nodes.OBJECT_TSDICTIONARY, nodes.OBJECT_TSPARSER, nodes.OBJECT_TSTEMPLATE,
		nodes.OBJECT_CONVERSION:
		// The grammar takes no IF EXISTS here.
		_, err := c.lookupNsObjectOrUnknown(stmt.ObjectType, nsObjectNames(stmt.Object))
		return false, err
	case nodes.OBJECT_STATISTIC_EXT:
		// The grammar takes no IF EXISTS here.
		// pg: src/backend/commands/alter.c — ExecAlterObjectSchemaStmt
		return false, c.checkUnkeptObjectSchema(stmt.Object)
	}
	return false, nil
}

func (c *Catalog) renameCollation(stmt *nodes.RenameStmt) error {
	schema, uc, err := c.lookupUserCollation(stmt.Object)
	if err != nil {
		if stmt.MissingOk && missingObject(err) {
			return nil
		}
		// A snapshot holds no collation; a new name the catalog holds in the
		// schema the name gives refuses the rename all the same.
		if collSchema, _ := extractObjectName(stmt.Object); c.snapshotLacks(err, collSchema) {
			if s := c.schemaByName[collSchema]; s != nil && s.Collations[stmt.Newname] != nil {
				return errDuplicateObject("collation", stmt.Newname)
			}
			return nil
		}
		return err
	}
	if schema == nil || uc == nil {
		return nil
	}
	if stmt.Newname != uc.Name && (schema.Collations[stmt.Newname] != nil || (schema.OID == PGCatalogNamespace && isBuiltinCollationName(stmt.Newname))) {
		return errDuplicateObject("collation", stmt.Newname)
	}
	oldName := uc.Name
	delete(schema.Collations, oldName)
	uc.Name = stmt.Newname
	schema.Collations[stmt.Newname] = uc
	c.syncRenamedUserCollationRefs(uc.OID, schema.Name, stmt.Newname)
	return nil
}

func (c *Catalog) alterCollationNamespace(stmt *nodes.AlterObjectSchemaStmt, newSchema *Schema) error {
	oldSchema, uc, err := c.lookupUserCollation(stmt.Object)
	if err != nil {
		if stmt.MissingOk && missingObject(err) {
			return nil
		}
		// A snapshot holds no collation; the schema it moves to is checked
		// all the same, and one of its name there refuses the move.
		if collSchema, collName := extractObjectName(stmt.Object); c.snapshotLacks(err, collSchema) {
			if err := c.checkSetNamespace(nil, newSchema); err != nil {
				return err
			}
			if newSchema.Collations[collName] != nil {
				return errDuplicateObject("collation", collName)
			}
			return nil
		}
		return err
	}
	if oldSchema == nil || uc == nil || oldSchema.OID == newSchema.OID {
		return nil
	}
	// pg: src/backend/commands/alter.c — AlterObjectNamespace_internal
	if err := c.checkSetNamespace(oldSchema, newSchema); err != nil {
		return err
	}
	if (newSchema.Collations != nil && newSchema.Collations[uc.Name] != nil) || (newSchema.OID == PGCatalogNamespace && isBuiltinCollationName(uc.Name)) {
		return errDuplicateObject("collation", uc.Name)
	}
	if newSchema.Collations == nil {
		newSchema.Collations = make(map[string]*UserCollation)
	}
	delete(oldSchema.Collations, uc.Name)
	newSchema.Collations[uc.Name] = uc
	c.syncRenamedUserCollationRefs(uc.OID, newSchema.Name, uc.Name)
	return nil
}

func (c *Catalog) syncRenamedUserCollationRefs(collOID uint32, schemaName, collName string) {
	qualSchema := ""
	if schemaName != "public" && schemaName != "pg_catalog" {
		qualSchema = schemaName
	}
	for _, rel := range c.relationByOID {
		for _, col := range rel.Columns {
			if col.UserCollationOID == collOID {
				col.CollationSchema = qualSchema
				col.CollationName = collName
			}
		}
	}
	for _, dt := range c.domainTypes {
		if dt != nil && dt.UserCollationOID == collOID {
			dt.CollationName = collName
		}
	}
	for _, rt := range c.rangeTypes {
		if rt != nil && rt.UserCollationOID == collOID {
			rt.CollationSchema = qualSchema
			rt.CollationName = collName
		}
	}
	var collParts []string
	if qualSchema != "" {
		collParts = []string{qualSchema, collName}
	} else {
		collParts = []string{collName}
	}
	for _, idx := range c.indexes {
		if idx == nil {
			continue
		}
		for i, uid := range idx.UserCollationOIDs {
			if uid == collOID && i < len(idx.Collations) {
				idx.Collations[i] = slices.Clone(collParts)
			}
		}
		if rel := c.relationByOID[idx.RelOID]; rel != nil {
			if len(idx.AnalyzedExprs) > 0 && len(idx.AnalyzedExprs) == len(idx.Exprs) {
				rte := c.buildRelationRTE(rel)
				for i, ae := range idx.AnalyzedExprs {
					if ae != nil {
						idx.Exprs[i] = c.DeparseExpr(ae, []*RangeTableEntry{rte}, true)
					}
				}
			}
			if idx.AnalyzedWhere != nil {
				rte := c.buildRelationRTE(rel)
				idx.WhereClause = c.DeparseExpr(idx.AnalyzedWhere, []*RangeTableEntry{rte}, true)
			}
		}
	}
}

// alterRelationNamespace moves a relation (table/view/matview/sequence) to a new schema.
//
// pg: src/backend/commands/tablecmds.c — AlterTableNamespace
func (c *Catalog) alterRelationNamespace(stmt *nodes.AlterObjectSchemaStmt, newSchema *Schema) error {
	var schemaName, relName string
	if stmt.Relation != nil {
		schemaName = stmt.Relation.Schemaname
		relName = stmt.Relation.Relname
	}

	// Handle sequences (both ALTER SEQUENCE and ALTER TABLE ... SET SCHEMA).
	if stmt.ObjectType == nodes.OBJECT_SEQUENCE || (stmt.ObjectType == nodes.OBJECT_TABLE && c.isSequenceTarget(schemaName, relName)) {
		seq, err := c.findSequence(schemaName, relName)
		if err != nil {
			if stmt.MissingOk && missingObject(err) {
				return nil
			}
			return err
		}
		if err := c.checkSetNamespace(seq.Schema, newSchema); err != nil {
			return err
		}
		if seq.Schema.OID == newSchema.OID {
			return nil
		}
		if _, exists := relationNamespaceKind(newSchema, seq.Name); exists {
			return errDuplicateTable(seq.Name)
		}
		// Before 14 the sequence's row type moves with it.
		// pg: src/backend/commands/typecmds.c (REL_13_23) — AlterTypeNamespaceInternal
		if c.release.sequenceRowTypes && c.typeByName[typeKey{ns: newSchema.OID, name: seq.Name}] != nil {
			return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("type %q already exists in schema %q", seq.Name, newSchema.Name)}
		}
		delete(seq.Schema.Sequences, seq.Name)
		newSchema.Sequences[seq.Name] = seq
		seq.Schema = newSchema
		return nil
	}

	oldSchema, rel, err := c.findRelation(schemaName, relName)
	if err != nil {
		if stmt.MissingOk && missingObject(err) {
			return nil
		}
		return err
	}
	// pg: src/backend/commands/tablecmds.c — AlterTableNamespace
	if err := c.checkSetNamespace(oldSchema, newSchema); err != nil {
		return err
	}
	if oldSchema.OID == newSchema.OID {
		return nil
	}

	// Preflight relation, row/array types, indexes, and owned sequences in target schema.
	if _, exists := relationNamespaceKind(newSchema, rel.Name); exists {
		return errDuplicateTable(rel.Name)
	}
	if rel.RowTypeOID != 0 && c.typeByName[typeKey{ns: newSchema.OID, name: rel.Name}] != nil {
		return errDuplicateObject("type", rel.Name)
	}
	for _, idx := range c.indexesByRel[rel.OID] {
		if idx.Schema == oldSchema {
			if _, exists := relationNamespaceKind(newSchema, idx.Name); exists {
				return errDuplicateTable(idx.Name)
			}
		}
	}
	var ownedSeqs []*Sequence
	for _, seq := range c.sequenceByOID {
		if seq.OwnerRelOID == rel.OID && seq.Schema == oldSchema {
			if _, exists := relationNamespaceKind(newSchema, seq.Name); exists {
				return errDuplicateTable(seq.Name)
			}
			ownedSeqs = append(ownedSeqs, seq)
		}
	}
	if rel.ArrayOID != 0 {
		if at := c.typeByOID[rel.ArrayOID]; at != nil {
			if err := c.ensureArrayTypeNameFree(newSchema.OID, at.TypeName); err != nil {
				return err
			}
		}
	}

	// Move relation.
	delete(oldSchema.Relations, rel.Name)
	newSchema.Relations[rel.Name] = rel
	rel.Schema = newSchema

	// Move row type and array type namespace.
	if rt := c.ownType(c.typeByOID[rel.RowTypeOID]); rt != nil {
		delete(c.typeByName, typeKey{ns: oldSchema.OID, name: rt.TypeName})
		rt.Namespace = newSchema.OID
		c.typeByName[typeKey{ns: newSchema.OID, name: rt.TypeName}] = rt
	}
	if at := c.ownType(c.typeByOID[rel.ArrayOID]); at != nil {
		delete(c.typeByName, typeKey{ns: oldSchema.OID, name: at.TypeName})
		at.Namespace = newSchema.OID
		c.typeByName[typeKey{ns: newSchema.OID, name: at.TypeName}] = at
	}

	// Update constraint namespaces.
	for _, con := range c.consByRel[rel.OID] {
		con.Namespace = newSchema.OID
	}

	// Move indexes.
	for _, idx := range c.indexesByRel[rel.OID] {
		if idx.Schema == oldSchema {
			delete(oldSchema.Indexes, idx.Name)
			newSchema.Indexes[idx.Name] = idx
			idx.Schema = newSchema
		}
	}

	// Move owned sequences.
	for _, seq := range ownedSeqs {
		delete(oldSchema.Sequences, seq.Name)
		newSchema.Sequences[seq.Name] = seq
		seq.Schema = newSchema
	}

	return nil
}

// alterFunctionNamespace moves a routine to a new schema.
//
// pg: src/backend/commands/functioncmds.c — AlterFunctionNamespace
func (c *Catalog) alterFunctionNamespace(stmt *nodes.AlterObjectSchemaStmt, newSchema *Schema) error {
	if owa, ok := stmt.Object.(*nodes.ObjectWithArgs); ok {
		oldSchema, bp, up, err := c.resolveRoutineTarget(stmt.ObjectType, owa)
		if err != nil {
			if stmt.MissingOk && missingObject(err) {
				return nil
			}
			if c.snapshotLacksAggregate(stmt.ObjectType, owa, err) {
				if err := c.checkSetNamespace(nil, newSchema); err != nil {
					return err
				}
				_, name := qualifiedName(owa.Objname)
				return c.checkLackedRoutineFree(owa, name, newSchema)
			}
			return err
		}
		if oldSchema.OID == newSchema.OID {
			return nil
		}
		// pg: src/backend/commands/alter.c — AlterObjectNamespace_internal
		if err := c.checkSetNamespace(oldSchema, newSchema); err != nil {
			return err
		}
		if err := c.isThereFunctionInNamespace(bp.Name, bp.ArgTypes, newSchema); err != nil {
			return err
		}
		if up == nil {
			// A built-in routine is shared by every catalog; what changes
			// on one is not kept.
			return nil
		}
		up.Schema = newSchema
		c.updateFdwRoutineRefs(up.OID, newSchema.Name, up.Name, true)
		c.updateSupportRoutineRefs(up.OID, newSchema.Name, up.Name, true)
		return nil
	}

	schemaName, funcName := extractObjectName(stmt.Object)
	oldSchema, err := c.resolveTargetSchema(schemaName)
	if err != nil {
		if stmt.MissingOk {
			return nil
		}
		return err
	}

	procs := c.findUserProcsByName(oldSchema, funcName)
	if len(procs) == 0 {
		if stmt.MissingOk {
			return nil
		}
		return &Error{Code: CodeUndefinedFunction, Message: fmt.Sprintf("function %s does not exist", funcName)}
	}
	if len(procs) > 1 {
		return errAmbiguousFunction(funcName)
	}
	up := procs[0]
	if oldSchema.OID == newSchema.OID {
		return nil
	}
	if err := c.checkSetNamespace(oldSchema, newSchema); err != nil {
		return err
	}
	bp := c.procByOID[up.OID]
	for _, other := range c.findUserProcsByName(newSchema, up.Name) {
		if other.OID != up.OID && bp != nil && slices.Equal(c.procByOID[other.OID].ArgTypes, bp.ArgTypes) {
			return errDuplicateFunction(up.Name)
		}
	}
	up.Schema = newSchema
	c.updateFdwRoutineRefs(up.OID, newSchema.Name, up.Name, true)
	c.updateSupportRoutineRefs(up.OID, newSchema.Name, up.Name, true)
	return nil
}

// alterTypeNamespace moves a type to a new schema.
//
// pg: src/backend/commands/typecmds.c — AlterTypeNamespace
func (c *Catalog) alterTypeNamespace(stmt *nodes.AlterObjectSchemaStmt, newSchema *Schema) error {
	schemaName, typeName := extractObjectName(stmt.Object)
	var oldSchema *Schema
	var bt *BuiltinType
	if schemaName != "" {
		var err error
		oldSchema, err = c.resolveTargetSchema(schemaName)
		if err != nil {
			if stmt.MissingOk && missingObject(err) {
				return nil
			}
			return err
		}
		bt = c.namedType(oldSchema.OID, typeName)
	} else {
		for _, nsOID := range c.searchPathWithCatalog() {
			if found := c.namedType(nsOID, typeName); found != nil {
				bt = found
				oldSchema = c.schemas[nsOID]
				break
			}
		}
	}
	if bt == nil || oldSchema == nil {
		if c.sequenceRowType(schemaName, typeName) != nil {
			return errSequenceRowType(typeName, stmt.ObjectType)
		}
		if stmt.MissingOk {
			return nil
		}
		return errUndefinedType(typeName)
	}
	if stmt.ObjectType == nodes.OBJECT_DOMAIN && bt.Type != 'd' {
		return errWrongObjectType(typeName, "a domain")
	}
	// An array type moves with its element, never on its own.
	// pg: src/backend/commands/typecmds.c — AlterTypeNamespace_oid
	if c.isImplicitArray(bt) {
		return c.errAlterArrayType(bt)
	}
	// pg: src/backend/commands/typecmds.c — AlterTypeNamespaceInternal
	if oldSchema.OID != newSchema.OID {
		if err := c.checkSetNamespace(oldSchema, newSchema); err != nil {
			return err
		}
		if c.typeByName[typeKey{ns: newSchema.OID, name: typeName}] != nil {
			return &Error{Code: CodeDuplicateObject, Message: fmt.Sprintf("type \"%s\" already exists in schema \"%s\"", typeName, newSchema.Name)}
		}
	}
	// A table's row type moves with its table, even to the schema it is in.
	if c.isTableRowType(bt) {
		return c.errTableRowType(bt)
	}
	if oldSchema.OID == newSchema.OID {
		return nil
	}

	// Check for name conflicts of the composite backing relation.
	if bt.Type == 'c' && bt.RelID != 0 {
		if rel := c.relationByOID[bt.RelID]; rel != nil && rel.Schema == oldSchema {
			if _, exists := relationNamespaceKind(newSchema, rel.Name); exists {
				return errDuplicateTable(rel.Name)
			}
		}
	}
	if bt.Array != 0 {
		if at := c.typeByOID[bt.Array]; at != nil {
			if err := c.ensureArrayTypeNameFree(newSchema.OID, at.TypeName); err != nil {
				return err
			}
		}
	}

	// Move type.
	bt = c.ownType(bt)
	delete(c.typeByName, typeKey{ns: oldSchema.OID, name: typeName})
	bt.Namespace = newSchema.OID
	c.typeByName[typeKey{ns: newSchema.OID, name: typeName}] = bt

	// Move array type.
	if bt.Array != 0 {
		if at := c.ownType(c.typeByOID[bt.Array]); at != nil {
			delete(c.typeByName, typeKey{ns: oldSchema.OID, name: at.TypeName})
			at.Namespace = newSchema.OID
			c.typeByName[typeKey{ns: newSchema.OID, name: at.TypeName}] = at
		}
	}

	// Update range metadata namespace (PostgreSQL keeps the companion multirange
	// in its own namespace until moved explicitly).
	if bt.Type == 'r' {
		if rt := c.rangeTypes[bt.OID]; rt != nil {
			rt.Namespace = newSchema.OID
		}
	}

	// For composite types, move the backing relation too.
	if bt.Type == 'c' && bt.RelID != 0 {
		if rel := c.relationByOID[bt.RelID]; rel != nil && rel.Schema == oldSchema {
			delete(oldSchema.Relations, rel.Name)
			newSchema.Relations[rel.Name] = rel
			rel.Schema = newSchema
			for _, con := range c.consByRel[rel.OID] {
				con.Namespace = newSchema.OID
			}
		}
	}

	return nil
}

// extractObjectName extracts schema and name from an Object node (typically a *nodes.List or *nodes.String).
//
// (pgddl helper)
func extractObjectName(obj nodes.Node) (schema, name string) {
	switch n := obj.(type) {
	case *nodes.List:
		return qualifiedName(n)
	case *nodes.ObjectWithArgs:
		return qualifiedName(n.Objname)
	case *nodes.String:
		return "", n.Str
	default:
		return "", ""
	}
}

// transferACLs moves the grants on an object from its old owner to its new one,
// as PostgreSQL's aclnewowner does in both ACL positions.
func (c *Catalog) transferACLs(objType byte, objOID uint32, oldOwner, newOwner string) {
	if oldOwner == "" || newOwner == "" || oldOwner == newOwner {
		return
	}
	for i := range c.grants {
		if c.grants[i].ObjType != objType || c.grants[i].ObjOID != objOID {
			continue
		}
		if c.grants[i].Grantee == oldOwner {
			c.grants[i].Grantee = newOwner
		}
		if c.grants[i].Grantor == oldOwner {
			c.grants[i].Grantor = newOwner
		}
	}
}

// atAddInherit adds a parent to a table's inheritance list.
//
// pg: src/backend/commands/tablecmds.c — ATExecAddInherit
func (c *Catalog) atAddInherit(rel *Relation, rv *nodes.RangeVar) error {
	// pg: src/backend/commands/tablecmds.c — ATPrepAddInherit
	if rel.OfTypeOID != 0 {
		return &Error{Code: CodeWrongObjectType, Message: "cannot change inheritance of typed table"}
	}
	if rel.PartitionOf != 0 {
		return &Error{Code: CodeWrongObjectType, Message: "cannot change inheritance of a partition"}
	}
	if rel.RelKind == 'p' {
		return &Error{Code: CodeWrongObjectType, Message: "cannot change inheritance of partitioned table"}
	}
	// pg: src/backend/commands/tablecmds.c — ATExecAddInherit, ATSimplePermissions
	if c.protectedSystemCatalog(rv.Schemaname, rv.Relname) {
		return errSystemCatalog(rv.Relname)
	}
	_, parent, err := c.findRelation(rv.Schemaname, rv.Relname)
	if err != nil {
		return err
	}
	// pg: src/backend/commands/tablecmds.c — ATExecAddInherit
	if parent.RelKind != 'r' && parent.RelKind != 'p' && parent.RelKind != 'f' {
		return errWrongObjectType(rv.Relname, "a table")
	}
	if parent.Persistence == 't' && rel.Persistence != 't' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot inherit from temporary relation %q", parent.Name)}
	}
	if parent.RelKind == 'p' {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot inherit from partitioned table %q", rv.Relname)}
	}
	if parent.PartitionOf != 0 {
		return &Error{Code: CodeWrongObjectType, Message: "cannot inherit from a partition"}
	}

	// Circularity check: an inherited table is already a child of itself,
	// and a parent that already has this child makes a cycle.
	if parent.OID == rel.OID || c.isAncestor(parent.OID, rel.OID) {
		return &Error{Code: CodeDuplicateTable, Message: "circular inheritance not allowed"}
	}
	// pg: src/backend/commands/tablecmds.c:18069 (REL_18_7) — ATExecAddInherit
	if trig := c.triggerIncompatibleWithInheritance(rel); trig != nil {
		return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf(
			"trigger %q prevents table %q from becoming an inheritance child\nDetail: ROW triggers with transition tables are not supported in inheritance hierarchies.", trig.Name, rel.Name)}
	}
	// pg: src/backend/commands/tablecmds.c — CreateInheritance
	if slices.Contains(rel.InhParents, parent.OID) {
		return &Error{Code: CodeDuplicateTable,
			Message: fmt.Sprintf("relation %q would be inherited from more than once", parent.Name)}
	}

	// Validate the columns and PG 18 NO INHERIT NOT NULL compatibility before mutating rel.
	// pg: src/backend/commands/tablecmds.c — MergeAttributesIntoExisting / MergeConstraintsIntoExisting
	if err := c.checkAttachColumns(parent, rel); err != nil {
		return err
	}
	if err := c.checkNotNullMerge(parent, rel); err != nil {
		return err
	}
	if err := c.checkMergeCheckConstraints(parent, rel); err != nil {
		return err
	}

	// Merge parent columns into child (increment InhCount); checkAttachColumns
	// found each of them there.
	for _, pcol := range parent.Columns {
		if existIdx, exists := rel.colByName[pcol.Name]; exists {
			childCol := rel.Columns[existIdx]
			pcolInheritableNN := pcol.NotNull && !c.isNotNullNoInherit(parent, pcol.AttNum)
			if pcolInheritableNN {
				childCol.NotNull = true
				if c.release.notNullConstraints {
					var existing *Constraint
					for _, con := range c.consByRel[rel.OID] {
						if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == childCol.AttNum {
							existing = con
							break
						}
					}
					if existing != nil {
						existing.ConInhCount++
					} else {
						conName := ""
						if parentName := c.notNullConstraintName(parent, pcol.AttNum); parentName != "" && c.checkConstraintNameFree(rel.OID, parentName) == nil {
							conName = parentName
						}
						_ = c.ensureNotNullConstraintWithInh(rel.Schema, rel, childCol, conName, false, 1)
					}
				}
			}
			childCol.InhCount++
		}
	}

	// The child's CHECKs of the parent's names now come from the parent too.
	// pg: src/backend/commands/tablecmds.c — MergeConstraintsIntoExisting
	for _, pcon := range c.consByRel[parent.OID] {
		if pcon.Type != ConstraintCheck || pcon.ConNoInherit {
			continue
		}
		for _, con := range c.consByRel[rel.OID] {
			if con.Type == ConstraintCheck && con.Name == pcon.Name {
				con.ConInhCount++
				break
			}
		}
	}

	// Record inheritance entry.
	seqNo := int32(len(rel.InhParents) + 1)
	rel.InhParents = append(rel.InhParents, parent.OID)
	rel.InhCount++
	c.inhEntries = append(c.inhEntries, InhEntry{
		InhRelID:  rel.OID,
		InhParent: parent.OID,
		InhSeqNo:  seqNo,
	})
	c.recordDependency('r', rel.OID, 0, 'r', parent.OID, 0, DepNormal)

	return nil
}

// atDropInherit removes a parent from a table's inheritance list.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropInherit
func (c *Catalog) atDropInherit(rel *Relation, rv *nodes.RangeVar) error {
	if rel.PartitionOf != 0 {
		return &Error{Code: CodeWrongObjectType, Message: "cannot change inheritance of a partition"}
	}

	// A system catalog a table inherits from is found as any parent is.
	// pg: src/backend/commands/tablecmds.c — ATExecDropInherit (table_openrv), RemoveInheritance
	parent := c.systemRelationNamed(rv.Schemaname, rv.Relname)
	var isSeq bool
	if parent == nil {
		var err error
		if parent, isSeq, err = c.openTableLikeRelation(rv.Schemaname, rv.Relname); err != nil {
			return err
		}
	}
	if isSeq {
		return &Error{Code: CodeUndefinedTable,
			Message: fmt.Sprintf("relation %q is not a parent of relation %q", rv.Relname, rel.Name)}
	}

	// Verify this is actually a parent.
	found := false
	for i, pid := range rel.InhParents {
		if pid == parent.OID {
			rel.InhParents = append(rel.InhParents[:i], rel.InhParents[i+1:]...)
			found = true
			break
		}
	}
	if !found {
		return &Error{
			Code:    CodeUndefinedTable,
			Message: fmt.Sprintf("relation %q is not a parent of relation %q", parent.Name, rel.Name),
		}
	}
	rel.InhCount--

	// A CHECK the child no longer inherits from any parent becomes its own.
	// pg: src/backend/commands/tablecmds.c — RemoveInheritance
	for _, pcon := range c.consByRel[parent.OID] {
		if pcon.Type != ConstraintCheck || pcon.ConNoInherit {
			continue
		}
		for _, con := range c.consByRel[rel.OID] {
			if con.Type == ConstraintCheck && con.Name == pcon.Name && con.ConInhCount > 0 {
				con.ConInhCount--
				if con.ConInhCount == 0 {
					con.ConIsLocal = true
				}
				break
			}
		}
	}

	// Decrement InhCount on inherited columns; if InhCount→0, set IsLocal=true.
	// Also update PG 18 cataloged NOT NULL constraint inheritance metadata.
	for _, pcol := range parent.Columns {
		if existIdx, exists := rel.colByName[pcol.Name]; exists {
			childCol := rel.Columns[existIdx]
			childCol.InhCount--
			if childCol.InhCount <= 0 {
				childCol.IsLocal = true
				childCol.InhCount = 0
			}
			if pcol.NotNull && !c.isNotNullNoInherit(parent, pcol.AttNum) && c.release.notNullConstraints {
				for _, con := range c.consByRel[rel.OID] {
					if con.Type == ConstraintNotNull && len(con.Columns) == 1 && con.Columns[0] == childCol.AttNum {
						if con.ConInhCount > 0 {
							con.ConInhCount--
						}
						if con.ConInhCount == 0 {
							con.ConIsLocal = true
						}
						break
					}
				}
			}
		}
	}

	// Remove inheritance entry.
	n := 0
	for _, e := range c.inhEntries {
		if e.InhRelID == rel.OID && e.InhParent == parent.OID {
			continue
		}
		c.inhEntries[n] = e
		n++
	}
	c.inhEntries = c.inhEntries[:n]

	// Remove dependency.
	c.removeDep('r', rel.OID, 'r', parent.OID)

	return nil
}

// isAncestor checks if ancestorOID is an ancestor of relOID in the inheritance tree.
func (c *Catalog) isAncestor(ancestorOID, relOID uint32) bool {
	for _, e := range c.inhEntries {
		if e.InhRelID == ancestorOID && e.InhParent == relOID {
			return true
		}
		if e.InhRelID == ancestorOID {
			if c.isAncestor(e.InhParent, relOID) {
				return true
			}
		}
	}
	return false
}

// removeDep removes a specific dependency entry.
func (c *Catalog) removeDep(objType byte, objOID uint32, refType byte, refOID uint32) {
	n := 0
	for _, dep := range c.deps {
		if dep.ObjType == objType && dep.ObjOID == objOID && dep.RefType == refType && dep.RefOID == refOID {
			continue
		}
		c.deps[n] = dep
		n++
	}
	c.deps = c.deps[:n]
}

// atClusterOn sets the clustered index on a relation.
//
// pg: src/backend/commands/tablecmds.c — ATExecClusterOn
func (c *Catalog) atClusterOn(rel *Relation, indexName string) error {
	// Find and validate the named index first before mutating existing flags.
	// PostgreSQL resolves the name in the relation namespace, so a table or
	// sequence of that name is 42809.
	idx, err := c.findNamedIndex(rel.Schema, indexName)
	if err != nil {
		return err
	}
	if err := c.checkIndexIsClusterable(rel, idx); err != nil {
		return err
	}
	// pg: src/backend/commands/cluster.c — mark_index_clustered
	if rel.RelKind == 'p' {
		return &Error{Code: CodeFeatureNotSupported, Message: "cannot mark index clustered in partitioned table"}
	}
	for _, existing := range c.indexesByRel[rel.OID] {
		existing.IsClustered = false
	}
	idx.IsClustered = true
	return nil
}

// checkIndexIsClusterable refuses to cluster rel on idx when idx is not
// rel's, its access method cannot cluster, or it is partial. (No index the
// catalog holds is invalid but a partitioned table's, which
// mark_index_clustered refuses with the same code.)
//
// pg: src/backend/commands/cluster.c — check_index_is_clusterable
func (c *Catalog) checkIndexIsClusterable(rel *Relation, idx *Index) error {
	if idx.RelOID != rel.OID {
		return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is not an index for table %q", idx.Name, rel.Name)}
	}
	if am := c.accessMethodByName[idx.AccessMethod]; am != nil {
		if r, ok := c.indexAMRoutine(am); ok && !r.clusterable {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot cluster on index %q because access method does not support clustering", idx.Name)}
		}
	}
	if idx.WhereClause != "" || idx.AnalyzedWhere != nil {
		return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot cluster on partial index %q", idx.Name)}
	}
	return nil
}

// atDropCluster clears the clustered index on a relation.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropCluster
func (c *Catalog) atDropCluster(rel *Relation) error {
	if rel.RelKind == 'p' {
		return &Error{Code: CodeFeatureNotSupported, Message: "cannot mark index clustered in partitioned table"}
	}
	for _, idx := range c.indexesByRel[rel.OID] {
		idx.IsClustered = false
	}
	return nil
}

func (c *Catalog) isSequenceTarget(schemaName, relName string) bool {
	_, err := c.findSequence(schemaName, relName)
	return err == nil
}

func partitionStrategyName(strategy byte) string {
	switch strategy {
	case 'l':
		return "list"
	case 'h':
		return "hash"
	default:
		return "range"
	}
}

func exprContainsColumnRef(n nodes.Node) bool {
	if n == nil {
		return false
	}
	found := false
	nodes.Walk(funcVisitor(func(node nodes.Node) bool {
		if found {
			return false
		}
		if _, ok := node.(*nodes.ColumnRef); ok {
			found = true
			return false
		}
		return true
	}), n)
	return found
}

type funcVisitor func(nodes.Node) bool

func (f funcVisitor) Visit(node nodes.Node) nodes.Visitor {
	if node == nil || !f(node) {
		return nil
	}
	return f
}

// atReplicaIdentity sets the replica identity for a relation.
//
// pg: src/backend/commands/tablecmds.c — ATExecReplicaIdentity
func (c *Catalog) atReplicaIdentity(rel *Relation, atc *nodes.AlterTableCmd) error {
	var mode byte
	idxName := atc.Name
	if ri, ok := atc.Def.(*nodes.ReplicaIdentityStmt); ok && ri != nil {
		mode = ri.IdentityType
		if idxName == "" {
			idxName = ri.Name
		}
	}
	if mode == 'i' || idxName != "" {
		// USING INDEX variant — validate before clearing any existing flag.
		// The name is looked up among the relations of the table's schema.
		idx := rel.Schema.Indexes[idxName]
		if idx == nil {
			if _, ok := relationNamespaceKind(rel.Schema, idxName); !ok {
				return &Error{Code: CodeUndefinedObject, Message: fmt.Sprintf("index %q for table %q does not exist", idxName, rel.Name)}
			}
		}
		if idx == nil || idx.RelOID != rel.OID {
			return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("%q is not an index for table %q", idxName, rel.Name)}
		}
		if !idx.IsUnique {
			return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("cannot use non-unique index %q as replica identity", idxName)}
		}
		if idx.ConstraintOID != 0 {
			if con := c.constraints[idx.ConstraintOID]; con != nil && con.Deferrable {
				return &Error{
					Code:    CodeFeatureNotSupported,
					Message: fmt.Sprintf("cannot use non-immediate index %q as replica identity", idxName),
				}
			}
		}
		if slices.Contains(idx.Columns, 0) {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot use expression index %q as replica identity", idxName)}
		}
		if idx.WhereClause != "" {
			return &Error{Code: CodeFeatureNotSupported, Message: fmt.Sprintf("cannot use partial index %q as replica identity", idxName)}
		}
		nKeys := idx.NKeyColumns
		if nKeys <= 0 || nKeys > len(idx.Columns) {
			nKeys = len(idx.Columns)
		}
		for i := 0; i < nKeys; i++ {
			attnum := idx.Columns[i]
			ci := indexOfAttNum(rel, attnum)
			if ci < 0 {
				return &Error{Code: CodeInvalidColumnReference, Message: fmt.Sprintf("index %q cannot be used as replica identity because column %d is a system column", idxName, attnum)}
			}
			col := rel.Columns[ci]
			if !col.NotNull {
				return &Error{Code: CodeWrongObjectType, Message: fmt.Sprintf("index %q cannot be used as replica identity because column %q is nullable", idxName, col.Name)}
			}
			// pg: src/backend/commands/tablecmds.c:19332 (REL_18_7) — ATExecReplicaIdentity
			if nn := c.findNotNullConstraint(rel, attnum); nn != nil && !nn.Validated {
				return &Error{Code: CodeObjectNotInPrerequisiteState, Message: fmt.Sprintf("cannot use index %q as replica identity", idxName)}
			}
		}
		for _, existing := range c.indexesByRel[rel.OID] {
			existing.IsReplicaIdent = false
		}
		rel.ReplicaIdentity = 'i'
		idx.IsReplicaIdent = true
		return nil
	}

	for _, existing := range c.indexesByRel[rel.OID] {
		existing.IsReplicaIdent = false
	}
	if mode == 'f' || mode == 'n' || mode == 'd' {
		rel.ReplicaIdentity = mode
	} else {
		rel.ReplicaIdentity = 'd'
	}
	return nil
}

// atSetCompression sets the compression method for a column.
//
// pg: src/backend/commands/tablecmds.c — ATExecSetCompression
func (c *Catalog) atSetCompression(rel *Relation, colName, compName string) error {
	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	col := rel.Columns[idx]
	method, err := c.resolveColumnCompression(c.typeByOID[col.TypeOID], compName)
	if err != nil {
		return err
	}
	col.Compression = method
	return nil
}

// atAddOf sets the typed table association (OF type).
//
// pg: src/backend/commands/tablecmds.c — ATExecAddOf
func (c *Catalog) atAddOf(rel *Relation, atc *nodes.AlterTableCmd) error {
	tn, ok := atc.Def.(*nodes.TypeName)
	if !ok {
		return errInvalidParameterValue("OF requires a type name")
	}
	typeOID, err := c.ofTypeID(tn)
	if err != nil {
		return err
	}

	typeRel, err := c.checkOfType(typeOID)
	if err != nil {
		return err
	}
	if len(rel.InhParents) > 0 || rel.PartitionOf != 0 {
		return &Error{Code: CodeWrongObjectType, Message: "typed tables cannot inherit"}
	}

	// The table's columns must be the type's, in order, of its types,
	// typmods and collations.
	tableCols := rel.Columns
	for _, tcol := range typeRel.Columns {
		if len(tableCols) == 0 {
			return errDatatypeMismatch(fmt.Sprintf("table is missing column %q", tcol.Name))
		}
		rcol := tableCols[0]
		tableCols = tableCols[1:]
		if rcol.Name != tcol.Name {
			return errDatatypeMismatch(fmt.Sprintf("table has column %q where type requires %q", rcol.Name, tcol.Name))
		}
		if rcol.TypeOID != tcol.TypeOID || rcol.TypeMod != tcol.TypeMod || rcol.Collation != tcol.Collation {
			return errDatatypeMismatch(fmt.Sprintf("table %q has different type for column %q", rel.Name, tcol.Name))
		}
	}
	if len(tableCols) > 0 {
		return errDatatypeMismatch(fmt.Sprintf("table has extra column %q", tableCols[0].Name))
	}

	// A table already typed leaves its old type for the new one.
	// pg: src/backend/commands/tablecmds.c — ATExecAddOf (drop_parent_dependency)
	if rel.OfTypeOID != 0 {
		c.removeDep('r', rel.OID, 't', rel.OfTypeOID)
	}
	rel.OfTypeOID = typeOID
	c.recordDependency('r', rel.OID, 0, 't', typeOID, 0, DepNormal)
	return nil
}

// atDropOf removes the typed table association.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropOf
func (c *Catalog) atDropOf(rel *Relation) error {
	if rel.OfTypeOID == 0 {
		return errWrongObjectType(rel.Name, "a typed table")
	}
	c.removeDep('r', rel.OID, 't', rel.OfTypeOID)
	rel.OfTypeOID = 0
	return nil
}

// atSetExpression updates a generated column's expression.
//
// pg: src/backend/commands/tablecmds.c — ATExecSetExpression
func (c *Catalog) atSetExpression(rel *Relation, colName string, expr nodes.Node) error {
	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	col := rel.Columns[idx]
	if col.Generated == 0 {
		return &Error{
			Code:    CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("column %q of relation %q is not a generated column", colName, rel.Name),
		}
	}
	// A virtual column's new expression would have to be checked against
	// the table's CHECK constraints, which PostgreSQL 18 does not do yet.
	// pg: src/backend/commands/tablecmds.c:9247 (REL_18_7) — ATExecSetExpression
	if col.Generated == 'v' && !c.installingSnapshot && slices.ContainsFunc(c.consByRel[rel.OID], func(con *Constraint) bool { return con.Type == ConstraintCheck }) {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "ALTER TABLE / SET EXPRESSION is not supported for virtual generated columns in tables with check constraints",
		}
	}
	analyzed, err := c.analyzeGenerationExpr(expr, rel)
	if err != nil {
		if c.unknownOnSnapshot(err) && col.Generated != 'v' {
			read, err := c.checkWrittenGenerationExpr(expr, rel)
			if err != nil {
				return err
			}
			c.recordGenerationDeps(rel, col.AttNum, read...)
			col.DefaultAnalyzed = nil
			col.GenerationExpr = c.writtenText(expr)
			col.Default = col.GenerationExpr
			if col.Generated == 's' {
				c.noteRowRewrite(rel)
				c.noteHeapRewrite(rel)
			}
			return nil
		}
		if !c.installingSnapshot {
			return err
		}
		return nil
	}
	if analyzed != nil && !c.installingSnapshot {
		if err := c.checkGenerationExpr(rel, analyzed); err != nil {
			return err
		}
	}
	if analyzed != nil && col.Generated == 'v' && !c.installingSnapshot {
		if err := c.checkVirtualGeneratedSecurity(analyzed); err != nil {
			return err
		}
	}
	if analyzed != nil {
		if coerced, cerr := c.coerceToTargetTypeWithFormat(analyzed, analyzed.exprType(), col.TypeOID, 'a', 'i'); cerr == nil && coerced != nil {
			analyzed = coerced
		} else if cerr != nil && !c.installingSnapshot {
			return cerr
		}
		if err := c.checkExprReferences(analyzed); err != nil {
			return err
		}
		col.DefaultAnalyzed = analyzed
		c.recordGenerationDeps(rel, col.AttNum, analyzed)
		rte := c.buildRelationRTE(rel)
		col.GenerationExpr = c.DeparseExpr(analyzed, []*RangeTableEntry{rte}, false)
		col.Default = col.GenerationExpr
	}
	// A stored column's values are computed again.
	// pg: src/backend/commands/tablecmds.c — ATExecSetExpression
	if col.Generated == 's' {
		c.noteRowRewrite(rel)
		c.noteHeapRewrite(rel)
	}
	return nil
}

// errAlterTypeUsedByGenerated refuses ALTER COLUMN TYPE of a column that
// generated column attNum of rel reads. From 15 the column's expression
// depends on it, which is refused with 0A000. Before, the generated column
// itself depends on it, which a plain table refuses with 42601, and any
// other relation finds unexpected (XX000).
//
// pg: src/backend/commands/tablecmds.c:13020 (REL_14_25) — ATExecAlterColumnType
func (c *Catalog) errAlterTypeUsedByGenerated(rel *Relation, attNum int32) error {
	if c.release.generationExpressionsInternal {
		return &Error{Code: CodeFeatureNotSupported, Message: "cannot alter type of a column used by a generated column"}
	}
	if rel.RelKind == 'r' {
		return &Error{Code: CodeSyntaxError, Message: "cannot alter type of a column used by a generated column"}
	}
	name := ""
	if attNum >= 1 && int(attNum) <= len(rel.Columns) {
		name = rel.Columns[attNum-1].Name
	}
	kind := relKindDescription(rel.RelKind)
	if rel.RelKind == 'p' {
		kind = "table"
	}
	return &Error{Code: CodeInternalError, Message: fmt.Sprintf("unexpected object depending on column: column %s of %s %s",
		name, kind, c.qualifiedIfHidden(rel.Schema.OID, rel.Name))}
}

// atDropExpression drops the generated column expression.
//
// pg: src/backend/commands/tablecmds.c — ATExecDropExpression
func (c *Catalog) atDropExpression(rel *Relation, colName string, ifExists bool) error {
	idx, exists := rel.colByName[colName]
	if !exists {
		return columnNotFound(rel, colName, refuseAlterSystemColumn)
	}
	col := rel.Columns[idx]
	// Even with IF EXISTS: dropping a virtual column's expression would have
	// to store its values, which PostgreSQL 18 does not do yet.
	// pg: src/backend/commands/tablecmds.c:9433 (REL_18_7) — ATExecDropExpression
	if col.Generated == 'v' {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "ALTER TABLE / DROP EXPRESSION is not supported for virtual generated columns",
		}
	}
	if col.Generated != 's' {
		if ifExists {
			return nil
		}
		return &Error{
			Code:    CodeObjectNotInPrerequisiteState,
			Message: fmt.Sprintf("column %q of relation %q is not a generated column", colName, rel.Name),
		}
	}
	col.Generated = 0
	col.GenerationExpr = ""
	c.clearColumnDefaultDeps(rel, col)
	col.HasDefault = false
	col.Default = ""
	col.DefaultAnalyzed = nil
	return nil
}

// findChildRelations returns OIDs of all direct children (inheritance or partition) of a relation.
//
// (pgddl helper — scans pg_inherits entries)
func (c *Catalog) findChildRelations(parentOID uint32) []uint32 {
	var children []uint32
	for _, e := range c.inhEntries {
		if e.InhParent == parentOID {
			children = append(children, e.InhRelID)
		}
	}
	return children
}

// inheritor is a descendant of a table and the number of its parents that
// lie in the table's inheritance tree.
type inheritor struct {
	rel        *Relation
	numParents int
}

// findAllInheritors returns every descendant of rel, partitions and
// inheritance children alike, breadth first with each table's children in
// OID order, and for each the number of its parents inside rel's tree.
//
// pg: src/backend/catalog/pg_inherits.c — find_all_inheritors
func (c *Catalog) findAllInheritors(rel *Relation) []inheritor {
	var out []inheritor
	pos := map[uint32]int{rel.OID: -1}
	queue := []uint32{rel.OID}
	for len(queue) > 0 {
		parentOID := queue[0]
		queue = queue[1:]
		children := c.findChildRelations(parentOID)
		slices.Sort(children)
		for _, childOID := range children {
			if i, seen := pos[childOID]; seen {
				if i >= 0 {
					out[i].numParents++
				}
				continue
			}
			child := c.relationByOID[childOID]
			if child == nil {
				continue
			}
			pos[childOID] = len(out)
			out = append(out, inheritor{rel: child, numParents: 1})
			queue = append(queue, childOID)
		}
	}
	return out
}

func (c *Catalog) findPartitionChildRelations(parentOID uint32) []uint32 {
	var children []uint32
	for _, e := range c.inhEntries {
		if e.InhParent != parentOID {
			continue
		}
		child := c.relationByOID[e.InhRelID]
		if child != nil && child.PartitionOf == parentOID {
			children = append(children, e.InhRelID)
		}
	}
	return children
}

// simpleRecursion reports whether an ALTER TABLE subcommand without ONLY
// reaches every table below the one it names, which ATPrepCmd queues it
// for through ATSimpleRecursion: SET and DROP DEFAULT, SET and DROP
// EXPRESSION, SET STATISTICS and SET STORAGE. SET COMPRESSION reaches no
// table below.
//
// pg: src/backend/commands/tablecmds.c — ATPrepCmd, ATSimpleRecursion
func simpleRecursion(subtype nodes.AlterTableType) bool {
	switch subtype {
	case nodes.AT_ColumnDefault, nodes.AT_SetExpression, nodes.AT_DropExpression,
		nodes.AT_SetStatistics, nodes.AT_SetStorage:
		return true
	}
	return false
}

// shouldRecurse returns true if a given ALTER TABLE subcommand should be propagated
// to inheritance children.
//
// pg: src/backend/commands/tablecmds.c — ATPrepCmd
func shouldRecurse(subtype nodes.AlterTableType) bool {
	switch subtype {
	case nodes.AT_SetNotNull, nodes.AT_DropNotNull, nodes.AT_AddConstraint,
		nodes.AT_DropConstraint, nodes.AT_AddColumn, nodes.AT_DropColumn:
		return true
	}
	return false
}
