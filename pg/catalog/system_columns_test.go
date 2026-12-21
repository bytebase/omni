package catalog

import (
	"fmt"
	"testing"
)

// TestSystemColumnReferences holds the statements that name a system
// column to PostgreSQL's answers, as 12.22 and 18.7 gave them: the lookup
// finds a system column, which each command refuses with 0A000 where it
// refuses one; an index or a key refuses one only once every key and
// INCLUDE column is resolved, a foreign key at once; ADD IDENTITY fails on
// its type; a view has no system columns; a BEFORE trigger's WHEN may read
// OLD's system columns but not NEW's.
func TestSystemColumnReferences(t *testing.T) {
	const setup = `CREATE TABLE t (a int, b text);
CREATE VIEW v AS SELECT 1 AS a;
CREATE TABLE p (a int PRIMARY KEY);
CREATE FUNCTION tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';`
	tests := []struct {
		sql  string
		code string // "" when the statement succeeds
		only Version
	}{
		{sql: "ALTER TABLE t DROP COLUMN IF EXISTS ctid", code: CodeFeatureNotSupported},
		{sql: "ALTER TABLE t RENAME COLUMN cmin TO z", code: CodeFeatureNotSupported},
		{sql: "ALTER TABLE t ALTER COLUMN ctid SET STATISTICS 10", code: CodeFeatureNotSupported},
		{sql: "ALTER TABLE t ALTER COLUMN xmin SET NOT NULL", code: CodeFeatureNotSupported},
		{sql: "ALTER TABLE t ALTER COLUMN xmin ADD GENERATED ALWAYS AS IDENTITY", code: CodeInvalidParameterValue},
		{sql: "ALTER TABLE t ALTER COLUMN nosuch ADD GENERATED ALWAYS AS IDENTITY", code: CodeUndefinedColumn},
		{sql: "ALTER VIEW v ALTER COLUMN ctid SET DEFAULT 1", code: CodeUndefinedColumn},
		{sql: "ALTER TABLE t ADD UNIQUE (ctid)", code: CodeFeatureNotSupported},
		{sql: "ALTER TABLE t ADD UNIQUE (ctid, nosuch)", code: CodeUndefinedColumn},
		{sql: "ALTER TABLE t ADD UNIQUE (a) INCLUDE (ctid, nosuch)", code: CodeUndefinedColumn},
		{sql: "CREATE INDEX ON t (ctid, nosuch)", code: CodeUndefinedColumn},
		{sql: "CREATE INDEX ON t (ctid)", code: CodeFeatureNotSupported},
		{sql: "CREATE INDEX ON t ((tableoid::int + a))", code: CodeFeatureNotSupported},
		{sql: "CREATE INDEX ON t (a) WHERE xmin <> '0'", code: CodeFeatureNotSupported},
		{sql: "CREATE TABLE c (a int, b int, FOREIGN KEY (ctid, nosuch) REFERENCES p (a, a))", code: CodeFeatureNotSupported},
		{sql: "CREATE TABLE c (a int REFERENCES p (ctid))", code: CodeFeatureNotSupported},
		{sql: "CREATE TRIGGER tr BEFORE UPDATE ON t FOR EACH ROW WHEN (OLD.xmin IS NOT NULL) EXECUTE FUNCTION tf()"},
		{sql: "CREATE TRIGGER tr AFTER UPDATE ON t FOR EACH ROW WHEN (NEW.ctid IS NOT NULL) EXECUTE FUNCTION tf()"},
		{sql: "CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW WHEN (NEW.tableoid IS NOT NULL) EXECUTE FUNCTION tf()", code: CodeFeatureNotSupported},
		{sql: "CREATE TABLE n (a int, NOT NULL xmax)", code: CodeFeatureNotSupported, only: PG18},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			if tt.only != 0 && tt.only != v {
				continue
			}
			t.Run(fmt.Sprintf("%s/%d", tt.sql, v), func(t *testing.T) {
				c := NewWithVersion(v)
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
