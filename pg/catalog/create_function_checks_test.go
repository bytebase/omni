package catalog

import "testing"

// TestCreateFunctionChecks holds CREATE FUNCTION to what PostgreSQL refuses
// of its AS clause, its SQL arguments and RETURNS TABLE: a second AS item
// for a language but C (42P13, interpret_AS_clause); a SQL function's
// pseudo-type argument but a polymorphic one or a record output column
// (42P13, fmgr_sql_validator); and an OUT or INOUT argument beside RETURNS
// TABLE, which the grammar refuses before anything is looked up (42601).
// Every code here is what postgres:12.22 and postgres:18.7 answered.
func TestCreateFunctionChecks(t *testing.T) {
	tests := []dependencyCase{
		{name: "two AS items, sql", sql: "CREATE FUNCTION f() RETURNS integer LANGUAGE sql AS 'SELECT 1', 'x'", pg12: "42P13", pg18: "42P13"},
		{name: "two AS items, plpgsql", sql: "CREATE FUNCTION f() RETURNS integer LANGUAGE plpgsql AS 'BEGIN RETURN 1; END', 'x'", pg12: "42P13", pg18: "42P13"},
		{name: "two AS items, internal", sql: "CREATE FUNCTION f(cstring) RETURNS integer LANGUAGE internal AS 'int4in', 'x'", pg12: "42P13", pg18: "42P13"},
		{name: "cstring argument", sql: "CREATE FUNCTION f(x cstring) RETURNS integer LANGUAGE sql AS 'SELECT 1'", pg12: "42P13", pg18: "42P13"},
		{name: "internal argument", sql: "CREATE FUNCTION f(x internal) RETURNS integer LANGUAGE sql AS 'SELECT 1'", pg12: "42P13", pg18: "42P13"},
		{name: "record argument", sql: "CREATE FUNCTION f(r record) RETURNS integer LANGUAGE sql AS 'SELECT 1'", pg12: "42P13", pg18: "42P13"},
		{name: "record output column", sql: "CREATE FUNCTION f(OUT r record) LANGUAGE sql AS 'SELECT ROW(1)'", pg12: "", pg18: ""},
		{name: "polymorphic argument", sql: "CREATE FUNCTION f(x anyelement) RETURNS integer LANGUAGE sql AS 'SELECT 1'", pg12: "", pg18: ""},
		// Before 14 only the input arguments are read (13.23 takes this,
		// 14.25 refuses it).
		{name: "void output column", sql: "SET check_function_bodies = off; CREATE FUNCTION f(OUT x void) LANGUAGE sql AS ''", pg12: "", pg18: "42P13"},
		{name: "variadic any", sql: "SET check_function_bodies = off; CREATE FUNCTION f(VARIADIC x \"any\") RETURNS int LANGUAGE sql AS ''", pg12: "42P13", pg18: "42P13"},
		{name: "out beside table", sql: "CREATE FUNCTION f(OUT a integer) RETURNS TABLE (b integer) LANGUAGE sql AS 'SELECT 1'", pg12: "42601", pg18: "42601"},
		{name: "inout beside table, missing language", sql: "CREATE FUNCTION f(INOUT a integer) RETURNS TABLE (b integer) LANGUAGE nosuchlang AS 'SELECT 1'", pg12: "42601", pg18: "42601"},
		{name: "in beside table", sql: "CREATE FUNCTION f(IN a integer) RETURNS TABLE (b integer) LANGUAGE sql AS 'SELECT 1'", pg12: "", pg18: ""},
	}
	runDependencyCases(t, "", tests)
}
