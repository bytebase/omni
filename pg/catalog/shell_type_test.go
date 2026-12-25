package catalog

import "testing"

// TestShellTypeRefused holds the statements that look a type up as
// typenameType does, which refuses a shell (42704) before anything else
// reads the type, and a type modifier on a shell (42601). CREATE FUNCTION in
// C or internal makes a shell of a return type it does not find, in the
// namespace the name creates in; from 14 only for a name with no array
// bounds and no modifier. Every code here is what postgres:12.22 and
// postgres:18.7 answered.
func TestShellTypeRefused(t *testing.T) {
	const base = "CREATE SCHEMA ty; CREATE TYPE ty.ty_shell; CREATE TABLE t1 (a int, b text);\n"
	tests := []dependencyCase{
		{name: "column", sql: "CREATE TABLE t2 (a ty.ty_shell, b text)", pg12: "42704", pg18: "42704"},
		{name: "column before a duplicate", sql: "CREATE TABLE t2 (a int, a ty.ty_shell)", pg12: "42704", pg18: "42704"},
		{name: "column before a missing parent", sql: "CREATE TABLE t2 (c ty.ty_shell) INHERITS (nosuch)", pg12: "42704", pg18: "42704"},
		{name: "column after LIKE", sql: "CREATE TABLE t2 (LIKE t1, c ty.ty_shell)", pg12: "42704", pg18: "42704"},
		{name: "identity column", sql: "CREATE TABLE t2 (a ty.ty_shell GENERATED ALWAYS AS IDENTITY)", pg12: "42704", pg18: "42704"},
		{name: "foreign table column", setup: "CREATE FOREIGN DATA WRAPPER w; CREATE SERVER s FOREIGN DATA WRAPPER w;", sql: "CREATE FOREIGN TABLE ft (a ty.ty_shell) SERVER s", pg12: "42704", pg18: "42704"},
		{name: "shell array", sql: "CREATE TABLE t2 (a ty.ty_shell[])", pg12: "42704", pg18: "42704"},
		{name: "shell modifier", sql: "CREATE TABLE t2 (c ty.ty_shell(3))", pg12: "42601", pg18: "42601"},
		{name: "added column", sql: "ALTER TABLE t1 ADD COLUMN c ty.ty_shell", pg12: "42704", pg18: "42704"},
		// From 13 ADD COLUMN finds the column before it transforms it.
		{name: "added existing column", sql: "ALTER TABLE t1 ADD COLUMN a ty.ty_shell", pg12: "42704", pg18: "42701"},
		{name: "added existing column if not exists", sql: "ALTER TABLE t1 ADD COLUMN IF NOT EXISTS a ty.ty_shell", pg12: "42704", pg18: ""},
		{name: "typed table", sql: "CREATE TABLE t2 OF ty.ty_shell", pg12: "42704", pg18: "42704"},
		{name: "composite attribute", sql: "CREATE TYPE ty.c AS (a ty.ty_shell)", pg12: "42704", pg18: "42704"},
		{name: "domain", sql: "CREATE DOMAIN ty.d AS ty.ty_shell", pg12: "42704", pg18: "42704"},
		{name: "range subtype", sql: "CREATE TYPE ty.r AS RANGE (SUBTYPE = ty.ty_shell)", pg12: "42704", pg18: "42704"},
		{name: "enum add value", sql: "ALTER TYPE ty.ty_shell ADD VALUE 'c'", pg12: "42704", pg18: "42704"},
		{name: "enum rename value", sql: "ALTER TYPE ty.ty_shell RENAME VALUE 'a' TO 'b'", pg12: "42704", pg18: "42704"},
		{name: "return shell modifier", sql: "CREATE FUNCTION f(cstring) RETURNS ty.ty_shell(10) LANGUAGE internal AS 'int4in'", pg12: "42601", pg18: "42601"},
		{name: "return new type modifier", sql: "CREATE FUNCTION f(cstring) RETURNS ty.newt(10) LANGUAGE internal AS 'int4in'", pg12: "42601", pg18: "42704"},
		{name: "return new type array", sql: "CREATE FUNCTION f(cstring) RETURNS ty.newt[] LANGUAGE internal AS 'int4in'", pg12: "", pg18: "42704"},
		{name: "return modifier not allowed", sql: "CREATE FUNCTION f(cstring) RETURNS int4(10) LANGUAGE internal AS 'int4in'", pg12: "42601", pg18: "42601"},
		{name: "return type in missing schema", sql: "CREATE FUNCTION f(cstring) RETURNS nosuch.newt LANGUAGE internal AS 'int4in'", pg12: "3F000", pg18: "3F000"},
	}
	runDependencyCases(t, base, tests)
}

// TestReturnShellNamespace holds the namespace CREATE FUNCTION makes a
// shell of its return type in: the type name's, not the function's.
func TestReturnShellNamespace(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		execStatements(t, c, `CREATE SCHEMA ty;
CREATE FUNCTION public.f(cstring) RETURNS ty.newt LANGUAGE internal AS 'int4in';
SET search_path = ty, public;
CREATE FUNCTION public.g(cstring) RETURNS newu LANGUAGE internal AS 'int4in';`)
		ty := c.schemaByName["ty"]
		for _, name := range []string{"newt", "newu"} {
			if c.typeByName[typeKey{ns: ty.OID, name: name}] == nil {
				t.Errorf("PostgreSQL %d: no shell %s in schema ty", v, name)
			}
			if c.typeByName[typeKey{ns: c.schemaByName["public"].OID, name: name}] != nil {
				t.Errorf("PostgreSQL %d: shell %s made in schema public", v, name)
			}
		}
	}
}

// TestShellTypeRow holds a shell type's pg_type row as TypeShellMake writes
// it: a pseudo-type of category P, four bytes passed by value, aligned on
// int, plain storage. CREATE TYPE name and CREATE FUNCTION's return type
// make the same row; the DDL corpus's btype.shell and
// func.create.shell_return record it on every release from 12.
func TestShellTypeRow(t *testing.T) {
	for _, v := range []Version{PG12, PG18} {
		c := NewWithVersion(v)
		execStatements(t, c, `CREATE SCHEMA ty;
CREATE TYPE ty.sh;
CREATE FUNCTION f(cstring) RETURNS ty.newt LANGUAGE internal AS 'int4in';`)
		ns := c.schemaByName["ty"].OID
		for _, name := range []string{"sh", "newt"} {
			bt := c.typeByName[typeKey{ns: ns, name: name}]
			if bt == nil {
				t.Fatalf("PostgreSQL %d: no shell %s", v, name)
			}
			if bt.Type != 'p' || bt.Category != 'P' || bt.Len != 4 || !bt.ByVal || bt.Align != 'i' || bt.Storage != 'p' || bt.IsDefined {
				t.Errorf("PostgreSQL %d: shell %s is typtype %q, typcategory %q, typlen %d, typbyval %t, typalign %q, typstorage %q, typisdefined %t",
					v, name, bt.Type, bt.Category, bt.Len, bt.ByVal, bt.Align, bt.Storage, bt.IsDefined)
			}
		}
	}
}
