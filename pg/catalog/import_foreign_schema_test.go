package catalog

import "testing"

// TestImportForeignSchemaChecks holds IMPORT FOREIGN SCHEMA to what
// ImportForeignSchema checks before it asks the server: the server (42704),
// then the schema to import into (3F000), then a wrapper with a handler
// (55000) whose routine imports (HV00P), which file_fdw's does not. Every
// code here is what postgres:12.22 and postgres:18.7 answered.
func TestImportForeignSchemaChecks(t *testing.T) {
	const base = `CREATE EXTENSION file_fdw; CREATE SERVER sf FOREIGN DATA WRAPPER file_fdw;
CREATE FOREIGN DATA WRAPPER w0; CREATE SERVER s0 FOREIGN DATA WRAPPER w0; CREATE SCHEMA dst;
`
	tests := []dependencyCase{
		{name: "missing server and schema", sql: "IMPORT FOREIGN SCHEMA r FROM SERVER nosuch INTO nosch", pg12: "42704", pg18: "42704"},
		{name: "no handler, missing schema", sql: "IMPORT FOREIGN SCHEMA r FROM SERVER s0 INTO nosch", pg12: "3F000", pg18: "3F000"},
		{name: "no handler", sql: "IMPORT FOREIGN SCHEMA r FROM SERVER s0 INTO dst", pg12: "55000", pg18: "55000"},
		{name: "file_fdw", sql: "IMPORT FOREIGN SCHEMA r FROM SERVER sf INTO dst", pg12: "HV00P", pg18: "HV00P"},
		{name: "file_fdw, limit to", sql: "IMPORT FOREIGN SCHEMA r LIMIT TO (x) FROM SERVER sf INTO dst", pg12: "HV00P", pg18: "HV00P"},
		{name: "file_fdw, missing schema", sql: "IMPORT FOREIGN SCHEMA r FROM SERVER sf INTO nosch", pg12: "3F000", pg18: "3F000"},
	}
	runDependencyCases(t, base, tests)
}
