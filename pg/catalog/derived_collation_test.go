package catalog

import "testing"

// TestNoDerivedCollation holds the refusal (42P22) of a view, CREATE TABLE
// AS or materialized view column of a collatable type that has no
// collation: one whose inputs' implicit collations conflict, through an
// operator, a function, a CASE or a subquery column, unless COLLATE or a
// default-collated input settles it. Before 14 CREATE TABLE AS finds a
// taken name only after it checks the collations. Every code here is what
// postgres:12.22 and postgres:18.7 answered.
func TestNoDerivedCollation(t *testing.T) {
	const base = `CREATE TABLE t (c text COLLATE "C", d text COLLATE "POSIX", e text);` + "\n"
	tests := []dependencyCase{
		{name: "view, operator", sql: "CREATE VIEW v AS SELECT c || d AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "view, explicit", sql: `CREATE VIEW v AS SELECT c || d COLLATE "C" AS x FROM t`, pg12: "", pg18: ""},
		{name: "view, nested", sql: "CREATE VIEW v AS SELECT (c || d) || 'x' AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "view, function", sql: "CREATE VIEW v AS SELECT upper(c || d) AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "view, not collatable", sql: "CREATE VIEW v AS SELECT c = d AS x FROM t", pg12: "", pg18: ""},
		{name: "view, beside the default", sql: "CREATE VIEW v AS SELECT c || e AS x FROM t", pg12: "", pg18: ""},
		{name: "view, subquery column", sql: "CREATE VIEW v AS SELECT x FROM (SELECT c || d AS x FROM t) s", pg12: "42P22", pg18: "42P22"},
		{name: "view, over a subquery column", sql: "CREATE VIEW v AS SELECT x || 'a' AS y FROM (SELECT c || d AS x FROM t) s", pg12: "", pg18: ""},
		{name: "view, case", sql: "CREATE VIEW v AS SELECT CASE WHEN true THEN c ELSE d END AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "create table as, beside a constant", sql: "CREATE TABLE t2 AS SELECT c || 'x' AS x FROM t", pg12: "", pg18: ""},
		{name: "create table as", sql: "CREATE TABLE t2 AS SELECT c || d AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "create table as, named", sql: "CREATE TABLE t2 (y) AS SELECT c || d AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "create table as, coalesce", sql: "CREATE TABLE t2 AS SELECT coalesce(c, d) AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "create table as, union", sql: "CREATE TABLE t2 AS SELECT c FROM t UNION ALL SELECT d FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "create table as, taken name", sql: "CREATE TABLE t AS SELECT c || d AS x FROM t", pg12: "42P22", pg18: "42P07"},
		{name: "materialized view", sql: "CREATE MATERIALIZED VIEW mv AS SELECT c || d AS x FROM t", pg12: "42P22", pg18: "42P22"},
	}
	runDependencyCases(t, base, tests)
}
