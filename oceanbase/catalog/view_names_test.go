package catalog

import (
	"fmt"
	"github.com/bytebase/omni/oceanbase/parser"
	"reflect"
	"strings"
	"testing"
)

// View definitions MySQL 8.0 writes for unaliased select items and for NATURAL
// and USING joins. Each want is the body of MySQL's SHOW CREATE VIEW, which
// the catalog prints (TestViewNamesAndJoinColumns) and mysql/catalog's copy
// of these cases checks against MySQL. TestViewNamesAndJoinColumnsOracle
// holds the column names the catalog gives each view to OceanBase's.
//
// An unaliased item is named after its source text, as MySQL names it: case,
// spacing and comments as written (a01, a02, a05, a07), every clause of a
// subquery (a01, a03, a04, a14), the literal forms that name themselves
// (a06), and Name_exp_N past 64 characters (a08, a09). A view column is named
// exactly as its select item (a13). An executable comment in an item's text
// is where OceanBase names it differently from MySQL, so those names answer
// to OceanBase, in viewExecCommentNameCases.
//
// A NATURAL or USING join over a join qualifies each column it joins on by the
// table its input takes it from (b01-b05, b11), a RIGHT join takes it from its
// right input (b06-b10, b16), a derived table is qualified by its alias
// (b12-b14), and SELECT * lists the joined columns once, first (b01, b17,
// b21, b22). A NATURAL join of inputs that share no column still lists a
// RIGHT join's right input first, and as an outer join it is written with
// on(true) (b23-b25). MySQL has no FULL join, so b34-b37 pin no body; their
// columns answer to OceanBase.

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

var viewNameCases = []struct{ name, sql, want string }{
	{`a01`, `SELECT (WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION SELECT 2) FROM n1`,
		"select (with recursive `c` as (select 1 AS `x`) (select `c`.`x` from `c`) union (select 2)) AS `(WITH c AS (SELECT 1 AS x) SELECT x FROM c UNION SELECT 2)` from `n1`"},
	{`a02`, `select (with c as (select 1 as x) select x from   c union select 2) from n1`,
		"select (with recursive `c` as (select 1 AS `x`) (select `c`.`x` from `c`) union (select 2)) AS `(with c as (select 1 as x) select x from   c union select 2)` from `n1`"},
	{`a03`, `SELECT (SELECT 1 UNION SELECT 2) FROM n1`,
		"select ((select 1) union (select 2)) AS `(SELECT 1 UNION SELECT 2)` from `n1`"},
	{`a04`, `SELECT (SELECT a FROM n1 GROUP BY a HAVING a > 0 ORDER BY a LIMIT 1), (SELECT DISTINCT a FROM n1 LIMIT 1) FROM n1`,
		"select (select `n1`.`a` from `n1` group by `n1`.`a` having (`n1`.`a` > 0) order by `n1`.`a` limit 1) AS `(SELECT a FROM n1 GROUP BY a HAVING a > 0 ORDER BY a LIMIT 1)`,(select distinct `n1`.`a` from `n1` limit 1) AS `(SELECT DISTINCT a FROM n1 LIMIT 1)` from `n1`"},
	{`a05`, `SELECT a+1, a  +  1, count(*), cast(a as char) FROM n1 GROUP BY a`,
		"select (`n1`.`a` + 1) AS `a+1`,(`n1`.`a` + 1) AS `a  +  1`,count(0) AS `count(*)`,cast(`n1`.`a` as char charset utf8mb4) AS `cast(a as char)` from `n1` group by `n1`.`a`"},
	{`a06`, `SELECT (a), ((b)), (1), 0004, - 2, x'41', B'10', true, date '2020-01-01', ('e'), (null) FROM n1`,
		"select `n1`.`a` AS `a`,`n1`.`b` AS `b`,1 AS `(1)`,4 AS `0004`,-(2) AS `- 2`,0x41 AS `x'41'`,0x02 AS `B'10'`,(1 = 1) AS `true`,DATE'2020-01-01' AS `date '2020-01-01'`,'e' AS `e`,NULL AS `NULL` from `n1`"},
	{`a07`, `SELECT a /* c */ + 1 FROM n1`,
		"select (`n1`.`a` + 1) AS `a /* c */ + 1` from `n1`"},
	{`a08`, `SELECT concat('éééééééééééééééééééééééééééééééééééééééééééééééééé') FROM n1`,
		"select concat('éééééééééééééééééééééééééééééééééééééééééééééééééé') AS `Name_exp_1` from `n1`"}, // 110 bytes: OceanBase counts the 64 in bytes
	{`a09`, `SELECT concat('eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee') FROM n1`,
		"select concat('eeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeeee') AS `Name_exp_1` from `n1`"},
	{`a10`, `SELECT * FROM (SELECT a+1, b FROM n1) d`,
		"select `d`.`a+1` AS `a+1`,`d`.`b` AS `b` from (select (`n1`.`a` + 1) AS `a+1`,`n1`.`b` AS `b` from `n1`) `d`"},
	{`a11`, `SELECT (select   1), (SELECT a FROM n1 LIMIT 1) + 0 FROM n1`,
		"select (select 1) AS `(select   1)`,((select `n1`.`a` from `n1` limit 1) + 0) AS `(SELECT a FROM n1 LIMIT 1) + 0` from `n1`"},
	{`a12`, `SELECT a IN (SELECT a FROM n1), a in (1,2) FROM n1`,
		"select (`n1`.`a` = any (select `n1`.`a` from `n1`)) AS `a IN (SELECT a FROM n1)`,(`n1`.`a` in (1,2)) AS `a in (1,2)` from `n1`"},
	{`a13`, "SELECT a + 1 AS `x + y`, count(*) AS `count(z)` FROM n1",
		"select (`n1`.`a` + 1) AS `x + y`,count(0) AS `count(z)` from `n1`"},
	{`a14`, `SELECT EXISTS (SELECT 1 UNION SELECT 2), a IN (SELECT 1 UNION SELECT 2) FROM n1`,
		"select exists((select 1) union (select 2)) AS `EXISTS (SELECT 1 UNION SELECT 2)`,(`n1`.`a` = any ((select 1) union (select 2))) AS `a IN (SELECT 1 UNION SELECT 2)` from `n1`"},
	{`a15`, "SELECT * FROM (SELECT `a`+1 FROM n1) d",
		"select `d`.```a``+1` AS ```a``+1` from (select (`n1`.`a` + 1) AS ```a``+1` from `n1`) `d`"},
	{`a16`, "SELECT * FROM (SELECT a AS `x``y` FROM n1) d",
		"select `d`.`x``y` AS `x``y` from (select `n1`.`a` AS `x``y` from `n1`) `d`"},
	{`b01`, `SELECT * FROM (j1 JOIN j2 USING (k1)) JOIN j3 USING (k2)`,
		"select `j2`.`k2` AS `k2`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c` from ((`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`))) join `j3` on((`j2`.`k2` = `j3`.`k2`)))"},
	{`b02`, `SELECT * FROM j3 JOIN (j1 JOIN j2 USING (k1)) USING (k2)`,
		"select `j3`.`k2` AS `k2`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b` from (`j3` join (`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`))) on((`j3`.`k2` = `j2`.`k2`)))"},
	{`b03`, `SELECT j1.a, k2, c FROM (j1 JOIN j2 ON j1.k1 = j2.k1) JOIN j3 USING (k2)`,
		"select `j1`.`a` AS `a`,`j2`.`k2` AS `k2`,`j3`.`c` AS `c` from ((`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`))) join `j3` on((`j2`.`k2` = `j3`.`k2`)))"},
	{`b04`, `SELECT * FROM (j1 NATURAL JOIN j2) NATURAL JOIN j3`,
		"select `j2`.`k2` AS `k2`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c` from ((`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`))) join `j3` on((`j2`.`k2` = `j3`.`k2`)))"},
	{`b05`, `SELECT * FROM j3 NATURAL JOIN (j1 NATURAL JOIN j2)`,
		"select `j3`.`k2` AS `k2`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b` from (`j3` join (`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`))) on((`j3`.`k2` = `j2`.`k2`)))"},
	{`b06`, `SELECT * FROM j1 RIGHT JOIN j2 USING (k1)`,
		"select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from (`j2` left join `j1` on((`j2`.`k1` = `j1`.`k1`)))"},
	{`b07`, `SELECT k1 FROM j1 RIGHT JOIN j2 USING (k1)`,
		"select `j2`.`k1` AS `k1` from (`j2` left join `j1` on((`j2`.`k1` = `j1`.`k1`)))"},
	{`b08`, `SELECT * FROM (j1 RIGHT JOIN j2 USING (k1)) JOIN j3 USING (k2)`,
		"select `j2`.`k2` AS `k2`,`j2`.`k1` AS `k1`,`j2`.`b` AS `b`,`j1`.`a` AS `a`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c` from ((`j2` left join `j1` on((`j2`.`k1` = `j1`.`k1`))) join `j3` on((`j2`.`k2` = `j3`.`k2`)))"},
	{`b09`, `SELECT * FROM (j1 JOIN j2 USING (k1)) RIGHT JOIN j3 USING (k2)`,
		"select `j3`.`k2` AS `k2`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b` from (`j3` left join (`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`))) on((`j3`.`k2` = `j2`.`k2`)))"},
	{`b10`, `SELECT * FROM j1 NATURAL RIGHT JOIN j2`,
		"select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from (`j2` left join `j1` on((`j2`.`k1` = `j1`.`k1`)))"},
	{`b11`, `SELECT * FROM ((j1 JOIN j2 USING (k1)) JOIN j3 USING (k2)) JOIN j4 USING (k3)`,
		"select `j3`.`k3` AS `k3`,`j2`.`k2` AS `k2`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`b` AS `b`,`j3`.`c` AS `c`,`j4`.`d` AS `d` from (((`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`))) join `j3` on((`j2`.`k2` = `j3`.`k2`))) join `j4` on((`j3`.`k3` = `j4`.`k3`)))"},
	{`b12`, `SELECT * FROM (SELECT k1, a FROM j1) d JOIN j2 USING (k1)`,
		"select `d`.`k1` AS `k1`,`d`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from ((select `j1`.`k1` AS `k1`,`j1`.`a` AS `a` from `j1`) `d` join `j2` on((`d`.`k1` = `j2`.`k1`)))"},
	{`b13`, `SELECT * FROM j2 JOIN (SELECT k2, c FROM j3) d USING (k2)`,
		"select `j2`.`k2` AS `k2`,`j2`.`k1` AS `k1`,`j2`.`b` AS `b`,`d`.`c` AS `c` from (`j2` join (select `j3`.`k2` AS `k2`,`j3`.`c` AS `c` from `j3`) `d` on((`j2`.`k2` = `d`.`k2`)))"},
	{`b14`, `SELECT * FROM (SELECT k1, a FROM j1) d NATURAL JOIN j2`,
		"select `d`.`k1` AS `k1`,`d`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from ((select `j1`.`k1` AS `k1`,`j1`.`a` AS `a` from `j1`) `d` join `j2` on((`d`.`k1` = `j2`.`k1`)))"},
	{`b15`, `SELECT * FROM j5 JOIN (SELECT k1, k2 FROM j2) d USING (k2, k1)`,
		"select `j5`.`k1` AS `k1`,`j5`.`k2` AS `k2`,`j5`.`a` AS `a`,`j5`.`b` AS `b` from (`j5` join (select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2` from `j2`) `d` on(((`j5`.`k1` = `d`.`k1`) and (`j5`.`k2` = `d`.`k2`))))"},
	{`b16`, `SELECT * FROM j1 RIGHT JOIN j2 USING (k1) WHERE k1 > 0 ORDER BY k1`,
		"select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from (`j2` left join `j1` on((`j2`.`k1` = `j1`.`k1`))) where (`j2`.`k1` > 0) order by 1"},
	{`b17`, `SELECT * FROM u JOIN ((q RIGHT JOIN p ON 1=1) JOIN s ON 1=1) USING (k)`,
		"select `u`.`k` AS `k`,`u`.`u1` AS `u1`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2`,`p`.`p1` AS `p1`,`s`.`s1` AS `s1`,`s`.`s2` AS `s2` from (`u` join ((`p` left join `q` on((1 = 1))) join `s` on((1 = 1))) on((`u`.`k` = `p`.`k`)))"},
	{`b18`, `SELECT * FROM (p JOIN r USING (k)) RIGHT JOIN q ON 1=1`,
		"select `p`.`k` AS `k`,`p`.`p1` AS `p1`,`r`.`r1` AS `r1`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2` from (`q` left join (`p` join `r` on((`p`.`k` = `r`.`k`))) on((1 = 1)))"},
	{`b19`, `SELECT * FROM j1 JOIN j2 USING (K1)`,
		"select `j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from (`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`)))"},
	{`b20`, `SELECT * FROM j4, j1 JOIN j2 USING (k1)`,
		"select `j4`.`k3` AS `k3`,`j4`.`d` AS `d`,`j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from (`j4` join (`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`))))"},
	{`b21`, `SELECT * FROM j4 JOIN j1 ON j4.d = j1.a JOIN j2 USING (k1)`,
		"select `j1`.`k1` AS `k1`,`j4`.`k3` AS `k3`,`j4`.`d` AS `d`,`j1`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from ((`j4` join `j1` on((`j4`.`d` = `j1`.`a`))) join `j2` on((`j1`.`k1` = `j2`.`k1`)))"},
	{`b22`, `SELECT * FROM u JOIN (q RIGHT JOIN (s RIGHT JOIN p ON 1=1) ON 1=1) USING (k)`,
		"select `u`.`k` AS `k`,`u`.`u1` AS `u1`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2`,`s`.`s1` AS `s1`,`s`.`s2` AS `s2`,`p`.`p1` AS `p1` from (`u` join ((`p` left join `s` on((1 = 1))) left join `q` on((1 = 1))) on((`u`.`k` = `p`.`k`)))"},
	{`b23`, `SELECT * FROM p NATURAL RIGHT JOIN q`,
		"select `p`.`k` AS `k`,`p`.`p1` AS `p1`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2` from (`q` left join `p` on((1 = 1)))"},
	{`b24`, `SELECT * FROM u NATURAL JOIN (p NATURAL RIGHT JOIN q)`,
		"select `u`.`k` AS `k`,`u`.`u1` AS `u1`,`p`.`p1` AS `p1`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2` from (`u` join (`q` left join `p` on((1 = 1))) on((`u`.`k` = `p`.`k`)))"},
	{`b25`, `SELECT * FROM (q NATURAL LEFT JOIN p) NATURAL JOIN u`,
		"select `p`.`k` AS `k`,`q`.`q1` AS `q1`,`q`.`q2` AS `q2`,`p`.`p1` AS `p1`,`u`.`u1` AS `u1` from ((`q` left join `p` on((1 = 1))) join `u` on((`p`.`k` = `u`.`k`)))"},
	{`b26`, `SELECT * FROM r JOIN p USING (k)`,
		"select `r`.`k` AS `k`,`r`.`r1` AS `r1`,`p`.`p1` AS `p1` from (`r` join `p` on((`r`.`k` = `p`.`k`)))"},
	{`b27`, `SELECT * FROM j2 RIGHT JOIN (SELECT a, k1, k2 FROM j5) d USING (k2, k1)`,
		"select `d`.`k1` AS `k1`,`d`.`k2` AS `k2`,`d`.`a` AS `a`,`j2`.`b` AS `b` from ((select `j5`.`a` AS `a`,`j5`.`k1` AS `k1`,`j5`.`k2` AS `k2` from `j5`) `d` left join `j2` on(((`d`.`k1` = `j2`.`k1`) and (`d`.`k2` = `j2`.`k2`))))"},
	{`b28`, `SELECT * FROM (SELECT * FROM j1 RIGHT JOIN j2 USING (k1)) d`,
		"select `d`.`k1` AS `k1`,`d`.`k2` AS `k2`,`d`.`b` AS `b`,`d`.`a` AS `a` from (select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from (`j2` left join `j1` on((`j2`.`k1` = `j1`.`k1`)))) `d`"},
	{`b29`, `SELECT * FROM j1 RIGHT JOIN (j2 RIGHT JOIN j3 USING (k2)) USING (k1)`,
		"select `j2`.`k1` AS `k1`,`j3`.`k2` AS `k2`,`j3`.`k3` AS `k3`,`j3`.`c` AS `c`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from ((`j3` left join `j2` on((`j3`.`k2` = `j2`.`k2`))) left join `j1` on((`j2`.`k1` = `j1`.`k1`)))"},
	{`b30`, `SELECT * FROM (j1 RIGHT JOIN j2 USING (k1)) RIGHT JOIN (SELECT k2, k1 FROM j5) d USING (k1, k2)`,
		"select `d`.`k2` AS `k2`,`d`.`k1` AS `k1`,`j2`.`b` AS `b`,`j1`.`a` AS `a` from ((select `j5`.`k2` AS `k2`,`j5`.`k1` AS `k1` from `j5`) `d` left join (`j2` left join `j1` on((`j2`.`k1` = `j1`.`k1`))) on(((`d`.`k2` = `j2`.`k2`) and (`d`.`k1` = `j2`.`k1`))))"},
	{`b31`, `SELECT * FROM (j1 JOIN j2 USING (k1)) JOIN (SELECT k1 FROM j5) d USING (k1)`,
		"select `j1`.`k1` AS `k1`,`j1`.`a` AS `a`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from ((`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`))) join (select `j5`.`k1` AS `k1` from `j5`) `d` on((`j1`.`k1` = `d`.`k1`)))"},
	{`b32`, `SELECT j2.* FROM j1 JOIN j2 USING (k1)`,
		"select `j2`.`k1` AS `k1`,`j2`.`k2` AS `k2`,`j2`.`b` AS `b` from (`j1` join `j2` on((`j1`.`k1` = `j2`.`k1`)))"},
	{`b33`, `SELECT j1.* FROM j1 RIGHT JOIN j2 USING (k1)`,
		"select `j1`.`k1` AS `k1`,`j1`.`a` AS `a` from (`j2` left join `j1` on((`j2`.`k1` = `j1`.`k1`)))"},
	{`b34`, `SELECT * FROM j1 FULL JOIN j2 USING (k1)`, ""},
	{`b35`, `SELECT * FROM (j1 RIGHT JOIN j2 USING (k1)) FULL JOIN j3 USING (k2)`, ""},
	{`b36`, `SELECT * FROM j1 RIGHT JOIN (j2 FULL JOIN j3 USING (k2)) USING (k1)`, ""},
	{`b37`, `SELECT * FROM j3 FULL JOIN (j1 NATURAL RIGHT JOIN j2) USING (k2)`, ""},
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
	for _, tc := range viewNameCases {
		got := extractSelectBody(c.ShowCreateView("test", tc.name))
		if tc.want != "" && got != tc.want {
			t.Errorf("%s: %s\n got: %s\nwant: %s", tc.name, tc.sql, got, tc.want)
		}
	}
	// A view column is named exactly as its select item: an explicit alias as
	// written, an unaliased item after its text.
	for name, want := range map[string][]string{
		"a05": {"a+1", "a  +  1", "count(*)", "cast(a as char)"},
		"a13": {"x + y", "count(z)"},
		"b06": {"k1", "k2", "b", "a"},
	} {
		if got := c.GetDatabase("test").Views[name].Columns; !reflect.DeepEqual(got, want) {
			t.Errorf("%s: columns %q, want %q", name, got, want)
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

// TestViewNamesAndJoinColumnsOracle creates every case's view on OceanBase
// and checks the view's columns in information_schema against the catalog's.
func TestViewNamesAndJoinColumnsOracle(t *testing.T) {
	ctr, cleanup := startContainer(t)
	defer cleanup()
	for _, stmt := range viewNameSchema {
		if err := ctr.execSQLDirect(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	c := viewNameCatalog(t)
	for _, tc := range viewNameCases {
		if err := ctr.execSQLDirect("CREATE VIEW " + tc.name + " AS " + tc.sql); err != nil {
			t.Errorf("%s: OceanBase rejects %s: %v", tc.name, tc.sql, err)
			continue
		}
		cols, err := queryStrings(ctr, "SELECT COLUMN_NAME FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = '"+tc.name+"' ORDER BY ORDINAL_POSITION")
		if err != nil {
			t.Fatal(err)
		}
		got := c.GetDatabase("test").Views[tc.name].Columns
		if !reflect.DeepEqual(got, cols) {
			t.Errorf("%s: catalog columns %q, OceanBase columns %q", tc.name, got, cols)
		}
		if !strings.HasPrefix(tc.name, "b") {
			continue
		}
		types, err := queryStrings(ctr, "SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = '"+tc.name+"' ORDER BY ORDINAL_POSITION")
		if err != nil {
			t.Fatal(err)
		}
		if got := viewColumnTypes(c, "test", tc.name); !reflect.DeepEqual(got, types) {
			t.Errorf("%s: %s\n  catalog: %q\nOceanBase: %q", tc.name, tc.sql, got, types)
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

// invisibleViews list tables with INVISIBLE columns. OceanBase lists such a
// column for no star, though NATURAL and USING joins both join on it. It
// refuses (1054) a star over a join whose first input has every column it joins
// on INVISIBLE.
var invisibleViews = []struct {
	sql     string
	refused bool
}{
	{`SELECT * FROM i1`, false},
	{`SELECT x.*, x.a FROM i1 x`, false},
	{`SELECT * FROM i1 JOIN i2 ON i1.k = i2.k`, false},
	{`SELECT * FROM i1 JOIN i2 USING (k)`, false},
	{`SELECT i2.* FROM i1 JOIN i2 USING (k)`, false},
	{`SELECT * FROM i2 JOIN i1 USING (k)`, true},
	{`SELECT * FROM i2 JOIN i3 USING (k)`, true},
	{`SELECT * FROM i2 JOIN i3 USING (k, a)`, false},
	{`SELECT * FROM i1 RIGHT JOIN i2 USING (k)`, true},
	{`SELECT * FROM i1 NATURAL JOIN i2`, false},
	{`SELECT * FROM i1 NATURAL JOIN i4`, false},
	{`SELECT * FROM i1 NATURAL RIGHT JOIN i4`, false},
	{`SELECT * FROM i3 NATURAL JOIN i4`, true},
	{`SELECT * FROM (i2 JOIN i3 USING (k)) JOIN i7 ON i7.h = i2.c`, true},
	{`SELECT * FROM (SELECT * FROM i2 JOIN i3 USING (k)) d`, true},
	{`SELECT * FROM (SELECT a, b FROM i1) d JOIN i3 USING (a)`, false},
	{`SELECT * FROM v2`, false},
	{`SELECT * FROM i1 FULL JOIN i2 USING (k)`, false},
}

// TestInvisibleColumnsOracle creates each view on OceanBase and in the
// catalog, and compares their column names and types.
func TestInvisibleColumnsOracle(t *testing.T) {
	ctr, cleanup := startContainer(t)
	defer cleanup()
	for _, stmt := range invisibleSchema {
		if err := ctr.execSQLDirect(stmt); err != nil {
			t.Fatalf("%s: %v", stmt, err)
		}
	}
	c := invisibleCatalog(t, "test")
	for i, tc := range invisibleViews {
		name := fmt.Sprintf("v%d", i+1)
		create := "CREATE VIEW " + name + " AS " + tc.sql
		results, err := c.Exec(create, nil)
		if err != nil {
			t.Fatal(err)
		}
		mine, theirs := results[0].Error, ctr.execSQLDirect(create)
		if tc.refused {
			for who, err := range map[string]error{"the catalog": mine, "OceanBase": theirs} {
				if err == nil || !strings.Contains(err.Error(), "1054") {
					t.Errorf("%s: %s answers %v, want error 1054", tc.sql, who, err)
				}
			}
			continue
		}
		if mine != nil || theirs != nil {
			t.Errorf("%s: the catalog answers %v, OceanBase %v", tc.sql, mine, theirs)
			continue
		}
		want, err := queryStrings(ctr, "SELECT CONCAT(COLUMN_NAME, ' ', COLUMN_TYPE) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = '"+name+"' ORDER BY ORDINAL_POSITION")
		if err != nil {
			t.Fatal(err)
		}
		if got := viewColumnTypes(c, "test", name); !reflect.DeepEqual(got, want) {
			t.Errorf("%s\n  catalog: %q\nOceanBase: %q", tc.sql, got, want)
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
