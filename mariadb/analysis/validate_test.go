package analysis_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	omnianalysis "github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mariadb/analysis"
	"github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/mariadb/parser"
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
		{"INSERT INTO t VALUES (1) RETURNING id", false, true},
		{"REPLACE INTO t VALUES (1) RETURNING id", false, true},
		{"DELETE FROM t RETURNING id", false, true},
		{"UPDATE t SET a = 1", false, false},
		{"SELECT 1; DELETE FROM t", false, false},
		// MariaDB ends a comment it skips at the second "*/" here, and runs the
		// INSERT.
		{"SELECT 1 /*!80000 /* /* */ */; INSERT INTO t VALUES (1) -- */", false, false},
		{"SELECT 1 /*!80000 /* /* */ ; INSERT INTO t VALUES (1) */", true, true},
		{"SHOW CREATE TABLE bytebase;", true, true},
		{"DESC bytebase;", true, true},
		{"SELECT * FROM t1 WHERE c1 = 1; SELECT * FROM t2;", true, true},
		{"CREATE TABLE t1 (c1 INT);", false, false},
		{"EXPLAIN FORMAT=JSON DELETE FROM t1;", true, true},
		{"select* from t", true, true},
		{"analyze select * from t", false, true},
		{"analyze update t set a = 5", false, true},
		{"select * from t where a = 'klasjdfkljsa$tag$; -- lkjdlkfajslkdfj'", true, true},
		{"With t as (select * from t1 where a = 'insert'), tx as (select * from `delete`) /* UPDATE */ select `update` from t;", true, true},
		{"SET max_execution_time = 1000; select * from t", true, false},
		{"SET SESSION max_statement_time = 1", true, false},
		{"SET TRANSACTION ISOLATION LEVEL READ COMMITTED", true, false},
		{"SET ROLE r", true, false},
		{"SET GLOBAL max_connections = 10", false, false},
		{"SET @@GLOBAL.max_connections = 10", false, false},
		{"SET sql_mode = '', GLOBAL max_connections = 10", false, false},
		{"SET GLOBAL TRANSACTION ISOLATION LEVEL READ COMMITTED", false, false},
		{"SET PASSWORD = PASSWORD('p')", false, false},
		{"SET DEFAULT ROLE r FOR u", false, false},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			readOnly, returnsData := analysis.ValidateQuery(parse(t, tc.statement))
			require.Equal(t, tc.readOnly, readOnly)
			require.Equal(t, tc.returnsData, returnsData)
		})
	}
}

func TestStatementTypeOf(t *testing.T) {
	tests := []struct {
		statement string
		want      omnianalysis.StatementType
	}{
		{"CREATE TABLE t (a INT)", omnianalysis.CreateTable},
		{"CREATE OR REPLACE TABLE u (a INT)", omnianalysis.CreateTable},
		{"CREATE DATABASE d", omnianalysis.CreateDatabase},
		{"CREATE INDEX i ON t (a)", omnianalysis.CreateIndex},
		{"DROP TABLE t", omnianalysis.DropTable},
		{"ALTER TABLE t ADD COLUMN b INT", omnianalysis.AlterTable},
		{"ALTER TABLE t DROP COLUMN IF EXISTS b", omnianalysis.AlterTable},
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
