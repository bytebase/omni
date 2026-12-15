package parser

import (
	"testing"

	"github.com/bytebase/omni/doris/ast"
)

// ---------------------------------------------------------------------------
// CREATE ROUTINE LOAD
// ---------------------------------------------------------------------------

func TestCreateRoutineLoad_MinimalKafka(t *testing.T) {
	sql := `CREATE ROUTINE LOAD mydb.job1 ON tbl1
FROM KAFKA (
    "kafka_broker_list" = "broker1:9092",
    "kafka_topic" = "my_topic"
)`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	if len(file.Stmts) != 1 {
		t.Fatalf("expected 1 stmt, got %d", len(file.Stmts))
	}
	stmt, ok := file.Stmts[0].(*ast.CreateRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.CreateRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.Name == nil || stmt.Name.String() != "mydb.job1" {
		t.Errorf("Name = %v, want mydb.job1", stmt.Name)
	}
	if stmt.OnTable == nil || stmt.OnTable.String() != "tbl1" {
		t.Errorf("OnTable = %v, want tbl1", stmt.OnTable)
	}
	if stmt.DataSourceType != "KAFKA" {
		t.Errorf("DataSourceType = %q, want KAFKA", stmt.DataSourceType)
	}
	if len(stmt.DataSourceProperties) != 2 {
		t.Errorf("DataSourceProperties count = %d, want 2", len(stmt.DataSourceProperties))
	}
}

func TestCreateRoutineLoad_WithProperties(t *testing.T) {
	sql := `CREATE ROUTINE LOAD job2 ON tbl2
PROPERTIES (
    "desired_concurrent_number" = "3",
    "max_error_number" = "1000"
)
FROM KAFKA (
    "kafka_broker_list" = "broker1:9092",
    "kafka_topic" = "topic2"
)`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.CreateRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.CreateRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if len(stmt.JobProperties) != 2 {
		t.Errorf("JobProperties count = %d, want 2", len(stmt.JobProperties))
	}
	if stmt.JobProperties[0].Key != "desired_concurrent_number" {
		t.Errorf("JobProperties[0].Key = %q, want desired_concurrent_number", stmt.JobProperties[0].Key)
	}
	if stmt.DataSourceType != "KAFKA" {
		t.Errorf("DataSourceType = %q, want KAFKA", stmt.DataSourceType)
	}
}

func TestCreateRoutineLoad_WithComment(t *testing.T) {
	sql := `CREATE ROUTINE LOAD job3 ON tbl3
FROM KAFKA (
    "kafka_broker_list" = "broker1:9092",
    "kafka_topic" = "t"
)
COMMENT "this is a test job"`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.CreateRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.CreateRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.Comment != "this is a test job" {
		t.Errorf("Comment = %q, want %q", stmt.Comment, "this is a test job")
	}
}

func TestCreateRoutineLoad_Tag(t *testing.T) {
	sql := `CREATE ROUTINE LOAD job4 ON tbl4 FROM KAFKA ("kafka_broker_list"="b:9092", "kafka_topic"="t")`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	if _, ok := file.Stmts[0].(*ast.CreateRoutineLoadStmt); !ok {
		t.Errorf("node type = %T, want *CreateRoutineLoadStmt", file.Stmts[0])
	}
}

func TestCreateRoutineLoad_S3Source(t *testing.T) {
	sql := `CREATE ROUTINE LOAD job5 ON tbl5
FROM S3 (
    "s3_bucket" = "mybucket",
    "s3_region" = "us-east-1"
)`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.CreateRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.CreateRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.DataSourceType != "S3" {
		t.Errorf("DataSourceType = %q, want S3", stmt.DataSourceType)
	}
}

// ---------------------------------------------------------------------------
// ALTER ROUTINE LOAD
// ---------------------------------------------------------------------------

func TestAlterRoutineLoad_PropertiesOnly(t *testing.T) {
	sql := `ALTER ROUTINE LOAD FOR mydb.job1
PROPERTIES (
    "desired_concurrent_number" = "5"
)`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.AlterRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.AlterRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.Name == nil || stmt.Name.String() != "mydb.job1" {
		t.Errorf("Name = %v, want mydb.job1", stmt.Name)
	}
	if len(stmt.Properties) != 1 {
		t.Errorf("Properties count = %d, want 1", len(stmt.Properties))
	}
}

func TestAlterRoutineLoad_WithKafka(t *testing.T) {
	sql := `ALTER ROUTINE LOAD FOR job1
FROM KAFKA (
    "kafka_partitions" = "0,1,2",
    "kafka_offsets" = "100,200,300"
)`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.AlterRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.AlterRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.DataSourceType != "KAFKA" {
		t.Errorf("DataSourceType = %q, want KAFKA", stmt.DataSourceType)
	}
	if len(stmt.DataSourceProperties) != 2 {
		t.Errorf("DataSourceProperties count = %d, want 2", len(stmt.DataSourceProperties))
	}
}

func TestAlterRoutineLoad_Tag(t *testing.T) {
	sql := `ALTER ROUTINE LOAD FOR job1 PROPERTIES ("max_error_number"="100")`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	if _, ok := file.Stmts[0].(*ast.AlterRoutineLoadStmt); !ok {
		t.Errorf("node type = %T, want *AlterRoutineLoadStmt", file.Stmts[0])
	}
}

// ---------------------------------------------------------------------------
// PAUSE ROUTINE LOAD
// ---------------------------------------------------------------------------

func TestPauseRoutineLoad_Basic(t *testing.T) {
	sql := `PAUSE ROUTINE LOAD FOR mydb.job1`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.PauseRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.PauseRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.Name == nil || stmt.Name.String() != "mydb.job1" {
		t.Errorf("Name = %v, want mydb.job1", stmt.Name)
	}
	if stmt.All {
		t.Error("All should be false")
	}
}

func TestPauseRoutineLoad_All(t *testing.T) {
	sql := `PAUSE ALL ROUTINE LOAD FOR mydb`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.PauseRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.PauseRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if !stmt.All {
		t.Error("All should be true")
	}
	if stmt.For != "mydb" {
		t.Errorf("For = %q, want mydb", stmt.For)
	}
}

func TestPauseRoutineLoad_AllNoFor(t *testing.T) {
	sql := `PAUSE ALL ROUTINE LOAD`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.PauseRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.PauseRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if !stmt.All {
		t.Error("All should be true")
	}
	if stmt.For != "" {
		t.Errorf("For = %q, want empty", stmt.For)
	}
}

func TestPauseRoutineLoad_Tag(t *testing.T) {
	sql := `PAUSE ROUTINE LOAD FOR job1`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	if _, ok := file.Stmts[0].(*ast.PauseRoutineLoadStmt); !ok {
		t.Errorf("node type = %T, want *PauseRoutineLoadStmt", file.Stmts[0])
	}
}

// ---------------------------------------------------------------------------
// RESUME ROUTINE LOAD
// ---------------------------------------------------------------------------

func TestResumeRoutineLoad_Basic(t *testing.T) {
	sql := `RESUME ROUTINE LOAD FOR mydb.job1`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.ResumeRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.ResumeRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.Name == nil || stmt.Name.String() != "mydb.job1" {
		t.Errorf("Name = %v, want mydb.job1", stmt.Name)
	}
	if stmt.All {
		t.Error("All should be false")
	}
}

func TestResumeRoutineLoad_All(t *testing.T) {
	sql := `RESUME ALL ROUTINE LOAD FOR mydb`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.ResumeRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.ResumeRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if !stmt.All {
		t.Error("All should be true")
	}
	if stmt.For != "mydb" {
		t.Errorf("For = %q, want mydb", stmt.For)
	}
}

func TestResumeRoutineLoad_Tag(t *testing.T) {
	sql := `RESUME ROUTINE LOAD FOR job1`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	if _, ok := file.Stmts[0].(*ast.ResumeRoutineLoadStmt); !ok {
		t.Errorf("node type = %T, want *ResumeRoutineLoadStmt", file.Stmts[0])
	}
}

// ---------------------------------------------------------------------------
// STOP ROUTINE LOAD
// ---------------------------------------------------------------------------

func TestStopRoutineLoad_Basic(t *testing.T) {
	sql := `STOP ROUTINE LOAD FOR mydb.job1`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.StopRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.StopRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.Name == nil || stmt.Name.String() != "mydb.job1" {
		t.Errorf("Name = %v, want mydb.job1", stmt.Name)
	}
}

func TestStopRoutineLoad_UnqualifiedName(t *testing.T) {
	sql := `STOP ROUTINE LOAD FOR job1`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.StopRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.StopRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.Name == nil || stmt.Name.String() != "job1" {
		t.Errorf("Name = %v, want job1", stmt.Name)
	}
}

func TestStopRoutineLoad_Tag(t *testing.T) {
	sql := `STOP ROUTINE LOAD FOR job1`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	if _, ok := file.Stmts[0].(*ast.StopRoutineLoadStmt); !ok {
		t.Errorf("node type = %T, want *StopRoutineLoadStmt", file.Stmts[0])
	}
}

// ---------------------------------------------------------------------------
// SHOW ROUTINE LOAD
// ---------------------------------------------------------------------------

func TestShowRoutineLoad_Bare(t *testing.T) {
	sql := `SHOW ROUTINE LOAD`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.ShowRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.ShowRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.All {
		t.Error("All should be false")
	}
	if stmt.Name != nil {
		t.Errorf("Name should be nil, got %v", stmt.Name)
	}
}

func TestShowRoutineLoad_ForName(t *testing.T) {
	sql := `SHOW ROUTINE LOAD FOR mydb.job1`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.ShowRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.ShowRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.Name == nil || stmt.Name.String() != "mydb.job1" {
		t.Errorf("Name = %v, want mydb.job1", stmt.Name)
	}
}

func TestShowRoutineLoad_All(t *testing.T) {
	sql := `SHOW ALL ROUTINE LOAD`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.ShowRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.ShowRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if !stmt.All {
		t.Error("All should be true")
	}
}

func TestShowRoutineLoad_Like(t *testing.T) {
	sql := `SHOW ROUTINE LOAD LIKE 'job%'`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.ShowRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.ShowRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.Like != "job%" {
		t.Errorf("Like = %q, want job%%", stmt.Like)
	}
}

func TestShowRoutineLoad_FromDB(t *testing.T) {
	// Doris has no FROM here (DorisParser.g4:391): best effort reads it.
	sql := `SHOW ROUTINE LOAD FROM mydb`
	r := ParseBestEffort(sql)
	file, errs := r.File, r.Errors
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.ShowRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.ShowRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.From != "mydb" {
		t.Errorf("From = %q, want mydb", stmt.From)
	}
}

func TestShowRoutineLoad_Tag(t *testing.T) {
	sql := `SHOW ROUTINE LOAD FOR job1`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	if _, ok := file.Stmts[0].(*ast.ShowRoutineLoadStmt); !ok {
		t.Errorf("node type = %T, want *ShowRoutineLoadStmt", file.Stmts[0])
	}
}

// ---------------------------------------------------------------------------
// SHOW ROUTINE LOAD TASK
// ---------------------------------------------------------------------------

func TestShowRoutineLoadTask_FromDB(t *testing.T) {
	sql := `SHOW ROUTINE LOAD TASK FROM mydb WHERE JobName = "job1"`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.ShowRoutineLoadTaskStmt)
	if !ok {
		t.Fatalf("expected *ast.ShowRoutineLoadTaskStmt, got %T", file.Stmts[0])
	}
	if stmt.From != "mydb" {
		t.Errorf("From = %q, want mydb", stmt.From)
	}
	if stmt.Where == nil {
		t.Error("Where should not be nil")
	}
}

// TestShowRoutineLoadTask_Like reads wildWhere's LIKE form
// (DorisParser.g4:392), which Doris 3.1.4 accepts.
func TestShowRoutineLoadTask_Like(t *testing.T) {
	file, errs := parseForTest(`SHOW ROUTINE LOAD TASK IN mydb LIKE 'job%'`)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.ShowRoutineLoadTaskStmt)
	if !ok {
		t.Fatalf("expected *ast.ShowRoutineLoadTaskStmt, got %T", file.Stmts[0])
	}
	if stmt.From != "mydb" || stmt.Like != "job%" || stmt.Where != nil {
		t.Errorf("From, Like, Where = %q, %q, %v; want mydb, job%%, nil", stmt.From, stmt.Like, stmt.Where)
	}
}

func TestShowRoutineLoadTask_Tag(t *testing.T) {
	sql := `SHOW ROUTINE LOAD TASK FROM mydb WHERE JobName = "job1"`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	if _, ok := file.Stmts[0].(*ast.ShowRoutineLoadTaskStmt); !ok {
		t.Errorf("node type = %T, want *ShowRoutineLoadTaskStmt", file.Stmts[0])
	}
}

// ---------------------------------------------------------------------------
// SYNC
// ---------------------------------------------------------------------------

func TestSync_Basic(t *testing.T) {
	sql := `SYNC`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	if len(file.Stmts) != 1 {
		t.Fatalf("expected 1 stmt, got %d", len(file.Stmts))
	}
	_, ok := file.Stmts[0].(*ast.SyncStmt)
	if !ok {
		t.Fatalf("expected *ast.SyncStmt, got %T", file.Stmts[0])
	}
}

func TestSync_Tag(t *testing.T) {
	sql := `SYNC`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	if _, ok := file.Stmts[0].(*ast.SyncStmt); !ok {
		t.Errorf("node type = %T, want *SyncStmt", file.Stmts[0])
	}
}

// ---------------------------------------------------------------------------
// Legacy corpus: the single test case from routine_load.sql
// ---------------------------------------------------------------------------

func TestShowCreateRoutineLoad_LegacyCorpus(t *testing.T) {
	// From doris/parser/testdata/legacy/regression/routine_load.sql
	sql := `show create routine load for uDA6TB9nkmLWHYWLFCdCP6XrykhxxNa4gXA9yxZJU0`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	// This parses as SHOW ROUTINE LOAD FOR <name> — job name is the long identifier
	stmt, ok := file.Stmts[0].(*ast.ShowRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.ShowRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if stmt.Name == nil {
		t.Fatal("Name should not be nil")
	}
}

// TestRoutineLoadGrammar holds CREATE ROUTINE LOAD to what both of Doris's
// parsers take; testdata/compat.tsv judged the near misses.
func TestRoutineLoadGrammar(t *testing.T) {
	cases := []struct {
		sql string
		ok  bool
	}{
		{"CREATE ROUTINE LOAD a FROM KAFKA ('k' = 'v')", true},
		{"CREATE ROUTINE LOAD db.j ON t WITH MERGE COLUMNS TERMINATED BY ',', COLUMNS (a, b = a + 1, (c)), PRECEDING FILTER a > 0, WHERE a > 1, DELETE ON b = 1, ORDER BY a, PARTITION (p) PROPERTIES ('k' = 'v') FROM KAFKA ('k' = 'v') COMMENT 'c'", true},
		{"CREATE ROUTINE LOAD a COLUMNS ((a)) FROM KAFKA ('k' = 'v')", false},
		{"CREATE ROUTINE LOAD a ON a zzz FROM KAFKA ('k' = 'v')", false},
		{"CREATE ROUTINE LOAD a ON a FROM KAFKA", false},
		{"CREATE ROUTINE LOAD a ON a FROM KAFKA (k = 'v')", false},
		{"SHOW ROUTINE LOAD TASK IN d WHERE JobName = 'j'", true},
	}
	for _, c := range cases {
		_, err := Parse(c.sql)
		if (err == nil) != c.ok {
			t.Errorf("Parse(%q): err = %v, want accepted=%v", c.sql, err, c.ok)
		}
	}
}

// TestCreateRoutineLoad_QuotedName: a quoted part holding a dot stays one
// part of the job's name.
func TestCreateRoutineLoad_QuotedName(t *testing.T) {
	file, errs := parseForTest("CREATE ROUTINE LOAD `db.name`.`job.name` ON t FROM KAFKA ('k' = 'v')")
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt := file.Stmts[0].(*ast.CreateRoutineLoadStmt)
	if len(stmt.Name.Parts) != 2 || stmt.Name.Parts[0] != "db.name" || stmt.Name.Parts[1] != "job.name" {
		t.Errorf("Name.Parts = %q", stmt.Name.Parts)
	}
}

// TestLoadPropertyStatements: Doris's grammar also derives the load properties
// as statements of their own (DorisParser.g4:389-393), which the CUP parser's
// import_*_stmt take too (DorisLegacyParser.g4:48-83).
func TestLoadPropertyStatements(t *testing.T) {
	tests := []struct {
		sql  string
		kind string
	}{
		{"ORDER BY a", "SEQUENCE"},
		{"COLUMNS(a)", "COLUMNS"},
		{"PRECEDING FILTER CURRENT_DATE", "PRECEDING FILTER"},
		{"WHERE CURRENT_DATE", "WHERE"},
		{"DELETE ON CURRENT_DATE", "DELETE ON"},
	}
	for _, tc := range tests {
		stmt, ok := parseOne(t, tc.sql).(*ast.LoadPropertyStmt)
		if !ok {
			t.Fatalf("Parse(%q): want *ast.LoadPropertyStmt", tc.sql)
		}
		if stmt.Kind != tc.kind {
			t.Errorf("Parse(%q): Kind = %q, want %q", tc.sql, stmt.Kind, tc.kind)
		}
		if stmt.Text != tc.sql {
			t.Errorf("Parse(%q): Text = %q, want the clause as written", tc.sql, stmt.Text)
		}
	}
}

// The clause keeps the nodes it read, so a subquery in one is a read a consumer
// can see.
func TestLoadPropertyStmtKeepsExpressions(t *testing.T) {
	stmt := parseOne(t, "WHERE 1 IN (SELECT id FROM secret)").(*ast.LoadPropertyStmt)
	if stmt.Expr == nil {
		t.Fatal("Expr is nil, want the WHERE expression")
	}
	var subqueries int
	ast.Inspect(stmt, func(n ast.Node) bool {
		if _, ok := n.(*ast.SubqueryExpr); ok {
			subqueries++
		}
		return true
	})
	if subqueries == 0 {
		t.Error("the WHERE expression carries no subquery node")
	}

	stmt = parseOne(t, "COLUMNS(a = (SELECT id FROM secret))").(*ast.LoadPropertyStmt)
	if len(stmt.Columns) != 1 || stmt.Columns[0].Expr == nil {
		t.Fatalf("Columns = %+v, want one column with an expression", stmt.Columns)
	}
}

// The statement alternative is importColumnsStatement, which always states its
// list: COLUMNS TERMINATED BY is a load property of LOAD and CREATE ROUTINE
// LOAD only.
func TestLoadPropertyColumnsNeedsList(t *testing.T) {
	if _, err := Parse("COLUMNS TERMINATED BY ','"); err == nil {
		t.Error("Parse(COLUMNS TERMINATED BY ',') succeeded, want a syntax error")
	}
}

func TestShowRoutineLoad_Where(t *testing.T) {
	sql := `SHOW ALL ROUTINE LOAD WHERE State = 'RUNNING'`
	file, errs := parseForTest(sql)
	if len(errs) != 0 {
		t.Fatalf("Parse errors: %v", errs)
	}
	stmt, ok := file.Stmts[0].(*ast.ShowRoutineLoadStmt)
	if !ok {
		t.Fatalf("expected *ast.ShowRoutineLoadStmt, got %T", file.Stmts[0])
	}
	if !stmt.All || stmt.Where == nil {
		t.Errorf("All = %v, Where = %v; want ALL and a WHERE", stmt.All, stmt.Where)
	}
}
