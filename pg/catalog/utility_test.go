package catalog

import (
	"testing"

	nodes "github.com/bytebase/omni/pg/ast"
	pgparser "github.com/bytebase/omni/pg/parser"
)

func TestAlterTypeStmtTarget(t *testing.T) {
	c := New()
	if err := c.DefineEnum(makeCreateEnumStmt("", "myenum", []string{"a"})); err != nil {
		t.Fatal(err)
	}
	// ALTER TYPE ... SET changes a base type alone.
	err := c.ProcessUtility(&nodes.AlterTypeStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "myenum"}}},
	})
	assertCode(t, err, CodeWrongObjectType)
	err = c.ProcessUtility(&nodes.AlterTypeStmt{
		TypeName: &nodes.List{Items: []nodes.Node{&nodes.String{Str: "missing_type"}}},
	})
	assertCode(t, err, CodeUndefinedObject)
}

func TestDefineStmtNoOp(t *testing.T) {
	c := New()
	err := c.ProcessUtility(&nodes.DefineStmt{})
	if err != nil {
		t.Fatalf("DefineStmt should be no-op, got: %v", err)
	}
}

func TestRuleStmtNoOp(t *testing.T) {
	c := New()
	err := c.ProcessUtility(&nodes.RuleStmt{})
	if err != nil {
		t.Fatalf("RuleStmt should be no-op, got: %v", err)
	}
}

func TestCreateCastStmt_EmptyErrors(t *testing.T) {
	c := New()
	// Empty CreateCastStmt (no source/target types) should error.
	err := c.ProcessUtility(&nodes.CreateCastStmt{})
	if err == nil {
		t.Fatal("expected error for empty CreateCastStmt")
	}
}

// TestCreateStatsStmtStoresNothing: CREATE STATISTICS is checked against its
// table and leaves the catalog's schema as it was.
func TestCreateStatsStmtStoresNothing(t *testing.T) {
	c := New()
	if err := execAll(c, "CREATE TABLE t (a int, b int)"); err != nil {
		t.Fatal(err)
	}
	before := c.Clone()
	if err := execAll(c, "CREATE STATISTICS s ON a, b FROM t"); err != nil {
		t.Fatalf("CREATE STATISTICS: %v", err)
	}
	if diff := Diff(before, c); !diff.IsEmpty() {
		t.Errorf("CREATE STATISTICS changed the schema: %+v", diff)
	}
}

func TestAlterStatsStmtNoOp(t *testing.T) {
	c := New()
	err := c.ProcessUtility(&nodes.AlterStatsStmt{})
	if err != nil {
		t.Fatalf("AlterStatsStmt should be no-op, got: %v", err)
	}
}

func TestAlterDefaultPrivilegesStmtNoOp(t *testing.T) {
	c := New()
	err := c.ProcessUtility(&nodes.AlterDefaultPrivilegesStmt{})
	if err != nil {
		t.Fatalf("AlterDefaultPrivilegesStmt should be no-op, got: %v", err)
	}
}

func TestAlterTSDictionaryStmtNoOp(t *testing.T) {
	c := New()
	err := c.ProcessUtility(&nodes.AlterTSDictionaryStmt{})
	if err != nil {
		t.Fatalf("AlterTSDictionaryStmt should be no-op, got: %v", err)
	}
}

func TestAlterTSConfigurationStmtNoOp(t *testing.T) {
	c := New()
	err := c.ProcessUtility(&nodes.AlterTSConfigurationStmt{})
	if err != nil {
		t.Fatalf("AlterTSConfigurationStmt should be no-op, got: %v", err)
	}
}

func TestCreateForeignTableStmt(t *testing.T) {
	c := New()
	if err := c.CreateFdwStmt(&nodes.CreateFdwStmt{Fdwname: "dummy"}); err != nil {
		t.Fatal(err)
	}
	if err := c.CreateForeignServerStmt(&nodes.CreateForeignServerStmt{Servername: "foreign_srv", Fdwname: "dummy"}); err != nil {
		t.Fatal(err)
	}

	stmt := &nodes.CreateForeignTableStmt{
		Base: nodes.CreateStmt{
			Relation: &nodes.RangeVar{Relname: "ft"},
			TableElts: &nodes.List{Items: []nodes.Node{
				makeColumnDefNode(ColumnDef{Name: "id", Type: TypeName{Name: "int4", TypeMod: -1}}),
			}},
		},
		Servername: "foreign_srv",
	}
	if err := c.ProcessUtility(stmt); err != nil {
		t.Fatal(err)
	}

	rel := c.GetRelation("", "ft")
	if rel == nil {
		t.Fatal("foreign table not found")
	}
	if rel.RelKind != 'f' {
		t.Errorf("RelKind: got %c, want 'f'", rel.RelKind)
	}
}

func TestCreateExtensionNoOp(t *testing.T) {
	c := New()
	err := c.ProcessUtility(&nodes.CreateExtensionStmt{Extname: "pg_trgm"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestReindexNoOp(t *testing.T) {
	c := New()
	err := c.ProcessUtility(&nodes.ReindexStmt{Name: "foo"})
	if err != nil {
		t.Fatal(err)
	}
}

func TestProcessUtilityNoOpDDL(t *testing.T) {
	c := New()

	noOpStmts := []nodes.Node{
		&nodes.CreateConversionStmt{},
		&nodes.CreatePublicationStmt{},
		&nodes.AlterPublicationStmt{},
		&nodes.CreateSubscriptionStmt{},
		&nodes.AlterSubscriptionStmt{},
		&nodes.DropSubscriptionStmt{},
		&nodes.CreateTransformStmt{},
	}

	for _, stmt := range noOpStmts {
		err := c.ProcessUtility(stmt)
		if err != nil {
			t.Errorf("%T: unexpected error: %v", stmt, err)
		}
	}
}

// parseOne parses a single SQL statement and returns the first node.
func parseOne(t *testing.T, sql string) nodes.Node {
	t.Helper()
	list, err := pgparser.Parse(sql)
	if err != nil {
		t.Fatalf("parse error: %v\nSQL: %s", err, sql)
	}
	if list == nil || len(list.Items) == 0 {
		t.Fatalf("parse returned no statements\nSQL: %s", sql)
	}
	item := list.Items[0]
	if raw, ok := item.(*nodes.RawStmt); ok {
		return raw.Stmt
	}
	return item
}

// TestNewNoOpDispatch tests that all newly added no-op statement types
// are accepted by ProcessUtility without error.
func TestNewNoOpDispatch(t *testing.T) {
	noOpSQL := []struct {
		name string
		sql  string
	}{
		// Foreign data wrappers
		{"CreateFdwStmt", "CREATE FOREIGN DATA WRAPPER test_fdw"},
		{"AlterFdwStmt", "ALTER FOREIGN DATA WRAPPER test_fdw OPTIONS (ADD host 'localhost')"},
		{"CreateForeignServerStmt", "CREATE SERVER test_srv FOREIGN DATA WRAPPER test_fdw"},
		{"AlterForeignServerStmt", "ALTER SERVER test_srv OPTIONS (ADD host 'localhost')"},
		{"CreateUserMappingStmt", "CREATE USER MAPPING FOR CURRENT_USER SERVER test_srv"},
		{"AlterUserMappingStmt", "ALTER USER MAPPING FOR CURRENT_USER SERVER test_srv OPTIONS (ADD password 'secret')"},
		{"DropUserMappingStmt", "DROP USER MAPPING FOR CURRENT_USER SERVER test_srv"},
		{"ImportForeignSchemaStmt", "IMPORT FOREIGN SCHEMA remote_schema FROM SERVER test_srv INTO public"},

		// Operators/Collations
		{"AlterCollationStmt", "ALTER COLLATION \"C\" REFRESH VERSION"},

		// Tablespaces
		{"CreateTableSpaceStmt", "CREATE TABLESPACE test_ts LOCATION '/tmp/ts'"},
		{"DropTableSpaceStmt", "DROP TABLESPACE test_ts"},
		{"AlterTableSpaceOptionsStmt", "ALTER TABLESPACE pg_default SET (seq_page_cost = 1.0)"},

		// Roles/Databases
		{"CreateRoleStmt", "CREATE ROLE test_role"},
		{"AlterRoleStmt", "ALTER ROLE test_role SUPERUSER"},
		{"AlterRoleSetStmt", "ALTER ROLE test_role SET search_path = 'public'"},
		{"DropRoleStmt", "DROP ROLE test_role"},
		{"GrantRoleStmt", "GRANT test_role TO CURRENT_USER"},
		{"CreatedbStmt", "CREATE DATABASE test_db"},
		{"AlterDatabaseStmt", "ALTER DATABASE test_db ALLOW_CONNECTIONS true"},
		{"AlterDatabaseSetStmt", "ALTER DATABASE test_db SET search_path = 'public'"},
		{"DropdbStmt", "DROP DATABASE test_db"},

		// Misc DDL
		{"CreatePLangStmt", "CREATE LANGUAGE plpgsql"},
		{"AlterSystemStmt", "ALTER SYSTEM SET max_connections = 200"},
		{"DropOwnedStmt", "DROP OWNED BY postgres"},
		{"ReassignOwnedStmt", "REASSIGN OWNED BY postgres TO CURRENT_USER"},
		{"SecLabelStmt", "SECURITY LABEL FOR test_provider ON TABLE pg_class IS 'public'"},

		// Non-DDL utility statements
		{"DoStmt", "DO $$ BEGIN NULL; END $$"},
		{"ExplainStmt", "EXPLAIN SELECT 1"},
		{"VacuumStmt", "VACUUM"},
		{"ClusterStmt", "CLUSTER"},
		{"CheckPointStmt", "CHECKPOINT"},
		{"DiscardStmt", "DISCARD ALL"},
		{"ListenStmt", "LISTEN test_channel"},
		{"UnlistenStmt", "UNLISTEN test_channel"},
		{"NotifyStmt", "NOTIFY test_channel"},
		{"LoadStmt", "LOAD 'test_lib'"},
		{"ConstraintsSetStmt", "SET CONSTRAINTS ALL DEFERRED"},
		{"VariableShowStmt", "SHOW search_path"},
		{"PrepareStmt", "PREPARE test_plan AS SELECT 1"},
		{"ExecuteStmt", "EXECUTE test_plan"},
		{"DeallocateStmt", "DEALLOCATE test_plan"},
	}

	c := New()
	for _, tc := range noOpSQL {
		t.Run(tc.name, func(t *testing.T) {
			stmt := parseOne(t, tc.sql)
			err := c.ProcessUtility(stmt)
			if err != nil {
				t.Errorf("expected no error for %s, got: %v", tc.name, err)
			}
		})
	}
}

// TestAlterObjectDepends tests ALTER ... [NO] DEPENDS ON EXTENSION dispatch.
func TestAlterObjectDepends(t *testing.T) {
	c := New()
	stmt := parseOne(t, "ALTER FUNCTION pg_catalog.now() DEPENDS ON EXTENSION test_ext")
	assertErrorCode(t, c.ProcessUtility(stmt), CodeUndefinedObject)

	for _, sql := range []string{
		"CREATE EXTENSION hstore",
		"ALTER FUNCTION pg_catalog.now() DEPENDS ON EXTENSION hstore",
		"ALTER FUNCTION pg_catalog.now() NO DEPENDS ON EXTENSION hstore",
		"DROP EXTENSION hstore",
	} {
		if err := c.ProcessUtility(parseOne(t, sql)); err != nil {
			t.Fatalf("%s failed: %v", sql, err)
		}
	}
}

// TestDropForeignTable tests DROP FOREIGN TABLE end-to-end.
func TestDropForeignTable(t *testing.T) {
	c := New()
	// Setup: create a foreign table via ProcessUtility.
	for _, sql := range []string{
		"CREATE FOREIGN DATA WRAPPER test_fdw",
		"CREATE SERVER test_srv FOREIGN DATA WRAPPER test_fdw",
		"CREATE FOREIGN TABLE ft (id int, name text) SERVER test_srv",
	} {
		stmt := parseOne(t, sql)
		if err := c.ProcessUtility(stmt); err != nil {
			t.Fatalf("setup error: %v", err)
		}
	}

	// Verify it exists.
	_, rel, err := c.findRelation("", "ft")
	if err != nil {
		t.Fatalf("foreign table not found: %v", err)
	}
	if rel.RelKind != 'f' {
		t.Fatalf("expected relkind 'f', got '%c'", rel.RelKind)
	}

	// Drop it.
	stmt := parseOne(t, "DROP FOREIGN TABLE ft")
	if err := c.ProcessUtility(stmt); err != nil {
		t.Fatalf("DROP FOREIGN TABLE failed: %v", err)
	}

	// Verify it's gone.
	_, _, err = c.findRelation("", "ft")
	if err == nil {
		t.Fatal("expected foreign table to be gone after DROP")
	}
}

// TestDropForeignTableIfExists tests DROP FOREIGN TABLE IF EXISTS.
func TestDropForeignTableIfExists(t *testing.T) {
	c := New()
	stmt := parseOne(t, "DROP FOREIGN TABLE IF EXISTS nonexistent")
	if err := c.ProcessUtility(stmt); err != nil {
		t.Fatalf("DROP FOREIGN TABLE IF EXISTS should not error: %v", err)
	}
}

// TestDropForeignTableWrongKind tests DROP FOREIGN TABLE on a regular table.
func TestDropForeignTableWrongKind(t *testing.T) {
	c := New()
	stmt := parseOne(t, "CREATE TABLE t (id int)")
	if err := c.ProcessUtility(stmt); err != nil {
		t.Fatalf("setup: %v", err)
	}
	stmt = parseOne(t, "DROP FOREIGN TABLE t")
	err := c.ProcessUtility(stmt)
	assertErrorCode(t, err, CodeWrongObjectType)
}

// TestDropNoOpObjectTypes tests that DROP for no-op object types returns nil.
func TestDropNoOpObjectTypes(t *testing.T) {
	c := New()

	// DROP COLLATION, OPERATOR CLASS, etc. should all succeed as no-ops.
	dropSQL := []struct {
		name string
		sql  string
	}{
		{"DropCollation", "DROP COLLATION IF EXISTS test_coll"},
		{"DropConversion", "DROP CONVERSION IF EXISTS test_conv"},
		{"DropOperator", "DROP OPERATOR IF EXISTS ##%(int4, int4)"},
		{"DropOpClass", "DROP OPERATOR CLASS IF EXISTS test_opc USING btree"},
		{"DropOpFamily", "DROP OPERATOR FAMILY IF EXISTS test_opf USING btree"},
		{"DropLanguage", "DROP LANGUAGE IF EXISTS test_lang"},
		{"DropFDW", "DROP FOREIGN DATA WRAPPER IF EXISTS test_fdw"},
		{"DropServer", "DROP SERVER IF EXISTS test_srv"},
		{"DropExtension", "DROP EXTENSION IF EXISTS test_ext"},
		{"DropRule", "DROP RULE IF EXISTS test_rule ON test_tbl"},
		{"DropCast", "DROP CAST IF EXISTS (int4 AS text)"},
		{"DropPublication", "DROP PUBLICATION IF EXISTS test_pub"},
		{"DropStatistics", "DROP STATISTICS IF EXISTS test_stat"},
		{"DropTextSearchConfig", "DROP TEXT SEARCH CONFIGURATION IF EXISTS test_tsc"},
		{"DropTextSearchDict", "DROP TEXT SEARCH DICTIONARY IF EXISTS test_tsd"},
		{"DropTextSearchParser", "DROP TEXT SEARCH PARSER IF EXISTS test_tsp"},
		{"DropTextSearchTemplate", "DROP TEXT SEARCH TEMPLATE IF EXISTS test_tst"},
		{"DropAccessMethod", "DROP ACCESS METHOD IF EXISTS test_am"},
		{"DropEventTrigger", "DROP EVENT TRIGGER IF EXISTS test_evt"},
	}

	for _, tc := range dropSQL {
		t.Run(tc.name, func(t *testing.T) {
			stmt := parseOne(t, tc.sql)
			err := c.ProcessUtility(stmt)
			if err != nil {
				t.Errorf("expected no error for %s, got: %v", tc.name, err)
			}
		})
	}
}
