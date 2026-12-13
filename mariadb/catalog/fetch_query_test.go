package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/mariadb/ast"
	"github.com/bytebase/omni/mariadb/parser"
)

// TestAnalyzeRefusesProcedure checks that a SELECT ... PROCEDURE is refused
// rather than analyzed as the query without it, whose rows ANALYSE replaces.
func TestAnalyzeRefusesProcedure(t *testing.T) {
	c := correlatedCatalog(t, "proc")
	list, err := parser.Parse("SELECT id FROM employees PROCEDURE ANALYSE()")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.AnalyzeSelectStmt(list.Items[0].(*nodes.SelectStmt)); err == nil {
		t.Fatal("AnalyzeSelectStmt took SELECT ... PROCEDURE ANALYSE(); it has to refuse it")
	}
}

// TestAnalyzeKeepsWithTies checks that FETCH ... WITH TIES survives analysis:
// read as a LIMIT, it would drop the rows that tie with the last. FETCH ... ONLY
// is the LIMIT it means.
func TestAnalyzeKeepsWithTies(t *testing.T) {
	c := correlatedCatalog(t, "ties")
	for _, tc := range []struct {
		sql, count string
		ties       bool
	}{
		{"SELECT id FROM employees ORDER BY salary FETCH FIRST ROW WITH TIES", "1", true},
		{"SELECT id FROM employees ORDER BY salary OFFSET 1 ROWS FETCH NEXT 2 ROWS WITH TIES", "2", true},
		{"SELECT id FROM employees ORDER BY salary FETCH FIRST 2 ROWS ONLY", "2", false},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			q := analyzeQuantified(t, c, tc.sql)
			if count, ok := q.LimitCount.(*ConstExprQ); !ok || count.Value != tc.count || q.LimitWithTies != tc.ties {
				t.Errorf("LimitCount = %#v, LimitWithTies = %v, want %s and %v", q.LimitCount, q.LimitWithTies, tc.count, tc.ties)
			}
		})
	}
}
