package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oracle/ast"
)

func TestStatementTypeOf(t *testing.T) {
	tests := []struct {
		statement string
		want      analysis.StatementType
	}{
		{statement: "CREATE TABLE t (a NUMBER)", want: analysis.CreateTable},
		{statement: "CREATE INDEX i ON t (a)", want: analysis.CreateIndex},
		{statement: "CREATE VIEW v AS SELECT 1 FROM DUAL", want: analysis.CreateView},
		{statement: "CREATE SEQUENCE s START WITH 1", want: analysis.CreateSequence},
		{statement: "CREATE OR REPLACE TYPE ty AS OBJECT (a NUMBER)", want: analysis.CreateType},
		{statement: "CREATE DATABASE db", want: analysis.CreateDatabase},
		{statement: "ALTER DATABASE OPEN", want: analysis.AlterDatabase},
		{statement: "DROP DATABASE", want: analysis.DropDatabase},
		{statement: "DROP TABLE t", want: analysis.DropTable},
		{statement: "DROP MATERIALIZED VIEW mv", want: analysis.DropView},
		{statement: "DROP TYPE BODY ty", want: analysis.DropType},
		{statement: "DROP SYNONYM s", want: analysis.StatementTypeUnspecified},
		{statement: "ALTER TABLE t ADD (b NUMBER)", want: analysis.AlterTable},
		{statement: "TRUNCATE TABLE t", want: analysis.Truncate},
		{statement: "RENAME t TO u", want: analysis.Rename},
		{statement: "COMMENT ON TABLE t IS 'x'", want: analysis.Comment},
		{statement: "INSERT INTO t VALUES (1)", want: analysis.Insert},
		{statement: "UPDATE t SET a = 1", want: analysis.Update},
		{statement: "DELETE FROM t", want: analysis.Delete},
		{statement: "CALL p()", want: analysis.Execute},
		{statement: "BEGIN NULL; END;", want: analysis.Execute},
		{statement: "SELECT 1 FROM DUAL", want: analysis.StatementTypeUnspecified},
		{statement: "COMMIT", want: analysis.StatementTypeUnspecified},
	}
	for _, test := range tests {
		t.Run(test.statement, func(t *testing.T) {
			list, err := Parse(test.statement)
			require.NoError(t, err)
			require.Len(t, list.Items, 1)
			raw, ok := list.Items[0].(*ast.RawStmt)
			require.True(t, ok)
			require.Equal(t, test.want, statementTypeOf(raw.Stmt))
		})
	}
}

func TestEngineStatementTypes(t *testing.T) {
	parsed, err := Engine.Parse("CREATE TABLE t (a NUMBER);\nSELECT 1 FROM dual;")
	require.NoError(t, err)
	var got [][]analysis.StatementType
	for _, statement := range parsed {
		got = append(got, Engine.StatementTypes(statement))
	}
	require.Equal(t, [][]analysis.StatementType{{analysis.CreateTable}, {analysis.StatementTypeUnspecified}}, got)
	require.Equal(t, []analysis.StatementType{analysis.StatementTypeUnspecified}, Engine.StatementTypes(analysis.ParsedStatement{}))
}
