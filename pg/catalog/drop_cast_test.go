package catalog

import "testing"

// TestDropCast holds DROP CAST and COMMENT ON CAST to the cast
// get_object_address finds: each type is looked up by LookupTypeNameOid,
// which takes a shell, then the cast between them, each refused with 42704
// when missing, and skipped with IF EXISTS. A built-in cast is pinned
// (2BP01), and a dropped cast is gone. Every code here is what
// postgres:12.22 and postgres:18.7 answered.
func TestDropCast(t *testing.T) {
	const base = `CREATE SCHEMA ty; CREATE TYPE ty.ty_shell; CREATE TYPE ty.c AS (a int);
CREATE FUNCTION ty.cf(ty.c) RETURNS int LANGUAGE sql AS 'SELECT 1';
CREATE CAST (ty.c AS int) WITH FUNCTION ty.cf(ty.c);
`
	tests := []dependencyCase{
		{name: "drop", sql: "DROP CAST (ty.c AS int)", pg12: "", pg18: ""},
		{name: "drop twice", sql: "DROP CAST (ty.c AS int); DROP CAST (ty.c AS int)", pg12: "42704", pg18: "42704"},
		{name: "drop missing", sql: "DROP CAST (ty.c AS bigint)", pg12: "42704", pg18: "42704"},
		{name: "drop missing, if exists", sql: "DROP CAST IF EXISTS (ty.c AS bigint)", pg12: "", pg18: ""},
		{name: "drop missing type", sql: "DROP CAST (no_such_type AS integer)", pg12: "42704", pg18: "42704"},
		{name: "drop missing type, if exists", sql: "DROP CAST IF EXISTS (no_such_type AS integer)", pg12: "", pg18: ""},
		{name: "drop missing schema", sql: "DROP CAST (nosch.t AS int)", pg12: "3F000", pg18: "3F000"},
		{name: "drop missing schema, if exists", sql: "DROP CAST IF EXISTS (nosch.t AS int)", pg12: "", pg18: ""},
		{name: "drop from a shell", sql: "DROP CAST (ty.ty_shell AS integer)", pg12: "42704", pg18: "42704"},
		{name: "drop built-in", sql: "DROP CAST (int4 AS int8)", pg12: "2BP01", pg18: "2BP01"},
		{name: "comment", sql: "COMMENT ON CAST (ty.c AS int) IS 'x'", pg12: "", pg18: ""},
		{name: "comment missing", sql: "COMMENT ON CAST (ty.c AS bigint) IS 'x'", pg12: "42704", pg18: "42704"},
		{name: "comment missing type", sql: "COMMENT ON CAST (no_such_type AS bigint) IS 'x'", pg12: "42704", pg18: "42704"},
	}
	runDependencyCases(t, base, tests)
}
