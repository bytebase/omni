package catalog

import (
	"errors"
	"fmt"
	"testing"
)

// TestProcedureLookupAllArgs holds DROP, ALTER and COMMENT ON of a procedure
// or a routine named with a list of argument types to PostgreSQL 12.22's and
// 18.7's answers. From 14 a list without argument modes also names the
// routine whose arguments, OUT ones too, are of those types, and two
// routines found the two ways are ambiguous; 12 refuses a procedure's OUT
// argument, and looks for input arguments alone.
func TestProcedureLookupAllArgs(t *testing.T) {
	const qOut = "CREATE PROCEDURE q(IN a int, OUT b int) LANGUAGE sql AS $$ SELECT 1 $$; "
	const fOut = "CREATE FUNCTION f(IN a int, OUT b int) LANGUAGE sql AS $$ SELECT 1 $$; "
	const rBoth = "CREATE PROCEDURE r(IN a int, IN b int) LANGUAGE sql AS $$ SELECT 1 $$; CREATE PROCEDURE r(IN a int, OUT b int) LANGUAGE sql AS $$ SELECT 1 $$; "
	tests := []struct {
		name, setup, sql string
		pg12, pg18       string // the error code, or "" for success
	}{
		{"procedure with an OUT argument", "", "CREATE PROCEDURE q(IN a int, OUT b int) LANGUAGE sql AS $$ SELECT 1 $$", CodeFeatureNotSupported, ""},
		{"procedure by all its arguments", qOut, "DROP PROCEDURE q(int, int)", CodeUndefinedFunction, ""},
		{"procedure by its input arguments", qOut, "DROP PROCEDURE q(int)", CodeUndefinedFunction, ""},
		{"procedure with argument modes", qOut, "DROP PROCEDURE q(IN int, OUT int)", CodeUndefinedFunction, ""},
		{"ALTER PROCEDURE by all its arguments", qOut, "ALTER PROCEDURE q(int, int) RENAME TO q2", CodeUndefinedFunction, ""},
		{"COMMENT ON PROCEDURE by all its arguments", qOut, "COMMENT ON PROCEDURE q(int, int) IS 'x'", CodeUndefinedFunction, ""},
		{"procedure with an INOUT argument", "CREATE PROCEDURE p(IN a int, INOUT b int) LANGUAGE sql AS $$ SELECT 1 $$; ", "DROP PROCEDURE p(int, int)", "", ""},
		{"routine by all its arguments", fOut, "DROP ROUTINE f(int, int)", CodeUndefinedFunction, ""},
		{"function by all its arguments", fOut, "DROP FUNCTION f(int, int)", CodeUndefinedFunction, CodeUndefinedFunction},
		{"procedures found both ways", rBoth, "DROP PROCEDURE r(int, int)", "", CodeAmbiguousFunction},
		{"procedures found by modes", rBoth, "DROP PROCEDURE r(IN int, IN int)", "", ""},
		{"procedure an earlier schema's function hides",
			"CREATE SCHEMA a; CREATE SCHEMA b; CREATE FUNCTION a.q(OUT x int, OUT y int) LANGUAGE sql AS $$ SELECT 1, 2 $$; CREATE PROCEDURE b.q(IN x int, OUT y int) LANGUAGE sql AS $$ SELECT 1 $$; SET search_path = a, b; ",
			"DROP PROCEDURE q(int, int)", CodeUndefinedFunction, CodeUndefinedFunction},
		{"procedure ahead of a later schema's function",
			"CREATE SCHEMA a; CREATE SCHEMA b; CREATE FUNCTION a.q(OUT x int, OUT y int) LANGUAGE sql AS $$ SELECT 1, 2 $$; CREATE PROCEDURE b.q(IN x int, OUT y int) LANGUAGE sql AS $$ SELECT 1 $$; SET search_path = b, a; ",
			"DROP PROCEDURE q(int, int)", CodeUndefinedFunction, ""},
		{"procedure and function found both ways",
			"CREATE PROCEDURE s(IN a int, OUT b int) LANGUAGE sql AS $$ SELECT 1 $$; CREATE FUNCTION s(IN a int, IN b int) RETURNS int LANGUAGE sql AS $$ SELECT 1 $$; ",
			"DROP PROCEDURE s(int, int)", CodeWrongObjectType, CodeAmbiguousFunction},
	}
	for _, tc := range tests {
		for _, v := range []Version{PG12, PG18} {
			t.Run(fmt.Sprintf("%s/%d", tc.name, v), func(t *testing.T) {
				c := NewWithVersion(v)
				// On 12 a procedure with an OUT argument is refused, as
				// PostgreSQL 12 refuses it, and the statement finds none.
				if _, err := c.Exec(tc.setup, &ExecOptions{ContinueOnError: true}); err != nil {
					t.Fatal(err)
				}
				results, err := c.Exec(tc.sql, nil)
				if err != nil {
					t.Fatal(err)
				}
				want := tc.pg18
				if v == PG12 {
					want = tc.pg12
				}
				got := ""
				var e *Error
				if errors.As(results[0].Error, &e) {
					got = e.Code
				} else if results[0].Error != nil {
					got = results[0].Error.Error()
				}
				if got != want {
					t.Errorf("%s: %v, want %q", tc.sql, results[0].Error, want)
				}
			})
		}
	}
}
