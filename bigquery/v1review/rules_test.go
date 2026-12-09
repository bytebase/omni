package v1review

import (
	"maps"
	"slices"
	"testing"

	"github.com/bytebase/omni/bigquery/ast"
	"github.com/bytebase/omni/bigquery/parser"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

func TestEngineRules(t *testing.T) {
	want := []string{
		"STATEMENT_WHERE_REQUIRE_UPDATE_DELETE",
	}
	if got := slices.Sorted(maps.Keys(Engine.Rules())); !slices.Equal(got, want) {
		t.Errorf("rules = %q, want %q", got, want)
	}

	sql := "UPDATE t SET a = 1;"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	nodes := []ast.Node(list.Stmts)
	in := &v1review.Input[ast.Node]{Nodes: nodes, Request: v1review.Request{Type: "STATEMENT_WHERE_REQUIRE_UPDATE_DELETE", Payload: v1review.Payload{}}}
	for _, node := range nodes {
		in.Statements = append(in.Statements, v1review.Statement[ast.Node]{Node: node, Text: sql, BaseLine: 2, Start: &v1review.Position{Line: 3, Column: 1}})
	}
	got, err := Engine.Rules()["STATEMENT_WHERE_REQUIRE_UPDATE_DELETE"](in)
	if err != nil {
		t.Fatal(err)
	}
	wantAdvice := []v1review.Advice{{Code: code.StatementNoWhere, Content: "WHERE clause is required for UPDATE statement.", Start: &v1review.Position{Line: 3}}}
	if !slices.EqualFunc(got, wantAdvice, sameAdvice) {
		t.Errorf("advice = %+v, want %+v", got, wantAdvice)
	}
}

func sameAdvice(a, b v1review.Advice) bool {
	return a.Code == b.Code && a.Title == b.Title && a.Content == b.Content && a.Warning == b.Warning &&
		(a.Start == nil) == (b.Start == nil) && (a.Start == nil || *a.Start == *b.Start)
}
