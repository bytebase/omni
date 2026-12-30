package parser

import (
	"fmt"
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// The forms in this file are the answers of a real account.

func TestStars_AsServer(t *testing.T) {
	for _, sql := range []string{
		"SELECT *, t.*, a.b.t.*, a..b.*, IDENTIFIER('a').* FROM t",
		"SELECT f(*), f(DISTINCT *), f(a, t.*), {*}, {t.*} FROM t",
		"SELECT * ILIKE 's' REPLACE (1 AS a) RENAME b AS c FROM t",
		"SELECT t.* EXCLUDE (a, b) REPLACE (1 AS c), f(* EXCLUDE a), {* ILIKE 's'} FROM t",
	} {
		mustParseOne(t, sql)
	}
	requireParseErrors(t,
		"SELECT (*) FROM t",
		"SELECT * + 1 FROM t",
		"SELECT t.*::INT FROM t",
		"SELECT [*] FROM t",
		"SELECT 1 FROM t WHERE *",
		"SELECT 1 FROM t GROUP BY t.*",
		"SELECT f(x => *) FROM t",
		"SELECT sum(n) OVER (PARTITION BY *) FROM t",
		"INSERT INTO a VALUES (*)",
		"SELECT * ILIKE 's' EXCLUDE a FROM t",
		"SELECT * NOT ILIKE 's' FROM t",
		"SELECT * ILIKE b FROM t",
	)
}

func TestAliases_AsServer(t *testing.T) {
	for sql, want := range map[string]string{
		"SELECT 1 LIMIT":                       "LIMIT",
		"SELECT 1 OFFSET LIMIT 1":              "OFFSET",
		"SELECT 1 EXCEPT EXCEPT SELECT 1":      "EXCEPT",
		"SELECT 1 COLLATE FROM b":              "COLLATE",
		"SELECT 1 FROM b LIMIT LIMIT 1":        "LIMIT",
		"SELECT 1 FROM b AT WHERE 1":           "AT",
		"SELECT 1 FROM b DIRECTED JOIN c ON 1": "DIRECTED",
		"SELECT 1 FROM b OUTER JOIN c ON 1":    "OUTER",
		"SELECT 1 FROM b PIVOT, c":             "PIVOT",
	} {
		var got string
		ast.Inspect(mustParseOne(t, sql), func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.SelectStmt:
				for _, target := range n.Targets {
					got += target.Alias.Name
				}
			case *ast.TableRef:
				got += n.Alias.Name
			default:
			}
			return true
		})
		if got != want {
			t.Errorf("%q: alias %q, want %q", sql, got, want)
		}
	}
	requireParseErrors(t,
		"SELECT 1 COLLATE x",
		"SELECT 1 FROM ASOF",
		"SELECT 1 FROM MATCH_CONDITION b",
		"SELECT 1 FROM b ASOF",
	)
}

func TestRowLimits_AsServer(t *testing.T) {
	for _, sql := range []string{
		"SELECT 1 LIMIT 1 OFFSET 's'",
		"SELECT 1 LIMIT NULL OFFSET :x",
		"SELECT 1 LIMIT 1.5",
		"SELECT 1 LIMIT $x",
		"SELECT 1 OFFSET ? ROWS FETCH NEXT 1 ROW ONLY",
		"SELECT 1 FETCH 1",
		"(SELECT 1) LIMIT 1",
		"SELECT TOP 1 a FROM b",
		"SELECT TOP :x a FROM b",
		"SELECT TOP -1 a FROM b",
		"SHOW TABLES LIMIT ?",
		"SHOW TABLES LIMIT :x",
	} {
		mustParseOne(t, sql)
	}
	requireParseErrors(t,
		"SELECT 1 OFFSET 1",
		"SELECT 1 OFFSET 1 ROWS",
		"SELECT 1 LIMIT x",
		"SELECT 1 LIMIT (1)",
		"SELECT 1 LIMIT (SELECT 1)",
		"SELECT 1 LIMIT -1",
		"SELECT 1 LIMIT 1 + 1",
		"SELECT 1 LIMIT $1",
		"SELECT 1 LIMIT X'01'",
		"SELECT 1 FETCH LAST 1 ROW",
		"SELECT TOP $x a FROM b",
		"SELECT TOP :1 a FROM b",
		"SELECT TOP 1.5 a FROM b",
	)
}

func TestJoins_AsServer(t *testing.T) {
	// text spells out how sql groups its joins.
	var text func(n ast.Node) string
	text = func(n ast.Node) string {
		join, ok := n.(*ast.JoinExpr)
		if !ok {
			return n.(*ast.TableRef).Name.Name.Name
		}
		s := "(" + text(join.Left) + " " + text(join.Right)
		if cond, ok := join.On.(*ast.Literal); ok {
			s += " " + cond.Value
		}
		return s + ")"
	}
	for from, want := range map[string]string{
		"a JOIN b JOIN c ON 1":                                      "((a b) c 1)",
		"a JOIN b JOIN c ON 1 ON 2":                                 "(a (b c 1) 2)",
		"a JOIN b JOIN c JOIN d ON 1 ON 2 ON 3":                     "(a (b (c d 1) 2) 3)",
		"a JOIN b JOIN c JOIN d ON 1 ON 2":                          "((a b) (c d 1) 2)",
		"a JOIN b JOIN c ON 1 JOIN d ON 2 ON 3":                     "(a ((b c 1) d 2) 3)",
		"a JOIN b CROSS JOIN c ON 1":                                "(a (b c) 1)",
		"a LEFT JOIN b NATURAL INNER DIRECTED JOIN c ON 1":          "(a (b c) 1)",
		"a ASOF JOIN b JOIN c ON 1 MATCH_CONDITION (d >= e)":        "(a (b c 1))",
		"a ASOF JOIN b JOIN c MATCH_CONDITION (d >= e)":             "(a (b c))",
		"a ASOF JOIN b JOIN c JOIN d ON 1 MATCH_CONDITION (e >= f)": "(a ((b c) d 1))",
		"a CROSS DIRECTED JOIN b ASOF JOIN c MATCH_CONDITION (d<e)": "((a b) c)",
	} {
		root := requireStmt[*ast.SelectStmt](t, "SELECT 1 FROM "+from).From[0]
		if got := text(root); got != want {
			t.Errorf("%s: %s, want %s", from, got, want)
		}
		ast.Inspect(root, func(n ast.Node) bool {
			if join, ok := n.(*ast.JoinExpr); ok {
				if ast.NodeLoc(join.Left).Start != join.Loc.Start || ast.NodeLoc(join.Right).End > join.Loc.End {
					t.Errorf("%s: join at %+v holds %+v and %+v", from, join.Loc, ast.NodeLoc(join.Left), ast.NodeLoc(join.Right))
				}
			}
			return true
		})
	}
	for _, sql := range []string{
		"SELECT 1 FROM b, LATERAL f(1)",
		"SELECT 1 FROM b, LATERAL (SELECT 1) c",
		"SELECT 1 FROM b, LATERAL (c)",
		"SELECT 1 FROM b, LATERAL IDENTIFIER('c')",
	} {
		mustParseOne(t, sql)
	}
	requireParseErrors(t,
		"SELECT 1 FROM a JOIN b ON 1 ON 2",
		"SELECT 1 FROM (a JOIN b) JOIN c ON 1 ON 2",
		"SELECT 1 FROM a CROSS JOIN b JOIN c ON 1 ON 2",
		"SELECT 1 FROM a x DIRECTED JOIN b",
		"SELECT 1 FROM a NATURAL DIRECTED JOIN b",
		"SELECT 1 FROM a ASOF JOIN b",
		"SELECT 1 FROM a ASOF JOIN b ON 1",
		"SELECT 1 FROM a JOIN b ASOF JOIN c JOIN d ON 1 ON 2",
		"SELECT 1 FROM a JOIN b JOIN c JOIN d ON 1 MATCH_CONDITION (e >= f)",
		"SELECT 1 FROM b, LATERAL c",
		"SELECT 1 FROM b, LATERAL TABLE(f(1))",
		"SELECT 1 FROM b, LATERAL LATERAL f(1)",
	)
}

func TestTableQuery_AsServer(t *testing.T) {
	sql := `TABLE a.b."c" AT (OFFSET => -1) ORDER BY 1 LIMIT 2`
	stmt := requireStmt[*ast.SelectStmt](t, sql)
	ref, ok := stmt.From[0].(*ast.TableRef)
	if !stmt.Table || !ok || ref.Name.String() != `a.b."c"` || ref.TimeTravel == nil || len(stmt.OrderBy) != 1 || stmt.Limit == nil {
		t.Errorf("%q: %+v", sql, stmt)
	}
	if stmt.Loc != (ast.Loc{Start: 0, End: len(sql)}) || ref.Loc != (ast.Loc{Start: 6, End: 31}) {
		t.Errorf("%q: query at %+v, table at %+v", sql, stmt.Loc, ref.Loc)
	}
	for _, sql := range []string{
		"TABLE IDENTIFIER('a')",
		"TABLE a UNION TABLE b",
		"(TABLE a) UNION (TABLE b) LIMIT 1",
		"WITH a AS (TABLE b) TABLE a",
		"SELECT * FROM (TABLE a) b, LATERAL (TABLE c)",
		"SELECT * FROM (TABLE(f(1)) b JOIN c ON 1)",
		"SELECT f(TABLE a), (TABLE a), 1 IN (TABLE a), EXISTS (TABLE a), 1 = ALL (TABLE a)",
		"SELECT * FROM TABLE(f(TABLE a))",
		"SELECT * FROM TABLE(f(TABLE (a)))",
		"INSERT INTO a (TABLE b)",
		"INSERT INTO a (b) TABLE c",
		"MERGE INTO a USING (TABLE b) c ON 1 WHEN MATCHED THEN DELETE",
		"CREATE VIEW a AS TABLE b",
		"CREATE TABLE a AS (TABLE b)",
		"CREATE TASK a AS TABLE b",
		"COPY INTO @s FROM (TABLE a)",
		"CALL f(TABLE a)",
		"EXPLAIN TABLE a",
		"TABLE a ->> SELECT 1",
		"DECLARE c CURSOR FOR TABLE a; BEGIN RETURN 1; END",
	} {
		mustParseOne(t, sql)
	}
	requireParseErrors(t,
		"TABLE",
		"TABLE (a)",
		"TABLE VALUES",
		"TABLE a b",
		"TABLE a, b",
		"TABLE a WHERE 1",
		"TABLE a JOIN b",
		"TABLE a SAMPLE (1)",
		"SELECT TABLE a",
		"SELECT f(1, TABLE a)",
		"SELECT * FROM TABLE a",
	)
}

func TestSpread_AsServer(t *testing.T) {
	call, ok := requireStmt[*ast.SelectStmt](t, "SELECT f(1, **a)").Targets[0].Expr.(*ast.FuncCallExpr)
	if !ok || len(call.Args) != 2 {
		t.Fatalf("call: %+v", call)
	}
	spread, ok := call.Args[1].(*ast.UnaryExpr)
	if !ok || spread.Op != ast.UnarySpread || spread.Loc != (ast.Loc{Start: 12, End: 15}) {
		t.Errorf("argument: %+v", call.Args[1])
	}
	for _, sql := range []string{
		"SELECT **a, [**b, 1], 1 IN (**c), (1, **d)",
		"SELECT 1 LIKE ANY (**a), f(*, **b)",
		"SELECT * FROM VALUES (**a)",
		"CALL f(**a)",
	} {
		mustParseOne(t, sql)
	}
	requireParseErrors(t, "SELECT f(* * a)", "SELECT a **b", "SELECT ***", "SELECT {**a}")
}

func TestCalls_AsServer(t *testing.T) {
	for _, sql := range []string{
		"SELECT DATE_PART(YEAR FROM a), DATE_PART(f(1), a), DATE_PART",
		`SELECT EXTRACT("DAY" FROM a), EXTRACT(DAY, a)`,
		"SELECT POSITION(a IN b), POSITION(a, b, c)",
		"SELECT ROW(1, 2) = ROW(3, 4)",
		"SELECT {'a': 1, $$b$$: 2}",
		"SELECT 1 LIKE ANY (a), NOT 1 LIKE ANY (a)",
		"SELECT * FROM a SAMPLE ($x ROWS) SEED (1)",
	} {
		mustParseOne(t, sql)
	}
	requireParseErrors(t,
		"SELECT DATE_PART()",
		"SELECT DATE_PART(1)",
		"SELECT DATE_PART(1, 2, 3)",
		"SELECT DATE_PART('DAY' FROM a)",
		"SELECT EXTRACT(DISTINCT a, b)",
		"SELECT EXTRACT(a => 1, b => 2)",
		"SELECT POSITION(a)",
		"SELECT ROW",
		"SELECT ROW()",
		"SELECT {a: 1}",
		"SELECT 1 NOT LIKE ANY (a)",
		"SELECT * FROM a SAMPLE (1 + 1)",
		"SELECT * FROM a SAMPLE (1) SEED (-1)",
		"SELECT DATE 's'.c",
		"SELECT DATE X'01'",
		"SELECT * FROM a@b",
		"CALL f(1, SELECT 1)",
	)
}

// TestIdentifierArgument holds IDENTIFIER to the one constant or variable an
// account reads in it, except as a call of TABLE( ... ).
func TestIdentifierArgument(t *testing.T) {
	for _, arg := range []string{"'a'", "$$a$$", "1", "$x", "?", ":x", ":1"} {
		for _, sql := range []string{"SELECT IDENTIFIER(%s).*, IDENTIFIER(%[1]s), IDENTIFIER(%[1]s)(1) FROM t", "SELECT * FROM IDENTIFIER(%s)", "DROP TABLE IDENTIFIER(%s)"} {
			mustParseOne(t, fmt.Sprintf(sql, arg))
		}
	}
	for _, sql := range []string{"DROP TABLE IDENTIFIER(a.b.c)", "SELECT * FROM TABLE(IDENTIFIER('a' || 'b'))", `SELECT "IDENTIFIER"('a' || 'b')`} {
		mustParseOne(t, sql)
	}
	for _, arg := range []string{"'a' || 'b'", "('a')", "f('a')", "IDENTIFIER('a')", "-1", "1.5", "$1", ":x[0]", "'a'::string", "x'ab'", "'a', 'b'", "*"} {
		requireParseErrors(t,
			"SELECT IDENTIFIER("+arg+").* FROM t",
			"SELECT IDENTIFIER("+arg+") FROM t")
	}
	requireParseErrors(t,
		"SELECT IDENTIFIER('a').b.* FROM t",
		"SELECT * FROM IDENTIFIER('a').b",
		"SELECT * FROM IDENTIFIER('a' || 'b')",
		"COPY INTO t FROM IDENTIFIER(a)",
		"DROP TABLE IDENTIFIER(a.b.c.d)")
}
