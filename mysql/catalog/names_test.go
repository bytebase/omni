package catalog

import (
	"errors"
	"strconv"
	"strings"
	"testing"
)

// TestLowerCaseTableNames holds each lower_case_table_names setting to what
// the DDL corpus recorded under it (testdata/exec, the case: and case-db:
// mutations): 0 compares database, table and view names as written, 1 and 2
// without case, and every other name compares without case on all three.
func TestLowerCaseTableNames(t *testing.T) {
	const fixture = `CREATE DATABASE rel;
CREATE TABLE rel.t_plain (a INT, b INT);
CREATE TABLE rel.t_parent (a INT PRIMARY KEY);
CREATE VIEW rel.v_plain AS SELECT a FROM rel.t_plain;
CREATE TRIGGER rel.trg_plain BEFORE INSERT ON rel.t_plain FOR EACH ROW SET NEW.b = 1;`
	cases := []struct {
		name      string
		statement string
		want      [3]int // the error each setting answers, 0 for none
	}{
		{"table in another case", "ALTER TABLE rel.T_PLAIN ADD COLUMN x INT", [3]int{1146, 0, 0}},
		{"database in another case", "ALTER TABLE REL.t_plain ADD COLUMN x INT", [3]int{1049, 0, 0}},
		{"a second table in another case", "CREATE TABLE rel.T_PLAIN (a INT)", [3]int{0, 1050, 1050}},
		{"a second database in another case", "CREATE DATABASE REL", [3]int{0, 1007, 1007}},
		{"view in another case", "DROP VIEW rel.V_PLAIN", [3]int{1051, 0, 0}},
		{"index on a table in another case", "CREATE INDEX k ON rel.T_PLAIN (a)", [3]int{1146, 0, 0}},
		{"drop a table in another case", "DROP TABLE rel.T_PLAIN", [3]int{1051, 0, 0}},
		{"rename a table in another case", "RENAME TABLE rel.T_PLAIN TO rel.t_new", [3]int{1146, 0, 0}},
		{"rename onto a name in another case", "RENAME TABLE rel.t_plain TO rel.T_PARENT", [3]int{0, 1050, 1050}},
		{"foreign key to a parent in another case", "CREATE TABLE rel.t_child (a INT, FOREIGN KEY (a) REFERENCES rel.T_PARENT (a))", [3]int{1824, 0, 0}},
		{"view over a table in another case", "CREATE VIEW rel.v_new AS SELECT a FROM rel.T_PLAIN", [3]int{1146, 0, 0}},
		{"trigger on a table in another case", "CREATE TRIGGER rel.trg_new BEFORE INSERT ON rel.T_PLAIN FOR EACH ROW SET NEW.b = 1", [3]int{1146, 0, 0}},
		{"column in another case", "ALTER TABLE rel.t_plain DROP COLUMN B", [3]int{0, 0, 0}},
		{"trigger in another case", "DROP TRIGGER rel.TRG_PLAIN", [3]int{0, 0, 0}},
	}
	for _, tc := range cases {
		for lctn := range 3 {
			c := New()
			c.SetLowerCaseTableNames(lctn)
			if _, err := c.Exec(fixture, nil); err != nil {
				t.Fatalf("lctn%d: fixture: %v", lctn, err)
			}
			if got := refusalCode(t, c, tc.statement); got != tc.want[lctn] {
				t.Errorf("%s, lctn%d: %s answers %d, want %d", tc.name, lctn, tc.statement, got, tc.want[lctn])
			}
		}
	}
}

// TestLowerCaseTableNamesStoredNames holds what each setting stores: 1 lowers
// a new database, table or view name and the parent a foreign key names; 0
// and 2 keep them as written.
func TestLowerCaseTableNamesStoredNames(t *testing.T) {
	const script = `CREATE DATABASE Rel;
CREATE TABLE Rel.T_Parent (a INT PRIMARY KEY);
CREATE TABLE Rel.T_Child (a INT, FOREIGN KEY (a) REFERENCES Rel.T_Parent (a));
CREATE VIEW Rel.V_New AS SELECT a FROM Rel.T_Parent;
RENAME TABLE Rel.T_Child TO Rel.T_Renamed;`
	for lctn, want := range map[int][5]string{
		0: {"Rel", "T_Parent", "T_Renamed", "V_New", "T_Parent"},
		1: {"rel", "t_parent", "t_renamed", "v_new", "t_parent"},
		2: {"Rel", "T_Parent", "T_Renamed", "V_New", "T_Parent"},
	} {
		c := New()
		c.SetLowerCaseTableNames(lctn)
		if _, err := c.Exec(script, nil); err != nil {
			t.Fatalf("lctn%d: %v", lctn, err)
		}
		db := c.GetDatabase(want[0])
		if db == nil || db.Name != want[0] {
			t.Fatalf("lctn%d: no database %q", lctn, want[0])
		}
		parent, child, view := db.GetTable(want[1]), db.GetTable(want[2]), db.Views[db.relationKey(want[3])]
		if parent == nil || parent.Name != want[1] || child == nil || child.Name != want[2] || view == nil || view.Name != want[3] {
			t.Fatalf("lctn%d: stored %v, %v, %v; want %q, %q, %q", lctn, parent, child, view, want[1], want[2], want[3])
		}
		var refs []string
		for _, con := range child.Constraints {
			if con.Type == ConForeignKey {
				refs = append(refs, con.RefTable)
			}
		}
		if len(refs) != 1 || refs[0] != want[4] {
			t.Errorf("lctn%d: the foreign key names %v, want %q", lctn, refs, want[4])
		}
	}
}

// TestLowerCaseTableNamesDefault holds a catalog that is not set to the
// setting it had before there was one: 2.
func TestLowerCaseTableNamesDefault(t *testing.T) {
	c := New()
	if got := c.LowerCaseTableNames(); got != 2 {
		t.Fatalf("LowerCaseTableNames() = %d, want 2", got)
	}
	if _, err := c.Exec("CREATE DATABASE Rel; CREATE TABLE Rel.T (a INT);", nil); err != nil {
		t.Fatal(err)
	}
	if got := refusalCode(t, c, "ALTER TABLE rel.t ADD COLUMN b INT"); got != 0 {
		t.Errorf("ALTER TABLE rel.t answers %d, want none", got)
	}
	if tbl := c.GetDatabase("REL").GetTable("t"); tbl == nil || tbl.Name != "T" {
		t.Errorf("the table is %v, want T", tbl)
	}
}

// TestLowerCaseTableNamesSetLater holds a catalog that is set after it holds
// objects to the setting's keys.
func TestLowerCaseTableNamesSetLater(t *testing.T) {
	c := New()
	if _, err := c.Exec("CREATE DATABASE Rel; CREATE TABLE Rel.T (a INT); CREATE VIEW Rel.V AS SELECT a FROM Rel.T;", nil); err != nil {
		t.Fatal(err)
	}
	c.SetLowerCaseTableNames(0)
	for _, tc := range []struct {
		statement string
		want      int
	}{
		{"ALTER TABLE Rel.t ADD COLUMN b INT", 1146},
		{"ALTER TABLE rel.T ADD COLUMN b INT", 1049},
		{"ALTER TABLE Rel.T ADD COLUMN b INT", 0},
		{"CREATE TABLE Rel.t (a INT)", 0},
		{"DROP VIEW Rel.V", 0},
	} {
		if got := refusalCode(t, c, tc.statement); got != tc.want {
			t.Errorf("%s answers %d, want %d", tc.statement, got, tc.want)
		}
	}
}

// refusalCode runs one statement and returns the error number it is refused
// with, 0 when it is taken.
func refusalCode(t *testing.T, c *Catalog, sql string) int {
	t.Helper()
	res, err := c.Exec(sql, nil)
	if err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	for _, r := range res {
		if r.Error != nil {
			var refusal *Error
			if !errors.As(r.Error, &refusal) {
				t.Fatalf("%s: %v", sql, r.Error)
			}
			return refusal.Code
		}
	}
	return 0
}

// TestLowerCaseTableNamesDiff holds Diff to comparing table and view names
// without case whatever each catalog's setting: the same table and view on 0,
// where the catalog keys them as written, and on the default are no change.
func TestLowerCaseTableNamesDiff(t *testing.T) {
	const script = "CREATE DATABASE db; CREATE TABLE db.T (a INT); CREATE VIEW db.V AS SELECT a FROM db.T;"
	exact, folded := New(), New()
	exact.SetLowerCaseTableNames(0)
	for _, c := range []*Catalog{exact, folded} {
		if _, err := c.Exec(script, nil); err != nil {
			t.Fatal(err)
		}
	}
	for _, d := range []*SchemaDiff{Diff(exact, folded), Diff(folded, exact)} {
		if !d.IsEmpty() {
			t.Errorf("diff = %d tables, %d views; want none", len(d.Tables), len(d.Views))
		}
	}
}

// TestLowerCaseTableNamesQueries holds a view body's aliases, table and
// database qualifiers and CTE names to what mysql:8.0.46 answers under
// lower_case_table_names 0, over tables t and T, and 1, over t alone: compared
// as written on 0, without case on 1. A column's nullability, and the view's
// stored definition, come from the relation its qualifier names. A locking
// clause's names compare as written on both.
func TestLowerCaseTableNamesQueries(t *testing.T) {
	fixtures := map[int]string{
		0: "CREATE DATABASE rel; USE rel; CREATE TABLE t (a int NOT NULL); CREATE TABLE T (a int NULL, b int);",
		1: "CREATE DATABASE rel; USE rel; CREATE TABLE t (a int NOT NULL, b int);",
	}
	cases := []struct {
		statement string
		// want is, for each setting, the error number, or the view's columns
		// with whether each is nullable, or "ok" for a view taken whose
		// columns are not the point.
		want map[int]string
	}{
		{"CREATE VIEW v AS SELECT T.a FROM t", map[int]string{0: "1054", 1: "a:NO"}},
		{"CREATE VIEW v AS SELECT x.a FROM t AS X", map[int]string{0: "1054", 1: "a:NO"}},
		{"CREATE VIEW v AS SELECT REL.t.a FROM rel.t", map[int]string{0: "1054", 1: "a:NO"}},
		{"CREATE VIEW v AS SELECT rel.T.a FROM rel.t", map[int]string{0: "1054", 1: "a:NO"}},
		{"CREATE VIEW v AS SELECT X.* FROM t AS x", map[int]string{0: "1051", 1: "a:NO,b:YES"}},
		{"CREATE VIEW v AS SELECT rel.T.* FROM rel.t", map[int]string{0: "1051", 1: "a:NO,b:YES"}},
		{"CREATE VIEW v AS WITH c AS (SELECT 1 AS a) SELECT * FROM C", map[int]string{0: "1146", 1: "ok"}},
		{"CREATE VIEW v AS WITH c AS (SELECT 1 AS a) SELECT C.a FROM c", map[int]string{0: "1054", 1: "ok"}},
		{"CREATE VIEW v AS SELECT d.a FROM (SELECT 1 AS a) AS D", map[int]string{0: "1054", 1: "ok"}},
		{"CREATE VIEW v AS SELECT x.a FROM t AS X FOR UPDATE OF x", map[int]string{0: "3568", 1: "3568"}},
		{"CREATE VIEW v AS SELECT t.a FROM t FOR UPDATE OF T", map[int]string{0: "3568", 1: "3568"}},
		// Two relations whose names differ in case only, which 0 alone allows.
		{"CREATE VIEW v AS SELECT t.a, T.b FROM t JOIN T ON t.a = T.a", map[int]string{0: "a:NO,b:YES"}},
		{"CREATE VIEW v AS SELECT T.a FROM t JOIN T ON t.a = T.a", map[int]string{0: "a:YES"}},
		{"CREATE VIEW v AS SELECT t.a FROM t LEFT JOIN T ON t.a = T.a", map[int]string{0: "a:NO"}},
		{"CREATE VIEW v AS SELECT X.a FROM t AS x LEFT JOIN T AS X ON x.a = X.a", map[int]string{0: "a:YES"}},
		{"CREATE VIEW v AS SELECT x.a FROM t AS x LEFT JOIN t AS X ON x.a = X.a", map[int]string{0: "a:NO"}},
	}
	for _, tc := range cases {
		for lctn, want := range tc.want {
			c := New()
			c.SetLowerCaseTableNames(lctn)
			if _, err := c.Exec(fixtures[lctn], nil); err != nil {
				t.Fatalf("lctn%d: fixture: %v", lctn, err)
			}
			got := "ok"
			if code := refusalCode(t, c, tc.statement); code != 0 {
				got = strconv.Itoa(code)
			} else if want != "ok" {
				var cols []string
				for _, col := range c.GetDatabase("rel").Views["v"].ColumnMetadata {
					nullable := "NO"
					if col.Nullable {
						nullable = "YES"
					}
					cols = append(cols, col.Name+":"+nullable)
				}
				got = strings.Join(cols, ",")
			}
			if got != want {
				t.Errorf("lctn%d: %s answers %s, want %s", lctn, tc.statement, got, want)
			}
		}
	}

	// The definition each stores, as SHOW CREATE VIEW on mysql:8.0.46 with
	// lower_case_table_names=0 writes it but for the view's own database.
	for statement, want := range map[string]string{
		"CREATE VIEW v AS SELECT T.a FROM t JOIN T ON t.a = T.a":                "select `T`.`a` AS `a` from (`t` join `T` on((`t`.`a` = `T`.`a`)))",
		"CREATE VIEW v AS SELECT X.a FROM t AS x LEFT JOIN T AS X ON x.a = X.a": "select `X`.`a` AS `a` from (`t` `x` left join `T` `X` on((`x`.`a` = `X`.`a`)))",
		"CREATE VIEW v AS SELECT * FROM t JOIN T USING (a)":                     "select `t`.`a` AS `a`,`T`.`b` AS `b` from (`t` join `T` on((`t`.`a` = `T`.`a`)))",
	} {
		c := New()
		c.SetLowerCaseTableNames(0)
		if _, err := c.Exec(fixtures[0]+statement, nil); err != nil {
			t.Fatal(err)
		}
		if got := c.GetDatabase("rel").Views["v"].bodyInSession("rel"); got != want {
			t.Errorf("%s stores\n%s\nwant\n%s", statement, got, want)
		}
	}
}
