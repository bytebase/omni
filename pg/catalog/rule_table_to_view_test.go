package catalog

import (
	"slices"
	"testing"
)

// TestRuleTableToView holds CREATE RULE ... ON SELECT on a table to what
// PostgreSQL 12.22, 13.23, 14.20, 15.14, 16.16 and 18.7 do with it. Before
// 16 the table becomes a view unless something it has forbids it; from 16
// a table takes no ON SELECT rule (42809). The rule is analyzed first on
// every release. The "_RET" name of views' rules before 7.3 is answered as
// the pinned 14.25 answers it, which refuses it as 15.20 does; 14.20 and
// 15.14 still take it.
func TestRuleTableToView(t *testing.T) {
	const src = `CREATE TABLE src (a int, b text);`
	const rule = `CREATE RULE "_RETURN" AS ON SELECT TO t DO INSTEAD SELECT a, b FROM src`
	isView := func(t *testing.T, c *Catalog, v Version) {
		rel := c.schemaByName["public"].Relations["t"]
		if rel == nil || rel.RelKind != 'v' || rel.AccessMethod != "" || rel.AnalyzedQuery == nil {
			t.Errorf("on %d: t is not a view: %+v", v, rel)
		}
	}
	converted := answers{{PG12, "ok"}, {PG16, "42809"}}
	refused := func(code string) answers { return answers{{PG12, code}, {PG16, "42809"}} }
	for _, tc := range []struct {
		name, setup, sql string
		want             answers
		check            func(*testing.T, *Catalog, Version)
	}{
		{"plain", `CREATE TABLE t (a int, b text);`, rule, converted, func(t *testing.T, c *Catalog, v Version) {
			isView(t, c, v)
			if err := execSQLErr(c, `DROP TABLE t`); errorVerdict(err) != "42809" {
				t.Errorf("on %d: DROP TABLE of the view: %v", v, err)
			}
			execSQL(t, c, `CREATE OR REPLACE VIEW t AS SELECT a, b, 1 AS c FROM src; ALTER VIEW t RENAME TO t2; DROP VIEW t2`)
		}},
		{"or_replace", `CREATE TABLE t (a int, b text);`,
			`CREATE OR REPLACE RULE "_RETURN" AS ON SELECT TO t DO INSTEAD SELECT a, b FROM src`, converted, isView},
		{"keeps_columns_constraints_rules",
			`CREATE TABLE t (a serial NOT NULL CHECK (a > 0), b text DEFAULT 'x'); CREATE RULE ri AS ON INSERT TO t DO INSTEAD NOTHING;`,
			rule, converted, func(t *testing.T, c *Catalog, v Version) {
				isView(t, c, v)
				rel := c.schemaByName["public"].Relations["t"]
				if rel.Rules["ri"] == nil {
					t.Errorf("on %d: rule ri is gone", v)
				}
				if len(c.consByRel[rel.OID]) == 0 {
					t.Errorf("on %d: the CHECK constraint is gone", v)
				}
			}},
		{"storage_options", `CREATE UNLOGGED TABLE t (a int, b text) WITH (fillfactor=70, toast.autovacuum_enabled=false);`,
			rule, converted, func(t *testing.T, c *Catalog, v Version) {
				isView(t, c, v)
				rel := c.schemaByName["public"].Relations["t"]
				if !slices.Equal(rel.Options, []string{"fillfactor=70"}) || rel.Persistence != 'u' {
					t.Errorf("on %d: options %v, persistence %c; want [fillfactor=70], u", v, rel.Options, rel.Persistence)
				}
			}},
		{"dependent_view", `CREATE TABLE t (a int, b text); CREATE VIEW dv AS SELECT a FROM t;`, rule, converted, isView},
		{"row_security_disabled", `CREATE TABLE t (a int, b text); ALTER TABLE t ENABLE ROW LEVEL SECURITY; ALTER TABLE t DISABLE ROW LEVEL SECURITY;`,
			rule, converted, isView},
		{"old_name", `CREATE TABLE t (a int, b text);`,
			`CREATE RULE "_RETt" AS ON SELECT TO t DO INSTEAD SELECT a, b FROM src`,
			answers{{PG12, "ok"}, {PG14, "42P17"}, {PG16, "42809"}}, isView},
		{"old_name_compared_on_56_bytes",
			`CREATE TABLE t_abcdefghij_abcdefghij_abcdefghij_abcdefghij_abcdefghij_xyz (a int, b text);`,
			`CREATE RULE "_RETt_abcdefghij_abcdefghij_abcdefghij_abcdefghij_abcdefghij_" AS ON SELECT TO t_abcdefghij_abcdefghij_abcdefghij_abcdefghij_abcdefghij_xyz DO INSTEAD SELECT a, b FROM src`,
			answers{{PG12, "ok"}, {PG14, "42P17"}, {PG16, "42809"}}, nil},
		{"other_name", `CREATE TABLE t (a int, b text);`,
			`CREATE RULE r AS ON SELECT TO t DO INSTEAD SELECT a, b FROM src`, refused("42P17"), nil},
		{"nothing", `CREATE TABLE t (a int, b text);`,
			`CREATE RULE "_RETURN" AS ON SELECT TO t DO INSTEAD NOTHING`, refused("0A000"), nil},
		{"analyzed_first", `CREATE TABLE t (a int, b text);`,
			`CREATE RULE "_RETURN" AS ON SELECT TO t DO INSTEAD SELECT nosuch FROM src`, answers{{PG12, "42703"}}, nil},
		{"foreign_key", `CREATE TABLE p (a int PRIMARY KEY); CREATE TABLE t (a int REFERENCES p, b text);`, rule, refused("55000"), nil},
		{"referenced", `CREATE TABLE t (a int, b text); CREATE TABLE r (a int); ALTER TABLE t ADD CONSTRAINT tu UNIQUE (a); ALTER TABLE r ADD FOREIGN KEY (a) REFERENCES t (a);`,
			rule, refused("55000"), nil},
		{"index", `CREATE TABLE t (a int, b text); CREATE INDEX ON t (a);`, rule, refused("55000"), nil},
		{"children", `CREATE TABLE t (a int, b text); CREATE TABLE c () INHERITS (t);`, rule, refused("55000"), nil},
		{"parents", `CREATE TABLE p (a int, b text); CREATE TABLE t () INHERITS (p);`, rule, refused("55000"), nil},
		{"row_security", `CREATE TABLE t (a int, b text); ALTER TABLE t ENABLE ROW LEVEL SECURITY;`, rule, refused("55000"), nil},
		{"policies", `CREATE TABLE t (a int, b text); CREATE POLICY pt ON t USING (true);`, rule, refused("55000"), nil},
		{"partitioned", `CREATE TABLE t (a int, b text) PARTITION BY LIST (a);`, rule, refused("42809"), nil},
		{"partition", `CREATE TABLE p (a int, b text) PARTITION BY LIST (a); CREATE TABLE t PARTITION OF p FOR VALUES IN (1);`,
			rule, refused("42809"), nil},
		{"dropped_column", `CREATE TABLE t (x int, a int, b text); ALTER TABLE t DROP COLUMN x;`, rule, refused("0A000"), nil},
		{"dropped_column_after_list", `CREATE TABLE t (a int, x int, b text); ALTER TABLE t DROP COLUMN x;`,
			`CREATE RULE "_RETURN" AS ON SELECT TO t DO INSTEAD SELECT a FROM src`, refused("42P17"), nil},
		{"returning_dropped_column", `CREATE TABLE t (x int, a int, b text); ALTER TABLE t DROP COLUMN x;`,
			`CREATE RULE ri AS ON INSERT TO t DO INSTEAD INSERT INTO src VALUES (NEW.a, NEW.b) RETURNING a, b`, answers{{PG12, "0A000"}}, nil},
	} {
		for v := PG12; v <= PG18; v++ {
			c := NewWithVersion(v)
			execSQL(t, c, src+tc.setup)
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
				continue
			}
			if got == "ok" && tc.check != nil {
				tc.check(t, c, v)
			}
		}
	}
}
