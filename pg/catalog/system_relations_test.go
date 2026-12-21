package catalog

import (
	"errors"
	"testing"
)

// TestSystemCatalogsOfTheRelease checks that a system catalog protects its
// name only on a release that has it: pg_parameter_acl and
// pg_publication_namespace came in PostgreSQL 15, so before it a user table
// of that name is the one an unqualified name finds.
func TestSystemCatalogsOfTheRelease(t *testing.T) {
	for _, name := range []string{"pg_parameter_acl", "pg_publication_namespace"} {
		for _, tc := range []struct {
			v    Version
			code string
		}{{PG12, ""}, {PG14, ""}, {PG15, CodeInsufficientPrivilege}, {PG18, CodeInsufficientPrivilege}} {
			c := NewWithVersion(tc.v)
			results, err := c.Exec("CREATE TABLE "+name+" (a int); ALTER TABLE "+name+" ADD COLUMN b int;", &ExecOptions{ContinueOnError: true})
			if err != nil {
				t.Fatalf("%s on %d: %v", name, tc.v, err)
			}
			if results[0].Error != nil {
				t.Fatalf("%s on %d: CREATE TABLE: %v", name, tc.v, results[0].Error)
			}
			code := ""
			var e *Error
			if errors.As(results[1].Error, &e) {
				code = e.Code
			} else if results[1].Error != nil {
				t.Fatalf("%s on %d: ALTER TABLE: %v", name, tc.v, results[1].Error)
			}
			if code != tc.code {
				t.Errorf("%s on %d: ALTER TABLE gave %q, want %q", name, tc.v, code, tc.code)
			}
		}
	}
}
