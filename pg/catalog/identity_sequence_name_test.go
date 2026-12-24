package catalog

import "testing"

// TestIdentitySequenceNameDots holds the identity column's SEQUENCE NAME as
// parse analysis reads it (generateSerialExtraStmts): a name of more than
// three parts is refused (42601) after the options are read and before the
// column's type or NOT NULL is checked, and a three-part name's catalog is
// dropped. Every code here is what postgres:12.22 and postgres:18.7
// answered.
func TestIdentitySequenceNameDots(t *testing.T) {
	const base = "CREATE TABLE t (a int NOT NULL, b text, n int);\n"
	tests := []dependencyCase{
		{name: "create", sql: "CREATE TABLE t2 (a int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME v.w.x.y))", pg12: "42601", pg18: "42601"},
		{name: "create three parts", sql: "CREATE TABLE t2 (a int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME otherdb.public.s9))", pg12: "", pg18: ""},
		{name: "create text column", sql: "CREATE TABLE t2 (a text GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME v.w.x.y))", pg12: "42601", pg18: "42601"},
		{name: "create duplicate column", sql: "CREATE TABLE t2 (a int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME v.w.x.y), a int)", pg12: "42601", pg18: "42601"},
		{name: "create name twice", sql: "CREATE TABLE t2 (a int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME v.w.x.y SEQUENCE NAME s))", pg12: "42601", pg18: "42601"},
		{name: "add column", sql: "ALTER TABLE t ADD COLUMN c int GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME v.w.x.y)", pg12: "42601", pg18: "42601"},
		{name: "add identity", sql: "ALTER TABLE t ALTER COLUMN a ADD GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME v.w.x.y)", pg12: "42601", pg18: "42601"},
		{name: "add identity missing column", sql: "ALTER TABLE t ALTER COLUMN zz ADD GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME v.w.x.y)", pg12: "42703", pg18: "42703"},
		{name: "add identity text column", sql: "ALTER TABLE t ALTER COLUMN b ADD GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME v.w.x.y)", pg12: "42601", pg18: "42601"},
		{name: "add identity nullable column", sql: "ALTER TABLE t ALTER COLUMN n ADD GENERATED ALWAYS AS IDENTITY (SEQUENCE NAME v.w.x.y)", pg12: "42601", pg18: "42601"},
	}
	runDependencyCases(t, base, tests)
}
