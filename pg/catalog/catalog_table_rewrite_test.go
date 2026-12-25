package catalog

import "testing"

// TestCatalogTableRewrite holds ATRewriteTables' refusal (0A000) to rewrite
// the heap of a table whose user_catalog_table parameter is on, as the
// statement leaves it: ADD COLUMN of a serial, an identity, a stored
// generated column or a volatile default, ALTER COLUMN TYPE through a cast
// or a USING other than the column, and a change of persistence. A constant
// or stable default, a relabeling and a no-op SET LOGGED rewrite nothing.
// Every code here is what postgres:12.22 and postgres:18.7 answered.
func TestCatalogTableRewrite(t *testing.T) {
	const base = "CREATE TABLE t (a int, b text) WITH (user_catalog_table = true); CREATE TABLE f (a int, b text) WITH (user_catalog_table = false);\n"
	tests := []dependencyCase{
		{name: "constant default", sql: "ALTER TABLE t ADD COLUMN c int DEFAULT 1", pg12: "", pg18: ""},
		{name: "no default", sql: "ALTER TABLE t ADD COLUMN c int", pg12: "", pg18: ""},
		{name: "stable default", sql: "ALTER TABLE t ADD COLUMN c timestamptz DEFAULT now()", pg12: "", pg18: ""},
		{name: "serial", sql: "ALTER TABLE t ADD COLUMN c serial", pg12: "0A000", pg18: "0A000"},
		{name: "identity", sql: "ALTER TABLE t ADD COLUMN c int GENERATED ALWAYS AS IDENTITY", pg12: "0A000", pg18: "0A000"},
		{name: "stored generated", sql: "ALTER TABLE t ADD COLUMN c int GENERATED ALWAYS AS (a * 2) STORED", pg12: "0A000", pg18: "0A000"},
		{name: "volatile default", sql: "ALTER TABLE t ADD COLUMN c timestamptz DEFAULT clock_timestamp()", pg12: "0A000", pg18: "0A000"},
		{name: "relabeling", sql: "ALTER TABLE t ALTER COLUMN b TYPE varchar", pg12: "", pg18: ""},
		{name: "cast", sql: "ALTER TABLE t ALTER COLUMN a TYPE bigint", pg12: "0A000", pg18: "0A000"},
		{name: "using", sql: "ALTER TABLE t ALTER COLUMN a TYPE bigint USING a + 1", pg12: "0A000", pg18: "0A000"},
		{name: "set logged, already", sql: "ALTER TABLE t SET LOGGED", pg12: "", pg18: ""},
		{name: "set unlogged", sql: "ALTER TABLE t SET UNLOGGED", pg12: "0A000", pg18: "0A000"},
		{name: "set in the statement", sql: "ALTER TABLE f SET (user_catalog_table = true), ADD COLUMN c timestamptz DEFAULT clock_timestamp()", pg12: "0A000", pg18: "0A000"},
		{name: "reset in the statement", sql: "ALTER TABLE t RESET (user_catalog_table), ALTER COLUMN a TYPE bigint", pg12: "", pg18: ""},
		{name: "off", sql: "ALTER TABLE f ALTER COLUMN a TYPE bigint", pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)

	// The refused statement leaves the table as it was.
	c := NewWithVersion(PG18)
	execStatements(t, c, "CREATE TABLE f (a int, b text);")
	if err := firstExecError(c, "ALTER TABLE f SET (user_catalog_table = true), ADD COLUMN c timestamptz DEFAULT clock_timestamp()"); err == nil {
		t.Fatal("ALTER TABLE was taken")
	}
	if rel := c.GetRelation("public", "f"); len(rel.Columns) != 2 || relationUsedAsCatalogTable(rel) {
		t.Errorf("refused ALTER TABLE left %d columns, catalog table %v", len(rel.Columns), relationUsedAsCatalogTable(rel))
	}
}
