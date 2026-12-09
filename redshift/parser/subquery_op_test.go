package parser

import (
	"testing"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// TestSubqueryOpMathOps: subquery_Op takes every MathOp (gram.y:16671
// subquery_Op: all_Op), so an arithmetic operator before ANY, SOME or ALL
// builds the same nodes a comparison does: an A_Expr AEXPR_OP_ANY or
// AEXPR_OP_ALL over an array, or a SubLink over a sub-SELECT.
func TestSubqueryOpMathOps(t *testing.T) {
	for _, op := range []string{"+", "-", "*", "/", "%", "^", "<", ">", "=", "<=", ">=", "<>"} {
		e, ok := firstTarget(t, "SELECT 33 "+op+" ANY ('{1,2,3}')").(*nodes.A_Expr)
		if !ok || e.Kind != nodes.AEXPR_OP_ANY || e.Name.Items[0].(*nodes.String).Str != op {
			t.Errorf("33 %s ANY (...): got %#v, want an AEXPR_OP_ANY %s", op, firstTarget(t, "SELECT 33 "+op+" ANY ('{1,2,3}')"), op)
		}
		s, ok := firstTarget(t, "SELECT 33 "+op+" ALL (SELECT 1)").(*nodes.SubLink)
		if !ok || s.SubLinkType != int(nodes.ALL_SUBLINK) || s.OperName.Items[0].(*nodes.String).Str != op {
			t.Errorf("33 %s ALL (SELECT 1): got %#v, want an ALL_SUBLINK %s", op, s, op)
		}
	}
	// The operator binds its left operand as it binds any: * before +.
	e := firstTarget(t, "SELECT 1 + 2 * SOME (ARRAY[1])").(*nodes.A_Expr)
	if e.Kind != nodes.AEXPR_OP || e.Rexpr.(*nodes.A_Expr).Kind != nodes.AEXPR_OP_ANY {
		t.Errorf("1 + 2 * SOME (...): got %#v, want 1 + (2 * SOME (...))", e)
	}
}

// TestSubqueryOpParenthesizedSubSelect: select_with_parens takes as many
// parentheses as there are, so a parenthesized sub-SELECT after ANY is the
// sub-SELECT form: PostgreSQL compares 1 with an int[] in
// 1 = ANY ((SELECT ARRAY[1])) and fails. An expression that only starts with
// a sub-SELECT is the array form.
func TestSubqueryOpParenthesizedSubSelect(t *testing.T) {
	for _, sql := range []string{
		"SELECT 1 = ANY ((SELECT ARRAY[1]))",
		"SELECT 1 * ANY (((SELECT 1)))",
		"SELECT 1 = ANY ((SELECT 1) UNION SELECT 2)",
		"SELECT 1 = ANY ((SELECT 1) ORDER BY 1)",
	} {
		if s, ok := firstTarget(t, sql).(*nodes.SubLink); !ok || s.SubLinkType != int(nodes.ANY_SUBLINK) {
			t.Errorf("%s: got %T, want an ANY_SUBLINK", sql, firstTarget(t, sql))
		}
	}
	for _, sql := range []string{
		"SELECT 1 = ANY ((SELECT ARRAY[1])::int[])",
		"SELECT 1 = ANY ((SELECT ARRAY[1]) || ARRAY[2])",
	} {
		if e, ok := firstTarget(t, sql).(*nodes.A_Expr); !ok || e.Kind != nodes.AEXPR_OP_ANY {
			t.Errorf("%s: got %T, want an AEXPR_OP_ANY", sql, firstTarget(t, sql))
		}
	}
}

// TestIsSubTypeStartMatchesSlice checks isSubTypeStart against every
// keyword: it accepts exactly subTypeLeadTokens.
func TestIsSubTypeStartMatchesSlice(t *testing.T) {
	for _, kw := range Keywords {
		p := &Parser{cur: Token{Type: kw.Token, Str: kw.Name}}
		if got, want := p.isSubTypeStart(), subTypeLeadSet[kw.Token]; got != want {
			t.Errorf("isSubTypeStart(%q) = %v, want %v", kw.Name, got, want)
		}
	}
	for _, tok := range subTypeLeadTokens {
		p := &Parser{cur: Token{Type: tok}}
		if !p.isSubTypeStart() {
			t.Errorf("isSubTypeStart must accept token %d", tok)
		}
	}
}
