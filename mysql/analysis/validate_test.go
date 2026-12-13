package analysis_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	omnianalysis "github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mysql/analysis"
	"github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/parser"
)

func parse(t *testing.T, statement string) []ast.Node {
	t.Helper()
	list, err := parser.Parse(statement)
	require.NoError(t, err, statement)
	return list.Items
}

func TestValidateQuery(t *testing.T) {
	tests := []struct {
		statement   string
		readOnly    bool
		returnsData bool
	}{
		{"SELECT a FROM t", true, true},
		{"SELECT a FROM t; SHOW TABLES", true, true},
		{"SET @a = 1", true, false},
		{"SELECT a INTO @x FROM t", true, false},
		{"SELECT a FROM t INTO OUTFILE '/tmp/x'", false, false},
		{"EXPLAIN SELECT a FROM t", true, true},
		{"EXPLAIN DELETE FROM t", true, true},
		{"INSERT INTO t VALUES (1)", false, false},
		{"SELECT 1; DELETE FROM t", false, false},
		{"SHOW CREATE TABLE bytebase;", true, true},
		{"DESC bytebase;", true, true},
		{"SELECT * FROM t1 WHERE c1 = 1; SELECT * FROM t2;", true, true},
		{"CREATE TABLE t1 (c1 INT);", false, false},
		{"UPDATE t1 SET c1 = 1;", false, false},
		{"EXPLAIN FORMAT=JSON DELETE FROM t1;", true, true},
		{"select* from t", true, true},
		{"explain    analyze select * from t", true, true},
		{"explain    analyze update t set a = 5", false, true},
		{"WITH t AS (SELECT * FROM t1), tx AS (SELECT * FROM t1) UPDATE t SET a = 1;", false, false},
		{"WITH t AS (SELECT * FROM t1), tx AS (SELECT * FROM t1) INSERT INTO t VALUES (1, 2, 3);", false, false},
		{"select * from t where a = 'klasjdfkljsa$tag$; -- lkjdlkfajslkdfj'", true, true},
		{"With t as (select * from t1 where a = 'insert'), tx as (select * from `delete`) /* UPDATE */ select `update` from t;", true, true},
		{"SET max_execution_time = 1000; select * from t", true, false},
		{"SET SESSION max_execution_time = 1000", true, false},
		{"SET TRANSACTION ISOLATION LEVEL READ COMMITTED", true, false},
		{"SET RESOURCE GROUP rg", true, false},
		{"SET ROLE r", true, false},
		{"SET GLOBAL max_connections = 10", false, false},
		{"SET @@GLOBAL.max_connections = 10", false, false},
		{"SET PERSIST max_connections = 10", false, false},
		{"SET PERSIST_ONLY max_connections = 10", false, false},
		{"SET @@persist_only.max_connections = 10", false, false},
		{"SET sql_mode = '', GLOBAL max_connections = 10", false, false},
		{"SET GLOBAL TRANSACTION ISOLATION LEVEL READ COMMITTED", false, false},
		{"SET RESOURCE GROUP rg FOR 1", false, false},
		{"SET PASSWORD = 'p'", false, false},
		{"SET DEFAULT ROLE r TO u", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			readOnly, returnsData := analysis.ValidateQuery(parse(t, tc.statement))
			require.Equal(t, tc.readOnly, readOnly)
			require.Equal(t, tc.returnsData, returnsData)
		})
	}
}

func TestValidateQueryExplainAnalyzeAndExportGate(t *testing.T) {
	tests := []struct {
		name      string
		statement string
		wantValid bool
	}{
		{"plain EXPLAIN", "EXPLAIN SELECT count(*) FROM t WHERE a = 1", true},
		{"EXPLAIN ANALYZE read", "EXPLAIN ANALYZE SELECT count(*) FROM t WHERE a = 1", true},
		{"EXPLAIN ANALYZE union", "EXPLAIN ANALYZE SELECT a FROM t UNION SELECT a FROM s", true},
		{"EXPLAIN ANALYZE delete", "EXPLAIN ANALYZE DELETE FROM t WHERE a = 1", false},
		{"EXPLAIN ANALYZE insert", "EXPLAIN ANALYZE INSERT INTO t SELECT a FROM s", false},
		{"EXPLAIN ANALYZE update", "EXPLAIN ANALYZE UPDATE t SET a = 1", false},
		{"plain EXPLAIN delete", "EXPLAIN DELETE FROM t WHERE a = 1", true},
		{"EXPLAIN ANALYZE outfile", "EXPLAIN ANALYZE SELECT a FROM t INTO OUTFILE '/tmp/x'", false},
		{"bare export", "SELECT a FROM t INTO OUTFILE '/tmp/x'", false},
		{"bare dump", "SELECT a FROM t INTO DUMPFILE '/tmp/x'", false},
		{"export second arm", "SELECT 1 UNION SELECT a FROM t INTO OUTFILE '/tmp/x'", false},
		{"export braced arm", "(SELECT a FROM t INTO OUTFILE '/tmp/x') UNION (SELECT 1)", false},
		{"export subquery", "SELECT * FROM (SELECT a FROM t INTO OUTFILE '/tmp/x') y", false},
		{"export plain EXPLAIN", "EXPLAIN SELECT a FROM t INTO OUTFILE '/tmp/x'", false},
		{"dump plain EXPLAIN", "EXPLAIN SELECT a FROM t INTO DUMPFILE '/tmp/x'", false},
		{"export arm plain EXPLAIN", "EXPLAIN SELECT 1 UNION SELECT a FROM t INTO OUTFILE '/tmp/x'", false},
		{"plain set op", "SELECT 1 UNION SELECT 2", true},
		{"variable assignment", "SELECT a FROM t INTO @v", true},
		{"variable assignment plain EXPLAIN", "EXPLAIN SELECT a FROM t INTO @v", true},
		{"variable assignment EXPLAIN ANALYZE", "EXPLAIN ANALYZE SELECT a FROM t INTO @v", false},
		{"variable assignment arm EXPLAIN ANALYZE", "EXPLAIN ANALYZE SELECT 1 UNION SELECT a FROM t INTO @v", false},
		{"string literal", "SELECT 'INTO OUTFILE' FROM t", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			readOnly, _ := analysis.ValidateQuery(parse(t, tc.statement))
			require.Equal(t, tc.wantValid, readOnly, tc.statement)
		})
	}
}

func TestStatementTypeOf(t *testing.T) {
	tests := []struct {
		statement string
		want      omnianalysis.StatementType
	}{
		{"CREATE TABLE t (a INT)", omnianalysis.CreateTable},
		{"CREATE DATABASE d", omnianalysis.CreateDatabase},
		{"CREATE INDEX i ON t (a)", omnianalysis.CreateIndex},
		{"DROP TABLE t", omnianalysis.DropTable},
		{"ALTER TABLE t ADD COLUMN b INT", omnianalysis.AlterTable},
		{"TRUNCATE TABLE t", omnianalysis.Truncate},
		{"RENAME TABLE t TO u", omnianalysis.Rename},
		{"INSERT INTO t VALUES (1)", omnianalysis.Insert},
		{"UPDATE t SET a = 1", omnianalysis.Update},
		{"DELETE FROM t", omnianalysis.Delete},
		{"CALL p()", omnianalysis.Execute},
		{"SELECT 1", omnianalysis.StatementTypeUnspecified},
		{"PREPARE s FROM 'SELECT 1'", omnianalysis.StatementTypeUnspecified},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			nodes := parse(t, tc.statement)
			require.Len(t, nodes, 1)
			require.Equal(t, tc.want, analysis.StatementTypeOf(nodes[0]))
		})
	}
}
