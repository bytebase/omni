package elasticsearch

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/document"
	esanalysis "github.com/bytebase/omni/elasticsearch/analysis"
	"github.com/bytebase/omni/metadata"
)

func TestEngineStatementRanges(t *testing.T) {
	for _, script := range []string{"", "# comment\n"} {
		if ranges := Engine.StatementRanges(script); ranges == nil || len(ranges) != 0 {
			t.Fatalf("StatementRanges(%q) = %#v", script, ranges)
		}
	}
	ranges := Engine.StatementRanges("GET /a/_search\n{}\n\nGET /😀/_search\n")
	want := analysis.LSPRange{Start: analysis.LSPPosition{Line: 3}, End: analysis.LSPPosition{Line: 3, Character: 15}}
	if len(ranges) != 2 || ranges[1] != want {
		t.Fatalf("StatementRanges = %+v", ranges)
	}
}

func TestEngineSplitStrict(t *testing.T) {
	for _, script := range []string{"", " \n", "# comment\n"} {
		if segments, err := Engine.SplitStrict(script); segments != nil || err != nil {
			t.Fatalf("SplitStrict(%q) = %#v, %v", script, segments, err)
		}
	}
	segments, err := Engine.SplitStrict("GET /a/_search\n{}\n\nGET /b/_doc/1")
	want := []analysis.Statement{{Text: "GET /a/_search\n{}", Start: 0, End: 17}, {Text: "GET /b/_doc/1", Start: 19, End: 32}}
	if err != nil || len(segments) != 2 || segments[0] != want[0] || segments[1] != want[1] {
		t.Fatalf("SplitStrict = %+v, %v", segments, err)
	}
	if _, err := Engine.SplitStrict("\xffGET /"); err == nil {
		t.Fatal("SplitStrict(invalid UTF-8) succeeded")
	}
}

func TestEngineDiagnose(t *testing.T) {
	if diagnostics := Engine.Diagnose("GET /a/_search\n{}"); diagnostics != nil {
		t.Fatalf("Diagnose of a valid script = %#v", diagnostics)
	}
	// Each marker is on the character the error names.
	for _, tc := range []struct {
		name, script string
		want         analysis.Position
	}{
		{"first column", "3333\nGET _search", analysis.Position{Line: 1, Column: 1}},
		{"mid-line", "GET /a\n{\"b\" 2}\n", analysis.Position{Line: 2, Column: 6}},
		{"after multi-byte characters", "GET /a\n{\"é😀\": x}\n", analysis.Position{Line: 2, Column: 8}},
		{"later line of a request", "GET /a\n{\n  \"a\": 1,\n  \"b\" 2\n}\n", analysis.Position{Line: 4, Column: 7}},
		{"CRLF", "GET /a\r\n{\"b\" 2}\r\n", analysis.Position{Line: 2, Column: 6}},
		{"last character of the text", "GET /a\n{\"a\":}", analysis.Position{Line: 2, Column: 6}},
		{"U+FFFD on the next line", "GET /a\n{\"a\":\n\uFFFD}", analysis.Position{Line: 3, Column: 1}},
		{"invalid UTF-8 after a multi-byte character", "GET /a\n{\"é\": \"\xff\"}", analysis.Position{Line: 2, Column: 8}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			diagnostics := Engine.Diagnose(tc.script)
			if len(diagnostics) == 0 || diagnostics[0].Start != tc.want || diagnostics[0].End != (analysis.Position{}) {
				t.Fatalf("Diagnose = %+v", diagnostics)
			}
		})
	}
}

func TestEngineQuerySpans(t *testing.T) {
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{
		{Text: "GET /users/_search\n{\"query\":{\"match\":{\"contact.email\":\"a\"}},\"aggs\":{\"s\":{\"terms\":{\"field\":\"status\"}}}}"},
		{Text: "DELETE /users"},
	})
	if err != nil || len(spans) != 2 {
		t.Fatalf("QuerySpans = %v, %v", spans, err)
	}
	search := spans[0].Document.(*esanalysis.RequestAnalysis)
	if spans[0].Type != analysis.Select || search.Index != "users" ||
		!slices.Equal(search.BlockedFeatures, []esanalysis.BlockedFeature{esanalysis.BlockedFeatureAggs}) ||
		!slices.Equal(search.PredicateFields, []string{"contact.email"}) {
		t.Fatalf("search span = %+v, %+v", spans[0], search)
	}
	if spans[1].Type != analysis.DDL {
		t.Fatalf("DELETE type = %v", spans[1].Type)
	}
	if _, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: "GET /users/_search\n{"}}); err == nil {
		t.Fatal("QuerySpans(invalid) returned no error")
	}
}

type failingMappingReader struct{ err error }

func (r failingMappingReader) FieldMappings(context.Context, []string) (document.Mappings, error) {
	return nil, r.err
}

func TestEngineDocumentMasking(t *testing.T) {
	ctx := context.Background()
	spans, err := Engine.QuerySpans(ctx, analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: "GET /users/_search\n{\"query\": {\"match\": {\"email\": \"a\"}}}"}})
	if err != nil {
		t.Fatal(err)
	}
	users := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Tables: []*metadata.TableMetadata{{Name: "users"}}}}}
	tagged := &document.Schema{Type: document.Object, Properties: map[string]*document.Schema{"email": {Tag: "PII"}}}
	down := errors.New("down")
	request := analysis.DocumentMaskingRequest{Spans: spans, Database: "db", Mappings: failingMappingReader{down}, Load: func(name string) (*document.Database, error) {
		if name != "db" {
			return nil, errors.New("unexpected database " + name)
		}
		return &document.Database{Metadata: users, Tables: []document.Table{{Name: "users", Schema: tagged}}}, nil
	}}
	masking, err := Engine.DocumentMasking(request)
	if err != nil {
		t.Fatal(err)
	}
	if err := masking.Check(ctx); !errors.Is(err, down) {
		t.Errorf("Check = %v, want the mapping reader's error", err)
	}

	request.Mappings = nil
	if _, err := Engine.DocumentMasking(request); err == nil || err.Error() != "the Elasticsearch driver reads no field mappings" {
		t.Errorf("DocumentMasking without a mapping reader = %v", err)
	}
	request.Load = func(string) (*document.Database, error) { return nil, down }
	if _, err := Engine.DocumentMasking(request); !errors.Is(err, down) {
		t.Errorf("DocumentMasking of a database that does not load = %v", err)
	}
}
