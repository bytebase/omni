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
			t.Run(fmt.Sprintf("%d/%s", v, tt.name), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, recordCoercionSetup)
				err := execSQLErr(c, tt.sql)
				if tt.want == "" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				assertCode(t, err, tt.want)
			})
		}
	}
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
