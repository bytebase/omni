package review

import (
	"strings"

	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
)

// tableOf resolves the table an index or trigger statement names, which
// must be a base table. It returns false when the walk does not follow
// the statement on it: a temporary table, or one it cannot tell.
func (b *builder) tableOf(tr *ast.TableRef) (tableRef, bool, bool) {
	r, st := b.ref(tr)
	switch st {
	case refFailed:
		return r, false, true
	case refUnknown:
		return r, false, false
	}
	f, temp, _ := b.resolve(r)
	if temp || f == walk.Unknown {
		return r, false, false
	}
	b.tableNeeds(r)
	return r, true, true
}

// indexInOtherDatabase is the text for an index name qualified with a database its table
// is not in.
func indexInOtherDatabase(schema, table string) string {
	return "The index is named in database `" + ident(schema) + "`, which `" + table + "` is not in."
}

func (b *builder) createIndex(v *ast.CreateIndexStmt) bool {
	r, ok, lowered := b.tableOf(v.Table)
	if !ok {
		return lowered
	}
	rng := b.anchor()
	// The name's own database must exist and be the table's: 1049 for one that does not
	// exist and 1235 for any other (verified on 4.3.5). The sync lists one database, so a
	// name it does not know may be either, and the statement fails both ways.
	if v.IndexSchema != "" {
		if d, ok := b.key(spaceDatabase, v.IndexSchema); ok && d != r.db {
			if f, _ := b.l.Lookup(dbKey(d)); f == walk.Absent {
				b.databaseNeeds(d, v.IndexSchema, rng)
			} else {
				b.fail(rng, nil, review.CrossDatabaseReference, indexInOtherDatabase(v.IndexSchema, r.written))
			}
			return true
		}
	}
	if b.tooLong(spaceIndex, v.IndexName, rng) {
		return true
	}
	k, ok := b.key(spaceIndex, v.IndexName)
	if !ok || k == primaryIndex {
		// PRIMARY is a secondary index's name here, which the sync does not
		// tell from the primary key (verified on 4.3.5).
		return false
	}
	ik := idxKey(r.db, r.name, k)
	if v.IfNotExists {
		b.Next()
		b.Optional()
	} else {
		b.need(ik, walk.Absent, nil, rng, "", alreadyExists("index", ident(v.IndexName), r.written)) // 1061
	}
	b.Set(ik, walk.Present, "")
	return true
}

func (b *builder) dropIndex(v *ast.DropIndexStmt) bool {
	if k, ok := b.key(spaceIndex, v.Name); ok && k == primaryIndex {
		// OceanBase drops a secondary index of the name, never the primary
		// key (1091 for a table with only that; verified on 4.3.5).
		return false
	}
	r, ok, lowered := b.tableOf(v.Table)
	if !ok {
		return lowered
	}
	return b.dropIndexName(r, v.Name, b.anchor())
}

func (b *builder) createView(v *ast.CreateViewStmt) bool {
	r, st := b.ref(v.Name)
	switch st {
	case refFailed:
		return true
	case refUnknown:
		return false
	}
	if b.tooLong(spaceRelation, v.Name.Name, r.rng) {
		return true
	}
	if v.Name.Schema != "" {
		b.databaseNeeds(r.db, v.Name.Schema, r.rng) // 1049
	}
	b.queryNeeds(v.Select, nil)
	k := relKey(r.db, r.name)
	if v.OrReplace && b.w.materialized[k] {
		b.fail(r.rng, nil, review.WrongObjectKind, wrongKind(r.written, "materialized view", "view"))
		return true
	}
	if v.OrReplace {
		if f, _ := b.l.Lookup(k); f == walk.Present {
			b.needKind(k, []string{relView}, r.rng, "", r.written, "view") // 1347
		}
	} else {
		b.needFree(k, r.rng, r.written, relView) // 1050
	}
	b.Set(k, walk.Present, relView)
	return true
}

// Materialized view log states. A table the snapshot lists has none known, so
// a log of it may exist.
const (
	materializedLogUnknown = iota
	materializedLogPresent
	materializedLogAbsent
)

// Materialized view log operations.
const (
	materializedLogCreate = iota
	materializedLogAlter
	materializedLogDrop
)

// materializedViewLog follows a materialized view log statement to its base
// table. The walk models no log itself, but every form requires the table to
// exist and be a base table, and it keeps whether a log of the table does.
func (b *builder) materializedViewLog(tr *ast.TableRef, op int, replace bool) bool {
	r, ok, lowered := b.tableOf(tr)
	if !ok {
		return lowered
	}
	k := relKey(r.db, r.name)
	if b.w.materialized[k] {
		b.fail(r.rng, nil, review.WrongObjectKind, wrongKind(r.written, "materialized view", "table"))
		return true
	}
	state := b.w.materializedLogs[k]
	switch op {
	case materializedLogCreate:
		if state == materializedLogPresent && !replace {
			b.fail(r.rng, nil, review.NameTaken, alreadyExists("materialized view log", r.written, ""))
			return true
		}
		state = materializedLogPresent
	case materializedLogAlter:
		if state == materializedLogAbsent {
			b.fail(r.rng, nil, review.ObjectNotFound, notFound("materialized view log", r.written, ""))
			return true
		}
		state = materializedLogPresent
	case materializedLogDrop:
		if state == materializedLogAbsent {
			b.fail(r.rng, nil, review.ObjectNotFound, notFound("materialized view log", r.written, ""))
			return true
		}
		state = materializedLogAbsent
	}
	b.w.materializedLogs[k] = state
	return true
}

// createMaterializedView follows CREATE MATERIALIZED VIEW. The walk models a
// materialized view as a relation of no kind, as a snapshot's own materialized
// views are (walk_snapshot.go); it does not follow the view's body or its
// refresh options.
func (b *builder) createMaterializedView(v *ast.CreateMaterializedViewStmt) bool {
	r, st := b.ref(v.Name)
	switch st {
	case refFailed:
		return true
	case refUnknown:
		return false
	}
	if b.tooLong(spaceRelation, v.Name.Name, r.rng) {
		return true
	}
	if v.Name.Schema != "" {
		b.databaseNeeds(r.db, v.Name.Schema, r.rng) // 1049
	}
	k := relKey(r.db, r.name)
	b.needFree(k, r.rng, r.written, "materialized view")
	b.Set(k, walk.Present, "")
	b.w.materialized[k] = true
	return true
}

// alterMaterializedView follows ALTER MATERIALIZED VIEW, which names an object
// the walk holds as a relation of no kind.
func (b *builder) alterMaterializedView(v *ast.AlterMaterializedViewStmt) bool {
	r, st := b.ref(v.Name)
	switch st {
	case refFailed:
		return true
	case refOK:
		k := relKey(r.db, r.name)
		switch f, kind := b.l.Lookup(k); {
		case b.w.materialized[k]:
		case f == walk.Present:
			b.fail(r.rng, nil, review.WrongObjectKind, wrongKind(r.written, relWord(k, kind), "materialized view"))
		case f == walk.Absent:
			b.fail(r.rng, nil, review.ObjectNotFound, notFound("materialized view", r.written, ""))
		}
	}
	return true
}

func (b *builder) alterView(v *ast.AlterViewStmt) bool {
	r, st := b.ref(v.Name)
	switch st {
	case refFailed:
		return true
	case refOK:
		k := relKey(r.db, r.name)
		if b.w.materialized[k] {
			b.fail(r.rng, nil, review.WrongObjectKind, wrongKind(r.written, "materialized view", "view"))
			return true
		}
		b.needKind(k, []string{relView}, r.rng, notFound("view", r.written, ""), r.written, "view") // 1146, 1347
		b.queryNeeds(v.Select, nil)
	}
	return true
}

// dropView follows DROP VIEW, which looks every view up first.
func (b *builder) dropView(v *ast.DropViewStmt) bool {
	if v.Materialized {
		return b.dropMaterializedView(v)
	}
	b.Order = walk.Lookups
	for _, t := range v.Views {
		b.Next()
		r, st := b.ref(t)
		switch st {
		case refFailed:
			return true
		case refUnknown:
			return false
		}
		k := relKey(r.db, r.name)
		if b.w.materialized[k] {
			b.fail(r.rng, nil, review.WrongObjectKind, wrongKind(r.written, "materialized view", "view"))
			return true
		}
		f, kind := b.l.Lookup(k)
		switch {
		case !v.IfExists:
			b.needKind(k, []string{relView}, r.rng, notFound("view", r.written, ""), r.written, "view") // 1051, 1347
		case f == walk.Present && kind == relTable:
			// OceanBase refuses IF EXISTS of a table too (1347, verified on
			// 4.3.5), which a temporary table of the name may shadow.
			if tf, _ := b.l.Lookup(tempKey(r.db, r.name)); tf == walk.Absent {
				b.needKind(k, []string{relView}, r.rng, "", r.written, "view")
			}
		}
		switch {
		case kind == relView:
			b.Set(k, walk.Absent, "")
		case f == walk.Present && kind == "":
			b.Set(k, walk.Unknown, "")
		}
	}
	return true
}

// dropMaterializedView follows DROP MATERIALIZED VIEW. A materialized view is
// a relation of no kind, so any relation of the name may be the one the
// statement drops.
func (b *builder) dropMaterializedView(v *ast.DropViewStmt) bool {
	b.Order = walk.Lookups
	var cleared []walk.Key
	for _, t := range v.Views {
		b.Next()
		r, st := b.ref(t)
		switch st {
		case refFailed:
			return true
		case refUnknown:
			return false
		}
		k := relKey(r.db, r.name)
		f, kind := b.l.Lookup(k)
		switch {
		case b.w.materialized[k]:
			if f == walk.Present {
				b.Set(k, walk.Absent, "")
				cleared = append(cleared, k)
			} else if !v.IfExists {
				b.fail(r.rng, nil, review.ObjectNotFound, notFound("materialized view", r.written, ""))
			}
		case f == walk.Present:
			// A known table, view or external table is the wrong kind even
			// under IF EXISTS.
			b.fail(r.rng, nil, review.WrongObjectKind, wrongKind(r.written, relWord(k, kind), "materialized view"))
		case !v.IfExists && f == walk.Absent:
			b.fail(r.rng, nil, review.ObjectNotFound, notFound("materialized view", r.written, ""))
		}
	}
	for _, k := range cleared {
		delete(b.w.materialized, k)
	}
	return true
}

// createTrigger follows CREATE TRIGGER [IF NOT EXISTS]. Trigger names are
// unique in the database and compare without case; the walk claims a name
// taken only in the spelling it has.
func (b *builder) createTrigger(v *ast.CreateTriggerStmt) bool {
	r, ok, lowered := b.tableOf(v.Table)
	if !ok {
		return lowered
	}
	if b.w.materialized[relKey(r.db, r.name)] {
		b.fail(r.rng, nil, review.WrongObjectKind, wrongKind(r.written, "materialized view", "table"))
		return true
	}
	rng := b.anchor()
	if b.tooLong(spaceTrigger, v.Name, rng) {
		return true
	}
	// The trigger's own database must be its table's: 1049 for one that does
	// not exist and 1435 for any other.
	if v.Schema != "" {
		if d, ok := b.key(spaceDatabase, v.Schema); ok && d != r.db {
			b.fail(rng, nil, review.TriggerSchemaMismatch, "Trigger "+review.Code(ident(v.Schema)+"."+ident(v.Name))+" and table "+review.Code(r.written)+" are in different databases.")
			return true
		}
	}
	k, ok := b.key(spaceTrigger, v.Name)
	if !ok {
		return false
	}
	tk := objKey(spaceTrigger, r.db, k)
	f, spelling := b.l.Lookup(tk)
	switch {
	case f == walk.Present && spelling == v.Name:
		if !v.IfNotExists {
			b.need(tk, walk.Absent, nil, rng, "", alreadyExists("trigger", ident(v.Name), "")) // 5734, 5735
		}
	case f == walk.Present:
		// A case variant, or a spelling the walk does not have.
		b.Set(tk, walk.Unknown, "")
	case f == walk.Unknown:
		b.Set(tk, walk.Present, "")
	default:
		b.Set(tk, walk.Present, v.Name)
	}
	rel := relKey(r.db, r.name)
	b.Session(func() { b.w.triggered[rel] = true })
	return true
}

// dropTrigger follows DROP TRIGGER. The key is Absent after it only when it
// held that one spelling.
func (b *builder) dropTrigger(v *ast.DropTriggerStmt) bool {
	k, db, st := b.dbObject(spaceTrigger, v.Name)
	if st != refOK {
		return st == refFailed
	}
	tk := objKey(spaceTrigger, db, k)
	if !v.IfExists {
		b.need(tk, walk.Present, nil, b.anchor(), notFound("trigger", table(v.Name), ""), "") // 1360
	}
	if f, spelling := b.l.Lookup(tk); f == walk.Present && spelling == v.Name.Name || f == walk.Absent {
		b.Set(tk, walk.Absent, "")
	} else {
		b.Set(tk, walk.Unknown, "")
	}
	return true
}

// dbObject resolves the name of a trigger, routine, or event, which a
// database may qualify. With no database selected, an unqualified name
// fails, IF EXISTS or not (1046, verified), but for DROP FUNCTION
// (dropRoutine).
func (b *builder) dbObject(space string, tr *ast.TableRef) (string, string, refState) {
	if tr == nil {
		return "", "", refUnknown
	}
	k, ok := b.key(space, tr.Name)
	if !ok {
		return "", "", refUnknown
	}
	if tr.Schema != "" {
		db, ok := b.key(spaceDatabase, tr.Schema)
		if !ok {
			return "", "", refUnknown
		}
		return k, db, refOK
	}
	switch {
	case b.w.lost:
		return "", "", refUnknown
	case b.w.noDatabase:
		b.fail(b.anchor(), []walk.Key{dbKey(b.w.current)}, review.NoCurrentSchema, noDatabase(table(tr)))
		return "", "", refFailed
	}
	return k, b.w.current, refOK
}

// createdObject resolves the name of a routine or event a statement
// creates, or an event is renamed to: a database it names must exist
// (1049, verified).
func (b *builder) createdObject(space string, tr *ast.TableRef) (string, string, refState) {
	k, db, st := b.dbObject(space, tr)
	if st == refOK && tr.Schema != "" {
		b.databaseNeeds(db, tr.Schema, b.anchor())
	}
	return k, db, st
}

func routineSpace(procedure bool) (string, string) {
	if procedure {
		return spaceProcedure, "procedure"
	}
	return spaceFunction, "function"
}

func (b *builder) createRoutine(v *ast.CreateFunctionStmt) bool {
	if v.Soname != "" {
		// A loadable function lives in no database.
		return true
	}
	space, word := routineSpace(v.IsProcedure)
	k, db, st := b.createdObject(space, v.Name)
	if st != refOK {
		return st == refFailed
	}
	if b.tooLong(space, v.Name.Name, b.anchor()) {
		return true
	}
	rk := objKey(space, db, k)
	if !v.IfNotExists && !v.OrReplace {
		b.need(rk, walk.Absent, nil, b.anchor(), "", alreadyExists(word, table(v.Name), "")) // 1304
	}
	b.Set(rk, walk.Present, "")
	return true
}

func (b *builder) alterRoutine(v *ast.AlterRoutineStmt) bool {
	space, word := routineSpace(v.IsProcedure)
	if k, db, st := b.dbObject(space, v.Name); st == refOK {
		b.need(objKey(space, db, k), walk.Present, nil, b.anchor(), notFound(word, table(v.Name), ""), "") // 1305
	}
	return true
}

// dropRoutine follows DROP PROCEDURE and DROP FUNCTION. With no database
// selected, DROP FUNCTION IF EXISTS of an unqualified name succeeds (verified
// on 4.3.5), and the walk judges neither form.
func (b *builder) dropRoutine(v *ast.DropRoutineStmt) bool {
	space, word := routineSpace(v.IsProcedure)
	if !v.IsProcedure && v.Name != nil && v.Name.Schema == "" && b.w.noDatabase && !b.w.lost {
		return true
	}
	k, db, st := b.dbObject(space, v.Name)
	if st != refOK {
		return st == refFailed
	}
	rk := objKey(space, db, k)
	if !v.IfExists {
		b.need(rk, walk.Present, nil, b.anchor(), notFound(word, table(v.Name), ""), "") // 1305
	}
	b.Set(rk, walk.Absent, "")
	return true
}

// event resolves an event name. OceanBase splits a quoted one at its period,
// `shop.e` e of shop (verified on 4.3.5), which the walk does not follow.
func (b *builder) event(name string) (walk.Key, refState) {
	if strings.Contains(name, ".") {
		return walk.Key{}, refUnknown
	}
	k, db, st := b.dbObject(spaceEvent, &ast.TableRef{Name: name})
	return objKey(spaceEvent, db, k), st
}

func (b *builder) createEvent(v *ast.CreateEventStmt) bool {
	ek, st := b.event(v.Name)
	if st != refOK {
		return st == refFailed
	}
	if !v.IfNotExists {
		b.need(ek, walk.Absent, nil, b.anchor(), "", alreadyExists("event", ident(v.Name), "")) // 1537
	}
	b.Set(ek, walk.Present, "")
	return true
}

func (b *builder) alterEvent(v *ast.AlterEventStmt) bool {
	ek, st := b.event(v.Name)
	if st != refOK {
		return st == refFailed
	}
	if v.RenameTo != "" {
		nk, st := b.event(v.RenameTo)
		if st != refOK {
			return st == refFailed
		}
		b.need(ek, walk.Present, nil, b.anchor(), notFound("event", ident(v.Name), ""), "") // 1539
		if nk != ek {
			b.need(nk, walk.Absent, nil, b.anchor(), "", alreadyExists("event", ident(v.RenameTo), "")) // 1537
			b.Set(ek, walk.Absent, "")
		}
		b.Set(nk, walk.Present, "")
		return true
	}
	b.need(ek, walk.Present, nil, b.anchor(), notFound("event", ident(v.Name), ""), "") // 1539
	return true
}

func (b *builder) dropEvent(v *ast.DropEventStmt) bool {
	ek, st := b.event(v.Name)
	if st != refOK {
		return st == refFailed
	}
	if !v.IfExists {
		b.need(ek, walk.Present, nil, b.anchor(), notFound("event", ident(v.Name), ""), "") // 1539
	}
	b.Set(ek, walk.Absent, "")
	return true
}

// singleTarget returns an UPDATE's or DELETE's target when it names one
// table, nil for a join, whose targets the walk does not follow.
func singleTarget(exprs []ast.TableExpr) []*ast.TableRef {
	if len(exprs) == 1 {
		if t, ok := exprs[0].(*ast.TableRef); ok {
			return []*ast.TableRef{t}
		}
	}
	return nil
}

// dml follows INSERT, REPLACE, UPDATE, DELETE, and LOAD DATA: each target
// must exist (1146), as a table, a temporary table, or a view. A trigger
// it fires, or a stored function it calls, may create or drop temporary
// tables; nothing else (spec §6).
//
// A table the walk does not know, a view's base tables, and the tables of
// a join may be in another database, whose triggers the walk does not
// know either.
func (b *builder) dml(n ast.Node, targets []*ast.TableRef) bool {
	fires := targets == nil
	for _, t := range targets {
		r, st := b.ref(t)
		switch st {
		case refFailed:
			return true
		case refUnknown:
			fires = true
			continue
		}
		f, temp, kind := b.resolve(r)
		switch {
		case temp:
		case f == walk.Absent:
			b.need(relKey(r.db, r.name), walk.Present, nil, r.rng, notFound("", r.written, ""), "") // 1146
		case f == walk.Unknown, kind != relTable:
			fires = true
		default:
			fires = fires || b.w.anyTrigger || b.w.triggered[relKey(r.db, r.name)]
		}
	}
	if fires || b.callsStoredFunction(n) {
		b.forgetTemporary()
	}
	return true
}

// set follows SET: foreign_key_checks of the session changes whether a
// foreign key's target is checked. A global setting reaches only later
// sessions, and each assignment has a scope of its own (verified on 4.3.5):
// SET GLOBAL foreign_key_checks = 1, foreign_key_checks = 0 turns the session's
// checks off. An assignment after one to DEFAULT does not take its value.
func (b *builder) set(v *ast.SetStmt) bool {
	if b.callsStoredFunction(v) {
		b.forgetTemporary()
	}
	besideDefault := false
	for _, a := range v.Assignments {
		if sessionVariable(a) == "foreign_key_checks" {
			on := setSwitch(a.Value)
			if besideDefault {
				on = review.SwitchUnknown
			}
			b.Session(func() { b.w.fkChecks = on })
		}
		if _, ok := a.Value.(*ast.DefaultExpr); ok {
			besideDefault = true
		}
	}
	return true
}

// sessionVariable returns the variable of the session an assignment sets, in
// lower case, "" for a global one or none.
func sessionVariable(a *ast.Assignment) string {
	if a.Column == nil {
		return ""
	}
	name := strings.ToLower(a.Column.Column)
	if scoped, ok := strings.CutPrefix(name, "@@"); ok {
		for _, prefix := range []string{"session.", "local."} {
			scoped = strings.TrimPrefix(scoped, prefix)
		}
		if strings.Contains(scoped, ".") {
			return ""
		}
		return scoped
	}
	switch strings.ToUpper(a.Scope) {
	case "GLOBAL", "PERSIST", "PERSIST_ONLY":
		return ""
	}
	return name
}

// setSwitch reads the value foreign_key_checks is set to.
func setSwitch(value ast.ExprNode) review.Switch {
	word := ""
	switch x := value.(type) {
	case *ast.IntLit:
		if x.Value != 0 {
			return review.SwitchOn
		}
		return review.SwitchOff
	case *ast.BoolLit:
		if x.Value {
			return review.SwitchOn
		}
		return review.SwitchOff
	case *ast.StringLit:
		word = x.Value
	case *ast.ColumnRef:
		if x.Table == "" {
			word = x.Column
		}
	}
	switch strings.ToLower(word) {
	case "on", "true", "1":
		return review.SwitchOn
	case "off", "false", "0":
		return review.SwitchOff
	}
	return review.SwitchUnknown
}
