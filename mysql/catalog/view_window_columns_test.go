package catalog

import (
	"strings"
	"testing"
)

// TestViewWindowColumns holds the type and nullability of a view's window
// function column to what mysql:8.0.46 stored in information_schema.COLUMNS
// for the same body, probed on the server with the same table.
func TestViewWindowColumns(t *testing.T) {
	c := New()
	mustExec(t, c, `CREATE DATABASE rel; USE rel;
		CREATE TABLE t (a INT, b INT NOT NULL, c VARCHAR(10), d DECIMAL(6,2), e DATETIME, f DOUBLE,
			g BIGINT UNSIGNED NOT NULL, h CHAR(3) NOT NULL DEFAULT 'x', s SMALLINT, ti TINYINT NOT NULL,
			mi MEDIUMINT UNSIGNED, bi BIGINT, j JSON, dt DATE NOT NULL, y YEAR, fl FLOAT);`)
	type col struct {
		name, typ string
		nullable  bool
	}
	for _, tc := range []struct {
		body string
		want []col
	}{
		// Ranking and distribution.
		{"SELECT ROW_NUMBER() OVER (ORDER BY a) AS rn, RANK() OVER (ORDER BY a) AS rk, DENSE_RANK() OVER (ORDER BY a) AS dr, NTILE(2) OVER (ORDER BY a) AS nt FROM t", []col{
			{"rn", "bigint unsigned", false},
			{"rk", "bigint unsigned", false},
			{"dr", "bigint unsigned", false},
			{"nt", "bigint unsigned", false},
		}},
		{"SELECT PERCENT_RANK() OVER (ORDER BY a) AS pr, CUME_DIST() OVER (ORDER BY a) AS cd FROM t", []col{
			{"pr", "double", false},
			{"cd", "double", false},
		}},
		{"SELECT ROW_NUMBER() OVER w AS rn FROM t WINDOW w AS (ORDER BY a)", []col{{"rn", "bigint unsigned", false}}},
		// A value function's integer is a bigint from a display width of
		// 10 on, and an int below it.
		{"SELECT LAG(s) OVER w AS ls, LAG(ti) OVER w AS lti, LAG(mi) OVER w AS lmi, LAG(bi) OVER w AS lbi, LAG(g) OVER w AS lg FROM t WINDOW w AS (ORDER BY a)", []col{
			{"ls", "int", true},
			{"lti", "int", true},
			{"lmi", "int unsigned", true},
			{"lbi", "bigint", true},
			{"lg", "bigint unsigned", true},
		}},
		{"SELECT LAG(c) OVER w AS lc, LAG(d) OVER w AS ld, LAG(e) OVER w AS le, LAG(f) OVER w AS lf, LAG(h) OVER w AS lh, LAG(j) OVER w AS lj, LAG(dt) OVER w AS ldt, LAG(y) OVER w AS ly, LAG(fl) OVER w AS lfl FROM t WINDOW w AS (ORDER BY a)", []col{
			{"lc", "varchar(10)", true},
			{"ld", "decimal(6,2)", true},
			{"le", "datetime", true},
			{"lf", "double", true},
			{"lh", "varchar(3)", true},
			{"lj", "json", true},
			{"ldt", "date", true},
			{"ly", "int unsigned", true},
			{"lfl", "float", true},
		}},
		{"SELECT FIRST_VALUE(a) OVER w AS fa, FIRST_VALUE(c) OVER w AS fc, FIRST_VALUE(h) OVER w AS fh, FIRST_VALUE(d) OVER w AS fd, FIRST_VALUE(g) OVER w AS fg, FIRST_VALUE(dt) OVER w AS fdt FROM t WINDOW w AS (ORDER BY a)", []col{
			{"fa", "bigint", true},
			{"fc", "varchar(10)", true},
			{"fh", "varchar(3)", true},
			{"fd", "decimal(6,2)", true},
			{"fg", "bigint unsigned", true},
			{"fdt", "date", true},
		}},
		{"SELECT LAST_VALUE(a) OVER w AS la, LAST_VALUE(b) OVER w AS lb, LAST_VALUE(h) OVER w AS lh, NTH_VALUE(a, 2) OVER w AS na, NTH_VALUE(b, 1) OVER w AS nb, NTH_VALUE(s, 2) OVER w AS ns, NTH_VALUE(c, 2) OVER w AS nc FROM t WINDOW w AS (ORDER BY a)", []col{
			{"la", "bigint", true},
			{"lb", "bigint", true},
			{"lh", "varchar(3)", true},
			{"na", "bigint", true},
			{"nb", "bigint", true},
			{"ns", "int", true},
			{"nc", "varchar(10)", true},
		}},
		// LAG and LEAD are NOT NULL only with a default, and over a
		// NOT NULL value and default; the default joins the type.
		{"SELECT LEAD(b, 1, 0) OVER w AS l1, LEAD(b, 1, NULL) OVER w AS l2, LEAD(a, 1, 0) OVER w AS l3, LEAD(b, 2, b) OVER w AS l4, LAG(c, 1, 'zz') OVER w AS l5, LAG(h, 1, 'zz') OVER w AS l6, LAG(b, 1, 1.5) OVER w AS l7, LAG(d, 1, 0) OVER w AS l8 FROM t WINDOW w AS (ORDER BY a)", []col{
			{"l1", "bigint", false},
			{"l2", "bigint", true},
			{"l3", "bigint", true},
			{"l4", "bigint", false},
			{"l5", "varchar(10)", true},
			{"l6", "varchar(3)", false},
			{"l7", "decimal(11,1)", false},
			{"l8", "decimal(6,2)", true},
		}},
		{"SELECT LAG(a) OVER (ORDER BY a) AS la, LEAD(b) OVER (ORDER BY a) AS le, LAG(b, 1, 0) OVER (ORDER BY a) AS lb, FIRST_VALUE(b) OVER (ORDER BY a) AS fv, LAST_VALUE(c) OVER (ORDER BY a) AS lv, NTH_VALUE(d, 2) OVER (ORDER BY a) AS nv FROM t", []col{
			{"la", "bigint", true},
			{"le", "bigint", true},
			{"lb", "bigint", false},
			{"fv", "bigint", true},
			{"lv", "varchar(10)", true},
			{"nv", "decimal(6,2)", true},
		}},
		// Over an expression, the expression's type.
		{"SELECT LAG(a + 1) OVER w AS lx, LAG(1) OVER w AS l1, FIRST_VALUE(1) OVER w AS f1, LAG(b * 2, 1, 0) OVER w AS lb2, FIRST_VALUE(CONCAT(h, 'x')) OVER w AS fcc FROM t WINDOW w AS (ORDER BY a)", []col{
			{"lx", "bigint", true},
			{"l1", "int", true},
			{"f1", "int", true},
			{"lb2", "bigint", false},
			{"fcc", "varchar(4)", true},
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
			if g := got[i]; g.Name != w.name || g.Type != w.typ || g.Nullable != w.nullable {
				t.Errorf("%s: column %d is %s %s nullable=%v, want %s %s nullable=%v", tc.body, i+1, g.Name, g.Type, g.Nullable, w.name, w.typ, w.nullable)
			}
		}
	}
}

// TestCreateTableSelectWindowColumns holds the columns a CREATE TABLE ...
// SELECT makes of window functions, which it types as a view's, to what
// mysql:8.0.46 stored for the same statement (its SHOW CREATE TABLE).
func TestCreateTableSelectWindowColumns(t *testing.T) {
	c := New()
	mustExec(t, c, "CREATE DATABASE rel; USE rel; CREATE TABLE t (a INT, b INT NOT NULL, h CHAR(3) NOT NULL); "+
		"CREATE TABLE k AS SELECT ROW_NUMBER() OVER (ORDER BY a) AS rn, LAG(b) OVER (ORDER BY a) AS lb, FIRST_VALUE(h) OVER (ORDER BY a) AS fh FROM t")
	var got []string
	for _, line := range strings.Split(c.ShowCreateTable("rel", "k"), "\n") {
		if line = strings.TrimSuffix(strings.TrimSpace(line), ","); strings.HasPrefix(line, "`") {
			got = append(got, line)
		}
	}
	want := []string{
		"`rn` bigint unsigned NOT NULL DEFAULT '0'",
		"`lb` bigint DEFAULT NULL",
		"`fh` varchar(3) DEFAULT NULL",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("columns\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// TestViewStoredFunctionWindowNames holds the type of a view's column that
// calls a stored function named as a window function, qualified, to what
// mysql:8.0.46 stored for the same bodies: the function's return type. The
// server stores every one of them nullable, which omni does not yet, so their
// nullability is not held here.
func TestViewStoredFunctionWindowNames(t *testing.T) {
	c := New()
	mustExec(t, c, "CREATE DATABASE rel; USE rel; CREATE TABLE t (a INT, b INT NOT NULL); "+
		"CREATE FUNCTION `lag` (x INT) RETURNS DOUBLE DETERMINISTIC RETURN x / 2; "+
		"CREATE FUNCTION `first_value` (x INT) RETURNS DOUBLE DETERMINISTIC RETURN x / 2; "+
		"CREATE FUNCTION `nth_value` (x INT, y INT) RETURNS DOUBLE DETERMINISTIC RETURN x / 2; "+
		"CREATE FUNCTION `row_number` () RETURNS DOUBLE DETERMINISTIC RETURN 1.5;")
	for _, body := range []string{
		"SELECT rel.lag(1) AS x",
		"SELECT rel.first_value(b) AS x FROM t",
		"SELECT rel.lag(b) AS x FROM t",
		"SELECT rel.nth_value(b, 1) AS x FROM t",
		"SELECT rel.row_number() AS x FROM t",
	} {
		mustExec(t, c, "CREATE OR REPLACE VIEW v AS "+body)
		db := c.GetDatabase("rel")
		got := c.viewColumnsToProto(db, db.Views[db.relationKey("v")])
		if len(got) != 1 || got[0].Type != "double" {
			t.Errorf("%s: columns %v, want x double", body, got)
		}
	}
}
