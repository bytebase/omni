package catalog

import "testing"

// TestTransformChecks holds what the catalog checks of a transform to
// PostgreSQL 12.22's and 18.7's answers (and the DDL corpus's ctrf.create
// rows). CREATE TRANSFORM looks up the type, no shell, pseudo-type or
// domain, then the language, then the FROM SQL function and the TO SQL one,
// whatever order they are written in: each a normal function of one
// argument of type internal that is not volatile and returns no set, the
// FROM SQL one returning internal and the TO SQL one the type itself. COMMENT
// and DROP TRANSFORM look up the type, a shell too, unless IF EXISTS; CREATE
// FUNCTION looks up each type of TRANSFORM FOR TYPE, no shell, and refuses a
// second TRANSFORM clause. The catalog keeps no transform, so whether one
// exists is not checked.
func TestTransformChecks(t *testing.T) {
	const setup = `CREATE TYPE b4;
CREATE FUNCTION b4_in(cstring) RETURNS b4 LANGUAGE internal IMMUTABLE STRICT AS 'int4in';
CREATE FUNCTION b4_out(b4) RETURNS cstring LANGUAGE internal IMMUTABLE STRICT AS 'int4out';
CREATE TYPE b4 (INPUT = b4_in, OUTPUT = b4_out, LIKE = integer);
CREATE TYPE sh;
CREATE DOMAIN dint AS integer;
CREATE TYPE mood AS ENUM ('a');
CREATE TYPE pair AS (x int, y int);
CREATE FUNCTION f_from(internal) RETURNS internal LANGUAGE internal IMMUTABLE STRICT AS 'prsd_lextype';
CREATE FUNCTION f_to(internal) RETURNS b4 LANGUAGE internal IMMUTABLE STRICT AS 'int4recv';
CREATE FUNCTION f_to_int(internal) RETURNS integer LANGUAGE internal IMMUTABLE STRICT AS 'int4recv';
CREATE FUNCTION f_default_vol(internal) RETURNS internal LANGUAGE internal STRICT AS 'prsd_lextype';
CREATE FUNCTION f_stable(internal) RETURNS internal LANGUAGE internal STABLE STRICT AS 'prsd_lextype';
CREATE FUNCTION f_set(internal) RETURNS SETOF b4 LANGUAGE internal IMMUTABLE STRICT AS 'int4recv';
CREATE FUNCTION f_two(internal, internal) RETURNS internal LANGUAGE internal IMMUTABLE STRICT AS 'prsd_lextype';
CREATE FUNCTION f_int(integer) RETURNS b4 LANGUAGE internal IMMUTABLE STRICT AS 'int4recv';
CREATE FUNCTION f_dom(internal) RETURNS dint LANGUAGE internal IMMUTABLE STRICT AS 'int4recv';
CREATE PROCEDURE p_trf(internal) LANGUAGE internal AS 'prsd_lextype';`
	const ok = "ok"
	tests := []struct {
		sql string
		// want is the SQLSTATE of 12.22 and 18.7, which agree, or ok.
		want string
	}{
		{"CREATE TRANSFORM FOR b4 LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal), TO SQL WITH FUNCTION f_to(internal))", ok},
		{"CREATE OR REPLACE TRANSFORM FOR b4 LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal))", ok},
		{"CREATE TRANSFORM FOR b4 LANGUAGE sql (FROM SQL WITH FUNCTION f_stable(internal))", ok},
		{"CREATE TRANSFORM FOR b4 LANGUAGE sql (FROM SQL WITH FUNCTION f_default_vol(internal))", CodeInvalidObjectDefinition},
		{"CREATE TRANSFORM FOR integer LANGUAGE sql (TO SQL WITH FUNCTION f_to(internal))", CodeInvalidObjectDefinition},
		{"CREATE TRANSFORM FOR integer LANGUAGE sql (TO SQL WITH FUNCTION f_to_int(internal))", ok},
		{"CREATE TRANSFORM FOR int4 LANGUAGE plpgsql (TO SQL WITH FUNCTION f_to_int(internal))", ok},
		{"CREATE TRANSFORM FOR dint LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal))", CodeWrongObjectType},
		{"CREATE TRANSFORM FOR anyelement LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal))", CodeWrongObjectType},
		{"CREATE TRANSFORM FOR sh LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal))", CodeUndefinedObject},
		{"CREATE TRANSFORM FOR mood LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal))", ok},
		{"CREATE TRANSFORM FOR pair LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal))", ok},
		{"CREATE TRANSFORM FOR int4range LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal))", ok},
		{"CREATE TRANSFORM FOR integer[] LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal))", ok},
		{"CREATE TRANSFORM FOR b4 LANGUAGE sql (TO SQL WITH FUNCTION f_dom(internal))", CodeInvalidObjectDefinition},
		{"CREATE TRANSFORM FOR dint LANGUAGE no_such (FROM SQL WITH FUNCTION f_from(internal))", CodeWrongObjectType},
		{"CREATE TRANSFORM FOR b4 LANGUAGE sql (TO SQL WITH FUNCTION no_such(internal), FROM SQL WITH FUNCTION f_to(internal))", CodeInvalidObjectDefinition},
		{"CREATE TRANSFORM FOR b4 LANGUAGE sql (FROM SQL WITH FUNCTION f_from)", ok},
		{"CREATE TRANSFORM FOR b4 LANGUAGE sql (FROM SQL WITH FUNCTION p_trf(internal))", CodeWrongObjectType},
		{"CREATE TRANSFORM FOR b4 LANGUAGE sql (TO SQL WITH FUNCTION f_set(internal))", CodeInvalidObjectDefinition},
		{"CREATE TRANSFORM FOR b4 LANGUAGE sql (FROM SQL WITH FUNCTION f_two(internal, internal))", CodeInvalidObjectDefinition},
		{"CREATE TRANSFORM FOR b4 LANGUAGE sql (TO SQL WITH FUNCTION f_int(integer))", CodeInvalidObjectDefinition},
		{"CREATE TRANSFORM FOR integer LANGUAGE sql (FROM SQL WITH FUNCTION prsd_lextype(internal), TO SQL WITH FUNCTION int4recv(internal))", ok},
		{"COMMENT ON TRANSFORM FOR no_such LANGUAGE sql IS 'x'", CodeUndefinedObject},
		{"COMMENT ON TRANSFORM FOR no_such_schema.t LANGUAGE sql IS 'x'", CodeUndefinedSchema},
		{"DROP TRANSFORM FOR no_such LANGUAGE sql", CodeUndefinedObject},
		{"DROP TRANSFORM FOR no_such_schema.t LANGUAGE sql", CodeUndefinedSchema},
		{"DROP TRANSFORM IF EXISTS FOR no_such LANGUAGE sql", ok},
		{"DROP TRANSFORM IF EXISTS FOR no_such_schema.t LANGUAGE sql", ok},
		{"DROP TRANSFORM FOR b4(1) LANGUAGE sql", CodeSyntaxError},
		{"CREATE FUNCTION fx(x integer) RETURNS integer LANGUAGE sql TRANSFORM FOR TYPE no_such AS 'SELECT x'", CodeUndefinedObject},
		{"CREATE FUNCTION fx(x integer) RETURNS integer LANGUAGE sql TRANSFORM FOR TYPE sh AS 'SELECT x'", CodeUndefinedObject},
		{"CREATE FUNCTION fx(x integer) RETURNS integer LANGUAGE sql TRANSFORM FOR TYPE no_such_schema.t AS 'SELECT x'", CodeUndefinedSchema},
		{"CREATE FUNCTION fx(x integer) RETURNS integer LANGUAGE sql TRANSFORM FOR TYPE integer TRANSFORM FOR TYPE b4 AS 'SELECT x'", CodeSyntaxError},
		{"CREATE FUNCTION fx(x integer) RETURNS integer LANGUAGE sql TRANSFORM FOR TYPE no_such TRANSFORM FOR TYPE no_such2 AS 'SELECT x'", CodeSyntaxError},
		{`CREATE TRANSFORM FOR b4 LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal));
CREATE TRANSFORM FOR integer LANGUAGE sql (FROM SQL WITH FUNCTION f_from(internal));
CREATE FUNCTION fx(x integer) RETURNS integer LANGUAGE sql TRANSFORM FOR TYPE b4, FOR TYPE integer[] AS 'SELECT x'`, ok},
	}
	for _, tt := range tests {
		for _, v := range []Version{PG12, PG18} {
			c := NewWithVersion(v)
			execSQL(t, c, setup)
			err := execSQLErr(c, tt.sql)
			got := sqlstate(err)
			switch {
			case err == nil:
				got = ok
			case got == "":
				got = err.Error()
			}
			if got != tt.want {
				t.Errorf("%d %s: got %s, want %s", v, tt.sql, got, tt.want)
			}
		}
	}
}
