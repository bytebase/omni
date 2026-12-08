package parser

import (
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
)

// TestDefaultPrivilegesOnLargeObjects pins the tree ALTER DEFAULT PRIVILEGES
// builds for PostgreSQL 18's LARGE OBJECTS target (defacl_privilege_target,
// gram.y:8176 at REL_18_7): a GrantStmt on the defaults whose object type is
// OBJECT_LARGEOBJECT, with its privileges, grantees, grant option and
// behavior as the other targets carry them.
func TestDefaultPrivilegesOnLargeObjects(t *testing.T) {
	for _, tc := range []struct {
		sql         string
		isGrant     bool
		grantOption bool
		privileges  int // 0 for ALL
		behavior    nodes.DropBehavior
	}{
		{sql: "ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO a", isGrant: true, privileges: 1},
		{sql: "ALTER DEFAULT PRIVILEGES FOR ROLE r GRANT SELECT, UPDATE ON LARGE OBJECTS TO a, b WITH GRANT OPTION", isGrant: true, grantOption: true, privileges: 2},
		{sql: "ALTER DEFAULT PRIVILEGES GRANT ALL ON large objects TO PUBLIC", isGrant: true},
		{sql: "ALTER DEFAULT PRIVILEGES REVOKE UPDATE ON LARGE OBJECTS FROM a", privileges: 1},
		{sql: "ALTER DEFAULT PRIVILEGES REVOKE GRANT OPTION FOR SELECT ON LARGE OBJECTS FROM a CASCADE", grantOption: true, privileges: 1, behavior: nodes.DROP_CASCADE},
	} {
		t.Run(tc.sql, func(t *testing.T) {
			stmt, ok := parseOneStmt(t, tc.sql).(*nodes.AlterDefaultPrivilegesStmt)
			if !ok {
				t.Fatalf("not an AlterDefaultPrivilegesStmt")
			}
			if stmt.Loc != (nodes.Loc{Start: 0, End: len(tc.sql)}) {
				t.Errorf("Loc = %+v, want the whole statement", stmt.Loc)
			}
			g := stmt.Action
			if g.Targtype != nodes.ACL_TARGET_DEFAULTS || g.Objtype != nodes.OBJECT_LARGEOBJECT || g.Objects != nil {
				t.Errorf("target = {%d %d %v}, want the defaults of large objects", g.Targtype, g.Objtype, g.Objects)
			}
			if g.IsGrant != tc.isGrant || g.GrantOption != tc.grantOption || g.Behavior != tc.behavior {
				t.Errorf("{IsGrant %v GrantOption %v Behavior %d}, want {%v %v %d}", g.IsGrant, g.GrantOption, g.Behavior, tc.isGrant, tc.grantOption, tc.behavior)
			}
			privileges := 0
			if g.Privileges != nil {
				privileges = len(g.Privileges.Items)
			}
			if privileges != tc.privileges {
				t.Errorf("%d privileges, want %d", privileges, tc.privileges)
			}
		})
	}
}

// TestDefaultPrivilegesLargeObjectsMatchPG holds ALTER DEFAULT PRIVILEGES ...
// ON LARGE OBJECTS to the parser pin's raw parser, in both actions and after
// either option. Which privileges a large object takes, and that IN SCHEMA
// does not apply to one, PostgreSQL 18 decides in
// ExecAlterDefaultPrivilegesStmt (0LP01), after the raw parser takes the
// statement. DefACLAction has no GRANTED BY, whatever its target. OBJECTS is
// an unreserved keyword, so it still names a table or a column, and labels
// one bare.
func TestDefaultPrivilegesLargeObjectsMatchPG(t *testing.T) {
	assertSyntaxMatchesPG(t, []syntaxCase{
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO a", true},
		{"ALTER DEFAULT PRIVILEGES GRANT UPDATE ON LARGE OBJECTS TO a", true},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT, UPDATE ON LARGE OBJECTS TO a WITH GRANT OPTION", true},
		{"ALTER DEFAULT PRIVILEGES GRANT ALL ON LARGE OBJECTS TO a", true},
		{"ALTER DEFAULT PRIVILEGES GRANT ALL PRIVILEGES ON LARGE OBJECTS TO PUBLIC", true},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO CURRENT_USER, a", true},
		{"ALTER DEFAULT PRIVILEGES GRANT INSERT ON LARGE OBJECTS TO a", true},
		{"ALTER DEFAULT PRIVILEGES GRANT USAGE ON LARGE OBJECTS TO a", true},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT (a) ON LARGE OBJECTS TO a", true},
		{"ALTER DEFAULT PRIVILEGES REVOKE SELECT ON LARGE OBJECTS FROM a", true},
		{"ALTER DEFAULT PRIVILEGES REVOKE GRANT OPTION FOR SELECT ON LARGE OBJECTS FROM a", true},
		{"ALTER DEFAULT PRIVILEGES REVOKE ALL ON LARGE OBJECTS FROM a CASCADE", true},
		{"ALTER DEFAULT PRIVILEGES REVOKE UPDATE ON LARGE OBJECTS FROM a RESTRICT", true},
		{"ALTER DEFAULT PRIVILEGES FOR ROLE a GRANT SELECT ON LARGE OBJECTS TO a", true},
		{"ALTER DEFAULT PRIVILEGES FOR USER a IN SCHEMA s GRANT SELECT ON LARGE OBJECTS TO a", true},
		{"ALTER DEFAULT PRIVILEGES IN SCHEMA s REVOKE ALL ON LARGE OBJECTS FROM PUBLIC", true},
		{"alter default privileges grant select on large objects to a", true},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECT TO a", false},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON OBJECTS TO a", false},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE TO a", false},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE", false},
		{`ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE "objects" TO a`, false},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS a TO a", false},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON LARGE OBJECTS TO a GRANTED BY b", false},
		{"ALTER DEFAULT PRIVILEGES REVOKE SELECT ON LARGE OBJECTS FROM a GRANTED BY b", false},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO a GRANTED BY b", false},
		{"ALTER DEFAULT PRIVILEGES GRANT SELECT ON TABLES TO a WITH GRANT OPTION GRANTED BY b", false},
		{"ALTER DEFAULT PRIVILEGES REVOKE SELECT ON TABLES FROM a GRANTED BY b CASCADE", false},
		{"GRANT SELECT ON LARGE OBJECTS TO a", false},
		{"GRANT SELECT ON ALL LARGE OBJECTS TO a", false},
		{"CREATE TABLE objects (objects int)", true},
		{"SELECT 1 objects", true},
	})
}
