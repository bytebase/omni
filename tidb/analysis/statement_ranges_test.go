package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
)

// lineRange is a range within one 0-based line.
func lineRange(line, start, end uint32) analysis.LSPRange {
	return analysis.LSPRange{
		Start: analysis.LSPPosition{Line: line, Character: start},
		End:   analysis.LSPPosition{Line: line, Character: end},
	}
}

func TestStatementRanges(t *testing.T) {
	tests := []struct {
		sql  string
		want []analysis.LSPRange
	}{
		{"", nil},
		{"   ", nil},
		{"-- just a comment\n", nil},
		{"/* block */", nil},
		{"SELECT 1; SELECT 2;", []analysis.LSPRange{lineRange(0, 0, 9), lineRange(0, 10, 19)}},
		// The last statement has no ';' to include.
		{"SELECT 1;\n  SELECT 2", []analysis.LSPRange{lineRange(0, 0, 9), lineRange(1, 2, 10)}},
		// Unicode whitespace is skipped too.
		{"SELECT 1;　SELECT 2;", []analysis.LSPRange{lineRange(0, 0, 9), lineRange(0, 10, 19)}},
		// A syntax error does not drop the ranges around it.
		{"SELECT 1; SELEC 2; SELECT 3;", []analysis.LSPRange{lineRange(0, 0, 9), lineRange(0, 10, 18), lineRange(0, 19, 28)}},
		// A custom delimiter is left out.
		{"DELIMITER $$\nSELECT 1$$\nDELIMITER ;\nSELECT 2;", []analysis.LSPRange{lineRange(1, 0, 8), lineRange(3, 0, 9)}},
	}
	for _, tc := range tests {
		require.Equalf(t, tc.want, Engine.StatementRanges(tc.sql), "%q", tc.sql)
	}
}
