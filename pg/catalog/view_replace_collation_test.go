package catalog

import "testing"

// TestReplaceViewColumnCollation holds CREATE OR REPLACE VIEW that changes an
// existing column's collation to what PostgreSQL does: 12.22 to 14.20 take
// the new query and keep the column's collation in pg_attribute, which a
// view reading the column then takes, and 15.14 and 18.7 refuse the
// statement (42P16).
func TestReplaceViewColumnCollation(t *testing.T) {
	const setup = `CREATE TABLE t (a int, c text COLLATE "C");
CREATE VIEW v AS SELECT a, c FROM t;`
	const replace = `CREATE OR REPLACE VIEW v AS SELECT a, c COLLATE "POSIX" AS c FROM t`
	want := answers{{PG12, "ok"}, {PG15, "42P16"}}
	for v := PG12; v <= PG18; v++ {
		c := NewWithVersion(v)
		execSQL(t, c, setup)
		got := "ok"
		if err := execSQLErr(c, replace); err != nil {
			got = errorVerdict(err)
		}
		if got != want.at(v) {
			t.Errorf("on %d: got %s, want %s", v, got, want.at(v))
			continue
		}
		execSQL(t, c, `CREATE VIEW w AS SELECT c FROM v`)
		for _, name := range []string{"v", "w"} {
			rel := c.schemaByName["public"].Relations[name]
			col := rel.Columns[len(rel.Columns)-1]
			if got := c.collationName(col.Collation); got != "C" {
				t.Errorf("on %d: %s.c has collation %s, want C", v, name, got)
			}
		}
	}
}
