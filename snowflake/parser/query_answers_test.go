package parser

import (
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
		"SELECT 1 FROM b, LATERAL c",
		"SELECT 1 FROM b, LATERAL TABLE(f(1))",
		"SELECT 1 FROM b, LATERAL LATERAL f(1)",
	)
}
