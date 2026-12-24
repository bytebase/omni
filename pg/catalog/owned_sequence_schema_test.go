package catalog

import "testing"

// TestOwnedSequenceSetSchema holds AlterTableNamespace's refusal (0A000) to
// move a sequence a column owns on its own, by OWNED BY, a serial or an
// identity, before the target schema is looked up or compared, through
// ALTER SEQUENCE or ALTER TABLE. A sequence owned by none moves. Every code
// here is what postgres:12.22 and postgres:18.7 answered.
func TestOwnedSequenceSetSchema(t *testing.T) {
	const base = "CREATE SCHEMA d; CREATE TABLE t (a int, s serial, i int GENERATED ALWAYS AS IDENTITY); CREATE SEQUENCE sq OWNED BY t.a; CREATE SEQUENCE free;\n"
	tests := []dependencyCase{
		{name: "owned by", sql: "ALTER SEQUENCE sq SET SCHEMA d", pg12: "0A000", pg18: "0A000"},
		{name: "serial", sql: "ALTER SEQUENCE t_s_seq SET SCHEMA d", pg12: "0A000", pg18: "0A000"},
		{name: "identity", sql: "ALTER SEQUENCE t_i_seq SET SCHEMA d", pg12: "0A000", pg18: "0A000"},
		{name: "missing schema", sql: "ALTER SEQUENCE sq SET SCHEMA nosch", pg12: "0A000", pg18: "0A000"},
		{name: "same schema", sql: "ALTER SEQUENCE sq SET SCHEMA public", pg12: "0A000", pg18: "0A000"},
		{name: "through alter table", sql: "ALTER TABLE sq SET SCHEMA d", pg12: "0A000", pg18: "0A000"},
		{name: "owned by none", sql: "ALTER SEQUENCE sq OWNED BY NONE; ALTER SEQUENCE sq SET SCHEMA d", pg12: "", pg18: ""},
		{name: "free", sql: "ALTER SEQUENCE free SET SCHEMA d", pg12: "", pg18: ""},
		{name: "table takes its sequences", sql: "ALTER TABLE t SET SCHEMA d", pg12: "", pg18: ""},
	}
	runDependencyCases(t, base, tests)
}
