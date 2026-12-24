package catalog

import "testing"

// TestDropSystemRelationKind holds DROP and ALTER ... DEPENDS ON EXTENSION
// on a name that resolves to a relation PostgreSQL defines: the relation is
// found, and refused when it is of another kind (42809), even with IF
// EXISTS. A foreign table that does not exist is an undefined object
// (42704), not an undefined table. Every code here is what postgres:12.22
// and postgres:18.7 answered.
func TestDropSystemRelationKind(t *testing.T) {
	const base = "CREATE TABLE t (a int);\n"
	tests := []dependencyCase{
		{name: "drop view of a catalog", sql: "DROP VIEW pg_catalog.pg_class", pg12: "42809", pg18: "42809"},
		{name: "drop view of a catalog, cascade", sql: "DROP VIEW pg_class CASCADE", pg12: "42809", pg18: "42809"},
		{name: "drop table of a system view", sql: "DROP TABLE pg_catalog.pg_tables", pg12: "42809", pg18: "42809"},
		{name: "drop view of an information_schema table", sql: "DROP VIEW information_schema.sql_features", pg12: "42809", pg18: "42809"},
		{name: "drop materialized view of a system view", sql: "DROP MATERIALIZED VIEW pg_tables", pg12: "42809", pg18: "42809"},
		{name: "drop index of a catalog", sql: "DROP INDEX pg_catalog.pg_class", pg12: "42809", pg18: "42809"},
		{name: "drop index of a catalog, unqualified", sql: "DROP INDEX pg_class", pg12: "42809", pg18: "42809"},
		{name: "drop index concurrently of a catalog", sql: "DROP INDEX CONCURRENTLY pg_catalog.pg_class", pg12: "42809", pg18: "42809"},
		{name: "drop sequence of a catalog", sql: "DROP SEQUENCE pg_class", pg12: "42809", pg18: "42809"},
		{name: "drop foreign table of a catalog", sql: "DROP FOREIGN TABLE pg_class", pg12: "42809", pg18: "42809"},
		{name: "drop foreign table of a catalog, if exists", sql: "DROP FOREIGN TABLE IF EXISTS pg_class", pg12: "42809", pg18: "42809"},
		{name: "drop table of a catalog", sql: "DROP TABLE pg_class", pg12: "42501", pg18: "42501"},
		{name: "drop missing foreign table", sql: "DROP FOREIGN TABLE nosuch", pg12: "42704", pg18: "42704"},
		{name: "drop missing foreign table, if exists", sql: "DROP FOREIGN TABLE IF EXISTS nosuch", pg12: "", pg18: ""},
		{name: "drop foreign table in a missing schema", sql: "DROP FOREIGN TABLE nosch.nosuch", pg12: "3F000", pg18: "3F000"},
		{name: "drop foreign table of a table", sql: "DROP FOREIGN TABLE t", pg12: "42809", pg18: "42809"},
		{name: "index depends of a catalog", sql: "ALTER INDEX pg_catalog.pg_class DEPENDS ON EXTENSION plpgsql", pg12: "42809", pg18: "42809"},
		{name: "materialized view depends of a catalog", sql: "ALTER MATERIALIZED VIEW pg_catalog.pg_class DEPENDS ON EXTENSION plpgsql", pg12: "42809", pg18: "42809"},
		{name: "materialized view depends of a system view", sql: "ALTER MATERIALIZED VIEW pg_catalog.pg_tables DEPENDS ON EXTENSION plpgsql", pg12: "42809", pg18: "42809"},
	}
	runDependencyCases(t, base, tests)
}
