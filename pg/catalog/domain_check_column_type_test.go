package catalog

import "testing"

// TestDomainCheckColumnType holds the rebuild of a domain's CHECK that
// reads a column of the domain's base row type when ALTER COLUMN TYPE, or
// ALTER TYPE ... ALTER ATTRIBUTE TYPE, changes that column: the
// constraint depends on the column (find_expr_references_walker's
// FieldSelect), and ATPostAlterTypeParse adds it again (ALTER DOMAIN ...
// ADD CONSTRAINT), which analyzes it on the new type. Every code here is
// what postgres:12.22 and postgres:18.7 answered.
func TestDomainCheckColumnType(t *testing.T) {
	const base = "CREATE TABLE t (a integer, b integer);\n"
	tests := []dependencyCase{
		{name: "operator", setup: "CREATE DOMAIN d AS t CHECK ((VALUE).a > 0);", sql: "ALTER TABLE t ALTER COLUMN a TYPE text", pg12: "42883", pg18: "42883"},
		{name: "another column", setup: "CREATE DOMAIN d AS t CHECK ((VALUE).a > 0);", sql: "ALTER TABLE t ALTER COLUMN b TYPE text", pg12: "", pg18: ""},
		{name: "still valid", setup: "CREATE DOMAIN d AS t CHECK ((VALUE).a > 0);", sql: "ALTER TABLE t ALTER COLUMN a TYPE bigint", pg12: "", pg18: ""},
		{name: "domain over domain", setup: "CREATE DOMAIN d AS t; CREATE DOMAIN d2 AS d CHECK ((VALUE).a > 0);", sql: "ALTER TABLE t ALTER COLUMN a TYPE text", pg12: "42883", pg18: "42883"},
		{name: "whole row", setup: "CREATE DOMAIN d AS t CHECK (VALUE IS NOT NULL);", sql: "ALTER TABLE t ALTER COLUMN a TYPE text", pg12: "", pg18: ""},
		{name: "not valid", setup: "CREATE DOMAIN d AS t; ALTER DOMAIN d ADD CONSTRAINT c CHECK ((VALUE).a > 0) NOT VALID;", sql: "ALTER TABLE t ALTER COLUMN a TYPE text", pg12: "42883", pg18: "42883"},
		{name: "composite type attribute", setup: "CREATE TYPE ct AS (a integer); CREATE DOMAIN d AS ct CHECK ((VALUE).a > 0);", sql: "ALTER TYPE ct ALTER ATTRIBUTE a TYPE text", pg12: "42883", pg18: "42883"},
		{name: "keeps its name", setup: "CREATE DOMAIN d AS t CONSTRAINT pos CHECK ((VALUE).a > 0); ALTER TABLE t ALTER COLUMN a TYPE bigint;", sql: "ALTER DOMAIN d DROP CONSTRAINT pos", pg12: "", pg18: ""},
		{name: "function", setup: "CREATE DOMAIN d AS t CHECK (abs((VALUE).a) < 10);", sql: "ALTER TABLE t ALTER COLUMN a TYPE text", pg12: "42883", pg18: "42883"},
		{name: "with a table check", setup: "CREATE DOMAIN d AS t CHECK ((VALUE).a > 0); ALTER TABLE t ADD CONSTRAINT tc CHECK (a > 0);", sql: "ALTER TABLE t ALTER COLUMN a TYPE text", pg12: "42883", pg18: "42883"},
	}
	runDependencyCases(t, base, tests)
}
