package catalog

import (
	"cmp"
	"slices"
)

// retargetReferences points the foreign keys that reference tbl at what a
// rename made of it: tbl was oldName in oldDB, and columns maps each column a
// statement renamed, by lowered old name, to its new name. TiDB v8.5.5 moves a
// child's reference only where the table's name changed and the child is in
// the schema the table is in now: RENAME TABLE accounts TO acc2 and RENAME
// TABLE o.archived TO accounts2 (into the child's schema) are followed, and
// RENAME TABLE accounts TO o.accounts, o.archived TO archived (same name) and
// acc2 TO o.acc (another schema) leave the child naming the old table (read
// through information_schema.KEY_COLUMN_USAGE). A column rename is followed
// whatever the table's name. A table that moves to another schema keeps
// referencing the parents it left behind, so its own references to tables of
// oldDB name oldDB. Columns are renamed in a key of tbl only when existing
// holds it (nil: every key), since a key the statement added names its
// columns as they end. It returns what undoes the changes.
func (c *Catalog) retargetReferences(tbl *Table, oldDB *Database, oldName string, columns map[string]string, existing map[*Constraint]bool) (undo func()) {
	// A change is saved by the table and the position of the constraint, not
	// the constraint: a rollback may first put back a table's snapshot, whose
	// constraints are copies, and it is those the undo must reach.
	type saved struct {
		child   *Table
		at      int
		db, tbl string
		cols    []string
	}
	var changed []saved
	moved := tbl.Database != oldDB
	for _, db := range c.databases {
		for _, child := range db.Tables {
			// The database a reference without a schema names is its table's,
			// which for tbl itself is the one it was in.
			owner := child.Database
			if child == tbl {
				owner = oldDB
			}
			for at, con := range child.Constraints {
				if con.Type != ConForeignKey {
					continue
				}
				save := func(con *Constraint) {
					changed = append(changed, saved{child, at, con.RefDatabase, con.RefTable, slices.Clone(con.RefColumns)})
				}
				refDB := con.RefDatabase
				if refDB == "" && owner != nil {
					refDB = owner.Name
				}
				if toLower(refDB) != toLower(oldDB.Name) {
					continue
				}
				if toLower(con.RefTable) != toLower(oldName) {
					// A table that moved keeps the parents of oldDB it names.
					if child == tbl && moved && con.RefDatabase == "" {
						save(con)
						con.RefDatabase = oldDB.Name
					}
					continue
				}
				save(con)
				if toLower(tbl.Name) != toLower(oldName) && child.Database == tbl.Database {
					con.RefTable = tbl.Name
					con.RefDatabase = ""
				} else if child == tbl && moved && con.RefDatabase == "" {
					// The moved table's reference to itself still names oldDB.
					con.RefDatabase = oldDB.Name
				}
				if child == tbl && existing != nil && !existing[con] {
					continue
				}
				for i, col := range con.RefColumns {
					if renamed, ok := columns[toLower(col)]; ok {
						con.RefColumns[i] = renamed
					}
				}
			}
		}
	}
	return func() {
		for i := len(changed) - 1; i >= 0; i-- {
			s := changed[i]
			if s.at < len(s.child.Constraints) {
				con := s.child.Constraints[s.at]
				con.RefDatabase, con.RefTable, con.RefColumns = s.db, s.tbl, s.cols
			}
		}
	}
}

// fkRef is one foreign key, con, of the table child.
type fkRef struct {
	child *Table
	con   *Constraint
}

// referencingForeignKeys returns the foreign keys of every table, parent
// itself included, that reference parent.
func (c *Catalog) referencingForeignKeys(parent *Table) []fkRef {
	if parent == nil || parent.Database == nil {
		return nil
	}
	return c.referencingForeignKeysOf(parent.Database.Name, parent.Name)
}

// referencingForeignKeysOf returns the foreign keys that reference the table
// dbName.name: a table an ALTER TABLE renames is still referenced by its old
// name until the statement ends (retargetReferences).
func (c *Catalog) referencingForeignKeysOf(dbName, name string) []fkRef {
	var refs []fkRef
	for _, db := range c.databases {
		for _, child := range db.Tables {
			for _, con := range child.Constraints {
				if con.Type != ConForeignKey {
					continue
				}
				refDB := con.RefDatabase
				if refDB == "" && child.Database != nil {
					refDB = child.Database.Name
				}
				if toLower(refDB) == toLower(dbName) && toLower(con.RefTable) == toLower(name) {
					refs = append(refs, fkRef{child, con})
				}
			}
		}
	}
	// In the order TiDB lists them, whose first an error names.
	slices.SortFunc(refs, func(a, b fkRef) int {
		return cmp.Or(
			cmp.Compare(toLower(a.child.Database.Name), toLower(b.child.Database.Name)),
			cmp.Compare(toLower(a.child.Name), toLower(b.child.Name)),
			cmp.Compare(toLower(a.con.Name), toLower(b.con.Name)))
	})
	return refs
}
