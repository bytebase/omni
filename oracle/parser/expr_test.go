package parser

import (
	"errors"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/astdump"
	"github.com/bytebase/omni/oracle/ast"
)

// TestParseExprLiterals tests parsing of literal expressions.
func TestParseExprLiterals(t *testing.T) {
	tests := []struct {
		input string
		check func(t *testing.T, e ast.ExprNode)
	}{
		{"42", func(t *testing.T, e ast.ExprNode) {
			n, ok := e.(*ast.NumberLiteral)
			if !ok {
				t.Fatalf("expected NumberLiteral, got %T", e)
			}
			if n.Ival != 42 {
				t.Errorf("expected 42, got %d", n.Ival)
			}
		}},
		{"3.14", func(t *testing.T, e ast.ExprNode) {
			n, ok := e.(*ast.NumberLiteral)
			if !ok {
				t.Fatalf("expected NumberLiteral, got %T", e)
			}
			if !n.IsFloat {
				t.Error("expected IsFloat=true")
			}
		}},
		{"'hello'", func(t *testing.T, e ast.ExprNode) {
			n, ok := e.(*ast.StringLiteral)
			if !ok {
				t.Fatalf("expected StringLiteral, got %T", e)
			}
			if n.Val != "hello" {
				t.Errorf("expected hello, got %q", n.Val)
			}
		}},
		{"NULL", func(t *testing.T, e ast.ExprNode) {
			if _, ok := e.(*ast.NullLiteral); !ok {
				t.Fatalf("expected NullLiteral, got %T", e)
			}
		}},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			p := newTestParser(tc.input)
			e, parseErr1 := p.parseExpr()
			if parseErr1 != nil {
				t.Fatalf("parse: %v", parseErr1)
			}
			if e == nil {
				t.Fatal("expected non-nil expression")
			}
			tc.check(t, e)
		})
	}
}

// TestParseExprBinary tests binary operator expressions.
func TestParseExprBinary(t *testing.T) {
	tests := []struct {
		input string
		op    string
	}{
		{"1 + 2", "+"},
		{"1 - 2", "-"},
		{"3 * 4", "*"},
		{"6 / 3", "/"},
		{"2 ** 3", "**"},
		{"'a' || 'b'", "||"},
		{"1 = 2", "="},
		{"1 != 2", "!="},
		{"1 <> 2", "<>"},
		{"1 < 2", "<"},
		{"1 > 2", ">"},
		{"1 <= 2", "<="},
		{"1 >= 2", ">="},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			p := newTestParser(tc.input)
			e, parseErr2 := p.parseExpr()
			if parseErr2 != nil {
				t.Fatalf("parse: %v", parseErr2)
			}
			be, ok := e.(*ast.BinaryExpr)
			if !ok {
				t.Fatalf("expected BinaryExpr, got %T", e)
			}
			if be.Op != tc.op {
				t.Errorf("expected op %q, got %q", tc.op, be.Op)
			}
		})
	}
}

func TestParseExprAtTimeZone(t *testing.T) {
	result := ParseAndCheck(t, `SELECT FROM_TZ(CAST(ts AS TIMESTAMP), 'UTC') AT TIME ZONE 'Asia/Tokyo' AS local_ts FROM dual`)
	raw := result.Items[0].(*ast.RawStmt)
	sel := raw.Stmt.(*ast.SelectStmt)
	target := sel.TargetList.Items[0].(*ast.ResTarget)
	expr, ok := target.Expr.(*ast.FuncCallExpr)
	if !ok {
		t.Fatalf("expected AT TIME ZONE function expression, got %T", target.Expr)
	}
	if expr.FuncName == nil || expr.FuncName.Name != "AT_TIME_ZONE" {
		t.Fatalf("expected AT_TIME_ZONE function, got %#v", expr.FuncName)
	}
	if expr.Args == nil || expr.Args.Len() != 2 {
		t.Fatalf("expected two AT_TIME_ZONE args, got %#v", expr.Args)
	}
}

func TestParseExprThreePartFunctionName(t *testing.T) {
	result := ParseAndCheck(t, `SELECT sys.dbms_lob.substr(payload, 10) AS chunk_text FROM docs`)
	raw := result.Items[0].(*ast.RawStmt)
	sel := raw.Stmt.(*ast.SelectStmt)
	target := sel.TargetList.Items[0].(*ast.ResTarget)
	expr, ok := target.Expr.(*ast.FuncCallExpr)
	if !ok {
		t.Fatalf("expected function expression, got %T", target.Expr)
	}
	if expr.FuncName == nil || expr.FuncName.Schema != "SYS.DBMS_LOB" || expr.FuncName.Name != "SUBSTR" {
		t.Fatalf("unexpected function name: %#v", expr.FuncName)
	}
}

func TestParseExprMethodCallPostfix(t *testing.T) {
	result := ParseAndCheck(t, `SELECT xmltype(payload).extract('/r').getStringVal() AS value FROM docs`)
	raw := result.Items[0].(*ast.RawStmt)
	sel := raw.Stmt.(*ast.SelectStmt)
	target := sel.TargetList.Items[0].(*ast.ResTarget)
	expr, ok := target.Expr.(*ast.FuncCallExpr)
	if !ok {
		t.Fatalf("expected method call expression, got %T", target.Expr)
	}
	if expr.FuncName == nil || expr.FuncName.Name != "GETSTRINGVAL" {
		t.Fatalf("unexpected method name: %#v", expr.FuncName)
	}
	if expr.Args == nil || expr.Args.Len() != 1 {
		t.Fatalf("expected receiver arg, got %#v", expr.Args)
	}
}

// TestParseExprPrecedence tests operator precedence.
func TestParseExprPrecedence(t *testing.T) {
	// 1 + 2 * 3 should parse as 1 + (2 * 3)
	p := newTestParser("1 + 2 * 3")
	e, parseErr1 := p.parseExpr()
	if parseErr1 != nil {
		t.Fatalf("parse: %v", parseErr1)
	}
	be, ok := e.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expected BinaryExpr, got %T", e)
	}
	if be.Op != "+" {
		t.Errorf("expected top-level op +, got %q", be.Op)
	}
	right, ok := be.Right.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expected right to be BinaryExpr, got %T", be.Right)
	}
	if right.Op != "*" {
		t.Errorf("expected right op *, got %q", right.Op)
	}
}

// TestParseExprUnary tests unary expressions.
func TestParseExprUnary(t *testing.T) {
	p := newTestParser("-42")
	e, parseErr2 := p.parseExpr()
	if parseErr2 != nil {
		t.Fatalf("parse: %v", parseErr2)
	}
	ue, ok := e.(*ast.UnaryExpr)
	if !ok {
		t.Fatalf("expected UnaryExpr, got %T", e)
	}
	if ue.Op != "-" {
		t.Errorf("expected op -, got %q", ue.Op)
	}
}

// TestParseExprBoolOps tests AND, OR, NOT.
func TestParseExprBoolOps(t *testing.T) {
	p := newTestParser("1 = 1 AND 2 = 2")
	e, parseErr3 := p.parseExpr()
	if parseErr3 != nil {
		t.Fatalf("parse: %v", parseErr3)
	}
	be, ok := e.(*ast.BoolExpr)
	if !ok {
		t.Fatalf("expected BoolExpr, got %T", e)
	}
	if be.Boolop != ast.BOOL_AND {
		t.Errorf("expected BOOL_AND, got %d", be.Boolop)
	}
}

// TestParseExprNot tests NOT expression.
func TestParseExprNot(t *testing.T) {
	p := newTestParser("NOT 1 = 1")
	e, parseErr4 := p.parseExpr()
	if parseErr4 != nil {
		t.Fatalf("parse: %v", parseErr4)
	}
	be, ok := e.(*ast.BoolExpr)
	if !ok {
		t.Fatalf("expected BoolExpr, got %T", e)
	}
	if be.Boolop != ast.BOOL_NOT {
		t.Errorf("expected BOOL_NOT, got %d", be.Boolop)
	}
}

// TestParseExprCase tests CASE expression.
func TestParseExprCase(t *testing.T) {
	// Simple CASE
	p := newTestParser("CASE x WHEN 1 THEN 'a' WHEN 2 THEN 'b' ELSE 'c' END")
	e, parseErr5 := p.parseExpr()
	if parseErr5 != nil {
		t.Fatalf("parse: %v", parseErr5)
	}
	ce, ok := e.(*ast.CaseExpr)
	if !ok {
		t.Fatalf("expected CaseExpr, got %T", e)
	}
	if ce.Arg == nil {
		t.Error("expected non-nil Arg for simple CASE")
	}
	if ce.Whens.Len() != 2 {
		t.Errorf("expected 2 WHEN clauses, got %d", ce.Whens.Len())
	}
	if ce.Default == nil {
		t.Error("expected non-nil Default")
	}
}

// TestParseExprSearchedCase tests searched CASE expression.
func TestParseExprSearchedCase(t *testing.T) {
	p := newTestParser("CASE WHEN x > 0 THEN 'pos' WHEN x < 0 THEN 'neg' END")
	e, parseErr6 := p.parseExpr()
	if parseErr6 != nil {
		t.Fatalf("parse: %v", parseErr6)
	}
	ce, ok := e.(*ast.CaseExpr)
	if !ok {
		t.Fatalf("expected CaseExpr, got %T", e)
	}
	if ce.Arg != nil {
		t.Error("expected nil Arg for searched CASE")
	}
	if ce.Whens.Len() != 2 {
		t.Errorf("expected 2 WHEN clauses, got %d", ce.Whens.Len())
	}
}

// TestParseExprDecode tests DECODE expression.
func TestParseExprDecode(t *testing.T) {
	p := newTestParser("DECODE(status, 'A', 'Active', 'I', 'Inactive', 'Unknown')")
	e, parseErr7 := p.parseExpr()
	if parseErr7 != nil {
		t.Fatalf("parse: %v", parseErr7)
	}
	de, ok := e.(*ast.DecodeExpr)
	if !ok {
		t.Fatalf("expected DecodeExpr, got %T", e)
	}
	if de.Arg == nil {
		t.Error("expected non-nil Arg")
	}
	if de.Pairs.Len() != 2 {
		t.Errorf("expected 2 pairs, got %d", de.Pairs.Len())
	}
	if de.Default == nil {
		t.Error("expected non-nil Default")
	}
}

// TestParseExprBetween tests BETWEEN expression.
func TestParseExprBetween(t *testing.T) {
	p := newTestParser("x BETWEEN 1 AND 10")
	e, parseErr8 := p.parseExpr()
	if parseErr8 != nil {
		t.Fatalf("parse: %v", parseErr8)
	}
	be, ok := e.(*ast.BetweenExpr)
	if !ok {
		t.Fatalf("expected BetweenExpr, got %T", e)
	}
	if be.Not {
		t.Error("expected Not=false")
	}
}

// TestParseExprNotBetween tests NOT BETWEEN expression.
func TestParseExprNotBetween(t *testing.T) {
	p := newTestParser("x NOT BETWEEN 1 AND 10")
	e, parseErr9 := p.parseExpr()
	if parseErr9 != nil {
		t.Fatalf("parse: %v", parseErr9)
	}
	be, ok := e.(*ast.BetweenExpr)
	if !ok {
		t.Fatalf("expected BetweenExpr, got %T", e)
	}
	if !be.Not {
		t.Error("expected Not=true")
	}
}

// TestParseExprIn tests IN expression.
func TestParseExprIn(t *testing.T) {
	p := newTestParser("x IN (1, 2, 3)")
	e, parseErr10 := p.parseExpr()
	if parseErr10 != nil {
		t.Fatalf("parse: %v", parseErr10)
	}
	ie, ok := e.(*ast.InExpr)
	if !ok {
		t.Fatalf("expected InExpr, got %T", e)
	}
	if ie.Not {
		t.Error("expected Not=false")
	}
	if ie.List.Len() != 3 {
		t.Errorf("expected 3 items, got %d", ie.List.Len())
	}
}

// TestParseExprNotIn tests NOT IN expression.
func TestParseExprNotIn(t *testing.T) {
	p := newTestParser("x NOT IN (1, 2)")
	e, parseErr11 := p.parseExpr()
	if parseErr11 != nil {
		t.Fatalf("parse: %v", parseErr11)
	}
	ie, ok := e.(*ast.InExpr)
	if !ok {
		t.Fatalf("expected InExpr, got %T", e)
	}
	if !ie.Not {
		t.Error("expected Not=true")
	}
}

// TestParseExprLike tests LIKE expression.
func TestParseExprLike(t *testing.T) {
	p := newTestParser("name LIKE '%test%'")
	e, parseErr12 := p.parseExpr()
	if parseErr12 != nil {
		t.Fatalf("parse: %v", parseErr12)
	}
	le, ok := e.(*ast.LikeExpr)
	if !ok {
		t.Fatalf("expected LikeExpr, got %T", e)
	}
	if le.Not {
		t.Error("expected Not=false")
	}
	if le.Type != ast.LIKE_LIKE {
		t.Errorf("expected LIKE_LIKE, got %d", le.Type)
	}
}

// TestParseExprLikeEscape tests LIKE with ESCAPE.
func TestParseExprLikeEscape(t *testing.T) {
	p := newTestParser("name LIKE '%\\%%' ESCAPE '\\'")
	e, parseErr13 := p.parseExpr()
	if parseErr13 != nil {
		t.Fatalf("parse: %v", parseErr13)
	}
	le, ok := e.(*ast.LikeExpr)
	if !ok {
		t.Fatalf("expected LikeExpr, got %T", e)
	}
	if le.Escape == nil {
		t.Error("expected non-nil Escape")
	}
}

func TestParseExprLikeLocCoversLeftOperand(t *testing.T) {
	input := "email LIKE '%@%.%'"
	p := newTestParser(input)
	e, err := p.parseExpr()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	if _, ok := e.(*ast.LikeExpr); !ok {
		t.Fatalf("expected LikeExpr, got %T", e)
	}
	loc := ast.NodeLoc(e)
	if loc.Start != 0 || loc.End != len(input) {
		t.Fatalf("LikeExpr Loc = [%d,%d], want [0,%d]", loc.Start, loc.End, len(input))
	}
}

func TestParseExprExtractXmlFunction(t *testing.T) {
	p := newTestParser("EXTRACT(payload, '/root/value')")
	e, err := p.parseExpr()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	fc, ok := e.(*ast.FuncCallExpr)
	if !ok {
		t.Fatalf("expected FuncCallExpr, got %T", e)
	}
	if fc.FuncName.Name != "EXTRACT" {
		t.Fatalf("expected EXTRACT function, got %q", fc.FuncName.Name)
	}
	if fc.Args.Len() != 2 {
		t.Fatalf("expected XML expression and XPath args, got %d", fc.Args.Len())
	}
}

// TestParseExprIsNull tests IS NULL and IS NOT NULL.
func TestParseExprIsNull(t *testing.T) {
	tests := []struct {
		input string
		not   bool
		test  string
	}{
		{"x IS NULL", false, "NULL"},
		{"x IS NOT NULL", true, "NULL"},
	}
	for _, tc := range tests {
		t.Run(tc.input, func(t *testing.T) {
			p := newTestParser(tc.input)
			e, parseErr3 := p.parseExpr()
			if parseErr3 != nil {
				t.Fatalf("parse: %v", parseErr3)
			}
			ie, ok := e.(*ast.IsExpr)
			if !ok {
				t.Fatalf("expected IsExpr, got %T", e)
			}
			if ie.Not != tc.not {
				t.Errorf("expected Not=%v, got %v", tc.not, ie.Not)
			}
			if ie.Test != tc.test {
				t.Errorf("expected Test=%q, got %q", tc.test, ie.Test)
			}
		})
	}
}

// TestParseExprCast tests CAST expression.
func TestParseExprCast(t *testing.T) {
	p := newTestParser("CAST(salary AS NUMBER(10,2))")
	e, parseErr14 := p.parseExpr()
	if parseErr14 != nil {
		t.Fatalf("parse: %v", parseErr14)
	}
	ce, ok := e.(*ast.CastExpr)
	if !ok {
		t.Fatalf("expected CastExpr, got %T", e)
	}
	if ce.Arg == nil {
		t.Error("expected non-nil Arg")
	}
	if ce.TypeName == nil {
		t.Error("expected non-nil TypeName")
	}
}

// TestParseExprFuncCall tests function call expression.
func TestParseExprFuncCall(t *testing.T) {
	p := newTestParser("NVL(salary, 0)")
	e, parseErr15 := p.parseExpr()
	if parseErr15 != nil {
		t.Fatalf("parse: %v", parseErr15)
	}
	fc, ok := e.(*ast.FuncCallExpr)
	if !ok {
		t.Fatalf("expected FuncCallExpr, got %T", e)
	}
	if fc.FuncName.Name != "NVL" {
		t.Errorf("expected NVL, got %q", fc.FuncName.Name)
	}
	if fc.Args.Len() != 2 {
		t.Errorf("expected 2 args, got %d", fc.Args.Len())
	}
}

func TestParseExprTrimFrom(t *testing.T) {
	p := newTestParser("TRIM(',' FROM status)")
	e, err := p.parseExpr()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	fc, ok := e.(*ast.FuncCallExpr)
	if !ok {
		t.Fatalf("expected FuncCallExpr, got %T", e)
	}
	if fc.FuncName.Name != "TRIM" {
		t.Fatalf("expected TRIM function, got %q", fc.FuncName.Name)
	}
	if fc.Args.Len() != 2 {
		t.Fatalf("expected trim character and source args, got %d", fc.Args.Len())
	}
}

func TestParseExprTrimModeCharacterFrom(t *testing.T) {
	p := newTestParser("TRIM(LEADING pad_char FROM payload)")
	e, err := p.parseExpr()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	fc, ok := e.(*ast.FuncCallExpr)
	if !ok {
		t.Fatalf("expected FuncCallExpr, got %T", e)
	}
	if fc.FuncName.Name != "TRIM" {
		t.Fatalf("expected TRIM function, got %q", fc.FuncName.Name)
	}
	if fc.Args.Len() != 3 {
		t.Fatalf("expected trim mode, character, and source args, got %d", fc.Args.Len())
	}
}

func TestParseExprNamedArgument(t *testing.T) {
	p := newTestParser("pkg.call_job('run', retry_count => 3)")
	e, err := p.parseExpr()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	out := astdump.String(e)
	if !strings.Contains(out, `:Name "RETRY_COUNT"`) {
		t.Fatalf("expected named argument in AST, got %s", out)
	}
	if !strings.Contains(out, `:Expr {NumberLiteral 35-36 :Val "3"`) {
		t.Fatalf("expected named argument value in AST, got %s", out)
	}
}

func TestParseExprJsonObjectIsPairs(t *testing.T) {
	p := newTestParser("JSON_OBJECT('items' IS JSON_ARRAY(JSON_OBJECT('id' IS id, 'name' IS name)))")
	e, err := p.parseExpr()
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	fc, ok := e.(*ast.FuncCallExpr)
	if !ok {
		t.Fatalf("expected FuncCallExpr, got %T", e)
	}
	if fc.FuncName.Name != "JSON_OBJECT" {
		t.Fatalf("expected JSON_OBJECT, got %q", fc.FuncName.Name)
	}
	if fc.Args.Len() != 2 {
		t.Fatalf("expected top-level key and value args, got %d", fc.Args.Len())
	}
}

// TestParseExprCountStar tests COUNT(*).
func TestParseExprCountStar(t *testing.T) {
	p := newTestParser("COUNT(*)")
	e, parseErr16 := p.parseExpr()
	if parseErr16 != nil {
		t.Fatalf("parse: %v", parseErr16)
	}
	fc, ok := e.(*ast.FuncCallExpr)
	if !ok {
		t.Fatalf("expected FuncCallExpr, got %T", e)
	}
	if !fc.Star {
		t.Error("expected Star=true")
	}
}

// TestParseExprCountDistinct tests COUNT(DISTINCT col).
func TestParseExprCountDistinct(t *testing.T) {
	p := newTestParser("COUNT(DISTINCT status)")
	e, parseErr17 := p.parseExpr()
	if parseErr17 != nil {
		t.Fatalf("parse: %v", parseErr17)
	}
	fc, ok := e.(*ast.FuncCallExpr)
	if !ok {
		t.Fatalf("expected FuncCallExpr, got %T", e)
	}
	if !fc.Distinct {
		t.Error("expected Distinct=true")
	}
}

// TestParseExprParens tests parenthesized expressions.
func TestParseExprParens(t *testing.T) {
	p := newTestParser("(1 + 2) * 3")
	e, parseErr18 := p.parseExpr()
	if parseErr18 != nil {
		t.Fatalf("parse: %v", parseErr18)
	}
	be, ok := e.(*ast.BinaryExpr)
	if !ok {
		t.Fatalf("expected BinaryExpr, got %T", e)
	}
	if be.Op != "*" {
		t.Errorf("expected top-level op *, got %q", be.Op)
	}
}

// TestParseExprBindVar tests bind variable in expressions.
func TestParseExprBindVar(t *testing.T) {
	p := newTestParser(":param1")
	e, parseErr19 := p.parseExpr()
	if parseErr19 != nil {
		t.Fatalf("parse: %v", parseErr19)
	}
	bv, ok := e.(*ast.BindVariable)
	if !ok {
		t.Fatalf("expected BindVariable, got %T", e)
	}
	if bv.Name != "param1" {
		t.Errorf("expected param1, got %q", bv.Name)
	}
}

// TestParseExprColumnRef tests column reference in expressions.
func TestParseExprColumnRef(t *testing.T) {
	p := newTestParser("e.salary")
	e, parseErr20 := p.parseExpr()
	if parseErr20 != nil {
		t.Fatalf("parse: %v", parseErr20)
	}
	cr, ok := e.(*ast.ColumnRef)
	if !ok {
		t.Fatalf("expected ColumnRef, got %T", e)
	}
	if cr.Table != "E" {
		t.Errorf("expected table E, got %q", cr.Table)
	}
	if cr.Column != "SALARY" {
		t.Errorf("expected column SALARY, got %q", cr.Column)
	}
}

// TestParseExprOrPrecedence tests OR has lower precedence than AND.
func TestParseExprOrPrecedence(t *testing.T) {
	// a = 1 OR b = 2 AND c = 3 should be a = 1 OR (b = 2 AND c = 3)
	p := newTestParser("a = 1 OR b = 2 AND c = 3")
	e, parseErr21 := p.parseExpr()
	if parseErr21 != nil {
		t.Fatalf("parse: %v", parseErr21)
	}
	be, ok := e.(*ast.BoolExpr)
	if !ok {
		t.Fatalf("expected BoolExpr, got %T", e)
	}
	if be.Boolop != ast.BOOL_OR {
		t.Errorf("expected BOOL_OR, got %d", be.Boolop)
	}
}

// TestParseExprPrior tests PRIOR unary operator.
func TestParseExprPrior(t *testing.T) {
	p := newTestParser("PRIOR employee_id")
	e, parseErr22 := p.parseExpr()
	if parseErr22 != nil {
		t.Fatalf("parse: %v", parseErr22)
	}
	ue, ok := e.(*ast.UnaryExpr)
	if !ok {
		t.Fatalf("expected UnaryExpr, got %T", e)
	}
	if ue.Op != "PRIOR" {
		t.Errorf("expected op PRIOR, got %q", ue.Op)
	}
}

// TestParseExprStar tests that a bare * is no expression: the select list
// and JSON_OBJECT take it themselves, and Oracle 23ai fails at it
// elsewhere (ORA-00936 for UPDATE t SET a = *).
func TestParseExprStar(t *testing.T) {
	p := newTestParser("*")
	e, parseErr23 := p.parseExpr()
	if parseErr23 != nil {
		t.Fatalf("parse: %v", parseErr23)
	}
	if e != nil {
		t.Fatalf("expected no expression, got %T", e)
	}
	for _, sql := range []string{"UPDATE t SET a = *", "DELETE FROM t WHERE *", "SELECT 1 WHERE *", "SELECT 1,,2 FROM dual", "SELECT * c FROM t", "SELECT t.* c FROM t"} {
		ParseShouldFail(t, sql)
	}
	// A quoted "*" names a column, which takes an alias.
	ParseAndCheck(t, `SELECT "*" AS c, t."*" d FROM t`)
}

// TestParseWindowClauseOrdering tests that a framed window orders its rows
// itself or through the windows it builds on (ORA-30485 otherwise).
func TestParseWindowClauseOrdering(t *testing.T) {
	ParseAndCheck(t, "SELECT * FROM t WINDOW a AS (ORDER BY x), b AS (a), c AS (b ROWS UNBOUNDED PRECEDING)")
	const unordered = "SELECT * FROM t WINDOW a AS (PARTITION BY x), b AS (a), c AS (b ROWS UNBOUNDED PRECEDING)"
	_, err := Parse(unordered)
	var pe *ParseError
	if !errors.As(err, &pe) || !strings.HasPrefix(unordered[pe.Position:], "ROWS") {
		t.Errorf("Parse(%q) = %v, want an error at ROWS", unordered, err)
	}
}
