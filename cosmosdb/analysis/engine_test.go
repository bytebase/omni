package analysis

import (
	"context"
	"errors"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/cosmosdb/parser"
	"github.com/bytebase/omni/document"
)

func TestEngineSplitStrict(t *testing.T) {
	if segments, err := Engine.SplitStrict(" \n\t"); segments != nil || err != nil {
		t.Fatalf("SplitStrict(blank) = %#v, %v", segments, err)
	}
	segments, err := Engine.SplitStrict("\n  SELECT 1 \n")
	want := []analysis.Statement{{Text: "SELECT 1", Start: 3, End: 11}}
	if err != nil || len(segments) != 1 || segments[0] != want[0] {
		t.Fatalf("SplitStrict = %+v, %v", segments, err)
	}
	var parseErr *parser.ParseError
	if _, err := Engine.SplitStrict("SELECT 1; SELECT 2"); !errors.As(err, &parseErr) {
		t.Fatalf("SplitStrict(two queries) error = %v", err)
	}
}

func TestEngineValidateQuery(t *testing.T) {
	for _, script := range []string{"", "SELECT * FROM c", "SELECT c.id FROM c WHERE c.a = 1"} {
		if readOnly, returnsData, err := Engine.ValidateQuery(script); err != nil || !readOnly || !returnsData {
			t.Fatalf("ValidateQuery(%q) = %v %v %v", script, readOnly, returnsData, err)
		}
	}
	readOnly, returnsData, err := Engine.ValidateQuery("SELECT FROM")
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) || readOnly || returnsData {
		t.Fatalf("ValidateQuery(invalid) = %v %v %v", readOnly, returnsData, err)
	}
}

func TestEngineQuerySpans(t *testing.T) {
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{
		{Text: `SELECT c.category FROM container c WHERE c.addresses[1].country = 'Canada'`},
		{Text: "  "},
	})
	if err != nil || len(spans) != 2 {
		t.Fatalf("QuerySpans = %v, %v", spans, err)
	}
	a := spans[0].Document.(*QueryAnalysis)
	if a.Projections[0].SourcePaths[0].String() != "container.category" || a.Predicates[0].String() != "container.addresses[1].country" {
		t.Fatalf("Document = %+v", a)
	}
	if spans[1].Document != nil || spans[0].Type != analysis.QueryTypeUnknown {
		t.Fatalf("blank span = %+v, type %v", spans[1], spans[0].Type)
	}
	if _, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: "SELECT FROM"}}); err == nil {
		t.Fatal("QuerySpans(invalid) returned no error")
	}
}

func TestEngineDocumentMasking(t *testing.T) {
	ctx := context.Background()
	spans, err := Engine.QuerySpans(ctx, analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: `SELECT * FROM c WHERE c.email = "a"`}})
	if err != nil {
		t.Fatal(err)
	}
	tagged := &document.Schema{Type: document.Object, Properties: map[string]*document.Schema{"email": {Tag: "PII"}}}
	request := analysis.DocumentMaskingRequest{Spans: spans, Database: "db", Container: "users", Load: func(name string) (*document.Database, error) {
		if name != "db" {
			return nil, errors.New("unexpected database " + name)
		}
		return &document.Database{Tables: []document.Table{{Name: "orders"}, {Name: "users", Schema: tagged}}}, nil
	}}
	masking, err := Engine.DocumentMasking(request)
	if err != nil {
		t.Fatal(err)
	}
	var refusal *document.Refusal
	if err := masking.Check(ctx); !errors.As(err, &refusal) || !refusal.Condition {
		t.Errorf("Check = %v, want the condition on users' email refused", err)
	}
	request.Container = "orders"
	if masking, err = Engine.DocumentMasking(request); err != nil || masking.Check(ctx) != nil {
		t.Errorf("masking of orders = %v; want one that allows the query", err)
	}

	down := errors.New("down")
	request.Load = func(string) (*document.Database, error) { return nil, down }
	if _, err := Engine.DocumentMasking(request); !errors.Is(err, down) {
		t.Errorf("DocumentMasking of a database that does not load = %v", err)
	}
}
