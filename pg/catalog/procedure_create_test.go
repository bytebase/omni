package catalog

import (
	"strings"
	"testing"
)

// TestProcedureCreateChecks holds CREATE FUNCTION, CREATE PROCEDURE and
// CREATE TYPE AS RANGE to PostgreSQL 12.22's and 18.7's answers (and the DDL
// corpus's func.create and range.create rows) on what ProcedureCreate
// checks: no more than 100 input arguments; a polymorphic result or output
// argument some input argument settles, and an internal one only with an
// internal input argument; and, replacing a routine, the same kind, return
// type and row type of output arguments, a built-in routine among them. A
// range's constructors, and from 14 its multirange's, are refused a name and
// argument types a routine in the range's schema has.
func TestProcedureCreateChecks(t *testing.T) {
	const setup = `CREATE SCHEMA s;
CREATE SCHEMA o;
CREATE FUNCTION s.g(a integer, OUT b integer, OUT c integer) LANGUAGE sql AS 'SELECT 1, 2';
CREATE FUNCTION s.g1(a integer, OUT b integer) LANGUAGE sql AS 'SELECT 1';
CREATE FUNCTION s.gu(a integer, OUT integer, OUT integer) LANGUAGE sql AS 'SELECT 1, 2';
CREATE FUNCTION s.gr(a integer) RETURNS record LANGUAGE sql AS 'SELECT 1, 2';
CREATE FUNCTION s.gt(a integer) RETURNS TABLE (b integer, c integer) LANGUAGE sql AS 'SELECT 1, 2';
CREATE FUNCTION s.gio(INOUT a integer, OUT b integer) LANGUAGE sql AS 'SELECT 1, 2';
CREATE PROCEDURE s.q(a integer, INOUT b integer) LANGUAGE sql AS 'SELECT 1';`
	const ok, skip = "ok", "skip"
	args := func(n int) string { return strings.TrimSuffix(strings.Repeat("integer, ", n), ", ") }
	tests := []struct {
		sql string
		// pg18 and pg12 are each release's SQLSTATE, ok, or skip where the
		// statement names what the release does not have.
		pg18, pg12 string
	}{
		{"CREATE FUNCTION s.f(" + args(100) + ") RETURNS integer LANGUAGE sql AS 'SELECT 1'", ok, ok},
		{"CREATE FUNCTION s.f(" + args(101) + ") RETURNS integer LANGUAGE sql AS 'SELECT 1'", CodeTooManyArguments, CodeTooManyArguments},
		{"CREATE FUNCTION s.f(" + args(100) + ", OUT o integer) LANGUAGE sql AS 'SELECT 1'", ok, ok},
		{"CREATE FUNCTION s.f(" + args(101) + ") RETURNS integer ROWS 5 LANGUAGE sql AS 'SELECT 1'", CodeInvalidParameterValue, CodeInvalidParameterValue},
		{"CREATE PROCEDURE s.p(" + args(101) + ") LANGUAGE sql AS 'SELECT 1'", CodeTooManyArguments, CodeTooManyArguments},
		{"CREATE FUNCTION s.f(a anyarray) RETURNS anyrange LANGUAGE internal AS 'int4in'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE FUNCTION s.f(a anyrange) RETURNS anyelement LANGUAGE internal AS 'int4in'", ok, ok},
		{"CREATE FUNCTION s.f(a anyelement) RETURNS anycompatible LANGUAGE internal AS 'int4in'", CodeInvalidFunctionDefinition, skip},
		{"CREATE FUNCTION s.f(a anycompatible) RETURNS anyelement LANGUAGE internal AS 'int4in'", CodeInvalidFunctionDefinition, skip},
		{"CREATE FUNCTION s.f(a integer) RETURNS anyelement LANGUAGE sql AS 'SELECT NULL'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE FUNCTION s.f(a integer, OUT b anyrange, INOUT c anyarray) LANGUAGE internal AS 'int4in'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE FUNCTION s.f(INOUT a anyelement, OUT b anyarray) LANGUAGE internal AS 'int4in'", ok, ok},
		{"CREATE FUNCTION s.f(a internal) RETURNS internal LANGUAGE internal AS 'int4in'", ok, ok},
		{"CREATE FUNCTION s.f(a integer) RETURNS internal LANGUAGE internal AS 'int4in'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE FUNCTION s.f(a integer, OUT b internal, OUT c integer) LANGUAGE internal AS 'int4in'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE FUNCTION s.f(a integer) RETURNS TABLE (x anyelement) LANGUAGE internal AS 'int4in'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE FUNCTION s.f(a integer) RETURNS SETOF internal LANGUAGE internal AS 'int4in'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE FUNCTION s.f(VARIADIC a anyarray) RETURNS anyelement LANGUAGE internal AS 'int4in'", ok, ok},
		{"CREATE PROCEDURE s.p(a integer, OUT b anyelement) LANGUAGE sql AS 'SELECT NULL'", CodeInvalidFunctionDefinition, skip},
		{"CREATE PROCEDURE s.p(INOUT a anyelement) LANGUAGE sql AS 'SELECT NULL::integer'", ok, ok},
		{"CREATE OR REPLACE FUNCTION s.g(a integer, OUT b integer, OUT c integer) LANGUAGE sql AS 'SELECT 3, 4'", ok, ok},
		{"CREATE OR REPLACE FUNCTION s.g(a integer, OUT b integer, OUT d integer) LANGUAGE sql AS 'SELECT 3, 4'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE OR REPLACE FUNCTION s.g(a integer, OUT b integer, OUT c text) LANGUAGE sql AS 'SELECT 1, ''x''::text'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE OR REPLACE FUNCTION s.g(a integer) RETURNS record LANGUAGE sql AS 'SELECT 1, 2'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE OR REPLACE FUNCTION s.gu(a integer, OUT column1 integer, OUT column2 integer) LANGUAGE sql AS 'SELECT 3, 4'", ok, ok},
		{"CREATE OR REPLACE FUNCTION s.gr(a integer, OUT b integer, OUT c integer) LANGUAGE sql AS 'SELECT 1, 2'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE OR REPLACE FUNCTION s.g1(a integer, OUT c integer) LANGUAGE sql AS 'SELECT 1'", ok, ok},
		{"CREATE OR REPLACE FUNCTION s.gt(a integer) RETURNS TABLE (b integer, c text) LANGUAGE sql AS 'SELECT 1, ''x'''", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE OR REPLACE FUNCTION s.gio(INOUT a integer, OUT c integer) LANGUAGE sql AS 'SELECT 1, 2'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE OR REPLACE PROCEDURE s.q(a integer, INOUT c integer) LANGUAGE sql AS 'SELECT 1'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE OR REPLACE PROCEDURE s.q(a integer, INOUT b integer, INOUT c integer) LANGUAGE sql AS 'SELECT 1, 2'", ok, ok},
		{"CREATE OR REPLACE FUNCTION pg_catalog.now() RETURNS timestamp with time zone LANGUAGE sql STABLE AS 'SELECT statement_timestamp()'", ok, ok},
		{"CREATE OR REPLACE FUNCTION pg_catalog.now() RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 2'", CodeInvalidFunctionDefinition, CodeInvalidFunctionDefinition},
		{"CREATE OR REPLACE PROCEDURE pg_catalog.now() LANGUAGE sql AS 'SELECT 2'", CodeWrongObjectType, CodeWrongObjectType},
		{`CREATE OR REPLACE FUNCTION pg_catalog.count("any") RETURNS bigint LANGUAGE internal AS 'int8inc'`, CodeWrongObjectType, CodeWrongObjectType},
		{"CREATE FUNCTION s.r(integer, integer) RETURNS integer LANGUAGE sql AS 'SELECT 1'; CREATE TYPE s.r AS RANGE (SUBTYPE = integer)", CodeDuplicateFunction, CodeDuplicateFunction},
		{"CREATE FUNCTION s.r(integer, integer, text) RETURNS integer LANGUAGE sql AS 'SELECT 1'; CREATE TYPE s.r AS RANGE (SUBTYPE = integer)", CodeDuplicateFunction, CodeDuplicateFunction},
		{"CREATE FUNCTION o.r(integer, integer) RETURNS integer LANGUAGE sql AS 'SELECT 1'; CREATE TYPE s.r AS RANGE (SUBTYPE = integer)", ok, ok},
		{"CREATE FUNCTION s.r(text, text) RETURNS integer LANGUAGE sql AS 'SELECT 1'; CREATE TYPE s.r AS RANGE (SUBTYPE = integer)", ok, ok},
		{"CREATE FUNCTION s.r_multirange() RETURNS integer LANGUAGE sql AS 'SELECT 1'; CREATE TYPE s.r AS RANGE (SUBTYPE = integer)", CodeDuplicateFunction, ok},
		{"CREATE FUNCTION s.mr() RETURNS integer LANGUAGE sql AS 'SELECT 1'; CREATE TYPE s.r AS RANGE (SUBTYPE = integer, MULTIRANGE_TYPE_NAME = o.mr)", CodeDuplicateFunction, skip},
		{"CREATE FUNCTION o.mr() RETURNS integer LANGUAGE sql AS 'SELECT 1'; CREATE TYPE s.r AS RANGE (SUBTYPE = integer, MULTIRANGE_TYPE_NAME = o.mr)", ok, skip},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			v    Version
			want string
		}{{PG12, tt.pg12}, {PG18, tt.pg18}} {
			if r.want == skip {
				continue
			}
			c := NewWithVersion(r.v)
			execSQL(t, c, setup)
			err := execSQLErr(c, tt.sql)
			got := sqlstate(err)
			switch {
			case err == nil:
				got = ok
			case got == "":
				got = err.Error()
			}
			if got != r.want {
				t.Errorf("%d %s: got %s, want %s", r.v, tt.sql, got, r.want)
			}
		}
	}
}
