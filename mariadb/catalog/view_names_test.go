package catalog

import (
	"context"
	"fmt"
	"github.com/bytebase/omni/mariadb/parser"
	"reflect"
	"regexp"
	"strings"
	"testing"
)

// View columns and column references MariaDB 11.8 writes for unaliased select
// items and for NATURAL and USING joins. The catalog writes view definitions
// in MySQL 8.0's format, which MariaDB's differs from, so the oracle compares
// what does not depend on the format: the view's column names, and the
// qualified column references of its definition in order.
//
// An unaliased item is named after its source text, as MariaDB names it, and
// a NATURAL or USING join over a join qualifies each column it joins on by the
// table its input takes it from.

// viewNameSchema gives every column the b cases join its own length, so a view
// column's type tells which table's column it is.
var viewNameSchema = []string{
	`CREATE TABLE n1 (a INT, b INT)`,
	`CREATE TABLE j1 (k1 VARCHAR(11), a VARCHAR(12))`,
	`CREATE TABLE j2 (k1 VARCHAR(21), k2 VARCHAR(22), b VARCHAR(23))`,
	`CREATE TABLE j3 (k2 VARCHAR(31), k3 VARCHAR(32), c VARCHAR(33))`,
	`CREATE TABLE j4 (k3 VARCHAR(41), d VARCHAR(42))`,
	`CREATE TABLE j5 (a VARCHAR(51), k1 VARCHAR(52), b VARCHAR(53), k2 VARCHAR(54))`,
	`CREATE TABLE p (k VARCHAR(61), p1 VARCHAR(62))`,
	`CREATE TABLE q (q1 VARCHAR(71), q2 VARCHAR(72))`,
	`CREATE TABLE r (r1 VARCHAR(81), k VARCHAR(82))`,
	`CREATE TABLE s (s1 VARCHAR(91), s2 VARCHAR(92))`,
	`CREATE TABLE u (k VARCHAR(101), u1 VARCHAR(102))`,
}

var viewNameCases = []struct{ name, sql string }{
	{`a01`, `SELECT (WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION SELECT 2) FROM n1`},
	{`a02`, `select (with c as (select 1 as x) select x from   c union select 2) from n1`},
	{`a03`, `SELECT (SELECT 1 UNION SELECT 2) FROM n1`},
	{`a04`, `SELECT (SELECT a FROM n1 GROUP BY a HAVING a > 0 ORDER BY a LIMIT 1), (SELECT DISTINCT a FROM n1 LIMIT 1) FROM n1`},
	{`a05`, `SELECT a+1, a  +  1, count(*), cast(a as char) FROM n1 GROUP BY a`},
	{`a06`, `SELECT (a), ((b)), (1), 0004, - 2, x'41', B'10', true, date '2020-01-01', ('e'), (null) FROM n1`},
	{`a07`, `SELECT a /* c */ + 1, a/*!50100 +2*/ FROM n1`},
	{`a08`, `SELECT concat('éééééééééééééééééééééééééééééééééééééééééééééééééé') FROM n1`},
	{`a09`, `SELECT concat('eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee') FROM n1`},
	{`a10`, `SELECT * FROM (SELECT a+1, b FROM n1) d`},
	{`a11`, `SELECT (select   1), (SELECT a FROM n1 LIMIT 1) + 0 FROM n1`},
	{`a12`, `SELECT a IN (SELECT a FROM n1), a in (1,2) FROM n1`},
	{`a13`, "SELECT a + 1 AS `x + y`, count(*) AS `count(z)` FROM n1"},
	{`a14`, `SELECT EXISTS (SELECT 1 UNION SELECT 2), a IN (SELECT 1 UNION SELECT 2) FROM n1`},
	{`a15`, "SELECT * FROM (SELECT `a`+1 FROM n1) d"},
	{`a16`, "SELECT * FROM (SELECT a AS `x``y` FROM n1) d"},
	{`a17`, `SELECT a /*! + 1 /*! + 2 */ */*c*/3 FROM n1`},
	{`b01`, `SELECT * FROM (j1 JOIN j2 USING (k1)) JOIN j3 USING (k2)`},
	{`b02`, `SELECT * FROM j3 JOIN (j1 JOIN j2 USING (k1)) USING (k2)`},
	{`b03`, `SELECT j1.a, k2, c FROM (j1 JOIN j2 ON j1.k1 = j2.k1) JOIN j3 USING (k2)`},
	{`b04`, `SELECT * FROM (j1 NATURAL JOIN j2) NATURAL JOIN j3`},
	{`b05`, `SELECT * FROM j3 NATURAL JOIN (j1 NATURAL JOIN j2)`},
	{`b06`, `SELECT * FROM j1 RIGHT JOIN j2 USING (k1)`},
	{`b07`, `SELECT k1 FROM j1 RIGHT JOIN j2 USING (k1)`},
	{`b08`, `SELECT * FROM (j1 RIGHT JOIN j2 USING (k1)) JOIN j3 USING (k2)`},
	{`b09`, `SELECT * FROM (j1 JOIN j2 USING (k1)) RIGHT JOIN j3 USING (k2)`},
	{`b10`, `SELECT * FROM j1 NATURAL RIGHT JOIN j2`},
	{`b11`, `SELECT * FROM ((j1 JOIN j2 USING (k1)) JOIN j3 USING (k2)) JOIN j4 USING (k3)`},
	{`b12`, `SELECT * FROM (SELECT k1, a FROM j1) d JOIN j2 USING (k1)`},
	{`b13`, `SELECT * FROM j2 JOIN (SELECT k2, c FROM j3) d USING (k2)`},
	{`b14`, `SELECT * FROM (SELECT k1, a FROM j1) d NATURAL JOIN j2`},
	{`b15`, `SELECT * FROM j5 JOIN (SELECT k1, k2 FROM j2) d USING (k2, k1)`},
	{`b16`, `SELECT * FROM j1 RIGHT JOIN j2 USING (k1) WHERE k1 > 0 ORDER BY k1`},
	{`b17`, `SELECT * FROM u JOIN ((q RIGHT JOIN p ON 1=1) JOIN s ON 1=1) USING (k)`},
	{`b18`, `SELECT * FROM (p JOIN r USING (k)) RIGHT JOIN q ON 1=1`},
	{`b19`, `SELECT * FROM j1 JOIN j2 USING (K1)`},
	{`b20`, `SELECT * FROM j4, j1 JOIN j2 USING (k1)`},
	{`b21`, `SELECT * FROM j4 JOIN j1 ON j4.d = j1.a JOIN j2 USING (k1)`},
	{`b22`, `SELECT * FROM u JOIN (q RIGHT JOIN (s RIGHT JOIN p ON 1=1) ON 1=1) USING (k)`},
	{`b23`, `SELECT * FROM p NATURAL RIGHT JOIN q`},
	{`b24`, `SELECT * FROM u NATURAL JOIN (p NATURAL RIGHT JOIN q)`},
	{`b25`, `SELECT * FROM (q NATURAL LEFT JOIN p) NATURAL JOIN u`},
	{`b26`, `SELECT * FROM r JOIN p USING (k)`},
	{`b27`, `SELECT * FROM j2 RIGHT JOIN (SELECT a, k1, k2 FROM j5) d USING (k2, k1)`},
	{`b28`, `SELECT * FROM (SELECT * FROM j1 RIGHT JOIN j2 USING (k1)) d`},
	{`b29`, `SELECT * FROM j1 RIGHT JOIN (j2 RIGHT JOIN j3 USING (k2)) USING (k1)`},
	{`b30`, `SELECT * FROM (j1 RIGHT JOIN j2 USING (k1)) RIGHT JOIN (SELECT k2, k1 FROM j5) d USING (k1, k2)`},
	{`b31`, `SELECT * FROM (j1 JOIN j2 USING (k1)) JOIN (SELECT k1 FROM j5) d USING (k1)`},
	{`b32`, `SELECT j2.* FROM j1 JOIN j2 USING (k1)`},
	{`b33`, `SELECT j1.* FROM j1 RIGHT JOIN j2 USING (k1)`},
	{`b34`, `SELECT * FROM j2 RIGHT JOIN (SELECT b, k2, k1 FROM j5) d USING (k2, b, k1)`},
	{`b35`, `SELECT * FROM j2 NATURAL RIGHT JOIN (SELECT b, k2, k1 FROM j5) d`},
	{`b36`, `SELECT * FROM (j3 RIGHT JOIN j2 USING (k2)) NATURAL RIGHT JOIN (SELECT k1, k2 FROM j5) d`},
	{`b37`, `SELECT * FROM (SELECT k1, k2 FROM j5) d RIGHT JOIN (j2 JOIN j3 USING (k2)) USING (k2, k1)`},
	{`b38`, `SELECT * FROM (j2 RIGHT JOIN (SELECT k2, k1 FROM j5) d USING (k1, k2)) RIGHT JOIN (SELECT k1, k2 FROM j5) e USING (k1, k2)`},
}

// viewNameCatalog creates viewNameSchema and every case's view in a fresh
// catalog.
func viewNameCatalog(t *testing.T, database string) *Catalog {
	t.Helper()
	c := New()
	script := "CREATE DATABASE " + database + "; USE " + database + "; " + strings.Join(viewNameSchema, "; ") + ";"
	for _, tc := range viewNameCases {
		script += "\nCREATE VIEW " + tc.name + " AS " + tc.sql + ";"
	}
	results, err := c.Exec(script, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Error != nil {
			t.Fatalf("statement %d: %v", r.Index, r.Error)
		}
	}
	return c
}

// TestViewNamesAndJoinColumns pins columns TestViewNamesAndJoinColumnsOracle
// checks against MariaDB.
func TestViewNamesAndJoinColumns(t *testing.T) {
	c := viewNameCatalog(t, "test")
	// A name can hold a backtick, from a quoted identifier or the source text
	// of an unaliased item, and is written with it doubled, so the definition
	// parses back.
	for _, name := range []string{"a15", "a16"} {
		def := c.GetDatabase("test").Views[name].Definition
		if _, err := parser.Parse(def); err != nil {
			t.Errorf("%s: definition does not parse: %v\n%s", name, err, def)
		}
	}
	for name, want := range map[string][]string{
		"a01": {"(WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION SELECT 2)"},
		"a02": {"(with c as (select 1 as x) select x from   c union select 2)"},
		"a06": {"a", "b", "1", "0004", "- 2", "x'41'", "B'10'", "TRUE", "date '2020-01-01'", "e", "NULL"},
		"a07": {"a /* c */ + 1", "a +2"},
		"a13": {"x + y", "count(z)"},
		"b06": {"k1", "k2", "b", "a"},
		"b17": {"k", "u1", "q1", "q2", "p1", "s1", "s2"},
	} {
		if got := c.GetDatabase("test").Views[name].Columns; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: columns %q, want %q", name, got, want)
		}
	}
	for name, want := range map[string]string{
		"b01": "from ((`j1` join `j2` on(`j1`.`k1` = `j2`.`k1`)) join `j3` on(`j2`.`k2` = `j3`.`k2`))",
		"b06": "from (`j2` left join `j1` on(`j1`.`k1` = `j2`.`k1`))",
		"b12": "from ((select `j1`.`k1` AS `k1`,`j1`.`a` AS `a` from `j1`) `d` join `j2` on(`d`.`k1` = `j2`.`k1`))",
		"b23": "AS select `q`.`q1` AS `q1`,`q`.`q2` AS `q2`,`p`.`k` AS `k`,`p`.`p1` AS `p1` from (`q` left join `p` on(1))",
	} {
		if got := c.ShowCreateView("test", name); !strings.HasSuffix(got, want) {
			t.Errorf("%s: %s\nwant it to end with %s", name, got, want)
		}
	}
}

var qualifiedColumnRef = regexp.MustCompile("`[^`]+`\\.`[^`]+`")

// viewColumnTypes returns the name and type of each column the catalog's
// metadata gives a view.
func viewColumnTypes(c *Catalog, database, view string) []string {
	var out []string
	for _, v := range c.DatabaseMetadata(database).Schemas[0].Views {
		if v.Name == view {
			for _, col := range v.Columns {
				out = append(out, col.Name+" "+col.Type)
			}
		}
	}
	return out
}

// TestViewNamesAndJoinColumnsOracle creates every case's view on MariaDB 11.8
// and compares its columns in information_schema, and the qualified column
// references of its SHOW CREATE VIEW, with the catalog's.
func TestViewNamesAndJoinColumnsOracle(t *testing.T) {
	db := mariadbDatabase(t)
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// A view's definition names its database, so the catalog's must match.
	var database string
	if err := conn.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&database); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range viewNameSchema {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	c := viewNameCatalog(t, database)
	for _, tc := range viewNameCases {
		if _, err := conn.ExecContext(ctx, "CREATE VIEW "+tc.name+" AS "+tc.sql); err != nil {
			t.Errorf("%s: MariaDB rejects %s: %v", tc.name, tc.sql, err)
			continue
		}
		var name, show, cs, coll string
		if err := conn.QueryRowContext(ctx, "SHOW CREATE VIEW "+tc.name).Scan(&name, &show, &cs, &coll); err != nil {
			t.Fatal(err)
		}
		rows, err := conn.QueryContext(ctx, "SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION", database, tc.name)
		if err != nil {
			t.Fatal(err)
		}
		var cols, types []string
		for rows.Next() {
			var col, typ string
			if err := rows.Scan(&col, &typ); err != nil {
				t.Fatal(err)
			}
			cols = append(cols, col)
			types = append(types, col+" "+typ)
		}
		rows.Close()
		if got := c.GetDatabase(database).Views[tc.name].Columns; !reflect.DeepEqual(got, cols) {
			t.Errorf("%s: catalog columns %q, MariaDB columns %q", tc.name, got, cols)
		}
		if got := viewColumnTypes(c, database, tc.name); strings.HasPrefix(tc.name, "b") && !reflect.DeepEqual(got, types) {
			t.Errorf("%s: %s\n  catalog: %q\n  MariaDB: %q", tc.name, tc.sql, got, types)
		}
		mine := c.ShowCreateView(database, tc.name)
		if got, want := qualifiedColumnRef.FindAllString(mine, -1), qualifiedColumnRef.FindAllString(show, -1); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: catalog references %q, MariaDB references %q\ncatalog: %s\nMariaDB: %s", tc.name, got, want, mine, show)
		}
	}
}

// invisibleSchema gives every column its own length, as viewNameSchema does.
var invisibleSchema = []string{
	`CREATE TABLE i1 (k VARCHAR(11), a VARCHAR(12) INVISIBLE, b VARCHAR(13))`,
	`CREATE TABLE i2 (k VARCHAR(21) INVISIBLE, a VARCHAR(22), c VARCHAR(23))`,
	`CREATE TABLE i3 (k VARCHAR(31) INVISIBLE, a VARCHAR(32) INVISIBLE, d VARCHAR(33))`,
	`CREATE TABLE i4 (k VARCHAR(41), a VARCHAR(42), e VARCHAR(43))`,
	`CREATE TABLE i5 (k VARCHAR(51), b VARCHAR(52))`,
	`CREATE TABLE i6 (a VARCHAR(61), g VARCHAR(62))`,
	`CREATE TABLE i7 (h VARCHAR(71))`,
}

// invisibleViews list tables with INVISIBLE columns. MariaDB lists such a
// column for no star, not even one that a USING join joins on, and a NATURAL
// join does not join on it.
var invisibleViews = []string{
	`SELECT * FROM i1`,
	`SELECT x.*, x.a FROM i1 x`,
	`SELECT * FROM i1 JOIN i2 ON i1.k = i2.k`,
	`SELECT * FROM i1 JOIN i2 USING (k)`,
	`SELECT i2.* FROM i1 JOIN i2 USING (k)`,
	`SELECT * FROM i2 JOIN i1 USING (k)`,
	`SELECT * FROM i2 JOIN i3 USING (k)`,
	`SELECT * FROM i2 JOIN i3 USING (k, a)`,
	`SELECT * FROM i1 RIGHT JOIN i2 USING (k)`,
	`SELECT * FROM i1 NATURAL JOIN i2`,
	`SELECT * FROM i1 NATURAL JOIN i4`,
	`SELECT * FROM i1 NATURAL RIGHT JOIN i4`,
	`SELECT * FROM i3 NATURAL JOIN i4`,
	`SELECT * FROM (i2 JOIN i3 USING (k)) NATURAL JOIN i4`,
	`SELECT * FROM (i2 JOIN i1 USING (k)) NATURAL JOIN i5`,
	`SELECT * FROM (i1 RIGHT JOIN i2 USING (k)) NATURAL JOIN i5`,
	`SELECT * FROM (i1 JOIN i2 ON i1.k = i2.k) NATURAL JOIN i6`,
	`SELECT * FROM (i2 JOIN i3 USING (k)) JOIN i7 ON i7.h = i2.c`,
	`SELECT * FROM (SELECT * FROM i2 JOIN i3 USING (k)) d`,
	`SELECT * FROM (SELECT a, b FROM i1) d JOIN i3 USING (a)`,
	`SELECT * FROM v2`,
}

// TestInvisibleColumnsOracle creates each view on MariaDB 11.8 and in the
// catalog, and compares their column names and types, and the qualified column
// references of their definitions.
func TestInvisibleColumnsOracle(t *testing.T) {
	db := mariadbDatabase(t)
	ctx := context.Background()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	var database string
	if err := conn.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&database); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range invisibleSchema {
		if _, err := conn.ExecContext(ctx, stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	c := invisibleCatalog(t, database)
	for i, sql := range invisibleViews {
		name := fmt.Sprintf("v%d", i+1)
		create := "CREATE VIEW " + name + " AS " + sql
		if _, err := conn.ExecContext(ctx, create); err != nil {
			t.Errorf("MariaDB rejects %s: %v", sql, err)
			continue
		}
		results, err := c.Exec(create, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := results[0].Error; err != nil {
			t.Errorf("%s: %v", sql, err)
			continue
		}
		var view, show, cs, coll string
		if err := conn.QueryRowContext(ctx, "SHOW CREATE VIEW "+name).Scan(&view, &show, &cs, &coll); err != nil {
			t.Fatal(err)
		}
		mine := c.ShowCreateView(database, name)
		if got, want := qualifiedColumnRef.FindAllString(mine, -1), qualifiedColumnRef.FindAllString(show, -1); !reflect.DeepEqual(got, want) {
			t.Errorf("%s\ncatalog: %s\nMariaDB: %s", sql, mine, show)
		}
		rows, err := conn.QueryContext(ctx, "SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION", database, name)
		if err != nil {
			t.Fatal(err)
		}
		var want []string
		for rows.Next() {
			var col string
			if err := rows.Scan(&col); err != nil {
				t.Fatal(err)
			}
			want = append(want, col)
		}
		if err := rows.Err(); err != nil {
			t.Fatal(err)
		}
		rows.Close()
		if got := viewColumnTypes(c, database, name); !reflect.DeepEqual(got, want) {
			t.Errorf("%s\ncatalog: %q\nMariaDB: %q", sql, got, want)
		}
	}
}

// invisibleCatalog creates invisibleSchema in a fresh catalog.
func invisibleCatalog(t *testing.T, database string) *Catalog {
	t.Helper()
	c := New()
	script := "CREATE DATABASE " + database + "; USE " + database + "; " + strings.Join(invisibleSchema, "; ") + ";"
	results, err := c.Exec(script, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range results {
		if r.Error != nil {
			t.Fatalf("statement %d: %v", r.Index, r.Error)
		}
	}
	return c
}
