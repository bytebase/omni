package catalog

import "testing"

// TestConversionChecks holds CREATE CONVERSION to PostgreSQL 12.22's,
// 13.23's, 14.20's and 18.7's answers (and the DDL corpus's conv.create
// rows): the schema, then each encoding by any of its names, SQL_ASCII
// refused from 13, then the function, of five arguments returning void
// before 14 and of six returning integer from 14. Before 14 the built-in
// conversion functions, which the catalog holds in 14's shape, are taken,
// and on 12 the ones for SQL_ASCII that 13 dropped.
func TestConversionChecks(t *testing.T) {
	const setup = `CREATE SCHEMA s;
CREATE FUNCTION s.f5_void(integer, integer, cstring, internal, integer) RETURNS void LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1';
CREATE FUNCTION s.f5_int(integer, integer, cstring, internal, integer) RETURNS integer LANGUAGE internal STRICT AS 'int4pl';
CREATE FUNCTION s.f6_int(integer, integer, cstring, internal, integer, boolean) RETURNS integer LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1';
CREATE FUNCTION s.f6_bool(integer, integer, cstring, internal, integer, boolean) RETURNS boolean LANGUAGE internal STRICT AS 'int4pl';`
	const ok = "ok"
	long := "UTF8abcdefghijabcdefghijabcdefghijabcdefghijabcdefghijabcdefghi"
	tests := []struct {
		sql string
		// Each release's SQLSTATE, or ok.
		pg12, pg13, pg14, pg18 string
	}{
		{"CREATE CONVERSION s.c FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1", ok, ok, ok, ok},
		{"CREATE CONVERSION s.c FOR 'UTF8' TO 'LATIN1' FROM pg_catalog.utf8_to_iso8859_1", ok, ok, ok, ok},
		{"CREATE DEFAULT CONVERSION s.c FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1", ok, ok, ok, ok},
		{"CREATE CONVERSION s.c FOR 'Unicode' TO 'ISO-8859-1' FROM utf8_to_iso8859_1", ok, ok, ok, ok},
		{"CREATE CONVERSION s.c FOR 'utf_8' TO 'Latin-1' FROM utf8_to_iso8859_1", ok, ok, ok, ok},
		{"CREATE CONVERSION s.c FOR 'Shift_JIS' TO 'UTF8' FROM sjis_to_utf8", ok, ok, ok, ok},
		{"CREATE CONVERSION s.c FOR 'SQL_ASCII' TO 'UTF8' FROM ascii_to_utf8", ok, CodeInvalidObjectDefinition, CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
		{"CREATE CONVERSION s.c FOR '" + long + "j' TO 'LATIN1' FROM utf8_to_iso8859_1", CodeNameTooLong, CodeUndefinedObject, CodeUndefinedObject, CodeUndefinedObject},
		{"CREATE CONVERSION s.c FOR '" + long + "' TO 'LATIN1' FROM utf8_to_iso8859_1", CodeUndefinedObject, CodeUndefinedObject, CodeUndefinedObject, CodeUndefinedObject},
		{"CREATE CONVERSION s.c FOR '' TO 'LATIN1' FROM utf8_to_iso8859_1", CodeUndefinedObject, CodeUndefinedObject, CodeUndefinedObject, CodeUndefinedObject},
		{"CREATE CONVERSION s.c FOR 'UTF8' TO 'NOPE' FROM utf8_to_iso8859_1", CodeUndefinedObject, CodeUndefinedObject, CodeUndefinedObject, CodeUndefinedObject},
		{"CREATE CONVERSION s.c FOR 'NOPE' TO 'NOPE2' FROM no_such", CodeUndefinedObject, CodeUndefinedObject, CodeUndefinedObject, CodeUndefinedObject},
		{"CREATE CONVERSION s.c FOR 'UTF8' TO 'LATIN1' FROM s.utf8_to_iso8859_1", CodeUndefinedFunction, CodeUndefinedFunction, CodeUndefinedFunction, CodeUndefinedFunction},
		{"CREATE CONVERSION s.c FOR 'UTF8' TO 'LATIN1' FROM int4pl", CodeUndefinedFunction, CodeUndefinedFunction, CodeUndefinedFunction, CodeUndefinedFunction},
		{"CREATE CONVERSION s.c FOR 'UTF8' TO 'LATIN1' FROM no_such_schema.utf8_to_iso8859_1", CodeUndefinedSchema, CodeUndefinedSchema, CodeUndefinedSchema, CodeUndefinedSchema},
		{"CREATE CONVERSION no_such_schema.c FOR 'NOPE' TO 'LATIN1' FROM utf8_to_iso8859_1", CodeUndefinedSchema, CodeUndefinedSchema, CodeUndefinedSchema, CodeUndefinedSchema},
		{"SET search_path = ''; CREATE CONVERSION c FOR 'UTF8' TO 'LATIN1' FROM pg_catalog.utf8_to_iso8859_1", CodeUndefinedSchema, CodeUndefinedSchema, CodeUndefinedSchema, CodeUndefinedSchema},
		{"CREATE CONVERSION s.c FOR 'UTF8' TO 'LATIN1' FROM s.f5_void", ok, ok, CodeUndefinedFunction, CodeUndefinedFunction},
		{"CREATE CONVERSION s.c FOR 'UTF8' TO 'LATIN1' FROM s.f5_int", CodeInvalidObjectDefinition, CodeInvalidObjectDefinition, CodeUndefinedFunction, CodeUndefinedFunction},
		{"CREATE CONVERSION s.c FOR 'UTF8' TO 'LATIN1' FROM s.f6_int", CodeUndefinedFunction, CodeUndefinedFunction, ok, ok},
		{"CREATE CONVERSION s.c FOR 'UTF8' TO 'LATIN1' FROM s.f6_bool", CodeUndefinedFunction, CodeUndefinedFunction, CodeInvalidObjectDefinition, CodeInvalidObjectDefinition},
	}
	for _, tt := range tests {
		for _, r := range []struct {
			v    Version
			want string
		}{{PG12, tt.pg12}, {PG13, tt.pg13}, {PG14, tt.pg14}, {PG18, tt.pg18}} {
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
