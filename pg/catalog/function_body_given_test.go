package catalog

import "testing"

// TestFunctionBodyGiven holds CREATE FUNCTION's body to what PostgreSQL 14.25
// and 18.7 answered: AS beside a SQL-standard body is refused, and so is no
// body (42P13), once the parameters and result type are read, whose errors
// come first.
func TestFunctionBodyGiven(t *testing.T) {
	cases := []struct {
		name, sql, want string
	}{
		{"as_and_return", `CREATE FUNCTION f(x integer) RETURNS integer LANGUAGE sql AS 'SELECT x' RETURN x`, "42P13"},
		{"as_and_atomic", `CREATE FUNCTION f(x integer) RETURNS integer LANGUAGE sql AS 'SELECT x' BEGIN ATOMIC SELECT x; END`, "42P13"},
		{"no_body", `CREATE FUNCTION f() RETURNS integer LANGUAGE sql`, "42P13"},
		{"no_body_bad_return", `CREATE FUNCTION f() RETURNS nosuch LANGUAGE sql`, "42704"},
		{"duplicate_bad_arg", `CREATE FUNCTION f(x nosuch) RETURNS integer LANGUAGE sql AS 'SELECT 1' RETURN 1`, "42704"},
	}
	// A shell the result type made goes with the statement.
	for _, v := range []Version{PG14, PG18} {
		c := NewWithVersion(v)
		if err := execSQLErr(c, `CREATE FUNCTION f() RETURNS phantom LANGUAGE c`); err == nil {
			t.Fatalf("no body on %d: accepted", v)
		}
		if err := execSQLErr(c, `CREATE TYPE phantom`); err != nil {
			t.Errorf("shell after a failed CREATE FUNCTION on %d: CREATE TYPE phantom: %v", v, err)
		}
	}
	for _, tc := range cases {
		for _, v := range []Version{PG14, PG18} {
			c := NewWithVersion(v)
			got := "ok"
			res, err := c.Exec(tc.sql, nil)
			if err != nil {
				t.Fatalf("%s on %d: %v", tc.name, v, err)
			}
			for _, r := range res {
				if r.Error != nil {
					got = errorVerdict(r.Error)
					break
				}
			}
			if got != tc.want {
				t.Errorf("%s on %d: %s\n  got %s, want %s", tc.name, v, tc.sql, got, tc.want)
			}
		}
	}
}
