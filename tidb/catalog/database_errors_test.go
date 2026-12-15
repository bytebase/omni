package catalog

import "testing"

// Section 2.1: Database Errors

func TestDatabaseErrors_CreateDatabaseDuplicate(t *testing.T) {
	c := wtSetup(t)
	// "testdb" already exists from wtSetup
	results, err := c.Exec("CREATE DATABASE testdb", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrDupDatabase)
}

func TestDatabaseErrors_CreateDatabaseIfNotExistsOnExisting(t *testing.T) {
	c := wtSetup(t)
	// "testdb" already exists from wtSetup
	results, err := c.Exec("CREATE DATABASE IF NOT EXISTS testdb", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertNoError(t, results[0].Error)
}

func TestDatabaseErrors_DropDatabaseUnknown(t *testing.T) {
	c := wtSetup(t)
	results, err := c.Exec("DROP DATABASE nope", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrUnknownDatabase)
}

func TestDatabaseErrors_DropDatabaseIfExistsOnUnknown(t *testing.T) {
	c := wtSetup(t)
	results, err := c.Exec("DROP DATABASE IF EXISTS nope", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertNoError(t, results[0].Error)
}

func TestDatabaseErrors_UseUnknownDatabase(t *testing.T) {
	c := wtSetup(t)
	results, err := c.Exec("USE nope", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrUnknownDatabase)
}

func TestDatabaseErrors_CreateTableWithoutUse(t *testing.T) {
	c := New() // no database selected
	results, err := c.Exec("CREATE TABLE t (id INT)", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrNoDatabaseSelected)
}

func TestDatabaseErrors_AlterTableWithoutUse(t *testing.T) {
	c := New() // no database selected
	results, err := c.Exec("ALTER TABLE t ADD COLUMN x INT", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrNoDatabaseSelected)
}

func TestDatabaseErrors_AlterDatabaseUnknown(t *testing.T) {
	c := wtSetup(t)
	results, err := c.Exec("ALTER DATABASE nope CHARACTER SET utf8", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrUnknownDatabase)
}

func TestDatabaseErrors_TruncateUnknownTable(t *testing.T) {
	c := wtSetup(t)
	results, err := c.Exec("TRUNCATE TABLE nope", nil)
	if err != nil {
		t.Fatalf("parse error: %v", err)
	}
	assertError(t, results[0].Error, ErrNoSuchTable)
}
