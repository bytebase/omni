package catalog

import "testing"

// TestViewDefineChecks holds CREATE VIEW to DefineView and
// DefineVirtualRelation: UNLOGGED is a syntax error (42601) once the query
// is analyzed, and OR REPLACE refuses a relation of the creation schema that
// is not a view (42809), a system catalog among them. Every code here is
// what postgres:12.22 and postgres:18.7 answered.
func TestViewDefineChecks(t *testing.T) {
	const base = "CREATE TABLE t (a int);\n"
	tests := []dependencyCase{
		{name: "unlogged", sql: "CREATE UNLOGGED VIEW v AS SELECT 1 AS x", pg12: "42601", pg18: "42601"},
		{name: "unlogged, bad query", sql: "CREATE UNLOGGED VIEW v AS SELECT * FROM nosuch", pg12: "42P01", pg18: "42P01"},
		{name: "replace a catalog", sql: "CREATE OR REPLACE VIEW pg_catalog.pg_class AS SELECT 1 AS x", pg12: "42809", pg18: "42809"},
		{name: "replace a catalog, bad query", sql: "CREATE OR REPLACE VIEW pg_catalog.pg_class AS SELECT * FROM nosuch", pg12: "42P01", pg18: "42P01"},
		{name: "replace a table", sql: "CREATE OR REPLACE VIEW t AS SELECT 1 AS x", pg12: "42809", pg18: "42809"},
	}
	runDependencyCases(t, base, tests)
}
