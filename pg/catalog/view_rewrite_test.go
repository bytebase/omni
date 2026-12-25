package catalog

import "testing"

// TestViewRewriteRefused holds the rewriter's expansion of the views a
// query CREATE TABLE AS, CREATE MATERIALIZED VIEW or REFRESH MATERIALIZED
// VIEW runs with data reads: views that lead back to one being expanded
// are refused (42P17), and so is a view a user made while
// restrict_nonsystem_relation_kind names view (55000). WITH NO DATA runs
// nothing, and CREATE VIEW expands nothing. Every code here is what
// postgres:12.22 and postgres:18.7 answered.
func TestViewRewriteRefused(t *testing.T) {
	const base = `CREATE TABLE t (a int, b int); CREATE VIEW v AS SELECT a, b FROM t;
CREATE VIEW v1 AS SELECT 1 AS a; CREATE VIEW v2 AS SELECT a FROM v1; CREATE OR REPLACE VIEW v1 AS SELECT a FROM v2;
`
	tests := []dependencyCase{
		{name: "create table as, recursive views", sql: "CREATE TABLE r AS SELECT a FROM v1", pg12: "42P17", pg18: "42P17"},
		{name: "create table as, recursive views, no data", sql: "CREATE TABLE r AS SELECT a FROM v1 WITH NO DATA", pg12: "", pg18: ""},
		{name: "materialized view, recursive views", sql: "CREATE MATERIALIZED VIEW r AS SELECT a FROM v1", pg12: "42P17", pg18: "42P17"},
		{name: "materialized view, recursive views, no data", sql: "CREATE MATERIALIZED VIEW r AS SELECT a FROM v1 WITH NO DATA", pg12: "", pg18: ""},
		{name: "view over recursive views", sql: "CREATE VIEW r AS SELECT a FROM v1", pg12: "", pg18: ""},
		{name: "restricted", sql: "SET restrict_nonsystem_relation_kind = 'view'; CREATE TABLE r AS SELECT a FROM v", pg12: "55000", pg18: "55000"},
		{name: "restricted, no data", sql: "SET restrict_nonsystem_relation_kind = 'view'; CREATE TABLE r AS SELECT a FROM v WITH NO DATA", pg12: "", pg18: ""},
		{name: "restricted, materialized view, no data", sql: "SET restrict_nonsystem_relation_kind = 'view'; CREATE MATERIALIZED VIEW r AS SELECT a FROM v WITH NO DATA", pg12: "", pg18: ""},
		{name: "restricted, in a subquery", sql: "SET restrict_nonsystem_relation_kind = 'view'; CREATE TABLE r AS SELECT (SELECT a FROM v LIMIT 1) AS x", pg12: "55000", pg18: "55000"},
		{name: "restricted, a system view", sql: "SET restrict_nonsystem_relation_kind = 'view'; CREATE TABLE r AS SELECT schemaname FROM pg_tables", pg12: "", pg18: ""},
		{name: "restricted, refresh", sql: "CREATE MATERIALIZED VIEW mv AS SELECT a FROM v; SET restrict_nonsystem_relation_kind = 'view'; REFRESH MATERIALIZED VIEW mv", pg12: "55000", pg18: "55000"},
		{name: "foreign tables restricted", sql: "SET restrict_nonsystem_relation_kind = 'foreign-table'; CREATE TABLE r AS SELECT a FROM v", pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)
}
