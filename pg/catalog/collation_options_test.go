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

// TestCollationOptionsByRelease holds CREATE COLLATION's options to what
// PostgreSQL 12.22, 14.25, 15.20, 16.16, 17.12 and 18.7 answered: LOCALE
// beside LC_COLLATE or LC_CTYPE is refused first (42601), the locale a
// provider reads must be given (42P17) before the provider's other checks,
// ICU takes its locale from LOCALE alone from 15, RULES is an attribute
// from 16 and the builtin provider exists from 17.
func TestCollationOptionsByRelease(t *testing.T) {
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"icu_lc", `CREATE COLLATION c1 (PROVIDER = icu, LC_COLLATE = 'und', LC_CTYPE = 'und')`, answers{{PG12, "ok"}, {PG15, "42P17"}}},
		{"rules_libc", `CREATE COLLATION c1 (LOCALE = 'C', RULES = '&a < b')`, answers{{PG12, "42601"}, {PG16, "42P17"}}},
		{"locale_and_lc", `CREATE COLLATION c1 (LOCALE = 'C', LC_COLLATE = 'C')`, answers{{PG12, "42601"}}},
		{"builtin", `CREATE COLLATION c1 (PROVIDER = builtin, LOCALE = 'C.UTF-8')`, answers{{PG12, "42P17"}, {PG17, "ok"}}},
		{"libc_nondeterministic_no_locale", `CREATE COLLATION c1 (PROVIDER = libc, DETERMINISTIC = false)`, answers{{PG12, "42P17"}}},
		{"lc_ctype_only", `CREATE COLLATION c1 (LC_CTYPE = 'C')`, answers{{PG12, "42P17"}}},
		{"icu_no_locale_rules", `CREATE COLLATION c1 (PROVIDER = icu, RULES = '&a < b')`, answers{{PG12, "42601"}, {PG16, "42P17"}}},
		{"locale_lc_bad_provider", `CREATE COLLATION c1 (PROVIDER = nosuch, LOCALE = 'C', LC_CTYPE = 'C')`, answers{{PG12, "42601"}}},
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
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, want)
			}
		}
	}
}

// TestRefreshDefaultCollation holds ALTER COLLATION "default" REFRESH
// VERSION to what PostgreSQL 12.22, 14.25, 15.20, 16.16 and 18.7 answered:
// before 15 the default collation's version has not changed; from 15 it is
// refused (XX000). A built-in collation of a name refreshes.
func TestRefreshDefaultCollation(t *testing.T) {
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"default", `ALTER COLLATION pg_catalog."default" REFRESH VERSION`, answers{{PG12, "ok"}, {PG15, "XX000"}}},
		{"c", `ALTER COLLATION pg_catalog."C" REFRESH VERSION`, answers{{PG12, "ok"}}},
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
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, want)
			}
		}
	}
}
