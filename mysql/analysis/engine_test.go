package analysis

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/mysql/internal/testcontainer"
)

func TestEngineSplitAndParse(t *testing.T) {
	script := "SELECT 1;\n-- lead\nSELECT 2;\n;/*! */"
	segments := Engine.Split(script)
	if len(segments) != 4 || segments[0].Text != "SELECT 1;" || segments[1].Text != "\n-- lead\nSELECT 2;" || !segments[2].Empty || segments[3].Text != "/*! */" || segments[3].Empty {
		t.Fatalf("Split = %+v", segments)
	}
	for _, s := range segments {
		if script[s.Start:s.End] != s.Text {
			t.Fatalf("segment %+v does not tile the script", s)
		}
	}
	if segments := Engine.Split(""); segments != nil {
		t.Fatalf("Split(\"\") = %#v", segments)
	}

	parsed, err := Engine.Parse(script)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 2 || parsed[1].Text != "\n-- lead\nSELECT 2;" {
		t.Fatalf("Parse kept %d statements: %+v", len(parsed), parsed)
	}
	if _, ok := parsed[0].Node.(*ast.SelectStmt); !ok {
		t.Fatalf("node = %T", parsed[0].Node)
	}
	if parsed, err := Engine.Parse(";"); err != nil || parsed != nil {
		t.Fatalf("Parse(;) = %#v, %v", parsed, err)
	}
}

func TestEngineParseFollowsSQLMode(t *testing.T) {
	parsed, err := Engine.Parse(`SET sql_mode = 'ANSI_QUOTES'; CREATE TABLE "t" (a INT);`)
	if err != nil {
		t.Fatal(err)
	}
	if create, ok := parsed[1].Node.(*ast.CreateTableStmt); !ok || create.Table.Name != "t" {
		t.Fatalf("node = %#v", parsed[1].Node)
	}
	_, err = Engine.Parse("SET sql_mode = 'ANSI_QUOTES';\nSET sql_mode = DEFAULT;\nCREATE TABLE \"t\" (a INT);")
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) || syntaxErr.Position != (analysis.Position{Line: 3, Column: 14}) {
		t.Fatalf("err = %v", err)
	}
}

func TestEngineParseErrorShiftsTheFirstLinesColumn(t *testing.T) {
	_, err := Engine.Parse("SELECT 1; SELEC 2;")
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("err = %v", err)
	}
	if syntaxErr.Position != (analysis.Position{Line: 1, Column: 11}) || syntaxErr.Message != "Syntax error at line 1:11: syntax error at or near \"SELEC\"\nrelated text:  SELEC 2;" || syntaxErr.RawMessage != `syntax error at or near "SELEC"` {
		t.Fatalf("err = %+v", syntaxErr)
	}
	_, err = Engine.Parse("SELECT 1;\n  SELEC 2;")
	if !errors.As(err, &syntaxErr) || syntaxErr.Position != (analysis.Position{Line: 2, Column: 3}) {
		t.Fatalf("err = %v", err)
	}
}

func TestEngineDiagnose(t *testing.T) {
	if diagnostics := Engine.Diagnose("SELECT 1;"); diagnostics == nil || len(diagnostics) != 0 {
		t.Fatalf("Diagnose of valid SQL = %#v", diagnostics)
	}
	diagnostics := Engine.Diagnose("SELECT 1;\nSELECT * FROM")
	if len(diagnostics) != 1 || diagnostics[0].Start != (analysis.Position{Line: 2, Column: 14}) || diagnostics[0].Severity != analysis.SeverityError || diagnostics[0].Message != "syntax error at end of input" {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
}

func TestEngineValidateExplainAndLimit(t *testing.T) {
	if readOnly, returnsData, err := Engine.ValidateQuery("SELECT 1; SELECT 2"); err != nil || !readOnly || !returnsData {
		t.Fatalf("ValidateQuery = %v %v %v", readOnly, returnsData, err)
	}
	if readOnly, _, err := Engine.ValidateQuery("DELETE FROM t"); err != nil || readOnly {
		t.Fatalf("ValidateQuery(DELETE) = %v %v", readOnly, err)
	}
	var syntaxErr *analysis.SyntaxError
	if _, _, err := Engine.ValidateQuery("SELECT 1; SELEC 2"); !errors.As(err, &syntaxErr) || syntaxErr.Position != (analysis.Position{Line: 1, Column: 11}) {
		t.Fatalf("ValidateQuery error = %v", err)
	}

	for format, want := range map[analysis.ExplainFormat]string{
		analysis.ExplainFormatDefault: "EXPLAIN SELECT 1",
		analysis.ExplainFormatText:    "EXPLAIN SELECT 1",
		analysis.ExplainFormatJSON:    "EXPLAIN FORMAT=JSON SELECT 1",
		analysis.ExplainFormatXML:     "EXPLAIN SELECT 1",
		analysis.ExplainFormatYAML:    "EXPLAIN SELECT 1",
	} {
		if got, err := Engine.Explain("SELECT 1", format); err != nil || got != want {
			t.Fatalf("Explain(%d) = %q, %v", format, got, err)
		}
	}
	if _, err := Engine.Explain("EXPLAIN ANALYZE SELECT 1", analysis.ExplainFormatDefault); !errors.Is(err, analysis.ErrExplainAnalyzeExecutes) {
		t.Fatalf("Explain(EXPLAIN ANALYZE) err = %v", err)
	}
	if _, err := Engine.Explain("ANALYZE TABLE t", analysis.ExplainFormatDefault); !errors.Is(err, analysis.ErrNotExplainable) {
		t.Fatalf("Explain(ANALYZE TABLE) err = %v", err)
	}
	if _, err := Engine.Explain("SELEC 1", analysis.ExplainFormatDefault); !errors.As(err, &syntaxErr) {
		t.Fatalf("Explain(SELEC 1) err = %v", err)
	}

	if got := Engine.ResultLimit("SELECT 1", 10, ""); got != "SELECT 1 LIMIT 10" {
		t.Fatalf("ResultLimit = %q", got)
	}
	if got := Engine.ResultLimit("SELECT 1; SELECT 2;", 10, ""); got != "SELECT * FROM (SELECT 1; SELECT 2) result LIMIT 10;" {
		t.Fatalf("ResultLimit fallback = %q", got)
	}
}

func mysqlSpanCatalog() analysis.Catalog {
	db := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}}},
	}}}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"db"}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if name != "db" {
				return nil, nil
			}
			return &analysis.Database{Name: "resolved", Metadata: db, ObjectCaseSensitive: true}, nil
		},
	}
}

func TestEngineQuerySpansResolveInTheDefaultDatabase(t *testing.T) {
	request := analysis.QuerySpanRequest{DefaultDatabase: "db", DefaultSchema: "s1", Catalog: mysqlSpanCatalog()}
	spans, err := Engine.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{{Text: "SELECT id FROM t"}, {Text: "SELECT id FROM T"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(spans) != 2 || !spans[0].Results[0].SourceColumns[analysis.ColumnResource{Database: "db", Table: "t", Column: "id"}] || spans[1].NotFoundError == nil {
		t.Fatalf("spans = %+v", spans)
	}
	request.IgnoreCaseSensitive = true
	spans, err = Engine.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{{Text: "SELECT id FROM T"}})
	if err != nil {
		t.Fatal(err)
	}
	if spans[0].NotFoundError != nil || !spans[0].Results[0].SourceColumns[analysis.ColumnResource{Database: "db", Table: "t", Column: "id"}] {
		t.Fatalf("ignoring case: spans = %+v", spans)
	}
}

func TestEngineQuerySpansPositionASyntaxErrorInTheScript(t *testing.T) {
	request := analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: mysqlSpanCatalog()}
	for start, want := range map[analysis.Position]analysis.Position{
		{Line: 3, Column: 5}: {Line: 3, Column: 14},
		{Line: 1, Column: 1}: {Line: 1, Column: 10},
	} {
		_, err := Engine.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{{Text: "SELECT * FORM t", Start: start}})
		var syntaxErr *analysis.SyntaxError
		if !errors.As(err, &syntaxErr) || syntaxErr.Position != want || err != error(syntaxErr) {
			t.Fatalf("start %+v: err = %v", start, err)
		}
	}
}

func parseMySQLForChanges(t *testing.T, script string) []analysis.ParsedStatement {
	t.Helper()
	statements, err := Engine.Parse(script)
	if err != nil {
		t.Fatal(err)
	}
	return statements
}

func TestEngineExtractChangesInTheDefaultDatabase(t *testing.T) {
	statements := append(parseMySQLForChanges(t, "INSERT INTO t VALUES (1), (2);\nUPDATE other.t1 SET a = 1;"), analysis.ParsedStatement{})
	changes, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db", DefaultSchema: "s1"}, statements)
	if err != nil {
		t.Fatal(err)
	}
	want := &analysis.Changes{
		Resources:     []analysis.ChangedResource{{Database: "db", Table: "t"}, {Database: "other", Table: "t1"}},
		DMLStatements: []analysis.DMLStatement{{Text: "UPDATE other.t1 SET a = 1;", Shape: "UPDATE other . t1 SET a = ? ;"}},
		DMLCount:      1,
		InsertCount:   2,
	}
	if !reflect.DeepEqual(changes, want) {
		t.Fatalf("changes = %+v", changes)
	}
}

func TestEngineExtractChangesRejectAForeignNode(t *testing.T) {
	_, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db"}, []analysis.ParsedStatement{{Node: "not a node"}})
	if err == nil || err.Error() != "expected AST for MySQL" {
		t.Fatalf("err = %v", err)
	}
}

func TestEngineExtractChangesKeepATableWithoutAName(t *testing.T) {
	changes, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db"}, parseMySQLForChanges(t, "TRUNCATE ``;"))
	if err != nil || len(changes.Resources) != 1 || changes.Resources[0] != (analysis.ChangedResource{Database: "db", AffectsData: true}) {
		t.Fatalf("changes = %+v, err = %v", changes, err)
	}
}

func mysqlBackupCatalog() analysis.Catalog {
	db := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "a", Type: "int"}, {Name: "g", Type: "int", Generation: &metadata.GenerationMetadata{Expression: "a + 1"}}},
			Indexes: []*metadata.IndexMetadata{{Name: "PRIMARY", Primary: true, Unique: true, Expressions: []string{"id"}}},
		}},
	}}}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"db"}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if name != "db" {
				return nil, nil
			}
			return &analysis.Database{Name: name, Metadata: db}, nil
		},
	}
}

func TestEngineBackupsRoundTripThroughRestoreSQL(t *testing.T) {
	script := "SELECT 1;\nDELETE FROM t WHERE id = 1;\nDELETE FROM t WHERE id = 2;\nSELECT * FROM t;"
	backups, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "db", BackupDatabase: "bbdataarchive", TablePrefix: "p", Catalog: mysqlBackupCatalog()}, script)
	if err != nil {
		t.Fatal(err)
	}
	// The backup starts where its first statement's segment does, after the
	// previous ";", and ends after its last statement's ";".
	if len(backups) != 1 || backups[0].SourceTable != "t" || backups[0].Start != (analysis.Position{Line: 1, Column: 10}) || backups[0].End != (analysis.Position{Line: 3, Column: 28}) {
		t.Fatalf("backups = %+v", backups)
	}
	sql, err := Engine.RestoreSQL(context.Background(), analysis.RestoreRequest{
		Script: script, SourceDatabase: "db", SourceTable: "t", BackupDatabase: "bbdataarchive", BackupTable: backups[0].BackupTable,
		Start: backups[0].Start, End: backups[0].End, Catalog: mysqlBackupCatalog(),
	})
	if err != nil {
		t.Fatal(err)
	}
	want := "/*\nOriginal SQL:\n\nDELETE FROM t WHERE id = 1;\nDELETE FROM t WHERE id = 2;\n*/\nINSERT INTO `db`.`t` (`id`, `a`) SELECT `id`, `a` FROM `bbdataarchive`.`" + backups[0].BackupTable + "`;"
	if sql != want {
		t.Fatalf("sql = %q", sql)
	}
}

func TestEngineRestoreSQLMatchesTheDatabaseByCase(t *testing.T) {
	script := "DELETE FROM DB.t WHERE id = 1;"
	request := analysis.RestoreRequest{
		Script: script, SourceDatabase: "db", SourceTable: "t", BackupDatabase: "bbdataarchive", BackupTable: "b",
		Start: analysis.Position{Line: 1, Column: 1}, End: analysis.Position{Line: 1, Column: 31}, Catalog: mysqlBackupCatalog(),
	}
	sql, err := Engine.RestoreSQL(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	want := "/*\nOriginal SQL:\nDELETE FROM DB.t WHERE id = 1;\n*/\nINSERT INTO `db`.`t` (`id`, `a`) SELECT `id`, `a` FROM `bbdataarchive`.`b`;"
	if sql != want {
		t.Fatalf("sql = %q", sql)
	}
	request.CaseSensitive = true
	if _, err := Engine.RestoreSQL(context.Background(), request); err == nil || err.Error() != "no DML statement found in extracted SQL" {
		t.Fatalf("case-sensitive RestoreSQL err = %v", err)
	}
}

func TestEngineBackupsAndRestoreSQLNameADatabaseTheCatalogDoesNotList(t *testing.T) {
	script := "DELETE FROM t;\nSELECT 1;"
	_, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "missing", Catalog: mysqlBackupCatalog()}, script)
	if err == nil || err.Error() != `failed to generate SQL for table missing.t: failed to classify columns: failed to get database metadata for Database "missing"` {
		t.Fatalf("Backups err = %v", err)
	}
	request := analysis.RestoreRequest{Script: script, SourceDatabase: "missing", SourceTable: "t", Start: analysis.Position{Line: 1, Column: 1}, End: analysis.Position{Line: 1, Column: 15}, Catalog: mysqlBackupCatalog()}
	if _, err := Engine.RestoreSQL(context.Background(), request); err == nil || err.Error() != `failed to classify columns for missing.t: failed to get database metadata for Database "missing"` {
		t.Fatalf("RestoreSQL err = %v", err)
	}
	request.SourceDatabase, request.Start, request.End = "db", analysis.Position{Line: 2, Column: 1}, analysis.Position{Line: 2, Column: 10}
	if _, err := Engine.RestoreSQL(context.Background(), request); err == nil || err.Error() != "no DML statement found in extracted SQL" {
		t.Fatalf("RestoreSQL of a range past the DELETE: err = %v", err)
	}
}

// commentedName holds every character a backup comment's statement escapes.
const commentedName = "a'b\"c`d\\"

func TestBackupComment(t *testing.T) {
	tests := []struct {
		request analysis.BackupCommentRequest
		want    string
	}{
		{
			analysis.BackupCommentRequest{BackupDatabase: "bbdataarchive", BackupTable: "_rollback_test_db", Label: "task 101", SourceDatabase: "app", SourceTable: "test"},
			"ALTER TABLE `bbdataarchive`.`_rollback_test_db` COMMENT = 'task 101, source table (app, test)'",
		},
		{
			analysis.BackupCommentRequest{BackupDatabase: "bbdataarchive", BackupTable: "_t_" + commentedName, Label: "task 1", SourceDatabase: commentedName, SourceTable: commentedName},
			"ALTER TABLE `bbdataarchive`.`_t_a'b\"c``d\\` COMMENT = 'task 1, source table (a''b\"c`d\\\\, a''b\"c`d\\\\)'",
		},
	}
	for _, tt := range tests {
		got, err := Engine.BackupComment(tt.request)
		if err != nil || got != tt.want {
			t.Errorf("BackupComment(%+v) = %q, %v, want %q", tt.request, got, err, tt.want)
		}
	}
}

// TestBackupCommentOnEngine comments a backup table on the pinned server and
// reads the comment back.
func TestBackupCommentOnEngine(t *testing.T) {
	db := testcontainer.OpenDatabase(t, "backup_comment")
	readBackBackupComment(t, db)
}

// readBackBackupComment comments a table of the selected database whose names
// hold every character the statement escapes, and reads the comment back.
func readBackBackupComment(t *testing.T, db *sql.DB) {
	t.Helper()
	var database string
	if err := db.QueryRow("SELECT DATABASE()").Scan(&database); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("DROP TABLE IF EXISTS " + quoteIdentifier(commentedName)); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("CREATE TABLE " + quoteIdentifier(commentedName) + " (id INT)"); err != nil {
		t.Fatal(err)
	}
	statement, err := Engine.BackupComment(analysis.BackupCommentRequest{BackupDatabase: database, BackupTable: commentedName, Label: "task 1", SourceDatabase: commentedName, SourceTable: commentedName})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
	var comment string
	if err := db.QueryRow("SELECT TABLE_COMMENT FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?", commentedName).Scan(&comment); err != nil {
		t.Fatal(err)
	}
	if want := analysis.BackupCommentText("task 1", commentedName, commentedName); comment != want {
		t.Errorf("comment = %q, want %q", comment, want)
	}
}
