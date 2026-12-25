package catalog

import "testing"

// TestUsingIndexTransform holds what parse analysis refuses of a key or
// unique constraint USING INDEX: in CREATE TABLE it is refused (0A000)
// once a second primary key ahead of it is (42P16); on a foreign table any
// key, unique or exclusion constraint is refused (0A000) before the index
// is looked at, from 13 whichever of ALTER TABLE and ALTER FOREIGN TABLE
// names it; and an index of a partitioned table made ON ONLY is not valid
// (55000) until each partition's index is attached, ahead of the refusal of
// USING INDEX on a partitioned table (0A000). Every code here is what
// postgres:12.22 and postgres:18.7 answered.
func TestUsingIndexTransform(t *testing.T) {
	const base = `CREATE TABLE t (a int, b int); CREATE UNIQUE INDEX t_a ON t (a);
CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w; CREATE FOREIGN TABLE ft (a int) SERVER s;
CREATE TABLE p (k int) PARTITION BY RANGE (k); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (1) TO (10); CREATE TABLE p2 PARTITION OF p FOR VALUES FROM (10) TO (20);
`
	tests := []dependencyCase{
		{name: "create table", sql: "CREATE TABLE t2 (a int, CONSTRAINT u UNIQUE USING INDEX t_a)", pg12: "0A000", pg18: "0A000"},
		{name: "create table, missing index", sql: "CREATE TABLE t2 (a int, CONSTRAINT u UNIQUE USING INDEX nosuch)", pg12: "0A000", pg18: "0A000"},
		{name: "create table, primary key twice", sql: "CREATE TABLE t2 (a int PRIMARY KEY, PRIMARY KEY USING INDEX t_a)", pg12: "42P16", pg18: "42P16"},
		{name: "create table, missing type", sql: "CREATE TABLE t2 (a nosuchtype, UNIQUE USING INDEX t_a)", pg12: "42704", pg18: "42704"},
		{name: "create foreign table", sql: "CREATE FOREIGN TABLE ft2 (a int, UNIQUE USING INDEX t_a) SERVER s", pg12: "0A000", pg18: "0A000"},
		{name: "alter foreign table, primary key", sql: "ALTER FOREIGN TABLE ft ADD PRIMARY KEY USING INDEX t_a", pg12: "0A000", pg18: "0A000"},
		{name: "alter foreign table, missing index", sql: "ALTER FOREIGN TABLE ft ADD CONSTRAINT u UNIQUE USING INDEX nosuch", pg12: "0A000", pg18: "0A000"},
		{name: "alter foreign table, exclusion", sql: "ALTER FOREIGN TABLE ft ADD CONSTRAINT x EXCLUDE (a WITH =)", pg12: "0A000", pg18: "0A000"},
		{name: "partitioned, only", sql: "CREATE UNIQUE INDEX pu ON ONLY p (k); ALTER TABLE p ADD CONSTRAINT u UNIQUE USING INDEX pu", pg12: "55000", pg18: "55000"},
		{name: "partitioned, half attached", sql: "CREATE UNIQUE INDEX pu ON ONLY p (k); CREATE UNIQUE INDEX p1u ON p1 (k); ALTER INDEX pu ATTACH PARTITION p1u; ALTER TABLE p ADD CONSTRAINT u UNIQUE USING INDEX pu", pg12: "55000", pg18: "55000"},
		{name: "partitioned, all attached", sql: "CREATE UNIQUE INDEX pu ON ONLY p (k); CREATE UNIQUE INDEX p1u ON p1 (k); CREATE UNIQUE INDEX p2u ON p2 (k); ALTER INDEX pu ATTACH PARTITION p1u; ALTER INDEX pu ATTACH PARTITION p2u; ALTER TABLE p ADD CONSTRAINT u UNIQUE USING INDEX pu", pg12: "0A000", pg18: "0A000"},
		{name: "partitioned, recursive index", sql: "CREATE UNIQUE INDEX pu ON p (k); ALTER TABLE p ADD CONSTRAINT u UNIQUE USING INDEX pu", pg12: "0A000", pg18: "0A000"},
		{name: "partitioned without partitions, only", sql: "CREATE TABLE q (k int) PARTITION BY RANGE (k); CREATE UNIQUE INDEX qu ON ONLY q (k); ALTER TABLE q ADD CONSTRAINT u UNIQUE USING INDEX qu", pg12: "0A000", pg18: "0A000"},
		{name: "partitioned, only, not unique", sql: "CREATE INDEX pn ON ONLY p (k); ALTER TABLE p ADD CONSTRAINT u UNIQUE USING INDEX pn", pg12: "55000", pg18: "55000"},
	}
	runDependencyCases(t, base, tests)
}
