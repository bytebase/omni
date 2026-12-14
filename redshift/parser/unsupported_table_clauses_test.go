package parser

import "testing"

// TestUnsupportedTableClausesAreRefused pins the CREATE TABLE and ALTER TABLE
// clauses of PostgreSQL that AGENTS.md says not to port.
func TestUnsupportedTableClausesAreRefused(t *testing.T) {
	for _, sql := range []string{
		"CREATE TABLE t (a int) PARTITION BY RANGE (a)",
		"CREATE TABLE c PARTITION OF t FOR VALUES IN (1)",
		"CREATE TABLE c (a int) INHERITS (t)",
		"CREATE TABLE t OF ty",
		"CREATE TABLE t (a int) TABLESPACE s",
		"CREATE TABLE t (a int) USING heap",
		"CREATE TABLE t (a int) WITH (fillfactor = 70)",
		"CREATE TABLE t WITH (fillfactor = 70) AS SELECT 1",
		"CREATE TABLE t (a int UNIQUE USING INDEX TABLESPACE s)",
		"CREATE TABLE t (a int, UNIQUE (a) INCLUDE (b))",
		"CREATE TABLE t (a int, UNIQUE NULLS NOT DISTINCT (a))",
		"CREATE TABLE t (a int STORAGE plain)",
		"CREATE TABLE t (a int COMPRESSION lz4)",
		"CREATE TABLE t (LIKE u INCLUDING ALL)",
		"ALTER TABLE t ATTACH PARTITION c DEFAULT",
		"ALTER TABLE t INHERIT p",
		"ALTER TABLE t SET TABLESPACE s",
		"ALTER TABLE t SET SCHEMA s",
		"ALTER TABLE t ENABLE TRIGGER ALL",
		"ALTER TABLE t CLUSTER ON i",
		"ALTER TABLE t VALIDATE CONSTRAINT k",
		"ALTER TABLE t ENABLE ROW LEVEL SECURITY",
		"ALTER TABLE t ALTER COLUMN a ADD GENERATED ALWAYS AS IDENTITY",
		"ALTER DOMAIN d ADD CHECK (VALUE > 0)",
		`CREATE MATERIALIZED VIEW m USING "iceberg" AS SELECT 1`,
		"CREATE MATERIALIZED VIEW m TABLESPACE s AS SELECT 1",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) accepted", sql)
		}
	}
	for _, sql := range []string{
		"CREATE TABLE t (a int) WITHOUT OIDS",
		"CREATE TEMP TABLE t (a int) ON COMMIT PRESERVE ROWS DISTSTYLE ALL",
		"CREATE TABLE t (LIKE u EXCLUDING DEFAULTS)",
		"ALTER TABLE t ALTER COLUMN a SET DEFAULT 1",
		"ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES u (a) MATCH FULL ON DELETE SET NULL DEFERRABLE",
	} {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q): %v", sql, err)
		}
	}
}
