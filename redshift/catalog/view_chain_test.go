package catalog

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest/cputime"
)

// TestViewChainsStayLinear: CREATE VIEW over a long left-deep chain takes time
// and memory linear in the chain. The analyzer nests each arm of a UNION one
// query level inside the next, so each shape here tempts a walk over every
// level:
//
//   - UNION ALL of tables: looking each table name up as a CTE.
//   - UNION ALL of outer columns: resolving the column.
//   - concatenation: the collation check looking for a COLLATE.
//   - joins: the set of tables an ON condition sees. Each join lists every
//     column of its inputs, as in PostgreSQL, so memory grows quadratically
//     there and only the time is checked.
//
// Linear growth allocates about 4x for 4x the terms; quadratic, 16x.
func TestViewChainsStayLinear(t *testing.T) {
	// repeat returns first followed by n-1 copies of each, in which %[1]d,
	// if any, is the copy's number.
	repeat := func(n int, first, each string) string {
		if !strings.Contains(each, "%") {
			return first + strings.Repeat(each, n-1)
		}
		var b strings.Builder
		b.WriteString(first)
		for i := 1; i < n; i++ {
			fmt.Fprintf(&b, each, i)
		}
		return b.String()
	}
	for _, tc := range []struct {
		name      string
		body      func(n int) string
		n         int
		budget    time.Duration
		quadratic bool // memory grows quadratically by nature
	}{
		{"UNION ALL", func(n int) string { return repeat(n, "SELECT 1", " UNION ALL SELECT 1") }, 20000, 10 * time.Second, false},
		{"UNION ALL of tables", func(n int) string { return repeat(n, "SELECT a FROM t", " UNION ALL SELECT a FROM t") }, 20000, 10 * time.Second, false},
		{"UNION ALL of outer columns", func(n int) string {
			return repeat(n, "SELECT (SELECT t.a", " UNION ALL SELECT t.a") + ") FROM t"
		}, 20000, 10 * time.Second, false},
		{"concatenation", func(n int) string { return repeat(n, "SELECT 'a'", " || 'a'") }, 20000, 10 * time.Second, false},
		{"joins", func(n int) string { return repeat(n, "SELECT 1 FROM t t0", " JOIN t t%[1]d ON t%[1]d.a = t0.a") }, 3000, 15 * time.Second, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			small := defineViewWithin(t, tc.body(tc.n), tc.budget)
			if tc.quadratic {
				return
			}
			large := defineViewWithin(t, tc.body(4*tc.n), tc.budget)
			if large > 8*small {
				t.Errorf("%d terms allocated %d bytes, %d terms %d bytes", tc.n, small, 4*tc.n, large)
			}
		})
	}
}

// TestNestedSubqueryViewStaysLinear: the collation check of a view column
// follows the column down through the subqueries it comes from. It copied
// the stack of query levels at each one, so a column of 2,000 nested
// subqueries copied two million pointers.
func TestNestedSubqueryViewStaysLinear(t *testing.T) {
	body := func(n int) string {
		return strings.Repeat("SELECT * FROM (", n) + "SELECT a, a AS b, a AS c, a AS d, a AS e, a AS f, a AS g, a AS h FROM t" + strings.Repeat(") s", n)
	}
	const n = 500
	small := defineViewWithin(t, body(n), 10*time.Second)
	large := defineViewWithin(t, body(4*n), 10*time.Second)
	if large > 8*small {
		t.Errorf("%d nested subqueries allocated %d bytes, %d allocated %d bytes", n, small, 4*n, large)
	}
}

// defineViewWithin creates view v AS body over table t(a int) in a fresh
// catalog, failing the test when that takes longer than budget, and returns
// the bytes it allocated.
func defineViewWithin(t *testing.T, body string, budget time.Duration) uint64 {
	t.Helper()
	c := New()
	if err := c.Exec("CREATE TABLE t (a int)"); err != nil {
		t.Fatal(err)
	}
	var before, after runtime.MemStats
	var err error
	cputime.Within(t, budget, "CREATE VIEW", func() {
		runtime.GC()
		runtime.ReadMemStats(&before)
		err = c.Exec("CREATE VIEW v AS " + body)
		runtime.ReadMemStats(&after)
	})
	if err != nil {
		t.Fatal(err)
	}
	return after.TotalAlloc - before.TotalAlloc
}
