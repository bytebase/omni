package parser

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

func TestParseInsertParenthesizedSelectRest(t *testing.T) {
	tests := []string{
		`INSERT INTO dst (SELECT x FROM src)`,
		`INSERT INTO dst ((SELECT x FROM src))`,
		`INSERT INTO dst (VALUES (1), (2))`,
		`EXPLAIN (COSTS OFF) INSERT INTO dst (SELECT * FROM src)`,
	}

	for _, sql := range tests {
		t.Run(sql, func(t *testing.T) {
			if _, err := Parse(sql); err != nil {
				t.Fatalf("parse failed: %v", err)
			}
		})
	}
}

func TestParseInsertParenthesizedSelectDoesNotBecomeColumnList(t *testing.T) {
	stmts, err := Parse(`INSERT INTO dst (SELECT x FROM src)`)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	insert := stmts.Items[0].(*nodes.RawStmt).Stmt.(*nodes.InsertStmt)
	if insert.Cols != nil && len(insert.Cols.Items) > 0 {
		t.Fatalf("expected no column list, got %d columns", len(insert.Cols.Items))
	}
	if _, ok := insert.SelectStmt.(*nodes.SelectStmt); !ok {
		t.Fatalf("expected SelectStmt rest, got %T", insert.SelectStmt)
	}
}

// TestInsertParenthesizedSourceTakesSelectClauses holds the tree of a
// parenthesized INSERT source followed by the clauses of select_no_parens
// (gram.y:12843): the select_with_parens is its select_clause, and the
// clauses after the ')' belong to the same SelectStmt, which spans them.
// pg/parser's compat.tsv (suite:insert-paren-source) pins the verdicts on
// PostgreSQL; Redshift's docs judge samples a query as SELECT 1 and cannot.
func TestInsertParenthesizedSourceTakesSelectClauses(t *testing.T) {
	tests := []struct {
		sql   string
		cols  int
		span  string
		check func(*nodes.SelectStmt) bool
	}{
		{sql: `INSERT INTO t (SELECT 1) LIMIT 1`, span: `(SELECT 1) LIMIT 1`, check: func(s *nodes.SelectStmt) bool { return s.LimitCount != nil }},
		{sql: `INSERT INTO t (SELECT 1) OFFSET 1`, span: `(SELECT 1) OFFSET 1`, check: func(s *nodes.SelectStmt) bool { return s.LimitOffset != nil }},
		{sql: `INSERT INTO t (SELECT 1) ORDER BY 1`, span: `(SELECT 1) ORDER BY 1`, check: func(s *nodes.SelectStmt) bool { return s.SortClause != nil }},
		{sql: `INSERT INTO t (SELECT 1) FOR UPDATE`, span: `(SELECT 1) FOR UPDATE`, check: func(s *nodes.SelectStmt) bool { return s.LockingClause != nil }},
		{sql: `INSERT INTO t (SELECT 1) UNION SELECT 2 RETURNING *`, span: `(SELECT 1) UNION SELECT 2`, check: func(s *nodes.SelectStmt) bool { return s.Op == nodes.SETOP_UNION }},
		{sql: `INSERT INTO t ((SELECT 1)) LIMIT 1`, span: `((SELECT 1)) LIMIT 1`, check: func(s *nodes.SelectStmt) bool { return s.LimitCount != nil }},
		{sql: `INSERT INTO t (VALUES (1)) LIMIT 1`, span: `(VALUES (1)) LIMIT 1`, check: func(s *nodes.SelectStmt) bool { return s.ValuesLists != nil && s.LimitCount != nil }},
		{sql: `INSERT INTO t (id) (SELECT 1) EXCEPT (SELECT 2)`, cols: 1, span: `(SELECT 1) EXCEPT (SELECT 2)`, check: func(s *nodes.SelectStmt) bool { return s.Op == nodes.SETOP_EXCEPT }},
		{sql: `INSERT INTO t (id) OVERRIDING USER VALUE (SELECT 1) LIMIT 1 ON CONFLICT DO NOTHING`, cols: 1, span: `(SELECT 1) LIMIT 1`, check: func(s *nodes.SelectStmt) bool { return s.LimitCount != nil }},
		{sql: `INSERT INTO t (SELECT 1)`, span: `(SELECT 1)`, check: func(s *nodes.SelectStmt) bool { return s.LimitCount == nil && s.Op == nodes.SETOP_NONE }},
	}
	for _, tt := range tests {
		t.Run(tt.sql, func(t *testing.T) {
			stmts, err := Parse(tt.sql)
			if err != nil {
				t.Fatalf("parse failed: %v", err)
			}
			insert := stmts.Items[0].(*nodes.RawStmt).Stmt.(*nodes.InsertStmt)
			gotCols := 0
			if insert.Cols != nil {
				gotCols = len(insert.Cols.Items)
			}
			if gotCols != tt.cols {
				t.Fatalf("got %d columns, want %d", gotCols, tt.cols)
			}
			sel, ok := insert.SelectStmt.(*nodes.SelectStmt)
			if !ok {
				t.Fatalf("SelectStmt is %T", insert.SelectStmt)
			}
			if !tt.check(sel) {
				t.Fatalf("the clauses after the parenthesized source are not on its SelectStmt: %+v", sel)
			}
			if got := tt.sql[sel.Loc.Start:sel.Loc.End]; got != tt.span {
				t.Fatalf("SelectStmt spans %q, want %q", got, tt.span)
			}
		})
	}
}
