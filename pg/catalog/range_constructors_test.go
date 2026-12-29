package catalog

import (
	"strings"
	"testing"
)

// TestRangeConstructors holds CREATE TYPE AS RANGE to what PostgreSQL 12.22,
// 14.20 and 18.7 answered: the range's two constructors, and from 14 its
// multirange's three, made in the range's schema whatever schema the
// multirange takes, are functions a query calls and a DROP FUNCTION refuses
// (2BP01); they go with their type, and what calls one keeps the type from
// a plain DROP TYPE (2BP01). A function of the same name and argument types
// is refused (42723), and CREATE OR REPLACE replaces the constructor. A
// migration leaves them out, as the type's CREATE makes them.
func TestRangeConstructors(t *testing.T) {
	const fixture = `CREATE SCHEMA ty; CREATE TYPE ty.r AS RANGE (SUBTYPE = int4);`
	cases := []struct {
		name, sql string
		want      map[Version]string
	}{
		{"call", `CREATE VIEW v AS SELECT ty.r(1, 2) AS a, ty.r(1, 3, '[]') AS b`, map[Version]string{PG12: "ok", PG18: "ok"}},
		{"call_multirange", `CREATE VIEW v AS SELECT ty.r_multirange() AS a, ty.r_multirange(ty.r(1, 2)) AS b, ty.r_multirange(ty.r(1, 2), ty.r(5, 6)) AS c`,
			map[Version]string{PG12: "42883", PG18: "ok"}},
		{"drop_function", `DROP FUNCTION ty.r(int4, int4)`, map[Version]string{PG12: "2BP01", PG18: "2BP01"}},
		{"drop_function_cascade", `DROP FUNCTION ty.r(int4, int4) CASCADE`, map[Version]string{PG12: "2BP01", PG18: "2BP01"}},
		{"create_function", `CREATE FUNCTION ty.r(int4, int4) RETURNS ty.r LANGUAGE sql AS 'SELECT NULL::ty.r'`, map[Version]string{PG12: "42723", PG18: "42723"}},
		{"drop_type", `DROP TYPE ty.r`, map[Version]string{PG12: "ok", PG18: "ok"}},
		{"drop_type_called", `CREATE VIEW v AS SELECT lower(ty.r(1, 2)) AS x; DROP TYPE ty.r`, map[Version]string{PG12: "2BP01", PG18: "2BP01"}},
		{"drop_type_called_cascade", `CREATE VIEW v AS SELECT lower(ty.r(1, 2)) AS x; DROP TYPE ty.r CASCADE`, map[Version]string{PG12: "ok", PG18: "ok"}},
		{"call_variadic", `CREATE VIEW v AS SELECT ty.r_multirange(VARIADIC ARRAY[ty.r(1, 2)]) AS a`, map[Version]string{PG12: "42883", PG18: "ok"}},
		{"create_or_replace", `CREATE OR REPLACE FUNCTION ty.r(int4, int4) RETURNS ty.r LANGUAGE sql AS 'SELECT NULL::ty.r'`, map[Version]string{PG12: "ok", PG18: "ok"}},
		{"multirange_other_schema", `CREATE SCHEMA mrs; CREATE TYPE ty.r3 AS RANGE (SUBTYPE = int4, MULTIRANGE_TYPE_NAME = mrs.mr3); CREATE VIEW v AS SELECT ty.mr3(ty.r3(1, 2)) AS a`,
			map[Version]string{PG18: "ok"}},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG18} {
			if _, ok := tc.want[v]; !ok {
				continue
			}
			c := NewWithVersion(v)
			execSQL(t, c, fixture)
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
			if got != tc.want[v] {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, tc.want[v])
			}
			if strings.HasPrefix(tc.name, "drop_type") && got == "ok" {
				if n := len(c.findUserProcsByName(c.GetSchema("ty"), "r")); n != 0 {
					t.Errorf("%s on %d: %d constructors left", tc.name, v, n)
				}
				if c.GetRelation("public", "v") != nil {
					t.Errorf("%s on %d: the view calling a constructor is left", tc.name, v)
				}
			}
		}
	}
}

// TestRangeConstructorsMigration holds a migration to a range type to the
// type's CREATE alone: the constructors it makes are no functions of the
// target's to create.
func TestRangeConstructorsMigration(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		from := NewWithVersion(v)
		to := NewWithVersion(v)
		execSQL(t, to, `CREATE TYPE r AS RANGE (SUBTYPE = int4)`)
		for _, e := range diffFunctions(from, to) {
			t.Errorf("on %d: function diff %s", v, e.Identity)
		}
		for _, e := range diffFunctions(to, from) {
			t.Errorf("on %d: function diff back %s", v, e.Identity)
		}
	}
}
