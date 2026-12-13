package catalog

import (
	"github.com/bytebase/omni/tidb/parser"
	"reflect"
	"strings"
	"testing"
)

// View columns TiDB v8.5 derives for unaliased select items and for NATURAL
// and USING joins. TiDB writes its view definitions in its own format and
// keeps USING and NATURAL as written, so the oracle compares the view's
// column names.
//
// An unaliased item is named after its source text, as TiDB names it: with
// every "*/" and every "/*!" opener dropped, in a string or a comment as well
// (a17), and held to 64 bytes after the drop (a18). SELECT * over a NATURAL or
// USING join lists the columns it joins on once, first.
//
// A name longer than 64 bytes stays the field's alias in the body and is
// listed as name_exp_N, N its position, in the view's columns (a08, a09).
// The oracle also compares SHOW CREATE VIEW, so every case pins TiDB's stored
// body as well.
//
// Not covered: TiDB rejects a WITH inside a scalar subquery of a view and a
// scalar subquery that may return more than one row (a01-a03 of the mysql
// cases).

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
	{`a04`, `SELECT (SELECT a FROM n1 GROUP BY a HAVING a > 0 ORDER BY a LIMIT 1), (SELECT DISTINCT a FROM n1 LIMIT 1) FROM n1`},
	{`a05`, `SELECT a+1, a  +  1, count(*), cast(a as char) FROM n1 GROUP BY a`},
	{`a06`, `SELECT (a), ((b)), (1), 0004, - 2, x'41', B'10', true, date '2020-01-01', ('e'), (null) FROM n1`},
	{`a07`, `SELECT a /* c */ + 1, a/*!50100 +2*/ FROM n1`},
	{`a08`, `SELECT concat('éééééééééééééééééééééééééééééééééééééééééééééééééé') FROM n1`},
	{`a09`, `SELECT a, concat('eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee') FROM n1`},
	{`a10`, `SELECT * FROM (SELECT a+1, b FROM n1) d`},
	{`a11`, `SELECT (select   1), (SELECT a FROM n1 LIMIT 1) + 0 FROM n1`},
	{`a12`, `SELECT a IN (SELECT a FROM n1), a in (1,2) FROM n1`},
	{`a13`, "SELECT a + 1 AS `x + y`, count(*) AS `count(z)` FROM n1"},
	{`a14`, `SELECT EXISTS (SELECT 1 UNION SELECT 2), a IN (SELECT 1 UNION SELECT 2) FROM n1`},
	{`a15`, "SELECT * FROM (SELECT `a`+1 FROM n1) d"},
	{`a16`, "SELECT * FROM (SELECT a AS `x``y` FROM n1) d"},
	{`a17`, "SELECT a */*c*/3, a + '*/', concat('/**/!x', b), a /*!50100 */*/*c*/3, a + 1 -- t */\n, b FROM n1"},
	{`a18`, "SELECT concat('xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx*/*/*/*/') FROM n1"},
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
}

// viewNameCatalog creates viewNameSchema and every case's view in a fresh
// catalog.
func viewNameCatalog(t *testing.T) *Catalog {
	t.Helper()
	c := New()
	script := "CREATE DATABASE test; USE test; " + strings.Join(viewNameSchema, "; ") + ";"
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
// checks against TiDB.
func TestViewNamesAndJoinColumns(t *testing.T) {
	c := viewNameCatalog(t)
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
		"a06": {"(a)", "((b))", "1", "0004", "- 2", "x'41'", "B'10'", "TRUE", "date '2020-01-01'", "e", "NULL"},
		"a07": {"a /* c  + 1", "a +2"},
		"a13": {"x + y", "count(z)"},
		"a08": {"name_exp_1"},
		"a09": {"a", "name_exp_2"},
		"b06": {"k1", "k2", "b", "a"},
		"b17": {"k", "u1", "q1", "q2", "p1", "s1", "s2"},
	} {
		if got := c.GetDatabase("test").Views[name].Columns; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: columns %q, want %q", name, got, want)
		}
	}
	// TiDB keeps USING and NATURAL as written.
	for name, want := range map[string]string{
		"b01": "FROM (`test`.`j1` JOIN `test`.`j2` USING (`k1`)) JOIN `test`.`j3` USING (`k2`)",
		"b06": "FROM `test`.`j1` RIGHT JOIN `test`.`j2` USING (`k1`)",
		"b12": "FROM (SELECT `k1` AS `k1`,`a` AS `a` FROM `test`.`j1`) AS `d` JOIN `test`.`j2` USING (`k1`)",
		"b23": "AS SELECT `test`.`q`.`q1` AS `q1`,`test`.`q`.`q2` AS `q2`,`test`.`p`.`k` AS `k`,`test`.`p`.`p1` AS `p1` FROM `test`.`p` NATURAL RIGHT JOIN `test`.`q`",
	} {
		if got := c.ShowCreateView("test", name); !strings.HasSuffix(got, want) {
			t.Errorf("%s: %s\nwant it to end with %s", name, got, want)
		}
	}
}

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

// TestViewNamesAndJoinColumnsOracle creates every case's view on TiDB and
// compares its columns in information_schema with the catalog's.
func TestViewNamesAndJoinColumnsOracle(t *testing.T) {
	tc := startTiDBForCatalog(t)
	mustExecTiDB(t, tc, "DROP DATABASE IF EXISTS omni_view_names")
	mustExecTiDB(t, tc, "CREATE DATABASE omni_view_names")
	mustExecTiDB(t, tc, "USE omni_view_names")
	t.Cleanup(func() { _, _ = tc.db.ExecContext(tc.ctx, "DROP DATABASE IF EXISTS omni_view_names") })
	for _, stmt := range viewNameSchema {
		mustExecTiDB(t, tc, stmt)
	}
	c := viewNameCatalog(t)
	for _, v := range viewNameCases {
		if _, err := tc.db.ExecContext(tc.ctx, "CREATE VIEW "+v.name+" AS "+v.sql); err != nil {
			t.Errorf("%s: TiDB rejects %s: %v", v.name, v.sql, err)
			continue
		}
		rows, err := tc.db.QueryContext(tc.ctx, "SELECT COLUMN_NAME, COLUMN_TYPE FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = 'omni_view_names' AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION", v.name)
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
		if got := c.GetDatabase("test").Views[v.name].Columns; !reflect.DeepEqual(got, cols) {
			t.Errorf("%s: catalog columns %q, TiDB columns %q", v.name, got, cols)
		}
		if got := viewColumnTypes(c, "test", v.name); strings.HasPrefix(v.name, "b") && !reflect.DeepEqual(got, types) {
			t.Errorf("%s: %s\n  catalog: %q\n     TiDB: %q", v.name, v.sql, got, types)
		}
		var name, ddl, cs, coll string
		if err := tc.db.QueryRowContext(tc.ctx, "SHOW CREATE VIEW "+v.name).Scan(&name, &ddl, &cs, &coll); err != nil {
			t.Fatal(err)
		}
		ddl = strings.ReplaceAll(ddl, "`omni_view_names`.", "`test`.")
		if got := c.ShowCreateView("test", v.name); got != ddl {
			t.Errorf("%s: SHOW CREATE VIEW\n catalog: %s\n    TiDB: %s", v.name, got, ddl)
		}
	}
}
