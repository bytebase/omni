package catalog

import "testing"

// TestMatviewUnlogged holds transformCreateTableAsStmt's refusal (0A000) of
// an unlogged materialized view, which parse analysis makes after reading
// the query and before ExecCreateTableAs looks up the target's schema or
// finds its name taken. Every code here is what postgres:12.22 and
// postgres:18.7 answered.
func TestMatviewUnlogged(t *testing.T) {
	const base = "CREATE TABLE t (a int);\n"
	tests := []dependencyCase{
		{name: "unlogged", sql: "CREATE UNLOGGED MATERIALIZED VIEW mv AS SELECT 1 AS a", pg12: "0A000", pg18: "0A000"},
		{name: "with no data", sql: "CREATE UNLOGGED MATERIALIZED VIEW mv AS SELECT 1 AS a WITH NO DATA", pg12: "0A000", pg18: "0A000"},
		{name: "missing table first", sql: "CREATE UNLOGGED MATERIALIZED VIEW mv AS SELECT * FROM nosuch", pg12: "42P01", pg18: "42P01"},
		{name: "before if not exists", setup: "CREATE MATERIALIZED VIEW mv AS SELECT 1 AS a;", sql: "CREATE UNLOGGED MATERIALIZED VIEW IF NOT EXISTS mv AS SELECT 1 AS a", pg12: "0A000", pg18: "0A000"},
		{name: "before missing schema", sql: "CREATE UNLOGGED MATERIALIZED VIEW nosch.mv AS SELECT 1 AS a", pg12: "0A000", pg18: "0A000"},
		{name: "before temporary schema", sql: "CREATE UNLOGGED MATERIALIZED VIEW pg_temp.mv AS SELECT 1 AS a", pg12: "0A000", pg18: "0A000"},
		{name: "temporary source before missing schema", setup: "CREATE TEMP TABLE tt (a int);", sql: "CREATE MATERIALIZED VIEW nosch.mv AS SELECT * FROM tt", pg12: "0A000", pg18: "0A000"},
		{name: "matview query before missing schema", sql: "CREATE MATERIALIZED VIEW nosch.mv AS SELECT * FROM nosuch", pg12: "42P01", pg18: "42P01"},
		{name: "table query before missing schema", sql: "CREATE TABLE nosch.t2 AS SELECT * FROM nosuch", pg12: "42P01", pg18: "42P01"},
		{name: "table missing schema", sql: "CREATE TABLE nosch.t2 AS SELECT 1 AS a", pg12: "3F000", pg18: "3F000"},
		{name: "unlogged table", sql: "CREATE UNLOGGED TABLE t2 AS SELECT 1 AS a", pg12: "", pg18: ""},
		{name: "unlogged table in temporary schema", sql: "CREATE UNLOGGED TABLE pg_temp.t2 AS SELECT 1 AS a", pg12: "42P16", pg18: "42P16"},
		{name: "query before temporary schema", sql: "CREATE UNLOGGED TABLE pg_temp.t2 AS SELECT * FROM nosuch", pg12: "42P01", pg18: "42P01"},
		{name: "query before if not exists schema", sql: "CREATE TABLE IF NOT EXISTS nosch.t2 AS SELECT zzz FROM t", pg12: "42703", pg18: "42703"},
	}
	runDependencyCases(t, base, tests)
}
