package catalog

import "testing"

// TestForeignKeyCollations holds a foreign key's collations to what
// PostgreSQL 17.12 and 18.7 answered: from 18 a pair of columns whose
// collations differ is refused when either is nondeterministic (42P21),
// including a copy of the same collation and a column ALTER TYPE gives one.
func TestForeignKeyCollations(t *testing.T) {
	const fixture = `CREATE COLLATION nd (provider = icu, locale = 'und-u-ks-level2', deterministic = false);
CREATE COLLATION nd2 FROM nd;
CREATE COLLATION det (provider = icu, locale = 'und');
CREATE TABLE tgt (b text COLLATE nd UNIQUE);
CREATE TABLE tgt_det (b text COLLATE det UNIQUE);`
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"to_nondeterministic", `CREATE TABLE t (b text REFERENCES tgt (b))`, answers{{PG17, "ok"}, {PG18, "42P21"}}},
		{"same_nondeterministic", `CREATE TABLE t (b text COLLATE nd REFERENCES tgt (b))`, answers{{PG17, "ok"}}},
		{"copy_nondeterministic", `CREATE TABLE t (b text COLLATE nd2 REFERENCES tgt (b))`, answers{{PG17, "ok"}, {PG18, "42P21"}}},
		{"from_nondeterministic", `CREATE TABLE t (b text COLLATE nd REFERENCES tgt_det (b))`, answers{{PG17, "ok"}, {PG18, "42P21"}}},
		{"two_deterministic", `CREATE TABLE t (b text COLLATE "C" REFERENCES tgt_det (b))`, answers{{PG17, "ok"}}},
		{"alter_type", `CREATE TABLE t (b text REFERENCES tgt_det (b)); ALTER TABLE t ALTER COLUMN b TYPE text COLLATE nd`, answers{{PG17, "ok"}, {PG18, "42P21"}}},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG17, PG18} {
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
			if want := tc.want.at(v); got != want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, want)
			}
		}
	}
}
