package analysis

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mssql/parser"

	"github.com/stretchr/testify/require"
)

// TestStatementTypeOfExecute holds a procedure called by name without EXEC as
// a batch's first statement to the type of EXEC: it is the same statement,
// with ExecStmt.Implied saying the call has no EXEC in the text.
func TestStatementTypeOfExecute(t *testing.T) {
	for _, sql := range []string{
		"EXEC my_proc 1",
		"EXECUTE my_proc",
		"my_proc 1",
		"my_proc",
		"dbo.my_proc @p = 1",
	} {
		list, err := parser.Parse(sql)
		if err != nil {
			t.Fatalf("Parse(%q): %v", sql, err)
		}
		if len(list.Items) != 1 {
			t.Fatalf("Parse(%q): %d statements, want 1", sql, len(list.Items))
		}
		if got := statementTypeOf(list.Items[0]); got != analysis.Execute {
			t.Errorf("StatementTypeOf(%q) = %v, want Execute", sql, got)
		}
	}
}

func TestEngineStatementTypes(t *testing.T) {
	parsed, err := Engine.Parse("CREATE TABLE t (a INT); SELECT 1")
	require.NoError(t, err)
	var got [][]analysis.StatementType
	for _, statement := range parsed {
		got = append(got, Engine.StatementTypes(statement))
	}
	require.Equal(t, [][]analysis.StatementType{{analysis.CreateTable}, {analysis.StatementTypeUnspecified}}, got)
	require.Equal(t, []analysis.StatementType{analysis.StatementTypeUnspecified}, Engine.StatementTypes(analysis.ParsedStatement{}))
}
