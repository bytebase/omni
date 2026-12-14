package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mssql/parser"
)

func TestValidateQuery(t *testing.T) {
	tests := []struct {
		statement string
		valid     bool
		allQuery  bool
	}{
		{"SELECT id FROM t", true, true},
		{"SELECT 1; SELECT 2;", true, true},
		{"SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED\nSELECT id FROM t", true, false},
		{"SET TRANSACTION ISOLATION LEVEL READ COMMITTED; SET TRANSACTION ISOLATION LEVEL REPEATABLE READ; SET TRANSACTION ISOLATION LEVEL SNAPSHOT; SELECT 1", true, false},
		{"set nocount on; select id from t", true, false},
		{"SET NOCOUNT OFF; SET TRANSACTION ISOLATION LEVEL READ COMMITTED", true, false},
		{"SET NOCOUNT, FMTONLY ON; SELECT id FROM t", false, false},
		{"SET XACT_ABORT ON; SELECT id FROM t", false, false},
		{"SET STATISTICS XML ON; SELECT id FROM t", false, false},
		{"SET SHOWPLAN_XML ON", false, false},
		{"SET ROWCOUNT 10; SELECT id FROM t", false, false},
		{"SET IDENTITY_INSERT t ON", false, false},
		{"DECLARE @n int = 1; SELECT @n", false, false},
		{"SET @n = 1", false, false},
		{"SET TRANSACTION ISOLATION LEVEL READ UNCOMMITTED; DELETE FROM t", false, false},
		{"SELECT id INTO #t FROM t", false, false},
		{"SELECT id INTO ##t FROM t", false, false},
		{"SELECT id INTO t2 FROM t UNION SELECT id FROM t1", false, false},
		{"", false, false},
		{";", false, false},
	}
	for _, tc := range tests {
		valid, allQuery, err := Engine.ValidateQuery(tc.statement)
		if err != nil {
			t.Fatalf("%q: %v", tc.statement, err)
		}
		if valid != tc.valid || allQuery != tc.allQuery {
			t.Errorf("%q: got (%v, %v), want (%v, %v)", tc.statement, valid, allQuery, tc.valid, tc.allQuery)
		}
	}
}

func TestStatementTypeOf(t *testing.T) {
	tests := []struct {
		statement string
		want      analysis.StatementType
	}{
		{"ALTER DATABASE d SET RECOVERY FULL", analysis.AlterDatabase},
		{"ALTER INDEX i ON t REBUILD", analysis.AlterIndex},
		{"ALTER TABLE t ADD b INT", analysis.AlterTable},
		{"CREATE DATABASE d", analysis.CreateDatabase},
		{"CREATE INDEX i ON t (a)", analysis.CreateIndex},
		{"CREATE SCHEMA s", analysis.CreateSchema},
		{"CREATE TABLE t (a INT)", analysis.CreateTable},
		{"CREATE VIEW v AS SELECT 1 AS a", analysis.CreateView},
		{"DROP DATABASE d", analysis.DropDatabase},
		{"DROP INDEX i ON t", analysis.DropIndex},
		{"DROP SCHEMA s", analysis.DropSchema},
		{"DROP TABLE t", analysis.DropTable},
		{"DROP VIEW v", analysis.DropView},
		{"DROP PROCEDURE p", analysis.StatementTypeUnspecified},
		{"TRUNCATE TABLE t", analysis.Truncate},
		{"DELETE FROM t", analysis.Delete},
		{"INSERT INTO t VALUES (1)", analysis.Insert},
		{"UPDATE t SET a = 1", analysis.Update},
		{"EXEC p", analysis.Execute},
		{"SELECT 1", analysis.StatementTypeUnspecified},
	}
	for _, tc := range tests {
		list, err := parser.Parse(tc.statement)
		if err != nil || len(list.Items) != 1 {
			t.Fatalf("%q: %v", tc.statement, err)
		}
		if got := statementTypeOf(list.Items[0]); got != tc.want {
			t.Errorf("%q: got %v, want %v", tc.statement, got, tc.want)
		}
	}
}
