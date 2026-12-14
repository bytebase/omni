package catalog

import (
	"fmt"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/bytebase/omni/enginetest/cputime"
	nodes "github.com/bytebase/omni/mariadb/ast"
	mysqlparser "github.com/bytebase/omni/mariadb/parser"
)

// chainSQL writes first, then sep and term n-1 times.
func chainSQL(n int, first, sep, term string) string {
	var b strings.Builder
	b.WriteString(first)
	for i := 1; i < n; i++ {
		b.WriteString(sep)
		b.WriteString(term)
	}
	return b.String()
}

// TestLongChainViewsStayLinear creates views over long chains against a
// deadline. The deparser built each level of a chain as a string of its own,
// copying the text below it once per level: CREATE VIEW over 1 + 1 + ... took a
// second at 10,000 terms and 24 seconds at 100,000.
func TestLongChainViewsStayLinear(t *testing.T) {
	const n = 50000
	for _, tc := range []struct {
		name, sql, marker string
	}{
		{"sum", "SELECT " + chainSQL(n, "1", " + ", "1"), " + 1"},
		{"UNION ALL", chainSQL(n, "SELECT a FROM t", " UNION ALL ", "SELECT a FROM t"), " union all "},
		{"AND", "SELECT a FROM t WHERE " + chainSQL(n, "a = 1", " AND ", "a = 1"), " and "},
		{"OR", "SELECT a FROM t WHERE " + chainSQL(n, "a = 1", " OR ", "a = 1"), " or "},
	} {
		c := New()
		if _, err := c.Exec("CREATE DATABASE db; USE db; CREATE TABLE t (a INT)", nil); err != nil {
			t.Fatal(err)
		}
		var (
			view *View
			err  error
		)
		cputime.Within(t, 10*time.Second, fmt.Sprintf("%s: CREATE VIEW over a %d-term chain", tc.name, n), func() {
			var results []ExecResult
			results, err = c.Exec("CREATE VIEW v AS "+tc.sql, nil)
			if err == nil && len(results) == 1 {
				err = results[0].Error
			}
			if err != nil {
				return
			}
			view = c.GetDatabase("db").Views["v"]
			if view.AnalyzedQuery == nil {
				err = fmt.Errorf("view has no analyzed query")
			}
		})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if got := strings.Count(view.Definition, tc.marker); got != n-1 {
			t.Errorf("%s: view definition holds %q %d times, want %d", tc.name, tc.marker, got, n-1)
		}
	}
}

// numberedSQL writes first, then format once for each i in [1, n).
func numberedSQL(n int, first, format string) string {
	var b strings.Builder
	b.WriteString(first)
	for i := 1; i < n; i++ {
		fmt.Fprintf(&b, format, i)
	}
	return b.String()
}

// allocatedBytes returns the number of bytes f allocates.
func allocatedBytes(f func()) uint64 {
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	f()
	runtime.ReadMemStats(&after)
	return after.TotalAlloc - before.TotalAlloc
}

// TestJoinChainAnalysisStaysLinear compares what analyzing a join chain
// allocates at two lengths. Every join RTE lists the columns of both of its
// inputs, and building that list as a fresh copy at every level made the
// analysis of a chain hold a quadratic number of names: 824 MB at 10,000
// joins, and 100,000 joins were killed for memory. A select list naming every
// table of the chain (t0.*, t1.*, ...) copied the scope once per item the
// same way. Four times the joins should cost about four times the bytes, not
// sixteen.
func TestJoinChainAnalysisStaysLinear(t *testing.T) {
	const n = 1000
	for _, tc := range []struct {
		name string
		sql  func(n int) string
	}{
		{"JOIN ON", func(n int) string {
			return "SELECT t0.a FROM " + numberedSQL(n, "t AS t0", " JOIN t AS t%[1]d ON t%[1]d.a = t0.a")
		}},
		{"JOIN USING", func(n int) string {
			return "SELECT * FROM " + numberedSQL(n, "t AS t0", " JOIN t AS t%d USING (a)")
		}},
		{"NATURAL JOIN", func(n int) string {
			return "SELECT * FROM " + numberedSQL(n, "t AS t0", " NATURAL JOIN t AS t%d")
		}},
		{"right-nested JOIN", func(n int) string {
			return "SELECT * FROM " + numberedSQL(n, "", "t AS t%d JOIN (") + "t AS t0" + strings.Repeat(")", n-1)
		}},
		{"t.* per table", func(n int) string {
			return "SELECT " + numberedSQL(n, "t0.*", ", t%d.*") + " FROM " + numberedSQL(n, "t AS t0", " JOIN t AS t%d")
		}},
	} {
		c := New()
		if _, err := c.Exec("CREATE DATABASE db; USE db; CREATE TABLE t (a INT, b INT)", nil); err != nil {
			t.Fatal(err)
		}
		var allocated [2]uint64
		for i, size := range []int{n, 4 * n} {
			list, err := mysqlparser.Parse(tc.sql(size))
			if err != nil {
				t.Fatalf("%s: Parse: %v", tc.name, err)
			}
			stmt := list.Items[0].(*nodes.SelectStmt)
			var q *Query
			allocated[i] = allocatedBytes(func() { q, err = c.AnalyzeSelectStmt(stmt) })
			if err != nil {
				t.Fatalf("%s: %d joins: %v", tc.name, size, err)
			}
			if got := len(q.RangeTable); got < size {
				t.Fatalf("%s: %d joins analyzed into %d RTEs", tc.name, size, got)
			}
		}
		ratio := float64(allocated[1]) / float64(allocated[0])
		t.Logf("%s: %d joins allocated %d bytes, %d joins %d bytes (%.1fx)", tc.name, n, allocated[0], 4*n, allocated[1], ratio)
		if ratio > 8 {
			t.Errorf("%s: four times the joins allocated %.1f times the bytes", tc.name, ratio)
		}
	}
}

// TestGeneratedColumnChecksStayLinear guards the walk behind the
// non-deterministic-dependency check. Carrying nondeterminism through the
// columns an expression reads means following each column's dependencies, and
// doing that from scratch for each of them walked the chain below it again:
// a table whose columns each read the one before took time quadratic in their
// number, seconds of it at a few thousand. Walked once it is milliseconds.
//
// The chain is deterministic, which is the case that has to be followed to its
// end; one non-deterministic column is answered where it is met.
func TestGeneratedColumnChecksStayLinear(t *testing.T) {
	const n = 20000
	tbl := &Table{Name: "t", colByName: make(map[string]int, n)}
	for i := 0; i < n; i++ {
		col := &Column{Name: fmt.Sprintf("c%d", i)}
		if i > 0 {
			prev := fmt.Sprintf("c%d", i-1)
			col.Generated = &GeneratedColumnInfo{
				Expr:   "`" + prev + "`",
				Stored: true,
				Refs:   []string{prev},
			}
		}
		tbl.colByName[toLower(col.Name)] = len(tbl.Columns)
		tbl.Columns = append(tbl.Columns, col)
	}
	var err error
	cputime.Within(t, 5*time.Second, fmt.Sprintf("checking a chain of %d generated columns", n), func() {
		err = validateMaterializedGeneratedColumns(tbl, nil)
	})
	if err != nil {
		t.Fatalf("a chain of %d generated columns: %v", n, err)
	}
}

// TestShowCreateTableStaysLinear guards the lookups behind writing a table.
// The CHECK a column carries was found by scanning the table's columns and
// then its constraints, once per column written and once per constraint
// sorted, which made writing a wide table quadratic in its columns — a table
// of 4,000 spent most of its time there, with no CHECK in sight. Each shape
// takes milliseconds when linear and seconds otherwise.
func TestShowCreateTableStaysLinear(t *testing.T) {
	const n = 40000
	for _, tc := range []struct {
		name  string
		check bool
	}{
		{"plain columns", false},
		{"a check on every column", true},
	} {
		c := New()
		if _, err := c.Exec("CREATE DATABASE d; USE d;", nil); err != nil {
			t.Fatalf("%s: setup: %v", tc.name, err)
		}
		db := c.GetDatabase("d")
		tbl := &Table{Name: "t", Database: db, colByName: make(map[string]int, n)}
		for i := 0; i < n; i++ {
			col := &Column{
				Name:       fmt.Sprintf("c%d", i),
				DataType:   "int",
				ColumnType: "int(11)",
				Nullable:   true,
			}
			tbl.colByName[toLower(col.Name)] = len(tbl.Columns)
			tbl.Columns = append(tbl.Columns, col)
			if tc.check {
				tbl.Constraints = append(tbl.Constraints, &Constraint{
					Name:      col.Name,
					Type:      ConCheck,
					Table:     tbl,
					Column:    col.Name,
					CheckExpr: quoteIdent(col.Name) + " > 0",
				})
			}
		}
		db.Tables["t"] = tbl
		var out string
		cputime.Within(t, 5*time.Second, fmt.Sprintf("%s: writing a table of %d columns", tc.name, n), func() {
			out = c.ShowCreateTable("d", "t")
		})
		if got := strings.Count(out, "int(11)"); got != n {
			t.Errorf("%s: wrote %d columns, want %d", tc.name, got, n)
		}
	}
}

// TestUnnamedCheckNamesStayLinear guards the naming of an unnamed table-level
// CHECK. The name is the lowest CONSTRAINT_<n> free of the names the table
// holds and the ones the statement gives explicitly, and looking for it from 1
// again for each check — with a scan of the table's constraints for every
// candidate — made a statement of many of them cubic in their number: 1,200
// took 27 seconds. The run of them shares one namer now, so the number carries
// from one to the next.
func TestUnnamedCheckNamesStayLinear(t *testing.T) {
	const n = 4000
	for _, tc := range []struct{ name, ddl string }{
		{"unnamed checks", checkChain(n, "")},
		{"unnamed checks beside explicit names", checkChain(n, "named")},
	} {
		c := New()
		if _, err := c.Exec("CREATE DATABASE d; USE d;", nil); err != nil {
			t.Fatalf("%s: setup: %v", tc.name, err)
		}
		var err error
		cputime.Within(t, 5*time.Second, fmt.Sprintf("%s: a table of %d unnamed checks", tc.name, n), func() {
			var results []ExecResult
			results, err = c.Exec(tc.ddl, nil)
			if err != nil {
				return
			}
			for _, r := range results {
				if r.Error != nil {
					err = r.Error
					return
				}
			}
		})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		tbl := c.GetDatabase("d").GetTable("t")
		if got := len(tbl.Constraints); got != n {
			t.Errorf("%s: table holds %d constraints, want %d", tc.name, got, n)
		}
		if _, err := c.Exec("DROP TABLE t;", nil); err != nil {
			t.Fatalf("%s: drop: %v", tc.name, err)
		}
	}
}

// checkChain writes a table of n table-level CHECK constraints, every other
// one of them explicitly named when named is set.
func checkChain(n int, named string) string {
	var b strings.Builder
	b.WriteString("CREATE TABLE t (a INT")
	for i := 0; i < n; i++ {
		if named != "" && i%2 == 0 {
			fmt.Fprintf(&b, ", CONSTRAINT %s%d CHECK (a <> %d)", named, i, i)
			continue
		}
		fmt.Fprintf(&b, ", CHECK (a <> %d)", i)
	}
	b.WriteString(");")
	return b.String()
}

// TestNestedValuesIsLinear nests VALUES 30 levels deep. A check that reads the
// rows itself and lets Inspect read them too doubles the work at every level,
// which this depth turns into a hang.
func TestNestedValuesIsLinear(t *testing.T) {
	const depth = 30
	query := strings.Repeat("VALUES ((", depth) + "SELECT 1" + strings.Repeat("))", depth)
	c := New()
	if _, err := c.Exec("CREATE DATABASE d; USE d; CREATE TABLE t (a INT)", nil); err != nil {
		t.Fatal(err)
	}
	for _, sql := range []string{
		"CREATE VIEW v AS " + query,
		"CREATE TABLE c AS " + query,
		"CREATE PROCEDURE p() BEGIN INSERT INTO t VALUES ((" + query + ")); END",
	} {
		if _, err := c.Exec(sql, nil); err != nil {
			t.Fatal(err)
		}
	}
}
