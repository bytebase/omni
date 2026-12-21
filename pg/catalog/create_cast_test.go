package catalog

import "testing"

// TestCreateCastChecks holds CREATE CAST to PostgreSQL 12.22's and 18.7's
// answers (and the DDL corpus's ccast.create rows): a shell or pseudo-type
// is refused; a cast function takes the source type and, after it, an
// integer and a boolean, returns the target type, and is a plain function
// returning one row; a cast WITHOUT FUNCTION joins two types laid out alike,
// none a composite, array, enum or domain, nor from 17 a range; and a type is
// cast to itself only by a length coercion function. A binary cast applied
// only on assignment, as oid's to integer, does not make a type
// binary-coercible to another, for a cast function or an operator class.
func TestCreateCastChecks(t *testing.T) {
	const setup = `CREATE TYPE b4;
CREATE FUNCTION b4_in(cstring) RETURNS b4 LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION b4_out(b4) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';
CREATE TYPE b4 (INPUT = b4_in, OUTPUT = b4_out, LIKE = integer);
CREATE TYPE bv;
CREATE FUNCTION bv_in(cstring) RETURNS bv LANGUAGE internal IMMUTABLE STRICT AS 'textin';
CREATE FUNCTION bv_out(bv) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'textout';
CREATE TYPE bv (INPUT = bv_in, OUTPUT = bv_out, INTERNALLENGTH = VARIABLE);
CREATE DOMAIN dint AS integer;
CREATE TYPE mood AS ENUM ('a');
CREATE TYPE pair AS (x int, y int);
CREATE TYPE pair2 AS (x int, y int);
CREATE TYPE sh;
CREATE FUNCTION f_b4(b4) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 1';
CREATE FUNCTION f_int(integer) RETURNS b4 LANGUAGE sql IMMUTABLE AS 'SELECT NULL::b4';
CREATE FUNCTION f_len(b4, integer) RETURNS b4 LANGUAGE sql IMMUTABLE AS 'SELECT $1';
CREATE FUNCTION f_three(b4, integer, boolean) RETURNS b4 LANGUAGE sql IMMUTABLE AS 'SELECT $1';
CREATE FUNCTION f_self(b4) RETURNS b4 LANGUAGE sql IMMUTABLE AS 'SELECT $1';
CREATE FUNCTION f_text2(b4, text) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 1';
CREATE FUNCTION f_text3(b4, integer, text) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 1';
CREATE FUNCTION f_four(b4, integer, boolean, integer) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 1';
CREATE FUNCTION f_any(anyelement) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 1';
CREATE FUNCTION f_rd(b4) RETURNS dint LANGUAGE sql IMMUTABLE AS 'SELECT 1::dint';
CREATE FUNCTION f_set(b4) RETURNS SETOF integer LANGUAGE sql IMMUTABLE AS 'SELECT 1';
CREATE FUNCTION f_step(integer, b4) RETURNS integer LANGUAGE sql IMMUTABLE AS 'SELECT 1';
CREATE AGGREGATE agg_b4(b4) (SFUNC = f_step, STYPE = integer);
CREATE PROCEDURE p_b4(b4) LANGUAGE sql AS 'SELECT 1';
CREATE TABLE t (o oid, a int);`
	const ok = "ok"
	tests := []struct {
		sql string
		// pg18 and pg12 are each release's SQLSTATE, or ok.
		pg18, pg12 string
	}{
		{"CREATE CAST (b4 AS integer) WITHOUT FUNCTION", ok, ok},
		{"CREATE CAST (bv AS text) WITHOUT FUNCTION", ok, ok},
		{"CREATE CAST (b4 AS bigint) WITHOUT FUNCTION", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (mood AS integer) WITHOUT FUNCTION", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (dint AS b4) WITHOUT FUNCTION", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (pair AS pair2) WITHOUT FUNCTION", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (integer[] AS text) WITHOUT FUNCTION", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (bv AS int4range) WITHOUT FUNCTION", CodeInvalidObjectDefinition, ok},
		{"CREATE CAST (sh AS integer) WITH INOUT", CodeUndefinedObject, CodeUndefinedObject},
		{"CREATE CAST (anyelement AS integer) WITH INOUT", CodeWrongObjectType, CodeWrongObjectType},
		{"CREATE CAST (b4 AS b4) WITH INOUT", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (b4 AS text) WITH INOUT", ok, ok},
		{"CREATE CAST (dint AS b4) WITH FUNCTION f_int(integer)", ok, ok},
		{"CREATE CAST (b4 AS b4) WITH FUNCTION f_len(b4, integer)", ok, ok},
		{"CREATE CAST (b4 AS b4) WITH FUNCTION f_three(b4, integer, boolean)", ok, ok},
		{"CREATE CAST (b4 AS b4) WITH FUNCTION f_self(b4)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (dint AS boolean) WITH FUNCTION pg_catalog.bool(integer)", ok, ok},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION f_any(anyelement)", ok, ok},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION f_rd(b4)", ok, ok},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION f_b4", ok, ok},
		{"CREATE CAST (oid AS b4) WITH FUNCTION f_int(integer)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION f_int(integer)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION f_text2(b4, text)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION f_text3(b4, integer, text)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION f_four(b4, integer, boolean, integer)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION f_set(b4)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION agg_b4(b4)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION p_b4(b4)", CodeWrongObjectType, CodeWrongObjectType},
		{"CREATE CAST (b4 AS integer) WITH FUNCTION pg_catalog.now()", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CAST (b4 AS numeric) WITH FUNCTION f_b4(b4)", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE INDEX ON t (o int4_ops)", CodeDatatypeMismatch, CodeDatatypeMismatch},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			v    Version
			want string
		}{{PG12, tt.pg12}, {PG18, tt.pg18}} {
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
