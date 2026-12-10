package v1reviewtest

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/engine"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/v1review"
	"github.com/bytebase/omni/v1review/code"
)

// fakeAnalysis splits a script on ';', each statement's node being its
// trimmed text. A statement "bad" is a syntax error and "oops" another error.
type fakeAnalysis struct{}

func (fakeAnalysis) Parse(script string) ([]analysis.ParsedStatement, error) {
	var list []analysis.ParsedStatement
	start := 0
	for i := 0; i <= len(script); i++ {
		if i < len(script) && script[i] != ';' {
			continue
		}
		end := min(i+1, len(script))
		text := strings.TrimSpace(strings.TrimSuffix(script[start:end], ";"))
		switch text {
		case "bad":
			return nil, &analysis.SyntaxError{Position: analysis.Position{Line: 1, Column: 2}, Message: "Syntax error near bad"}
		case "oops":
			return nil, errors.New("parser failed")
		}
		list = append(list, analysis.ParsedStatement{Statement: analysis.Statement{Start: start, End: end, Empty: text == ""}, Node: text})
		start = end
	}
	return list, nil
}

// WalkThrough adds a table per statement to the final schema.
func (fakeAnalysis) WalkThrough(_ context.Context, request analysis.WalkThroughRequest, statements []analysis.ParsedStatement) analysis.WalkThroughResult {
	m := request.Database.Metadata
	for _, s := range statements {
		m.Schemas[0].Tables = append(m.Schemas[0].Tables, &metadata.TableMetadata{Name: s.Text})
	}
	return analysis.WalkThroughResult{Database: &analysis.Database{Metadata: m, ObjectCaseSensitive: true}}
}

func fakeCorpus() Corpus[string] {
	e := v1review.NewEngine(v1review.EngineOptions[string]{})
	// FAKE advises each statement with what the rule saw, and warns on "warn".
	fake := func(in *v1review.Input[string]) ([]v1review.Advice, error) {
		var list []v1review.Advice
		for _, s := range in.Statements {
			if s.Node == "fail" {
				return nil, errors.New("rule failed")
			}
			list = append(list, v1review.Advice{
				Code:    code.Internal,
				Content: fmt.Sprintf("%s base=%d final=%d cs=%v db=%s", s.Node, s.BaseLine(), len(in.Final.Metadata.Schemas[0].Tables), in.Final.ObjectCaseSensitive, in.CurrentDatabase),
				Start:   s.Start,
				Warning: s.Node == "warn",
			})
		}
		return list, nil
	}
	e.AddRules(map[string]v1review.Rule[string]{"FAKE": fake})
	return Corpus[string]{
		Engine:      engine.MySQL,
		Rules:       e,
		Parser:      fakeAnalysis{},
		WalkThrough: fakeAnalysis{},
		Database: func() *metadata.DatabaseSchemaMetadata {
			return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{}}}
		},
		CurrentDatabase: "db",
	}
}

func TestRun(t *testing.T) {
	fakeCorpus().Run(t, []Rule{{Type: "FAKE"}})
}

func TestReview(t *testing.T) {
	c := fakeCorpus()
	for _, tc := range []struct {
		name   string
		rule   Rule
		script string
		want   []*Advice
	}{
		{name: "no statements", rule: Rule{Type: "FAKE"}, script: " ; "},
		{
			name: "error level keeps warnings and sorts by line then content", rule: Rule{Type: "FAKE", Error: true}, script: "z;\nwarn; b;\na;",
			want: []*Advice{
				{Status: 2, Code: 1, Title: "FAKE", Content: "warn base=0 final=4 cs=true db=db", StartPosition: &Position{Line: 1, Column: 3}},
				{Status: 3, Code: 1, Title: "FAKE", Content: "z base=0 final=4 cs=true db=db", StartPosition: &Position{Line: 1, Column: 1}},
				{Status: 3, Code: 1, Title: "FAKE", Content: "a base=1 final=4 cs=true db=db", StartPosition: &Position{Line: 2, Column: 9}},
				{Status: 3, Code: 1, Title: "FAKE", Content: "b base=1 final=4 cs=true db=db", StartPosition: &Position{Line: 2, Column: 6}},
			},
		},
		{
			name: "syntax error", rule: Rule{Type: "FAKE"}, script: "a; bad;",
			want: []*Advice{{Status: 3, Code: 201, Title: "Syntax error", Content: "Syntax error near bad", StartPosition: &Position{Line: 1, Column: 2}}},
		},
		{
			name: "other parse error", rule: Rule{Type: "FAKE"}, script: "oops",
			want: []*Advice{{Status: 3, Code: 1, Title: "Syntax error", Content: "parser failed"}},
		},
		{
			name: "rule error", rule: Rule{Type: "FAKE"}, script: "fail",
			want: []*Advice{{Status: 3, Code: 1, Title: "FAKE", Content: "Rule check failed: rule failed"}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := c.Review(tc.rule, tc.script); !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %s\nwant %s", dump(got), dump(tc.want))
			}
		})
	}

	t.Run("without walk-through the final schema is the original", func(t *testing.T) {
		c := fakeCorpus()
		c.WalkThrough = nil
		want := []*Advice{{Status: 2, Code: 1, Title: "FAKE", Content: "a base=0 final=0 cs=false db=db", StartPosition: &Position{Line: 1, Column: 1}}}
		if got := c.Review(Rule{Type: "FAKE"}, "a"); !reflect.DeepEqual(got, want) {
			t.Errorf("got %s\nwant %s", dump(got), dump(want))
		}
	})
}
