package review

import (
	"strings"

	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/oceanbase/catalog"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
)

// alterTable follows ALTER TABLE, each subcommand a part of its own
// (walk.Passes), in alterPass's order and a RENAME TO of the table last.
func (b *builder) alterTable(v *ast.AlterTableStmt) bool {
	r, st := b.ref(v.Table)
	switch st {
	case refFailed:
		return true
	case refUnknown:
		return false
	}
	f, temp, kind := b.resolve(r)
	switch {
	case temp:
		// A temporary table's columns and keys are not followed.
		return false
	case f == walk.Unknown:
		for _, c := range v.Commands {
			if !alterNoFacts(c) {
				return false
			}
		}
		return true
	}
	if f == walk.Present && kind != relTable {
		// OceanBase accepts ALTER TABLE ... COMMENT on a view, and refuses
		// every other ALTER TABLE form on a view (1347). External tables and
		// materialized views (kind == "") are not modeled, so the walk ends.
		if kind != relView || onlyCommentAlter(v.Commands) {
			b.Last = true
			return true
		}
	}
	b.tableNeeds(r)
	if f == walk.Absent || kind == relView {
		return true
	}
	if b.primaryIndexNamed(v) || catalog.IgnoresKeys(v.Commands) {
		return false
	}
	var rename *ast.AlterTableCmd
	for _, c := range v.Commands {
		if c.Type == ast.ATRenameTable {
			rename = c
		}
	}
	for pass := range 3 {
		for _, c := range v.Commands {
			if c.Type == ast.ATRenameTable || alterPass(c.Type) != pass {
				continue
			}
			b.Next()
			b.early = pass == 0
			if !b.alterCmd(r, c) {
				return false
			}
		}
	}
	if rename != nil {
		b.Next()
		return b.alterRename(r, rename)
	}
	return true
}

// onlyCommentAlter reports whether every subcommand sets the COMMENT.
func onlyCommentAlter(cmds []*ast.AlterTableCmd) bool {
	for _, c := range cmds {
		if c.Type != ast.ATTableOption || c.Option == nil || !strings.EqualFold(c.Option.Name, "COMMENT") {
			return false
		}
	}
	return len(cmds) > 0
}

// primaryIndexNamed reports whether an ALTER TABLE names an index PRIMARY
// in ADD INDEX, DROP INDEX, or RENAME INDEX. OceanBase takes it for a
// secondary index of the name, which the sync does not tell from the
// primary key (verified on 4.3.5).
func (b *builder) primaryIndexNamed(v *ast.AlterTableStmt) bool {
	primary := func(name string) bool {
		k, ok := b.key(spaceIndex, name)
		return ok && k == primaryIndex
	}
	for _, c := range v.Commands {
		switch c.Type {
		case ast.ATAddConstraint, ast.ATAddIndex:
			switch con := c.Constraint; {
			case con == nil, con.Type == ast.ConstrPrimaryKey, con.Type == ast.ConstrForeignKey, con.Type == ast.ConstrCheck:
			case primary(con.Name):
				return true
			}
		case ast.ATDropIndex:
			if primary(c.Name) {
				return true
			}
		case ast.ATRenameIndex:
			if primary(c.Name) || primary(c.NewName) {
				return true
			}
		}
	}
	return false
}

// alterPass is when a subcommand takes effect: a rename, or a drop of a key,
// at once, and a drop of a column after all the others, which may name it
// (verified on 4.3.5).
func alterPass(t ast.AlterTableCmdType) int {
	switch t {
	case ast.ATDropIndex, ast.ATDropConstraint, ast.ATChangeColumn, ast.ATRenameColumn, ast.ATRenameIndex:
		return 0
	case ast.ATDropColumn:
		return 2
	}
	return 1
}

// alterNoFacts reports whether a subcommand changes no name the walk
// keeps: table options, partitions, column groups, storage policies, and CHECK
// constraints, whose names the catalog follows.
func alterNoFacts(c *ast.AlterTableCmd) bool {
	switch c.Type {
	case ast.ATTableOption, ast.ATConvertCharset, ast.ATAlgorithm, ast.ATLock, ast.ATForce, ast.ATOrderBy,
		ast.ATEnableKeys, ast.ATDisableKeys, ast.ATWithValidation, ast.ATWithoutValidation, ast.ATAlterCheckEnforced,
		ast.ATSecondaryLoad, ast.ATSecondaryUnload, ast.ATDiscardTablespace, ast.ATImportTablespace,
		ast.ATAddPartition, ast.ATDropPartition, ast.ATCoalescePartition, ast.ATReorganizePartition,
		ast.ATExchangePartition, ast.ATTruncatePartition, ast.ATAnalyzePartition, ast.ATCheckPartition,
		ast.ATOptimizePartition, ast.ATRebuildPartition, ast.ATRepairPartition, ast.ATDiscardPartitionTablespace,
		ast.ATImportPartitionTablespace, ast.ATRemovePartitioning, ast.ATPartitionBy,
		ast.ATDropSubpartition, ast.ATTruncateSubpartition, ast.ATAlterPartitionStorageCachePolicy, ast.ATAddSubpartition,
		ast.ATRemoveTTL, ast.ATAddColumnGroup, ast.ATDropColumnGroup, ast.ATRefresh, ast.ATAlterIndexStorageCachePolicy:
		return true
	case ast.ATAddConstraint:
		return c.Constraint != nil && c.Constraint.Type == ast.ConstrCheck
	}
	return false
}

func (b *builder) alterCmd(r tableRef, c *ast.AlterTableCmd) bool {
	rng := rangeOf(c.Loc)
	switch c.Type {
	case ast.ATAddColumn:
		cols := c.Columns
		if c.Column != nil {
			cols = append([]*ast.ColumnDef{c.Column}, cols...)
		}
		for _, col := range cols {
			if !b.addColumn(r, col, rangeOf(col.Loc)) {
				return false
			}
		}
	case ast.ATDropColumn:
		k, ok := b.key(spaceColumn, c.Name)
		if !ok {
			return false
		}
		ck := colKey(r.db, r.name, k)
		b.need(ck, walk.Present, nil, rng, notFound("column", ident(c.Name), r.written), "") // 1091
		b.leave(ck)
		// An index loses the column, and goes with its last one.
		b.MayRemove(walk.Scope{Space: spaceIndex, Parent: tablePath(r.db, r.name)})
	case ast.ATModifyColumn:
		if c.Column == nil || !b.columnNeeds(r, c.Column.Name, rng) {
			return false
		}
		b.alterColumnKeys(r, c.Column, rng)
	case ast.ATChangeColumn:
		if c.Column == nil || !b.renameColumn(r, c.Name, c.Column.Name, rng) {
			return false
		}
		b.alterColumnKeys(r, c.Column, rng)
	case ast.ATRenameColumn:
		return b.renameColumn(r, c.Name, c.NewName, rng)
	case ast.ATAlterColumnDefault:
		return b.columnNeeds(r, c.Name, rng)
	case ast.ATAddConstraint, ast.ATAddIndex:
		if c.Constraint == nil {
			return false
		}
		b.addConstraint(r, c.Constraint)
	case ast.ATDropIndex:
		return b.dropIndexName(r, c.Name, rng)
	case ast.ATDropConstraint:
		switch dropKindOf(b.w.sql, c) {
		case dropPrimaryKey:
			// The table gets the hidden column __pk_increment.
			b.Set(colKey(r.db, r.name, pkIncrement), walk.Unknown, "")
			return b.dropIndexName(r, "PRIMARY", rng)
		case dropForeignKey:
			k, ok := b.key(spaceForeignKey, c.Name)
			if !ok {
				return false
			}
			fk, own := fkKeys(r, k)
			// The name must be the table's: another table's foreign key of
			// the name fails as a missing one does (1091, verified).
			msg := notFound("foreign key", ident(c.Name), r.written)
			b.need(fk, walk.Present, nil, rng, msg, "")  // 1091
			b.need(own, walk.Present, nil, rng, msg, "") // 1091
			b.Set(fk, walk.Absent, "")
			b.Set(own, walk.Absent, "")
		case dropCheck:
		case dropConstraint:
			// It drops the foreign key, key, or CHECK constraint of the name.
			if k, ok := b.key(spaceForeignKey, c.Name); ok {
				fk, own := fkKeys(r, k)
				b.Set(fk, walk.Unknown, "")
				b.Set(own, walk.Unknown, "")
				b.Set(idxKey(r.db, r.name, k), walk.Unknown, "")
			}
		default:
			return false
		}
	case ast.ATRenameIndex:
		from, ok1 := b.key(spaceIndex, c.Name)
		to, ok2 := b.key(spaceIndex, c.NewName)
		if !ok1 || !ok2 {
			return false
		}
		fk, tk := idxKey(r.db, r.name, from), idxKey(r.db, r.name, to)
		b.need(fk, walk.Present, nil, rng, notFound("index", ident(c.Name), r.written), "")        // 1091
		b.need(tk, walk.Absent, nil, rng, "", alreadyExists("index", ident(c.NewName), r.written)) // 1061, of its own name too
		b.leave(fk)
		b.arrive(tk)
	case ast.ATAlterIndexVisible, ast.ATAlterIndexInvisible, ast.ATAlterIndexParallel:
		k, ok := b.key(spaceIndex, c.Name)
		if !ok {
			return false
		}
		b.need(idxKey(r.db, r.name, k), walk.Present, nil, rng, notFound("index", ident(c.Name), r.written), "")
	default:
		return alterNoFacts(c)
	}
	return true
}

// addColumn follows ADD COLUMN: the column must be new (1060), and a
// column AFTER names must exist (1054).
func (b *builder) addColumn(r tableRef, col *ast.ColumnDef, rng review.Range) bool {
	k, ok := b.key(spaceColumn, col.Name)
	if !ok {
		return false
	}
	if b.tooLong(spaceColumn, col.Name, rng) {
		return true
	}
	ck := colKey(r.db, r.name, k)
	b.need(ck, walk.Absent, nil, rng, "", alreadyExists("column", ident(col.Name), r.written)) // 1060
	b.Set(ck, walk.Present, "")
	b.alterColumnKeys(r, col, rng)
	return true
}

// columnNeeds checks that a column the subcommand names exists (1054).
func (b *builder) columnNeeds(r tableRef, name string, rng review.Range) bool {
	k, ok := b.key(spaceColumn, name)
	if !ok {
		return false
	}
	b.need(colKey(r.db, r.name, k), walk.Present, nil, rng, notFound("column", ident(name), r.written), "") // 1054
	return true
}

// renameColumn follows CHANGE a b and RENAME COLUMN a TO b.
func (b *builder) renameColumn(r tableRef, from, to string, rng review.Range) bool {
	fk, ok1 := b.key(spaceColumn, from)
	tk, ok2 := b.key(spaceColumn, to)
	if !ok1 || !ok2 {
		return false
	}
	if b.tooLong(spaceColumn, to, rng) {
		return true
	}
	fc, tc := colKey(r.db, r.name, fk), colKey(r.db, r.name, tk)
	b.need(fc, walk.Present, nil, rng, notFound("column", ident(from), r.written), "") // 1054
	if fk != tk {
		b.need(tc, walk.Absent, nil, rng, "", alreadyExists("column", ident(to), r.written)) // 1060
		b.leave(fc)
		b.arrive(tc)
	}
	return true
}

// alterColumnKeys records the keys a column definition of ALTER TABLE
// declares inline: a primary key the table must not have yet (1068).
func (b *builder) alterColumnKeys(r tableRef, col *ast.ColumnDef, rng review.Range) {
	for _, cc := range col.Constraints {
		if cc.Type == ast.ColConstrPrimaryKey {
			b.need(idxKey(r.db, r.name, primaryIndex), walk.Absent, nil, rng, "", hasPrimaryKey(r.written)) // 1068
		}
	}
	b.columnKeys(r, col)
}

// addConstraint follows ADD of a key, index, or foreign key.
func (b *builder) addConstraint(r tableRef, c *ast.Constraint) {
	rng := rangeOf(c.Loc)
	if b.tooLong(constraintSpace(c), c.Name, rng) {
		return
	}
	switch c.Type {
	case ast.ConstrPrimaryKey:
		b.need(idxKey(r.db, r.name, primaryIndex), walk.Absent, nil, rng, "", hasPrimaryKey(r.written)) // 1068
	case ast.ConstrCheck:
	case ast.ConstrForeignKey:
		if k, ok := b.key(spaceForeignKey, c.Name); ok {
			b.need(objKey(spaceForeignKey, r.db, k), walk.Absent, nil, rng, "", alreadyExists("foreign key", ident(c.Name), "")) // 1826
		}
		b.foreignKeyTarget(r, c)
	default:
		if k, ok := b.key(spaceIndex, c.Name); ok {
			b.need(idxKey(r.db, r.name, k), walk.Absent, nil, rng, "", alreadyExists("index", ident(c.Name), r.written)) // 1061
		}
	}
	b.constraint(r, c)
}

// dropIndexName follows DROP INDEX, of the primary key when the name is
// PRIMARY.
func (b *builder) dropIndexName(r tableRef, name string, rng review.Range) bool {
	k, ok := b.key(spaceIndex, name)
	if !ok {
		return false
	}
	ik := idxKey(r.db, r.name, k)
	if k == primaryIndex {
		b.need(ik, walk.Present, nil, rng, noPrimaryKey(r.written), "") // 1091
	} else {
		b.need(ik, walk.Present, nil, rng, notFound("index", ident(name), r.written), "") // 1091
	}
	b.leave(ik)
	return true
}

// alterRename follows ALTER TABLE ... RENAME [TO] t2.
func (b *builder) alterRename(r tableRef, c *ast.AlterTableCmd) bool {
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
		b.databaseNeeds(to.db, dest.Schema, to.rng) // 1210
	}
	b.needFree(relKey(to.db, to.name), to.rng, to.written, relTable) // 1050
	if state, ok := b.w.materializedLogs[relKey(r.db, r.name)]; ok {
		delete(b.w.materializedLogs, relKey(r.db, r.name))
		b.w.materializedLogs[relKey(to.db, to.name)] = state
	}
	b.moveTable(r, to, relTable)
	return true
}

// moveTable records a relation renamed: what it holds goes with it, and
// so, to another database, do its foreign keys and triggers, under names
// the walk does not list.
func (b *builder) moveTable(from, to tableRef, kind string) {
	toPath := tablePath(to.db, to.name)
	b.Move(tablePath(from.db, from.name), toPath)
	b.Set(relKey(from.db, from.name), walk.Absent, "")
	b.Set(relKey(to.db, to.name), walk.Present, kind)
	if from.db != to.db {
		for _, space := range []string{spaceForeignKey, spaceTrigger} {
			b.MayRemove(walk.Scope{Space: space, Parent: walk.Path(from.db)})
			b.MayAdd(walk.Scope{Space: space, Parent: walk.Path(to.db)})
		}
	}
	fk, tk := relKey(from.db, from.name), relKey(to.db, to.name)
	b.Session(func() {
		if b.w.triggered[fk] {
			b.w.triggered[tk] = true
		}
	})
}

// renameTable follows RENAME TABLE, whose pairs run in order: a swap
// through a third name succeeds (verified). Each pair is a part, and a
// pair's check on a name another pair changes is left out.
func (b *builder) renameTable(v *ast.RenameTableStmt) bool {
	moved := make(map[walk.Key]string)
	for _, p := range v.Pairs {
		b.Next()
		from, st1 := b.ref(p.Old)
		to, st2 := b.ref(p.New)
		switch {
		case st1 == refFailed || st2 == refFailed:
			return true
		case st1 == refUnknown || st2 == refUnknown:
			return false
		}
		if b.tooLong(spaceRelation, p.New.Name, to.rng) {
			return true
		}
		fk := relKey(from.db, from.name)
		f, temp, kind := b.resolve(from)
		if k, ok := moved[fk]; ok {
			f, temp, kind = walk.Present, false, k
		}
		if _, tt, _ := b.resolve(to); temp || tt || f == walk.Unknown {
			return false
		}
		b.need(fk, walk.Present, nil, from.rng, notFound("", from.written, ""), "") // 1146; 1017
		if p.New.Schema != "" {
			b.databaseNeeds(to.db, p.New.Schema, to.rng) // 1049
		}
		b.needFree(relKey(to.db, to.name), to.rng, to.written, kind) // 1050
		if from.db == to.db && from.name == to.name {
			// Renaming a relation to itself always fails (1050 when present,
			// 1017 when absent); stop before any later pair masks the check.
			return true
		}
		if b.w.materialized[fk] {
			delete(b.w.materialized, fk)
			b.w.materialized[relKey(to.db, to.name)] = true
		}
		if state, ok := b.w.materializedLogs[fk]; ok {
			delete(b.w.materializedLogs, fk)
			b.w.materializedLogs[relKey(to.db, to.name)] = state
		}
		b.moveTable(from, to, kind)
		delete(moved, fk)
		moved[relKey(to.db, to.name)] = kind
	}
	return true
}

// dropTable follows DROP [TEMPORARY] TABLE [IF EXISTS], which looks every
// table up before it drops any (walk.Lookups).
// Without TEMPORARY a temporary table of the name is dropped instead of
// the base table.
func (b *builder) dropTable(v *ast.DropTableStmt) bool {
	b.Order = walk.Lookups
	for _, t := range v.Tables {
		b.Next()
		r, st := b.ref(t)
		switch st {
		case refFailed:
			return true
		case refUnknown:
			return false
		}
		if b.tooLong(spaceRelation, t.Name, r.rng) {
			return true
		}
		tk := tempKey(r.db, r.name)
		tf, _ := b.l.Lookup(tk)
		if v.Temporary {
			if !v.IfExists {
				b.need(tk, walk.Present, nil, r.rng, notFound("temporary table", r.written, ""), "") // 1051
			}
			b.Set(tk, walk.Absent, "")
			continue
		}
		path := walk.Scope{Parent: tablePath(r.db, r.name), Deep: true}
		k := relKey(r.db, r.name)
		switch tf {
		case walk.Present:
			b.Set(tk, walk.Absent, "")
			continue
		case walk.Unknown:
			b.Set(tk, walk.Unknown, "")
			b.Set(k, walk.Unknown, "")
			b.Forget(path)
			b.droppedOwned(r)
			continue
		}
		f, kind := b.l.Lookup(k)
		// An external table is a relation of no kind that DROP TABLE drops; a
		// view is no table to it (1051).
		external := f == walk.Present && kind == "" && b.w.external[k]
		if !v.IfExists && !external {
			b.needKind(k, []string{relTable}, r.rng, notFound("table", r.written, ""), r.written, "table")
		}
		switch {
		case f == walk.Present && kind == relView:
		case f == walk.Present && kind == "" && b.w.materialized[k]:
			// DROP TABLE of a materialized view is a no-op: the object stays,
			// with its marker.
			continue
		case external:
			b.Set(k, walk.Absent, "")
			delete(b.w.external, k)
			b.Forget(path)
			b.droppedOwned(r)
		case f == walk.Present && kind == "", f == walk.Unknown && v.IfExists:
			// It may be a view, which DROP TABLE IF EXISTS leaves with a
			// note (verified).
			b.Set(k, walk.Unknown, "")
			delete(b.w.materialized, k)
			b.Forget(path)
			b.droppedOwned(r)
		default:
			b.Set(k, walk.Absent, "")
			delete(b.w.materialized, k)
			delete(b.w.materializedLogs, k)
			b.Clear(path)
			b.droppedOwned(r)
		}
	}
	return true
}

// droppedOwned records that a dropped table's foreign keys and triggers
// went with it, under names the walk does not list.
func (b *builder) droppedOwned(r tableRef) {
	b.MayRemove(walk.Scope{Space: spaceForeignKey, Parent: walk.Path(r.db)})
	b.MayRemove(walk.Scope{Space: spaceTrigger, Parent: walk.Path(r.db)})
}

// truncate follows TRUNCATE: each table must exist and be a table (1146,
// a view too).
func (b *builder) truncate(v *ast.TruncateStmt) bool {
	for _, t := range v.Tables {
		r, st := b.ref(t)
		switch st {
		case refFailed:
			return true
		case refUnknown:
			continue
		}
		if f, temp, _ := b.resolve(r); !temp && f != walk.Unknown {
			b.needKind(relKey(r.db, r.name), []string{relTable}, r.rng, notFound("table", r.written, ""), r.written, "table")
		}
	}
	return true
}
