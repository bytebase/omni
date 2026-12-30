package parser

import (
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// The answers below are a Snowflake account's.

func TestPrivileges(t *testing.T) {
	for sql, want := range map[string]string{
		"GRANT SELECT ON TABLE a TO ROLE b":                                        "SELECT",
		"GRANT imported privileges ON DATABASE a TO ROLE b":                        "IMPORTED PRIVILEGES",
		"GRANT CREATE MATERIALIZED VIEW ON SCHEMA a TO ROLE b":                     "CREATE MATERIALIZED VIEW",
		"GRANT CREATE a.b.BUDGET ON SCHEMA a TO ROLE b":                            "CREATE A.B.BUDGET",
		"GRANT CREATE Budget ON SCHEMA a TO ROLE b":                                "CREATE BUDGET",
		"GRANT ALL PROCEDURE ON SCHEMA a TO ROLE b":                                "ALL PROCEDURE",
		"GRANT READ WRITE ON STAGE a TO ROLE b":                                    "READ WRITE",
		"GRANT USE AI FUNCTION a ON ACCOUNT TO ROLE b":                             "USE AI FUNCTION A",
		"GRANT MONITOR CORTEX EXTENSION SECURITY SCAN ON ACCOUNT TO ROLE b":        "MONITOR CORTEX EXTENSION SECURITY SCAN",
		"GRANT MANAGE DATA QUALITY ON DATABASE a TO ROLE b":                        "MANAGE DATA QUALITY",
		"GRANT USE CORTEX TRAINING ON ACCOUNT TO ROLE b":                           "USE CORTEX TRAINING",
		"GRANT VIEW LINEAGE ON ACCOUNT TO ROLE b":                                  "VIEW LINEAGE",
		"GRANT CREATE HTTP RULE ON SCHEMA a TO ROLE b":                             "CREATE HTTP RULE",
		"GRANT MANAGE CALLER GRANTS ON ACCOUNT TO ROLE b":                          "MANAGE CALLER GRANTS",
		"GRANT OWNERSHIP, SELECT ON TABLE a TO ROLE b":                             "OWNERSHIP",
		"GRANT ALL INHERITED CALLER PRIVILEGES ON ALL TABLES IN ACCOUNT TO ROLE b": "ALL INHERITED CALLER PRIVILEGES",
	} {
		stmt := requireStmt[*ast.GrantStmt](t, sql)
		if len(stmt.Privileges) == 0 || stmt.Privileges[0].Name != want {
			t.Errorf("%s: privileges %+v, want %q first", sql, stmt.Privileges, want)
		}
	}
	requireParseErrors(t,
		"GRANT zzz ON TABLE a TO ROLE b",
		"GRANT SELECT zzz ON TABLE a TO ROLE b",
		`GRANT "SELECT" ON TABLE a TO ROLE b`,
		"GRANT CREATE ICEBERG ON SCHEMA a TO ROLE b",
		"GRANT CREATE HTTP ON SCHEMA a TO ROLE b",
		"GRANT SELECT, IMPORTED PRIVILEGES ON DATABASE a TO ROLE b",
		"REVOKE zzz ON TABLE a FROM ROLE b",
	)
}

func TestObjectTypes(t *testing.T) {
	for sql, want := range map[string]string{
		"GRANT USAGE ON WAREHOUSE a TO ROLE b":             "WAREHOUSE",
		"GRANT USAGE ON EXTERNAL VOLUME a TO ROLE b":       "EXTERNAL VOLUME",
		"GRANT USAGE ON HTTP RULE a TO ROLE b":             "HTTP RULE",
		"GRANT OPERATE ON ZEROCOPY CONNECTOR a TO ROLE b":  "ZEROCOPY CONNECTOR",
		"GRANT USAGE ON a.b.BUDGET c TO ROLE b":            "A.B.BUDGET",
		"GRANT USAGE ON budget c TO ROLE b":                "BUDGET",
		"GRANT SELECT ON a.b.c TO ROLE b":                  "",
		"GRANT SELECT ON warehouse TO ROLE b":              "",
		"GRANT USAGE ON PROCEDURE a(INT) TO ROLE b":        "PROCEDURE",
		"GRANT APPLY ON DATA METRIC FUNCTION a TO ROLE b":  "DATA METRIC FUNCTION",
		"REVOKE OWNERSHIP ON MASKING POLICY a FROM ROLE b": "MASKING POLICY",
	} {
		var on *ast.GrantTarget
		switch stmt := mustParseOne(t, sql).(type) {
		case *ast.GrantStmt:
			on = stmt.On
		case *ast.RevokeStmt:
			on = stmt.On
		}
		if on == nil || on.ObjectType != want {
			t.Errorf("%s: target %+v, want the type %q", sql, on, want)
		}
	}
	for sql, want := range map[string]string{
		"COMMENT ON API INTEGRATION a IS 's'": "API INTEGRATION",
		"COMMENT ON a.b.BUDGET c IS 's'":      "A.B.BUDGET",
	} {
		if got := requireStmt[*ast.CommentStmt](t, sql).ObjectType; got != want {
			t.Errorf("%s: type %q, want %q", sql, got, want)
		}
	}
	requireParseErrors(t,
		"GRANT USAGE ON ICEBERG a TO ROLE b",
		"GRANT USAGE ON TABLES a TO ROLE b",
		"GRANT USAGE ON API INTEGRATION a TO ROLE b",
		"GRANT USAGE ON budget c(INT) TO ROLE b",
		"GRANT USAGE ON ALL zzz IN SCHEMA a TO ROLE b",
		"COMMENT ON POOL a IS 's'",
		"SHOW GRANTS ON budget c",
	)
}

func TestGrantees(t *testing.T) {
	for sql, want := range map[string]ast.GranteeKind{
		"GRANT SELECT ON TABLE a TO b":                    ast.GranteeRole,
		"GRANT SELECT ON TABLE a TO ROLE":                 ast.GranteeRole,
		"GRANT SELECT ON TABLE a TO DATABASE ROLE":        ast.GranteeDatabase,
		"GRANT SELECT ON TABLE a TO DATABASE ROLE b.c":    ast.GranteeDatabaseRole,
		"GRANT SELECT ON TABLE a TO DATABASE b":           ast.GranteeDatabase,
		"GRANT SELECT ON TABLE a TO APPLICATION ROLE b.c": ast.GranteeApplicationRole,
		"GRANT SELECT ON TABLE a TO SHARE b":              ast.GranteeShare,
		"GRANT SELECT ON TABLE a TO USER LIMIT":           ast.GranteeUser,
	} {
		if got := requireStmt[*ast.GrantStmt](t, sql).Grantee.Kind; got != want {
			t.Errorf("%s: grantee %v, want %v", sql, got, want)
		}
	}
	requireParseErrors(t,
		"GRANT SELECT ON TABLE a TO DATABASE",
		"GRANT SELECT ON TABLE a TO zzz b",
		"GRANT APPLICATION ROLE a TO DATABASE b",
		"SHOW GRANTS OF DATABASE b",
		"SHOW GRANTS OF USER b",
		"SHOW FUTURE GRANTS TO USER b",
	)
}

func TestShowCallerGrants(t *testing.T) {
	stmt := requireStmt[*ast.ShowStmt](t, "SHOW CALLER GRANTS ON TABLE a")
	if !stmt.Caller || stmt.GrantsOn == nil || stmt.GrantsOn.ObjectType != "TABLE" {
		t.Errorf("got caller %v on %+v, want the grants on a table", stmt.Caller, stmt.GrantsOn)
	}
	requireParseErrors(t, "SHOW CALLER GRANTS ACCOUNT", "SHOW CALLER GRANTS IN SCHEMA a")
}
