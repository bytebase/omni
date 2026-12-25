package catalog

import "testing"

// TestCreateSchemaChecks holds CREATE SCHEMA to CreateSchemaCommand's
// order: the AUTHORIZATION role first (42704; PUBLIC is no role), then the
// reserved prefix and a taken name, then every element's schema, which
// must be the one being created (42P15), before any element runs. Every
// code here is what postgres:12.22 and postgres:18.7 answered.
func TestCreateSchemaChecks(t *testing.T) {
	const base = "CREATE SCHEMA other; CREATE TABLE other.t (a int);\n"
	tests := []dependencyCase{
		{name: "missing role", sql: "CREATE SCHEMA s1 AUTHORIZATION no_such_role", pg12: "42704", pg18: "42704"},
		{name: "missing role before the reserved prefix", sql: "CREATE SCHEMA pg_x AUTHORIZATION no_such_role", pg12: "42704", pg18: "42704"},
		{name: "missing role before a taken name", sql: "CREATE SCHEMA other AUTHORIZATION no_such_role", pg12: "42704", pg18: "42704"},
		{name: "public", sql: "CREATE SCHEMA s1 AUTHORIZATION public", pg12: "42704", pg18: "42704"},
		{name: "public alone", sql: "CREATE SCHEMA AUTHORIZATION public", pg12: "42704", pg18: "42704"},
		{name: "taken name before an element", sql: "CREATE SCHEMA other CREATE TABLE elsewhere.t2 (a int)", pg12: "42P06", pg18: "42P06"},
		{name: "table elsewhere", sql: "CREATE SCHEMA s1 CREATE TABLE other.t2 (a int)", pg12: "42P15", pg18: "42P15"},
		{name: "index on a table elsewhere", sql: "CREATE SCHEMA s1 CREATE INDEX ON other.t (a)", pg12: "42P15", pg18: "42P15"},
		{name: "view elsewhere", sql: "CREATE SCHEMA s1 CREATE VIEW other.v AS SELECT 1", pg12: "42P15", pg18: "42P15"},
		{name: "sequence elsewhere", sql: "CREATE SCHEMA s1 CREATE SEQUENCE other.sq", pg12: "42P15", pg18: "42P15"},
		{name: "elsewhere after a bad element", sql: "CREATE SCHEMA s1 CREATE TABLE t1 (a nosuchtype) CREATE TABLE other.t3 (a int)", pg12: "42P15", pg18: "42P15"},
		{name: "qualified with itself", sql: "CREATE SCHEMA s1 CREATE TABLE s1.t (a int)", pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)
}
