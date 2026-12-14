package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
)

// onLine is the range of characters [start, end) on one line.
func onLine(line, start, end uint32) analysis.LSPRange {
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
		{";", nil},
		{"  -- note\n ", []analysis.LSPRange{onLine(0, 2, 9)}},
		{"SELECT 1; SELECT 2;", []analysis.LSPRange{onLine(0, 0, 9), onLine(0, 10, 19)}},
		// A leading comment stays in the statement's range.
		{"\n/* c */ SELECT 1", []analysis.LSPRange{onLine(1, 0, 16)}},
		// A comment after the last statement gets a range of its own.
		{"SELECT 1; -- tail\n\n", []analysis.LSPRange{onLine(0, 0, 9), onLine(0, 10, 17)}},
	}
	for _, tc := range tests {
		require.Equalf(t, tc.want, Engine.StatementRanges(tc.sql), "%q", tc.sql)
	}
}
