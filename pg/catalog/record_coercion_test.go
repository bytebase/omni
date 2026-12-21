package catalog

import (
	"fmt"
	"strings"
	"testing"
)

const recordCoercionSetup = `
CREATE TYPE comp AS (a int, b text);
CREATE DOMAIN dcomp AS comp;
CREATE TYPE comp2 AS (a int, x int, b int);
ALTER TYPE comp2 DROP ATTRIBUTE x;
CREATE TABLE t (a int, b text);
CREATE TABLE tc (c comp);
CREATE DOMAIN dc AS comp;
CREATE FUNCTION f(comp) RETURNS int LANGUAGE sql AS 'SELECT 1';
CREATE FUNCTION opfn(comp, int) RETURNS int LANGUAGE sql AS 'SELECT 1';
CREATE OPERATOR ## (LEFTARG = comp, RIGHTARG = int, FUNCTION = opfn);
CREATE TYPE pair AS (c comp, n int);
CREATE FUNCTION f_rec() RETURNS record LANGUAGE sql AS 'SELECT 1, ''x''::text';
PREPARE p(comp) AS SELECT $1;
`

// TestRecordCoercion holds what PostgreSQL 12 and 18 answer when a record is
// coerced to a composite type: each field to its column's type in the
// caller's context, a field refused before the count of the fields is.
//
// pg: src/backend/parser/parse_coerce.c — coerce_record_to_complex
func TestRecordCoercion(t *testing.T) {
	tests := []struct{ name, sql, want string }{
		// A column's DEFAULT is coerced by assignment.
		{"default row", "CREATE TABLE d (c comp DEFAULT ROW(1, 'x'))", ""},
		{"default numeric field", "CREATE TABLE d (c comp DEFAULT ROW(1.5, 'x'))", ""},
		{"default boolean field", "CREATE TABLE d (c comp DEFAULT ROW(true, 'x'))", CodeCannotCoerce},
		{"default literal field", "CREATE TABLE d (c comp DEFAULT ROW('abc', 'x'))", CodeInvalidTextRepresentation},
		{"default too few", "CREATE TABLE d (c comp DEFAULT ROW(1))", CodeCannotCoerce},
		{"default too many", "CREATE TABLE d (c comp DEFAULT ROW(1, 'x', 2))", CodeCannotCoerce},
		{"default record function", "CREATE TABLE d (c comp DEFAULT f_rec())", CodeCannotCoerce},
		{"default domain too few", "CREATE TABLE d (c dcomp DEFAULT ROW(1))", CodeCannotCoerce},
		{"default domain row", "CREATE TABLE d (c dcomp DEFAULT ROW(1, 'x'))", ""},
		{"default dropped attribute", "CREATE TABLE d (c comp2 DEFAULT ROW(1, 2))", ""},
		{"default field before count", "CREATE TABLE d (c comp2 DEFAULT ROW(1, 'x', 2))", CodeInvalidTextRepresentation},
		{"add column", "ALTER TABLE t ADD COLUMN c comp DEFAULT ROW(true, 'x')", CodeCannotCoerce},
		{"set default", "ALTER TABLE tc ALTER COLUMN c SET DEFAULT ROW(1)", CodeCannotCoerce},
		{"domain set default", "ALTER DOMAIN dc SET DEFAULT ROW(true, 'x')", CodeCannotCoerce},
		{"domain set default numeric", "ALTER DOMAIN dc SET DEFAULT ROW(1.5, 'x')", ""},
		{"domain set default too many", "ALTER DOMAIN dc SET DEFAULT ROW(1, 'x', 2)", CodeCannotCoerce},
		{"domain set default type", "ALTER DOMAIN dc SET DEFAULT 1", CodeDatatypeMismatch},
		// So is a domain's DEFAULT, to the base type.
		{"create domain row", "CREATE DOMAIN dd AS comp DEFAULT ROW(1, 'x')", ""},
		{"create domain numeric field", "CREATE DOMAIN dd AS comp DEFAULT ROW(1.5, 'x')", ""},
		{"create domain boolean field", "CREATE DOMAIN dd AS comp DEFAULT ROW(true, 'x')", CodeCannotCoerce},
		{"create domain too few", "CREATE DOMAIN dd AS comp DEFAULT ROW(1)", CodeCannotCoerce},
		{"create domain record function", "CREATE DOMAIN dd AS comp DEFAULT f_rec()", CodeCannotCoerce},
		{"create domain type", "CREATE DOMAIN dd AS int DEFAULT true", CodeDatatypeMismatch},
		{"create domain literal", "CREATE DOMAIN dd AS int DEFAULT '1'", ""},
		{"create domain numeric", "CREATE DOMAIN dd AS int DEFAULT 1.5", ""},
		{"create domain over domain", "CREATE DOMAIN d0 AS int; CREATE DOMAIN dd AS d0 DEFAULT 1", ""},
		{"create domain text", "CREATE DOMAIN dd AS text DEFAULT 1", ""},
		{"create domain varchar", "CREATE DOMAIN dd AS varchar(3) DEFAULT 'abcdef'", ""},
		// And a parameter's DEFAULT, to the parameter's type.
		{"parameter row", "CREATE FUNCTION gd(c comp DEFAULT ROW(1, 'x')) RETURNS int LANGUAGE sql AS 'SELECT 1'", ""},
		{"parameter numeric field", "CREATE FUNCTION gd(c comp DEFAULT ROW(1.5, 'x')) RETURNS int LANGUAGE sql AS 'SELECT 1'", ""},
		{"parameter boolean field", "CREATE FUNCTION gd(c comp DEFAULT ROW(true, 'x')) RETURNS int LANGUAGE sql AS 'SELECT 1'", CodeCannotCoerce},
		{"parameter too many", "CREATE FUNCTION gd(c comp DEFAULT ROW(1, 'x', 2)) RETURNS int LANGUAGE sql AS 'SELECT 1'", CodeCannotCoerce},
		{"parameter record function", "CREATE FUNCTION gd(c comp DEFAULT f_rec()) RETURNS int LANGUAGE sql AS 'SELECT 1'", CodeCannotCoerce},
		{"parameter type", "CREATE FUNCTION gd(i int DEFAULT true) RETURNS int LANGUAGE sql AS 'SELECT 1'", CodeDatatypeMismatch},
		{"parameter anyelement", "CREATE FUNCTION gd(i anyelement DEFAULT 1) RETURNS int LANGUAGE sql AS 'SELECT 1'", ""},
		{"parameter anyelement literal", "CREATE FUNCTION gd(i anyelement DEFAULT 'x') RETURNS int LANGUAGE sql AS 'SELECT 1'", ""},
		{"parameter text", "CREATE FUNCTION gd(t text DEFAULT 1) RETURNS int LANGUAGE sql AS 'SELECT 1'", ""},
		{"parameter variadic", "CREATE FUNCTION gd(VARIADIC a int[] DEFAULT ARRAY[1]) RETURNS int LANGUAGE sql AS 'SELECT 1'", ""},
		{"parameter null", "CREATE FUNCTION gd(c comp DEFAULT NULL) RETURNS int LANGUAGE sql AS 'SELECT 1'", ""},
		{"record parameter composite", "CREATE FUNCTION gd(r record DEFAULT ROW(1, 'x')::comp) RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'", ""},
		{"record parameter domain over composite", "CREATE FUNCTION gd(r record DEFAULT ROW(1, 'x')::comp::dcomp) RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'", ""},
		{"record parameter table row", "CREATE FUNCTION gd(r record DEFAULT NULL::t) RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'", ""},
		{"record parameter row", "CREATE FUNCTION gd(r record DEFAULT ROW(1, 'x')) RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'", ""},
		{"record parameter integer", "CREATE FUNCTION gd(r record DEFAULT 1) RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'", CodeDatatypeMismatch},
		{"parameter other composite", "CREATE FUNCTION gd(c comp DEFAULT NULL::t) RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'", CodeDatatypeMismatch},
		{"parameter inout row", "CREATE FUNCTION gd(INOUT c comp DEFAULT ROW(1, 'x')) LANGUAGE sql AS 'SELECT ROW(1, ''x'')::comp'", ""},
		{"procedure parameter boolean field", "CREATE PROCEDURE pd(c comp DEFAULT ROW(true, 'x')) LANGUAGE sql AS 'SELECT 1'", CodeCannotCoerce},
		// USING is coerced by assignment.
		{"using row", "ALTER TABLE t ALTER COLUMN a TYPE comp USING ROW(a, b)", ""},
		{"using boolean field", "ALTER TABLE t ALTER COLUMN a TYPE comp USING ROW(a > 0, b)", CodeCannotCoerce},
		{"using too few", "ALTER TABLE t ALTER COLUMN a TYPE comp USING ROW(a)", CodeCannotCoerce},
		{"using record function", "ALTER TABLE t ALTER COLUMN a TYPE comp USING f_rec()", CodeCannotCoerce},
		// A function's argument is coerced implicitly.
		{"argument row", "CREATE VIEW v AS SELECT f(ROW(1, 'x'))", ""},
		{"argument too few", "CREATE VIEW v AS SELECT f(ROW(1))", CodeCannotCoerce},
		{"argument boolean field", "CREATE VIEW v AS SELECT f(ROW(true, 'x'))", CodeCannotCoerce},
		{"argument numeric field", "CREATE VIEW v AS SELECT f(ROW(1.5, 'x'))", CodeCannotCoerce},
		{"argument bigint field", "CREATE VIEW v AS SELECT f(ROW(1::int8, 'x'))", CodeCannotCoerce},
		{"argument whole row", "CREATE VIEW v AS SELECT f(s) FROM (SELECT 1 AS a, 'x'::text AS b) s", ""},
		{"argument whole row too few", "CREATE VIEW v AS SELECT f(s) FROM (SELECT 1 AS a) s", CodeCannotCoerce},
		// So is an operator's.
		{"operator row", "CREATE VIEW v AS SELECT ROW(1, 'x') ## 1", ""},
		{"operator numeric field", "CREATE VIEW v AS SELECT ROW(1.5, 'x') ## 1", CodeCannotCoerce},
		{"operator whole row", "CREATE VIEW v AS SELECT s ## 1 FROM (SELECT 1 AS a, 'x'::text AS b) s", ""},
		{"operator whole row too few", "CREATE VIEW v AS SELECT s ## 1 FROM (SELECT 1 AS a) s", CodeCannotCoerce},
		{"operator record function", "CREATE VIEW v AS SELECT f_rec() ## 1", CodeCannotCoerce},
		// A cast is explicit.
		{"cast boolean field", "CREATE VIEW v AS SELECT ROW(true, 'x')::comp", ""},
		{"cast too few", "CREATE VIEW v AS SELECT ROW(1)::comp", CodeCannotCoerce},
		// An INSERT or UPDATE assigns.
		{"insert boolean field", "CREATE FUNCTION g() RETURNS void LANGUAGE sql AS 'INSERT INTO tc VALUES (ROW(true, ''x''))'", CodeCannotCoerce},
		{"insert numeric field", "CREATE FUNCTION g() RETURNS void LANGUAGE sql AS 'INSERT INTO tc VALUES (ROW(1.5, ''x''))'", ""},
		{"update boolean field", "CREATE FUNCTION g() RETURNS void LANGUAGE sql AS 'UPDATE tc SET c = ROW(true, ''x'')'", CodeCannotCoerce},
		{"insert values rows", "CREATE FUNCTION g() RETURNS void LANGUAGE sql AS 'INSERT INTO tc VALUES (ROW(1, ''x'')), (ROW(true, ''y''))'", CodeCannotCoerce},
		{"update multiple row", "CREATE FUNCTION g() RETURNS void LANGUAGE sql AS 'UPDATE tc SET (c) = ROW(ROW(1, ''x''))'", ""},
		// A query's output column is read as a column, which has no fields.
		{"insert select row", "CREATE FUNCTION g() RETURNS void LANGUAGE sql AS 'INSERT INTO tc SELECT ROW(1, ''x'')'", CodeCannotCoerce},
		{"insert select whole row", "CREATE FUNCTION g() RETURNS void LANGUAGE sql AS 'INSERT INTO tc SELECT s FROM (SELECT 1 AS a, ''x''::text AS b) s'", CodeCannotCoerce},
		{"insert select cast", "CREATE FUNCTION g() RETURNS void LANGUAGE sql AS 'INSERT INTO tc SELECT ROW(1, ''x'')::comp'", ""},
		{"update multiple subquery", "CREATE FUNCTION g() RETURNS void LANGUAGE sql AS 'UPDATE tc SET (c) = (SELECT ROW(1, ''x''))'", CodeCannotCoerce},
		// EXECUTE's parameters are coerced by assignment.
		{"execute boolean field", "CREATE TABLE e AS EXECUTE p(ROW(true, 'x'))", CodeCannotCoerce},
		{"execute numeric field", "CREATE TABLE e AS EXECUTE p(ROW(1.5, 'x'))", ""},
		{"execute too few", "CREATE TABLE e AS EXECUTE p(ROW(1))", CodeCannotCoerce},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tt := range tests {
			runRecordCase(t, v, tt.name, tt.sql, tt.want)
		}
	}
}

// TestRecordFunctionResult holds what a SQL function's result does with a
// record: from 13 it is coerced to a composite type by assignment, in place
// unless the query is a set operation; before, it is never a composite type.
//
// pg: src/backend/executor/functions.c — check_sql_fn_retval
func TestRecordFunctionResult(t *testing.T) {
	tests := []struct{ name, sql, pg12, pg18 string }{
		{"row", "CREATE FUNCTION r() RETURNS comp LANGUAGE sql AS 'SELECT ROW(1, ''x'')'", CodeInvalidFunctionDefinition, ""},
		{"record function", "CREATE FUNCTION r() RETURNS comp LANGUAGE sql AS 'SELECT f_rec()'", CodeInvalidFunctionDefinition, CodeCannotCoerce},
		{"union", "CREATE FUNCTION r() RETURNS comp LANGUAGE sql AS 'SELECT ROW(1, ''x'') UNION ALL SELECT ROW(2, ''y'')'", CodeInvalidFunctionDefinition, CodeCannotCoerce},
		{"column boolean field", "CREATE FUNCTION r() RETURNS pair LANGUAGE sql AS 'SELECT ROW(true), 1'", CodeInvalidFunctionDefinition, CodeCannotCoerce},
		{"column row", "CREATE FUNCTION r() RETURNS pair LANGUAGE sql AS 'SELECT ROW(1, ''x''), 1'", CodeInvalidFunctionDefinition, ""},
		{"column numeric field", "CREATE FUNCTION r() RETURNS pair LANGUAGE sql AS 'SELECT ROW(1.5, ''x''), 1'", CodeInvalidFunctionDefinition, ""},
		{"column record function", "CREATE FUNCTION r() RETURNS pair LANGUAGE sql AS 'SELECT f_rec(), 1'", CodeInvalidFunctionDefinition, CodeCannotCoerce},
		{"out too few", "CREATE FUNCTION r(OUT c comp, OUT n int) LANGUAGE sql AS 'SELECT ROW(1), 1'", CodeInvalidFunctionDefinition, CodeCannotCoerce},
		{"out row", "CREATE FUNCTION r(OUT c comp, OUT n int) LANGUAGE sql AS 'SELECT ROW(1, ''x''), 1'", CodeInvalidFunctionDefinition, ""},
		{"table boolean field", "CREATE FUNCTION r() RETURNS TABLE (c comp, n int) LANGUAGE sql AS 'SELECT ROW(true, ''x''), 1'", CodeInvalidFunctionDefinition, CodeCannotCoerce},
		{"domain row", "CREATE FUNCTION r() RETURNS dcomp LANGUAGE sql AS 'SELECT ROW(1, ''x'')'", CodeInvalidFunctionDefinition, ""},
		{"domain boolean field", "CREATE FUNCTION r() RETURNS dcomp LANGUAGE sql AS 'SELECT ROW(true, ''x'')'", CodeInvalidFunctionDefinition, CodeCannotCoerce},
		{"ordered", "CREATE FUNCTION r() RETURNS comp LANGUAGE sql AS 'SELECT ROW(1, ''x'') ORDER BY 1'", CodeInvalidFunctionDefinition, CodeCannotCoerce},
		{"returning", "CREATE FUNCTION r() RETURNS comp LANGUAGE sql AS 'INSERT INTO t VALUES (1, ''x'') RETURNING ROW(a, b)'", CodeInvalidFunctionDefinition, ""},
	}
	for _, tt := range tests {
		runRecordCase(t, PG12, tt.name, tt.sql, tt.pg12)
		runRecordCase(t, PG18, tt.name, tt.sql, tt.pg18)
	}
}

func runRecordCase(t *testing.T, v Version, name, sql, want string) {
	t.Helper()
	t.Run(fmt.Sprintf("%d/%s", v, name), func(t *testing.T) {
		c := NewWithVersion(v)
		execSQL(t, c, recordCoercionSetup)
		err := execSQLErr(c, sql)
		if want == "" {
			if err != nil {
				t.Fatal(err)
			}
			return
		}
		assertCode(t, err, want)
	})
}

// TestRecordCoercionDetail holds the detail PostgreSQL gives for each
// refusal.
func TestRecordCoercionDetail(t *testing.T) {
	tests := []struct{ sql, want string }{
		{"CREATE TABLE d (c comp DEFAULT ROW(1))", "cannot cast type record to comp\nDetail: Input has too few columns."},
		{"CREATE TABLE d (c comp DEFAULT ROW(1, 'x', 2))", "cannot cast type record to comp\nDetail: Input has too many columns."},
		{"CREATE TABLE d (c comp DEFAULT ROW(true, 'x'))", "cannot cast type record to comp\nDetail: Cannot cast type boolean to integer in column 1."},
		{"CREATE TABLE d (c comp DEFAULT f_rec())", "cannot cast type record to comp"},
		{"CREATE FUNCTION g() RETURNS void LANGUAGE sql AS 'INSERT INTO tc SELECT s FROM (SELECT 1 AS a, ''x''::text AS b) s'", "cannot cast type record to comp (SQLSTATE"},
	}
	for _, tt := range tests {
		c := NewWithVersion(PG18)
		execSQL(t, c, recordCoercionSetup)
		err := execSQLErr(c, tt.sql)
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("%s: got %v, want %q", tt.sql, err, tt.want)
		}
	}
}

// TestCompositeCoercesToRecord holds can_coerce_type's rules for record: a
// composite type, or a domain over one, coerces to record, and an array of
// composites to record[], in any context.
//
// pg: src/backend/parser/parse_coerce.c — can_coerce_type
func TestCompositeCoercesToRecord(t *testing.T) {
	c := NewWithVersion(PG18)
	execSQL(t, c, recordCoercionSetup)
	typ := func(name string) uint32 {
		t.Helper()
		oid, _, err := c.ResolveType(TypeName{Name: name, TypeMod: -1})
		if err != nil {
			t.Fatal(err)
		}
		return oid
	}
	comp, dcomp := typ("comp"), typ("dcomp")
	compArray := c.typeByOID[comp].Array
	tests := []struct {
		name           string
		source, target uint32
		want           bool
	}{
		{"composite to record", comp, RECORDOID, true},
		{"domain over composite to record", dcomp, RECORDOID, true},
		{"composite array to record array", compArray, RECORDARRAYOID, true},
		{"integer to record", INT4OID, RECORDOID, false},
		{"integer array to record array", INT4ARRAYOID, RECORDARRAYOID, false},
		{"composite to record array", comp, RECORDARRAYOID, false},
	}
	for _, tt := range tests {
		for _, context := range []byte{'i', 'a', 'e'} {
			if got := c.CanCoerce(tt.source, tt.target, context); got != tt.want {
				t.Errorf("%s in context %c: got %v, want %v", tt.name, context, got, tt.want)
			}
		}
	}
}
