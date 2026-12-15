package catalog

import "testing"

// TestForeignKeyErrors_CreateTableFKUnknownTable tests that CREATE TABLE with a FK
// referencing an unknown table returns ErrCantCreateTable (1005) when fk_checks=1.
func TestForeignKeyErrors_CreateTableFKUnknownTable(t *testing.T) {
	c := wtSetup(t)
	results, err := c.Exec("CREATE TABLE child (id INT, pid INT, FOREIGN KEY (pid) REFERENCES parent(id))", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrCantCreateTable)
}

// TestForeignKeyErrors_CreateTableFKUnknownColumn tests that CREATE TABLE with a FK
// referencing an unknown column returns an error when fk_checks=1.
// MariaDB returns ErrCantCreateTable (1005) when the referenced column has no matching
// index (which is the case when the column doesn't exist).
func TestForeignKeyErrors_CreateTableFKUnknownColumn(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE parent (id INT PRIMARY KEY)")
	results, err := c.Exec("CREATE TABLE child (id INT, pid INT, FOREIGN KEY (pid) REFERENCES parent(nonexistent))", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	// The referenced column "nonexistent" doesn't exist, so there's no matching index.
	assertError(t, results[0].Error, ErrCantCreateTable)
}

// TestForeignKeyErrors_DropTableReferencedByFK tests that DROP TABLE on a table
// referenced by a FK returns ErrRowIsReferenced (1451) when fk_checks=1, as
// mariadb:11.8.8 answers.
func TestForeignKeyErrors_DropTableReferencedByFK(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE parent (id INT PRIMARY KEY)")
	wtExec(t, c, "CREATE TABLE child (id INT, pid INT, FOREIGN KEY (pid) REFERENCES parent(id))")

	results, err := c.Exec("DROP TABLE parent", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrRowIsReferenced)
}

// TestForeignKeyErrors_DropTableReferencedByFKWithChecksOff tests that DROP TABLE
// on a table referenced by a FK succeeds when fk_checks=0.
func TestForeignKeyErrors_DropTableReferencedByFKWithChecksOff(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE parent (id INT PRIMARY KEY)")
	wtExec(t, c, "CREATE TABLE child (id INT, pid INT, FOREIGN KEY (pid) REFERENCES parent(id))")
	wtExec(t, c, "SET foreign_key_checks = 0")

	results, err := c.Exec("DROP TABLE parent", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertNoError(t, results[0].Error)
}

// TestForeignKeyErrors_AlterTableAddFKUnknownTable tests that ALTER TABLE ADD FK
// referencing an unknown table returns ErrCantCreateTable (1005).
func TestForeignKeyErrors_AlterTableAddFKUnknownTable(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE child (id INT, pid INT)")

	results, err := c.Exec("ALTER TABLE child ADD CONSTRAINT fk_parent FOREIGN KEY (pid) REFERENCES parent(id)", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrCantCreateTable)
}

// TestForeignKeyErrors_AlterTableDropColumnUsedInFK tests that ALTER TABLE DROP COLUMN
// on a column used in a FK constraint returns an error.
func TestForeignKeyErrors_AlterTableDropColumnUsedInFK(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE parent (id INT PRIMARY KEY)")
	wtExec(t, c, "CREATE TABLE child (id INT, pid INT, FOREIGN KEY (pid) REFERENCES parent(id))")

	results, err := c.Exec("ALTER TABLE child DROP COLUMN pid", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	// With foreign_key_checks=1, MariaDB returns 1553 (cannot drop index needed
	// in FK constraint); with foreign_key_checks=0, it returns 1828 (cannot drop
	// column needed in FK constraint).
	if results[0].Error == nil {
		t.Fatal("expected error when dropping column used in FK, got nil")
	}
	catErr, ok := results[0].Error.(*Error)
	if !ok {
		t.Fatalf("expected *catalog.Error, got %T: %v", results[0].Error, results[0].Error)
	}
	if catErr.Code != 1553 {
		t.Errorf("expected error code 1553, got %d: %s", catErr.Code, catErr.Message)
	}
	wtExec(t, c, "SET foreign_key_checks = 0")
	results, err = c.Exec("ALTER TABLE child DROP COLUMN pid", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, 1828)
}

// TestForeignKeyErrors_AlterTableAddFKMissingIndex tests that ALTER TABLE ADD FK
// where the referenced table lacks a matching index returns ErrCantCreateTable (1005).
func TestForeignKeyErrors_AlterTableAddFKMissingIndex(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE parent (id INT, val INT)")
	wtExec(t, c, "CREATE TABLE child (id INT, pid INT)")

	// parent.val has no index, so FK should fail.
	results, err := c.Exec("ALTER TABLE child ADD CONSTRAINT fk_val FOREIGN KEY (pid) REFERENCES parent(val)", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrCantCreateTable)
}

// TestForeignKeyErrors_AlterTableAddFKIncompatibleColumns tests that ALTER TABLE ADD FK
// where column types are incompatible returns ErrCantCreateTable (1005).
func TestForeignKeyErrors_AlterTableAddFKIncompatibleColumns(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE parent (id INT PRIMARY KEY)")
	wtExec(t, c, "CREATE TABLE child (id INT, pid VARCHAR(100))")

	results, err := c.Exec("ALTER TABLE child ADD CONSTRAINT fk_parent FOREIGN KEY (pid) REFERENCES parent(id)", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrCantCreateTable)
}

// TestForeignKeyErrors_SetForeignKeyChecksOff tests that SET foreign_key_checks=0
// disables FK validation during CREATE TABLE.
func TestForeignKeyErrors_SetForeignKeyChecksOff(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "SET foreign_key_checks = 0")

	// Should succeed even though "parent" doesn't exist.
	results, err := c.Exec("CREATE TABLE child (id INT, pid INT, FOREIGN KEY (pid) REFERENCES parent(id))", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertNoError(t, results[0].Error)
}

// TestForeignKeyErrors_SetForeignKeyChecksOn tests that SET foreign_key_checks=1
// re-enables FK validation.
func TestForeignKeyErrors_SetForeignKeyChecksOn(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "SET foreign_key_checks = 0")
	// Create child with FK to nonexistent parent — should succeed.
	wtExec(t, c, "CREATE TABLE child (id INT, pid INT, FOREIGN KEY (pid) REFERENCES parent(id))")
	wtExec(t, c, "SET foreign_key_checks = 1")

	// Now creating another table referencing nonexistent parent should fail.
	results, err := c.Exec("CREATE TABLE child2 (id INT, pid INT, FOREIGN KEY (pid) REFERENCES parent(id))", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrCantCreateTable)
}
