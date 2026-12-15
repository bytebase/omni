package parser

import (
	"reflect"
	"testing"

	"github.com/bytebase/omni/starrocks/ast"
)

// ---------------------------------------------------------------------------
// DESCRIBE / DESC
// ---------------------------------------------------------------------------

func TestDescribeTable(t *testing.T) {
	file, errs := parseForTest("DESC test_table")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n, ok := file.Stmts[0].(*ast.DescribeStmt)
	if !ok {
		t.Fatalf("expected *ast.DescribeStmt, got %T", file.Stmts[0])
	}
	if n.Target == nil || n.Target.Parts[0] != "test_table" {
		t.Errorf("Target = %v, want test_table", n.Target)
	}
	if n.Full {
		t.Error("Full should be false")
	}
}

func TestDescribeKeyword(t *testing.T) {
	file, errs := parseForTest("DESCRIBE test_table")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.DescribeStmt)
	if n.Target == nil || n.Target.Parts[0] != "test_table" {
		t.Errorf("Target = %v, want test_table", n.Target)
	}
}

func TestDescribeFullTable(t *testing.T) {
	file, errs := parseForTest("DESCRIBE FULL test_table")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.DescribeStmt)
	if !n.Full {
		t.Error("Full should be true")
	}
}

func TestDescribeAllVerbose(t *testing.T) {
	file, errs := parseForTest("DESCRIBE test_table ALL VERBOSE")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.DescribeStmt)
	if !n.AllVerbose {
		t.Error("AllVerbose should be true")
	}
}

func TestDescribeLocValid(t *testing.T) {
	file, errs := parseForTest("DESC t")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.DescribeStmt)
	if !n.Loc.IsValid() {
		t.Error("DescribeStmt.Loc should be valid")
	}
}

// ---------------------------------------------------------------------------
// EXPLAIN
// ---------------------------------------------------------------------------

func TestExplainSelect(t *testing.T) {
	file, errs := parseForTest("EXPLAIN SELECT 1")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n, ok := file.Stmts[0].(*ast.ExplainStmt)
	if !ok {
		t.Fatalf("expected *ast.ExplainStmt, got %T", file.Stmts[0])
	}
	if n.Type != "" {
		t.Errorf("Type = %q, want empty", n.Type)
	}
	if n.Query == nil {
		t.Error("Query should not be nil")
	}
}

func TestExplainVerbose(t *testing.T) {
	file, errs := parseForTest("EXPLAIN VERBOSE SELECT 1")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.ExplainStmt)
	if n.Type != "VERBOSE" {
		t.Errorf("Type = %q, want VERBOSE", n.Type)
	}
}

// TestExplainModifiers covers the EXPLAIN modifier set StarRocks actually has.
// A 3.4.10 container accepts exactly these five and rejects the eleven Doris
// spellings in TestExplainRejectsDorisModifiers; the container-backed parity
// cases live in TestStarRocksExplainModifiers.
func TestExplainModifiers(t *testing.T) {
	for _, want := range []string{"ANALYZE", "VERBOSE", "LOGICAL", "COSTS", "SCHEDULER"} {
		file, errs := parseForTest("EXPLAIN " + want + " SELECT 1 FROM t")
		if len(errs) != 0 {
			t.Errorf("EXPLAIN %s: unexpected errors: %v", want, errs)
			continue
		}
		n, ok := file.Stmts[0].(*ast.ExplainStmt)
		if !ok {
			t.Errorf("EXPLAIN %s: got %T, want *ast.ExplainStmt", want, file.Stmts[0])
			continue
		}
		if n.Type != want {
			t.Errorf("EXPLAIN %s: Type = %q, want %q", want, n.Type, want)
		}
		if n.Query == nil {
			t.Errorf("EXPLAIN %s: Query is nil", want)
		}
	}
}

// TestCostsStaysAnIdentifier guards the cost of adding COSTS to the keyword table
// for the EXPLAIN modifier above. IsReserved is `kind >= 700 &&
// !nonReservedKeywords[kind]`, so a newly registered keyword is reserved by default
// and stops being usable as a bare identifier. StarRocks lists COSTS in its
// nonReserved rule and a 3.4.10 container accepts every statement below, so the
// token needs the non-reserved entry as well as the keyword entry.
func TestCostsStaysAnIdentifier(t *testing.T) {
	for _, sql := range []string{
		"SELECT costs FROM t",
		"SELECT 1 AS costs",
		"CREATE TABLE costs (a INT) DISTRIBUTED BY HASH(a) BUCKETS 1",
		"SELECT t.costs FROM t",
	} {
		if _, errs := parseForTest(sql); len(errs) != 0 {
			t.Errorf("%s: unexpected errors: %v", sql, errs)
		}
	}
}

// TestDorisExplainWordsAreIdentifiers: the Doris modifiers that EXPLAIN no
// longer takes are not keywords in StarRocks at all -- only PLAN is a token
// there, and a non-reserved one -- and a 3.4.10 container takes each as a
// column, an alias and a table name. DUMP was the one still reserved here, so
// those statements failed. The words stay in the keyword table, non-reserved:
// as plain identifiers they would also start to parse where this parser takes
// any bare identifier, as a type name or an interval unit, and CAST(1 AS dump)
// is an engine reject.
func TestDorisExplainWordsAreIdentifiers(t *testing.T) {
	for _, w := range []string{
		"graph", "parsed", "analyzed", "rewritten", "plan", "process",
		"physical", "memo", "shape", "dump", "optimized",
	} {
		for _, sql := range []string{
			"SELECT " + w + " FROM t",
			"SELECT 1 AS " + w,
			"SELECT 1 " + w,
			"CREATE TABLE " + w + " (a INT) DISTRIBUTED BY HASH(a) BUCKETS 1",
			"SELECT " + w + ".a FROM t " + w,
		} {
			if _, errs := parseForTest(sql); len(errs) != 0 {
				t.Errorf("%s: unexpected errors: %v", sql, errs)
			}
		}
		if _, errs := parseForTest("SELECT CAST(1 AS " + w + ")"); len(errs) == 0 {
			t.Errorf("SELECT CAST(1 AS %s) parsed; StarRocks has no such type", w)
		}
	}
}

// TestExplainRejectsDorisModifiers is the half that keeps the fork honest. These
// spellings are Doris's, not StarRocks's, and this parser accepted them only
// because it inherited Doris's modifier list. Without this test the list drifts
// back toward the sibling grammar, which is how it came to be wrong.
func TestExplainRejectsDorisModifiers(t *testing.T) {
	for _, m := range []string{
		"GRAPH", "PARSED", "ANALYZED", "REWRITTEN", "PLAN", "PLAN PROCESS",
		"PHYSICAL", "MEMO", "SHAPE", "DUMP", "OPTIMIZED",
	} {
		if _, errs := parseForTest("EXPLAIN " + m + " SELECT 1 FROM t"); len(errs) == 0 {
			t.Errorf("EXPLAIN %s parsed, want rejected: StarRocks has no such modifier", m)
		}
	}
}

// TestExplainModifiersWithDesc: explainDesc (StarRocks.g4:2580) shares DESC
// and DESCRIBE with descTableStatement, so both verbs take the same plan
// modifiers EXPLAIN does.
func TestExplainModifiersWithDesc(t *testing.T) {
	for _, verb := range []string{"DESC", "DESCRIBE"} {
		for _, modifier := range []string{"", "ANALYZE", "VERBOSE", "LOGICAL", "COSTS", "SCHEDULER"} {
			sql := verb + " " + modifier + " SELECT 1 FROM t"
			file, errs := parseForTest(sql)
			if len(errs) != 0 {
				t.Errorf("%s: unexpected errors: %v", sql, errs)
				continue
			}
			n, ok := file.Stmts[0].(*ast.ExplainStmt)
			if !ok {
				t.Errorf("%s: got %T, want *ast.ExplainStmt", sql, file.Stmts[0])
				continue
			}
			if n.Type != modifier {
				t.Errorf("%s: Type = %q, want %q", sql, n.Type, modifier)
			}
		}
	}
}

// StarRocks refuses ANALYZE over UPDATE and DELETE, while the plan-only
// levels stay readable over them.
func TestExplainAnalyzeRejectsUpdateAndDelete(t *testing.T) {
	for _, sql := range []string{
		"EXPLAIN ANALYZE UPDATE t SET c = 1",
		"DESC ANALYZE DELETE FROM t",
		"DESCRIBE ANALYZE UPDATE t SET c = 1",
	} {
		if _, errs := parseForTest(sql); len(errs) == 0 {
			t.Errorf("%q parsed, want rejected", sql)
		}
	}
	for _, sql := range []string{
		"EXPLAIN VERBOSE UPDATE t SET c = 1",
		"DESC ANALYZE SELECT 1",
	} {
		if _, errs := parseForTest(sql); len(errs) != 0 {
			t.Errorf("%q: unexpected errors: %v", sql, errs)
		}
	}
}

// explainDesc prefixes queryStatement, INSERT, UPDATE and DELETE only.
func TestExplainRejectsNonQueryStatements(t *testing.T) {
	for _, sql := range []string{
		"EXPLAIN DROP TABLE t",
		"EXPLAIN CACHE SELECT a FROM t",
		"EXPLAIN SUBMIT TASK AS INSERT INTO t SELECT 1",
		"EXPLAIN DROP TASK t",
		"EXPLAIN ALTER LOAD FOR t",
		"EXPLAIN UPDATE t SET a = 1 INTO OUTFILE 'x'",
		"DESC DELETE FROM t INTO OUTFILE 'x'",
		"EXPLAIN SELECT 1 INTO OUTFILE 'a' INTO OUTFILE 'b'",
	} {
		if _, errs := parseForTest(sql); len(errs) == 0 {
			t.Errorf("%q parsed, want rejected", sql)
		}
	}
}

// TestDescPlansDML: insertStatement, updateStatement and deleteStatement each
// take explainDesc? (StarRocks.g4:1183,1201,1205).
func TestDescPlansDML(t *testing.T) {
	for _, sql := range []string{
		"DESC INSERT a SELECT CURRENT_USER",
		"DESCRIBE INSERT a SELECT CURRENT_USER",
	} {
		if _, errs := parseForTest(sql); len(errs) == 0 {
			t.Errorf("%q parsed, want rejected: insertStatement requires INTO or OVERWRITE", sql)
		}
	}
	for _, sql := range []string{
		"DESC INSERT INTO a SELECT CURRENT_USER",
		"DESCRIBE UPDATE a SET a = CURRENT_USER",
		"DESC DELETE FROM a",
	} {
		file, errs := parseForTest(sql)
		if len(errs) != 0 {
			t.Errorf("%s: unexpected errors: %v", sql, errs)
			continue
		}
		if _, ok := file.Stmts[0].(*ast.ExplainStmt); !ok {
			t.Errorf("%s: got %T, want *ast.ExplainStmt", sql, file.Stmts[0])
		}
	}
}

// ---------------------------------------------------------------------------
// USE
// ---------------------------------------------------------------------------

func TestUseDatabase(t *testing.T) {
	file, errs := parseForTest("USE demo")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n, ok := file.Stmts[0].(*ast.UseStmt)
	if !ok {
		t.Fatalf("expected *ast.UseStmt, got %T", file.Stmts[0])
	}
	if n.Database != "demo" {
		t.Errorf("Database = %q, want demo", n.Database)
	}
	if n.Catalog != "" {
		t.Errorf("Catalog = %q, want empty", n.Catalog)
	}
}

func TestUseCatalogDB(t *testing.T) {
	file, errs := parseForTest("USE hms_catalog.demo")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.UseStmt)
	if n.Catalog != "hms_catalog" {
		t.Errorf("Catalog = %q, want hms_catalog", n.Catalog)
	}
	if n.Database != "demo" {
		t.Errorf("Database = %q, want demo", n.Database)
	}
}

func TestUseCatalogDatabase(t *testing.T) {
	file, errs := parseForTest("USE catalog.mydb")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.UseStmt)
	if n.Catalog != "catalog" || n.Database != "mydb" {
		t.Errorf("Catalog = %q Database = %q, want catalog/mydb", n.Catalog, n.Database)
	}
}

func TestUseLocValid(t *testing.T) {
	file, errs := parseForTest("USE demo")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.UseStmt)
	if !n.Loc.IsValid() {
		t.Error("UseStmt.Loc should be valid")
	}
}

// ---------------------------------------------------------------------------
// SET (generic variable assignment)
// ---------------------------------------------------------------------------

func TestSetVariable(t *testing.T) {
	file, errs := parseForTest(`SET time_zone = "Asia/Shanghai"`)
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n, ok := file.Stmts[0].(*ast.SetStmt)
	if !ok {
		t.Fatalf("expected *ast.SetStmt, got %T", file.Stmts[0])
	}
	if n.Type != "VARIABLE" {
		t.Errorf("Type = %q, want VARIABLE", n.Type)
	}
	if len(n.Items) != 1 {
		t.Fatalf("Items count = %d, want 1", len(n.Items))
	}
	if n.Items[0].Name != "time_zone" {
		t.Errorf("Name = %q, want time_zone", n.Items[0].Name)
	}
}

func TestSetGlobalVariable(t *testing.T) {
	file, errs := parseForTest("SET GLOBAL exec_mem_limit = 137438953472")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.SetStmt)
	if len(n.Items) != 1 {
		t.Fatalf("Items count = %d, want 1", len(n.Items))
	}
	item := n.Items[0]
	if item.Scope != "GLOBAL" {
		t.Errorf("Scope = %q, want GLOBAL", item.Scope)
	}
	if item.Name != "exec_mem_limit" {
		t.Errorf("Name = %q, want exec_mem_limit", item.Name)
	}
}

func TestSetDoubleAtVariable(t *testing.T) {
	file, errs := parseForTest("SET @@exec_mem_limit = 137438953472")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.SetStmt)
	if len(n.Items) != 1 {
		t.Fatalf("Items count = %d, want 1", len(n.Items))
	}
	item := n.Items[0]
	if item.Name != "exec_mem_limit" {
		t.Errorf("Name = %q, want exec_mem_limit", item.Name)
	}
}

func TestSetNames(t *testing.T) {
	file, errs := parseForTest("SET NAMES 'utf8'")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.SetStmt)
	if n.Type != "NAMES" {
		t.Errorf("Type = %q, want NAMES", n.Type)
	}
	if len(n.Items) != 1 || n.Items[0].Raw != "utf8" {
		t.Errorf("Items[0].Raw = %q, want utf8", n.Items[0].Raw)
	}
}

func TestSetCharset(t *testing.T) {
	file, errs := parseForTest("SET CHARSET 'utf8mb4'")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.SetStmt)
	if n.Type != "CHARSET" {
		t.Errorf("Type = %q, want CHARSET", n.Type)
	}
}

func TestSetTransaction(t *testing.T) {
	file, errs := parseForTest("SET TRANSACTION READ ONLY")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.SetStmt)
	if n.Type != "TRANSACTION" {
		t.Errorf("Type = %q, want TRANSACTION", n.Type)
	}
}

func TestSetLocValid(t *testing.T) {
	file, errs := parseForTest("SET x = 1")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.SetStmt)
	if !n.Loc.IsValid() {
		t.Error("SetStmt.Loc should be valid")
	}
}

// ---------------------------------------------------------------------------
// UNSET
// ---------------------------------------------------------------------------

// UNSET came with the doris fork; StarRocks.g4 has no UNSET statement.
func TestUnsetRejected(t *testing.T) {
	for _, sql := range []string{
		"UNSET VARIABLE myvar",
		"UNSET GLOBAL VARIABLE ALL",
		"UNSET DEFAULT STORAGE VAULT",
		"UNSET TABLES",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("Parse(%q): got nil error, want a syntax error", sql)
		}
	}
}

// ---------------------------------------------------------------------------
// HELP
// ---------------------------------------------------------------------------

func TestHelp(t *testing.T) {
	file, errs := parseForTest("HELP 'SELECT'")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n, ok := file.Stmts[0].(*ast.HelpStmt)
	if !ok {
		t.Fatalf("expected *ast.HelpStmt, got %T", file.Stmts[0])
	}
	if n.Mask != "SELECT" {
		t.Errorf("Mask = %q, want SELECT", n.Mask)
	}
}

func TestHelpIdentifier(t *testing.T) {
	file, errs := parseForTest("HELP contents")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.HelpStmt)
	if n.Mask != "contents" {
		t.Errorf("Mask = %q, want contents", n.Mask)
	}
}

func TestHelpLocValid(t *testing.T) {
	file, errs := parseForTest("HELP 'x'")
	if len(errs) != 0 {
		t.Fatalf("unexpected errors: %v", errs)
	}
	n := file.Stmts[0].(*ast.HelpStmt)
	if !n.Loc.IsValid() {
		t.Error("HelpStmt.Loc should be valid")
	}
}

// ---------------------------------------------------------------------------
// Node type checks
// ---------------------------------------------------------------------------

func TestUtilityNodeType(t *testing.T) {
	tests := []struct {
		input string
		want  reflect.Type
	}{
		{"SHOW TABLES", reflect.TypeFor[*ast.ShowStmt]()},
		{"DESC t", reflect.TypeFor[*ast.DescribeStmt]()},
		{"DESCRIBE t", reflect.TypeFor[*ast.DescribeStmt]()},
		{"EXPLAIN SELECT 1", reflect.TypeFor[*ast.ExplainStmt]()},
		{"USE db", reflect.TypeFor[*ast.UseStmt]()},
		{"SET x = 1", reflect.TypeFor[*ast.SetStmt]()},
		{"HELP 'x'", reflect.TypeFor[*ast.HelpStmt]()},
	}
	for _, tt := range tests {
		file, errs := parseForTest(tt.input)
		if len(errs) != 0 {
			t.Errorf("parseForTest(%q) errors: %v", tt.input, errs)
			continue
		}
		if len(file.Stmts) == 0 {
			t.Errorf("parseForTest(%q): no stmts", tt.input)
			continue
		}
		if got := reflect.TypeOf(file.Stmts[0]); got != tt.want {
			t.Errorf("parseForTest(%q): node type = %v, want %v", tt.input, got, tt.want)
		}
	}
}
