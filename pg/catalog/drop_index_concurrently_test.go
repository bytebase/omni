package catalog

import "testing"

// TestDropPartitionedIndexConcurrently holds RemoveRelations' refusal
// (0A000) of DROP INDEX CONCURRENTLY of an index of a partitioned table,
// one made ON ONLY too; a plain DROP INDEX takes it. Every code here is what
// postgres:12.22 and postgres:18.7 answered.
func TestDropPartitionedIndexConcurrently(t *testing.T) {
	const base = "CREATE TABLE p (a int) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (1) TO (10); CREATE INDEX pi ON p (a);\n"
	tests := []dependencyCase{
		{name: "concurrently", sql: "DROP INDEX CONCURRENTLY pi", pg12: "0A000", pg18: "0A000"},
		{name: "plain", sql: "DROP INDEX pi", pg12: "", pg18: ""},
		{name: "concurrently, on only", sql: "CREATE TABLE q (a int) PARTITION BY RANGE (a); CREATE INDEX qi ON ONLY q (a); DROP INDEX CONCURRENTLY qi", pg12: "0A000", pg18: "0A000"},
		{name: "concurrently, missing, if exists", sql: "DROP INDEX CONCURRENTLY IF EXISTS nosuch", pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)
}
