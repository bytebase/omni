package catalog

import "testing"

// TestAlterColumnUsingTransformedFirst holds ALTER COLUMN TYPE ... USING
// on relations that are no tables to what PostgreSQL 12.22 and 13.23
// answered: 12 analyzes the USING expression against the relation's columns
// before it checks the relation's kind, so a column the expression names
// that does not exist is refused first (42703); from 13 the kind is checked
// first (42809).
func TestAlterColumnUsingTransformedFirst(t *testing.T) {
	const fixture = `CREATE SEQUENCE s; CREATE VIEW v AS SELECT 1 AS x; CREATE TABLE t (a int);`
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"seq_using_missing", `ALTER TABLE s ALTER COLUMN a TYPE bigint USING a + 1`, answers{{PG12, "42703"}, {PG13, "42809"}}},
		{"seq_using_valid", `ALTER TABLE s ALTER COLUMN last_value TYPE int USING last_value`, answers{{PG12, "42809"}}},
		{"view_using_missing", `ALTER TABLE v ALTER COLUMN x TYPE bigint USING nosuch`, answers{{PG12, "42703"}, {PG13, "42809"}}},
		{"view_using_valid", `ALTER TABLE v ALTER COLUMN x TYPE bigint USING x`, answers{{PG12, "42809"}}},
		{"table_using_missing", `ALTER TABLE t ADD COLUMN c int, ALTER COLUMN a TYPE bigint USING nosuch`, answers{{PG12, "42703"}}},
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
