package parsertest

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/elasticsearch"
	"github.com/bytebase/omni/elasticsearch/analysis"
)

func TestQuerySpans(t *testing.T) {
	type testCase struct {
		Description string                  `yaml:"description"`
		Statement   string                  `yaml:"statement"`
		QueryType   elasticsearch.QueryType `yaml:"queryType"`
	}

	cases := loadYAML[testCase](t, "query_span.yaml")

	for _, tc := range cases {
		t.Run(tc.Description, func(t *testing.T) {
			span, err := querySpan(tc.Statement)
			require.NoError(t, err)
			require.NotNil(t, span)
			require.Equalf(t, tc.QueryType, span.Type,
				"description: %s, statement: %s", tc.Description, tc.Statement)
		})
	}
}

func TestQuerySpansPredicateFields(t *testing.T) {
	tests := []struct {
		description string
		statement   string
		want        []string
	}{
		{
			description: "search with match predicate",
			statement:   `GET /users/_search` + "\n" + `{"query":{"match":{"email":"alice"}}}`,
			want:        []string{"email"},
		},
		{
			description: "search with nested bool query",
			statement: `GET /users/_search` + "\n" +
				`{"query":{"bool":{"must":[{"term":{"status":"active"}},{"range":{"age":{"gte":18}}}]}}}`,
			want: []string{"status", "age"},
		},
		{
			description: "get doc returns no predicates",
			statement:   "GET /users/_doc/123",
		},
	}

	for _, tc := range tests {
		t.Run(tc.description, func(t *testing.T) {
			span, err := querySpan(tc.statement)
			require.NoError(t, err, tc.description)
			require.ElementsMatch(t, tc.want, span.Document.(*analysis.RequestAnalysis).PredicateFields, tc.description)
		})
	}
}

func TestQuerySpansSyntaxErrorPosition(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      string
	}{
		{"3333\nGET _search", "syntax error at line 1, column 1: "},
		{"GET /a\n{\"b\" 2}", "syntax error at line 2, column 6: "},
		{"GET /a\n{\n  \"a\": 1,\n  \"b\" 2\n}", "syntax error at line 4, column 7: "},
	} {
		_, err := querySpan(tc.statement)
		require.ErrorContains(t, err, tc.want, tc.statement)
	}
}
