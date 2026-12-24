package catalog

import "testing"

// TestRoutineLookupSkipsTemp holds unqualified routine and operator lookups
// to what PostgreSQL 12.22 and 18.7 answered: they never search pg_temp,
// even where search_path lists it, so a routine there is found only by a
// qualified name. On 12 an extension script whose search path is "$user"
// (the session user's schema, which does not exist) and pg_temp makes its
// functions in pg_temp and cannot then find them; 14 refuses the schema
// name first.
func TestRoutineLookupSkipsTemp(t *testing.T) {
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"function", `CREATE FUNCTION pg_temp.ff() RETURNS int LANGUAGE sql AS 'select 1'; SET search_path = pg_temp, public; CREATE VIEW public.vv AS SELECT ff()`, answers{{PG12, "42883"}}},
		{"function_qualified", `CREATE FUNCTION pg_temp.ff() RETURNS int LANGUAGE sql AS 'select 1'; CREATE VIEW vq AS SELECT pg_temp.ff()`, answers{{PG12, "ok"}}},
		{"operator", `CREATE FUNCTION pg_temp.ff(int, int) RETURNS int LANGUAGE sql AS 'select 1'; CREATE OPERATOR pg_temp.### (PROCEDURE = pg_temp.ff, LEFTARG = int, RIGHTARG = int); SET search_path = pg_temp, public; CREATE VIEW public.vo AS SELECT 1 ### 2`, answers{{PG12, "42883"}}},
		{"extension_user_schema", `CREATE SCHEMA "$user"; CREATE EXTENSION pg_trgm SCHEMA "$user"`, answers{{PG12, "42883"}, {PG14, "42939"}}},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG13, PG14, PG18} {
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
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, want)
			}
		}
	}
}
