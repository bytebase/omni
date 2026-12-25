package catalog

import "testing"

// TestPartitionKeyWholeRow holds a partition key expression that reads the
// whole row to what PostgreSQL 12.22 and 13.23 answered: 12 refuses it
// (42P17); 13 reads it as every column.
func TestPartitionKeyWholeRow(t *testing.T) {
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"is_not_null", `CREATE TABLE p (a integer, b text) PARTITION BY RANGE (((p IS NOT NULL)))`, answers{{PG12, "42P17"}, {PG13, "ok"}}},
		{"system_column", `CREATE TABLE p (a integer, b text) PARTITION BY RANGE ((xmin::text))`, answers{{PG12, "42P17"}}},
		{"plain_expr", `CREATE TABLE p (a integer, b text) PARTITION BY RANGE ((a + 1))`, answers{{PG12, "ok"}}},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG12, PG13, PG18} {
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
