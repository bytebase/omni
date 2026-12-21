package catalog

import (
	"fmt"
	"slices"
)

// notNullRenamePlan is how a migration gives a table's own not-null
// constraints the names the target gives them (PostgreSQL 18): the RENAME
// CONSTRAINTs it runs on the table, in order, and the DROP NOT NULLs that run
// before them to free a name one of them takes. They all run before the
// table's other changes. A rename the plan cannot make in an order
// PostgreSQL accepts is left out: the constraint keeps its name.
//
// The renames run in an order that frees each name before another takes
// it. Two or more that take each other's names go through a temporary name,
// as only a cycle needs one.
type notNullRenamePlan struct {
	ops []notNullRenameOp
	// renamed holds, by column, the name the plan gives the column's
	// constraint.
	renamed map[string]string
	// freeing holds the columns whose DROP NOT NULL the plan runs.
	freeing map[string]bool
	// held holds, by table OID in from, the not-null constraint names the
	// table and its descendants hold, each on its column, once the plan
	// has run; nil for a plan that renames nothing.
	held map[uint32]map[string]string
}

// notNullRenameOp is a step of a notNullRenamePlan: RENAME CONSTRAINT from
// TO to, or, with drop, DROP NOT NULL on column.
type notNullRenameOp struct {
	column   string
	from, to string
	drop     bool
}

// notNullRenameTarget is a rename the plan makes: the column's constraint,
// named cur now, takes target.
type notNullRenameTarget struct {
	column, cur, target string
	// recurses is set for an inheritable constraint, whose RENAME renames
	// the copies its descendants hold.
	recurses bool
}

// planNotNullRenames plans the renames of rel's own not-null constraints: a
// column NOT NULL in both catalogs whose constraint rel holds without
// inheriting it on both sides and whose name changes (notNullRenamed), unless
// it becomes NOT VALID (notNullReplaced, dropped and added) or the column is
// dropped and added again (generatedRebuild).
//
// pg: src/backend/commands/tablecmds.c — rename_constraint_internal
func planNotNullRenames(from, to *Catalog, rel *Relation) *notNullRenamePlan {
	plan := &notNullRenamePlan{renamed: map[string]string{}, freeing: map[string]bool{}}
	if from == nil || to == nil || rel == nil || rel.Schema == nil || !from.release.notNullConstraints || !to.release.notNullConstraints {
		return plan
	}
	toRel := to.GetRelation(rel.Schema.Name, rel.Name)
	if toRel == nil {
		return plan
	}
	var todo []*notNullRenameTarget
	for _, col := range rel.Columns {
		ti, ok := toRel.colByName[col.Name]
		if !ok || !col.NotNull || !toRel.Columns[ti].NotNull {
			continue
		}
		x, y := from.findNotNullConstraint(rel, col.AttNum), to.findNotNullConstraint(toRel, toRel.Columns[ti].AttNum)
		if !notNullRenamed(x, y) || notNullReplaced(x, y) || generatedRebuild(from, to, rel, toRel, col) {
			continue
		}
		// A foreign table drops and adds a constraint whose NO INHERIT
		// marking changes, or that becomes NOT VALID, under its new name
		// (foreignNotNullConstraintChangeOps).
		if rel.RelKind == 'f' && (x.ConNoInherit != y.ConNoInherit || x.Validated && !y.Validated) {
			continue
		}
		if !x.ConNoInherit && !notNullRenameRecurses(from, to, rel, col.Name, x.Name) {
			continue
		}
		todo = append(todo, &notNullRenameTarget{column: col.Name, cur: x.Name, target: y.Name, recurses: !x.ConNoInherit})
	}
	if len(todo) == 0 {
		return plan
	}
	s := newNotNullNameState(from, to, rel)
	plan.held = s.held
	for len(todo) > 0 {
		if i := slices.IndexFunc(todo, func(t *notNullRenameTarget) bool { return s.free(t, t.target) }); i >= 0 {
			t := todo[i]
			s.rename(t, t.target)
			plan.ops = append(plan.ops, notNullRenameOp{column: t.column, from: t.cur, to: t.target})
			plan.renamed[t.column] = t.target
			t.cur = t.target
			todo = slices.Delete(todo, i, i+1)
			continue
		}
		if column := s.freeingDrop(todo); column != "" {
			s.drop(column)
			plan.ops = append(plan.ops, notNullRenameOp{column: column, drop: true})
			plan.freeing[column] = true
			continue
		}
		t, tmp := s.cycle(todo)
		if t == nil {
			break
		}
		s.rename(t, tmp)
		plan.ops = append(plan.ops, notNullRenameOp{column: t.column, from: t.cur, to: tmp})
		t.cur = tmp
	}
	return plan
}

// notNullNamesAfterRenames returns, by table OID in from, the not-null
// constraint names rel and its descendants hold, each on its column, once
// rel's renames (planNotNullRenames) have run.
func notNullNamesAfterRenames(from, to *Catalog, rel *Relation) map[uint32]map[string]string {
	if held := planNotNullRenames(from, to, rel).held; held != nil {
		return held
	}
	return newNotNullNameState(from, to, rel).held
}

// notNullRenameRecurses reports whether RENAME CONSTRAINT of rel's
// inheritable not-null constraint name on the column reaches each copy:
// every descendant the migration keeps holds one under that name, inherited
// from no more parents than lie in rel's tree. PostgreSQL refuses the rename
// otherwise, 42704 for a descendant holding another name and 42P16 for one
// inheriting it from a parent outside the tree as well.
//
// pg: src/backend/commands/tablecmds.c — rename_constraint_internal
func notNullRenameRecurses(from, to *Catalog, rel *Relation, colName, name string) bool {
	for _, d := range from.findAllInheritors(rel) {
		if d.rel.Schema == nil || to.GetRelation(d.rel.Schema.Name, d.rel.Name) == nil {
			continue
		}
		nn := notNullOf(from, d.rel, colName)
		if nn == nil || nn.Name != name || int(nn.ConInhCount) > d.numParents {
			return false
		}
	}
	return true
}

// notNullNameState follows the not-null constraint names a table and its
// descendants hold, each on its column, as the plan renames and drops them.
// A table the migration drops, and a column it drops, hold none: they go
// before.
type notNullNameState struct {
	from, to *Catalog
	rel      *Relation
	// inheritors are rel's descendants the migration keeps, with their
	// parents in rel's tree.
	inheritors []inheritor
	held       map[uint32]map[string]string
	// taken holds every constraint name of rel and its descendants in
	// either catalog, which a temporary name avoids.
	taken map[string]bool
}

func newNotNullNameState(from, to *Catalog, rel *Relation) *notNullNameState {
	s := &notNullNameState{from: from, to: to, rel: rel, held: map[uint32]map[string]string{}, taken: map[string]bool{}}
	add := func(r *Relation) {
		toR := to.GetRelation(r.Schema.Name, r.Name)
		if toR == nil {
			return
		}
		names := map[string]string{}
		for _, con := range from.consByRel[r.OID] {
			s.taken[con.Name] = true
			if con.Type != ConstraintNotNull || len(con.Columns) != 1 {
				continue
			}
			if i := indexOfAttNum(r, con.Columns[0]); i >= 0 {
				if _, kept := toR.colByName[r.Columns[i].Name]; kept {
					names[con.Name] = r.Columns[i].Name
				}
			}
		}
		for _, con := range to.consByRel[toR.OID] {
			s.taken[con.Name] = true
		}
		s.held[r.OID] = names
	}
	add(rel)
	for _, d := range from.findAllInheritors(rel) {
		if d.rel.Schema != nil && to.GetRelation(d.rel.Schema.Name, d.rel.Name) != nil {
			s.inheritors = append(s.inheritors, d)
			add(d.rel)
		}
	}
	return s
}

// reach returns the tables t's RENAME renames a constraint of: rel, and its
// descendants for an inheritable one.
func (s *notNullNameState) reach(t *notNullRenameTarget) []*Relation {
	out := []*Relation{s.rel}
	if t.recurses {
		for _, d := range s.inheritors {
			out = append(out, d.rel)
		}
	}
	return out
}

// free reports whether no table t's RENAME reaches holds name on another
// column.
func (s *notNullNameState) free(t *notNullRenameTarget, name string) bool {
	for _, r := range s.reach(t) {
		if col, ok := s.held[r.OID][name]; ok && col != t.column {
			return false
		}
	}
	return true
}

// rename gives the constraint t names on its column, in each table its
// RENAME reaches, name.
func (s *notNullNameState) rename(t *notNullRenameTarget, name string) {
	for _, r := range s.reach(t) {
		if s.held[r.OID][t.cur] == t.column {
			delete(s.held[r.OID], t.cur)
			s.held[r.OID][name] = t.column
		}
	}
}

// droppable reports whether ALTER COLUMN ... DROP NOT NULL of column runs on
// rel in the migration and can go first: rel holds the constraint without
// inheriting it, the column stays and becomes nullable, and no DROP
// IDENTITY must come before.
func (s *notNullNameState) droppable(column string) bool {
	fi, ok := s.rel.colByName[column]
	if !ok {
		return false
	}
	toRel := s.to.GetRelation(s.rel.Schema.Name, s.rel.Name)
	ti, ok := toRel.colByName[column]
	if !ok {
		return false
	}
	a, b := s.rel.Columns[fi], toRel.Columns[ti]
	nn := s.from.findNotNullConstraint(s.rel, a.AttNum)
	return a.NotNull && !b.NotNull && a.Identity == 0 && nn != nil && nn.ConInhCount == 0 &&
		!generatedRebuild(s.from, s.to, s.rel, toRel, a)
}

// drop removes the constraint rel's DROP NOT NULL of column drops, with the
// copies it takes along: a descendant's copy goes when it is not the
// descendant's own and the last parent holding it drops it. A NO INHERIT
// constraint has no copies, so the walk stops at one.
//
// pg: src/backend/commands/tablecmds.c — dropconstraint_internal
func (s *notNullNameState) drop(column string) {
	counts := map[uint32]int{}
	var walk func(r *Relation)
	walk = func(r *Relation) {
		names := s.held[r.OID]
		for name, col := range names {
			if col == column {
				delete(names, name)
			}
		}
		if nn := notNullOf(s.from, r, column); nn != nil && nn.ConNoInherit {
			return
		}
		for _, oid := range s.from.findChildRelations(r.OID) {
			child := s.from.relationByOID[oid]
			nn := notNullOf(s.from, child, column)
			if child == nil || nn == nil || s.held[child.OID] == nil {
				continue
			}
			if _, ok := counts[oid]; !ok {
				counts[oid] = int(nn.ConInhCount)
			}
			if counts[oid] == 1 && !nn.ConIsLocal {
				walk(child)
				continue
			}
			counts[oid]--
		}
	}
	walk(s.rel)
}

// freeingDrop returns a column of rel whose DROP NOT NULL frees, in every
// table it reaches, the name a pending rename takes, or "".
func (s *notNullNameState) freeingDrop(todo []*notNullRenameTarget) string {
	for _, t := range todo {
		for _, r := range s.reach(t) {
			column, ok := s.held[r.OID][t.target]
			if !ok || column == t.column || !s.droppable(column) {
				continue
			}
			trial := s.clone()
			trial.drop(column)
			if trial.free(t, t.target) {
				return column
			}
		}
	}
	return ""
}

// cycle returns a pending rename to move aside to a temporary name, and the
// name: one whose name another pending rename takes, around a cycle of
// renames each of which waits only for the next to free its name.
func (s *notNullNameState) cycle(todo []*notNullRenameTarget) (*notNullRenameTarget, string) {
	// waitsOn returns the pending rename whose constraint holds t's
	// target in every table t's RENAME reaches that holds it, or nil.
	waitsOn := func(t *notNullRenameTarget) *notNullRenameTarget {
		var next *notNullRenameTarget
		for _, r := range s.reach(t) {
			column, ok := s.held[r.OID][t.target]
			if !ok || column == t.column {
				continue
			}
			i := slices.IndexFunc(todo, func(u *notNullRenameTarget) bool {
				return u.column == column && u.cur == t.target && (r == s.rel || u.recurses)
			})
			if i < 0 || next != nil && next != todo[i] {
				return nil
			}
			next = todo[i]
		}
		return next
	}
	for _, start := range todo {
		members := []*notNullRenameTarget{start}
		for t := waitsOn(start); t != nil && t != start && len(members) <= len(todo); t = waitsOn(t) {
			members = append(members, t)
		}
		if len(members) < 2 || waitsOn(members[len(members)-1]) != start {
			continue
		}
		for k := 1; ; k++ {
			if tmp := fmt.Sprintf("__omni_not_null_%d", k); !s.taken[tmp] {
				s.taken[tmp] = true
				return start, tmp
			}
		}
	}
	return nil, ""
}

func (s *notNullNameState) clone() *notNullNameState {
	c := *s
	c.held = make(map[uint32]map[string]string, len(s.held))
	for oid, names := range s.held {
		c.held[oid] = make(map[string]string, len(names))
		for name, col := range names {
			c.held[oid][name] = col
		}
	}
	return &c
}

// notNullRenameOps writes plan's steps on rel, named tableName, for a table
// the migration alters with alterStmt: ALTER COLUMN ... DROP NOT NULL with
// it, and RENAME CONSTRAINT with ALTER TABLE, which renames a foreign
// table's too (ALTER FOREIGN TABLE has none). They run before the table's
// other changes.
func notNullRenameOps(plan *notNullRenamePlan, alterStmt, tableName, schemaName, relName string, relOID uint32, nnTracker *nnMigrationNameTracker, schemaOID uint32) []MigrationOp {
	var ops []MigrationOp
	for _, step := range plan.ops {
		sql := fmt.Sprintf("ALTER TABLE %s RENAME CONSTRAINT %s TO %s", tableName, quoteIdentifier(step.from), quoteIdentifier(step.to))
		if step.drop {
			sql = fmt.Sprintf("%s %s ALTER COLUMN %s DROP NOT NULL", alterStmt, tableName, quoteIdentifier(step.column))
		} else {
			nnTracker.remove(schemaOID, step.from)
			nnTracker.add(schemaOID, step.to)
		}
		ops = append(ops, MigrationOp{
			Type:          OpAlterTable,
			SchemaName:    schemaName,
			ObjectName:    relName,
			SQL:           sql,
			Transactional: true,
			Phase:         PhaseMain,
			ObjType:       'r',
			ObjOID:        relOID,
			Priority:      PriorityTable,
		})
	}
	return ops
}

// withoutFreeingDrops leaves out of a column's ops the DROP NOT NULL plan
// runs first.
func withoutFreeingDrops(plan *notNullRenamePlan, alterStmt, tableName, column string, ops []MigrationOp) []MigrationOp {
	if !plan.freeing[column] {
		return ops
	}
	sql := fmt.Sprintf("%s %s ALTER COLUMN %s DROP NOT NULL", alterStmt, tableName, quoteIdentifier(column))
	return slices.DeleteFunc(ops, func(op MigrationOp) bool { return op.SQL == sql })
}

// setNotNullRenameReaches reports whether a RENAME of the constraint SET NOT
// NULL gives rel's column reaches each copy it makes: no descendant holds a
// not-null constraint of its own on the column, or gains one before
// (descendantNotNullAddOps), and none inherits the column from a parent
// outside rel's tree too.
func setNotNullRenameReaches(from, to *Catalog, rel *Relation, colName string) bool {
	if from == nil || rel == nil {
		return true
	}
	for _, d := range from.findAllInheritors(rel) {
		if d.rel.Schema == nil {
			continue
		}
		toD := to.GetRelation(d.rel.Schema.Name, d.rel.Name)
		if toD == nil {
			continue
		}
		if notNullOf(from, d.rel, colName) != nil || len(relationParents(d.rel)) > d.numParents {
			return false
		}
		if nn := notNullOf(to, toD, colName); nn != nil && nn.ConIsLocal {
			return false
		}
	}
	return true
}
