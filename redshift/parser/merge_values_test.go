package parser

import (
	"fmt"
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// TestMergeInsertValuesAreExpressions holds the tree of MERGE's INSERT
// VALUES: each value is a full expression (Redshift's r_MERGE writes
// VALUES ( { expr } [, ...] ); gram.y:12737 merge_values_clause takes
// expr_list), so an operator, a cast or IS after a constant belongs to the
// value. pg/parser's compat.tsv (suite:merge-values) pins the verdicts on
// PostgreSQL; Redshift's docs judge samples an expression as 1 and cannot.
func TestMergeInsertValuesAreExpressions(t *testing.T) {
	const prefix = `MERGE INTO t USING s ON t.id = s.id WHEN NOT MATCHED THEN INSERT `
	tests := []struct {
		rest  string
		cols  int
		texts []string
		kinds []string
	}{
		{rest: `VALUES (1 + 2)`, texts: []string{`1 + 2`}, kinds: []string{"*ast.A_Expr"}},
		{rest: `VALUES ('inserted ' || s.id, '1'::int, 3 IS NULL)`, texts: []string{`'inserted ' || s.id`, `'1'::int`, `3 IS NULL`}, kinds: []string{"*ast.A_Expr", "*ast.TypeCast", "*ast.NullTest"}},
		{rest: `(id, a) VALUES (1.5 * 2, 'a' COLLATE "C")`, cols: 2, texts: []string{`1.5 * 2`, `'a' COLLATE "C"`}, kinds: []string{"*ast.A_Expr", "*ast.CollateClause"}},
	}
	for _, tt := range tests {
		sql := prefix + tt.rest
		t.Run(tt.rest, func(t *testing.T) {
			stmts, err := Parse(sql)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			merge := stmts.Items[0].(*nodes.RawStmt).Stmt.(*nodes.MergeStmt)
			when := merge.MergeWhenClauses.Items[0].(*nodes.MergeWhenClause)
			gotCols := 0
			if when.TargetList != nil {
				gotCols = len(when.TargetList.Items)
			}
			if gotCols != tt.cols {
				t.Fatalf("got %d columns, want %d", gotCols, tt.cols)
			}
			if when.Values == nil || len(when.Values.Items) != len(tt.texts) {
				t.Fatalf("got values %+v, want %d", when.Values, len(tt.texts))
			}
			for i, v := range when.Values.Items {
				if got := fmt.Sprintf("%T", v); got != tt.kinds[i] {
					t.Errorf("value %d is %s, want %s", i, got, tt.kinds[i])
				}
				loc := nodes.NodeLoc(v)
				if got := sql[loc.Start:loc.End]; got != tt.texts[i] {
					t.Errorf("value %d spans %q, want %q", i, got, tt.texts[i])
				}
			}
		})
	}
}
