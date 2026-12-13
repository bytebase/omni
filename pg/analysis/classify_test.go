package analysis

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	omnipg "github.com/bytebase/omni/pg"
	"github.com/bytebase/omni/pg/ast"
)

func parseNodes(t *testing.T, sql string) []ast.Node {
	t.Helper()
	stmts, err := omnipg.Parse(sql)
	require.NoError(t, err)
	var nodes []ast.Node
	for _, stmt := range stmts {
		nodes = append(nodes, stmt.AST)
	}
	return nodes
}

func TestValidateQuery(t *testing.T) {
	tests := []struct {
		sql         string
		readOnly    bool
		returnsData bool
	}{
		{`select* from t`, true, true},
		{`explain select * from t;`, true, true},
		{`explain    analyze select * from t`, true, true},
		{`explain    analyze insert into t values (1)`, false, false},
		{`EXPLAIN ANALYZE WITH cte1 AS (DELETE FROM t RETURNING id) SELECT * FROM cte1`, false, false},
		{`EXPLAIN (ANALYZE off) DELETE FROM t`, true, true},
		{`EXPLAIN (ANALYZE on) DELETE FROM t`, false, false},
		{`
				With t as (
					select * from t1
				), tx as (
					delete from t2
				)
				select * from t;
				`, false, false},
		{`
				With t as (
					select * from t1
				), tx as (
					select * from t1
				)
				update t set a = 1;
				`, false, false},
		{`
				With t as (
					select * from t1
				), tx as (
					select * from t1
				)
				insert into t values (1, 2, 3);
				`, false, false},
		{`WITH x AS (MERGE INTO t a USING t b ON a.id = b.id WHEN MATCHED THEN UPDATE SET id = a.id RETURNING a.secret) SELECT secret FROM x`, false, false},
		{`MERGE INTO t a USING t b ON a.id = b.id WHEN MATCHED THEN UPDATE SET id = a.id RETURNING a.secret`, false, false},
		{`UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a, new.a`, false, false},
		{`WITH x AS (DELETE FROM t RETURNING WITH (OLD AS o) o.a) SELECT * FROM x`, false, false},
		{`SELECT a INTO t2 FROM t`, false, false},
		{`WITH x AS (VALUES (1), (2)) SELECT * FROM x`, true, true},
		{`WITH x AS (TABLE t) SELECT * FROM x`, true, true},
		{`WITH x AS (SELECT 1 UNION SELECT 2) SELECT * FROM x`, true, true},
		{`WITH RECURSIVE x AS (SELECT 1 UNION SELECT n + 1 FROM x WHERE n < 5) SELECT * FROM x`, true, true},
		{"select * from t where a = 'klasjdfkljsa$tag$; -- lkjdlkfajslkdfj'", true, true},
		{`
				With t as (
					select * from t1 where a = 'insert'
				), tx as (
					select * from "delete"
				) /* UPDATE */
				select "update" from t;
				`, true, true},
		{`create table t (a int);`, false, false},
		// VACUUM and ANALYZE write statistics or reclaim space, whichever
		// relation_expr form names the table (PostgreSQL 18 reads ONLY and *).
		{`ANALYZE t`, false, false},
		{`ANALYZE ONLY t`, false, false},
		{`VACUUM (ANALYZE) ONLY (t) (a), u *`, false, false},
		{`ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO r`, false, false},
		{`SELECT * FROM t1; SELECT * FROM t2;`, true, true},
		{`SELECT * FROM t1; SELECT * FROM t2; SHOW search_path;`, true, true},
		{`SET work_mem = '128MB'; SELECT * FROM t1;`, true, false},
		{`SELECT * FROM t1; INSERT INTO t2 VALUES (1);`, false, false},
		{`SELECT * FROM t1; CREATE TABLE t2 (a int);`, false, false},
		{`EXPLAIN SELECT * FROM t1; SELECT * FROM t2;`, true, true},
	}
	for _, tc := range tests {
		readOnly, returnsData := ValidateQuery(parseNodes(t, tc.sql))
		require.Equal(t, tc.readOnly, readOnly, tc.sql)
		require.Equal(t, tc.returnsData, returnsData, tc.sql)
	}
}

func TestStatementTypes(t *testing.T) {
	tests := []struct {
		sql  string
		want []analysis.StatementType
	}{
		{"CREATE TABLE t1 (id INT);", []analysis.StatementType{analysis.CreateTable}},
		{"CREATE VIEW v1 AS SELECT * FROM t1;", []analysis.StatementType{analysis.CreateView}},
		{"CREATE INDEX idx_name ON t1(name);", []analysis.StatementType{analysis.CreateIndex}},
		{"CREATE SEQUENCE seq1;", []analysis.StatementType{analysis.CreateSequence}},
		{"CREATE SCHEMA schema1;", []analysis.StatementType{analysis.CreateSchema}},
		{"CREATE FUNCTION func1() RETURNS INT AS $$ BEGIN RETURN 1; END; $$ LANGUAGE plpgsql;", []analysis.StatementType{analysis.CreateFunction}},
		{"DROP TABLE t1;", []analysis.StatementType{analysis.DropTable}},
		{"DROP INDEX idx_name;", []analysis.StatementType{analysis.DropIndex}},
		{"DROP SCHEMA schema1;", []analysis.StatementType{analysis.DropSchema}},
		{"DROP SEQUENCE seq1;", []analysis.StatementType{analysis.DropSequence}},
		{"DROP EXTENSION postgis;", []analysis.StatementType{analysis.DropExtension}},
		{"DROP DATABASE testdb;", []analysis.StatementType{analysis.DropDatabase}},
		{"DROP TYPE custom_type;", []analysis.StatementType{analysis.DropType}},
		{"DROP TRIGGER trig1 ON t1;", []analysis.StatementType{analysis.DropTrigger}},
		{"DROP VIEW v1;", []analysis.StatementType{analysis.DropView}},
		{"DROP FUNCTION func1();", []analysis.StatementType{analysis.DropFunction}},
		{"CREATE TYPE custom_type AS ENUM ('a', 'b', 'c');", []analysis.StatementType{analysis.CreateType}},
		{"ALTER TABLE t1 ADD COLUMN name VARCHAR(100);", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER TABLE t1 ADD CONSTRAINT pk_id PRIMARY KEY (id);", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER TABLE t1 DROP COLUMN name;", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER TABLE t1 DROP CONSTRAINT pk_id;", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER TABLE t1 ALTER COLUMN name TYPE TEXT;", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER TABLE t1 ALTER COLUMN name DROP DEFAULT;", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER TABLE t1 ALTER COLUMN name DROP NOT NULL;", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER VIEW v1 OWNER TO user1;", []analysis.StatementType{analysis.AlterView}},
		{"ALTER TABLE t1 ENABLE ROW LEVEL SECURITY;", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER SEQUENCE seq1 RESTART WITH 100;", []analysis.StatementType{analysis.AlterSequence}},
		{"INSERT INTO t1 (id) VALUES (1);", []analysis.StatementType{analysis.Insert}},
		{"UPDATE t1 SET name = 'test' WHERE id = 1;", []analysis.StatementType{analysis.Update}},
		{"DELETE FROM t1 WHERE id = 1;", []analysis.StatementType{analysis.Delete}},
		{"TRUNCATE TABLE t1;", []analysis.StatementType{analysis.Truncate}},
		{"COMMENT ON TABLE t1 IS 'test table';", []analysis.StatementType{analysis.Comment}},
		{"CREATE TABLE t1 (id INT);\nCREATE INDEX idx_id ON t1(id);\nINSERT INTO t1 (id) VALUES (1);", []analysis.StatementType{analysis.CreateTable, analysis.CreateIndex, analysis.Insert}},
		{"ALTER TABLE t1 RENAME TO t2;", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER TABLE t1 RENAME COLUMN old_name TO new_name;", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER TABLE t1 RENAME old_name TO new_name;", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER TABLE t1 RENAME CONSTRAINT old_constraint TO new_constraint;", []analysis.StatementType{analysis.AlterTable}},
		{"ALTER INDEX idx_old RENAME TO idx_new;", []analysis.StatementType{analysis.RenameIndex}},
		{"ALTER SCHEMA old_schema RENAME TO new_schema;", []analysis.StatementType{analysis.RenameSchema}},
		{"ALTER SEQUENCE seq_old RENAME TO seq_new;", []analysis.StatementType{analysis.RenameSequence}},
		{"ALTER VIEW v_old RENAME TO v_new;", []analysis.StatementType{analysis.AlterView}},
		{"DROP MATERIALIZED VIEW mv1;", []analysis.StatementType{analysis.DropTable}},
		{"MERGE INTO t1 USING t2 ON t1.id = t2.id WHEN MATCHED THEN DELETE;", []analysis.StatementType{analysis.Merge}},
		{"UPDATE t1 SET c = 1 RETURNING WITH (OLD AS o, NEW AS n) o.c, n.c;", []analysis.StatementType{analysis.Update}},
		{"WITH d AS (DELETE FROM t1 RETURNING WITH (OLD AS o) o.id) SELECT count(*) FROM d;", []analysis.StatementType{analysis.Delete}},
		{"WITH d AS (DELETE FROM t1 RETURNING id) SELECT count(*) FROM d;", []analysis.StatementType{analysis.Delete}},
		{"WITH d AS (DELETE FROM t1 RETURNING *), u AS (UPDATE t3 SET c = 1 RETURNING id) INSERT INTO t2 SELECT * FROM d;", []analysis.StatementType{analysis.Insert, analysis.Delete, analysis.Update}},
		{"EXPLAIN ANALYZE MERGE INTO t1 USING t2 ON t1.id = t2.id WHEN MATCHED THEN DELETE;", []analysis.StatementType{analysis.Merge}},
		{"EXPLAIN (ANALYZE, BUFFERS) WITH d AS (DELETE FROM t1 RETURNING id) UPDATE t2 SET c = 1 FROM d;", []analysis.StatementType{analysis.Update, analysis.Delete}},
		{"EXPLAIN WITH d AS (DELETE FROM t1 RETURNING id) SELECT count(*) FROM d;", nil},
		{"EXPLAIN (ANALYZE FALSE) DELETE FROM t1;", nil},
		{"EXPLAIN (ANALYZE 1) DELETE FROM t1;", []analysis.StatementType{analysis.Delete}},
		{"CREATE TABLE archive AS WITH d AS (DELETE FROM t1 RETURNING *) SELECT * FROM d;", []analysis.StatementType{analysis.CreateTable, analysis.Delete}},
		{"WITH d AS (DELETE FROM t1 RETURNING *) SELECT * INTO archive FROM d;", []analysis.StatementType{analysis.CreateTable, analysis.Delete}},
		{"CREATE MATERIALIZED VIEW mv AS SELECT * FROM t1;", []analysis.StatementType{analysis.CreateView}},
		{"CREATE FUNCTION purge() RETURNS bigint LANGUAGE sql BEGIN ATOMIC WITH d AS (DELETE FROM t1 RETURNING 1) SELECT count(*) FROM d; END;", []analysis.StatementType{analysis.CreateFunction}},
		{"CALL archive_orders(30);", []analysis.StatementType{analysis.Execute}},
		{"DO $$ BEGIN DELETE FROM t1; END $$;", []analysis.StatementType{analysis.Execute}},
		{"DO LANGUAGE plpgsql $$ BEGIN PERFORM 1; END $$;", []analysis.StatementType{analysis.Execute}},
		{"EXECUTE purge_stmt(30);", []analysis.StatementType{analysis.Execute}},
		{"EXPLAIN ANALYZE EXECUTE purge_stmt(30);", []analysis.StatementType{analysis.Execute}},
		{"EXPLAIN EXECUTE purge_stmt(30);", nil},
		{"PREPARE purge_stmt(int) AS DELETE FROM t1 WHERE id = $1;", nil},
		{"CREATE PROCEDURE archive_orders(days int) LANGUAGE sql AS $$ DELETE FROM t1 $$;", []analysis.StatementType{analysis.CreateFunction}},
		{"ANALYZE t1;", nil},
		{"ANALYZE ONLY t1;", nil},
		{"VACUUM FULL t1 *;", nil},
		{"ALTER DEFAULT PRIVILEGES REVOKE UPDATE ON LARGE OBJECTS FROM r;", nil},
	}
	for _, tc := range tests {
		var got []analysis.StatementType
		for _, node := range parseNodes(t, tc.sql) {
			got = append(got, statementTypes(node)...)
		}
		require.Equal(t, tc.want, got, tc.sql)
	}
}

func TestUnwrapExplainAnalyze(t *testing.T) {
	tests := []struct {
		sql      string
		wantText string
		wantNode string
	}{
		{"EXPLAIN ANALYZE DELETE FROM t WHERE a = 1", "DELETE FROM t WHERE a = 1", "*ast.DeleteStmt"},
		{"EXPLAIN (ANALYZE, BUFFERS) WITH c AS (SELECT 1) SELECT * FROM c ORDER BY 1", "WITH c AS (SELECT 1) SELECT * FROM c ORDER BY 1", "*ast.SelectStmt"},
		{"EXPLAIN ANALYZE CREATE TABLE n AS WITH c AS (SELECT 1) SELECT * FROM c", "CREATE TABLE n AS WITH c AS (SELECT 1) SELECT * FROM c", "*ast.CreateTableAsStmt"},
		{"EXPLAIN DELETE FROM t", "EXPLAIN DELETE FROM t", "*ast.ExplainStmt"},
		{"EXPLAIN (ANALYZE false) DELETE FROM t", "EXPLAIN (ANALYZE false) DELETE FROM t", "*ast.ExplainStmt"},
		{"DELETE FROM t", "DELETE FROM t", "*ast.DeleteStmt"},
	}
	for _, tc := range tests {
		nodes := parseNodes(t, tc.sql)
		require.Len(t, nodes, 1)
		node, text := UnwrapExplainAnalyze(nodes[0], tc.sql)
		require.Equal(t, tc.wantText, text, tc.sql)
		require.Equal(t, tc.wantNode, fmt.Sprintf("%T", node), tc.sql)
	}

	// Text that does not hold the statement keeps the EXPLAIN's text.
	nodes := parseNodes(t, "EXPLAIN ANALYZE DELETE FROM t")
	node, text := UnwrapExplainAnalyze(nodes[0], "")
	require.Equal(t, "", text)
	require.IsType(t, &ast.DeleteStmt{}, node)
}
