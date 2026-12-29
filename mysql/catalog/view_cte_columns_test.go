package catalog

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// TestViewColumnsThroughCTE holds the type, nullability and collation of a
// view's column read through a common table expression to what mysql:8.0.46
// stored in information_schema.COLUMNS for the same body, probed on the server
// with the same table. A column of a recursive one is typed by the query
// blocks that do not read it and is nullable (WITH (Common Table
// Expressions), MySQL 8.0 Reference Manual).
func TestViewColumnsThroughCTE(t *testing.T) {
	c := New()
	mustExec(t, c, `CREATE DATABASE rel; USE rel;
		CREATE TABLE t (a INT, b INT NOT NULL, c VARCHAR(10) COLLATE utf8mb4_bin, d DECIMAL(6,2), e DATETIME,
			f DOUBLE, g BIGINT UNSIGNED NOT NULL, h CHAR(3) NOT NULL DEFAULT 'x',
			l VARCHAR(5) CHARACTER SET latin1 NOT NULL, s SMALLINT);`)
	type col struct {
		name, typ string
		nullable  bool
		collation string
	}
	for _, tc := range []struct {
		body string
		want []col
	}{
		{"WITH c AS (SELECT a FROM t) SELECT a FROM c", []col{{"a", "int", true, ""}}},
		{"WITH c AS (SELECT a, b, c, d, e, f, g, h, l FROM t) SELECT * FROM c", []col{
			{"a", "int", true, ""},
			{"b", "int", false, ""},
			{"c", "varchar(10)", true, "utf8mb4_bin"},
			{"d", "decimal(6,2)", true, ""},
			{"e", "datetime", true, ""},
			{"f", "double", true, ""},
			{"g", "bigint unsigned", false, ""},
			{"h", "char(3)", false, "utf8mb4_0900_ai_ci"},
			{"l", "varchar(5)", false, "latin1_swedish_ci"},
		}},
		{"WITH c (x) AS (SELECT b + 1 FROM t) SELECT x FROM c", []col{{"x", "bigint", false, ""}}},
		{"WITH c (x) AS (SELECT l FROM t) SELECT x FROM c", []col{{"x", "varchar(5)", false, "latin1_swedish_ci"}}},
		{"WITH c AS (SELECT 1 AS one, 'x' AS s, NOW() AS n) SELECT one, s, n FROM c", []col{
			{"one", "int", false, ""},
			{"s", "varchar(1)", false, ""},
			{"n", "datetime", false, ""},
		}},
		{"WITH c AS (SELECT a FROM t), c2 AS (SELECT a FROM c) SELECT a FROM c2", []col{{"a", "int", true, ""}}},
		{"WITH c AS (SELECT a FROM t UNION SELECT b FROM t) SELECT a FROM c", []col{{"a", "int", true, ""}}},
		{"WITH RECURSIVE r (n, s) AS (SELECT b, c FROM t UNION ALL SELECT n + 1, s FROM r WHERE n < 3) SELECT n, s FROM r", []col{
			{"n", "int", true, ""},
			{"s", "varchar(10)", true, "utf8mb4_bin"},
		}},
		{"WITH RECURSIVE r (n) AS (SELECT s FROM t UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT n FROM r", []col{{"n", "smallint", true, ""}}},
		{"WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT n + 1 AS n1 FROM r", []col{{"n1", "bigint", true, ""}}},
		// RECURSIVE where the expression does not read itself.
		{"WITH RECURSIVE r AS (SELECT a FROM t) SELECT a FROM r", []col{{"a", "int", true, ""}}},
		// A column of a set operation has the type its query blocks combine to.
		{"SELECT SUM(x) AS s FROM (SELECT CAST(1 AS DECIMAL(6,2)) AS x UNION ALL SELECT CAST(2 AS DECIMAL(6,2))) d", []col{{"s", "decimal(28,2)", true, ""}}},
		{"SELECT SUM(x) AS s FROM (SELECT CAST(1 AS DECIMAL(6,2)) AS x UNION ALL SELECT CAST(2 AS DECIMAL(8,3))) d", []col{{"s", "decimal(30,3)", true, ""}}},
		{"WITH w AS (SELECT d AS x FROM t UNION ALL SELECT d FROM t) SELECT SUM(x) AS s FROM w", []col{{"s", "decimal(28,2)", true, ""}}},
		// A combined type the resolved types do not hold, a binary string,
		// is the first block's.
		{"SELECT x + 1 AS y FROM (SELECT CAST('1' AS BINARY(3)) AS x UNION ALL SELECT CAST('2' AS BINARY(3))) d", []col{{"y", "double", true, ""}}},
		// A reference to a same-named expression declared inside the body
		// is not a recursive one.
		{"WITH c AS (WITH c AS (SELECT b FROM t) SELECT b FROM c UNION ALL SELECT b FROM t) SELECT b FROM c", []col{{"b", "int", false, ""}}},
		{"WITH RECURSIVE c AS (WITH c AS (SELECT b FROM t) SELECT b FROM c UNION ALL SELECT b FROM t) SELECT b FROM c", []col{{"b", "int", false, ""}}},
		{"SELECT x FROM (WITH c AS (WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION ALL SELECT 2 AS x) SELECT CAST(x AS SIGNED) AS x FROM c) d", []col{{"x", "bigint", false, ""}}},
		{"WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT 2 UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT n + 1 AS n1 FROM r", []col{{"n1", "bigint", true, ""}}},
		// ISNULL, FIELD and INTERVAL are never NULL, over a column read
		// through a derived table or common table expression too.
		{"SELECT x FROM (SELECT CAST(ISNULL(a) AS SIGNED) AS x FROM (SELECT a FROM t) d) e", []col{{"x", "bigint", false, ""}}},
		{"SELECT x FROM (SELECT CAST(FIELD(a, 1) AS SIGNED) AS x FROM (SELECT a FROM t) d) e", []col{{"x", "bigint", false, ""}}},
		{"SELECT x FROM (SELECT CAST(INTERVAL(a, 1, 2) AS SIGNED) AS x FROM (SELECT a FROM t) d) e", []col{{"x", "bigint", false, ""}}},
		{"WITH w AS (SELECT a FROM t), w2 AS (SELECT CAST(ISNULL(a) AS SIGNED) AS x FROM w) SELECT x FROM w2", []col{{"x", "bigint", false, ""}}},
		// Expressions that each read the one before twice.
		{"WITH c0 AS (SELECT 'x' AS x), c1 AS (SELECT x FROM c0 UNION ALL SELECT x FROM c0), c2 AS (SELECT x FROM c1 UNION ALL SELECT x FROM c1), c3 AS (SELECT x FROM c2 UNION ALL SELECT x FROM c2) SELECT x FROM c3", []col{{"x", "varchar(1)", false, ""}}},
		{"WITH c0 AS (SELECT b AS x FROM t), c1 AS (SELECT x + x AS x FROM c0), c2 AS (SELECT x + x AS x FROM c1), c3 AS (SELECT x + x AS x FROM c2) SELECT x FROM c3", []col{{"x", "bigint", false, ""}}},
		// A query block that reads another CTE of the expression's name,
		// declared inside it, does not read the expression.
		{"WITH RECURSIVE c AS (SELECT b FROM t UNION ALL (WITH c AS (SELECT 1 AS b) SELECT b FROM c)) SELECT b FROM c", []col{{"b", "int", false, ""}}},
		// An expression over a column read through a common table
		// expression, a derived table, or both. The collation of the view's
		// own expression over one is read from the view's text, which sees
		// neither, and is not held here: mysql:8.0.46 stores utf8mb4_bin for
		// CONCAT(c, 'x').
		{"WITH c AS (SELECT d FROM t) SELECT SUM(d) AS x FROM c", []col{{"x", "decimal(28,2)", true, ""}}},
		{"WITH c AS (SELECT d FROM t) SELECT d + 1 AS x FROM c", []col{{"x", "decimal(7,2)", true, ""}}},
		{"WITH c AS (SELECT c FROM t) SELECT CONCAT(c, 'x') AS x FROM c", []col{{"x", "varchar(11)", true, ""}}},
		{"SELECT x, y FROM (WITH c AS (SELECT a, b FROM t) SELECT a + 1 AS x, b + 1 AS y FROM c) d", []col{
			{"x", "bigint", true, ""},
			{"y", "bigint", false, ""},
		}},
		{"SELECT x FROM (SELECT a + 1 AS x FROM (SELECT a FROM t) d) e", []col{{"x", "bigint", true, ""}}},
		{"WITH c AS (SELECT d FROM t UNION ALL SELECT f FROM t) SELECT x FROM (SELECT d + 1 AS x FROM c) e", []col{{"x", "double", true, ""}}},
		{"WITH c AS (SELECT a, b FROM t) SELECT x, y FROM (SELECT COALESCE(a, b) AS x, a * b AS y FROM c) e", []col{
			{"x", "bigint", false, ""},
			{"y", "bigint", true, ""},
		}},
		{"WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT SUM(n) AS x FROM r", []col{{"x", "decimal(41,0)", true, ""}}},
		{"WITH RECURSIVE r (s) AS (SELECT c FROM t UNION ALL SELECT s FROM r WHERE 0) SELECT CONCAT(s, 'x') AS x FROM r", []col{{"x", "varchar(11)", true, ""}}},
		{"SELECT y FROM (WITH RECURSIVE r (n) AS (SELECT b FROM t UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT n + 1 AS y FROM r) d", []col{{"y", "bigint", true, ""}}},
		// A derived table, as before.
		{"SELECT a, b, c FROM (SELECT a, b, c FROM t) d", []col{
			{"a", "int", true, ""},
			{"b", "int", false, ""},
			{"c", "varchar(10)", true, "utf8mb4_bin"},
		}},
	} {
		mustExec(t, c, "CREATE OR REPLACE VIEW v AS "+tc.body)
		db := c.GetDatabase("rel")
		got := c.viewColumnsToProto(db, db.Views[db.relationKey("v")])
		if len(got) != len(tc.want) {
			t.Errorf("%s: %d columns, want %d", tc.body, len(got), len(tc.want))
			continue
		}
		for i, w := range tc.want {
			g := got[i]
			if g.Name != w.name || g.Type != w.typ || g.Nullable != w.nullable {
				t.Errorf("%s: column %d is %s %s nullable=%v, want %s %s nullable=%v", tc.body, i+1, g.Name, g.Type, g.Nullable, w.name, w.typ, w.nullable)
			}
			if w.collation != "" && g.Collation != w.collation {
				t.Errorf("%s: column %s collation %q, want %q", tc.body, w.name, g.Collation, w.collation)
			}
		}
	}
}

// TestViewColumnsThroughCTEChain holds DatabaseMetadata, a CREATE TABLE
// ... SELECT, and a CREATE VIEW and ALTER VIEW whose column is a string (read
// by inferViewColumnMetadata), to time linear in a chain of common table
// expressions that each read the one before twice: they share its query,
// which is resolved once. Resolved once per reference, 40 of them would take 2^40
// resolutions. mysql:8.0.46 itself expands each reference and runs out of
// memory creating these views, so only how long the catalog takes is held
// here; TestViewColumnsThroughCTE holds the columns of shorter chains to the
// server.
func TestViewColumnsThroughCTEChain(t *testing.T) {
	const n = 40
	for _, step := range []string{
		"c%d AS (SELECT x FROM c%d UNION ALL SELECT x FROM c%d)",
		"c%d AS (SELECT x + x AS x FROM c%[2]d)",
	} {
		var b strings.Builder
		b.WriteString("WITH c0 AS (SELECT b AS x FROM t)")
		for i := 1; i <= n; i++ {
			b.WriteString(", ")
			fmt.Fprintf(&b, step, i, i-1, i-1)
		}
		with := b.String()
		body := fmt.Sprintf("%s SELECT x FROM c%d", with, n)
		concat := fmt.Sprintf("%s SELECT CONCAT('a', x) AS y FROM c%d", with, n)
		c := New()
		mustExec(t, c, "CREATE DATABASE rel; USE rel; CREATE TABLE t (b INT NOT NULL); CREATE VIEW v AS "+body)
		exec := func(sql string) func() error {
			return func() error {
				results, err := c.Exec(sql, nil)
				if err != nil {
					return err
				}
				for _, r := range results {
					if r.Error != nil {
						return r.Error
					}
				}
				return nil
			}
		}
		within(t, "DatabaseMetadata", n, step, func() error {
			c.DatabaseMetadata("rel")
			return nil
		})
		within(t, "CREATE TABLE ... SELECT", n, step, exec("CREATE TABLE k AS "+body))
		within(t, "CREATE VIEW", n, step, exec("CREATE VIEW w AS "+concat))
		within(t, "ALTER VIEW", n, step, exec("ALTER VIEW w AS "+concat))
	}
}

// within fails the test when f fails or does not return within a minute.
func within(t *testing.T, what string, n int, step string, f func() error) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- f() }()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("%s for %d expressions of the form %s: %v", what, n, step, err)
		}
	case <-time.After(time.Minute):
		t.Fatalf("%s did not return within a minute for %d expressions of the form %s", what, n, step)
	}
}

// TestCreateTableSelectThroughCTE holds the columns a CREATE TABLE ... SELECT
// makes of expressions over a column of a common table expression or a
// derived table, which it types as a view's, to what mysql:8.0.46 stored for
// the same statements (its SHOW CREATE TABLE).
func TestCreateTableSelectThroughCTE(t *testing.T) {
	for _, tc := range []struct {
		stmt string
		want []string
	}{
		{"CREATE TABLE k AS WITH c AS (SELECT d FROM t) SELECT d + 1 AS x, SUM(d) AS s FROM c GROUP BY d", []string{
			"`x` decimal(7,2) DEFAULT NULL",
			"`s` decimal(28,2) DEFAULT NULL",
		}},
		{"CREATE TABLE k AS SELECT x FROM (SELECT a + 1 AS x FROM (SELECT a FROM t) d) e", []string{"`x` bigint DEFAULT NULL"}},
		{"CREATE TABLE k AS WITH c AS (SELECT d FROM t UNION ALL SELECT f FROM t) SELECT x FROM (SELECT d + 1 AS x FROM c) e", []string{"`x` double DEFAULT NULL"}},
	} {
		c := New()
		mustExec(t, c, "CREATE DATABASE rel; USE rel; CREATE TABLE t (a INT, d DECIMAL(6,2), f DOUBLE); "+tc.stmt)
		var got []string
		for _, line := range strings.Split(c.ShowCreateTable("rel", "k"), "\n") {
			if line = strings.TrimSuffix(strings.TrimSpace(line), ","); strings.HasPrefix(line, "`") {
				got = append(got, line)
			}
		}
		if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
			t.Errorf("%s: columns\n%s\nwant\n%s", tc.stmt, strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
		}
	}
}
