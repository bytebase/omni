package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
)

func TestDiagnose(t *testing.T) {
	for _, script := range []string{"SELECT 1", "SELECT 1;\n  ", ""} {
		require.Equal(t, []analysis.Diagnostic{}, Engine.Diagnose(script), script)
	}
	for _, tc := range []struct {
		script string
		want   analysis.Diagnostic
	}{
		// The last statement may omit its ";", which the parser then reports.
		{"SELECT * FROM", analysis.Diagnostic{Start: analysis.Position{Line: 1, Column: 14}, Message: `syntax error at or near ";"`}},
		// An error a grammar action raises is located where PostgreSQL 18
		// reports it: WITH TIES at its WITH.
		{"SELECT 1 FETCH FIRST 1 ROWS WITH TIES", analysis.Diagnostic{Start: analysis.Position{Line: 1, Column: 29}, Message: "WITH TIES cannot be specified without ORDER BY clause"}},
		// The parser reports some errors without a position, as PostgreSQL does
		// an escape that makes a string invalid UTF-8.
		{"SELECT 1;\nSELECT E'\\xff'", analysis.Diagnostic{Start: analysis.Position{Line: 1, Column: 1}, Message: `invalid byte sequence for encoding "UTF8": 0xff`}},
	} {
		require.Equal(t, []analysis.Diagnostic{tc.want}, Engine.Diagnose(tc.script), tc.script)
	}
}
