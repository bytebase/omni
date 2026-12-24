package catalog

import "testing"

// TestRelOptionsByRelease holds storage parameters to what PostgreSQL
// 12.22, 13.23, 14.25, 15.20, 17.12 and 18.7 answered: a parameter a later
// release added is unrecognized before (22023), and vacuum_index_cleanup
// takes auto from 14.
func TestRelOptionsByRelease(t *testing.T) {
	const fixture = `CREATE TABLE t0 (a int);`
	cases := []struct {
		name, sql string
		want      answers
	}{
		{"insert_threshold", `CREATE TABLE t (a int) WITH (autovacuum_vacuum_insert_threshold = 10)`, answers{{PG12, "22023"}, {PG13, "ok"}}},
		{"deduplicate_items", `CREATE INDEX ON t0 (a) WITH (deduplicate_items = off)`, answers{{PG12, "22023"}, {PG13, "ok"}}},
		{"security_invoker", `CREATE VIEW v WITH (security_invoker = true) AS SELECT 1 AS x`, answers{{PG12, "22023"}, {PG15, "ok"}}},
		{"cleanup_auto", `CREATE TABLE t (a int) WITH (vacuum_index_cleanup = auto)`, answers{{PG12, "22023"}, {PG14, "ok"}}},
		{"cleanup_off", `CREATE TABLE t (a int) WITH (vacuum_index_cleanup = off)`, answers{{PG12, "ok"}}},
		{"max_threshold", `CREATE TABLE t (a int) WITH (autovacuum_vacuum_max_threshold = 100)`, answers{{PG12, "22023"}, {PG18, "ok"}}},
		{"toast_eager", `CREATE TABLE t (a text) WITH (toast.vacuum_max_eager_freeze_failure_rate = 0.5)`, answers{{PG12, "22023"}, {PG18, "ok"}}},
		{"eager_range", `ALTER TABLE t0 SET (vacuum_max_eager_freeze_failure_rate = 2)`, answers{{PG12, "22023"}}},
		{"max_threshold_min", `ALTER TABLE t0 SET (autovacuum_vacuum_max_threshold = -2)`, answers{{PG12, "22023"}}},
	}
	for _, tc := range cases {
		for v := PG12; v <= PG18; v++ {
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
