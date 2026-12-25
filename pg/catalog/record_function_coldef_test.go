package catalog

import "testing"

// TestRecordFunctionColumnList holds addRangeTableEntryForFunction's
// refusal (42601) of a FROM function returning record, SETOF record too,
// with no column definition list; OUT parameters or a list settle its
// columns. Every code here is what postgres:12.22 and postgres:18.7
// answered.
func TestRecordFunctionColumnList(t *testing.T) {
	const base = `CREATE FUNCTION fr() RETURNS record LANGUAGE sql AS 'SELECT 1, 2';
CREATE FUNCTION fs() RETURNS SETOF record LANGUAGE sql AS 'SELECT 1, 2';
CREATE FUNCTION fo(OUT a int, OUT b int) LANGUAGE sql AS 'SELECT 1, 2';
`
	tests := []dependencyCase{
		{name: "record", sql: "CREATE VIEW v AS SELECT * FROM fr()", pg12: "42601", pg18: "42601"},
		{name: "setof record", sql: "CREATE VIEW v AS SELECT * FROM fs()", pg12: "42601", pg18: "42601"},
		{name: "out parameters", sql: "CREATE VIEW v AS SELECT * FROM fo()", pg12: "", pg18: ""},
		{name: "column definition list", sql: "CREATE VIEW v AS SELECT * FROM fr() AS t(a int, b int)", pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)
}
