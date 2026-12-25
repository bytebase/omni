package analysis

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/cputime"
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
		name      string
		statement string
		want      []analysis.LSPRange
	}{
		{
			name:      "multi statement",
			statement: "SELECT 1;\n  SELECT 2;",
			want: []analysis.LSPRange{
				onLine(0, 0, 9),
				onLine(1, 2, 11),
			},
		},
		{
			name:      "comment prefix",
			statement: "/*🙂*/ SELECT 1;",
			want: []analysis.LSPRange{
				// The emoji is one character of two UTF-16 units.
				onLine(0, 7, 16),
			},
		},
		{
			name:      "trailing semicolon is included",
			statement: "SELECT 1;SELECT 2",
			want: []analysis.LSPRange{
				onLine(0, 0, 9),
				onLine(0, 9, 17),
			},
		},
		{
			name:      "comment between statements",
			statement: "SELECT 1;\n-- note\nSELECT 2;",
			want: []analysis.LSPRange{
				onLine(0, 0, 9),
				onLine(2, 0, 9),
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, Engine.StatementRanges(tc.statement))
		})
	}
}

func TestStatementRangesToleratesIncompleteSQL(t *testing.T) {
	require.Equal(t, []analysis.LSPRange{onLine(0, 0, 13)}, Engine.StatementRanges("SELECT * FROM"))
	// A script the parser rejects keeps the splitter's boundaries, so an
	// unterminated comment stays inside its range.
	require.Equal(t, []analysis.LSPRange{onLine(0, 0, 15)}, Engine.StatementRanges("/* unterminated"))
	require.Equal(t, []analysis.LSPRange{onLine(0, 0, 18)}, Engine.StatementRanges("   /* unterminated"))
}

func TestStatementRangesSkipsEmptySegments(t *testing.T) {
	require.Empty(t, Engine.StatementRanges(""))
	require.Empty(t, Engine.StatementRanges("   \n\t"))
	require.Empty(t, Engine.StatementRanges("-- only a comment"))
	require.Equal(t, []analysis.LSPRange{onLine(0, 0, 9)}, Engine.StatementRanges("SELECT 1;;"))
}

func TestStatementRangesScalesLinearlyForLargeScript(t *testing.T) {
	smallDuration := timeStatementRanges(t, statementRangeScript(1000))
	largeDuration := timeStatementRanges(t, statementRangeScript(10000))

	require.Lessf(t, largeDuration, smallDuration*40, "10x more statements should not take %s vs %s", largeDuration, smallDuration)
}

func statementRangeScript(count int) string {
	var builder strings.Builder
	for i := range count {
		if i > 0 {
			builder.WriteByte('\n')
		}
		table := fmt.Sprintf("perf_redshift_%d", i)
		switch i % 4 {
		case 0:
			fmt.Fprintf(&builder, "CREATE TABLE %s (id INT, payload VARCHAR(255))", table)
		case 1:
			fmt.Fprintf(&builder, "INSERT INTO %s (id, payload) VALUES (%d, 'payload-%d')", table, i, i)
		case 2:
			fmt.Fprintf(&builder, "UPDATE %s SET payload = 'updated-%d' WHERE id = %d", table, i, i)
		default:
			fmt.Fprintf(&builder, "DROP TABLE IF EXISTS %s", table)
		}
		builder.WriteByte(';')
	}
	return builder.String()
}

func timeStatementRanges(t *testing.T, statement string) time.Duration {
	t.Helper()
	start := cputime.Now()
	ranges := Engine.StatementRanges(statement)
	elapsed := cputime.Now() - start
	require.NotEmpty(t, ranges)
	return elapsed
}
