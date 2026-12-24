package parser

import (
	"errors"
	"strings"
	"testing"
)

// TestRoleSpecNoneReserved holds RoleSpec to PostgreSQL 12.22's and 18.7's
// grammar: its action refuses the name none, quoted or not, with 42939 at
// the name, wherever a role is named; "NONE" quoted is another name, and SET
// ROLE NONE names no RoleSpec.
func TestRoleSpecNoneReserved(t *testing.T) {
	refused := []string{
		"GRANT SELECT ON t TO none",
		"ALTER TABLE t OWNER TO none",
		"CREATE ROLE none",
		"DROP ROLE IF EXISTS none",
		`GRANT SELECT ON t TO "none"`,
		"GRANT SELECT ON t TO NONE",
		"ALTER DEFAULT PRIVILEGES FOR ROLE none GRANT SELECT ON TABLES TO PUBLIC",
		"CREATE POLICY p ON t TO none",
		"CREATE USER MAPPING FOR none SERVER s",
		"CREATE USER none",
		"ALTER ROLE r RENAME TO none",
		"ALTER ROLE none RENAME TO r",
	}
	for _, sql := range refused {
		_, err := Parse(sql)
		var pe *ParseError
		at := strings.LastIndex(strings.ToLower(sql), "none")
		if sql[at-1] == '"' {
			at--
		}
		if !errors.As(err, &pe) || pe.Code != "42939" || pe.Position != at {
			t.Errorf("Parse(%q) = %v, want a 42939 ParseError at %d", sql, err, at)
		}
	}
	for _, sql := range []string{`GRANT SELECT ON t TO "NONE"`, "SET ROLE none"} {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q) = %v, want no error", sql, err)
		}
	}
}
