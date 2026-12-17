package review

import (
	"strings"

	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
)

// statement lowers one statement (spec §5), false when the walk does not
// follow it, which ends the walk before it.
func (b *builder) statement(n ast.Node) bool {
	switch v := n.(type) {
	case *ast.CreateDatabaseStmt:
		return b.createDatabase(v)
	case *ast.DropDatabaseStmt:
		return b.dropDatabase(v)
	case *ast.AlterDatabaseStmt:
		return b.alterDatabase(v)
	case *ast.UseStmt:
		return b.use(v)
	case *ast.CreateTableStmt:
		if v.External {
			return b.createExternalTable(v)
		}
		return b.createTable(v)
	case *ast.AlterTableStmt:
		if v.External {
			return b.alterExternalTable(v)
		}
		return b.alterTable(v)
	case *ast.RenameTableStmt:
		return b.renameTable(v)
	case *ast.DropTableStmt:
		return b.dropTable(v)
	case *ast.TruncateStmt:
		return b.truncate(v)
	case *ast.CreateIndexStmt:
		return b.createIndex(v)
	case *ast.DropIndexStmt:
		return b.dropIndex(v)
	case *ast.CreateViewStmt:
		return b.createView(v)
	case *ast.CreateMaterializedViewStmt:
		return b.createMaterializedView(v)
	case *ast.AlterViewStmt:
		return b.alterView(v)
	case *ast.AlterMaterializedViewStmt:
		return b.alterMaterializedView(v)
	case *ast.DropViewStmt:
		return b.dropView(v)
	case *ast.CreateMaterializedViewLogStmt:
		return b.materializedViewLog(v.Table, materializedLogCreate, v.OrReplace)
	case *ast.AlterMaterializedViewLogStmt:
		return b.materializedViewLog(v.Table, materializedLogAlter, false)
	case *ast.DropMaterializedViewLogStmt:
		return b.materializedViewLog(v.Table, materializedLogDrop, false)
	case *ast.CreateTriggerStmt:
		return b.createTrigger(v)
	case *ast.DropTriggerStmt:
		return b.dropTrigger(v)
	case *ast.CreateFunctionStmt:
		return b.createRoutine(v)
	case *ast.AlterRoutineStmt:
		return b.alterRoutine(v)
	case *ast.DropRoutineStmt:
		return b.dropRoutine(v)
	case *ast.CreateEventStmt:
		return b.createEvent(v)
	case *ast.AlterEventStmt:
		return b.alterEvent(v)
	case *ast.DropEventStmt:
		return b.dropEvent(v)
	case *ast.ObjectDDLStmt:
		return b.sequence(v)
	case *ast.InsertStmt:
		return b.dml(n, []*ast.TableRef{v.Table})
	case *ast.LoadDataStmt:
		return b.dml(n, []*ast.TableRef{v.Table})
	case *ast.UpdateStmt:
		return b.dml(n, singleTarget(v.Tables))
	case *ast.DeleteStmt:
		if v.Using != nil {
			return b.dml(n, nil)
		}
		return b.dml(n, singleTarget(v.Tables))
	case *ast.SetStmt:
		return b.set(v)
	// OceanBase has no EXPLAIN ANALYZE (oceanbase/parser/explain_forms_test.go), so an EXPLAIN reports a plan and
	// never runs the statement it carries.
	case *ast.SelectStmt, *ast.DoStmt, *ast.ValuesStmt, *ast.ExplainStmt:
		if b.callsStoredFunction(n) {
			b.forgetTemporary()
		}
		return true
	case *ast.CatalogStmt:
		// SET CATALOG switches the session to another catalog, which the ledger
		// does not hold: mark the session database unknown as USE catalog.db does.
		if v.Action == "SET" {
			b.Session(func() { b.w.lost = true })
		}
		return true
	case *ast.BeginStmt, *ast.CommitStmt, *ast.SavepointStmt, *ast.SetTransactionStmt, *ast.UnlockTablesStmt,
		*ast.ShowStmt, *ast.HelpStmt, *ast.AnalyzeTableStmt, *ast.OptimizeTableStmt, *ast.CheckTableStmt,
		*ast.ChecksumTableStmt, *ast.RepairTableStmt, *ast.FlushStmt,
		*ast.GrantStmt, *ast.RevokeStmt, *ast.GrantRoleStmt, *ast.RevokeRoleStmt, *ast.SetRoleStmt, *ast.SetDefaultRoleStmt,
		*ast.CreateUserStmt, *ast.AlterUserStmt, *ast.DropUserStmt, *ast.RenameUserStmt,
		*ast.CreateRoleStmt, *ast.DropRoleStmt, *ast.SetPasswordStmt,
		*ast.MethodOptStmt,
		// PURGE empties the recycle bin, and restore points, database links and
		// dump-memory diagnostics change no table, column or index the walk
		// keeps. FLASHBACK restores a dropped object from the recycle bin, which
		// the ledger does not model, so it falls through to return false and
		// stops the walk as ROLLBACK does.
		*ast.PurgeStmt, *ast.RestorePointStmt, *ast.DatabaseLinkStmt,
		*ast.DumpMemoryStmt:
		// None changes a name the walk keeps. SAVEPOINT and RELEASE keep
		// what the change did; a ROLLBACK, which undoes it, is not here.
		// RENAME USER and SET PASSWORD join the other user statements:
		// both parsed already, and both reached the default arm, so
		// either one in the middle of a change script ended the walk and
		// hid every finding below it.
		return true
	}
	return false
}

// tableNeeds adds the check that a statement's table exists as a base
// table (1146 missing, 1347 a view).
func (b *builder) tableNeeds(r tableRef) {
	b.needKind(relKey(r.db, r.name), []string{relTable}, r.rng, notFound("table", r.written, ""), r.written, "table")
}

// databaseNeeds adds the check that a database exists (1049).
func (b *builder) databaseNeeds(db, written string, rng review.Range) {
	b.need(dbKey(db), walk.Present, nil, rng, notFound("database", ident(written), ""), "")
}

func (b *builder) createDatabase(v *ast.CreateDatabaseStmt) bool {
	rng := b.anchor()
	if b.tooLong(spaceDatabase, v.Name, rng) {
		return true
	}
	d, ok := b.key(spaceDatabase, v.Name)
	if !ok {
		return false
	}
	k := dbKey(d)
	prior, _ := b.l.Lookup(k)
	if !v.IfNotExists {
		b.need(k, walk.Absent, nil, rng, "", alreadyExists("database", ident(v.Name), "")) // 1007
		prior = walk.Absent
	}
	switch prior {
	case walk.Absent:
		b.Set(k, walk.Present, "")
		b.clearDatabase(d)
	case walk.Unknown:
		b.Set(k, walk.Present, "")
	}
	return true
}

func (b *builder) dropDatabase(v *ast.DropDatabaseStmt) bool {
	d, ok := b.key(spaceDatabase, v.Name)
	if !ok {
		return false
	}
	k := dbKey(d)
	if !v.IfExists {
		b.need(k, walk.Present, nil, b.anchor(), notFound("database", ident(v.Name), ""), "") // 1008
	}
	b.Set(k, walk.Absent, "")
	b.clearDatabase(d)
	if !b.w.lost && d == b.w.current {
		b.Session(func() { b.w.noDatabase = true })
	}
	return true
}

// clearDatabase records that a database holds nothing. DROP DATABASE takes the
// session's temporary tables in it too (verified on 4.3.5).
func (b *builder) clearDatabase(d string) {
	for _, space := range []string{spaceRelation, spaceTemporary, spaceColumn, spaceIndex, spaceForeignKey, spaceTableForeignKey, spaceTrigger, spaceProcedure, spaceFunction, spaceEvent} {
		b.Clear(walk.Scope{Space: space, Parent: walk.Path(d), Deep: true})
	}
	for k := range b.w.materialized {
		if names := walk.Names(k.Parent); len(names) > 0 && names[0] == d {
			delete(b.w.materialized, k)
		}
	}
	for k := range b.w.materializedLogs {
		if names := walk.Names(k.Parent); len(names) > 0 && names[0] == d {
			delete(b.w.materializedLogs, k)
		}
	}
}

// alterDatabase follows ALTER DATABASE, of the current database when it
// names none, which fails once that is dropped (1046, verified).
func (b *builder) alterDatabase(v *ast.AlterDatabaseStmt) bool {
	if v.Name == "" {
		if b.w.noDatabase && !b.w.lost {
			b.fail(b.anchor(), []walk.Key{dbKey(b.w.current)}, review.NoCurrentSchema, noDatabase("ALTER DATABASE"))
		}
		return true
	}
	d, ok := b.key(spaceDatabase, v.Name)
	if ok {
		b.databaseNeeds(d, v.Name, b.anchor())
	}
	return true
}

func (b *builder) use(v *ast.UseStmt) bool {
	// `USE catalog.db` selects a database of another catalog, which the ledger
	// does not hold: the session's database is unknown rather than the local
	// database of that name.
	if v.Catalog != "" {
		b.Session(func() { b.w.lost = true })
		return true
	}
	d, ok := b.key(spaceDatabase, v.Database)
	if !ok {
		b.Session(func() { b.w.lost = true })
		return true
	}
	b.databaseNeeds(d, v.Database, b.anchor())
	b.Session(func() {
		b.w.current, b.w.noDatabase, b.w.lost = d, false, false
	})
	return true
}

// createTable follows CREATE [TEMPORARY] TABLE [IF NOT EXISTS], with a
// column list, LIKE, or AS SELECT.
func (b *builder) createTable(v *ast.CreateTableStmt) bool {
	r, st := b.ref(v.Table)
	switch st {
	case refFailed:
		return true
	case refUnknown:
		return false
	}
	// One object: every check holds against the state before the
	// statement, and the creation is a part of its own, one IF NOT EXISTS
	// may skip.
	b.Order = walk.Lookups
	if b.namesTooLong(v) {
		return true
	}
	if v.Table.Schema != "" {
		b.databaseNeeds(r.db, v.Table.Schema, r.rng)
	}
	// The LIKE source is checked even when IF NOT EXISTS finds the table
	// (verified).
	if v.Like != nil {
		src, st := b.ref(v.Like)
		switch st {
		case refFailed:
			return true
		case refOK:
			if !v.Temporary && src.db == r.db && src.name == r.name {
				return true // 1066, whether or not the table exists
			}
			if f, temp, _ := b.resolve(src); !temp && f != walk.Unknown {
				b.tableNeeds(src)
			}
		}
	}
	b.queryNeeds(v.Select, nil)
	// A stored function the query calls may create or drop temporary
	// tables (verified).
	if v.Select != nil && b.callsStoredFunction(v.Select) {
		b.forgetTemporary()
	}
	if v.Temporary {
		tk := tempKey(r.db, r.name)
		if !v.IfNotExists {
			b.needFree(tk, r.rng, r.written, relTable) // 1050
		}
		b.Set(tk, walk.Present, relTable)
		// The catalog keeps no table a temporary one hides.
		b.Session(func() { b.w.temporaryLost = true })
		return true
	}
	k := relKey(r.db, r.name)
	prior, _ := b.l.Lookup(k)
	if !v.IfNotExists {
		b.needFree(k, r.rng, r.written, relTable) // 1050
		prior = walk.Absent
	}
	if prior == walk.Present {
		return true // a note: nothing is created
	}
	b.Next()
	if prior == walk.Unknown {
		// The table may exist, as a table or a view, and the statement be
		// a note: what it would create may or may not be there.
		b.Optional()
	}
	for _, c := range v.Constraints {
		if c.Type != ast.ConstrForeignKey {
			continue
		}
		// A foreign key's name is the database's (1826, verified).
		if n, ok := b.key(spaceForeignKey, c.Name); ok {
			b.need(objKey(spaceForeignKey, r.db, n), walk.Absent, nil, rangeOf(c.Loc), "", alreadyExists("foreign key", ident(c.Name), "")) // 1826
		}
		b.foreignKeyTarget(r, c)
	}
	b.created(v, r)
	if prior == walk.Unknown {
		b.Next()
		b.Set(k, walk.Present, "")
	} else {
		// A new base table has no materialized view log.
		b.w.materializedLogs[k] = materializedLogAbsent
	}
	return true
}

// namesTooLong fails a CREATE TABLE that gives a name longer than
// OceanBase's limit.
func (b *builder) namesTooLong(v *ast.CreateTableStmt) bool {
	if b.tooLong(spaceRelation, v.Table.Name, rangeOf(v.Table.Loc)) {
		return true
	}
	for _, c := range v.Columns {
		if b.tooLong(spaceColumn, c.Name, rangeOf(c.Loc)) {
			return true
		}
	}
	for _, c := range v.Constraints {
		if b.tooLong(constraintSpace(c), c.Name, rangeOf(c.Loc)) {
			return true
		}
	}
	return false
}

// constraintSpace is the space of a constraint's name. A CHECK's length limit
// is an index's, and the name after FOREIGN KEY, which c.Name is not, names
// nothing.
func constraintSpace(c *ast.Constraint) string {
	if c.Type == ast.ConstrForeignKey {
		return spaceForeignKey
	}
	return spaceIndex
}

// createExternalTable follows a CREATE EXTERNAL TABLE: it makes a relation of
// no kind, as a synced external table is (walk_snapshot), because the walk
// follows neither its columns nor its location. The name checks are the regular
// ones: another relation of the name is in the way (1050), and the database
// must exist (1049).
func (b *builder) createExternalTable(v *ast.CreateTableStmt) bool {
	if v.Table == nil || b.namesTooLong(v) {
		return true
	}
	r, st := b.ref(v.Table)
	switch st {
	case refFailed:
		return true
	case refUnknown:
		return false
	}
	b.Order = walk.Lookups
	if v.Table.Schema != "" {
		b.databaseNeeds(r.db, v.Table.Schema, r.rng)
	}
	k := relKey(r.db, r.name)
	prior, _ := b.l.Lookup(k)
	if !v.IfNotExists {
		b.needFree(k, r.rng, r.written, "")
		prior = walk.Absent
	}
	if prior == walk.Present {
		return true // a note: nothing is created
	}
	b.Next()
	if prior == walk.Unknown {
		b.Optional()
	}
	b.Set(k, walk.Present, "")
	b.Session(func() { b.w.external[k] = true })
	return true
}

// alterExternalTable follows an ALTER EXTERNAL TABLE. The relation is one of no
// kind, whose columns, partitions and location the walk does not hold, so the
// statement is followed and changes nothing; unlike the generic kindless-relation
// path it does not end the walk.
func (b *builder) alterExternalTable(v *ast.AlterTableStmt) bool {
	if v.Table == nil {
		return true
	}
	r, st := b.ref(v.Table)
	if st == refUnknown {
		return false
	}
	if st == refFailed {
		return true
	}
	b.Order = walk.Lookups
	if v.Table.Schema != "" {
		b.databaseNeeds(r.db, v.Table.Schema, r.rng)
	}
	// The relation must be the external table it names: a missing one is 1146,
	// and a table is the wrong kind for ALTER EXTERNAL TABLE.
	b.needKind(relKey(r.db, r.name), []string{""}, r.rng, notFound("table", r.written, ""), r.written, "external table")
	for _, cmd := range v.Commands {
		if cmd == nil || cmd.Type != ast.ATRenameTable {
			continue
		}
		b.Next()
		if !b.renameExternal(r, cmd) {
			return false
		}
	}
	return true
}

// renameExternal records an ALTER EXTERNAL TABLE's RENAME TO in the ledger: the
// relation keeps its empty kind and its mark as an external table.
func (b *builder) renameExternal(r tableRef, c *ast.AlterTableCmd) bool {
	dest := c.NewTable
	if dest == nil {
		dest = &ast.TableRef{Name: c.NewName, Loc: c.Loc}
	}
	to, st := b.ref(dest)
	switch st {
	case refFailed:
		return true
	case refUnknown:
		return false
	}
	if b.tooLong(spaceRelation, dest.Name, to.rng) {
		return true
	}
	if to.db == r.db && to.name == r.name {
		return true
	}
	if dest.Schema != "" {
		b.databaseNeeds(to.db, dest.Schema, to.rng)
	}
	b.needFree(relKey(to.db, to.name), to.rng, to.written, "") // 1050: any relation takes the name
	b.moveTable(r, to, "")
	from, target := relKey(r.db, r.name), relKey(to.db, to.name)
	b.Session(func() {
		if b.w.external[from] {
			delete(b.w.external, from)
			b.w.external[target] = true
		}
	})
	return true
}

// created records what a CREATE TABLE makes: the table, holding exactly
// its column list's columns and named keys, with generated names as
// May-effects. A table copied with LIKE or filled from a query holds what
// the walk does not follow. One with no primary key has the hidden column
// __pk_increment.
func (b *builder) created(v *ast.CreateTableStmt, r tableRef) {
	path := tablePath(r.db, r.name)
	b.Set(relKey(r.db, r.name), walk.Present, relTable)
	b.Clear(walk.Scope{Parent: path, Deep: true})
	if v.Like != nil || v.Select != nil {
		b.Forget(walk.Scope{Parent: path, Deep: true})
	}
	for _, c := range v.Columns {
		if k, ok := b.key(spaceColumn, c.Name); ok {
			b.Set(colKey(r.db, r.name, k), walk.Present, "")
		}
		b.columnKeys(r, c)
	}
	for _, c := range v.Constraints {
		b.constraint(r, c)
	}
	b.Set(colKey(r.db, r.name, pkIncrement), walk.Unknown, "")
}

// columnKeys records the keys a column definition declares inline. An inline
// REFERENCES makes no foreign key; its generated name is a May-effect all the
// same.
func (b *builder) columnKeys(r tableRef, c *ast.ColumnDef) {
	for _, cc := range c.Constraints {
		switch cc.Type {
		case ast.ColConstrPrimaryKey:
			b.Set(idxKey(r.db, r.name, primaryIndex), walk.Present, "")
		case ast.ColConstrUnique:
			b.MayAdd(walk.Scope{Space: spaceIndex, Parent: tablePath(r.db, r.name)})
		case ast.ColConstrReferences:
			b.mayAddForeignKeys(r)
		}
	}
}

// constraint records a key or foreign key a CREATE or ALTER TABLE adds: a
// named one is Present, an unnamed one a generated name. A foreign key adds
// no index.
func (b *builder) constraint(r tableRef, c *ast.Constraint) {
	switch c.Type {
	case ast.ConstrPrimaryKey:
		b.Set(idxKey(r.db, r.name, primaryIndex), walk.Present, "")
	case ast.ConstrCheck:
	case ast.ConstrForeignKey:
		if k, ok := b.key(spaceForeignKey, c.Name); ok {
			fk, own := fkKeys(r, k)
			b.Set(fk, walk.Present, "")
			b.Set(own, walk.Present, "")
		} else {
			b.mayAddForeignKeys(r)
		}
	default:
		if k, ok := b.key(spaceIndex, c.Name); ok {
			b.Set(idxKey(r.db, r.name, k), walk.Present, "")
		} else {
			b.MayAdd(walk.Scope{Space: spaceIndex, Parent: tablePath(r.db, r.name)})
		}
	}
}

// mayAddForeignKeys records a foreign key of a generated name.
func (b *builder) mayAddForeignKeys(r tableRef) {
	p := generatedFKs(r.name)
	b.MayAdd(walk.Scope{Space: spaceForeignKey, Parent: walk.Path(r.db), Prefix: p})
	b.MayAdd(walk.Scope{Space: spaceTableForeignKey, Parent: tablePath(r.db, r.name), Prefix: p})
}

// foreignKeyTarget checks a foreign key's referenced table while the
// session checks foreign keys: it must be a base table. A table that refers to
// itself needs nothing. An unqualified parent is in the current database
// (verified on 4.3.5).
func (b *builder) foreignKeyTarget(r tableRef, c *ast.Constraint) {
	if b.w.fkChecks != review.SwitchOn || c.RefTable == nil {
		return
	}
	ref := *c.RefTable
	if ref.Schema == "" {
		if b.w.lost || b.w.noDatabase || strings.HasPrefix(b.w.current, nonASCII) {
			return
		}
		ref.Schema = b.w.current
	}
	t, st := b.ref(&ref)
	if st != refOK || t.db == r.db && t.name == r.name {
		return
	}
	t.written = table(c.RefTable)
	b.needKind(relKey(t.db, t.name), []string{relTable}, t.rng, notFound("referenced table", t.written, ""), t.written, "table a foreign key can reference")
}
