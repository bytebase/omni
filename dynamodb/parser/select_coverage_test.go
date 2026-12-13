package parser

import (
	"testing"

	"github.com/bytebase/omni/dynamodb/ast"
	"github.com/bytebase/omni/enginetest/astdump"
)

// select_coverage_test.go is a TEST-ONLY negative/coverage backfill for the
// SELECT query forms in select.go / from.go / expr.go (parseBagOp). It pins
// implemented-but-previously-untested syntax: the SELECT ALL quantifier, the
// RIGHT/FULL/FULL OUTER/bare-OUTER/bare-JOIN join types, GROUP PARTIAL BY,
// GROUP AS, group-key AS, the set-op modifiers (UNION DISTINCT/ALL, EXCEPT
// ALL, INTERSECT DISTINCT, OUTER UNION/EXCEPT/INTERSECT), bare projection
// aliases, and HAVING — plus malformed variants the grammar rejects.
//
// Oracle (every expected accept/reject below is derived from it, not from the
// author's judgment):
//   - truth2: the EXECUTABLE generated ANTLR PartiQL parser at
//     github.com/bytebase/parser/partiql. "accept" == 0 lexer+parser syntax
//     errors on Script(); "reject" == >0. Verdicts and the exact accepted
//     AST shapes were taken from a throwaway differential probe that ran both
//     the ANTLR parser and omni Parse() over each input.
//   - truth1: the PartiQL spec / AWS DynamoDB PartiQL reference, cross-checked
//     against PartiQLParser.g4 (cited inline by rule name + line).
//
// Accept cases assert the full AST via astdump.String (golden copied
// verbatim from the probe). Reject cases assert only that ParseStatement
// errors (the oracle decides accept/reject; the message is implementation-
// defined). ParseStatement asserts EOF, so a dangling/unconsumed token fails.

// TestSelectCoverage_SetQuantifier covers setQuantifierStrategy
// (PartiQLParser.g4:229-232 `DISTINCT | ALL`) on the SELECT clause, including
// the previously-untested `SELECT ALL` form for both projection lists and
// `SELECT ALL *`. Oracle: ANTLR accepts ALL and DISTINCT; it rejects stacking
// two quantifiers (the rule allows at most one `setQuantifierStrategy?`).
func TestSelectCoverage_SetQuantifier(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "all_items",
			input: "SELECT ALL x FROM t",
			want:  `{SelectStmt 0-19 :Quantifier QuantifierAll :Targets ({TargetEntry 11-12 :Expr {VarRef 11-12 :Name "x"}}) :From {VarRef 18-19 :Name "t"}}`,
		},
		{
			name:  "all_star",
			input: "SELECT ALL * FROM t",
			want:  `{SelectStmt 0-19 :Quantifier QuantifierAll :Star true :From {VarRef 18-19 :Name "t"}}`,
		},
		{
			// Positive control: DISTINCT, the sibling quantifier.
			name:  "distinct_items",
			input: "SELECT DISTINCT x FROM t",
			want:  `{SelectStmt 0-24 :Quantifier QuantifierDistinct :Targets ({TargetEntry 16-17 :Expr {VarRef 16-17 :Name "x"}}) :From {VarRef 23-24 :Name "t"}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runAcceptGolden(t, tc.input, tc.want)
		})
	}
}

// TestSelectCoverage_SetQuantifierReject covers the rejects for
// setQuantifierStrategy: at most one quantifier may appear. Oracle: ANTLR
// rejects both stacking orders.
func TestSelectCoverage_SetQuantifierReject(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"all_distinct", "SELECT ALL DISTINCT x FROM t"},
		{"distinct_all", "SELECT DISTINCT ALL x FROM t"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runReject(t, tc.input)
		})
	}
}

// TestSelectCoverage_JoinTypes covers the join types in joinType
// (PartiQLParser.g4:419-425) that the existing from_join_test.go suite does
// NOT already pin: RIGHT [OUTER] JOIN, FULL [OUTER] JOIN, bare OUTER JOIN, and
// bare JOIN. Oracle: ANTLR accepts all; omni maps the modifier to the matching
// ast.JoinKind (RIGHT/FULL/OUTER/INNER). A qualified JOIN requires the ON
// joinSpec (PartiQLParser.g4:392,416), which these inputs supply.
func TestSelectCoverage_JoinTypes(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "right_join",
			input: "SELECT * FROM t1 RIGHT JOIN t2 ON a = b",
			want:  `{SelectStmt 0-39 :Star true :From {JoinExpr 14-39 :Kind JoinKindRight :Left {VarRef 14-16 :Name "t1"} :Right {VarRef 28-30 :Name "t2"} :On {BinaryExpr 34-39 :Op BinOpEq :Left {VarRef 34-35 :Name "a"} :Right {VarRef 38-39 :Name "b"}}}}`,
		},
		{
			name:  "right_outer_join",
			input: "SELECT * FROM t1 RIGHT OUTER JOIN t2 ON a = b",
			want:  `{SelectStmt 0-45 :Star true :From {JoinExpr 14-45 :Kind JoinKindRight :Left {VarRef 14-16 :Name "t1"} :Right {VarRef 34-36 :Name "t2"} :On {BinaryExpr 40-45 :Op BinOpEq :Left {VarRef 40-41 :Name "a"} :Right {VarRef 44-45 :Name "b"}}}}`,
		},
		{
			name:  "full_join",
			input: "SELECT * FROM t1 FULL JOIN t2 ON a = b",
			want:  `{SelectStmt 0-38 :Star true :From {JoinExpr 14-38 :Kind JoinKindFull :Left {VarRef 14-16 :Name "t1"} :Right {VarRef 27-29 :Name "t2"} :On {BinaryExpr 33-38 :Op BinOpEq :Left {VarRef 33-34 :Name "a"} :Right {VarRef 37-38 :Name "b"}}}}`,
		},
		{
			name:  "full_outer_join",
			input: "SELECT * FROM t1 FULL OUTER JOIN t2 ON a = b",
			want:  `{SelectStmt 0-44 :Star true :From {JoinExpr 14-44 :Kind JoinKindFull :Left {VarRef 14-16 :Name "t1"} :Right {VarRef 33-35 :Name "t2"} :On {BinaryExpr 39-44 :Op BinOpEq :Left {VarRef 39-40 :Name "a"} :Right {VarRef 43-44 :Name "b"}}}}`,
		},
		{
			// joinType#mod=OUTER (g4:424): a bare OUTER JOIN. PartiQL-specific
			// natural-outer form; rendered with ast.JoinKindOuter.
			name:  "bare_outer_join",
			input: "SELECT * FROM t1 OUTER JOIN t2 ON a = b",
			want:  `{SelectStmt 0-39 :Star true :From {JoinExpr 14-39 :Kind JoinKindOuter :Left {VarRef 14-16 :Name "t1"} :Right {VarRef 28-30 :Name "t2"} :On {BinaryExpr 34-39 :Op BinOpEq :Left {VarRef 34-35 :Name "a"} :Right {VarRef 38-39 :Name "b"}}}}`,
		},
		{
			// tableReference#TableQualifiedJoin with no joinType (g4:392):
			// a bare JOIN defaults to INNER.
			name:  "bare_join",
			input: "SELECT * FROM t1 JOIN t2 ON a = b",
			want:  `{SelectStmt 0-33 :Star true :From {JoinExpr 14-33 :Kind JoinKindInner :Left {VarRef 14-16 :Name "t1"} :Right {VarRef 22-24 :Name "t2"} :On {BinaryExpr 28-33 :Op BinOpEq :Left {VarRef 28-29 :Name "a"} :Right {VarRef 32-33 :Name "b"}}}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runAcceptGolden(t, tc.input, tc.want)
		})
	}
}

// TestSelectCoverage_ModifierCrossJoin pins the tableReference#TableCrossJoin
// form `lhs joinType? CROSS JOIN rhs` (PartiQLParser.g4:390) where a join
// modifier PRECEDES CROSS JOIN, e.g. "FULL CROSS JOIN".
//
// DIVERGENCE (residual omni bug — see new_findings): the ANTLR oracle ACCEPTS
// every one of these (the parse tree shows a `(joinType FULL) CROSS JOIN`
// node with zero errors), but omni Parse() REJECTS them all. omni's
// tryParseJoinType (from.go:438-509) only recognizes a bare `CROSS JOIN`; a
// modifier followed by CROSS is rewound by the dangling-modifier guard, the
// join loop breaks, and the leftover `FULL CROSS JOIN t2` fails at the EOF
// check ("unexpected token after statement"). Per the TEST-ONLY honesty rule
// these cases are skipped (not weakened) so the suite stays green and the
// divergence is reported, not silently encoded as correct-reject.
func TestSelectCoverage_ModifierCrossJoin(t *testing.T) {
	// Oracle verdict for every case below is ACCEPT (ANTLR, 0 errors).
	cases := []struct {
		name  string
		input string
	}{
		{"full_cross", "SELECT a FROM t FULL CROSS JOIN t2"},
		{"right_cross", "SELECT a FROM t RIGHT CROSS JOIN t2"},
		{"left_cross", "SELECT a FROM t LEFT CROSS JOIN t2"},
		{"inner_cross", "SELECT a FROM t INNER CROSS JOIN t2"},
		{"outer_cross", "SELECT a FROM t OUTER CROSS JOIN t2"},
		{"left_outer_cross", "SELECT a FROM t LEFT OUTER CROSS JOIN t2"},
		{"right_outer_cross", "SELECT a FROM t RIGHT OUTER CROSS JOIN t2"},
		{"full_outer_cross", "SELECT a FROM t FULL OUTER CROSS JOIN t2"},
	}
	// A joinType modifier before CROSS JOIN is grammar-legal and yields a cross
	// join (the modifier is discarded — a cross join has no ON), so every input
	// parses to the SAME AST as the bare `CROSS JOIN` form (see
	// TestSelectCoverage_CrossJoinSpec for the bare golden).
	const wantCross = `{SelectStmt :Targets ({TargetEntry :Expr {VarRef :Name "a"}}) :From {JoinExpr :Kind JoinKindCross :Left {VarRef :Name "t"} :Right {VarRef :Name "t2"}}}`
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			stmt, err := NewParser(tc.input).ParseStatement()
			if err != nil {
				t.Fatal(err)
			}
			if got := astdump.Shape(stmt); got != wantCross {
				t.Errorf("got:  %s\nwant: %s", got, wantCross)
			}
		})
	}
}

// TestSelectCoverage_ModifierCrossJoinReject locks the reject branch of the
// `joinType? CROSS JOIN` form: even with a modifier, CROSS must be followed by
// JOIN. Oracle (ANTLR/PartiQLParser.g4:390): `<mod> CROSS` not followed by JOIN
// is a syntax error (the modifier rewinds and the leftover token fails at EOF).
func TestSelectCoverage_ModifierCrossJoinReject(t *testing.T) {
	cases := []struct{ name, input string }{
		{"full_cross_no_join", "SELECT a FROM t FULL CROSS t2"},
		{"left_cross_eof", "SELECT a FROM t LEFT CROSS"},
		{"inner_cross_no_join", "SELECT a FROM t INNER CROSS t2"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runReject(t, tc.input)
		})
	}
}

// TestSelectCoverage_CrossJoinSpec pins the boundary of the CROSS JOIN form:
// tableReference#TableCrossJoin (PartiQLParser.g4:390) has NO joinSpec, so a
// trailing ON is illegal. Oracle: ANTLR accepts bare `CROSS JOIN` and rejects
// `CROSS JOIN ... ON ...`.
func TestSelectCoverage_CrossJoinSpec(t *testing.T) {
	t.Run("cross_join_accept", func(t *testing.T) {
		runAcceptGolden(t, "SELECT a FROM t CROSS JOIN t2",
			`{SelectStmt 0-29 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {JoinExpr 14-29 :Kind JoinKindCross :Left {VarRef 14-15 :Name "t"} :Right {VarRef 27-29 :Name "t2"}}}`)
	})
	t.Run("cross_join_on_reject", func(t *testing.T) {
		runReject(t, "SELECT a FROM t CROSS JOIN t2 ON a=b")
	})
}

// TestSelectCoverage_GroupBy covers the groupClause forms
// (PartiQLParser.g4:262-269): GROUP PARTIAL BY, the GROUP AS alias
// (groupAlias g4:265-266), and a per-key AS (groupKey g4:268-269). Oracle:
// ANTLR accepts all; omni records Partial, GroupAs, and the per-item Alias.
func TestSelectCoverage_GroupBy(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "group_partial_by",
			input: "SELECT a FROM t GROUP PARTIAL BY a",
			want:  `{SelectStmt 0-34 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"} :GroupBy {GroupByClause 16-34 :Partial true :Items ({GroupByItem 33-34 :Expr {VarRef 33-34 :Name "a"}})}}`,
		},
		{
			name:  "group_as",
			input: "SELECT a FROM t GROUP BY a GROUP AS g",
			want:  `{SelectStmt 0-37 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"} :GroupBy {GroupByClause 16-37 :Items ({GroupByItem 25-26 :Expr {VarRef 25-26 :Name "a"}}) :GroupAs "g"}}`,
		},
		{
			name:  "group_key_as",
			input: "SELECT a FROM t GROUP BY a AS k",
			want:  `{SelectStmt 0-31 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"} :GroupBy {GroupByClause 16-31 :Items ({GroupByItem 25-31 :Expr {VarRef 25-26 :Name "a"} :Alias "k"})}}`,
		},
		{
			// All three features at once, plus a multi-key list.
			name:  "group_partial_key_as_multi_group_as",
			input: "SELECT a FROM t GROUP PARTIAL BY a AS k, b GROUP AS g",
			want:  `{SelectStmt 0-53 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"} :GroupBy {GroupByClause 16-53 :Partial true :Items ({GroupByItem 33-39 :Expr {VarRef 33-34 :Name "a"} :Alias "k"} {GroupByItem 41-42 :Expr {VarRef 41-42 :Name "b"}}) :GroupAs "g"}}`,
		},
		{
			// Positive control: a plain multi-key GROUP BY.
			name:  "group_by_multi",
			input: "SELECT a FROM t GROUP BY a, b",
			want:  `{SelectStmt 0-29 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"} :GroupBy {GroupByClause 16-29 :Items ({GroupByItem 25-26 :Expr {VarRef 25-26 :Name "a"}} {GroupByItem 28-29 :Expr {VarRef 28-29 :Name "b"}})}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runAcceptGolden(t, tc.input, tc.want)
		})
	}
}

// TestSelectCoverage_GroupByReject covers malformed groupClause variants.
// Oracle: ANTLR rejects each — GROUP requires PARTIAL? BY (g4:263), GROUP BY
// requires at least one groupKey, GROUP AS requires both AS and the alias
// symbol (groupAlias g4:266), and a per-key AS requires the alias symbol.
func TestSelectCoverage_GroupByReject(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"group_no_by", "SELECT a FROM t GROUP a"},
		{"group_by_no_key", "SELECT a FROM t GROUP BY"},
		{"group_partial_no_by", "SELECT a FROM t GROUP PARTIAL a"},
		{"group_as_no_as_kw", "SELECT a FROM t GROUP BY a GROUP g"},
		{"group_as_no_symbol", "SELECT a FROM t GROUP BY a GROUP AS"},
		{"group_key_as_no_symbol", "SELECT a FROM t GROUP BY a AS"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runReject(t, tc.input)
		})
	}
}

// TestSelectCoverage_SetOps covers exprBagOp (PartiQLParser.g4:449-453) set-op
// modifiers that were previously untested: the (DISTINCT|ALL)? quantifier on
// UNION/EXCEPT/INTERSECT and the OUTER? prefix (OUTER UNION/EXCEPT/INTERSECT).
// Oracle: ANTLR accepts all; omni builds a SetOpStmt carrying Op, Quantifier,
// and Outer. Note the operands render as bare SelectStmt (the SetOpStmt's Left
// /Right are StmtNodes), matching exprToStmt's unwrapping in expr.go.
func TestSelectCoverage_SetOps(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "union_distinct",
			input: "SELECT a FROM t UNION DISTINCT SELECT a FROM s",
			want:  `{SetOpStmt 0-46 :Op SetOpUnion :Quantifier QuantifierDistinct :Left {SelectStmt 0-15 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"}} :Right {SelectStmt 31-46 :Targets ({TargetEntry 38-39 :Expr {VarRef 38-39 :Name "a"}}) :From {VarRef 45-46 :Name "s"}}}`,
		},
		{
			name:  "union_all",
			input: "SELECT a FROM t UNION ALL SELECT a FROM s",
			want:  `{SetOpStmt 0-41 :Op SetOpUnion :Quantifier QuantifierAll :Left {SelectStmt 0-15 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"}} :Right {SelectStmt 26-41 :Targets ({TargetEntry 33-34 :Expr {VarRef 33-34 :Name "a"}}) :From {VarRef 40-41 :Name "s"}}}`,
		},
		{
			name:  "except_all",
			input: "SELECT a FROM t EXCEPT ALL SELECT a FROM s",
			want:  `{SetOpStmt 0-42 :Op SetOpExcept :Quantifier QuantifierAll :Left {SelectStmt 0-15 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"}} :Right {SelectStmt 27-42 :Targets ({TargetEntry 34-35 :Expr {VarRef 34-35 :Name "a"}}) :From {VarRef 41-42 :Name "s"}}}`,
		},
		{
			name:  "intersect_distinct",
			input: "SELECT a FROM t INTERSECT DISTINCT SELECT a FROM s",
			want:  `{SetOpStmt 0-50 :Op SetOpIntersect :Quantifier QuantifierDistinct :Left {SelectStmt 0-15 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"}} :Right {SelectStmt 35-50 :Targets ({TargetEntry 42-43 :Expr {VarRef 42-43 :Name "a"}}) :From {VarRef 49-50 :Name "s"}}}`,
		},
		{
			name:  "outer_union",
			input: "SELECT a FROM t OUTER UNION SELECT a FROM s",
			want:  `{SetOpStmt 0-43 :Op SetOpUnion :Outer true :Left {SelectStmt 0-15 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"}} :Right {SelectStmt 28-43 :Targets ({TargetEntry 35-36 :Expr {VarRef 35-36 :Name "a"}}) :From {VarRef 42-43 :Name "s"}}}`,
		},
		{
			name:  "outer_except",
			input: "SELECT a FROM t OUTER EXCEPT SELECT a FROM s",
			want:  `{SetOpStmt 0-44 :Op SetOpExcept :Outer true :Left {SelectStmt 0-15 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"}} :Right {SelectStmt 29-44 :Targets ({TargetEntry 36-37 :Expr {VarRef 36-37 :Name "a"}}) :From {VarRef 43-44 :Name "s"}}}`,
		},
		{
			name:  "outer_intersect",
			input: "SELECT a FROM t OUTER INTERSECT SELECT a FROM s",
			want:  `{SetOpStmt 0-47 :Op SetOpIntersect :Outer true :Left {SelectStmt 0-15 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"}} :Right {SelectStmt 32-47 :Targets ({TargetEntry 39-40 :Expr {VarRef 39-40 :Name "a"}}) :From {VarRef 46-47 :Name "s"}}}`,
		},
		{
			// Positive control: a plain UNION (no quantifier, no OUTER).
			name:  "union_plain",
			input: "SELECT a FROM t UNION SELECT a FROM s",
			want:  `{SetOpStmt 0-37 :Op SetOpUnion :Left {SelectStmt 0-15 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"}} :Right {SelectStmt 22-37 :Targets ({TargetEntry 29-30 :Expr {VarRef 29-30 :Name "a"}}) :From {VarRef 36-37 :Name "s"}}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runAcceptGolden(t, tc.input, tc.want)
		})
	}
}

// TestSelectCoverage_SetOpReject covers malformed set-op modifiers. Oracle:
// ANTLR rejects stacking DISTINCT and ALL in either order — exprBagOp allows
// at most one `(DISTINCT|ALL)?` (g4:450-452) — and rejects a bare OUTER prefix
// that is not followed by a set-op keyword.
func TestSelectCoverage_SetOpReject(t *testing.T) {
	cases := []struct {
		name  string
		input string
	}{
		{"union_distinct_all", "SELECT a FROM t UNION DISTINCT ALL SELECT a FROM s"},
		{"union_all_distinct", "SELECT a FROM t UNION ALL DISTINCT SELECT a FROM s"},
		// OUTER with no following UNION/EXCEPT/INTERSECT is not a set-op; the
		// trailing SELECT cannot attach, so the statement fails at EOF.
		{"outer_no_setop", "SELECT a FROM t OUTER SELECT a FROM s"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runReject(t, tc.input)
		})
	}
}

// TestSelectCoverage_ProjectionAlias covers projectionItem aliasing
// (PartiQLParser.g4:226-227 `expr (AS? symbolPrimitive)?`): both the explicit
// `AS b` and the bare `a b` form must produce the same aliased TargetEntry.
// Oracle: ANTLR accepts both; omni records Alias either way.
func TestSelectCoverage_ProjectionAlias(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "bare_alias",
			input: "SELECT a b FROM t",
			want:  `{SelectStmt 0-17 :Targets ({TargetEntry 7-10 :Expr {VarRef 7-8 :Name "a"} :Alias "b"}) :From {VarRef 16-17 :Name "t"}}`,
		},
		{
			name:  "as_alias",
			input: "SELECT a AS b FROM t",
			want:  `{SelectStmt 0-20 :Targets ({TargetEntry 7-13 :Expr {VarRef 7-8 :Name "a"} :Alias "b"}) :From {VarRef 19-20 :Name "t"}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runAcceptGolden(t, tc.input, tc.want)
		})
	}
}

// TestSelectCoverage_Having covers havingClause (PartiQLParser.g4:294-295
// `HAVING arg=exprSelect`), both with a preceding GROUP BY and standalone
// (the grammar makes groupClause and havingClause independently optional in
// exprSelect, g4:461-462). Oracle: ANTLR accepts both; omni stores Having.
func TestSelectCoverage_Having(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "group_by_having",
			input: "SELECT a FROM t GROUP BY a HAVING a > 1",
			want:  `{SelectStmt 0-39 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"} :GroupBy {GroupByClause 16-26 :Items ({GroupByItem 25-26 :Expr {VarRef 25-26 :Name "a"}})} :Having {BinaryExpr 34-39 :Op BinOpGt :Left {VarRef 34-35 :Name "a"} :Right {NumberLit 38-39 :Val "1"}}}`,
		},
		{
			name:  "having_no_group",
			input: "SELECT a FROM t HAVING a > 1",
			want:  `{SelectStmt 0-28 :Targets ({TargetEntry 7-8 :Expr {VarRef 7-8 :Name "a"}}) :From {VarRef 14-15 :Name "t"} :Having {BinaryExpr 23-28 :Op BinOpGt :Left {VarRef 23-24 :Name "a"} :Right {NumberLit 27-28 :Val "1"}}}`,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			runAcceptGolden(t, tc.input, tc.want)
		})
	}
}

// TestSelectCoverage_HavingReject covers a HAVING with no argument expression.
// Oracle: ANTLR rejects (havingClause requires arg=exprSelect, g4:295).
func TestSelectCoverage_HavingReject(t *testing.T) {
	runReject(t, "SELECT a FROM t HAVING")
}

// runAcceptGolden parses input via ParseStatement (which asserts EOF) and
// requires it to succeed with astdump.String(stmt) == want.
func runAcceptGolden(t *testing.T, input, want string) {
	t.Helper()
	p := NewParser(input)
	stmt, err := p.ParseStatement()
	if err != nil {
		t.Fatalf("expected accept, got error: %v\ninput: %s", err, input)
	}
	got := astdump.String(stmt)
	if got != want {
		t.Errorf("AST mismatch\ninput: %s\ngot:  %s\nwant: %s", input, got, want)
	}
}

// runReject parses input via ParseStatement and requires it to error (the
// oracle decides accept/reject; the exact message is implementation-defined).
func runReject(t *testing.T, input string) {
	t.Helper()
	p := NewParser(input)
	stmt, err := p.ParseStatement()
	if err == nil {
		t.Fatalf("expected rejection, but parsed OK: %s\ninput: %s", astdump.String(stmt), input)
	}
}

// TestParser_SelectExclude covers a SELECT's EXCLUDE clause
// (PartiQLParser.g4:340-355, 536), each path a variable and one or more
// steps, as the reference parser's visitor reads them (visitExcludeClause ..
// visitExcludeExprTupleWildcard).
func TestParser_SelectExclude(t *testing.T) {
	const input = "SELECT * EXCLUDE t.a, t[*].b, t.*, t[1], t['x'] FROM t"
	stmt, err := NewParser(input).ParseStatement()
	if err != nil {
		t.Fatal(err)
	}
	want := `{SelectStmt 0-54 :Star true :Exclude ({ExcludePath 17-20 :Root {VarRef 17-18 :Name "t"} :Steps ({DotStep 18-20 :Field "a"})} {ExcludePath 22-28 :Root {VarRef 22-23 :Name "t"} :Steps ({WildcardStep 23-26} {DotStep 26-28 :Field "b"})} {ExcludePath 30-33 :Root {VarRef 30-31 :Name "t"} :Steps ({AllFieldsStep 31-33})} {ExcludePath 35-39 :Root {VarRef 35-36 :Name "t"} :Steps ({IndexStep 36-39 :Index {NumberLit 37-38 :Val "1"}})} {ExcludePath 41-47 :Root {VarRef 41-42 :Name "t"} :Steps ({IndexStep 42-47 :Index {StringLit 43-46 :Val "x"}})}) :From {VarRef 53-54 :Name "t"}}`
	if got := astdump.String(stmt); got != want {
		t.Errorf("got:  %s\nwant: %s", got, want)
	}
	sel := stmt.(*ast.SelectStmt)
	if loc := sel.Exclude[1].Loc; loc != (ast.Loc{Start: 22, End: 28}) {
		t.Errorf("Exclude[1].Loc = %+v, want 22..28", loc)
	}
	for _, ok := range []string{
		"SELECT VALUE a EXCLUDE a.b FROM t",
		"SELECT a, b EXCLUDE a.c FROM t",
		"PIVOT v AT k EXCLUDE v.a FROM t",
	} {
		if _, err := Parse(ok); err != nil {
			t.Errorf("Parse(%q): %v", ok, err)
		}
	}
	for _, bad := range []string{
		"SELECT * EXCLUDE t FROM t",              // a step is required
		"SELECT * EXCLUDE t[a] FROM t",           // a bracket takes a string, an integer or *
		"SELECT * EXCLUDE t[1.5] FROM t",         //
		"SELECT * EXCLUDE t[99999999999] FROM t", // past the visitor's 32-bit index
		"SELECT * EXCLUDE t.a, FROM t",
		"SELECT * FROM t EXCLUDE t.a",
		"SELECT exclude FROM t", // EXCLUDE is reserved (PartiQLTokens.g4:104)
	} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q): want an error", bad)
		}
	}
}

// TestParser_FromAliasForms covers the aliases of a FROM source: a
// parenthesized source on the right of a comma takes one, as joinRhs's
// tableNonJoin does (PartiQLParser.g4:489-492), and a bare alias takes no AT
// or BY after it and none follows a MATCH (TableBaseRefSymbol,
// TableBaseRefMatch, g4:481-483).
func TestParser_FromAliasForms(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"SELECT * FROM a, (b) x", `{SelectStmt 0-22 :Star true :From {JoinExpr 14-22 :Kind JoinKindCross :Left {VarRef 14-15 :Name "a"} :Right {AliasedSource 18-22 :Source {VarRef 18-19 :Name "b"} :As "x"}}}`},
		{"SELECT * FROM a CROSS JOIN (b) AS x AT y", `{SelectStmt 0-40 :Star true :From {JoinExpr 14-40 :Kind JoinKindCross :Left {VarRef 14-15 :Name "a"} :Right {AliasedSource 28-40 :Source {VarRef 28-29 :Name "b"} :As "x" :At "y"}}}`},
		{"SELECT * FROM a, (b CROSS JOIN c)", `{SelectStmt 0-33 :Star true :From {JoinExpr 14-32 :Kind JoinKindCross :Left {VarRef 14-15 :Name "a"} :Right {JoinExpr 18-32 :Kind JoinKindCross :Left {VarRef 18-19 :Name "b"} :Right {VarRef 31-32 :Name "c"}}}}`},
		{"SELECT * FROM g MATCH (n) AS x", `{SelectStmt 0-30 :Star true :From {AliasedSource 14-30 :Source {MatchExpr 14-25 :Expr {VarRef 14-15 :Name "g"} :Patterns ({GraphPattern 22-25 :Parts ({NodePattern 22-25 :Variable {VarRef 23-24 :Name "n"}})})} :As "x"}}`},
	}
	for _, tc := range cases {
		stmt, err := NewParser(tc.input).ParseStatement()
		if err != nil {
			t.Errorf("ParseStatement(%q): %v", tc.input, err)
			continue
		}
		if got := astdump.String(stmt); got != tc.want {
			t.Errorf("ParseStatement(%q)\ngot:  %s\nwant: %s", tc.input, got, tc.want)
		}
	}
	for _, bad := range []string{
		"SELECT * FROM a b AT c",
		"SELECT * FROM a, (b) x BY y",
		"SELECT * FROM g MATCH (n) x",
		"SELECT * FROM g MATCH zzz",
		"SELECT * FROM g MATCH ANY zzz",
	} {
		if _, err := Parse(bad); err == nil {
			t.Errorf("Parse(%q): want an error", bad)
		}
	}
}
