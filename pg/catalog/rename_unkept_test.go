package catalog

import (
	"fmt"
	"testing"
)

// TestRenameUnkeptObjects holds renames to the DDL corpus's answers
// (rnobj.*, rnrel.index/kind:*) on PostgreSQL 12 to 18. The catalog keeps no
// publication, subscription or extended statistics, so it accepts their
// renames, refusing only a schema that does not exist; it refuses a
// language (proclang.go), text search object or conversion (tsearch.go) it
// does not hold; ALTER INDEX renames any relation but a composite type, as
// ALTER TABLE does.
func TestRenameUnkeptObjects(t *testing.T) {
	const setup = `CREATE SCHEMA s;
CREATE TABLE s.t (a int);
CREATE VIEW s.v AS SELECT 1 AS a;
CREATE MATERIALIZED VIEW s.mv AS SELECT 1 AS a;
CREATE SEQUENCE s.seq;
CREATE TYPE s.comp AS (a int);`
	tests := []struct {
		sql, code string
	}{
		{sql: "ALTER CONVERSION s.conv RENAME TO conv2", code: CodeUndefinedObject},
		{sql: "ALTER CONVERSION nosuch.conv RENAME TO conv2", code: CodeUndefinedSchema},
		{sql: "ALTER LANGUAGE lang RENAME TO lang2", code: CodeUndefinedObject},
		{sql: "ALTER PROCEDURAL LANGUAGE lang RENAME TO lang2", code: CodeUndefinedObject},
		{sql: "ALTER PUBLICATION pub RENAME TO pub2"},
		{sql: "ALTER SUBSCRIPTION sub RENAME TO sub2"},
		{sql: "ALTER STATISTICS s.st RENAME TO st2"},
		{sql: "ALTER STATISTICS nosuch.st RENAME TO st2", code: CodeUndefinedSchema},
		{sql: "ALTER TEXT SEARCH CONFIGURATION s.tsc RENAME TO tsc2", code: CodeUndefinedObject},
		{sql: "ALTER TEXT SEARCH DICTIONARY s.tsd RENAME TO tsd2", code: CodeUndefinedObject},
		{sql: "ALTER TEXT SEARCH PARSER s.tsp RENAME TO tsp2", code: CodeUndefinedObject},
		{sql: "ALTER TEXT SEARCH TEMPLATE nosuch.tst RENAME TO tst2", code: CodeUndefinedSchema},
		{sql: "ALTER CONVERSION app.s.conv RENAME TO conv2", code: CodeUndefinedObject},
		{sql: "ALTER CONVERSION app.nosuch.conv RENAME TO conv2", code: CodeUndefinedSchema},
		{sql: "ALTER STATISTICS app.nosuch.st RENAME TO st2", code: CodeUndefinedSchema},
		{sql: "ALTER INDEX s.t RENAME TO t2"},
		{sql: "ALTER INDEX s.v RENAME TO v2"},
		{sql: "ALTER INDEX s.mv RENAME TO mv2"},
		{sql: "ALTER INDEX s.seq RENAME TO seq2"},
		{sql: "ALTER INDEX s.t RENAME TO v", code: CodeDuplicateTable},
		{sql: "ALTER INDEX s.comp RENAME TO comp2", code: CodeWrongObjectType},
		{sql: "ALTER INDEX s.nosuch RENAME TO x", code: CodeUndefinedTable},
		{sql: "ALTER INDEX IF EXISTS s.nosuch RENAME TO x"},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tt.sql, v), func(t *testing.T) {
				c := NewWithVersion(v)
				c.databaseName = "app"
				execSQL(t, c, setup)
				err := execSQLErr(c, tt.sql)
				if tt.code == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, tt.code)
			})
		}
	}
}
