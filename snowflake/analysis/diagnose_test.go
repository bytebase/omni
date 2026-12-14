package analysis

import (
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
)

func TestDiagnoseReportsNothing(t *testing.T) {
	for _, script := range []string{
		"",
		"   ",
		"\n\n\n",
		"-- just a comment",
		"/* just a comment */",
		"SELECT 1",
		"SELECT 1 AS n",
		"SELECT a, b FROM t",
		"SELECT id FROM users WHERE active = TRUE",
		"WITH cte AS (SELECT 1 AS x)\nSELECT x FROM cte",
		// An implicit alias, not a token left over.
		"SELECT a FROM b garbage",
	} {
		if got := Engine.Diagnose(script); got == nil || len(got) != 0 {
			t.Errorf("Diagnose(%q) = %#v, want none, not nil", script, got)
		}
	}
}

func TestDiagnoseReportsSyntaxErrors(t *testing.T) {
	for _, tc := range []struct {
		script string
		// want is the diagnostics' starts; message is in the first one.
		want    []analysis.Position
		message string
	}{
		{"FOOBAR BAZ", []analysis.Position{{Line: 1, Column: 1}}, ""},
		{"SELECT * FFROM users", []analysis.Position{{Line: 1, Column: 10}}, "syntax error at or near FFROM"},
		{"SELECT *\nFFROM users", []analysis.Position{{Line: 2, Column: 1}}, "FFROM"},
		{"SELECT 1 2; SELECT 3", []analysis.Position{{Line: 1, Column: 10}}, ""},
		{"SELECT 1 2; SELECT 3 4", []analysis.Position{{Line: 1, Column: 10}, {Line: 1, Column: 22}}, ""},
		// A column counts code points.
		{"SELECT 'é' x y", []analysis.Position{{Line: 1, Column: 14}}, ""},
	} {
		got := Engine.Diagnose(tc.script)
		if len(got) != len(tc.want) {
			t.Errorf("Diagnose(%q) = %+v, want %d diagnostics", tc.script, got, len(tc.want))
			continue
		}
		for i, want := range tc.want {
			if got[i].Start != want {
				t.Errorf("Diagnose(%q)[%d] = %+v, want it at %+v", tc.script, i, got[i], want)
			}
		}
		if !strings.Contains(got[0].Message, tc.message) {
			t.Errorf("Diagnose(%q)[0].Message = %q, want %q", tc.script, got[0].Message, tc.message)
		}
	}
}

// A text the lexer refuses can be refused again by the parser, so only the
// first diagnostic's place is held.
func TestDiagnoseReportsLexicalErrors(t *testing.T) {
	for _, tc := range []struct {
		script  string
		start   analysis.Position
		message string
	}{
		{"@@bogus@@", analysis.Position{Line: 1, Column: 1}, ""},
		{"SELECT 1; @@bogus@@", analysis.Position{Line: 1, Column: 11}, ""},
		{"SELECT 1;\nSELECT 2;\n@@bogus@@", analysis.Position{Line: 3, Column: 1}, ""},
		{"SELECT 1;\r\nSELECT 2;\r\n@@bogus@@", analysis.Position{Line: 3, Column: 1}, ""},
		{"SELECT 1;\nαβ INSERT INTO t VALUES (1)", analysis.Position{Line: 2, Column: 1}, ""},
		{"'unterminated string", analysis.Position{Line: 1, Column: 1}, "unterminated"},
		{"SELECT 1;\n'unterminated", analysis.Position{Line: 2, Column: 1}, ""},
		{"/* unterminated", analysis.Position{Line: 1, Column: 1}, "unterminated"},
	} {
		got := Engine.Diagnose(tc.script)
		if len(got) == 0 || got[0].Start != tc.start {
			t.Errorf("Diagnose(%q) = %+v, want the first at %+v", tc.script, got, tc.start)
			continue
		}
		if !slices.ContainsFunc(got, func(d analysis.Diagnostic) bool { return strings.Contains(d.Message, tc.message) }) {
			t.Errorf("Diagnose(%q) = %+v, want %q in one", tc.script, got, tc.message)
		}
	}
}
