package analysis

import (
	"testing"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser/statements"
	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/analysis"
)

func TestStatementTypes(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      []analysis.StatementType
	}{
		{statement: `CREATE DATABASE d`, want: []analysis.StatementType{analysis.CreateDatabase}},
		{statement: `CREATE TABLE t (id INT PRIMARY KEY)`, want: []analysis.StatementType{analysis.CreateTable}},
		{statement: `CREATE TABLE t2 AS SELECT * FROM t`, want: []analysis.StatementType{analysis.CreateTable}},
		{statement: `CREATE VIEW v AS SELECT * FROM t`, want: []analysis.StatementType{analysis.CreateView}},
		{statement: `CREATE MATERIALIZED VIEW mv AS SELECT * FROM t`, want: []analysis.StatementType{analysis.CreateView}},
		{statement: `CREATE INDEX ON t (c)`, want: []analysis.StatementType{analysis.CreateIndex}},
		{statement: `CREATE SEQUENCE s`, want: []analysis.StatementType{analysis.CreateSequence}},
		{statement: `CREATE SCHEMA app`, want: []analysis.StatementType{analysis.CreateSchema}},
		{statement: `CREATE FUNCTION f() RETURNS INT LANGUAGE SQL AS 'SELECT 1'`, want: []analysis.StatementType{analysis.CreateFunction}},
		{statement: `CREATE PROCEDURE p() LANGUAGE SQL AS 'SELECT 1'`, want: []analysis.StatementType{analysis.CreateFunction}},
		{statement: `CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION f()`, want: []analysis.StatementType{analysis.CreateTrigger}},
		{statement: `CREATE EXTENSION IF NOT EXISTS pg_trgm`, want: []analysis.StatementType{analysis.CreateExtension}},
		{statement: `CREATE TYPE e AS ENUM ('a', 'b')`, want: []analysis.StatementType{analysis.CreateType}},
		{statement: `DROP DATABASE d`, want: []analysis.StatementType{analysis.DropDatabase}},
		{statement: `DROP TABLE t`, want: []analysis.StatementType{analysis.DropTable}},
		{statement: `DROP MATERIALIZED VIEW mv`, want: []analysis.StatementType{analysis.DropTable}},
		{statement: `DROP VIEW v`, want: []analysis.StatementType{analysis.DropView}},
		{statement: `DROP INDEX t@idx`, want: []analysis.StatementType{analysis.DropIndex}},
		{statement: `DROP SEQUENCE s`, want: []analysis.StatementType{analysis.DropSequence}},
		{statement: `DROP SCHEMA app`, want: []analysis.StatementType{analysis.DropSchema}},
		{statement: `DROP TYPE e`, want: []analysis.StatementType{analysis.DropType}},
		{statement: `DROP TRIGGER tr ON t`, want: []analysis.StatementType{analysis.DropTrigger}},
		{statement: `DROP FUNCTION f`, want: []analysis.StatementType{analysis.DropFunction}},
		{statement: `TRUNCATE t`, want: []analysis.StatementType{analysis.Truncate}},
		{statement: `ALTER DATABASE d RENAME TO d2`, want: []analysis.StatementType{analysis.AlterDatabase}},
		{statement: `ALTER DATABASE d OWNER TO u`, want: []analysis.StatementType{analysis.AlterDatabase}},
		{statement: `ALTER DATABASE d PRIMARY REGION "us-east1"`, want: []analysis.StatementType{analysis.AlterDatabase}},
		{statement: `ALTER DATABASE d SURVIVE REGION FAILURE`, want: []analysis.StatementType{analysis.AlterDatabase}},
		{statement: `ALTER DATABASE d CONFIGURE ZONE USING num_replicas = 5`, want: []analysis.StatementType{analysis.AlterDatabase}},
		{statement: `ALTER DATABASE d SET timezone = 'UTC'`, want: []analysis.StatementType{analysis.AlterDatabase}},
		{statement: `ALTER ROLE u SET timezone = 'UTC'`},
		{statement: `ALTER TABLE t CONFIGURE ZONE USING num_replicas = 5`, want: []analysis.StatementType{analysis.AlterTable}},
		{statement: `ALTER INDEX t@idx CONFIGURE ZONE USING num_replicas = 5`, want: []analysis.StatementType{analysis.AlterIndex}},
		{statement: `ALTER RANGE default CONFIGURE ZONE USING num_replicas = 5`},
		{statement: `ALTER TABLE t ADD COLUMN c2 INT`, want: []analysis.StatementType{analysis.AlterTable}},
		{statement: `ALTER TABLE t RENAME COLUMN c TO c2`, want: []analysis.StatementType{analysis.AlterTable}},
		{statement: `ALTER TABLE t SET LOCALITY REGIONAL BY ROW`, want: []analysis.StatementType{analysis.AlterTable}},
		{statement: `ALTER TABLE t SET SCHEMA app`, want: []analysis.StatementType{analysis.AlterTable}},
		{statement: `ALTER VIEW v OWNER TO u`, want: []analysis.StatementType{analysis.AlterView}},
		{statement: `ALTER SEQUENCE s OWNER TO u`, want: []analysis.StatementType{analysis.AlterSequence}},
		{statement: `ALTER INDEX t@idx NOT VISIBLE`, want: []analysis.StatementType{analysis.AlterIndex}},
		{statement: `ALTER SEQUENCE s RESTART WITH 100`, want: []analysis.StatementType{analysis.AlterSequence}},
		{statement: `ALTER TYPE e ADD VALUE 'c'`, want: []analysis.StatementType{analysis.AlterType}},
		{statement: `ALTER TABLE t RENAME TO t2`, want: []analysis.StatementType{analysis.AlterTable}},
		{statement: `ALTER VIEW v RENAME TO v2`, want: []analysis.StatementType{analysis.AlterView}},
		{statement: `ALTER MATERIALIZED VIEW mv RENAME TO mv2`, want: []analysis.StatementType{analysis.AlterTable}},
		{statement: `ALTER SEQUENCE s RENAME TO s2`, want: []analysis.StatementType{analysis.RenameSequence}},
		{statement: `ALTER INDEX t@idx RENAME TO idx2`, want: []analysis.StatementType{analysis.RenameIndex}},
		{statement: `ALTER SCHEMA app RENAME TO app2`, want: []analysis.StatementType{analysis.RenameSchema}},
		{statement: `COMMENT ON TABLE t IS 'comment'`, want: []analysis.StatementType{analysis.Comment}},
		{statement: `COMMENT ON COLUMN t.c IS 'comment'`, want: []analysis.StatementType{analysis.Comment}},
		{statement: `INSERT INTO t VALUES (1)`, want: []analysis.StatementType{analysis.Insert}},
		{statement: `UPSERT INTO t VALUES (1)`, want: []analysis.StatementType{analysis.Insert}},
		{statement: `UPDATE t SET c = 1`, want: []analysis.StatementType{analysis.Update}},
		{statement: `DELETE FROM t WHERE id = 1`, want: []analysis.StatementType{analysis.Delete}},
		{statement: `CALL archive_orders(30)`, want: []analysis.StatementType{analysis.Execute}},
		{statement: `DO $$ BEGIN DELETE FROM t; END $$`, want: []analysis.StatementType{analysis.Execute}},
		{statement: `EXECUTE purge_stmt(30)`, want: []analysis.StatementType{analysis.Execute}},
		{statement: `PREPARE purge_stmt (INT) AS DELETE FROM t WHERE id = $1`},
		{
			statement: `SET application_name = 'x'; CREATE TABLE t (id INT PRIMARY KEY); SELECT 1; INSERT INTO t VALUES (1)`,
			want:      []analysis.StatementType{analysis.CreateTable, analysis.Insert},
		},
		{statement: `WITH d AS (DELETE FROM t RETURNING id) SELECT count(*) FROM d`, want: []analysis.StatementType{analysis.Delete}},
		{statement: `SELECT * FROM [UPDATE t SET c = 1 RETURNING id]`, want: []analysis.StatementType{analysis.Update}},
		{statement: `SELECT * FROM [EXPLAIN ANALYZE DELETE FROM t]`, want: []analysis.StatementType{analysis.Delete}},
		{statement: `SELECT row_number() OVER (PARTITION BY (SELECT 1 FROM [DELETE FROM t RETURNING 1])) FROM u`, want: []analysis.StatementType{analysis.Delete}},
		{
			statement: `WITH d AS (DELETE FROM t RETURNING *) INSERT INTO t2 SELECT * FROM d`,
			want:      []analysis.StatementType{analysis.Insert, analysis.Delete},
		},
		{
			statement: `CREATE TABLE t_moved AS SELECT * FROM [DELETE FROM t RETURNING *]`,
			want:      []analysis.StatementType{analysis.CreateTable, analysis.Delete},
		},
		{statement: `EXPLAIN ANALYZE DELETE FROM t WHERE id = 1`, want: []analysis.StatementType{analysis.Delete}},
		{statement: `EXPLAIN ANALYZE (VERBOSE) UPSERT INTO t VALUES (1)`, want: []analysis.StatementType{analysis.Insert}},
		{statement: `EXPLAIN DELETE FROM t WHERE id = 1`},
		{statement: `SELECT * FROM t`},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			got := StatementTypes(mustParse(t, tc.statement))
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("StatementTypes() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func mustParse(t *testing.T, script string) statements.Statements {
	t.Helper()
	parsed, err := Parse(script)
	if err != nil {
		t.Fatalf("Parse(%q): %v", script, err)
	}
	return parsed
}

func TestStatementTypesFromParsed(t *testing.T) {
	parsed, err := ParseScript(`CREATE TABLE t (id INT); UPSERT INTO t VALUES (1);`)
	if err != nil {
		t.Fatalf("ParseScript: %v", err)
	}
	want := []analysis.StatementType{analysis.CreateTable, analysis.Insert}
	if diff := cmp.Diff(want, StatementTypesFromParsed(parsed)); diff != "" {
		t.Errorf("StatementTypesFromParsed() mismatch (-want +got):\n%s", diff)
	}
}

func TestEngineStatementTypes(t *testing.T) {
	parsed, err := ParseScript("WITH d AS (DELETE FROM a RETURNING id) INSERT INTO b SELECT id FROM d; SELECT 1;")
	if err != nil {
		t.Fatal(err)
	}
	var got [][]analysis.StatementType
	for _, statement := range parsed {
		got = append(got, Engine.StatementTypes(analysis.ParsedStatement{Node: statement}))
	}
	if diff := cmp.Diff([][]analysis.StatementType{{analysis.Insert, analysis.Delete}, nil}, got); diff != "" {
		t.Fatalf("StatementTypes mismatch (-want +got):\n%s", diff)
	}
	if got := Engine.StatementTypes(analysis.ParsedStatement{}); got != nil {
		t.Fatalf("StatementTypes of no node = %v", got)
	}
}
