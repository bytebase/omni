package parser

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// TestWithLACTEName: the lexer makes a WITH before TIME or ORDINALITY a
// WITH_LA (parser.c base_yylex), and with_clause takes WITH_LA cte_list so
// that a CTE may be so named (gram.y:13010). Every statement a with_clause
// leads takes it, at the start of a statement and inside one.
func TestWithLACTEName(t *testing.T) {
	tests := []struct {
		sql  string
		cte  string
		with func(nodes.Node) *nodes.WithClause
	}{
		{"WITH ordinality AS (SELECT 1) SELECT * FROM ordinality", "ordinality", func(n nodes.Node) *nodes.WithClause { return n.(*nodes.SelectStmt).WithClause }},
		{"WITH time AS (SELECT 1) VALUES (1)", "time", func(n nodes.Node) *nodes.WithClause { return n.(*nodes.SelectStmt).WithClause }},
		{"WITH time AS (SELECT 1) INSERT INTO t SELECT 1", "time", func(n nodes.Node) *nodes.WithClause { return n.(*nodes.InsertStmt).WithClause }},
		{"WITH time AS (SELECT 1) UPDATE t SET a = 1", "time", func(n nodes.Node) *nodes.WithClause { return n.(*nodes.UpdateStmt).WithClause }},
		{"WITH time AS (SELECT 1) DELETE FROM t", "time", func(n nodes.Node) *nodes.WithClause { return n.(*nodes.DeleteStmt).WithClause }},
		{"WITH time AS (SELECT 1) MERGE INTO t USING time ON true WHEN MATCHED THEN DO NOTHING", "time", func(n nodes.Node) *nodes.WithClause { return n.(*nodes.MergeStmt).WithClause }},
		{"EXPLAIN WITH ordinality AS (SELECT 1) SELECT 1", "ordinality", func(n nodes.Node) *nodes.WithClause {
			return n.(*nodes.ExplainStmt).Query.(*nodes.SelectStmt).WithClause
		}},
	}
	for _, tc := range tests {
		list, err := Parse(tc.sql)
		if err != nil {
			t.Errorf("%s: %v", tc.sql, err)
			continue
		}
		wc := tc.with(list.Items[0].(*nodes.RawStmt).Stmt)
		if wc == nil || wc.Recursive || len(wc.Ctes.Items) != 1 {
			t.Errorf("%s: with clause %#v, want one CTE", tc.sql, wc)
			continue
		}
		name := wc.Ctes.Items[0].(*nodes.CommonTableExpr).Ctename
		if name != tc.cte {
			t.Errorf("%s: CTE named %q, want %q", tc.sql, name, tc.cte)
		}
	}
}

// TestAnyWithLeadPredicates checks isAnyWithStart and isWithClauseStart
// against every keyword and WITH_LA: they accept exactly WITH and WITH_LA.
func TestAnyWithLeadPredicates(t *testing.T) {
	for _, kw := range Keywords {
		p := &Parser{cur: Token{Type: kw.Token, Str: kw.Name}}
		want := kw.Token == WITH
		if got := p.isAnyWithStart(); got != want {
			t.Errorf("isAnyWithStart(%q) = %v, want %v", kw.Name, got, want)
		}
		if got := p.isWithClauseStart(); got != want {
			t.Errorf("isWithClauseStart(%q) = %v, want %v", kw.Name, got, want)
		}
	}
	p := &Parser{cur: Token{Type: WITH_LA}}
	if !p.isAnyWithStart() || !p.isWithClauseStart() {
		t.Error("isAnyWithStart and isWithClauseStart must accept WITH_LA")
	}
}
