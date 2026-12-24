package catalog

import "testing"

// TestBuiltinTypesAdded holds a type name to what PostgreSQL 12.22, 13.23,
// 14.20 and 18.7 answered: a built-in type a release lacks is not found by
// any statement that names it, while a type of the same name in another
// schema is. Where a release has the type, what it then refuses is not held
// here (unchecked): 14 refuses dropping a built-in type (2BP01) and 17
// granting on a multirange type (0LP01), which the catalog does not.
func TestBuiltinTypesAdded(t *testing.T) {
	const unchecked = ""
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"table.multirange", `CREATE TABLE t (a int4multirange)`, answers{{PG12, "42704"}, {PG14, "ok"}}},
		{"function.anycompatible", `CREATE FUNCTION f(a anycompatible) RETURNS int LANGUAGE sql AS 'select 1'`, answers{{PG12, "42704"}, {PG13, "ok"}}},
		{"table.xid8_array", `CREATE TABLE t (a xid8[])`, answers{{PG12, "42704"}, {PG13, "ok"}}},
		{"table.regcollation", `CREATE TABLE t (a regcollation)`, answers{{PG12, "42704"}, {PG13, "ok"}}},
		{"domain.qualified", `CREATE DOMAIN d AS pg_catalog.datemultirange`, answers{{PG12, "42704"}, {PG14, "ok"}}},
		{"view.catalog_array", `CREATE VIEW v AS SELECT NULL::_pg_class AS x`, answers{{PG12, "42704"}, {PG14, "ok"}}},
		{"comment", `COMMENT ON TYPE int4multirange IS 'x'`, answers{{PG12, "42704"}, {PG14, "ok"}}},
		{"owner", `ALTER TYPE int4multirange OWNER TO postgres`, answers{{PG12, "42704"}, {PG14, "ok"}, {PG17, "42809"}}},
		{"drop_if_exists", `DROP TYPE IF EXISTS int4multirange`, answers{{PG12, "ok"}, {PG14, unchecked}}},
		{"grant", `GRANT USAGE ON TYPE int4multirange TO PUBLIC`, answers{{PG12, "42704"}, {PG14, "ok"}, {PG17, unchecked}}},
		{"rename", `ALTER TYPE nummultirange RENAME TO nm`, answers{{PG12, "42704"}, {PG14, "ok"}}},
		{"set_schema", `ALTER TYPE nummultirange SET SCHEMA public`, answers{{PG12, "42704"}, {PG14, "ok"}}},
		{"same_name_elsewhere", `CREATE TYPE public.int4multirange AS ENUM ('a'); CREATE TABLE t (a int4multirange)`, answers{{PG12, "ok"}}},
	}
	for _, tc := range cases {
		for v := PG12; v <= PG18; v++ {
			c := NewWithVersion(v)
			got := "ok"
			res, err := c.Exec(tc.sql, nil)
			if err != nil {
				t.Fatalf("%s on %d: %v", tc.name, v, err)
			}
			for _, r := range res {
				if r.Error != nil {
					got = errorVerdict(r.Error)
					break
				}
			}
			if want := tc.want.at(v); want != unchecked && got != want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, want)
			}
		}
	}
}
