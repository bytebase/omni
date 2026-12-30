package parser

import (
	"strings"
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// ---------------------------------------------------------------------------
// Documented DATABASE / SCHEMA forms (compat.tsv docs rows):
// https://docs.snowflake.com/en/sql-reference/sql/create-database
// https://docs.snowflake.com/en/sql-reference/sql/create-database-catalog-linked
// https://docs.snowflake.com/en/sql-reference/sql/alter-database
// https://docs.snowflake.com/en/sql-reference/sql/alter-database-catalog-linked
// https://docs.snowflake.com/en/sql-reference/sql/create-schema
// https://docs.snowflake.com/en/sql-reference/sql/alter-schema
// https://docs.snowflake.com/en/sql-reference/sql/create-versioned-schema
// ---------------------------------------------------------------------------

// dbParseOK parses sql strictly and returns its single statement.
func dbParseOK(t *testing.T, sql string) ast.Node {
	t.Helper()
	f, err := Parse(sql)
	if err != nil {
		t.Fatalf("Parse(%q): %v", sql, err)
	}
	if len(f.Stmts) != 1 {
		t.Fatalf("Parse(%q): %d statements, want 1", sql, len(f.Stmts))
	}
	return f.Stmts[0]
}

func TestDatabaseSchemaProperties(t *testing.T) {
	for in, want := range map[string]string{
		"CREATE OR ALTER DATABASE d DATA_RETENTION_TIME_IN_DAYS = 1 CATALOG = c OBJECT_VISIBILITY = PRIVILEGED COMMENT = 'x'":                                                  "DATA_RETENTION_TIME_IN_DAYS = 1, CATALOG = C, OBJECT_VISIBILITY = PRIVILEGED, COMMENT = 'x'",
		"CREATE DATABASE d LINKED_CATALOG = (CATALOG = 'cat', ALLOWED_NAMESPACES = ('a', 'b'), ALLOWED_WRITE_OPERATIONS = NONE) WITH TAG (t = 'x') WITH CONTACT (SUPPORT = c)": "LINKED_CATALOG = (CATALOG = 'cat', ALLOWED_NAMESPACES = ('a', 'b'), ALLOWED_WRITE_OPERATIONS = NONE), CONTACT = (SUPPORT = C)",
		"CREATE DATABASE d AS REPLICA OF acct.primary_db DATA_RETENTION_TIME_IN_DAYS = 1":                                                                                      "DATA_RETENTION_TIME_IN_DAYS = 1",
		`CREATE SCHEMA s WITH MANAGED ACCESS CATALOG = c WITH CONTACT (SUPPORT = c1, ACCESS_APPROVAL = db.sc."Mixed")`:                                                         `CATALOG = C, CONTACT = (SUPPORT = C1, ACCESS_APPROVAL = DB.SC."Mixed")`,
		"CREATE OR ALTER VERSIONED SCHEMA s WITH MANAGED ACCESS COMMENT = 'x'":                                                                                                 "COMMENT = 'x'",
		"ALTER DATABASE d SET CONTACT SUPPORT = c1, ACCESS_APPROVAL = c2":                                                                                                      "CONTACT = (SUPPORT = C1, ACCESS_APPROVAL = C2)",
		"ALTER SCHEMA s SET LOG_LEVEL = 'INFO' COMMENT = 'c'":                                                                                                                  "LOG_LEVEL = 'INFO', COMMENT = 'c'",
	} {
		var opts []*ast.CopyOption
		switch s := dbParseOK(t, in).(type) {
		case *ast.CreateDatabaseStmt:
			opts = s.Options
		case *ast.CreateSchemaStmt:
			opts = s.Options
		case *ast.AlterDatabaseStmt:
			opts = s.Options
		case *ast.AlterSchemaStmt:
			opts = s.Options
		}
		if got := optionsText(opts); got != want {
			t.Errorf("%q: got %s, want %s", in, got, want)
		}
	}
}

func TestCreateDatabase_Sources(t *testing.T) {
	stmt := dbParseOK(t, "CREATE DATABASE d FROM LISTING 'GZ1Z2Z3'").(*ast.CreateDatabaseStmt)
	if stmt.FromListing == nil || *stmt.FromListing != "GZ1Z2Z3" {
		t.Errorf("FromListing = %v", stmt.FromListing)
	}
	stmt = dbParseOK(t, "CREATE DATABASE d FROM BACKUP SET bs IDENTIFIER 'id1'").(*ast.CreateDatabaseStmt)
	if stmt.FromBackupSet == nil || stmt.FromBackupSet.Normalize() != "BS" || stmt.BackupID != "id1" {
		t.Errorf("FromBackupSet = %v, BackupID = %q", stmt.FromBackupSet, stmt.BackupID)
	}
	stmt = dbParseOK(t, "CREATE DATABASE d AS REPLICA OF acct.primary_db DATA_RETENTION_TIME_IN_DAYS = 1").(*ast.CreateDatabaseStmt)
	if stmt.ReplicaOf == nil || stmt.ReplicaOf.Normalize() != "ACCT.PRIMARY_DB" {
		t.Errorf("ReplicaOf = %v", stmt.ReplicaOf)
	}
	stmt = dbParseOK(t, "CREATE DATABASE d CLONE s AT (OFFSET => -60) IGNORE TABLES WITH INSUFFICIENT DATA RETENTION IGNORE HYBRID TABLES").(*ast.CreateDatabaseStmt)
	if stmt.Clone == nil || !stmt.IgnoreInsufficientRetention || !stmt.IgnoreHybridTables {
		t.Errorf("clone = %v, ignore = %v/%v", stmt.Clone, stmt.IgnoreInsufficientRetention, stmt.IgnoreHybridTables)
	}
}

func TestCreateSchema_DocumentedForms(t *testing.T) {
	stmt := dbParseOK(t, `CREATE SCHEMA s CLONE t IGNORE HYBRID TABLES WITH MANAGED ACCESS CATALOG = c WITH CONTACT (SUPPORT = c1, ACCESS_APPROVAL = db.sc."Mixed")`).(*ast.CreateSchemaStmt)
	if stmt.Clone == nil || stmt.IgnoreInsufficientRetention || !stmt.IgnoreHybridTables || !stmt.ManagedAccess {
		t.Errorf("clone = %v, ignore hybrid = %v, managed = %v", stmt.Clone, stmt.IgnoreHybridTables, stmt.ManagedAccess)
	}
	stmt = dbParseOK(t, "CREATE SCHEMA s FROM BACKUP SET bs IDENTIFIER 'id1'").(*ast.CreateSchemaStmt)
	if stmt.FromBackupSet == nil || stmt.BackupID != "id1" {
		t.Errorf("FromBackupSet = %v, BackupID = %q", stmt.FromBackupSet, stmt.BackupID)
	}
}

func TestCreateVersionedSchema(t *testing.T) {
	stmt := dbParseOK(t, "CREATE OR ALTER VERSIONED SCHEMA s WITH MANAGED ACCESS DATA_RETENTION_TIME_IN_DAYS = 1 COMMENT = 'x'").(*ast.CreateSchemaStmt)
	if !stmt.Versioned || !stmt.OrAlter || !stmt.ManagedAccess {
		t.Errorf("versioned = %v, orAlter = %v, managed = %v", stmt.Versioned, stmt.OrAlter, stmt.ManagedAccess)
	}
	for _, sql := range []string{
		"CREATE OR ALTER TRANSIENT VERSIONED SCHEMA s",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", sql)
		}
	}
}

func TestAlterDatabase_DocumentedActions(t *testing.T) {
	stmt := dbParseOK(t, "ALTER DATABASE d SET FEATURE POLICY p FORCE").(*ast.AlterDatabaseStmt)
	if stmt.Action != ast.AlterDBSetFeaturePolicy || stmt.FeaturePolicy.Normalize() != "P" || !stmt.Force {
		t.Errorf("SET FEATURE POLICY: action = %v, policy = %v, force = %v", stmt.Action, stmt.FeaturePolicy, stmt.Force)
	}
	if stmt := dbParseOK(t, "ALTER DATABASE d UNSET FEATURE POLICY").(*ast.AlterDatabaseStmt); stmt.Action != ast.AlterDBUnsetFeaturePolicy {
		t.Errorf("UNSET FEATURE POLICY: action = %v", stmt.Action)
	}
	if stmt := dbParseOK(t, "ALTER DATABASE IF EXISTS d SUSPEND DISCOVERY").(*ast.AlterDatabaseStmt); stmt.Action != ast.AlterDBSuspendDiscovery {
		t.Errorf("SUSPEND DISCOVERY: action = %v", stmt.Action)
	}
	if stmt := dbParseOK(t, "ALTER DATABASE d RESUME DISCOVERY").(*ast.AlterDatabaseStmt); stmt.Action != ast.AlterDBResumeDiscovery {
		t.Errorf("RESUME DISCOVERY: action = %v", stmt.Action)
	}

	stmt = dbParseOK(t, "ALTER DATABASE d UNSET CONTACT support, comment").(*ast.AlterDatabaseStmt)
	if got := strings.Join(stmt.UnsetProps, ","); got != "CONTACT SUPPORT,CONTACT COMMENT" {
		t.Errorf("UNSET props = %s", got)
	}
	stmt = dbParseOK(t, "ALTER DATABASE d SET TAG t1 = 'a', t2 = 'b'").(*ast.AlterDatabaseStmt)
	if stmt.Action != ast.AlterDBSetTag || len(stmt.Tags) != 2 {
		t.Errorf("SET TAG: action = %v, tags = %d", stmt.Action, len(stmt.Tags))
	}
	stmt = dbParseOK(t, "ALTER DATABASE d UNSET TAG t1, t2").(*ast.AlterDatabaseStmt)
	if stmt.Action != ast.AlterDBUnsetTag || len(stmt.UnsetTags) != 2 {
		t.Errorf("UNSET TAG: action = %v, tags = %d", stmt.Action, len(stmt.UnsetTags))
	}
}

func TestAlterDatabase_UpdateLinkedCatalog(t *testing.T) {
	tests := []struct {
		sql, op, target string
		namespaces      int
		options         int
	}{
		{"ALTER DATABASE d UPDATE LINKED_CATALOG ADD ('a', 'b') TO ALLOWED_NAMESPACES", "ADD", "ALLOWED_NAMESPACES", 2, 0},
		{"ALTER DATABASE d UPDATE LINKED_CATALOG REMOVE ('a') FROM BLOCKED_NAMESPACES", "REMOVE", "BLOCKED_NAMESPACES", 1, 0},
		{"ALTER DATABASE d UPDATE LINKED_CATALOG UNSET ALLOWED_NAMESPACES", "UNSET", "", 0, 0},
		{"ALTER DATABASE d UPDATE LINKED_CATALOG SET SYNC_INTERVAL_SECONDS = 60", "SET", "", 0, 1},
	}
	for _, tt := range tests {
		stmt := dbParseOK(t, tt.sql).(*ast.AlterDatabaseStmt)
		u := stmt.LinkedCatalog
		if stmt.Action != ast.AlterDBUpdateLinkedCatalog || u == nil {
			t.Fatalf("%s: action = %v", tt.sql, stmt.Action)
		}
		if u.Op != tt.op || u.Target != tt.target || len(u.Namespaces) != tt.namespaces || len(u.Options) != tt.options {
			t.Errorf("%s: got %+v", tt.sql, u)
		}
	}
}

func TestAlterSchema_DocumentedActions(t *testing.T) {
	stmt := dbParseOK(t, "ALTER SCHEMA s UNSET CONTACT SUPPORT").(*ast.AlterSchemaStmt)
	if len(stmt.UnsetProps) != 1 || stmt.UnsetProps[0] != "CONTACT SUPPORT" {
		t.Errorf("UNSET CONTACT: props = %v", stmt.UnsetProps)
	}
	stmt = dbParseOK(t, "ALTER SCHEMA s UNSET TAG t").(*ast.AlterSchemaStmt)
	if stmt.Action != ast.AlterSchemaUnsetTag || len(stmt.UnsetTags) != 1 {
		t.Errorf("UNSET TAG: action = %v", stmt.Action)
	}
}

func TestDatabaseSchema_Rejects(t *testing.T) {
	for _, sql := range []string{
		"CREATE DATABASE a zzz",
		"CREATE DATABASE a WITH CONTACT (a a)",
		"CREATE DATABASE a LINKED_CATALOG = (CATALOG 's')",
		"CREATE DATABASE a LINKED_CATALOG = (CATALOG = 's' zzz)",
		"CREATE DATABASE a FROM BACKUP SET b",
		"CREATE DATABASE a CLONE b IGNORE TABLES",
		"ALTER DATABASE a SET",
		"ALTER DATABASE a SET CONTACT a = a, = a",
		"ALTER DATABASE a SET 'FEATURE' POLICY p",
		"ALTER DATABASE a SUSPEND",
		"ALTER DATABASE a UPDATE LINKED_CATALOG SET",
		"ALTER DATABASE a UPDATE LINKED_CATALOG ADD () TO ALLOWED_NAMESPACES",
		"ALTER DATABASE a UNSET DATA_RETENTION_TIME_IN_DAYS zzz",
		"ALTER SCHEMA a SET",
		"ALTER SCHEMA a UNSET CONTACT a zzz",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q) succeeded, want error", sql)
		}
	}
}
