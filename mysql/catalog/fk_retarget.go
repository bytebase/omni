package catalog

import (
	"slices"

	nodes "github.com/bytebase/omni/mysql/ast"
)

// retargetReferences points the foreign keys that reference tbl at what a
// rename made of it: tbl was oldName in oldDB, and columns maps each column a
// statement renamed, by lowered old name, to its new name. InnoDB keeps a
// foreign key on its parent through renames, so after RENAME TABLE p TO q,
// ALTER TABLE p RENAME TO o.q (another schema) or ALTER TABLE p RENAME COLUMN
// id TO pid, SHOW CREATE TABLE of the child references `q`, `o`.`q` or
// (`pid`) (mysql:8.0.46). A table that moves to another schema also keeps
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
				if !c.sameDatabase(refDB, oldDB.Name) {
					continue
				}
				if !c.sameRelation(con.RefTable, oldName) {
					// A table that moved keeps the parents of oldDB it names.
					if child == tbl && moved && con.RefDatabase == "" {
						save(con)
						con.RefDatabase = oldDB.Name
					}
					continue
				}
				save(con)
				con.RefTable = tbl.Name
				switch {
				case child.Database == tbl.Database && (moved || child == tbl):
					con.RefDatabase = ""
				case moved:
					con.RefDatabase = tbl.Database.Name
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
	if parent == nil || parent.Database == nil || parent.Temporary {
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
				if c.sameDatabase(refDB, dbName) && c.sameRelation(con.RefTable, name) {
					refs = append(refs, fkRef{child, con})
				}
			}
		}
	}
	return refs
}

// alterColumnRenames maps each column an ALTER TABLE renames, by lowered name,
// to its new name. Every command names a column as tbl has it before the
// statement, so a swap maps each of two names to the other. A MODIFY or a
// CHANGE that spells the column in another case renames it too: after
// MODIFY A INT on a parent's `a`, a child shows REFERENCES `p` (`A`)
// (mysql:8.0.46).
func alterColumnRenames(tbl *Table, commands []*nodes.AlterTableCmd) map[string]string {
	renames := make(map[string]string)
	respelled := func(name, newName string) bool {
		if col := tbl.GetColumn(name); col != nil {
			return col.Name != newName
		}
		return name != newName
	}
	for _, cmd := range commands {
		switch {
		case cmd == nil:
		case cmd.Type == nodes.ATRenameColumn:
			renames[toLower(cmd.Name)] = cmd.NewName
		case cmd.Type == nodes.ATChangeColumn && cmd.Column != nil && respelled(cmd.Name, cmd.Column.Name):
			renames[toLower(cmd.Name)] = cmd.Column.Name
		case cmd.Type == nodes.ATModifyColumn && cmd.Column != nil && respelled(cmd.Column.Name, cmd.Column.Name):
			renames[toLower(cmd.Column.Name)] = cmd.Column.Name
		}
	}
	return renames
}
