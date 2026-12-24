package catalog

import (
	"strings"
	"testing"
)

// TestGeneratedColumnDependsOnColumns holds what a generated column's
// dependency on the columns its expression reads does, its own or one
// CREATE TABLE copied, as PostgreSQL 12.22, 14.20, 15.14 and 18.7 answer
// it. Before 15 the generated column depends automatically on them, so DROP
// COLUMN of one takes it along, unless something depends normally on it,
// and ALTER COLUMN TYPE finds the generated column itself: 42601 on a
// table, XX000 on a partitioned or foreign table. From 15 its expression
// depends normally on them (2BP01, 0A000).
func TestGeneratedColumnDependsOnColumns(t *testing.T) {
	const fdw = `CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w;`
	auto := answers{{PG12, "ok"}, {PG15, "2BP01"}}
	for _, tc := range []struct {
		name, setup, sql string
		want             answers
		table, columns   string // the columns the table keeps where the drop is taken
		check            func(*testing.T, *Catalog, Version)
	}{
		{"drop_column", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED);`,
			`ALTER TABLE t DROP COLUMN b`, auto, "t", "a", nil},
		{"drop_column_two_generated", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED, h int GENERATED ALWAYS AS (b + 1) STORED);`,
			`ALTER TABLE t DROP COLUMN b`, auto, "t", "a", nil},
		{"drop_column_added_generated", `CREATE TABLE t (a int, b int); ALTER TABLE t ADD COLUMN g text GENERATED ALWAYS AS (b::text) STORED;`,
			`ALTER TABLE t DROP COLUMN b`, auto, "t", "a", nil},
		{"drop_column_generated_index", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE INDEX ti ON t (g);`,
			`ALTER TABLE t DROP COLUMN b`, auto, "t", "a", nil},
		{"drop_column_generated_check", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED CHECK (g <> 'x'));`,
			`ALTER TABLE t DROP COLUMN b`, auto, "t", "a", nil},
		{"drop_column_generated_view", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE INDEX tib ON t (b); CREATE VIEW v AS SELECT g FROM t;`,
			`ALTER TABLE t DROP COLUMN b`, answers{{PG12, "2BP01"}}, "", "", func(t *testing.T, c *Catalog, v Version) {
				if len(c.indexesByRel[c.schemaByName["public"].Relations["t"].OID]) != 1 {
					t.Errorf("on %d: the refused drop took the index on b", v)
				}
			}},
		{"drop_column_inherited", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE TABLE c () INHERITS (p);`,
			`ALTER TABLE p DROP COLUMN b`, auto, "c", "a", nil},
		{"drop_column_partitioned", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (a::text) STORED) PARTITION BY LIST (b); CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1);`,
			`ALTER TABLE p DROP COLUMN a`, auto, "p1", "b", nil},
		{"drop_column_like", `CREATE TABLE t (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE TABLE l (LIKE t INCLUDING GENERATED);`,
			`ALTER TABLE l DROP COLUMN b`, auto, "l", "a", nil},
		{"drop_column_foreign", fdw + `CREATE FOREIGN TABLE ft (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED) SERVER s;`,
			`ALTER FOREIGN TABLE ft DROP COLUMN b`, auto, "ft", "a", nil},
		{"drop_column_no_inherit", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE TABLE c () INHERITS (p); ALTER TABLE c NO INHERIT p;`,
			`ALTER TABLE c DROP COLUMN b`, auto, "c", "a", nil},
		{"drop_column_detached", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (a::text) STORED) PARTITION BY LIST (b); CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1); ALTER TABLE p DETACH PARTITION p1;`,
			`ALTER TABLE p1 DROP COLUMN a`, auto, "p1", "b", nil},
		{"drop_column_merged_parents", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (b::text) STORED); CREATE TABLE q (z int, b int); CREATE TABLE c (x int) INHERITS (q, p); ALTER TABLE c NO INHERIT p; ALTER TABLE c NO INHERIT q; ALTER TABLE c DROP COLUMN z;`,
			`ALTER TABLE c DROP COLUMN b`, auto, "c", "a,x", nil},
		// Read again on today's search path, the copy's text would call s.f,
		// which the copy does not call.
		{"copy_keeps_function", `CREATE SCHEMA s; CREATE FUNCTION public.f(int) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT $1::text'; CREATE TABLE public.t (a int, g text GENERATED ALWAYS AS (f(a)) STORED); CREATE FUNCTION s.f(int) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT $1::text'; SET search_path = s, public; CREATE TABLE public.l (LIKE public.t INCLUDING GENERATED);`,
			`DROP FUNCTION s.f(int)`, answers{{PG12, "ok"}}, "", "", nil},
		{"alter_type_like", `CREATE TABLE t (a int, g text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE l (LIKE t INCLUDING GENERATED);`,
			`ALTER TABLE l ALTER COLUMN a TYPE bigint`, answers{{PG12, "42601"}, {PG15, "0A000"}}, "", "", nil},
		{"alter_type", `CREATE TABLE t (a int, g text GENERATED ALWAYS AS (a::text) STORED);`,
			`ALTER TABLE t ALTER COLUMN a TYPE bigint`, answers{{PG12, "42601"}, {PG15, "0A000"}}, "", "", nil},
		{"alter_type_inherited", `CREATE TABLE p (a int, g text GENERATED ALWAYS AS (a::text) STORED); CREATE TABLE c () INHERITS (p);`,
			`ALTER TABLE p ALTER COLUMN a TYPE bigint`, answers{{PG12, "42601"}, {PG15, "0A000"}}, "", "", nil},
		{"alter_type_partitioned", `CREATE TABLE p (a int, b int, g text GENERATED ALWAYS AS (a::text) STORED) PARTITION BY LIST (b); CREATE TABLE p1 PARTITION OF p FOR VALUES IN (1);`,
			`ALTER TABLE p ALTER COLUMN a TYPE bigint`, answers{{PG12, "XX000"}, {PG15, "0A000"}}, "", "", nil},
		{"alter_type_foreign", fdw + `CREATE FOREIGN TABLE ft (a int, g text GENERATED ALWAYS AS (a::text) STORED) SERVER s;`,
			`ALTER FOREIGN TABLE ft ALTER COLUMN a TYPE bigint`, answers{{PG12, "XX000"}, {PG15, "0A000"}}, "", "", nil},
	} {
		for v := PG12; v <= PG18; v++ {
			c := NewWithVersion(v)
			execSQL(t, c, tc.setup)
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
				continue
			}
			if tc.check != nil {
				tc.check(t, c, v)
			}
			if got != "ok" || tc.table == "" {
				continue
			}
			var names []string
			for _, col := range c.schemaByName["public"].Relations[tc.table].Columns {
				names = append(names, col.Name)
			}
			if got := strings.Join(names, ","); got != tc.columns {
				t.Errorf("%s on %d: %s keeps %s, want %s", tc.name, v, tc.table, got, tc.columns)
			}
		}
	}
}
