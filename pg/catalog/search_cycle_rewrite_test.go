package catalog

import "testing"

// TestSearchCycleRewrite holds the queries CREATE TABLE AS, CREATE
// MATERIALIZED VIEW and REFRESH run to what PostgreSQL 14.25 and 18.7
// answered: the rewriter refuses a recursive WITH query with SEARCH or
// CYCLE whose right-hand SELECT reads it in a subquery (0A000), wherever
// the WITH is, in a subquery, a sublink or a view the query reads; a query
// WITH NO DATA leaves unrun, and a view's definition, are not rewritten, and
// a target name another relation holds is refused or skipped first.
func TestSearchCycleRewrite(t *testing.T) {
	const nested = `WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT s.n + 1 FROM (SELECT n FROM r) s WHERE s.n < 3) SEARCH DEPTH FIRST BY n SET ord SELECT n FROM r`
	const view = `CREATE VIEW v AS ` + nested + `; `
	cases := []struct {
		name, sql, want string
	}{
		{"ctas_nested", `CREATE TABLE t AS ` + nested, "0A000"},
		{"ctas_direct", `CREATE TABLE t AS WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r WHERE n < 3) SEARCH DEPTH FIRST BY n SET ord SELECT n FROM r`, "ok"},
		{"ctas_join_direct", `CREATE TABLE t AS WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT r.n + 1 FROM r JOIN (SELECT 1 AS k) x ON true WHERE r.n < 3) SEARCH DEPTH FIRST BY n SET ord SELECT n FROM r`, "ok"},
		{"ctas_nested_no_data", `CREATE TABLE t AS ` + nested + ` WITH NO DATA`, "ok"},
		{"ctas_cycle_nested", `CREATE TABLE t AS WITH RECURSIVE r (n) AS (SELECT 1 UNION ALL SELECT s.n + 1 FROM (SELECT n FROM r) s WHERE s.n < 3) CYCLE n SET is_cycle USING path SELECT n FROM r`, "0A000"},
		{"ctas_in_subquery_with", `CREATE TABLE t AS SELECT * FROM (` + nested + `) q`, "0A000"},
		{"view_nested", view, "ok"},
		{"matview_nested", `CREATE MATERIALIZED VIEW mv AS ` + nested, "0A000"},
		{"matview_nested_no_data", `CREATE MATERIALIZED VIEW mv AS ` + nested + ` WITH NO DATA`, "ok"},
		{"ctas_from_view", view + `CREATE TABLE t AS SELECT * FROM v`, "0A000"},
		{"ctas_sublink", view + `CREATE TABLE t AS SELECT (SELECT count(*) FROM v) AS c`, "0A000"},
		{"refresh_no_data_matview", view + `CREATE MATERIALIZED VIEW mv AS SELECT * FROM v WITH NO DATA; REFRESH MATERIALIZED VIEW mv`, "0A000"},
		// The target name is checked before the query is rewritten.
		{"ctas_if_not_exists_existing", view + `CREATE TABLE t (n int); CREATE TABLE IF NOT EXISTS t AS SELECT * FROM v`, "ok"},
		{"ctas_existing", view + `CREATE TABLE t (n int); CREATE TABLE t AS SELECT * FROM v`, "42P07"},
		{"matview_existing", view + `CREATE TABLE t (n int); CREATE MATERIALIZED VIEW t AS SELECT * FROM v`, "42P07"},
	}
	for _, tc := range cases {
		for _, v := range []Version{PG14, PG18} {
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
			if got != tc.want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, tc.want)
			}
		}
	}
}
