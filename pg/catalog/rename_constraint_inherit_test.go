package catalog

import "testing"

// TestRenameInheritedConstraint holds ALTER TABLE ... RENAME CONSTRAINT to
// rename_constraint_internal: a typed table is refused (42809) before the
// constraint is looked up; an inheritable CHECK constraint is renamed in
// every descendant, each holding it from as many parents as it has in the
// tree (42P16 otherwise), and a name a descendant uses is refused (42710);
// ONLY on a table with children is refused (42P16), and so is a constraint
// the table inherits. Every code here is what postgres:12.22 and
// postgres:18.7 answered.
func TestRenameInheritedConstraint(t *testing.T) {
	const base = `CREATE TABLE p (a int CONSTRAINT ck CHECK (a > 0), b int CONSTRAINT ni CHECK (b > 0) NO INHERIT);
CREATE TABLE c (x int) INHERITS (p);
CREATE TABLE g () INHERITS (c);
CREATE TABLE p2 (a int CONSTRAINT ck CHECK (a > 0));
CREATE TABLE solo (a int CONSTRAINT ck CHECK (a > 0));
CREATE TYPE comp AS (a int);
CREATE TABLE typed OF comp;
ALTER TABLE typed ADD CONSTRAINT ck CHECK (a > 0);
CREATE TABLE pt (a int CONSTRAINT pck CHECK (a > 0)) PARTITION BY RANGE (a);
CREATE TABLE pt1 PARTITION OF pt FOR VALUES FROM (1) TO (10);
`
	tests := []dependencyCase{
		{name: "tree", sql: "ALTER TABLE p RENAME CONSTRAINT ck TO ck2; ALTER TABLE g RENAME CONSTRAINT ck2 TO ck3", pg12: "42P16", pg18: "42P16"},
		{name: "tree renames every descendant", sql: "ALTER TABLE p RENAME CONSTRAINT ck TO ck2; ALTER TABLE g ADD CONSTRAINT ck CHECK (x > 0)", pg12: "", pg18: ""},
		{name: "diamond", sql: "CREATE TABLE c2 () INHERITS (p); CREATE TABLE d () INHERITS (c, c2); ALTER TABLE p RENAME CONSTRAINT ck TO ck2", pg12: "", pg18: ""},
		{name: "another parent", sql: "CREATE TABLE m () INHERITS (p, p2); ALTER TABLE p2 RENAME CONSTRAINT ck TO ck2", pg12: "42P16", pg18: "42P16"},
		{name: "name taken in a descendant", sql: "ALTER TABLE g ADD CONSTRAINT ck2 CHECK (x > 0); ALTER TABLE p RENAME CONSTRAINT ck TO ck2", pg12: "42710", pg18: "42710"},
		{name: "inherited", sql: "ALTER TABLE c RENAME CONSTRAINT ck TO ck2", pg12: "42P16", pg18: "42P16"},
		{name: "only with children", sql: "ALTER TABLE ONLY p RENAME CONSTRAINT ck TO ck2", pg12: "42P16", pg18: "42P16"},
		{name: "only without children", sql: "ALTER TABLE ONLY solo RENAME CONSTRAINT ck TO ck2", pg12: "", pg18: ""},
		{name: "only, no inherit", sql: "ALTER TABLE ONLY p RENAME CONSTRAINT ni TO ni2", pg12: "", pg18: ""},
		{name: "partitioned", sql: "ALTER TABLE pt RENAME CONSTRAINT pck TO pck2; ALTER TABLE pt1 RENAME CONSTRAINT pck2 TO pck3", pg12: "42P16", pg18: "42P16"},
		{name: "partitioned only", sql: "ALTER TABLE ONLY pt RENAME CONSTRAINT pck TO pck2", pg12: "42P16", pg18: "42P16"},
		{name: "partition", sql: "ALTER TABLE pt1 RENAME CONSTRAINT pck TO pck2", pg12: "42P16", pg18: "42P16"},
		{name: "typed table", sql: "ALTER TABLE typed RENAME CONSTRAINT ck TO ck2", pg12: "42809", pg18: "42809"},
		{name: "typed table, missing constraint", sql: "ALTER TABLE typed RENAME CONSTRAINT nosuch TO ck2", pg12: "42809", pg18: "42809"},
	}
	runDependencyCases(t, base, tests)
}
