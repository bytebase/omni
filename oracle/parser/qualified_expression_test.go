package parser

import (
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest/astdump"
	"github.com/bytebase/omni/oracle/ast"
)

// qualifiedDecls declares the types the qualified expressions below build.
const qualifiedDecls = "TYPE r IS RECORD (a NUMBER, b NUMBER); TYPE aa IS TABLE OF BOOLEAN INDEX BY VARCHAR2(30); " +
	"TYPE ai IS TABLE OF NUMBER INDEX BY PLS_INTEGER; TYPE nt IS TABLE OF NUMBER; TYPE rt IS RECORD (x NUMBER); " +
	"TYPE rtt IS TABLE OF rt; s VARCHAR2(100) := 'SELECT 1 x FROM dual'; "

// TestQualifiedExpressions checks the choices of PL/SQL qualified
// expressions and Oracle 21c's FOR iterators against Oracle 23ai: every
// accepted form compiles there, and every rejected one fails with the
// error noted beside it. Rows ref_275 to ref_280 run them against the
// engine.
func TestQualifiedExpressions(t *testing.T) {
	for _, decl := range []string{
		"x r := r(a => 1, b => 2);",
		"x r := r(a => 1, OTHERS => 0);",
		"x aa := aa('a' => TRUE, 'b'=>FALSE);",
		"x aa := aa(UPPER('a') => TRUE, ('b') => FALSE);",
		"x ai := ai(1 => 10, 1+1 => 20, -1 => 30);",
		"x ai := ai(1|2 => 5, 4..6 => 7, 8 .. 9 | 11 => 0);",
		"x ai := ai(1, 2 => 20);",
		"x ai := ai(FOR i IN 1..3 => i*2);",
		"x ai := ai(FOR i IN 1..3 INDEX i+10 => i);",
		"x nt := nt(FOR i IN 1..3 SEQUENCE => i, 9);",
		"x ai := ai(FOR i IN 1..3 => i, FOR j IN 5..6 => j, 10 => 0);",
		"x ai := ai(FOR i IN 1..3, 5..6 => i);",
		"x ai := ai(FOR i IN REVERSE 1..3 BY 2 WHEN i > 1 => i);",
		"x ai := ai(1 => 1, FOR i IN 1..3 => i);",
		"x ai := ai();",
		"x nt := nt(9, FOR i IN 1..3 SEQUENCE => i, 10);",
		"x ai := ai(FOR i, j IN PAIRS OF a INDEX i => j);",
		"x nt := nt(FOR i, j IN PAIRS OF a SEQUENCE => j);",
		"x rtt := rtt(FOR r rt IN (EXECUTE IMMEDIATE s) SEQUENCE => r);",
		`TYPE "TRIM" IS TABLE OF NUMBER INDEX BY PLS_INTEGER; y "TRIM" := "TRIM"(1 => 2);`,
		`TYPE "EXTRACT" IS TABLE OF NUMBER INDEX BY PLS_INTEGER; y "EXTRACT" := "EXTRACT"(1 => 2);`,
		`TYPE "XMLQUERY" IS TABLE OF NUMBER INDEX BY PLS_INTEGER; y "XMLQUERY" := "XMLQUERY"(1 => 2);`,
		`TYPE "XMLCAST" IS TABLE OF NUMBER INDEX BY PLS_INTEGER; y "XMLCAST" := "XMLCAST"(1, 2);`,
		// Unquoted, as their own syntax does not follow them.
		"TYPE extract IS TABLE OF NUMBER INDEX BY PLS_INTEGER; y extract := extract(1 => 2);",
		"TYPE trim IS TABLE OF NUMBER INDEX BY PLS_INTEGER; y trim := trim(1 => 2);",
		"TYPE xmlquery IS TABLE OF NUMBER INDEX BY PLS_INTEGER; y xmlquery := xmlquery(1 => 2);",
		"TYPE xmlcast IS TABLE OF NUMBER INDEX BY PLS_INTEGER; y xmlcast := xmlcast(1, 2);",
		"TYPE extract IS TABLE OF NUMBER INDEX BY PLS_INTEGER; y extract; n NUMBER := EXTRACT(YEAR FROM SYSDATE);",
	} {
		ParseAndCheck(t, "DECLARE "+qualifiedDecls+decl+" BEGIN NULL; END;")
	}
	for _, sql := range []string{
		// Oracle 21c iteration controls in FOR loops.
		"BEGIN FOR i IN 1..10 BY 2 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN 1..3, 7..9 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN 1..3 WHILE i < 3 WHEN i > 1 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN REVERSE 1..3, REVERSE 5..6 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN 1, 5, 7 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN 1, REPEAT i*2 WHILE i < 100 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN VALUES OF v LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN REVERSE INDICES OF a WHEN i > 0 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i PLS_INTEGER, j NUMBER IN PAIRS OF a LOOP NULL; END LOOP; END;",
		"BEGIN FOR i MUTABLE PLS_INTEGER IN 1..3 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i NUMBER(5,2) IN 1..3 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN VALUES OF (SELECT 1 FROM dual) LOOP NULL; END LOOP; END;",
		"BEGIN FOR r IN c WHEN r.a > 0 LOOP NULL; END LOOP; END;",
		"BEGIN FOR r IN c2(1) LOOP NULL; END LOOP; END;",
		// A parenthesized variable named EXECUTE is no dynamic SQL.
		"DECLARE execute NUMBER := 1; BEGIN FOR i IN (execute) LOOP NULL; END LOOP; END;",
		"DECLARE execute NUMBER := 1; BEGIN FOR i IN (execute + 1), VALUES OF (execute) LOOP NULL; END LOOP; END;",
		// A cursor expression stands in the SQL a PL/SQL unit embeds.
		"DECLARE CURSOR k IS SELECT CURSOR(SELECT 1 FROM dual) c FROM dual; BEGIN NULL; END;",
		"DECLARE c SYS_REFCURSOR; BEGIN OPEN c FOR SELECT CURSOR(SELECT 1 FROM dual) FROM dual; END;",
		"SELECT EXTRACT(YEAR FROM SYSDATE), XMLCAST(XMLTYPE('<a>1</a>') AS NUMBER) FROM dual",
		"SELECT EXTRACT(TIMEZONE_HOUR FROM SYSTIMESTAMP), TRIM(LEADING 'x' FROM 'xab'), TRIM('x' FROM 'xa'), TRIM(' a ') FROM dual",
		"BEGIN FOR r IN (SELECT 1 a FROM dual) LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN x + 1 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i, j MUTABLE IN PAIRS OF a LOOP NULL; END LOOP; END;",
		"BEGIN FOR i MUTABLE IN VALUES OF v LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN REVERSE VALUES OF v LOOP NULL; END LOOP; END;",
		// Dynamic SQL in parentheses, with a typed iterand.
		"BEGIN FOR r rt IN (EXECUTE IMMEDIATE s) LOOP NULL; END LOOP; END;",
		"BEGIN FOR r rt IN (EXECUTE IMMEDIATE 'SELECT 1 x FROM dual' USING 1) LOOP NULL; END LOOP; END;",
		"BEGIN FOR r rt IN VALUES OF (EXECUTE IMMEDIATE s USING IN 1, 2) LOOP NULL; END LOOP; END;",
		// The first control types a later dynamic one; PAIRS OF types its
		// value iterand.
		"BEGIN FOR r IN (SELECT 1 x FROM dual), (EXECUTE IMMEDIATE s) LOOP NULL; END LOOP; END;",
		"BEGIN FOR r IN 1..2, (EXECUTE IMMEDIATE s) LOOP NULL; END LOOP; END;",
		"BEGIN FOR i, r rt IN PAIRS OF (EXECUTE IMMEDIATE s) LOOP NULL; END LOOP; END;",
		// A qualified expression in a statement, a RETURN, a call, and a
		// parameter's default.
		"CREATE PROCEDURE p (x pkg.ai := pkg.ai(1 => 2)) IS BEGIN NULL; END;",
		"CREATE PACKAGE k AS PROCEDURE p (x pkg.ai := pkg.ai(1 => 2, 3 => 4)); END;",
		"BEGIN v := nt(FOR i IN VALUES OF w SEQUENCE => i); END;",
		"CREATE FUNCTION f RETURN ai IS BEGIN RETURN ai(1 => 1, 2 => 2); END;",
		"BEGIN p(aa('k' => TRUE)); END;",
		// A named argument after OTHERS => makes OTHERS a parameter's name,
		// as Oracle 23ai calls p(others => 1, b => 2). The text does not
		// tell a record constructor from such a call, so r(OTHERS => 0,
		// a => 1), PLS-00851 for a record r, is left to the engine.
		"DECLARE PROCEDURE p (others NUMBER, b NUMBER) IS BEGIN NULL; END; BEGIN p(others => 1, b => 2); END;",
		"DECLARE " + qualifiedDecls + "x r := r(OTHERS => 0, a => 1); BEGIN NULL; END;",
	} {
		ParseAndCheck(t, sql)
	}

	for _, sql := range []string{
		// A positional value, a SEQUENCE iterator choice among them, after
		// an explicit choice (PLS-00312); a choice after OTHERS (PLS-00851);
		// PAIRS OF in a basic iterator choice (PLS-00864).
		"DECLARE " + qualifiedDecls + "x ai := ai(1 => 10, 20); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(FOR i IN 1..3 => i, 9); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(FOR i IN 1..3 INDEX i => i, 9); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x nt := nt(1 => 1, FOR i IN 1..3 SEQUENCE => i); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(OTHERS => 0, 1 => 2); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(OTHERS => 0, 1..3 => 2); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(OTHERS => 0, 5); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(FOR i, j IN PAIRS OF a => j); BEGIN NULL; END;",
		// OTHERS stands alone (PLS-00851, PLS-00750).
		"DECLARE " + qualifiedDecls + "x r := r(a | OTHERS => 0); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(1 | OTHERS => 0); BEGIN NULL; END;",
		// MUTABLE takes no INDICES OF iterand nor PAIRS OF index iterand
		// (PLS-00861, PLS-00854); REVERSE no collection a query returns
		// (PLS-00682); EXECUTE IMMEDIATE is no control (PLS-00103).
		"BEGIN FOR i MUTABLE IN INDICES OF a LOOP NULL; END LOOP; END;",
		"BEGIN FOR i MUTABLE, j IN PAIRS OF a LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN REVERSE VALUES OF (SELECT 1 FROM dual) LOOP NULL; END LOOP; END;",
		"BEGIN FOR i, j IN REVERSE PAIRS OF (SELECT 1, 2 FROM dual) LOOP NULL; END LOOP; END;",
		"BEGIN FOR q rt IN EXECUTE IMMEDIATE s LOOP NULL; END LOOP; END;",
		// Dynamic SQL needs a typed iterand (PLS-00858) and takes no REVERSE
		// (PLS-00682).
		"BEGIN FOR i IN VALUES OF (EXECUTE IMMEDIATE s) LOOP NULL; END LOOP; END;",
		"BEGIN FOR i PLS_INTEGER, r IN PAIRS OF (EXECUTE IMMEDIATE s) LOOP NULL; END LOOP; END;",
		// A query's binds are IN alone (PLS-00254).
		"BEGIN FOR r rt IN (EXECUTE IMMEDIATE s USING OUT v) LOOP NULL; END LOOP; END;",
		"BEGIN FOR r rt IN (EXECUTE IMMEDIATE s USING IN OUT v) LOOP NULL; END LOOP; END;",
		"BEGIN FOR r rt IN REVERSE (EXECUTE IMMEDIATE s) LOOP NULL; END LOOP; END;",
		// PL/SQL code has no cursor expression, in an iteration control or
		// anywhere else (PLS-00103, PLS-00405 as a positional argument).
		"BEGIN FOR r IN VALUES OF CURSOR(SELECT 1 FROM dual) LOOP NULL; END LOOP; END;",
		"BEGIN FOR r IN REVERSE VALUES OF CURSOR(SELECT 1 FROM dual) LOOP NULL; END LOOP; END;",
		"BEGIN FOR r IN REVERSE INDICES OF CURSOR(SELECT 1 FROM dual) LOOP NULL; END LOOP; END;",
		"BEGIN FOR i, r IN REVERSE PAIRS OF CURSOR(SELECT 1 FROM dual) LOOP NULL; END LOOP; END;",
		"BEGIN FOR r IN CURSOR(SELECT 1 FROM dual) LOOP NULL; END LOOP; END;",
		"DECLARE c SYS_REFCURSOR; BEGIN c := CURSOR(SELECT 1 FROM dual); END;",
		"DECLARE c SYS_REFCURSOR := CURSOR(SELECT 1 FROM dual); BEGIN NULL; END;",
		"BEGIN p(CURSOR(SELECT 1 FROM dual)); END;",
		"BEGIN p(c => CURSOR(SELECT 1 FROM dual)); END;",
		// PL/SQL code calls no XMLQUERY or XMLCAST of SQL's (PLS-00306,
		// PLS-00122).
		"DECLARE x XMLTYPE; BEGIN x := XMLQUERY('1' RETURNING CONTENT); END;",
		"DECLARE n NUMBER; BEGIN n := XMLCAST(XMLTYPE('<a>1</a>') AS NUMBER); END;",
		// LEADING, TRAILING, or BOTH first makes TRIM's own syntax, even
		// before => (PLS-00103 for trim(leading => 1) with a local record
		// type trim).
		"DECLARE TYPE trim IS RECORD (leading NUMBER); x trim := trim(leading => 1); BEGIN NULL; END;",
		// A quoted name is no special function (ORA-00907).
		`SELECT "EXTRACT"(YEAR FROM SYSDATE) FROM dual`,
		`SELECT "XMLCAST"(XMLTYPE('<a>1</a>') AS NUMBER) FROM dual`,
		`SELECT "XMLQUERY"('1' RETURNING CONTENT) FROM dual`,
		// INDEX takes an expression, and not with SEQUENCE (PLS-00103).
		"DECLARE " + qualifiedDecls + "x ai := ai(FOR i IN 1..3 SEQUENCE INDEX i => i); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(FOR i IN 1..3 INDEX => i); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(1 | => 5); BEGIN NULL; END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(1.. => 5); BEGIN NULL; END;",
		// SQL takes no choices (ORA-01748, ORA-00907).
		"SELECT t(1 => 1) FROM dual",
		"SELECT t('A' => 1) FROM dual",
		"SELECT UPPER(1 => 'x') FROM dual",
		"BEGIN SELECT t(1 => 1) INTO x FROM dual; END;",
		// Two iterands take PAIRS OF, which takes two (PLS-00856,
		// PLS-00855); no third (PLS-00103).
		"BEGIN FOR i, j IN 1..3 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i, j IN VALUES OF v LOOP NULL; END LOOP; END;",
		"BEGIN FOR i, j IN PAIRS OF a, 1..3 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN PAIRS OF a LOOP NULL; END LOOP; END;",
		"BEGIN FOR i, j, k IN PAIRS OF a LOOP NULL; END LOOP; END;",
		// REVERSE takes no single expression, cursor, or REPEAT (PLS-00857,
		// PLS-00682).
		"BEGIN FOR i IN REVERSE x LOOP NULL; END LOOP; END;",
		"BEGIN FOR r IN REVERSE c LOOP NULL; END LOOP; END;",
		"BEGIN FOR r IN REVERSE (SELECT 1 a FROM dual) LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN REVERSE REPEAT i+1 LOOP EXIT; END LOOP; END;",
		// BY after a range, once; WHILE before WHEN, once each; a control
		// after each comma; OF after VALUES (PLS-00103).
		"BEGIN FOR i IN 1 BY 2 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN 1..3 BY 2 BY 3 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN VALUES OF v BY 2 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN 1..3 WHEN i > 1 WHILE i < 3 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN 1..3 WHEN i > 1 WHEN i < 3 LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN 1..3, LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN VALUES v LOOP NULL; END LOOP; END;",
		"BEGIN FOR i IN repeat LOOP NULL; END LOOP; END;",
		"BEGIN FOR i 1..3 LOOP NULL; END LOOP; END;",
	} {
		ParseShouldFail(t, sql)
	}
}

// TestQualifiedExpressionTree checks the nodes built for choices and
// iterators, and that a classic FOR loop keeps its own fields.
func TestQualifiedExpressionTree(t *testing.T) {
	sql := "BEGIN x := ai('a' | 'b' => 1, 1+1..5 => 2, FOR i IN 1..3 INDEX i => i, OTHERS => 0); END;"
	block := parseOne[*ast.PLSQLBlock](t, sql)
	var call *ast.FuncCallExpr
	ast.Inspect(block, func(n ast.Node) bool {
		if fc, ok := n.(*ast.FuncCallExpr); ok && call == nil {
			call = fc
		}
		return true
	})
	if call == nil || call.Args.Len() != 4 {
		t.Fatalf("call = %+v", call)
	}
	list := call.Args.Items[0].(*ast.ChoiceAssocExpr)
	if list.Choices.Len() != 2 || sql[list.Loc.Start:list.Loc.End] != "'a' | 'b' => 1" {
		t.Errorf("choice list = %+v, spans %q", list, sql[list.Loc.Start:list.Loc.End])
	}
	// A choice starts at its first token, before a binary key's operator.
	rangeChoice := call.Args.Items[1].(*ast.ChoiceAssocExpr)
	rng := rangeChoice.Choices.Items[0].(*ast.ChoiceRange)
	if sql[rng.Loc.Start:rng.Loc.End] != "1+1..5" || sql[rangeChoice.Loc.Start:rangeChoice.Loc.End] != "1+1..5 => 2" {
		t.Errorf("range spans %q in %q", sql[rng.Loc.Start:rng.Loc.End], sql[rangeChoice.Loc.Start:rangeChoice.Loc.End])
	}
	if others := call.Args.Items[3].(*ast.ChoiceAssocExpr); !others.Others || others.Choices != nil {
		t.Errorf("OTHERS choice = %+v", others)
	}
	iter := call.Args.Items[2].(*ast.ChoiceAssocExpr)
	if iter.Iterator == nil || iter.Index == nil || iter.Sequence || sql[iter.Loc.Start:iter.Loc.End] != "FOR i IN 1..3 INDEX i => i" {
		t.Errorf("iterator choice = %+v", iter)
	}

	loop := parseOne[*ast.PLSQLBlock](t, "BEGIN FOR i IN REVERSE 1..3 LOOP NULL; END LOOP; END;").Statements.Items[0].(*ast.PLSQLLoop)
	if loop.Type != ast.LOOP_FOR || loop.Iterator != "I" || !loop.Reverse || loop.LowerBound == nil || loop.UpperBound == nil || loop.Iteration != nil {
		t.Errorf("range loop = %+v", loop)
	}
	// Each node of a loop is walked once, whichever fields hold it.
	calls := 0
	ast.Inspect(parseOne[*ast.PLSQLBlock](t, "BEGIN FOR i IN f()..g() LOOP NULL; END LOOP; END;"), func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncCallExpr); ok {
			calls++
		}
		return true
	})
	if calls != 2 {
		t.Errorf("walk meets %d calls in FOR i IN f()..g(), want 2", calls)
	}
	// A plain name or call may be a cursor or a scalar: the loop is a
	// cursor FOR loop over it and keeps the control as written.
	for _, src := range []string{"c2(1)", "x"} {
		sql := "BEGIN FOR r IN " + src + " LOOP NULL; END LOOP; END;"
		loop = parseOne[*ast.PLSQLBlock](t, sql).Statements.Items[0].(*ast.PLSQLLoop)
		if loop.Type != ast.LOOP_CURSOR_FOR || loop.CursorName != strings.ToUpper(strings.TrimSuffix(src, "(1)")) || loop.Iteration == nil {
			t.Errorf("FOR r IN %s loop = %+v", src, loop)
			continue
		}
		if ctl := loop.Iteration.Controls.Items[0].(*ast.PLSQLIterationControl); sql[ast.NodeLoc(ctl.Expr).Start:ast.NodeLoc(ctl.Expr).End] != src {
			t.Errorf("FOR r IN %s control spans %q", src, sql[ast.NodeLoc(ctl.Expr).Start:ast.NodeLoc(ctl.Expr).End])
		}
	}
	loop = parseOne[*ast.PLSQLBlock](t, "BEGIN FOR r IN (SELECT 1 a FROM dual) LOOP NULL; END LOOP; END;").Statements.Items[0].(*ast.PLSQLLoop)
	if loop.Type != ast.LOOP_CURSOR_FOR || loop.CursorQuery == nil || loop.Iteration != nil {
		t.Errorf("query loop = %+v", loop)
	}
	// The bind modes of dynamic SQL show in the tree's text.
	plain := astdump.Shape(parseOne[*ast.PLSQLBlock](t, "BEGIN FOR r rt IN (EXECUTE IMMEDIATE s USING    x) LOOP NULL; END LOOP; END;"))
	in := astdump.Shape(parseOne[*ast.PLSQLBlock](t, "BEGIN FOR r rt IN (EXECUTE IMMEDIATE s USING IN x) LOOP NULL; END LOOP; END;"))
	if plain == in || !strings.Contains(in, `:UsingModes ("IN")`) {
		t.Errorf("USING x and USING IN x print alike: %s", in)
	}
	loop = parseOne[*ast.PLSQLBlock](t, "BEGIN FOR i IN x + 1 LOOP NULL; END LOOP; END;").Statements.Items[0].(*ast.PLSQLLoop)
	if loop.Type != ast.LOOP_FOR || loop.CursorName != "" {
		t.Errorf("single-expression loop = %+v", loop)
	}
	loop = parseOne[*ast.PLSQLBlock](t, "BEGIN FOR i, v IN PAIRS OF t LOOP NULL; END LOOP; END;").Statements.Items[0].(*ast.PLSQLLoop)
	ctl := loop.Iteration.Controls.Items[0].(*ast.PLSQLIterationControl)
	if loop.Iteration.Iterands.Len() != 2 || ctl.Kind != "PAIRS OF" || ctl.Expr == nil || loop.LowerBound != nil {
		t.Errorf("pairs loop = %+v, control %+v", loop, ctl)
	}
}

// TestNestedTrimCost checks that telling TRIM's own syntax from a call
// takes one pass for nested calls: 4,000 nested TRIM calls took 1.5 s when
// each call scanned its group anew.
// The budget below is CPU time, not clock time.
func TestNestedTrimCost(t *testing.T) {
	sql := "SELECT " + strings.Repeat("TRIM(", 4000) + "'x'" + strings.Repeat(")", 4000) + " FROM dual"
	start := cpuTime(t)
	ParseAndCheck(t, sql)
	if elapsed := cpuSince(t, start); elapsed > time.Second {
		t.Errorf("Parse through 4,000 nested TRIM calls took %v of CPU time", elapsed)
	}
	ParseAndCheck(t, "SELECT TRIM(TRIM(LEADING 'x' FROM TRIM('x' FROM 'xa')) FROM 'b') FROM dual")
	ParseAndCheck(t, "BEGIN v := trim(1 => 2); END;")
}

// TestLeftOutArgument checks that an argument left out of a call fails at
// the token after the gap, where Oracle 23ai reports ORA-00936 and
// PLS-00103, also after an OTHERS choice.
func TestLeftOutArgument(t *testing.T) {
	for _, sql := range []string{
		"SELECT ABS(1,) FROM dual",
		"SELECT ABS(,1) FROM dual",
		"BEGIN p(1,); END;",
		"BEGIN p(,1); END;",
		"BEGIN p(OTHERS => 0,); END;",
		"DECLARE " + qualifiedDecls + "x ai := ai(1 => 2, OTHERS => 0,); BEGIN NULL; END;",
	} {
		gap := strings.Index(sql, ",)")
		if gap < 0 {
			gap = strings.Index(sql, "(,")
		}
		_, err := Parse(sql)
		if pe, ok := err.(*ParseError); !ok || pe.Position != gap+1 {
			t.Errorf("Parse(%q) = %v, want a ParseError at %d", sql, err, gap+1)
		}
	}
}
