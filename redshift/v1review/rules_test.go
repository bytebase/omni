package v1review

import (
	"maps"
	"slices"
	"testing"

	"github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/parser"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

func TestEngineRules(t *testing.T) {
	want := []string{
		"TABLE_DROP_NAMING_CONVENTION",
	}
	if got := slices.Sorted(maps.Keys(Engine.Rules())); !slices.Equal(got, want) {
		t.Errorf("rules = %q, want %q", got, want)
	}

	sql := "DROP TABLE t;"
	list, err := parser.Parse(sql)
	if err != nil {
		t.Fatal(err)
	}
	nodes := []ast.Node(list.Items)
	in := &v1review.Input[ast.Node]{Nodes: nodes, Request: v1review.Request{Type: "TABLE_DROP_NAMING_CONVENTION", Payload: v1review.Payload{Naming: &v1review.NamingPayload{Format: "_delete$"}}}}
	for _, node := range nodes {
		in.Statements = append(in.Statements, v1review.Statement[ast.Node]{Node: node, Text: sql, BaseLine: 2, Start: &v1review.Position{Line: 3, Column: 1}})
	}
	got, err := Engine.Rules()["TABLE_DROP_NAMING_CONVENTION"](in)
	if err != nil {
		t.Fatal(err)
	}
	wantAdvice := []v1review.Advice{{Code: code.TableDropNamingConventionMismatch, Content: "`t` mismatches drop table naming convention, naming format should be \"_delete$\"", Start: &v1review.Position{Line: 3, Column: 1}}}
	if !slices.EqualFunc(got, wantAdvice, sameAdvice) {
		t.Errorf("advice = %+v, want %+v", got, wantAdvice)
	}
}

func sameAdvice(a, b v1review.Advice) bool {
	return a.Code == b.Code && a.Title == b.Title && a.Content == b.Content && a.Warning == b.Warning &&
		(a.Start == nil) == (b.Start == nil) && (a.Start == nil || *a.Start == *b.Start)
}
