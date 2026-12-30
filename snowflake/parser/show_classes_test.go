package parser

import (
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

func parseOneShow(t *testing.T, sql string) *ast.ShowStmt {
	t.Helper()
	file, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse(%q): %v", sql, err)
	}
	if len(file.Stmts) != 1 {
		t.Fatalf("Parse(%q): %d statements", sql, len(file.Stmts))
	}
	stmt, ok := file.Stmts[0].(*ast.ShowStmt)
	if !ok {
		t.Fatalf("Parse(%q): %T, want *ast.ShowStmt", sql, file.Stmts[0])
	}
	if stmt.Loc.End != len(sql) {
		t.Errorf("Parse(%q): Loc.End = %d, want %d", sql, stmt.Loc.End, len(sql))
	}
	return stmt
}

// TestShowClassScopes covers the IN scopes only one class's page writes.
func TestShowClassScopes(t *testing.T) {
	for _, tt := range []struct {
		sql, class, scope, name string
	}{
		{"SHOW REPLICATION GROUPS IN FAILOVER GROUP g", "REPLICATION GROUPS", "FAILOVER GROUP", "G"},
		{"SHOW TERSE ROLES LIKE 'a%' IN CLASS snowflake.ml.anomaly_detection LIMIT 5", "ROLES", "CLASS", "SNOWFLAKE.ML.ANOMALY_DETECTION"},
		{"SHOW FUNCTIONS IN CLASS snowflake.core.budget", "FUNCTIONS", "CLASS", "SNOWFLAKE.CORE.BUDGET"},
		{"SHOW PROCEDURES IN CLASS budget", "PROCEDURES", "CLASS", "BUDGET"},
		{"SHOW GIT BRANCHES LIKE 'm%' IN GIT REPOSITORY db.s.repo", "GIT BRANCHES", "GIT REPOSITORY", "DB.S.REPO"},
		{"SHOW GIT TAGS IN GIT REPOSITORY repo", "GIT TAGS", "GIT REPOSITORY", "REPO"},
		{"SHOW VERSIONS IN OPENFLOW CONNECTOR my_db.my_schema.my_connector", "VERSIONS", "OPENFLOW CONNECTOR", "MY_DB.MY_SCHEMA.MY_CONNECTOR"},
		{"SHOW RULES IN EVENT ROUTING TABLE db.s.ert", "RULES", "EVENT ROUTING TABLE", "DB.S.ERT"},
		{"SHOW CHANNELS IN PIPE db.s.p", "CHANNELS", "PIPE", "DB.S.P"},
		{"SHOW CHANNELS IN PIPE", "CHANNELS", "PIPE", ""},
		{"SHOW PARAMETERS FOR PIPE p", "PARAMETERS", "PIPE", "P"},
	} {
		stmt := parseOneShow(t, tt.sql)
		if stmt.ObjectClass != tt.class || stmt.Scope != ast.ShowScopeOther || stmt.ScopeText != tt.scope {
			t.Errorf("%q: class=%q scope=%v %q", tt.sql, stmt.ObjectClass, stmt.Scope, stmt.ScopeText)
		}
		got := ""
		if stmt.ScopeName != nil {
			got = stmt.ScopeName.Normalize()
		}
		if got != tt.name {
			t.Errorf("%q: scope name = %q, want %q", tt.sql, got, tt.name)
		}
	}

	// Without a name after the keywords, the word is a schema as before.
	if s := parseOneShow(t, "SHOW ROLES IN CLASS"); s.Scope != ast.ShowScopeSchema {
		t.Errorf("IN CLASS alone: scope = %v", s.Scope)
	}

	for _, sql := range []string{
		// The scopes belong to their class.
		"SHOW TABLES IN GIT REPOSITORY repo",
		"SHOW TABLES IN OPENFLOW CONNECTOR c",
		"SHOW TABLES IN EVENT ROUTING TABLE (t)",
		"SHOW RULES IN EVENT ROUTING TABLE (t)",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) accepted", sql)
		}
	}
}

// TestShowClassClauses covers the clauses one class's page writes after its
// scope, and SHOW SERVICES' OF TYPE list.
func TestShowClassClauses(t *testing.T) {
	for _, tt := range []struct {
		sql, qualifier, name string
	}{
		{"SHOW SEMANTIC DIMENSIONS LIKE 'c%' IN tpch_rev_analysis FOR METRIC order_average_value STARTS WITH 'C' LIMIT 3", "FOR METRIC", "ORDER_AVERAGE_VALUE"},
		{"SHOW VERSIONS LIKE 'VERSION$%' IN ARTIFACT REPOSITORY my_db.my_schema.my_app_repo FOR PACKAGE my_package LIMIT 10", "FOR PACKAGE", "MY_PACKAGE"},
		{"SHOW RELEASE DIRECTIVES IN APPLICATION PACKAGE pkg FOR RELEASE CHANNEL qa", "FOR RELEASE CHANNEL", "QA"},
		{"SHOW SHARED CONTENT IN APPLICATION PACKAGE decl_share_app_pkg FOR VERSION VERSION$2", "FOR VERSION", "VERSION$2"},
		{"SHOW FUNCTIONS IN MODEL db.s.m VERSION v1", "VERSION", "V1"},
		{"SHOW RUN METRICS IN EXPERIMENT e RUN r LIMIT 2", "RUN", "R"},
		{"SHOW RUN PARAMETERS LIKE 'x%' IN EXPERIMENT e RUN r", "RUN", "R"},
		{"SHOW REPLICATION DATABASES WITH PRIMARY myorg.account1.mydb1", "WITH PRIMARY", "MYORG.ACCOUNT1.MYDB1"},
		{"SHOW REPLICATION DATABASES LIKE 'mydb%' WITH PRIMARY account1.mydb1", "WITH PRIMARY", "ACCOUNT1.MYDB1"},
	} {
		stmt := parseOneShow(t, tt.sql)
		if stmt.Qualifier != tt.qualifier || stmt.QualifierName == nil || stmt.QualifierName.Normalize() != tt.name {
			t.Errorf("%q: qualifier = %q %v", tt.sql, stmt.Qualifier, stmt.QualifierName)
		}
	}

	s := parseOneShow(t, "SHOW SERVICES EXCLUDE JOBS OF TYPE a, b IN COMPUTE POOL p LIMIT 5")
	if len(s.OfTypes) != 2 || s.OfTypes[1].Normalize() != "B" || s.ObjectClass != "SERVICES EXCLUDE JOBS" {
		t.Errorf("OF TYPE: class=%q types=%v", s.ObjectClass, s.OfTypes)
	}
	s = parseOneShow(t, "SHOW GRANTS TO SHARE s IN APPLICATION PACKAGE pkg LIMIT 3")
	if s.ScopeText != "APPLICATION PACKAGE" || s.ScopeName.Normalize() != "PKG" || !s.HasLimit {
		t.Errorf("TO SHARE IN APPLICATION PACKAGE: %+v", s)
	}

	for _, sql := range []string{
		// SCHEMA is a limited keyword in a SHOW command, so SCHEMA.a is not
		// a schema name.
		"SHOW AGENTS IN SCHEMA.a",
		// FOR METRIC follows the scope.
		"SHOW SEMANTIC DIMENSIONS FOR METRIC m IN s",
		// Each clause belongs to its class and scope.
		"SHOW TABLES IN APPLICATION PACKAGE p FOR VERSION v",
		"SHOW FUNCTIONS IN SCHEMA s VERSION v",
		"SHOW RUN METRICS IN SCHEMA s RUN r",
		"SHOW DATABASES WITH PRIMARY a.b",
		"SHOW TABLES OF TYPE a",
		"SHOW GRANTS TO ROLE r IN APPLICATION PACKAGE p",
		// These names have one part.
		"SHOW RUN METRICS IN EXPERIMENT e RUN s.r",
		// OF TYPE takes a list without a trailing comma.
		"SHOW SERVICES OF TYPE a,",
		"SHOW SERVICES OF TYPE",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) accepted", sql)
		}
	}
}

// What a live account answered for these, parsed and not run.
func TestShowAsServer(t *testing.T) {
	for _, in := range []string{
		"SHOW FULL REGIONS",
		"SHOW TERSE GRANTS ON ACCOUNT",
		"SHOW AS RESOURCE TERSE TABLES",
		"SHOW AS RESOURCE GRANTS ON ACCOUNT",
		"SHOW foo.bar INSTANCES IN a LIMIT 1",
		"SHOW TABLES.x",
		"SHOW TABLES ON a.b LIMIT 1",
		"SHOW TABLES IN foo.bar a",
		"SHOW TABLES IN ACCOUNT a.b",
		"SHOW TABLES IN DATA EXCHANGE a",
		"SHOW TASKS IN a STARTS WITH 's' ROOT ONLY LIMIT 1",
		"SHOW SERVICES LIKE 's' OF TYPE a, b IN c LIMIT 1",
		"SHOW PASSWORD POLICIES ON ACCOUNT LIMIT 1",
		"SHOW FEATURE POLICIES ON APPLICATION a",
		"SHOW PARAMETERS FOR DYNAMIC TABLE a",
		"SHOW PARAMETERS IN SESSION",
		"SHOW LOCKS IN ACCOUNT",
		"SHOW GIT BRANCHES IN a",
		"SHOW VERSIONS IN NOTEBOOK PROJECT a LIMIT 1",
		"SHOW VERSIONS IN MODEL a VERSION b",
		"SHOW SHARED CONTENT FOR VERSION a",
		"SHOW DELEGATED AUTHORIZATIONS BY USER",
		"SHOW DELEGATED AUTHORIZATIONS TO SECURITY INTEGRATION a.b",
		"SHOW OBJECTS OWNED BY APPLICATION a",
		"SHOW USER PATS FOR EXTERNAL CONSUMER a",
		"DESC RESULT LAST_QUERY_ID(-1)",
		"DESC RESULT $x",
		"DESC TRANSACTION",
		"DESC foo a",
		"DESC AS RESOURCE STAGE a",
		"DESC CONFIGURATION a IN APPLICATION b",
		"DESC SEARCH OPTIMIZATION ON a b = 1",
	} {
		if n := mustParseOne(t, in); ast.NodeLoc(n).End != len(in) {
			t.Errorf("%q: ends at %d", in, ast.NodeLoc(n).End)
		}
	}
	requireParseErrors(t,
		"SHOW",
		"SHOW TERSE FULL TABLES",
		"SHOW zzz TABLES",
		"SHOW TABLES zzz",
		"SHOW TABLE",
		"SHOW CREATE TABLE a",
		"SHOW TABLES FROM a",
		"SHOW TABLES IN a LIKE 's'",
		"SHOW TABLES IN MODEL a",
		"SHOW TABLES IN APPLICATION PACKAGE",
		"SHOW TABLES IN SCHEMA.a",
		"SHOW TABLES ON ACCOUNT",
		"SHOW TABLES ROOT ONLY",
		"SHOW ROLES HISTORY",
		"SHOW ROLES WITH PRIVILEGES USAGE",
		"SHOW INTEGRATIONS LIMIT 1",
		"SHOW TERSE CONFIGURATIONS",
		"SHOW foo WITH PRIVILEGES USAGE",
		"SHOW FILES",
		"SHOW OFFERS IN a",
		"SHOW RUNS IN EXPERIMENT a STARTS WITH 's'",
		"SHOW VERSIONS IN LISTING a LIMIT 1 FROM 's'",
		"SHOW LOCKS IN SCHEMA a",
		"SHOW MFA METHODS IN USER a",
		"SHOW PASSWORD POLICIES ON SCHEMA a",
		"SHOW EVENT ROUTING TABLE ON ORGANIZATION",
		"DESC a",
		"DESC zzz TABLE a",
		"DESC TABLE a zzz",
		"DESC TABLE IF EXISTS a",
		"DESC foo.bar a",
		"DESC HYBRID TABLE a",
		"DESC RESULT 's' b = 1",
		"DESC TRANSACTION 's'",
		"DESC SEARCH OPTIMIZATION a",
		"DESC CONFIGURATION a IN b",
		"DESC MODEL a VERSION b",
	)
}
