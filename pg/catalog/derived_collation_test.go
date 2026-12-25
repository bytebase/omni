package catalog

import (
	"strings"
	"testing"
)

// TestNoDerivedCollation holds the refusal (42P22) of a view, CREATE TABLE
// AS or materialized view column of a collatable type that has no
// collation: one whose inputs' implicit collations conflict, through an
// operator, a function, a CASE or a subquery column, unless COLLATE or a
// default-collated input settles it. A statement that runs its query with
// data judges the planner's columns, which may have folded a CASE or a
// COALESCE or inlined a SQL function. Before 14 CREATE TABLE AS finds a
// taken name only after it checks the collations. Every code here is what
// postgres:12.22 and postgres:18.7 answered.
func TestNoDerivedCollation(t *testing.T) {
	const base = `CREATE TABLE t (c text COLLATE "C", d text COLLATE "POSIX", e text);
CREATE FUNCTION pick(a text, b text) RETURNS text LANGUAGE sql IMMUTABLE AS 'SELECT a';
CREATE DOMAIN dc AS text COLLATE "C"; CREATE DOMAIN dd AS text;` + "\n"
	// A long UNION ALL chain is walked once per branch.
	unions := "SELECT 1 AS a" + strings.Repeat(" UNION ALL SELECT 1", 40)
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
		// With data the planner's columns are checked: a CASE whose test
		// folds, a COALESCE with a constant and an inlined SQL function
		// leave one input. A materialized view runs its query so before 17.
		{name: "create table as, case folded", sql: "CREATE TABLE t2 AS SELECT CASE WHEN true THEN c ELSE d END AS x FROM t", pg12: "", pg18: ""},
		{name: "create table as, case folded, no data", sql: "CREATE TABLE t2 AS SELECT CASE WHEN true THEN c ELSE d END AS x FROM t WITH NO DATA", pg12: "42P22", pg18: "42P22"},
		{name: "materialized view, case folded", sql: "CREATE MATERIALIZED VIEW mv AS SELECT CASE WHEN true THEN c ELSE d END AS x FROM t", pg12: "", pg18: "42P22"},
		{name: "create table as, case on a column", sql: "CREATE TABLE t2 AS SELECT CASE WHEN e = 'a' THEN c ELSE d END AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "create table as, coalesce with a constant", sql: "CREATE TABLE t2 AS SELECT coalesce('a', c, d) AS x FROM t", pg12: "", pg18: ""},
		{name: "create table as, sql function", sql: "CREATE TABLE t2 AS SELECT pick(c, d) AS x FROM t", pg12: "", pg18: ""},
		{name: "create table as, sql function, no data", sql: "CREATE TABLE t2 AS SELECT pick(c, d) AS x FROM t WITH NO DATA", pg12: "42P22", pg18: "42P22"},
		{name: "create table as, folded in a subquery", sql: "CREATE TABLE t2 AS SELECT x FROM (SELECT CASE WHEN true THEN c ELSE d END AS x FROM t) s", pg12: "", pg18: ""},
		{name: "create table as, greatest", sql: "CREATE TABLE t2 AS SELECT greatest('z', c, d) AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "create table as, a long union", sql: "CREATE TABLE t2 AS " + unions, pg12: "", pg18: ""},
		// A domain declared with a collation other than the default gives
		// it; the default's passes the conflict on.
		{name: "view, cast to a collated domain", sql: "CREATE VIEW v AS SELECT (c || d)::dc AS x FROM t", pg12: "", pg18: ""},
		{name: "view, cast to a domain", sql: "CREATE VIEW v AS SELECT (c || d)::dd AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "view, cast to text", sql: "CREATE VIEW v AS SELECT (c || d)::text AS x FROM t", pg12: "42P22", pg18: "42P22"},
		{name: "create table as, cast to a collated domain, no data", sql: "CREATE TABLE t2 AS SELECT (c || d)::dc AS x FROM t WITH NO DATA", pg12: "", pg18: ""},
		// A subquery column with no collation carries none, so another
		// input's settles the expression over it.
		{name: "view, beside a subquery column with none", sql: "CREATE VIEW v AS SELECT x || d AS y FROM (SELECT c || d AS x, d FROM t) s", pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)
}
