package catalog

import "testing"

// TestWholeRowCopyRefused holds the refusal (0A000) to copy onto a new
// table a CHECK constraint or an index that reads the whole row of its own
// table, which does not map onto the new row type: a parent's inheritable
// CHECK through INHERITS or PARTITION OF, and LIKE ... INCLUDING CONSTRAINTS
// or INCLUDING INDEXES. A second primary key LIKE copies is refused too
// (42P16). Every code here is what postgres:12.22 and postgres:18.7
// answered.
func TestWholeRowCopyRefused(t *testing.T) {
	const base = `CREATE TABLE w (a int, b text, CONSTRAINT ck_whole CHECK (w IS NOT NULL));
CREATE TABLE wn (a int, b text, CONSTRAINT ck_ni CHECK (wn IS NOT NULL) NO INHERIT);
CREATE TABLE wi (a int, b text); CREATE INDEX wi_x ON wi ((wi IS NOT NULL));
CREATE TABLE wp (a int, b text); CREATE INDEX wp_x ON wp (a) WHERE wp IS NOT NULL;
CREATE TABLE pk1 (a int PRIMARY KEY, b text); CREATE TABLE pk2 (c int PRIMARY KEY);
`
	tests := []dependencyCase{
		{name: "inherits", sql: "CREATE TABLE c () INHERITS (w)", pg12: "0A000", pg18: "0A000"},
		{name: "inherits, no inherit", sql: "CREATE TABLE c () INHERITS (wn)", pg12: "", pg18: ""},
		{name: "partition of", sql: "CREATE TABLE p (a int, CONSTRAINT ckp CHECK (p IS NOT NULL)) PARTITION BY RANGE (a); CREATE TABLE p1 PARTITION OF p FOR VALUES FROM (1) TO (2)", pg12: "0A000", pg18: "0A000"},
		{name: "like, constraints", sql: "CREATE TABLE c (LIKE w INCLUDING CONSTRAINTS)", pg12: "0A000", pg18: "0A000"},
		{name: "like, all", sql: "CREATE TABLE c (LIKE w INCLUDING ALL)", pg12: "0A000", pg18: "0A000"},
		{name: "like, no constraints", sql: "CREATE TABLE c (LIKE w)", pg12: "", pg18: ""},
		{name: "like, index expression", sql: "CREATE TABLE c (LIKE wi INCLUDING INDEXES)", pg12: "0A000", pg18: "0A000"},
		{name: "like, index predicate", sql: "CREATE TABLE c (LIKE wp INCLUDING INDEXES)", pg12: "0A000", pg18: "0A000"},
		{name: "like, no indexes", sql: "CREATE TABLE c (LIKE wi)", pg12: "", pg18: ""},
		{name: "like, primary key beside the table's", sql: "CREATE TABLE c (d int PRIMARY KEY, LIKE pk1 INCLUDING INDEXES)", pg12: "42P16", pg18: "42P16"},
		{name: "like, primary key before the table's", sql: "CREATE TABLE c (LIKE pk1 INCLUDING INDEXES, d int PRIMARY KEY)", pg12: "42P16", pg18: "42P16"},
		{name: "like, two primary keys", sql: "CREATE TABLE c (LIKE pk1 INCLUDING INDEXES, LIKE pk2 INCLUDING INDEXES)", pg12: "42P16", pg18: "42P16"},
		{name: "like, one primary key", sql: "CREATE TABLE c (LIKE pk1 INCLUDING INDEXES, d int)", pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)
}
