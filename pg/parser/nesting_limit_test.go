package parser

import (
	"errors"
	"strings"
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// raiseNestingLimit lifts maxNestingDepth for a test that nests deeper on
// purpose, and restores it when the test ends.
func raiseNestingLimit(t *testing.T) {
	saved := maxNestingDepth
	maxNestingDepth = 1 << 20
	t.Cleanup(func() { maxNestingDepth = saved })
}

func nest(n int, open, mid, closing string) string {
	return strings.Repeat(open, n) + mid + strings.Repeat(closing, n)
}

// nestingShapes are the constructs the parser descends into recursively,
// n levels deep.
var nestingShapes = []struct {
	name string
	sql  func(n int) string
}{
	{"parenthesized expression", func(n int) string { return "SELECT " + nest(n, "(", "1", ")") }},
	{"unary minus", func(n int) string { return "SELECT " + strings.Repeat("- ", n) + "1" }},
	{"NOT", func(n int) string { return "SELECT " + strings.Repeat("NOT ", n) + "true" }},
	{"right-deep operators", func(n int) string { return "SELECT " + nest(n, "1 + (", "1", ")") }},
	{"function call", func(n int) string { return "SELECT " + nest(n, "f(", "1", ")") }},
	{"CAST", func(n int) string { return "SELECT " + nest(n, "CAST(", "1", " AS int)") }},
	{"CASE", func(n int) string { return "SELECT " + nest(n, "CASE WHEN ", "true", " THEN 1 END") }},
	{"ARRAY", func(n int) string { return "SELECT " + nest(n, "ARRAY[", "1", "]") }},
	{"ROW", func(n int) string { return "SELECT " + nest(n, "ROW(", "1", ")") }},
	{"b_expr", func(n int) string { return "CREATE TABLE t (c int DEFAULT " + nest(n, "(", "1", ")") + ")" }},
	{"scalar subquery", func(n int) string { return nest(n, "SELECT (", "SELECT 1", ")") }},
	{"EXISTS", func(n int) string { return nest(n, "SELECT 1 WHERE EXISTS (", "SELECT 1", ")") }},
	{"IN subquery", func(n int) string { return nest(n, "SELECT 1 WHERE 1 IN (", "SELECT 1", ")") }},
	{"derived table", func(n int) string { return nest(n, "SELECT * FROM (", "SELECT 1", ") x") }},
	{"join group", func(n int) string { return "SELECT * FROM " + nest(n, "(t JOIN ", "t", " ON true)") }},
	{"parenthesized select", func(n int) string { return nest(n, "(", "SELECT 1", ")") }},
	{"set operation operand", func(n int) string { return nest(n, "SELECT 1 UNION (", "SELECT 1", ")") }},
	{"CTE", func(n int) string { return nest(n, "WITH c AS (", "SELECT 1", ") SELECT * FROM c") }},
	{"GROUP BY grouping sets", func(n int) string { return "SELECT 1 GROUP BY " + nest(n, "GROUPING SETS (", "a", ")") }},
	{"JSON_TABLE nested columns", func(n int) string {
		return "SELECT * FROM JSON_TABLE('{}', '$' COLUMNS (" + nest(n, "NESTED PATH '$' COLUMNS (", "a int", ")") + "))"
	}},
	{"unclosed parentheses", func(n int) string { return "SELECT " + strings.Repeat("(", n) }},
	{"unclosed subqueries", func(n int) string { return strings.Repeat("SELECT (", n) }},
	{"unclosed join groups", func(n int) string { return "SELECT * FROM " + strings.Repeat("(", n) }},
}

// TestNestingLimit: every construct the parser descends into recursively
// stops at maxNestingDepth with an error instead of overflowing the Go stack,
// which killed the process: a few hundred kilobytes of '(' were enough. The
// same constructs nested 1,000 deep still parse.
func TestNestingLimit(t *testing.T) {
	for _, tc := range nestingShapes {
		if _, err := Parse(tc.sql(1000)); err != nil && !strings.HasPrefix(tc.name, "unclosed") {
			t.Errorf("%s: 1,000 levels: %v", tc.name, err)
		}
		for _, n := range []int{maxNestingDepth + 1, 200000} {
			_, err := Parse(tc.sql(n))
			var pe *ParseError
			if !errors.As(err, &pe) || pe.Code != "54001" {
				t.Errorf("%s: %d levels: err = %v, want the nesting error", tc.name, n, err)
			}
		}
	}
}

// TestLexerLoopsOverCommentsAndStrings: the lexer moved from a comment or a
// string piece to the next token by calling itself, one call per comment, so
// a long script of comments overflowed the stack.
func TestLexerLoopsOverCommentsAndStrings(t *testing.T) {
	for name, sql := range map[string]string{
		"block comments":      "SELECT 1 " + strings.Repeat("/* c */ ", 2000000),
		"line comments":       "SELECT 1 " + strings.Repeat("-- c\n", 2000000),
		"string continuation": "SELECT 'a'" + strings.Repeat("\n'a'", 2000000),
	} {
		if _, err := Parse(sql); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// treeHeight returns how many nodes deep the tree under root is.
func treeHeight(root nodes.Node) int {
	lo, hi := 1, 1
	for treeHeightExceeds(root, hi) {
		lo, hi = hi+1, hi*2
	}
	for lo < hi {
		mid := (lo + hi) / 2
		if treeHeightExceeds(root, mid) {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return lo
}

// TestTreeHeightCountsLists: a List is a level of the tree, and each of its
// items a level below it, whether the walk starts at the List or reaches it
// from the node holding it.
func TestTreeHeightCountsLists(t *testing.T) {
	inner := &nodes.List{Items: []nodes.Node{&nodes.String{Str: "a"}}}
	if h := treeHeight(&nodes.List{Items: []nodes.Node{inner}}); h != 3 {
		t.Errorf("nested lists: tree %d deep, want 3", h)
	}
	if h := treeHeight(&nodes.ResTarget{Indirection: inner}); h != 3 {
		t.Errorf("list in a node: tree %d deep, want 3", h)
	}
}

// chainShapes build left-deep chains of n terms: the parser builds each with
// a loop, so only the tree, not the parse, gets deep.
var chainShapes = []struct {
	name string
	sql  func(n int) string
}{
	{"sum", func(n int) string { return "SELECT " + strings.Repeat("1+", n) + "1" }},
	{"concatenation", func(n int) string { return "SELECT " + strings.Repeat("'a'||", n) + "'a'" }},
	{"casts", func(n int) string { return "SELECT 1" + strings.Repeat("::int", n) }},
	{"IS NULL", func(n int) string { return "SELECT a" + strings.Repeat(" IS NULL", n) }},
	{"UNION ALL", func(n int) string { return strings.Repeat("SELECT 1 UNION ALL ", n) + "SELECT 1" }},
	{"joins", func(n int) string { return "SELECT * FROM t" + strings.Repeat(" JOIN t ON true", n) }},
}

// TestTreeHeightLimit: a left-deep chain longer than maxTreeHeight is
// rejected, because every consumer that walks the tree recursively would
// overflow the stack on it (the catalog did at three million terms). A
// chain within the limit still parses.
func TestTreeHeightLimit(t *testing.T) {
	for _, tc := range chainShapes {
		if _, err := Parse(tc.sql(maxTreeHeight / 4)); err != nil {
			t.Errorf("%s: %d terms: %v", tc.name, maxTreeHeight/4, err)
		}
		_, err := Parse(tc.sql(maxTreeHeight + 1))
		var pe *ParseError
		if !errors.As(err, &pe) || pe.Code != "54001" || pe.Position != 0 {
			t.Errorf("%s: %d terms: err = %v, want the nesting error at the statement", tc.name, maxTreeHeight+1, err)
		}
	}
}

// TestSubscriptsAreOneList: a column's subscripts are one indirection list
// (gram.y makeColumnRef), not a chain, so a run of them longer than
// maxTreeHeight parses, as PostgreSQL parses it, into one A_Indirection
// whose height does not grow with the run.
func TestSubscriptsAreOneList(t *testing.T) {
	n := maxTreeHeight + 1
	list, err := Parse("SELECT a" + strings.Repeat("[1]", n) + ".f")
	if err != nil {
		t.Fatalf("%d subscripts: %v", n, err)
	}
	sel := list.Items[0].(*nodes.RawStmt).Stmt.(*nodes.SelectStmt)
	ind, ok := sel.TargetList.Items[0].(*nodes.ResTarget).Val.(*nodes.A_Indirection)
	if !ok {
		t.Fatalf("target is %T, want *A_Indirection", sel.TargetList.Items[0].(*nodes.ResTarget).Val)
	}
	if got := len(ind.Indirection.Items); got != n+1 {
		t.Errorf("indirection holds %d items, want %d subscripts and the field", got, n+1)
	}
	if h := treeHeight(list.Items[0]); h > 16 {
		t.Errorf("tree %d deep, want the subscripts side by side", h)
	}
}

// TestBoolChainsAreOneNode: a chain of ANDs or of ORs is one BoolExpr
// (gram.y makeAndExpr, makeOrExpr), a parenthesized link of it included, so
// a chain longer than maxTreeHeight parses, as PostgreSQL parses it, into a
// node whose height does not grow with the chain. A chain inside a right
// operand stays a node of its own.
func TestBoolChainsAreOneNode(t *testing.T) {
	n := maxTreeHeight + 1
	for _, op := range []string{"AND", "OR"} {
		list, err := Parse("SELECT 1 WHERE " + strings.Repeat("a "+op+" ", n) + "a")
		if err != nil {
			t.Fatalf("%s: %d terms: %v", op, n+1, err)
		}
		where, ok := list.Items[0].(*nodes.RawStmt).Stmt.(*nodes.SelectStmt).WhereClause.(*nodes.BoolExpr)
		if !ok {
			t.Fatalf("%s: WHERE is not a BoolExpr", op)
		}
		if got := len(where.Args.Items); got != n+1 {
			t.Errorf("%s: BoolExpr holds %d arguments, want %d", op, got, n+1)
		}
		if h := treeHeight(list.Items[0]); h > 16 {
			t.Errorf("%s: tree %d deep, want the terms side by side", op, h)
		}
	}
	for sql, want := range map[string]string{
		"SELECT 1 WHERE (a AND b) AND c": "AND(a, b, c)",
		"SELECT 1 WHERE a AND (b AND c)": "AND(a, AND(b, c))",
		"SELECT 1 WHERE a OR b AND c":    "OR(a, AND(b, c))",
		"SELECT 1 WHERE a AND b OR c":    "OR(AND(a, b), c)",
	} {
		list, err := Parse(sql)
		if err != nil {
			t.Fatalf("%s: %v", sql, err)
		}
		if got := boolShape(list.Items[0].(*nodes.RawStmt).Stmt.(*nodes.SelectStmt).WhereClause); got != want {
			t.Errorf("%s: %s, want %s", sql, got, want)
		}
		where := list.Items[0].(*nodes.RawStmt).Stmt.(*nodes.SelectStmt).WhereClause.(*nodes.BoolExpr)
		if loc := where.GetLoc(); loc.Start != len("SELECT 1 WHERE ") || loc.End != len(sql) {
			t.Errorf("%s: BoolExpr at %d-%d, want %d-%d", sql, loc.Start, loc.End, len("SELECT 1 WHERE "), len(sql))
		}
	}
}

// boolShape writes the AND and OR nodes of an expression of column names.
func boolShape(n nodes.Node) string {
	switch v := n.(type) {
	case *nodes.BoolExpr:
		op := map[nodes.BoolExprType]string{nodes.AND_EXPR: "AND", nodes.OR_EXPR: "OR", nodes.NOT_EXPR: "NOT"}[v.Boolop]
		args := make([]string, len(v.Args.Items))
		for i, a := range v.Args.Items {
			args[i] = boolShape(a)
		}
		return op + "(" + strings.Join(args, ", ") + ")"
	case *nodes.ColumnRef:
		return v.Fields.Items[0].(*nodes.String).Str
	}
	return "?"
}

// TestTreeHeightPerByte: treeTooHigh skips statements shorter than
// maxTreeHeight/16 bytes, on the ground that no construct adds more than 16
// levels of tree per byte of text. Check that across the recursive
// constructs and the chains.
func TestTreeHeightPerByte(t *testing.T) {
	check := func(name, sql string) {
		list, err := Parse(sql)
		if err != nil || len(list.Items) == 0 {
			return
		}
		if h := treeHeight(list.Items[0]); h > 16*len(sql) {
			t.Errorf("%s: tree %d deep from %d bytes", name, h, len(sql))
		}
	}
	for _, tc := range nestingShapes {
		check(tc.name, tc.sql(1000))
	}
	for _, tc := range chainShapes {
		check(tc.name, tc.sql(1000))
	}
}
