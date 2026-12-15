package catalog

import "testing"

// TestIndexErrors_CreateIndexDupName tests that CREATE INDEX with a duplicate
// index name returns ErrDupKeyName (1061).
func TestIndexErrors_CreateIndexDupName(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE t (id INT, name VARCHAR(100))")
	wtExec(t, c, "CREATE INDEX idx_name ON t (name)")

	results, err := c.Exec("CREATE INDEX idx_name ON t (id)", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrDupKeyName)
}

// TestIndexErrors_CreateIndexIfNotExists tests that CREATE INDEX IF NOT EXISTS
// on an existing index returns no error.
func TestIndexErrors_CreateIndexIfNotExists(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE t (id INT, name VARCHAR(100))")
	wtExec(t, c, "CREATE INDEX idx_name ON t (name)")

	results, err := c.Exec("CREATE INDEX IF NOT EXISTS idx_name ON t (id)", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertNoError(t, results[0].Error)
}

// TestIndexErrors_DropIndexUnknown tests that DROP INDEX on a nonexistent
// index returns ErrCantDropKey (1091).
func TestIndexErrors_DropIndexUnknown(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE t (id INT)")

	results, err := c.Exec("DROP INDEX no_such_idx ON t", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrCantDropKey)
}

// TestIndexErrors_AlterTableDropIndexUnknown tests that ALTER TABLE DROP INDEX
// on a nonexistent index returns ErrCantDropKey (1091).
func TestIndexErrors_AlterTableDropIndexUnknown(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE t (id INT)")

	results, err := c.Exec("ALTER TABLE t DROP INDEX no_such_idx", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrCantDropKey)
}

// TestIndexErrors_AlterTableAddUniqueIndexDupName tests that ALTER TABLE ADD
// UNIQUE INDEX with a duplicate index name returns ErrDupKeyName (1061).
func TestIndexErrors_AlterTableAddUniqueIndexDupName(t *testing.T) {
	c := wtSetup(t)
	wtExec(t, c, "CREATE TABLE t (id INT, name VARCHAR(100))")
	wtExec(t, c, "CREATE INDEX my_idx ON t (name)")

	results, err := c.Exec("ALTER TABLE t ADD UNIQUE INDEX my_idx (id)", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrDupKeyName)
}
