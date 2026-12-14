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
		"# pound comment",
		";;;",
		"SELECT 1",
		"SELECT a, b FROM t WHERE a > 1 ORDER BY b LIMIT 10",
		"WITH c AS (SELECT 1 AS n) SELECT n FROM c",
		"SELECT * FROM a JOIN b USING (id)",
		"SELECT * FROM t1 UNION ALL SELECT * FROM t2",
		// The parser's "not yet supported" stub for a valid statement.
		"DEFINE MACRO m 1",
	} {
		if got := Engine.Diagnose(script); got == nil || len(got) != 0 {
			t.Errorf("Diagnose(%q) = %#v, want none, not nil", script, got)
		}
	}
}

func TestDiagnoseReportsSyntaxErrors(t *testing.T) {
	for _, tc := range []struct {
		script  string
		message string
		start   analysis.Position
	}{
		{"SELECT 'oops", "unterminated string", analysis.Position{Line: 1, Column: 8}},
		{"SELECT 1;\nSELECT 'oops", "unterminated string", analysis.Position{Line: 2, Column: 8}},
		{"FOOBAR BAZ", "unknown or unsupported statement", analysis.Position{Line: 1, Column: 1}},
		// Trailing junk, its column counted in code points.
		{"SELECT 'é' x y", "", analysis.Position{Line: 1, Column: 14}},
	} {
		got := Engine.Diagnose(tc.script)
		if !slices.ContainsFunc(got, func(d analysis.Diagnostic) bool {
			return d.Start == tc.start && strings.Contains(d.Message, tc.message)
		}) {
			t.Errorf("Diagnose(%q) = %+v, want %q at %+v", tc.script, got, tc.message, tc.start)
		}
	}
}
