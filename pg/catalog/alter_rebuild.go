package catalog

import (
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/pg/ast"
)

// rebuildObjects are the indexes and constraints ALTER COLUMN TYPE or SET
// EXPRESSION builds again for one table, in the order PostgreSQL remembers
// them: the constraints, an index of a constraint standing for it, then the
// other indexes.
type rebuildObjects struct {
	constraints []*Constraint
	indexes     []*Index
}

func (r rebuildObjects) empty() bool {
	return len(r.constraints) == 0 && len(r.indexes) == 0
}

// rebuildDefinition is a definition ALTER COLUMN TYPE or SET EXPRESSION runs
// again: the statement pg_get_indexdef_string or pg_get_constraintdef_command
// prints, run for the table relOID in AT_PASS_OLD_INDEX when index is set
// and in AT_PASS_OLD_CONSTR otherwise. A key or exclusion constraint is
// built in the first, as transformAlterTableStmt makes an index of it. obj
// is the object the definition is printed from.
//
// pg: src/backend/commands/tablecmds.c — ATPostAlterTypeParse
type rebuildDefinition struct {
	relOID uint32
	sql    string
	index  bool
	obj    rebuildObjects
}

// rebuildsDependents reports whether an ALTER COLUMN TYPE or SET EXPRESSION
// of pending builds an index or constraint again, on rel or, when the
// statement recurses, on a table below it.
func (c *Catalog) rebuildsDependents(rel *Relation, pending []pendingATCmd, recurse bool) bool {
	if c.installingSnapshot {
		return false
	}
	for _, tab := range c.alterTypeTables(rel, recurse) {
		for _, kind := range []nodes.AlterTableType{nodes.AT_AlterColumnType, nodes.AT_SetExpression} {
			if !c.rememberForRebuilding(tab, pending, kind).empty() {
				return true
			}
		}
	}
	return false
}

// alterTypeTables returns the tables an ALTER COLUMN TYPE or SET EXPRESSION
// of rel reaches, in their work-queue order: rel, then the tables below it
// as find_all_inheritors lists them when the statement recurses. A
// composite type's ALTER ATTRIBUTE TYPE reaches each of its typed tables
// and the tables below it.
//
// pg: src/backend/commands/tablecmds.c — ATPrepAlterColumnType, ATTypedTableRecursion
func (c *Catalog) alterTypeTables(rel *Relation, recurse bool) []*Relation {
	tabs := []*Relation{rel}
	if recurse {
		for _, inh := range c.findAllInheritors(rel) {
			tabs = append(tabs, inh.rel)
		}
	}
	if rel.RelKind == 'c' {
		typed, _ := c.typedTableDependencies(rel, nodes.DROP_CASCADE)
		for _, t := range typed {
			tabs = append(tabs, t)
			for _, inh := range c.findAllInheritors(t) {
				tabs = append(tabs, inh.rel)
			}
		}
	}
	return tabs
}

// checkAlterTypeRebuild runs again the definitions of the indexes and
// constraints that the ALTER COLUMN TYPE and SET EXPRESSION subcommands of
// pending build again, so that CREATE INDEX and ADD CONSTRAINT check them on
// the new column type: a CHECK that now calls an aggregate or is no longer
// boolean, an index expression that is no longer immutable, a key column
// whose type the operator class does not take, a foreign key whose columns
// can no longer be compared. PostgreSQL prints each definition, drops the
// objects once each table's pass has run, and runs the definitions in the
// passes after SET EXPRESSION, the indexes first, each table's in work-queue
// order. The catalog does the same on a copy of itself, whose first refusal
// refuses the statement, and keeps its own objects as they are.
//
// before is the catalog as the statement found it. A refusal stands only
// when the definition refused builds again there, alone: one that does not
// tells of an object the catalog holds as no statement would make it, such
// as one loaded from synced metadata, and not of the statement.
//
// pg: src/backend/commands/tablecmds.c — RememberAllDependentForRebuilding, ATPostAlterTypeCleanup, ATPostAlterTypeParse
func (c *Catalog) checkAlterTypeRebuild(rel *Relation, pending []pendingATCmd, recurse bool, before *Catalog) error {
	if !c.rebuildsDependents(rel, pending, recurse) {
		return nil
	}
	refused, err := c.rebuildOnCopy(rel.OID, pending, recurse)
	if err == nil || before == nil || !before.rebuildsAlone(refused) {
		return nil
	}
	return err
}

// rebuildOnCopy builds again, on a copy of the catalog, what the ALTER
// COLUMN TYPE and SET EXPRESSION subcommands of pending on the relation
// relOID build again, and returns the first refusal and the definition it
// refused.
func (c *Catalog) rebuildOnCopy(relOID uint32, pending []pendingATCmd, recurse bool) (rebuildDefinition, error) {
	s := c.rebuildCopy()
	rel := s.relationByOID[relOID]
	if rel == nil {
		return rebuildDefinition{}, nil
	}
	tabs := s.alterTypeTables(rel, recurse)
	var defs []rebuildDefinition
	for _, kind := range []nodes.AlterTableType{nodes.AT_AlterColumnType, nodes.AT_SetExpression} {
		for _, tab := range tabs {
			defs = append(defs, s.dropForRebuilding(s.rememberForRebuilding(tab, pending, kind))...)
		}
	}
	// A definition on another table, a foreign key referencing a column
	// the statement changes, runs in a work-queue entry of its own, after
	// those of the tables the statement reached.
	order := make([]uint32, 0, len(tabs))
	for _, tab := range tabs {
		order = append(order, tab.OID)
	}
	for _, d := range defs {
		if !slices.Contains(order, d.relOID) {
			order = append(order, d.relOID)
		}
	}
	for _, index := range []bool{true, false} {
		for _, relOID := range order {
			for _, d := range defs {
				if d.relOID != relOID || d.index != index {
					continue
				}
				done, err := s.runRebuildDefinition(d)
				if !done || err != nil {
					return d, err
				}
			}
		}
	}
	return rebuildDefinition{}, nil
}

// rebuildCopy returns a copy of the catalog to build definitions again on,
// with default_tablespace unset, as ATPostAlterTypeParse runs them.
//
// pg: src/backend/commands/tablecmds.c — ATPostAlterTypeParse (reset_default_tblspc)
func (c *Catalog) rebuildCopy() *Catalog {
	s := c.Clone()
	s.defaultTablespace = ""
	return s
}

// runRebuildDefinition runs d and returns its refusal. It reports false
// for a definition the catalog printed and cannot parse, which judges
// nothing.
func (c *Catalog) runRebuildDefinition(d rebuildDefinition) (bool, error) {
	list, err := c.parseSQL(d.sql)
	if err != nil {
		return false, nil
	}
	defer c.setSource(d.sql)()
	for _, item := range list.Items {
		if err := c.ProcessUtility(unwrapRawStmt(item)); err != nil {
			return true, err
		}
	}
	return true, nil
}

// rebuildsAlone reports whether d builds again on a copy of the catalog
// once the object it was printed from is dropped.
func (c *Catalog) rebuildsAlone(d rebuildDefinition) bool {
	s := c.rebuildCopy()
	obj := rebuildObjects{}
	for _, con := range d.obj.constraints {
		if con = s.constraints[con.OID]; con != nil {
			obj.constraints = append(obj.constraints, con)
		}
	}
	for _, idx := range d.obj.indexes {
		if idx = s.indexes[idx.OID]; idx != nil {
			obj.indexes = append(obj.indexes, idx)
		}
	}
	if obj.empty() {
		return false
	}
	s.dropForRebuilding(obj)
	done, err := s.runRebuildDefinition(d)
	return done && err == nil
}

// rememberForRebuilding returns the indexes and constraints of tab, and of
// other tables, that depend on a column a subcommand of kind in pending
// changes on tab and that PostgreSQL builds again. A NOT NULL constraint
// stays. An object loaded from synced metadata whose expressions the
// catalog could not analyze stays too, as nothing could judge it again. A
// domain's CHECK that reads the column as a field of the table's row type
// is built again too, but the catalog records no dependency on the field
// (find_expr_references_walker's FieldSelect) to find it by.
//
// pg: src/backend/commands/tablecmds.c — RememberAllDependentForRebuilding, RememberConstraintForRebuilding, RememberIndexForRebuilding
func (c *Catalog) rememberForRebuilding(tab *Relation, pending []pendingATCmd, kind nodes.AlterTableType) rebuildObjects {
	var out rebuildObjects
	seen := map[uint32]bool{}
	rememberConstraint := func(con *Constraint) {
		if seen[con.OID] || !c.rebuildableConstraint(con) {
			return
		}
		seen[con.OID] = true
		out.constraints = append(out.constraints, con)
	}
	for _, p := range pending {
		if nodes.AlterTableType(p.cmd.Subtype) != kind {
			continue
		}
		ci, ok := tab.colByName[p.cmd.Name]
		if !ok {
			continue
		}
		col := tab.Columns[ci]
		// SET EXPRESSION rebuilds what depends on a stored column only.
		// pg: src/backend/commands/tablecmds.c — ATExecSetExpression
		if kind == nodes.AT_SetExpression && col.Generated != 's' {
			continue
		}
		for _, d := range c.relationDependents(tab.OID, col.AttNum) {
			switch d.ObjType {
			case 'i':
				idx := c.indexes[d.ObjOID]
				if idx == nil {
					continue
				}
				if con := c.constraints[idx.ConstraintOID]; con != nil {
					rememberConstraint(con)
					continue
				}
				if !seen[idx.OID] && c.rebuildableIndex(idx) {
					seen[idx.OID] = true
					out.indexes = append(out.indexes, idx)
				}
			case 'c':
				if con := c.constraints[d.ObjOID]; con != nil && con.Type != ConstraintNotNull {
					rememberConstraint(con)
				}
			}
		}
	}
	return out
}

// rebuildableConstraint reports whether the catalog can print con as
// pg_get_constraintdef_command does: a CHECK it analyzed, and an exclusion
// constraint whose elements are all columns and whose predicate, which it
// keeps only as text, there is none of.
func (c *Catalog) rebuildableConstraint(con *Constraint) bool {
	switch con.Type {
	case ConstraintCheck:
		return con.CheckAnalyzed != nil
	case ConstraintExclude:
		idx := c.indexes[con.IndexOID]
		return len(con.ExclOps) == len(con.Columns) && idx != nil && idx.WhereClause == "" && !c.spellingFollowsPath(idx)
	case ConstraintPK, ConstraintUnique:
		return c.indexes[con.IndexOID] != nil
	case ConstraintFK:
		return true
	}
	return false
}

// rebuildableIndex reports whether the catalog can print idx as
// pg_get_indexdef_string does: every expression and the predicate analyzed
// (none kept as written, naming what a snapshot does not hold), and the
// operator classes and collations it names meaning what they meant.
func (c *Catalog) rebuildableIndex(idx *Index) bool {
	exprs := 0
	for i, attnum := range idx.Columns {
		if attnum == 0 && (idx.NKeyColumns == 0 || i < idx.NKeyColumns) {
			exprs++
		}
	}
	return exprs == len(idx.Exprs) && exprs == len(idx.AnalyzedExprs) && !slices.Contains(idx.AnalyzedExprs, nil) &&
		(idx.WhereClause == "") == (idx.AnalyzedWhere == nil) && !c.spellingFollowsPath(idx)
}

// spellingFollowsPath reports whether idx names, without a schema, an
// operator class or a collation that a statement made one of in some
// schema. The catalog keeps such a name as the statement spelled it, not
// what it found, and the search path the rebuild runs with may find
// another; PostgreSQL prints the class and collation the index has.
func (c *Catalog) spellingFollowsPath(idx *Index) bool {
	am := c.accessMethodByName[idx.AccessMethod]
	for _, name := range idx.OpClasses {
		if name == "" || strings.Contains(name, ".") {
			continue
		}
		for _, opc := range c.opClasses {
			if opc.Name == name && (am == nil || opc.AMOID == am.OID) {
				return true
			}
		}
	}
	for _, parts := range idx.Collations {
		if len(parts) != 1 {
			continue
		}
		for _, s := range c.schemas {
			if s.Collations[parts[0]] != nil {
				return true
			}
		}
	}
	return false
}

// dropForRebuilding prints the definitions of objs and drops the objects. A
// constraint that is only inherited is dropped and not printed: the
// constraint it comes from builds it again. Expressions are printed from
// their analyzed form under the search path the statement runs with, which
// names a routine by its schema where the path no longer finds it first.
//
// pg: src/backend/commands/tablecmds.c — ATPostAlterTypeCleanup
func (c *Catalog) dropForRebuilding(objs rebuildObjects) []rebuildDefinition {
	var defs []rebuildDefinition
	for _, con := range objs.constraints {
		rel := c.relationByOID[con.RelOID]
		if rel == nil || rel.Schema == nil || !con.ConIsLocal {
			continue
		}
		printed := *con
		if con.CheckAnalyzed != nil {
			printed.CheckExpr = c.DeparseExpr(con.CheckAnalyzed, []*RangeTableEntry{c.buildRelationRTE(rel)}, false)
		}
		defs = append(defs, rebuildDefinition{
			relOID: rel.OID,
			sql:    buildAddConstraintOp(c, rel.Schema.Name, rel.Name, &printed).SQL,
			index:  con.Type == ConstraintPK || con.Type == ConstraintUnique || con.Type == ConstraintExclude,
			obj:    rebuildObjects{constraints: []*Constraint{con}},
		})
	}
	for _, idx := range objs.indexes {
		rel := c.relationByOID[idx.RelOID]
		if rel == nil || rel.Schema == nil {
			continue
		}
		rte := []*RangeTableEntry{c.buildRelationRTE(rel)}
		printed := *idx
		printed.Exprs = make([]string, len(idx.AnalyzedExprs))
		for i, e := range idx.AnalyzedExprs {
			printed.Exprs[i] = c.DeparseExpr(e, rte, true)
		}
		printed.WhereClause = c.DeparseExpr(idx.AnalyzedWhere, rte, true)
		defs = append(defs, rebuildDefinition{
			relOID: rel.OID,
			sql:    buildCreateIndexSQL(&printed, rel, rel.Schema.Name),
			index:  true,
			obj:    rebuildObjects{indexes: []*Index{idx}},
		})
	}
	for _, con := range objs.constraints {
		if c.constraints[con.OID] != con {
			continue
		}
		if rel := c.relationByOID[con.RelOID]; rel != nil && rel.Schema != nil {
			c.removeConstraint(rel.Schema, con)
		}
	}
	for _, idx := range objs.indexes {
		if c.indexes[idx.OID] == idx && idx.Schema != nil {
			c.removeIndex(idx.Schema, idx.Name, idx)
		}
	}
	return defs
}
