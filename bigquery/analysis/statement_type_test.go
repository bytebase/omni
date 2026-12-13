package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/bigquery/parser"
)

func statementTypesOf(t *testing.T, statement string) []analysis.StatementType {
	t.Helper()
	file, _ := parser.Parse(statement)
	var got []analysis.StatementType
	if file != nil {
		for _, node := range file.Stmts {
			got = append(got, StatementTypeOf(node))
		}
	}
	return got
}

func TestStatementTypeOf(t *testing.T) {
	tests := []struct {
		statement string
		want      analysis.StatementType
	}{
		// DML.
		{"INSERT INTO `users` (id, name) VALUES (1, 'a');", analysis.Insert},
		{"INSERT INTO ds.users SELECT * FROM ds.staging;", analysis.Insert},
		{"UPDATE users SET name = 'b' WHERE id = 1;", analysis.Update},
		{"DELETE FROM users WHERE id = 1;", analysis.Delete},
		{"MERGE INTO users t USING staging s ON t.id = s.id WHEN MATCHED THEN UPDATE SET t.name = s.name;", analysis.Merge},
		{"TRUNCATE TABLE users;", analysis.Truncate},
		// DDL - create.
		{"CREATE TABLE users (id INT64, name STRING);", analysis.CreateTable},
		{"CREATE OR REPLACE TABLE users (id INT64);", analysis.CreateTable},
		{"CREATE SNAPSHOT TABLE snap CLONE users;", analysis.CreateTable},
		{"CREATE VIEW v AS SELECT 1;", analysis.CreateView},
		{"CREATE MATERIALIZED VIEW mv AS SELECT 1;", analysis.CreateView},
		{"CREATE SCHEMA ds;", analysis.CreateSchema},
		{"CREATE SEARCH INDEX idx ON users(name);", analysis.CreateIndex},
		{"CREATE FUNCTION f(x INT64) AS (x + 1);", analysis.CreateFunction},
		{"CREATE PROCEDURE p() BEGIN SELECT 1; END;", analysis.CreateProcedure},
		// DDL - alter.
		{"ALTER TABLE `users` ADD COLUMN status STRING;", analysis.AlterTable},
		{"ALTER TABLE users SET OPTIONS(description='x');", analysis.AlterTable},
		{"ALTER VIEW v SET OPTIONS(description='x');", analysis.AlterView},
		{"ALTER MATERIALIZED VIEW mv SET OPTIONS(enable_refresh=true);", analysis.AlterView},
		// DDL - drop.
		{"DROP TABLE users;", analysis.DropTable},
		{"DROP VIEW v;", analysis.DropView},
		{"DROP SCHEMA ds;", analysis.DropSchema},
		{"DROP MATERIALIZED VIEW mv;", analysis.DropView},
		{"DROP FUNCTION f;", analysis.DropFunction},
		{"DROP PROCEDURE p;", analysis.DropProcedure},
		{"DROP SEARCH INDEX idx ON users;", analysis.DropIndex},
		{"DROP SNAPSHOT TABLE snap;", analysis.DropTable},
		// Procedure calls and dynamic SQL.
		{"CALL ds.proc(1, 'a');", analysis.Execute},
		{"CALL `proj.ds.proc`();", analysis.Execute},
		{"CALL BQ.REFRESH_MATERIALIZED_VIEW('proj.ds.mv');", analysis.Execute},
		{"EXECUTE IMMEDIATE 'DROP TABLE ds.t';", analysis.Execute},
		{"EXECUTE IMMEDIATE \"SELECT @a\" INTO x USING 1 AS a;", analysis.Execute},
		{"EXECUTE IMMEDIATE CONCAT('DROP ', 'TABLE t');", analysis.Execute},
		// No enum value; see the deferral on StatementTypeOf.
		{"ALTER SCHEMA ds SET OPTIONS(description='x');", analysis.StatementTypeUnspecified},
		{"DROP ROW ACCESS POLICY rap ON users;", analysis.StatementTypeUnspecified},
		{"BEGIN CALL ds.proc(); END;", analysis.StatementTypeUnspecified},
		{"SELECT * FROM users;", analysis.StatementTypeUnspecified},
	}
	for _, tt := range tests {
		t.Run(tt.statement, func(t *testing.T) {
			got := statementTypesOf(t, tt.statement)
			require.Len(t, got, 1)
			require.Equal(t, tt.want, got[0])
		})
	}
}

// TestStatementTypeAgreesWithClassifier is the acceptance test: ClassifySQL
// derives DML membership by a different route than the AST switch, so a
// statement it calls DML must map onto a DML enum value. A disagreement means an
// approval rule keyed on statement.sql_type would mis-gate that statement.
func TestStatementTypeAgreesWithClassifier(t *testing.T) {
	dml := map[analysis.StatementType]bool{
		analysis.Insert:   true,
		analysis.Update:   true,
		analysis.Delete:   true,
		analysis.Merge:    true,
		analysis.Truncate: true,
	}
	statements := []string{
		"INSERT INTO users (id) VALUES (1);",
		"UPDATE users SET name = 'b' WHERE id = 1;",
		"DELETE FROM users WHERE id = 1;",
		"MERGE INTO users t USING staging s ON t.id = s.id WHEN MATCHED THEN UPDATE SET t.name = s.name;",
		"TRUNCATE TABLE users;",
		"CREATE TABLE users (id INT64);",
		"ALTER TABLE users ADD COLUMN status STRING;",
		"DROP TABLE users;",
		"CREATE VIEW v AS SELECT 1;",
		"SELECT * FROM users;",
	}
	for _, statement := range statements {
		t.Run(statement, func(t *testing.T) {
			got := statementTypesOf(t, statement)
			require.Len(t, got, 1)
			classified := ClassifySQL(statement)
			require.Equal(t, classified == analysis.DML, dml[got[0]],
				"classifier says %v, mapping says %v", classified, got[0])
		})
	}
}

func TestStatementTypeOfMultiStatement(t *testing.T) {
	got := statementTypesOf(t, "ALTER TABLE users ADD COLUMN status STRING;\nINSERT INTO users (id) VALUES (1);")
	require.Equal(t, []analysis.StatementType{analysis.AlterTable, analysis.Insert}, got)
}

func TestStatementTypeOfBigQueryExternalDrops(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want analysis.StatementType
	}{
		{"DROP EXTERNAL TABLE ds.ext;", analysis.DropTable},
		{"DROP TABLE FUNCTION ds.tf;", analysis.DropFunction},
	} {
		file, err := parser.Parse(tc.sql)
		require.NoError(t, err, tc.sql)
		require.Len(t, file.Stmts, 1)
		require.Equal(t, tc.want, StatementTypeOf(file.Stmts[0]), tc.sql)
	}
}

func TestStatementTypeOfBigQuerySnapshots(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want analysis.StatementType
	}{
		{"CREATE SNAPSHOT TABLE ds.s CLONE ds.t;", analysis.CreateTable},
		{"CREATE SNAPSHOT SCHEMA ds2 CLONE ds;", analysis.CreateSchema},
	} {
		file, err := parser.Parse(tc.sql)
		require.NoError(t, err, tc.sql)
		require.Len(t, file.Stmts, 1)
		require.Equal(t, tc.want, StatementTypeOf(file.Stmts[0]), tc.sql)
	}
}

func TestStatementTypeOfSpannerCall(t *testing.T) {
	got := statementTypesOf(t, "CALL cancel_query('12345');")
	require.Equal(t, []analysis.StatementType{analysis.Execute}, got)
}

// An unparseable statement yields no node, and StatementTypeOf reports
// Unspecified for it rather than guessing, so a rule selecting DML skips it.
func TestStatementTypeOfNil(t *testing.T) {
	require.Equal(t, analysis.StatementTypeUnspecified, StatementTypeOf(nil))
}

func TestEngineStatementTypes(t *testing.T) {
	parsed, err := Engine.Parse("CREATE TABLE t (a INT64); SELECT 1;")
	require.NoError(t, err)
	var got [][]analysis.StatementType
	for _, statement := range parsed {
		got = append(got, Engine.StatementTypes(statement))
	}
	require.Equal(t, [][]analysis.StatementType{{analysis.CreateTable}, {analysis.StatementTypeUnspecified}}, got)
	require.Equal(t, []analysis.StatementType{analysis.StatementTypeUnspecified}, Engine.StatementTypes(analysis.ParsedStatement{}))
}
