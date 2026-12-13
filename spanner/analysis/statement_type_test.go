package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/spanner/parser"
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
		// DDL - create.
		{"CREATE VIEW v AS SELECT 1;", analysis.CreateView},
		{"CREATE SCHEMA ds;", analysis.CreateSchema},
		{"CREATE SEARCH INDEX idx ON users(name);", analysis.CreateIndex},
		// DDL - alter.
		{"ALTER TABLE `users` ADD COLUMN status STRING;", analysis.AlterTable},
		{"ALTER TABLE users SET OPTIONS(description='x');", analysis.AlterTable},
		{"ALTER VIEW v SET OPTIONS(description='x');", analysis.AlterView},
		// DDL - drop.
		{"DROP TABLE users;", analysis.DropTable},
		{"DROP VIEW v;", analysis.DropView},
		{"DROP SCHEMA ds;", analysis.DropSchema},
		{"DROP FUNCTION f;", analysis.DropFunction},
		// Procedure calls and dynamic SQL.
		{"CALL ds.proc(1, 'a');", analysis.Execute},
		{"CALL `proj.ds.proc`();", analysis.Execute},
		{"CALL BQ.REFRESH_MATERIALIZED_VIEW('proj.ds.mv');", analysis.Execute},
		{"EXECUTE IMMEDIATE 'DROP TABLE ds.t';", analysis.Execute},
		{"EXECUTE IMMEDIATE \"SELECT @a\" INTO x USING 1 AS a;", analysis.Execute},
		{"EXECUTE IMMEDIATE CONCAT('DROP ', 'TABLE t');", analysis.Execute},
		// No enum value; see the deferral on StatementTypeOf.
		{"ALTER SCHEMA ds SET OPTIONS(description='x');", analysis.StatementTypeUnspecified},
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

func TestStatementTypeOfMultiStatement(t *testing.T) {
	got := statementTypesOf(t, "ALTER TABLE users ADD COLUMN status STRING;\nINSERT INTO users (id) VALUES (1);")
	require.Equal(t, []analysis.StatementType{analysis.AlterTable, analysis.Insert}, got)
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
	parsed, err := Engine.Parse("CREATE TABLE t (a INT64) PRIMARY KEY (a); SELECT 1;")
	require.NoError(t, err)
	var got [][]analysis.StatementType
	for _, statement := range parsed {
		got = append(got, Engine.StatementTypes(statement))
	}
	require.Equal(t, [][]analysis.StatementType{{analysis.CreateTable}, {analysis.StatementTypeUnspecified}}, got)
	require.Equal(t, []analysis.StatementType{analysis.StatementTypeUnspecified}, Engine.StatementTypes(analysis.ParsedStatement{}))
}
