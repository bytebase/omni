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
	assertError(t, results[0].Error, ErrDBDropExists)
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

// TiDB answers for the object a statement names in a database that does not
// exist, and for the database only where the statement creates in it
// (testdata/exec, v8.5.8).
func TestDatabaseErrors_ObjectInMissingDatabase(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want int
	}{
		{"CREATE TABLE nope.t (a INT)", ErrUnknownDatabase},
		{"CREATE VIEW nope.v AS SELECT 1 AS x", ErrUnknownDatabase},
		{"CREATE SEQUENCE nope.s", ErrUnknownDatabase},
		{"CREATE TABLE t_new LIKE nope.t", ErrNoSuchTable},
		{"ALTER TABLE nope.t ADD COLUMN x INT", ErrNoSuchTable},
		{"CREATE INDEX k ON nope.t (a)", ErrNoSuchTable},
		{"DROP INDEX k ON nope.t", ErrNoSuchTable},
		{"TRUNCATE TABLE nope.t", ErrNoSuchTable},
		{"RENAME TABLE nope.t TO u", ErrNoSuchTable},
		{"RENAME TABLE t TO nope.t", ErrErrorOnRename},
		{"ALTER TABLE t RENAME TO nope.t", ErrErrorOnRename},
		{"ALTER SEQUENCE nope.s INCREMENT BY 2", ErrNoSuchTable},
		{"DROP TABLE nope.t", ErrUnknownTable},
		{"DROP TABLE IF EXISTS nope.t", 0},
		{"DROP VIEW nope.v", ErrUnknownTable},
		{"DROP VIEW IF EXISTS nope.v", 0},
		{"DROP SEQUENCE nope.s", ErrUnknownSequence},
		{"DROP SEQUENCE IF EXISTS nope.s", 0},
	} {
		c := wtSetup(t)
		wtExec(t, c, "CREATE TABLE t (a INT, KEY k (a))")
		results, err := c.Exec(tc.sql, nil)
		if err != nil {
			t.Fatalf("%s: parse error: %v", tc.sql, err)
		}
		if got := int(mysqlErrorCode(results[0].Error)); got != tc.want {
			t.Errorf("%s: got %d (%v), want %d", tc.sql, got, results[0].Error, tc.want)
		}
	}
}

// No statement changes the databases TiDB keeps in memory, whether the catalog
// holds them or not, and mysql has rules of its own (testdata/exec, v8.5.8).
func TestDatabaseErrors_SystemDatabases(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want int
	}{
		{"CREATE DATABASE information_schema", ErrDBAccessDenied},
		{"ALTER DATABASE INFORMATION_SCHEMA CHARACTER SET latin1", ErrDBAccessDenied},
		{"DROP DATABASE performance_schema", ErrDBAccessDenied},
		{"DROP DATABASE IF EXISTS mysql", ErrUnknownError},
		{"ALTER DATABASE mysql SET TIFLASH REPLICA 1", ErrUnsupportedDDL},
		{"CREATE TABLE information_schema.t (a INT)", ErrTableAccessDenied},
		{"ALTER TABLE information_schema.engines ADD COLUMN x INT", ErrTableAccessDenied},
		{"CREATE INDEX k ON information_schema.engines (engine)", ErrTableAccessDenied},
		{"DROP TABLE IF EXISTS metrics_schema.up", ErrTableAccessDenied},
		{"DROP VIEW information_schema.v", ErrTableAccessDenied},
		{"DROP SEQUENCE information_schema.s", ErrTableAccessDenied},
		{"DROP TABLE mysql.GC_delete_range", ErrUnknownError},
		{"DROP TABLE IF EXISTS mysql.tidb", ErrUnknownError},
		{"ALTER TABLE mysql.user CACHE", ErrUnsupportedDDL},
		{"ALTER TABLE mysql.user SET TIFLASH REPLICA 0", ErrUnsupportedDDL},
		{"CREATE DATABASE ``", ErrWrongDBName},
		{"CREATE DATABASE `d `", ErrWrongDBName},
		{"DROP DATABASE ``", ErrWrongDBName},
	} {
		results, err := wtSetup(t).Exec(tc.sql, nil)
		if err != nil {
			t.Fatalf("%s: parse error: %v", tc.sql, err)
		}
		if got := int(mysqlErrorCode(results[0].Error)); got != tc.want {
			t.Errorf("%s: got %d (%v), want %d", tc.sql, got, results[0].Error, tc.want)
		}
	}
}
