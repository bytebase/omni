package parser

import "testing"

// TestDefaultPrivilegesTakeNoGrantedBy: ALTER DEFAULT PRIVILEGES' GRANT and
// REVOKE end at their grantees, WITH GRANT OPTION and the drop behavior;
// Redshift's grant_or_revoke_clause has no GRANTED BY
// (https://docs.aws.amazon.com/redshift/latest/dg/r_ALTER_DEFAULT_PRIVILEGES.html),
// nor has PostgreSQL's DefACLAction.
func TestDefaultPrivilegesTakeNoGrantedBy(t *testing.T) {
	for _, sql := range []string{
		"ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO u GRANTED BY v",
		"ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO u WITH GRANT OPTION GRANTED BY v",
		"ALTER DEFAULT PRIVILEGES REVOKE SELECT ON TABLES FROM u GRANTED BY v",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) accepted", sql)
		}
	}
	for _, sql := range []string{
		"ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO u",
		"ALTER DEFAULT PRIVILEGES FOR USER v IN SCHEMA s GRANT SELECT ON TABLES TO u WITH GRANT OPTION",
		"ALTER DEFAULT PRIVILEGES REVOKE GRANT OPTION FOR EXECUTE ON FUNCTIONS FROM u RESTRICT",
	} {
		if _, err := Parse(sql); err != nil {
			t.Errorf("Parse(%q): %v", sql, err)
		}
	}
}
