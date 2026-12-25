package catalog

import "testing"

// TestExclusionUserOperatorFamily holds ComputeIndexAttrs's refusal (42809)
// of an exclusion operator a statement made that is not a member of the
// family of a built-in operator class: one only ALTER OPERATOR FAMILY ...
// ADD, or a class made in the family, makes it a member of. Every code
// here is what postgres:12.22 and postgres:18.7 answered.
func TestExclusionUserOperatorFamily(t *testing.T) {
	const base = `CREATE FUNCTION f_eq(regclass, regclass) RETURNS boolean LANGUAGE sql IMMUTABLE AS 'SELECT $1::oid = $2::oid'; CREATE OPERATOR public.= (LEFTARG = regclass, RIGHTARG = regclass, FUNCTION = f_eq, COMMUTATOR = OPERATOR(public.=));
`
	tests := []dependencyCase{
		{name: "default class", sql: `CREATE TABLE t2 (a regclass, EXCLUDE USING btree (a WITH =))`, pg12: "42809", pg18: "42809"},
		{name: "added to the family", setup: `ALTER OPERATOR FAMILY oid_ops USING btree ADD OPERATOR 3 public.=(regclass, regclass);`, sql: `CREATE TABLE t2 (a regclass, EXCLUDE USING btree (a WITH =))`, pg12: "", pg18: ""},
		{name: "added to the qualified family", setup: `ALTER OPERATOR FAMILY pg_catalog.oid_ops USING btree ADD OPERATOR 3 public.=(regclass, regclass);`, sql: `CREATE TABLE t2 (a regclass, EXCLUDE USING btree (a WITH =))`, pg12: "", pg18: ""},
		{name: "added and dropped", setup: `ALTER OPERATOR FAMILY oid_ops USING btree ADD OPERATOR 3 public.=(regclass, regclass); ALTER OPERATOR FAMILY oid_ops USING btree DROP OPERATOR 3 (regclass, regclass);`, sql: `CREATE TABLE t2 (a regclass, EXCLUDE USING btree (a WITH =))`, pg12: "42809", pg18: "42809"},
		{name: "added to another family", setup: `ALTER OPERATOR FAMILY integer_ops USING btree ADD OPERATOR 3 public.=(regclass, regclass);`, sql: `CREATE TABLE t2 (a regclass, EXCLUDE USING btree (a WITH =))`, pg12: "42809", pg18: "42809"},
		{name: "column type change rebuilds", setup: `CREATE TABLE t2 (a int, EXCLUDE USING btree (a WITH =));`, sql: `ALTER TABLE t2 ALTER COLUMN a TYPE regclass`, pg12: "42809", pg18: "42809"},
		{name: "named class", sql: `CREATE TABLE t2 (a regclass, EXCLUDE USING btree (a oid_ops WITH =))`, pg12: "42809", pg18: "42809"},
		{name: "hash", sql: `CREATE TABLE t2 (a regclass, EXCLUDE USING hash (a WITH =))`, pg12: "42809", pg18: "42809"},
		{name: "built-in operator", sql: `CREATE TABLE t2 (a regclass, EXCLUDE USING btree (a WITH OPERATOR(pg_catalog.=)))`, pg12: "", pg18: ""},
		{name: "class made in the family", setup: `CREATE FUNCTION f_cmp(regclass, regclass) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT btoidcmp($1, $2)'; CREATE OPERATOR CLASS my_ops FOR TYPE regclass USING btree FAMILY oid_ops AS OPERATOR 3 public.=(regclass, regclass), FUNCTION 1 f_cmp(regclass, regclass);`, sql: `CREATE TABLE t2 (a regclass, EXCLUDE USING btree (a WITH =))`, pg12: "", pg18: ""},
		{name: "alter table add", setup: `CREATE TABLE t2 (a regclass);`, sql: `ALTER TABLE t2 ADD EXCLUDE USING btree (a WITH =)`, pg12: "42809", pg18: "42809"},
	}
	runDependencyCases(t, base, tests)
}
