package v1review

import (
	"context"
	"reflect"
	"testing"
)

func TestEngineCheckRule(t *testing.T) {
	e := NewEngine(EngineOptions[int]{})
	var got []*Input[int]
	e.rules["RULE"] = func(in *Input[int]) ([]Advice, error) {
		got = append(got, in)
		return []Advice{{Content: "rule"}}, nil
	}
	e.rules["BOTH"] = func(*Input[int]) ([]Advice, error) { return []Advice{{Content: "rule"}}, nil }
	e.liveRules["BOTH"] = func(_ context.Context, _ *Input[int], live *Live) ([]Advice, error) {
		return []Advice{{Content: live.GhostDatabase}}, nil
	}
	var r Reviewer = e
	if !r.HasRule("RULE") || !r.HasRule("BOTH") || r.HasRule("NONE") {
		t.Fatal("HasRule does not report the engine's rules")
	}

	script := NewScript([]Statement[any]{
		{Node: 1, Text: "a", BaseLine: 2, Start: &Position{Line: 3, Column: 4}},
		{Node: "another engine's", Text: "b"},
		{Text: "empty"},
		{Node: 2, Text: "c"},
	})
	req := &Request{Type: "RULE", CurrentDatabase: "db"}
	for range 2 {
		advices, err := r.CheckRule(context.Background(), script, req, nil)
		if err != nil || !reflect.DeepEqual(advices, []Advice{{Content: "rule"}}) {
			t.Fatalf("CheckRule = %v, %v", advices, err)
		}
	}
	want := []Statement[int]{{Node: 1, Text: "a", BaseLine: 2, Start: &Position{Line: 3, Column: 4}}, {Node: 2, Text: "c"}}
	if !reflect.DeepEqual(got[0].Statements, want) || !reflect.DeepEqual(got[0].Nodes, []int{1, 2}) || got[0].CurrentDatabase != "db" {
		t.Fatalf("input = %+v", got[0])
	}
	if &got[0].Nodes[0] != &got[1].Nodes[0] {
		t.Fatal("the script's nodes were extracted again for the second rule")
	}

	advices, err := r.CheckRule(context.Background(), script, &Request{Type: "BOTH"}, &Live{GhostDatabase: "live"})
	if err != nil || !reflect.DeepEqual(advices, []Advice{{Content: "live"}}) {
		t.Fatalf("a live rule did not take precedence: %v, %v", advices, err)
	}
	if _, err := r.CheckRule(context.Background(), script, &Request{Type: "NONE"}, nil); err == nil {
		t.Fatal("CheckRule ran a rule the engine does not have")
	}
}
