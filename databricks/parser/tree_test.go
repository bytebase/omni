package parser

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/databricks/ast"
	"github.com/bytebase/omni/enginetest/astdump"
	"github.com/bytebase/omni/enginetest/compat"
)

// TestTreesOfTheCorpus checks the tree of every query of the corpus: a node
// starts and ends with a token, inside its parent, and the tree holds every
// table and function Parse names, but in a table's version, a watermark and what
// IDENTIFIER computes, which it leaves out.
func TestTreesOfTheCorpus(t *testing.T) {
	file, err := compat.ReadFile("testdata/compat.tsv")
	if err != nil {
		t.Fatal(err)
	}
	queries := 0
	for _, row := range file.Rows {
		result, err := Parse(row.Statement)
		if err != nil || len(result.Statements) != 1 {
			continue
		}
		stmt, ok := result.Statements[0].(*ParsedStmt)
		if !ok || stmt.Query == nil {
			continue
		}
		queries++
		toks, err := lex(row.Statement)
		if err != nil {
			t.Fatal(err)
		}
		starts, ends := map[int]bool{}, map[int]bool{}
		for _, tok := range toks {
			starts[tok.Start], ends[tok.End] = true, true
		}
		names := map[string]int{}
		var walk func(parent, node ast.Node)
		walk = func(parent, node ast.Node) {
			loc := node.GetLoc()
			if !starts[loc.Start] || !ends[loc.End] || loc.Start >= loc.End {
				t.Errorf("%s: %T at %v is no run of tokens", row.Statement, node, loc)
			}
			if in := ast.NodeLoc(parent); parent != nil && (loc.Start < in.Start || loc.End > in.End) {
				t.Errorf("%s: %T at %v is outside its %T at %v", row.Statement, node, loc, parent, in)
			}
			switch n := node.(type) {
			case *ast.Table:
				names["table "+strings.Join(n.Name, ".")]++
			case *ast.TableFunction:
				names["function "+strings.Join(n.Name, ".")]++
			case *ast.LateralView:
				names["function "+strings.Join(n.Function, ".")]++
			case *ast.Call:
				names["function "+strings.Join(n.Name, ".")]++
			}
			ast.Inspect(node, func(child ast.Node) bool {
				if child == node {
					return true
				}
				if child != nil {
					walk(node, child)
				}
				return false
			})
		}
		walk(nil, stmt.Query)
		for _, ref := range result.Names {
			if before := strings.ToUpper(row.Statement[:ref.Loc.Start]); ref.Parts == nil ||
				strings.Contains(before, " AS OF ") || strings.Contains(before, " CHANGES FROM ") || strings.Contains(before, " WATERMARK ") || strings.HasSuffix(before, "IDENTIFIER(") {
				continue // a name that is computed, or part of what the tree leaves out
			}
			kind := "table "
			if ref.Kind == NameFunction {
				kind = "function "
			}
			name := kind + strings.Join(ref.Parts, ".")
			if names[name]--; names[name] < 0 {
				t.Errorf("%s: the tree has no %s at %v", row.Statement, name, ref.Loc)
			}
		}
	}
	if queries < 1000 {
		t.Errorf("read %d queries", queries)
	}
}

func parseQueryTree(t *testing.T, sql string) *ast.Query {
	t.Helper()
	result, err := Parse(sql)
	if err != nil {
		t.Fatalf("%.80s: %v", sql, err)
	}
	return result.Statements[0].(*ParsedStmt).Query
}

// TestTreeShapes: what binds to what, where the text alone does not say.
func TestTreeShapes(t *testing.T) {
	body := func(shape string) string { return "{Query :Body " + shape + "}" }
	from := func(shape string) string {
		return body("{Select :Items ({NamedExpr :Expr {Star}}) :From " + shape + "}")
	}
	expr := func(shape string) string { return body("{Select :Items ({NamedExpr :Expr " + shape + "})}") }
	for sql, want := range map[string]string{
		// INTERSECT binds tighter than the other set operations (SqlBaseParser.g4 queryTerm).
		"TABLE a UNION TABLE b INTERSECT TABLE c INTERSECT TABLE d MINUS TABLE e": body(`{SetOperation :Op "EXCEPT" :Left {SetOperation :Op "UNION" :Left {Table :Name ("a")} :Right ` +
			`{SetOperation :Op "INTERSECT" :Left {SetOperation :Op "INTERSECT" :Left {Table :Name ("b")} :Right {Table :Name ("c")}} :Right {Table :Name ("d")}}} :Right {Table :Name ("e")}}`),
		// A pipe takes all that comes before it.
		"TABLE a UNION ALL TABLE b |> WHERE x INTERSECT TABLE c": body(`{SetOperation :Op "INTERSECT" :Left {Pipe :Input {SetOperation :Op "UNION" :All true :Left {Table :Name ("a")} :Right {Table :Name ("b")}} ` +
			`:Stage {Where :Cond {ColumnRef :Parts ("x")}}} :Right {Table :Name ("c")}}`),
		// A relation after a comma joins what precedes it before its own joins
		// and pivots apply (AstBuilder.visitFromClause).
		"SELECT * FROM a, b JOIN c PIVOT (f(v) FOR k IN (1 AS one))": from(`{Pivot :Input {Join :Kind "INNER" :Left {Join :Kind "CROSS" :Left {Table :Name ("a")} :Right {Table :Name ("b")}} :Right {Table :Name ("c")}} ` +
			`:Aggregates ({NamedExpr :Expr {Call :Name ("f") :Args ({ColumnRef :Parts ("v")})}}) :For ({ColumnRef :Parts ("k")}) :In ({NamedExpr :Expr {Literal} :Alias "one"})}`),
		"SELECT * FROM a GAP FILL (ORDER BY t BIN WIDTH 1 MAX GAP 2 FILL (b NULL, c CONSTANT f()) IS_GENERATED) AS g": from(`{GapFill :Input {Table :Name ("a")} :OrderBy {ColumnRef :Parts ("t")} :Bins ({Literal} {Literal}) ` +
			`:Fill ({GapFillColumn :Column {ColumnRef :Parts ("b")}} {GapFillColumn :Column {ColumnRef :Parts ("c")} :Constant {Call :Name ("f")}}) :IsGenerated "is_generated" :Alias {TableAlias :Name "g"}}`),
		"SELECT * FROM JSON_TABLE(a, '$' COLUMNS (n FOR ORDINALITY, b INT))": from(`{TableFunction :Name ("JSON_TABLE") :Args ({ColumnRef :Parts ("a")} {Literal}) :Columns ({TypedName :Name "n" :Type "BIGINT"} {TypedName :Name "b" :Type "INT"})}`),
		"SELECT JSON_VALUE(a, '$' RETURNING INT DEFAULT 1 ON EMPTY NULL ON ERROR)": expr(`{Call :Name ("JSON_VALUE") :Args ({ColumnRef :Parts ("a")} {Literal} {Keyword :Word "RETURNING INT"} ` +
			`{Keyword :Word "DEFAULT"} {Literal} {Keyword :Word "ON EMPTY"})}`),
		"SELECT * FROM (a JOIN b USING (`x y`)) AS d(e)": from(`{Alias :Input {Join :Kind "INNER" :Left {Table :Name ("a")} :Right {Table :Name ("b")} :Using ("x y")} :Alias {TableAlias :Name "d" :Columns ("e")}}`),
		// TABLE and STREAM wrap what they read.
		"SELECT * FROM STREAM(a.b) s, TABLE(f(1))": from(`{Join :Kind "CROSS" :Left {Table :Name ("a" "b") :Alias {TableAlias :Name "s"}} :Right {TableFunction :Name ("f") :Args ({Literal})}}`),
		"SELECT * FROM IDENTIFIER('a.b')":          from(`{Table :Name ("a" "b")}`),
		"SELECT a.b.c":                             expr(`{ColumnRef :Parts ("a" "b" "c")}`),
		"SELECT f(a).b[c]":                         expr(`{Field :Expr {Field :Expr {Call :Name ("f") :Args ({ColumnRef :Parts ("a")})} :Name "b"} :Index {ColumnRef :Parts ("c")}}`),
		"SELECT a:b.c::int":                        expr(`{Cast :Expr {Path :Expr {ColumnRef :Parts ("a")} :Name "c"} :Type "int"}`),
		"SELECT NOT a = b OR c AND d":              expr(`{Operation :Op "OR" :Args ({Operation :Op "NOT" :Args ({Operation :Op "=" :Args ({ColumnRef :Parts ("a")} {ColumnRef :Parts ("b")})})} {Operation :Op "AND" :Args ({ColumnRef :Parts ("c")} {ColumnRef :Parts ("d")})})}`),
		"SELECT a - b * c - d":                     expr(`{Operation :Op "-" :Args ({Operation :Op "-" :Args ({ColumnRef :Parts ("a")} {Operation :Op "*" :Args ({ColumnRef :Parts ("b")} {ColumnRef :Parts ("c")})})} {ColumnRef :Parts ("d")})}`),
		"SELECT (x, `y`) -> x":                     expr(`{Lambda :Params ("x" "y") :Body {ColumnRef :Parts ("x")}}`),
	} {
		if got := astdump.Shape(parseQueryTree(t, sql)); got != want {
			t.Errorf("%s:\n got %s\nwant %s", sql, got, want)
		}
	}
}

// chains are the constructs a loop parses, each term a level of the tree.
var chains = map[string]func(n int) string{
	"addition":     func(n int) string { return "SELECT 1" + strings.Repeat("+1", n) },
	"or":           func(n int) string { return "SELECT a" + strings.Repeat(" OR a", n) },
	"field":        func(n int) string { return "SELECT f(1)" + strings.Repeat(".a", n) },
	"cast":         func(n int) string { return "SELECT 1" + strings.Repeat("::int", n) },
	"union":        func(n int) string { return "TABLE a" + strings.Repeat(" UNION TABLE a", n) },
	"pipe":         func(n int) string { return "TABLE a" + strings.Repeat("|>AS a", n) },
	"join":         func(n int) string { return "SELECT 1 FROM a" + strings.Repeat(" JOIN a", n) },
	"comma":        func(n int) string { return "SELECT 1 FROM a" + strings.Repeat(",a", n) },
	"lateral view": func(n int) string { return "SELECT 1 FROM a" + strings.Repeat(" LATERAL VIEW f() a", n) },
}

// TestTreeHeight: treeTooHigh skips a query shorter than maxTreeHeight/16 bytes,
// on the ground that no construct adds more than 16 levels per byte. Hold that
// for the chains and the constructs that nest, and hold the limit itself.
func TestTreeHeight(t *testing.T) {
	const n = 500
	nested := map[string]string{
		"parentheses":   "SELECT " + strings.Repeat("(", n) + "1" + strings.Repeat(")", n),
		"not":           "SELECT " + strings.Repeat("!", n) + "a",
		"call":          "SELECT " + strings.Repeat("f(", n) + strings.Repeat(")", n),
		"subquery":      strings.Repeat("SELECT(", n) + "SELECT 1" + strings.Repeat(")", n),
		"from subquery": strings.Repeat("SELECT*FROM(", n) + "TABLE a" + strings.Repeat(")", n),
		"cte":           strings.Repeat("WITH a AS(", n) + "TABLE a" + strings.Repeat(")TABLE a", n),
	}
	for name, sql := range nested {
		if treeHeightExceeds(parseQueryTree(t, sql), 16*len(sql)) {
			t.Errorf("%s: more than 16 levels per byte", name)
		}
	}
	for name, chain := range chains {
		sql := chain(n)
		q := parseQueryTree(t, sql)
		if !treeHeightExceeds(q, n) || treeHeightExceeds(q, 16*len(sql)) {
			t.Errorf("%s: the tree does not grow with the chain, or by more than 16 levels per byte", name)
		}
	}
	for _, name := range []string{"addition", "comma"} {
		if _, err := Parse(chains[name](maxTreeHeight)); err == nil || !strings.Contains(err.Error(), nestingErrorMessage) {
			t.Errorf("%s: a chain of %d terms: %v, want the nesting error", name, maxTreeHeight, err)
		}
		if _, err := Parse(chains[name](maxTreeHeight - 100)); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
