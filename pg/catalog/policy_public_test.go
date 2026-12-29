package catalog

import (
	"fmt"
	"strings"
	"testing"
)

// TestPolicyPublicStandsAlone: a policy's TO clause that names PUBLIC
// keeps PUBLIC alone, with a warning when it names other roles too, and
// the roles named after PUBLIC are not looked up; one named before it must
// exist (policy_role_list_to_array). The DDL corpus records polroles {-}
// with no pg_shdepend row for pol.create.public_and_role (TO owner_a,
// PUBLIC) on 12 to 18.
func TestPolicyPublicStandsAlone(t *testing.T) {
	cases := []struct{ name, sql, want string }{
		{"role_then_public", "CREATE POLICY p ON t TO owner_a, PUBLIC USING (true)", "public"},
		{"public_then_role", "CREATE POLICY p ON t TO PUBLIC, owner_a USING (true)", "public"},
		{"public_then_missing", "CREATE POLICY p ON t TO PUBLIC, nosuch USING (true)", "public"},
		{"missing_then_public", "CREATE POLICY p ON t TO nosuch, PUBLIC USING (true)", "42704"},
		{"alter_role_public", "CREATE POLICY p ON t TO owner_a USING (true); ALTER POLICY p ON t TO owner_a, PUBLIC", "public"},
		{"alter_public_missing", "CREATE POLICY p ON t TO owner_a USING (true); ALTER POLICY p ON t TO PUBLIC, nosuch", "public"},
	}
	for _, v := range []Version{PG12, PG18} {
		for _, tc := range cases {
			t.Run(fmt.Sprintf("%d/%s", v, tc.name), func(t *testing.T) {
				c := NewWithVersion(v)
				execSQL(t, c, "CREATE ROLE owner_a; CREATE TABLE t (a int);")
				got := ""
				for _, stmt := range strings.Split(tc.sql, "; ") {
					if err := execSQLErr(c, stmt); err != nil {
						got = errorVerdict(err)
					}
				}
				if got == "" {
					for _, p := range c.policies {
						got = strings.Join(p.Roles, ",")
					}
				}
				if got != tc.want {
					t.Errorf("got %s, want %s", got, tc.want)
				}
			})
		}
	}
}
