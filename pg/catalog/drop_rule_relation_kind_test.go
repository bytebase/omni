package catalog

import "testing"

// TestDropRuleRelationKind holds table_openrv_extended's refusal (42809) of
// an index, a partitioned index or a composite type as the relation DROP
// RULE names, IF EXISTS or not; a sequence opens and holds no rule (42704).
// Every code here is what postgres:12.22 and postgres:18.7 answered.
func TestDropRuleRelationKind(t *testing.T) {
	const base = `CREATE TABLE t (a int);
CREATE INDEX i ON t (a);
CREATE TYPE ct AS (a int);
CREATE SEQUENCE s;
CREATE TABLE p (a int) PARTITION BY RANGE (a);
CREATE INDEX pi ON p (a);
`
	tests := []dependencyCase{
		{name: "index", sql: "DROP RULE r ON i", pg12: "42809", pg18: "42809"},
		{name: "index if exists", sql: "DROP RULE IF EXISTS r ON i", pg12: "42809", pg18: "42809"},
		{name: "composite type", sql: "DROP RULE r ON ct", pg12: "42809", pg18: "42809"},
		{name: "partitioned index", sql: "DROP RULE r ON pi", pg12: "42809", pg18: "42809"},
		{name: "sequence", sql: "DROP RULE r ON s", pg12: "42704", pg18: "42704"},
	}
	runDependencyCases(t, base, tests)
}
