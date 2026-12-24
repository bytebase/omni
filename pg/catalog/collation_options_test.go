package catalog

import "testing"

// TestCreateCollationOptionTwice holds CREATE COLLATION with an option given
// twice to what PostgreSQL does: 12.22 and 14.20 take the later value and
// never read the earlier one, and 15.14 and 18.7 refuse the statement
// (42601) whatever the values. An unknown option is refused on every
// release.
func TestCreateCollationOptionTwice(t *testing.T) {
	for _, tc := range []struct {
		name, sql string
		want      answers
		clause    string // the collation's definition where it is made
	}{
		{"locale_twice", `CREATE COLLATION c1 (LOCALE = 'C', LOCALE = 'POSIX')`,
			answers{{PG12, "ok"}, {PG15, "42601"}}, "(LOCALE = 'POSIX')"},
		{"deterministic_bad_then_good", `CREATE COLLATION c1 (LOCALE = 'C', DETERMINISTIC = 'bogus', DETERMINISTIC = true)`,
			answers{{PG12, "ok"}, {PG15, "42601"}}, "(DETERMINISTIC = true, LOCALE = 'C')"},
		{"provider_bad_then_good", `CREATE COLLATION c1 (PROVIDER = bogus, LOCALE = 'C', PROVIDER = libc)`,
			answers{{PG12, "ok"}, {PG15, "42601"}}, "(LOCALE = 'C', PROVIDER = 'libc')"},
		{"lc_collate_twice", `CREATE COLLATION c1 (LC_COLLATE = 'C', LC_CTYPE = 'C', LC_COLLATE = 'POSIX')`,
			answers{{PG12, "ok"}, {PG15, "42601"}}, "(LC_COLLATE = 'POSIX', LC_CTYPE = 'C')"},
		{"unknown_twice", `CREATE COLLATION c1 (LOCALE = 'C', bogus = 'x', bogus = 'y')`,
			answers{{PG12, "42601"}}, ""},
	} {
		for v := PG12; v <= PG18; v++ {
			c := NewWithVersion(v)
			got := "ok"
			if err := execSQLErr(c, tc.sql); err != nil {
				got = errorVerdict(err)
			}
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: got %s, want %s", tc.name, v, got, want)
				continue
			}
			if got != "ok" {
				continue
			}
			uc := c.schemaByName["public"].Collations["c1"]
			if uc == nil {
				t.Errorf("%s on %d: no collation made", tc.name, v)
			} else if uc.DefClause != tc.clause {
				t.Errorf("%s on %d: definition %s, want %s", tc.name, v, uc.DefClause, tc.clause)
			}
		}
	}
}
