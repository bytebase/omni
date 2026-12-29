package parser

import (
	"errors"
	"testing"

	"github.com/bytebase/omni/mssql/ast"
)

// TestIndexHintWithoutParentheses holds INDEX = index, the form of the hint
// SQL Server takes beside INDEX ( index [ ,...n ] ).
func TestIndexHintWithoutParentheses(t *testing.T) {
	sql := "SELECT 1 FROM a WITH (INDEX = [i x], NOLOCK) JOIN b WITH (INDEX = 1) ON 1 = 1"
	join := ParseAndCheck(t, sql).Items[0].(*ast.SelectStmt).FromClause.Items[0].(*ast.JoinClause)
	left, right := join.Left.(*ast.TableRef).Hints.Items, join.Right.(*ast.TableRef).Hints.Items
	if len(left) != 2 || len(right) != 1 {
		t.Fatalf("%s: %d and %d hints", sql, len(left), len(right))
	}
	name, number := left[0].(*ast.TableHint), right[0].(*ast.TableHint)
	if name.IndexValues.Items[0].(*ast.String).Str != "i x" || nodeSource(sql, name) != "INDEX = [i x]" {
		t.Errorf("%s: hint %q", sql, nodeSource(sql, name))
	}
	if number.IndexValues.Items[0].(*ast.Integer).Ival != 1 || nodeSource(sql, number) != "INDEX = 1" {
		t.Errorf("%s: hint %q", sql, nodeSource(sql, number))
	}
}

// TestClauseWithoutItsRestRefused holds where a statement that stops inside a
// clause, or leaves out a word of it, is refused.
func TestClauseWithoutItsRestRefused(t *testing.T) {
	const merge = "MERGE a USING b ON 1 = 1 "
	for _, tc := range []struct {
		sql string
		at  int
	}{
		{"SELECT 1 FROM a WITH (INDEX)", 27},
		{"SELECT 1 FROM a WITH (INDEX = (i))", 30},
		{"SELECT 1 FROM a GROUP", 21},
		{"SELECT 1 FROM a ORDER", 21},
		{"SELECT 1 WHERE a IN", 19},
		{"SELECT 1 WHERE a IS b", 20},
		{"UPDATE a SET a = 1, b", 21},
		{"UPDATE a SET a = 1,", 19},
		{"DELETE a WHERE", 14},
		{"DELETE TOP 1 FROM a", 11},
		{"SELECT TOP @n a FROM a", 11},
		{"SELECT 1 FROM a WITH (FORCESEEK (i))", 34},
		{merge + "WHEN DELETE;", 30},
		{merge + "WHEN MATCHED DELETE;", 38},
		{merge + "WHEN MATCHED AND THEN DELETE;", 42},
		{merge + "WHEN MATCHED THEN;", 42},
		{merge + "WHEN MATCHED THEN INSERT DEFAULT VALUES;", 43},
		{merge + "WHEN MATCHED THEN UPDATE a = 1;", 50},
		{merge + "WHEN NOT MATCHED BY a THEN DELETE;", 45},
		{merge + "WHEN NOT MATCHED THEN DELETE;", 47},
		{merge + "WHEN NOT MATCHED THEN INSERT (a);", 57},
		{merge + "WHEN NOT MATCHED THEN INSERT DEFAULT;", 61},
		{merge + "WHEN NOT MATCHED BY SOURCE THEN INSERT VALUES (1);", 57},
		{merge + "WHEN MATCHED AND 1 = 1 THEN DELETE WHEN MATCHED THEN DELETE;", 78},
	} {
		_, err := Parse(tc.sql)
		var perr *ParseError
		if !errors.As(err, &perr) {
			t.Errorf("Parse(%q) = %v, want a ParseError", tc.sql, err)
		} else if perr.Position != tc.at {
			t.Errorf("Parse(%q): refused at %d, want %d (%v)", tc.sql, perr.Position, tc.at, err)
		}
	}
}
