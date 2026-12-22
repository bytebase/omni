package catalog

import (
	"slices"
	"testing"
)

func TestStorageParameters(t *testing.T) {
	tests := []struct {
		name string
		sql  string
		want []string
	}{
		{"a SET replaces what it names and appends", `CREATE TABLE t (a text) WITH (fillfactor = 70, autovacuum_enabled = false);
			ALTER TABLE t SET (fillfactor = 60, toast.autovacuum_enabled = off)`,
			[]string{"autovacuum_enabled=false", "fillfactor=60", "toast.autovacuum_enabled=off"}},
		{"a RESET removes", `CREATE TABLE t (a text) WITH (fillfactor = 70, toast.autovacuum_enabled = false);
			ALTER TABLE t RESET (toast.autovacuum_enabled, fillfactor)`, nil},
		{"a table without a TOAST table drops toast options", `CREATE TABLE t (a int) WITH (toast.autovacuum_enabled = false, fillfactor = 70)`,
			[]string{"fillfactor=70"}},
		{"a TOAST table outlives the columns that needed it", `CREATE TABLE t (a int, b text) WITH (toast.autovacuum_enabled = false);
			ALTER TABLE t DROP COLUMN b;
			ALTER TABLE t SET (fillfactor = 70)`,
			[]string{"fillfactor=70", "toast.autovacuum_enabled=false"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := LoadSQL(tt.sql)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.GetRelation("public", "t").Options; !slices.Equal(got, tt.want) {
				t.Errorf("options %q, want %q", got, tt.want)
			}
		})
	}
}

// TestOidsStorageParameter pins WITH (oids) on CREATE TABLE AS, CREATE
// MATERIALIZED VIEW and a new view, which DefineRelation takes off when it is
// false and refuses when it is true, before it validates the rest. Replacing
// an existing view's parameters does not take it off. Each code is what
// PostgreSQL 12.22 and 18.7 answered.
func TestOidsStorageParameter(t *testing.T) {
	setup := `CREATE TABLE src (a int); CREATE VIEW v_old AS SELECT 1 AS a;`
	for _, tc := range []struct{ stmt, want string }{
		{"CREATE MATERIALIZED VIEW mv WITH (oids = false) AS SELECT 1 AS a", ""},
		{"CREATE MATERIALIZED VIEW mv WITH (oids = true) AS SELECT 1 AS a", CodeFeatureNotSupported},
		{"CREATE MATERIALIZED VIEW mv WITH (oids = 'maybe') AS SELECT 1 AS a", CodeSyntaxError},
		{"CREATE TABLE t1 WITH (oids) AS SELECT 1 AS a", CodeFeatureNotSupported},
		{"CREATE TABLE t1 WITH (oids = false, fillfactor = 5) AS SELECT 1 AS a", CodeInvalidParameterValue},
		{"CREATE TABLE t1 WITH (fillfactor = 5, oids = true) AS SELECT 1 AS a", CodeFeatureNotSupported},
		{`CREATE TABLE t1 WITH ("OIDS" = false) AS SELECT 1 AS a`, CodeInvalidParameterValue},
		{"CREATE TABLE t1 WITH (toast.oids = false) AS SELECT 1 AS a", CodeInvalidParameterValue},
		{"CREATE TABLE t1 WITH (oids = true) AS SELECT 1 AS a WITH NO DATA", CodeFeatureNotSupported},
		{"CREATE TABLE IF NOT EXISTS src WITH (oids = true) AS SELECT 1 AS a", ""},
		{"CREATE TABLE t1 WITH (oids = true) AS SELECT nosuch FROM src", CodeUndefinedColumn},
		{"CREATE TABLE t1 WITH (oids = false, oids = false) AS SELECT 1 AS a", ""},
		{"CREATE OR REPLACE VIEW v1 WITH (oids = false) AS SELECT 1 AS a", ""},
		{"CREATE OR REPLACE VIEW v_old WITH (oids = false) AS SELECT 1 AS a", CodeInvalidParameterValue},
		{"CREATE VIEW v_old WITH (oids = true) AS SELECT 1 AS a", CodeFeatureNotSupported},
		{"CREATE TEMP VIEW v2 WITH (oids = true) AS SELECT 1 AS a", CodeFeatureNotSupported},
		{"CREATE VIEW v2 WITH (oids = false, oids = false) AS SELECT 1 AS a", ""},
		{"CREATE RECURSIVE VIEW v3 (n) WITH (oids = false) AS SELECT 1", ""},
	} {
		for _, v := range []Version{PG12, PG18} {
			if got, _ := execCodeVersion(t, v, setup, tc.stmt); got != tc.want {
				t.Errorf("PG%d %s: code %q, want %q", v, tc.stmt, got, tc.want)
			}
		}
	}

	_, c := execCodeVersion(t, PG18, setup, `CREATE TABLE t1 WITH (oids = false, fillfactor = 50) AS SELECT 1 AS a;
		CREATE MATERIALIZED VIEW mv WITH (oids = false) AS SELECT 1 AS a;
		CREATE VIEW v1 WITH (oids = false, security_barrier) AS SELECT 1 AS a`)
	if got := c.GetRelation("public", "t1").Options; !slices.Equal(got, []string{"fillfactor=50"}) {
		t.Errorf("t1 options %q, want [fillfactor=50]", got)
	}
	if got := c.GetRelation("public", "mv").Options; got != nil {
		t.Errorf("mv options %q, want none", got)
	}
	if !c.GetRelation("public", "v1").SecurityBarrier {
		t.Error("v1 lost security_barrier")
	}
}
