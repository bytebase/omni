package parsertest

import (
	"testing"

	"github.com/bytebase/omni/analysis"
	esanalysis "github.com/bytebase/omni/elasticsearch/analysis"
)

func TestDiagnose(t *testing.T) {
	tests := []struct {
		name            string
		statement       string
		wantCount       int
		wantFirstLine   int
		wantFirstColumn int
	}{
		{
			name:      "no errors — valid single request",
			statement: "GET _search",
			wantCount: 0,
		},
		{
			name:      "no errors — valid request with body",
			statement: "POST /my-index/_search\n{\"query\":{\"match_all\":{}}}",
			wantCount: 0,
		},
		{
			name:      "no errors — multiple valid requests",
			statement: "GET _cluster/health\n\nPOST /my-index/_doc\n{\"field\":\"value\"}",
			wantCount: 0,
		},
		{
			// A bare non-HTTP-verb token before a valid request triggers one
			// recoverable syntax error; the parser skips ahead to the next verb.
			name:            "single error — bad token followed by valid request",
			statement:       "3333\nGET _search",
			wantCount:       1,
			wantFirstLine:   1,
			wantFirstColumn: 1,
		},
		{
			// Bad token sandwiched between two valid requests.
			name:            "single error — bad token between valid requests",
			statement:       "GET _a\n3333\nPUT /index/_doc",
			wantCount:       1,
			wantFirstLine:   2,
			wantFirstColumn: 1,
		},
		{
			// Two separate bad tokens, each followed by a valid request, produce
			// two distinct diagnostics.
			name:            "multiple errors — two bad tokens interleaved with valid requests",
			statement:       "3333\nGET _a\n4444\nGET _b",
			wantCount:       2,
			wantFirstLine:   1,
			wantFirstColumn: 1,
		},
		{
			// The body of the last request fails, and no request follows to
			// resume at: the error, then "Syntax error" for the text left
			// over. Parse returned the second as its error and Diagnose
			// reported nothing.
			name:            "body of the last request fails",
			statement:       "GET _a\nGET /_search\n{\"a\": x}\n",
			wantCount:       2,
			wantFirstLine:   3,
			wantFirstColumn: 7,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			diags := esanalysis.Engine.Diagnose(tc.statement)
			if len(diags) != tc.wantCount {
				t.Fatalf("diagnostic count: got %d, want %d\ndiags: %+v", len(diags), tc.wantCount, diags)
			}
			if tc.wantCount == 0 {
				return
			}
			first := diags[0]
			if want := (analysis.Position{Line: tc.wantFirstLine, Column: tc.wantFirstColumn}); first.Start != want {
				t.Errorf("first diagnostic position: got %+v, want %+v", first.Start, want)
			}
			if first.Message == "" {
				t.Error("first diagnostic message is empty")
			}
			// A zero End marks the one character at Start.
			if first.End != (analysis.Position{}) {
				t.Errorf("end: got %+v, want none", first.End)
			}
		})
	}
}
