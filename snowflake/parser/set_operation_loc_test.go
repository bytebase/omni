package parser

import (
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// TestSetOperationLoc holds a set operation's range to its operands' parentheses.
func TestSetOperationLoc(t *testing.T) {
	for sql, want := range map[string]string{
		"SELECT 1 UNION SELECT 2 -- c":                   "SELECT 1 UNION SELECT 2",
		"SELECT 1 UNION (SELECT 2 ) -- c":                "SELECT 1 UNION (SELECT 2 )",
		"( SELECT 1) UNION (SELECT 2)":                   "( SELECT 1) UNION (SELECT 2)",
		"((SELECT 1) UNION ((SELECT 2)))":                "(SELECT 1) UNION ((SELECT 2))",
		"(SELECT 1) UNION SELECT 2 UNION (SELECT 3)":     "(SELECT 1) UNION SELECT 2 UNION (SELECT 3)",
		"WITH c AS (SELECT 1) SELECT 1 UNION (SELECT 2)": "WITH c AS (SELECT 1) SELECT 1 UNION (SELECT 2)",
	} {
		op, ok := mustParseOne(t, sql).(*ast.SetOperationStmt)
		if !ok {
			t.Errorf("%s: no *ast.SetOperationStmt", sql)
			continue
		}
		if got := sql[op.Loc.Start:op.Loc.End]; got != want {
			t.Errorf("%s: range holds %q, want %q", sql, got, want)
		}
	}
}
