package catalog

import "testing"

// TestDefaultTablespacePgGlobal holds DefineRelation's refusal of pg_global
// (22023) when default_tablespace names it: every relation DefineRelation
// creates without a TABLESPACE clause is refused, a view, a composite type,
// a foreign table and a sequence among them, as are the sequences of serial
// and identity columns, which are created before their table. A temporary
// relation and a view OR REPLACE finds are not placed, nor is a sequence
// IF NOT EXISTS skips. Every code here is what postgres:12.22 and
// postgres:18.7 answered.
func TestDefaultTablespacePgGlobal(t *testing.T) {
	const base = "CREATE TABLE t1 (a int, b text); CREATE VIEW v1 AS SELECT 1 AS x; CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; SET default_tablespace = pg_global;\n"
	tests := []dependencyCase{
		{name: "view", sql: "CREATE VIEW v AS SELECT 1 AS x", pg12: "22023", pg18: "22023"},
		{name: "view of a taken name", sql: "CREATE VIEW t1 AS SELECT 1 AS x", pg12: "22023", pg18: "22023"},
		{name: "view replaced", sql: "CREATE OR REPLACE VIEW v1 AS SELECT 1 AS x", pg12: "", pg18: ""},
		{name: "view of a missing table", sql: "CREATE VIEW v AS SELECT * FROM nosuch", pg12: "42P01", pg18: "42P01"},
		{name: "temporary view", sql: "CREATE TEMP VIEW v AS SELECT 1 AS x", pg12: "", pg18: ""},
		{name: "composite type", sql: "CREATE TYPE c AS (a int)", pg12: "22023", pg18: "22023"},
		{name: "composite type of a taken name", sql: "CREATE TYPE t1 AS (a int)", pg12: "42710", pg18: "42710"},
		{name: "foreign table", sql: "CREATE FOREIGN TABLE ft (a int) SERVER s", pg12: "22023", pg18: "22023"},
		{name: "sequence", sql: "CREATE SEQUENCE sq", pg12: "22023", pg18: "22023"},
		{name: "sequence of a taken name", sql: "CREATE SEQUENCE t1", pg12: "22023", pg18: "22023"},
		{name: "sequence skipped", sql: "CREATE SEQUENCE IF NOT EXISTS t1", pg12: "", pg18: ""},
		{name: "sequence with a bad option", sql: "CREATE SEQUENCE sq INCREMENT 0", pg12: "22023", pg18: "22023"},
		{name: "temporary sequence", sql: "CREATE TEMP SEQUENCE sq", pg12: "", pg18: ""},
		{name: "serial in pg_default table", sql: "CREATE TABLE t2 (a serial) TABLESPACE pg_default", pg12: "22023", pg18: "22023"},
		{name: "identity in pg_default table", sql: "CREATE TABLE t2 (a int GENERATED ALWAYS AS IDENTITY) TABLESPACE pg_default", pg12: "22023", pg18: "22023"},
		{name: "added serial", sql: "ALTER TABLE t1 ADD COLUMN c serial", pg12: "22023", pg18: "22023"},
		{name: "added identity column", sql: "ALTER TABLE t1 ADD COLUMN c int GENERATED ALWAYS AS IDENTITY", pg12: "22023", pg18: "22023"},
		{name: "table", sql: "CREATE TABLE t2 (a int)", pg12: "22023", pg18: "22023"},
		{name: "unlogged table", sql: "CREATE UNLOGGED TABLE t2 (a int)", pg12: "22023", pg18: "22023"},
		{name: "materialized view", sql: "CREATE MATERIALIZED VIEW mv AS SELECT 1 AS x", pg12: "22023", pg18: "22023"},
	}
	runDependencyCases(t, base, tests)
}
