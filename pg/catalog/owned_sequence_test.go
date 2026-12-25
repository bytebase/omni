package catalog

import "testing"

// TestIdentityAmongOwnedSequences holds an identity column that another
// sequence is OWNED BY to what PostgreSQL 12.22 and 13.23 answered: on 12
// getOwnedSequence finds both and refuses to choose (XX000) for ALTER COLUMN
// TYPE, DROP IDENTITY and LIKE ... INCLUDING IDENTITY; from 13 the identity
// sequence is its internal dependency's.
func TestIdentityAmongOwnedSequences(t *testing.T) {
	const fixture = `CREATE TABLE t (a int GENERATED ALWAYS AS IDENTITY, b int);
CREATE SEQUENCE dep_sequence OWNED BY t.a;`
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"alter_type", `ALTER TABLE t ALTER COLUMN a TYPE bigint`, answers{{PG12, "XX000"}, {PG13, "ok"}}},
		{"drop_identity", `ALTER TABLE t ALTER COLUMN a DROP IDENTITY`, answers{{PG12, "XX000"}, {PG13, "ok"}}},
		{"like_identity", `CREATE TABLE t2 (LIKE t INCLUDING IDENTITY)`, answers{{PG12, "XX000"}, {PG13, "ok"}}},
		{"like_no_identity", `CREATE TABLE t2 (LIKE t)`, answers{{PG12, "ok"}}},
		{"other_column_owned", `CREATE SEQUENCE s2 OWNED BY t.b; ALTER TABLE t ALTER COLUMN b TYPE bigint`, answers{{PG12, "ok"}}},
		{"after_unowned", `ALTER SEQUENCE dep_sequence OWNED BY NONE; ALTER TABLE t ALTER COLUMN a TYPE bigint`, answers{{PG12, "ok"}}},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG13, PG18} {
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
