package catalog

import "testing"

// TestColumnOptionsNotForeign holds the refusal (42809) of a column's
// OPTIONS on a table that is not foreign: they become an ALTER FOREIGN
// TABLE run after the table, its indexes and its foreign keys are made.
// Every code here is what postgres:12.22 and postgres:18.7 answered.
func TestColumnOptionsNotForeign(t *testing.T) {
	const base = "CREATE TABLE t (a int);\n"
	tests := []dependencyCase{
		{name: "table", sql: "CREATE TABLE tc (a int OPTIONS (x 'y'), b text)", pg12: "42809", pg18: "42809"},
		{name: "partitioned table", sql: "CREATE TABLE tc (a int OPTIONS (x 'y')) PARTITION BY RANGE (a)", pg12: "42809", pg18: "42809"},
		{name: "temporary table", sql: "CREATE TEMP TABLE tc (a int OPTIONS (x 'y'))", pg12: "42809", pg18: "42809"},
		{name: "after an index", sql: "CREATE TABLE tc (a int OPTIONS (x 'y'), b point UNIQUE)", pg12: "42704", pg18: "42704"},
		{name: "after a check", sql: "CREATE TABLE tc (a int OPTIONS (x 'y') CHECK (a > 'x'))", pg12: "22P02", pg18: "22P02"},
		{name: "after a foreign key", sql: "CREATE TABLE tc (a int OPTIONS (x 'y') REFERENCES nosuch)", pg12: "42P01", pg18: "42P01"},
		{name: "if not exists", sql: "CREATE TABLE IF NOT EXISTS t (a int OPTIONS (x 'y'))", pg12: "", pg18: ""},
		{name: "add column", sql: "ALTER TABLE t ADD COLUMN b int OPTIONS (x 'y')", pg12: "42809", pg18: "42809"},
		{name: "foreign table", sql: "CREATE FOREIGN DATA WRAPPER w; CREATE SERVER sv FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int OPTIONS (x 'y')) SERVER sv", pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)
}
