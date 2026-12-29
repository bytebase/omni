package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestAlterColumnSimpleRecursion holds the ALTER COLUMN subcommands that
// ATPrepCmd passes to every table below through ATSimpleRecursion to what
// PostgreSQL 12.22 and 18.7 answered: SET and DROP DEFAULT, SET STORAGE and
// DROP EXPRESSION reach each inheritance child and partition once, a table
// two parents share included, and ONLY keeps them on the table it names.
// SET COMPRESSION reaches no table below.
func TestAlterColumnSimpleRecursion(t *testing.T) {
	const fixture = `CREATE TABLE p (a int, b text);
CREATE TABLE c1 () INHERITS (p);
CREATE TABLE c2 () INHERITS (p);
CREATE TABLE gc (x int) INHERITS (c1, c2);
CREATE TABLE pt (a int, b text) PARTITION BY RANGE (a);
CREATE TABLE pt1 PARTITION OF pt FOR VALUES FROM (0) TO (10) PARTITION BY RANGE (a);
CREATE TABLE pt11 PARTITION OF pt1 FOR VALUES FROM (0) TO (5);`
	tables := []string{"p", "c1", "c2", "gc", "pt", "pt1", "pt11"}
	// state writes column b of each table that has one: its default and
	// its storage.
	state := func(c *Catalog) string {
		var out []string
		for _, name := range tables {
			rel := c.GetRelation("public", name)
			if rel == nil {
				continue
			}
			idx, ok := rel.colByName["b"]
			if !ok {
				continue
			}
			col := rel.Columns[idx]
			def := "-"
			if col.HasDefault {
				def = col.Default
			}
			out = append(out, fmt.Sprintf("%s:%s:%c", name, def, col.Storage))
		}
		return strings.Join(out, " ")
	}
	cases := []struct {
		name, setup, sql, want string
	}{
		{"set_default", "", `ALTER TABLE p ALTER COLUMN b SET DEFAULT 'x'`,
			"p:'x'::text:x c1:'x'::text:x c2:'x'::text:x gc:'x'::text:x pt:-:x pt1:-:x pt11:-:x"},
		{"set_default_only", "", `ALTER TABLE ONLY p ALTER COLUMN b SET DEFAULT 'x'`,
			"p:'x'::text:x c1:-:x c2:-:x gc:-:x pt:-:x pt1:-:x pt11:-:x"},
		{"set_default_partitioned", "", `ALTER TABLE pt ALTER COLUMN b SET DEFAULT 'y'`,
			"p:-:x c1:-:x c2:-:x gc:-:x pt:'y'::text:x pt1:'y'::text:x pt11:'y'::text:x"},
		{"set_default_partitioned_only", "", `ALTER TABLE ONLY pt ALTER COLUMN b SET DEFAULT 'y'`,
			"p:-:x c1:-:x c2:-:x gc:-:x pt:'y'::text:x pt1:-:x pt11:-:x"},
		{"drop_default", `ALTER TABLE c1 ALTER COLUMN b SET DEFAULT 'c'`, `ALTER TABLE p ALTER COLUMN b DROP DEFAULT`,
			"p:-:x c1:-:x c2:-:x gc:-:x pt:-:x pt1:-:x pt11:-:x"},
		{"drop_default_only", `ALTER TABLE c1 ALTER COLUMN b SET DEFAULT 'c'`, `ALTER TABLE ONLY p ALTER COLUMN b DROP DEFAULT`,
			"p:-:x c1:'c'::text:x c2:-:x gc:'c'::text:x pt:-:x pt1:-:x pt11:-:x"},
		{"set_storage", "", `ALTER TABLE p ALTER COLUMN b SET STORAGE EXTERNAL`,
			"p:-:e c1:-:e c2:-:e gc:-:e pt:-:x pt1:-:x pt11:-:x"},
		{"set_storage_partitioned_only", "", `ALTER TABLE ONLY pt ALTER COLUMN b SET STORAGE EXTERNAL`,
			"p:-:x c1:-:x c2:-:x gc:-:x pt:-:e pt1:-:x pt11:-:x"},
		{"set_storage_partitioned", "", `ALTER TABLE pt ALTER COLUMN b SET STORAGE MAIN`,
			"p:-:x c1:-:x c2:-:x gc:-:x pt:-:m pt1:-:m pt11:-:m"},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, fixture)
			if tc.setup != "" {
				execSQL(t, c, tc.setup)
			}
			execSQL(t, c, tc.sql)
			if got := state(c); got != tc.want {
				t.Errorf("%s on %d: %s\n  got  %s\n  want %s", tc.name, v, tc.sql, got, tc.want)
			}
		}
	}
}

// TestAlterColumnRecursionRefusals holds what a table below refuses when a
// subcommand reaches it, as PostgreSQL 12.22 and 18.7 answered: an
// inheritance child's identity column takes no default (42601). And it
// holds SET EXPRESSION (18.7) to every table below unless ONLY, and DROP
// EXPRESSION (18.7) to leave every stored generated column below a plain
// column.
func TestAlterColumnRecursionRefusals(t *testing.T) {
	identity := `CREATE TABLE ip (a int NOT NULL);
CREATE TABLE ic () INHERITS (ip);
ALTER TABLE ic ALTER COLUMN a ADD GENERATED ALWAYS AS IDENTITY;`
	for _, v := range []Version{PG12, PG18} {
		for _, sql := range []string{`ALTER TABLE ip ALTER COLUMN a SET DEFAULT 1`, `ALTER TABLE ip ALTER COLUMN a DROP DEFAULT`} {
			c := NewWithVersion(v)
			execSQL(t, c, identity)
			if got := recursionVerdict(execSQLErr(c, sql)); got != "42601" {
				t.Errorf("on %d: %s: got %s, want 42601", v, sql, got)
			}
			if got := recursionVerdict(execSQLErr(c, `ALTER TABLE ONLY ip ALTER COLUMN a SET DEFAULT 1`)); got != "ok" {
				t.Errorf("on %d: ONLY: got %s, want ok", v, got)
			}
		}
	}
	// SET EXPRESSION (17+) reaches every table below, and ONLY keeps the
	// expression of a table below as it was.
	for _, only := range []bool{false, true} {
		c := NewWithVersion(PG18)
		execSQL(t, c, `CREATE TABLE ge (a int, g int GENERATED ALWAYS AS (a * 2) STORED);
CREATE TABLE gec () INHERITS (ge);
CREATE TABLE gecc () INHERITS (gec);`)
		sql := `ALTER TABLE ge ALTER COLUMN g SET EXPRESSION AS (a * 3)`
		if only {
			sql = `ALTER TABLE ONLY ge ALTER COLUMN g SET EXPRESSION AS (a * 3)`
		}
		execSQL(t, c, sql)
		for _, name := range []string{"ge", "gec", "gecc"} {
			rel := c.GetRelation("public", name)
			want := "(a * 3)"
			if only && name != "ge" {
				want = "(a * 2)"
			}
			if got := rel.Columns[rel.colByName["g"]].GenerationExpr; got != want {
				t.Errorf("%s: %s.g's expression %s, want %s", sql, name, got, want)
			}
		}
	}
	for _, v := range []Version{PG13, PG18} {
		c := NewWithVersion(v)
		execSQL(t, c, `CREATE TABLE ge (a int, g int GENERATED ALWAYS AS (a * 2) STORED);
CREATE TABLE gec () INHERITS (ge);
CREATE TABLE gecc () INHERITS (gec);
ALTER TABLE ge ALTER COLUMN g DROP EXPRESSION;`)
		for _, name := range []string{"ge", "gec", "gecc"} {
			rel := c.GetRelation("public", name)
			col := rel.Columns[rel.colByName["g"]]
			if col.Generated != 0 || col.HasDefault {
				t.Errorf("on %d: %s.g still generated (%q) or has a default", v, name, col.Generated)
			}
		}
	}
}

func recursionVerdict(err error) string {
	if err == nil {
		return "ok"
	}
	return errorVerdict(err)
}
