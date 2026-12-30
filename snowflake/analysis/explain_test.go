package analysis

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
)

func TestExplain(t *testing.T) {
	tests := []struct {
		statement string
		format    analysis.ExplainFormat
		want      string
	}{
		{"SELECT 1", analysis.ExplainFormatDefault, "EXPLAIN SELECT 1"},
		{"SELECT 1;", analysis.ExplainFormatDefault, "EXPLAIN SELECT 1;"},
		{"SELECT 1", analysis.ExplainFormatJSON, "EXPLAIN USING JSON SELECT 1"},
		{"WITH x AS (SELECT 1) SELECT * FROM x", analysis.ExplainFormatDefault, "EXPLAIN WITH x AS (SELECT 1) SELECT * FROM x"},
		// An EXPLAIN is rebuilt around the statement it plans.
		{"EXPLAIN SELECT 1", analysis.ExplainFormatDefault, "EXPLAIN SELECT 1"},
		{"EXPLAIN USING JSON SELECT 1", analysis.ExplainFormatDefault, "EXPLAIN SELECT 1"},
		{"EXPLAIN SELECT 1", analysis.ExplainFormatJSON, "EXPLAIN USING JSON SELECT 1"},
		{"EXPLAIN USING TABULAR SELECT 1", analysis.ExplainFormatJSON, "EXPLAIN USING JSON SELECT 1"},
		{"EXPLAIN USING JSON SELECT 1", analysis.ExplainFormatJSON, "EXPLAIN USING JSON SELECT 1"},
		{"  explain select 1", analysis.ExplainFormatDefault, "EXPLAIN select 1"},
		{"EXPLAIN (SELECT 1)", analysis.ExplainFormatDefault, "EXPLAIN (SELECT 1)"},
		{"EXPLAIN USING /* c */ TEXT ((SELECT 1) UNION (SELECT 2))", analysis.ExplainFormatJSON, "EXPLAIN USING JSON ((SELECT 1) UNION (SELECT 2))"},
		// Empty statements around the one planned are left out.
		{"; EXPLAIN SELECT 1", analysis.ExplainFormatJSON, "EXPLAIN USING JSON SELECT 1"},
		{";; EXPLAIN USING JSON SELECT 1;", analysis.ExplainFormatDefault, "EXPLAIN SELECT 1"},
		{"; SELECT 1", analysis.ExplainFormatDefault, "EXPLAIN  SELECT 1"},
	}
	for _, tc := range tests {
		got, err := Engine.Explain(tc.statement, tc.format)
		require.NoErrorf(t, err, "%q", tc.statement)
		require.Equalf(t, tc.want, got, "%q", tc.statement)
	}
	for statement, want := range map[string]string{
		// An account runs what follows the first statement of a pipe.
		"SELECT 1 ->> INSERT INTO t VALUES (1)": "EXPLAIN cannot plan a result pipe (->>): it would run the statements after the first",
		"EXPLAIN SELECT 1 ->> DELETE FROM t":    "EXPLAIN cannot plan a result pipe (->>): it would run the statements after the first",
		"SELECT 1; SELECT 2":                    "EXPLAIN plans a single statement",
		"":                                      "EXPLAIN needs a statement to plan",
		"-- comment":                            "EXPLAIN needs a statement to plan",
	} {
		_, err := Engine.Explain(statement, analysis.ExplainFormatDefault)
		require.EqualErrorf(t, err, want, "%q", statement)
	}
}

func TestDescribeExplain(t *testing.T) {
	for _, tc := range []struct {
		statement string
		format    string
		isExplain bool
	}{
		{statement: "SELECT 1"},
		{statement: "SELECT 1; EXPLAIN SELECT 1"},
		{statement: "EXPLAIN SELECT 1", format: "text", isExplain: true},
		{statement: "EXPLAIN USING TABULAR SELECT 1", format: "text", isExplain: true},
		{statement: "EXPLAIN USING TEXT SELECT 1", format: "text", isExplain: true},
		{statement: "explain using json select 1", format: "json", isExplain: true},
	} {
		format, executed, isExplain := DescribeExplain(tc.statement)
		require.Equalf(t, tc.format, format, "%q", tc.statement)
		require.Falsef(t, executed, "%q", tc.statement)
		require.Equalf(t, tc.isExplain, isExplain, "%q", tc.statement)
	}
}
