package parser

import (
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/trino/ast"
)

func inspected(t *testing.T, sql string, under func(node any) bool) []string {
	t.Helper()
	file, err := Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	var nodes []string
	Inspect(file, func(node any) bool {
		text := strings.TrimPrefix(strings.TrimPrefix(fmt.Sprintf("%T", node), "*parser."), "*ast.")
		if ident, ok := node.(*ast.Identifier); ok {
			text += " " + ident.Value
		}
		nodes = append(nodes, text)
		return under(node)
	})
	return nodes
}

// TestInspect holds Inspect to visiting a node before those under it, in the
// order of the text, the bodies of subqueries among them, and to stopping
// where visit says.
func TestInspect(t *testing.T) {
	const sql = "SELECT a FROM t WHERE b IN (SELECT c FROM u)"
	all := inspected(t, sql, func(any) bool { return true })
	var identifiers []string
	for _, node := range all {
		if name, ok := strings.CutPrefix(node, "Identifier "); ok {
			identifiers = append(identifiers, name)
		}
	}
	if want := []string{"a", "t", "b", "c", "u"}; !slices.Equal(identifiers, want) {
		t.Errorf("identifiers are %v, want %v; all nodes: %v", identifiers, want, all)
	}
	if all[0] != "File" {
		t.Errorf("the first node is %s, want the root", all[0])
	}
	outer := inspected(t, sql, func(node any) bool {
		_, isSubquery := node.(*SubqueryExpr)
		return !isSubquery
	})
	if slices.Contains(outer, "Identifier c") || !slices.Contains(outer, "Identifier b") || !slices.Contains(outer, "SubqueryExpr") {
		t.Errorf("without the subquery the nodes are %v", outer)
	}
}

// TestInspectRoots holds Inspect to taking a node, a slice of nodes, a struct
// an interface holds, and nothing.
func TestInspectRoots(t *testing.T) {
	name := &ast.Identifier{Value: "x"}
	for _, tc := range []struct {
		root any
		want int
	}{
		{nil, 0},
		{(*ast.Identifier)(nil), 0},
		{Expr(nil), 0},
		{[]Expr(nil), 0},
		{name, 1},
		{*name, 1},
		{[]*ast.Identifier{name, nil, name}, 2},
		{[][]ast.Identifier{{*name}, {*name, *name}}, 3},
	} {
		count := 0
		Inspect(tc.root, func(node any) bool {
			if kind := reflect.TypeOf(node).Kind(); kind != reflect.Pointer {
				t.Errorf("visit got a %s, want a pointer", kind)
			}
			count++
			return true
		})
		if count != tc.want {
			t.Errorf("Inspect(%#v) visits %d nodes, want %d", tc.root, count, tc.want)
		}
	}
}

// TestInspectReachesEveryLevel holds Inspect to walking a tree deeper than the
// Go stack would take.
func TestInspectReachesEveryLevel(t *testing.T) {
	const depth = 1 << 20
	var expr Expr = &Literal{}
	for range depth {
		expr = &ParenExpr{Expr: expr}
	}
	count := 0
	Inspect(expr, func(any) bool { count++; return true })
	if count != depth+1 {
		t.Errorf("visited %d nodes, want %d", count, depth+1)
	}
}

// TestInspectChildren compares the generated edges with the fields the
// height check sees. Comparing addresses also catches copies of slice items.
func TestInspectChildren(t *testing.T) {
	corpus, err := compat.ReadFile(filepath.Join("testdata", "compat.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	var got, want []any
	for _, row := range corpus.Rows {
		file, err := Parse(row.Statement)
		if err != nil {
			file = ParseBestEffort(row.Statement).File
		}
		Inspect(file, func(node any) bool {
			v := reflect.ValueOf(node).Elem()
			want = want[:0]
			for _, i := range treeChildFields(v.Type()) {
				eachTreeNode(v.Field(i), func(child reflect.Value) { want = append(want, child.Addr().Interface()) })
			}
			got = appendChildren(got[:0], node)
			if !slices.Equal(got, want) {
				t.Fatalf("%q: children of %T = %v, want %v", row.Statement, node, got, want)
			}
			return true
		})
	}
}

func TestInspectInterfaceChildren(t *testing.T) {
	file := &ast.File{Stmts: []ast.Node{nil, (*QueryStmt)(nil), ast.Loc{}, ast.Identifier{Value: "x"}}}
	var seen []string
	Inspect(file, func(node any) bool {
		seen = append(seen, fmt.Sprintf("%T", node))
		return true
	})
	if !slices.Equal(seen, []string{"*ast.File", "*ast.Identifier"}) {
		t.Fatalf("visited %v", seen)
	}
}
