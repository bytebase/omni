package catalog

import "testing"

// TestInheritCollationStorageConflict holds MergeAttributes to the
// collation and storage it merges a column with: every parent's must equal
// the first's ("inherited column ... conflict"), and a declared column's
// collation, its COLLATE or its type's, and the storage LIKE ... INCLUDING
// STORAGE gives it, must equal the parents' ("column ... conflict"). The
// collation conflict is 42P21, the storage one 42804. A declared column
// that gives no storage takes the parents'. Every code here is what
// postgres:12.22 and postgres:18.7 answered.
func TestInheritCollationStorageConflict(t *testing.T) {
	const base = `CREATE TABLE pd (a int, b text); CREATE TABLE pc (a int, b text COLLATE "C"); CREATE TABLE pp (a int, b text COLLATE "POSIX");
CREATE TABLE pe (a int, b text); ALTER TABLE pe ALTER COLUMN b SET STORAGE EXTERNAL;
`
	tests := []dependencyCase{
		{name: "declared default, parent C", sql: "CREATE TABLE c (b text) INHERITS (pc)", pg12: "42P21", pg18: "42P21"},
		{name: "declared C, parent default", sql: "CREATE TABLE c (b text COLLATE \"C\") INHERITS (pd)", pg12: "42P21", pg18: "42P21"},
		{name: "declared C, parent POSIX", sql: "CREATE TABLE c (b text COLLATE \"C\") INHERITS (pp)", pg12: "42P21", pg18: "42P21"},
		{name: "declared C, parent C", sql: "CREATE TABLE c (b text COLLATE \"C\") INHERITS (pc)", pg12: "", pg18: ""},
		{name: "declared default by name", sql: "CREATE TABLE c (b text COLLATE \"default\") INHERITS (pd)", pg12: "", pg18: ""},
		{name: "two parents' collations", sql: "CREATE TABLE c () INHERITS (pd, pc)", pg12: "42P21", pg18: "42P21"},
		{name: "like's collation", sql: "CREATE TABLE c (LIKE pc) INHERITS (pd)", pg12: "42P21", pg18: "42P21"},
		{name: "type conflict", sql: "CREATE TABLE c (b varchar COLLATE \"C\") INHERITS (pd)", pg12: "42804", pg18: "42804"},
		{name: "two parents' storage", sql: "CREATE TABLE c () INHERITS (pd, pe)", pg12: "42804", pg18: "42804"},
		{name: "like's storage", sql: "CREATE TABLE c (LIKE pd INCLUDING STORAGE) INHERITS (pe)", pg12: "42804", pg18: "42804"},
		{name: "like's storage, the same", sql: "CREATE TABLE c (LIKE pe INCLUDING STORAGE) INHERITS (pe)", pg12: "", pg18: ""},
		{name: "like without storage", sql: "CREATE TABLE c (LIKE pd) INHERITS (pe)", pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)

	// A declared column that gives no storage, and an inherited one, take
	// the parent's: attstorage 'e' on postgres:12.22 and postgres:18.7. The
	// merged column is the inherited definition, so from 16 a STORAGE the
	// declared column writes is dropped: 'e' on postgres:18.7 too.
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		execStatements(t, c, base+"CREATE TABLE c1 (b text) INHERITS (pe); CREATE TABLE c2 () INHERITS (pe); CREATE TABLE c3 (LIKE pd) INHERITS (pe);")
		for _, name := range []string{"c1", "c2", "c3"} {
			rel := c.GetRelation("public", name)
			if rel == nil {
				t.Fatalf("PostgreSQL %d: no table %s", v, name)
			}
			if col := rel.Columns[rel.colByName["b"]]; col.Storage != 'e' {
				t.Errorf("PostgreSQL %d: %s.b storage %q, want 'e'", v, name, col.Storage)
			}
		}
	}
	c := NewWithVersion(PG18)
	execStatements(t, c, base+"CREATE TABLE c4 (b text STORAGE MAIN) INHERITS (pe);")
	if rel := c.GetRelation("public", "c4"); rel.Columns[rel.colByName["b"]].Storage != 'e' {
		t.Errorf("PostgreSQL 18: c4.b storage %q, want 'e'", rel.Columns[rel.colByName["b"]].Storage)
	}
}
