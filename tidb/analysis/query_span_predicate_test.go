package analysis

import (
	"fmt"
	"testing"
	"time"

	"github.com/bytebase/omni/analysis"

	"github.com/stretchr/testify/require"
)

// TestQuerySpanPredicateColumnsNestingIsLinear nests a query 30 levels deep in
// each clause that holds one. Extracting a nested query twice per level
// doubles the work at every level, which this depth turns into a hang.
func TestQuerySpanPredicateColumnsNestingIsLinear(t *testing.T) {
	const depth = 30
	for _, tc := range []struct {
		name string
		// wrap nests inner in one more level.
		wrap func(inner string) string
		want []string
	}{
		{
			name: "window clause",
			wrap: func(inner string) string {
				return fmt.Sprintf("SELECT ROW_NUMBER() OVER w AS r FROM t WHERE b = 1 WINDOW w AS (ORDER BY (%s))", inner)
			},
			want: []string{"t.b"},
		},
		{
			name: "inherited window",
			wrap: func(inner string) string {
				return fmt.Sprintf("SELECT ROW_NUMBER() OVER w2 AS r FROM t WHERE b = 1 WINDOW w1 AS (ORDER BY (%s)), w2 AS (w1)", inner)
			},
			want: []string{"t.b"},
		},
		{
			name: "window function in order by",
			wrap: func(inner string) string {
				return fmt.Sprintf("SELECT a FROM t WHERE b = 1 WINDOW w AS (ORDER BY (%s)) ORDER BY ROW_NUMBER() OVER w", inner)
			},
			want: []string{"t.b"},
		},
		{
			name: "order by",
			wrap: func(inner string) string {
				return fmt.Sprintf("SELECT a FROM t WHERE b = 1 ORDER BY (%s)", inner)
			},
			want: []string{"t.b"},
		},
		{
			name: "set operation order by",
			wrap: func(inner string) string {
				return fmt.Sprintf("SELECT a FROM t WHERE b = 1 UNION SELECT a FROM t1 ORDER BY (%s)", inner)
			},
			want: []string{"t.b"},
		},
		{
			name: "group by",
			wrap: func(inner string) string {
				return fmt.Sprintf("SELECT count(*) AS n FROM t WHERE b = 1 GROUP BY (%s)", inner)
			},
			want: []string{"t.b"},
		},
		{
			name: "having",
			wrap: func(inner string) string {
				return fmt.Sprintf("SELECT a FROM t WHERE b = 1 GROUP BY a HAVING a > (%s)", inner)
			},
			want: []string{"t.a", "t.b"},
		},
		{
			name: "derived table",
			wrap: func(inner string) string {
				return fmt.Sprintf("SELECT a FROM (%s) d WHERE a = 1", inner)
			},
			want: []string{"t.a"},
		},
		{
			name: "cte",
			wrap: func(inner string) string {
				return fmt.Sprintf("WITH c AS (%s) SELECT a FROM c WHERE a = 1", inner)
			},
			want: []string{"t.a"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			statement := "SELECT a FROM t"
			for range depth {
				statement = tc.wrap(statement)
			}
			done := make(chan struct{})
			var span *analysis.ResolvedSpan
			var err error
			go func() {
				defer close(done)
				span, err = predicateCaseSpan("db", statement)
			}()
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatalf("%d levels took over 10s", depth)
			}
			require.NoError(t, err)
			require.Nil(t, span.NotFoundError)
			require.Equal(t, tc.want, columnNames(span.PredicateColumns))
		})
	}
}
