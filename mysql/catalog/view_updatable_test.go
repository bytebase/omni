package catalog

import (
	"fmt"
	"testing"
)

// TestViewUpdatable holds each view's IS_UPDATABLE to what mysql:8.0.46
// stored for the same body (is_updatable_view, sql/sql_view.cc), probed on the
// server with the same tables, function and views.
func TestViewUpdatable(t *testing.T) {
	c := New()
	mustExec(t, c, `CREATE DATABASE rel; USE rel;
		CREATE TABLE t (a INT, b INT, c VARCHAR(10));
		CREATE TABLE t2 (a INT, d INT);
		CREATE FUNCTION f(x INT) RETURNS INT DETERMINISTIC RETURN x + 1;
		CREATE VIEW v_col AS SELECT a FROM t;
		CREATE VIEW v_expr AS SELECT a + 1 AS x FROM t;
		CREATE VIEW v_mixed AS SELECT a, a + 1 AS x FROM t;
		CREATE ALGORITHM = TEMPTABLE VIEW v_temp AS SELECT a FROM t;
		CREATE VIEW v0 AS SELECT a FROM t;`)
	// v17 reads t through a chain of 17 views.
	for i := 1; i <= 17; i++ {
		mustExec(t, c, fmt.Sprintf("CREATE VIEW v%d AS SELECT a FROM v%d;", i, i-1))
	}
	for _, tc := range []struct {
		body string
		want bool
	}{
		// The query merges into an outer one.
		{"SELECT a FROM t", true},
		{"SELECT a FROM t ORDER BY a", true},
		{"SELECT a FROM t WINDOW w AS (ORDER BY a)", true},
		{"SELECT a FROM t FOR UPDATE", true},
		{"SELECT a FROM t WITH CHECK OPTION", true},
		{"(SELECT a FROM t)", true},
		{"TABLE t", true},
		{"SELECT 1 AS one", false},
		{"SELECT 1 AS one FROM DUAL", false},
		{"VALUES ROW(1, 2)", false},
		{"SELECT a FROM t LIMIT 2", false},
		{"SELECT a FROM t LIMIT 1 OFFSET 0", false},
		{"SELECT a, ROW_NUMBER() OVER () AS rn FROM t", false},
		{"SELECT a, SUM(b) OVER () AS s FROM t", false},
		{"SELECT COUNT(*) OVER w AS n, a FROM t WINDOW w AS ()", false},
		{"SELECT a FROM t UNION SELECT a FROM t2", false},
		{"SELECT DISTINCT a FROM t", false},
		{"SELECT a FROM t GROUP BY a", false},
		{"SELECT SUM(a) AS s FROM t", false},
		{"SELECT a FROM t HAVING a > 0", false},
		{"SELECT a, ANY_VALUE(b) AS ab FROM t", true},
		// An aggregate of a subquery is the subquery's.
		{"SELECT a, (SELECT MAX(d) FROM t2) AS m FROM t", true},
		{"SELECT a FROM t WHERE b > (SELECT COUNT(*) FROM t2)", true},
		// One column of the select list is a column.
		{"SELECT a + 1 AS x FROM t", false},
		{"SELECT a, a + 1 AS x FROM t", true},
		{"SELECT a, 1 AS one FROM t", true},
		{"SELECT (a) FROM t", true},
		{"SELECT * FROM t", true},
		{"SELECT f(a) AS y FROM t", false},
		{"SELECT CAST(a AS CHAR) AS s FROM t", false},
		{"SELECT CONVERT(c USING utf8mb4) AS cc FROM t", false},
		{"SELECT -a AS na FROM t", false},
		{"SELECT ANY_VALUE(b) AS ab FROM t", false},
		{"SELECT a COLLATE utf8mb4_bin AS ac FROM (SELECT c AS a FROM t) q", true},
		// A column of a view or a derived table counts whatever it is
		// computed from.
		{"SELECT x FROM v_mixed", true},
		{"SELECT x FROM (SELECT a + 1 AS x FROM t) d", true},
		{"SELECT n FROM (SELECT COUNT(*) AS n FROM t) d", true},
		{"WITH c AS (SELECT a + 1 AS x FROM t) SELECT x FROM c", true},
		// FROM holds a relation rows can be written through.
		{"SELECT x FROM v_expr", false},
		{"SELECT a FROM v_temp", false},
		{"SELECT a FROM v_col", true},
		{"SELECT v_temp.a, t2.d FROM v_temp JOIN t2 ON v_temp.a = t2.a", true},
		{"SELECT d FROM v_temp JOIN t2 USING (a)", true},
		{"SELECT a FROM (SELECT a FROM v_temp) d", true},
		{"SELECT a FROM (SELECT a FROM t LIMIT 1) d", true},
		{"SELECT TABLE_NAME FROM information_schema.TABLES", false},
		// No relation is the inner side of an outer join.
		{"SELECT t.a, t2.d FROM t JOIN t2 ON t.a = t2.a", true},
		{"SELECT t.a FROM t CROSS JOIN t2", true},
		{"SELECT t.a FROM t STRAIGHT_JOIN t2 ON t.a = t2.a", true},
		{"SELECT t2.d FROM t2 NATURAL JOIN t", true},
		{"SELECT t.a, t2.d FROM t LEFT JOIN t2 ON t.a = t2.a", false},
		{"SELECT t.a, t2.d FROM t RIGHT JOIN t2 ON t.a = t2.a", false},
		{"SELECT a, b FROM t LEFT JOIN t2 USING (a)", false},
		{"SELECT * FROM t2 NATURAL LEFT JOIN t", false},
		{"SELECT t.a FROM t JOIN (t2 LEFT JOIN v_col ON t2.a = v_col.a) ON t.a = t2.a", false},
		// The only table in FROM is not read again.
		{"SELECT a FROM t WHERE a IN (SELECT a FROM t)", false},
		{"SELECT a FROM rel.t WHERE a IN (SELECT a FROM t)", false},
		{"SELECT a FROM t AS t1 WHERE a IN (SELECT a FROM t AS t9)", false},
		{"SELECT t.a FROM t WHERE EXISTS (SELECT 1 FROM t AS t3 WHERE t3.b = t.b)", false},
		{"SELECT a, (SELECT MAX(a) FROM t) AS m FROM t", false},
		{"SELECT a FROM t ORDER BY (SELECT MAX(a) FROM t)", false},
		{"SELECT a FROM t WHERE a = 1 AND b IN (SELECT d FROM t2 WHERE d IN (SELECT b FROM t))", false},
		{"SELECT a FROM t WHERE a IN (SELECT a FROM v_col)", false},
		{"SELECT a FROM t WHERE a IN (SELECT a FROM v_temp)", false},
		{"WITH c AS (SELECT a FROM t) SELECT a FROM t WHERE a IN (SELECT a FROM c)", false},
		{"SELECT a FROM t WHERE a IN (SELECT a FROM t2)", true},
		{"SELECT a FROM t WHERE a = (SELECT 1)", true},
		{"SELECT a, (SELECT MAX(d) FROM t2 WHERE d > (SELECT MIN(d) FROM t2)) AS m FROM t", true},
		{"SELECT (SELECT 1 FROM t LIMIT 1) AS s, a FROM t2 WHERE a IN (SELECT a FROM t)", true},
		{"SELECT a FROM t2 WHERE a IN (SELECT a FROM t) AND d IN (SELECT a FROM t)", true},
		{"SELECT (SELECT 1 FROM t2 LIMIT 1) AS s, a FROM t2", false},
		{"SELECT a FROM t WHERE a IN (WITH c AS (SELECT MAX(a) AS a FROM t) SELECT a FROM c)", false},
		{"SELECT a FROM t WHERE a IN (WITH c AS (SELECT a FROM t2) SELECT a FROM c)", true},
		{"SELECT a FROM t WHERE a IN (WITH c AS (SELECT a FROM t2) SELECT a FROM c WHERE a IN (SELECT a FROM t))", false},
		{"SELECT a, (SELECT MAX(a) FROM v17) AS m FROM t", false},
		{"(SELECT a FROM t) ORDER BY (SELECT MAX(a) FROM t)", false},
		{"((SELECT a FROM t)) ORDER BY (SELECT MAX(a) FROM t)", false},
		{"(SELECT a FROM t ORDER BY a) ORDER BY (SELECT MAX(a) FROM t)", false},
		{"(SELECT a FROM t) ORDER BY (SELECT MAX(a) FROM t2)", true},
		{"(SELECT a FROM t) ORDER BY a", true},
		{"(SELECT a FROM t) LIMIT 1", false},
		// A view or a derived table in FROM is not held to it.
		{"SELECT a FROM v_col WHERE a IN (SELECT a FROM v_col)", true},
		{"SELECT a FROM v_col WHERE a IN (SELECT a FROM t)", true},
		{"SELECT a FROM (SELECT a FROM t) d WHERE a IN (SELECT a FROM t)", true},
		{"WITH c AS (SELECT a FROM t) SELECT a FROM c WHERE a IN (SELECT a FROM t)", true},
	} {
		results, err := c.Exec("CREATE OR REPLACE VIEW v AS "+tc.body, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := results[0].Error; err != nil {
			t.Errorf("%s: %v", tc.body, err)
			continue
		}
		if got := c.GetDatabase("rel").Views["v"].IsUpdatable; got != tc.want {
			t.Errorf("%s: IS_UPDATABLE %s, want %s", tc.body, yesNo(got), yesNo(tc.want))
		}
	}
}
