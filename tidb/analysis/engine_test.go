package analysis

import (
	"context"
	"database/sql"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/internal/testcontainer"
	"github.com/bytebase/omni/tidb/parser"
)

func TestEngineSplit(t *testing.T) {
	script := "SELECT 1;\n-- lead\nSELECT 2;\n;"
	segments := Engine.Split(script)
	if len(segments) != 3 || segments[0].Text != "SELECT 1;" || segments[1].Text != "\n-- lead\nSELECT 2;" || !segments[2].Empty {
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
}

func TestEngineParseKeepsEverySegment(t *testing.T) {
	parsed, err := Engine.Parse("SELECT 1;\n;/*! */;")
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 3 || parsed[0].Text != "SELECT 1;" || !parsed[1].Empty || parsed[1].Node != nil || parsed[2].Text != "/*! */;" || !parsed[2].Empty || parsed[2].Node != nil {
		t.Fatalf("Parse = %+v", parsed)
	}
	if _, ok := parsed[0].Node.(*ast.SelectStmt); !ok {
		t.Fatalf("node = %T", parsed[0].Node)
	}
	if parsed, err := Engine.Parse(""); err != nil || parsed != nil {
		t.Fatalf("Parse(\"\") = %#v, %v", parsed, err)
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
	if _, err := Engine.Parse("SET sql_mode = 'ANSI_QUOTES';\nSET sql_mode = DEFAULT;\nCREATE TABLE \"t\" (a INT);"); err == nil {
		t.Fatal(`"t" parses after the sql_mode is back to its default`)
	}
}

func TestEngineParseErrorIsPositionedInTheScript(t *testing.T) {
	for script, want := range map[string]analysis.SyntaxError{
		"SELECT 1;\nSELEC 2;": {
			Position:   analysis.Position{Line: 2, Column: 1},
			Message:    "Syntax error at line 2:1: syntax error at or near \"SELEC\"\nrelated text: SELEC 2;",
			RawMessage: `syntax error at or near "SELEC"`,
		},
		"SELECT 1; SELEC 2;": {
			Position:   analysis.Position{Line: 1, Column: 11},
			Message:    "Syntax error at line 1:11: syntax error at or near \"SELEC\"\nrelated text:  SELEC 2;",
			RawMessage: `syntax error at or near "SELEC"`,
		},
		"SELECT 1;\n  SELECT 2; SELEC 3;": {
			Position:   analysis.Position{Line: 2, Column: 13},
			Message:    "Syntax error at line 2:13: syntax error at or near \"SELEC\"\nrelated text:  SELEC 3;",
			RawMessage: `syntax error at or near "SELEC"`,
		},
	} {
		_, err := Engine.Parse(script)
		var syntaxErr *analysis.SyntaxError
		if !errors.As(err, &syntaxErr) || *syntaxErr != want {
			t.Fatalf("Parse(%q) err = %#v", script, err)
		}
		_, _, err = Engine.ValidateQuery(script)
		if !errors.As(err, &syntaxErr) || *syntaxErr != want {
			t.Fatalf("ValidateQuery(%q) err = %#v", script, err)
		}
		diagnostics := Engine.Diagnose(script)
		if len(diagnostics) != 1 || diagnostics[0].Start != want.Position || diagnostics[0].Severity != analysis.SeverityError || diagnostics[0].Message != want.RawMessage {
			t.Fatalf("Diagnose(%q) = %+v", script, diagnostics)
		}
	}
	if diagnostics := Engine.Diagnose("SELECT 1;"); diagnostics == nil || len(diagnostics) != 0 {
		t.Fatalf("Diagnose of valid SQL = %#v", diagnostics)
	}
}

func TestEngineValidateQuery(t *testing.T) {
	if readOnly, returnsData, err := Engine.ValidateQuery("SELECT 1; SELECT 2"); err != nil || !readOnly || !returnsData {
		t.Fatalf("ValidateQuery = %v %v %v", readOnly, returnsData, err)
	}
	if readOnly, _, err := Engine.ValidateQuery("DELETE FROM t"); err != nil || readOnly {
		t.Fatalf("ValidateQuery(DELETE) = %v %v", readOnly, err)
	}
	_, _, err := Engine.ValidateQuery("SELECT 1; SELEC 2")
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("err = %v", err)
	}
	if syntaxErr.Position != (analysis.Position{Line: 1, Column: 11}) || syntaxErr.Message != "Syntax error at line 1:11: syntax error at or near \"SELEC\"\nrelated text:  SELEC 2" || syntaxErr.RawMessage != `syntax error at or near "SELEC"` {
		t.Fatalf("err = %+v", syntaxErr)
	}
}

func TestEngineExplainLimitAndRanges(t *testing.T) {
	for format, want := range map[analysis.ExplainFormat]string{
		analysis.ExplainFormatDefault: "EXPLAIN SELECT 1",
		analysis.ExplainFormatText:    "EXPLAIN SELECT 1",
		analysis.ExplainFormatJSON:    "EXPLAIN FORMAT=tidb_json SELECT 1",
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
	var syntaxErr *analysis.SyntaxError
	if _, err := Engine.Explain("SELEC 1", analysis.ExplainFormatDefault); !errors.As(err, &syntaxErr) {
		t.Fatalf("Explain(SELEC 1) err = %v", err)
	}

	if got := Engine.ResultLimit("SELECT 1", 10, ""); got != "SELECT 1 LIMIT 10" {
		t.Fatalf("ResultLimit = %q", got)
	}
	if got := Engine.ResultLimit("SELECT 1; SELECT 2;", 10, ""); got != "WITH result AS (SELECT 1; SELECT 2) SELECT * FROM result LIMIT 10;" {
		t.Fatalf("ResultLimit fallback = %q", got)
	}

	ranges := Engine.StatementRanges("SELECT 1;\n  SELECT '🎉';")
	if len(ranges) != 2 || ranges[1].Start != (analysis.LSPPosition{Line: 1, Character: 2}) || ranges[1].End != (analysis.LSPPosition{Line: 1, Character: 14}) {
		t.Fatalf("StatementRanges = %+v", ranges)
	}
	if ranges := Engine.StatementRanges("   -- comment\n"); ranges != nil {
		t.Fatalf("StatementRanges of a comment = %#v", ranges)
	}
}

func tidbSpanCatalog() analysis.Catalog {
	db := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}}},
	}}}
	return analysis.Catalog{GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
		if name != "db" {
			return nil, nil
		}
		return &analysis.Database{Name: "resolved", Metadata: db, ObjectCaseSensitive: true}, nil
	}}
}

func TestEngineQuerySpansResolveInTheDefaultDatabase(t *testing.T) {
	for _, ignoreCase := range []bool{false, true} {
		request := analysis.QuerySpanRequest{DefaultDatabase: "db", DefaultSchema: "s1", IgnoreCaseSensitive: ignoreCase, Catalog: tidbSpanCatalog()}
		spans, err := Engine.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{{Text: "SELECT id FROM t"}, {Text: "SELECT id FROM T"}})
		if err != nil {
			t.Fatal(err)
		}
		for _, span := range spans {
			if span.NotFoundError != nil || !span.Results[0].SourceColumns[analysis.ColumnResource{Database: "db", Table: "t", Column: "id"}] {
				t.Fatalf("ignoreCase %v: span = %+v", ignoreCase, span)
			}
		}
	}
}

func TestEngineQuerySpansWrapTheParseError(t *testing.T) {
	text := "SELECT * FORM t"
	_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: tidbSpanCatalog()}, []analysis.QuerySpanStatement{{Text: text, Start: analysis.Position{Line: 3, Column: 5}}})
	var parseErr *parser.ParseError
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &parseErr) || errors.As(err, &syntaxErr) || !strings.HasPrefix(err.Error(), "failed to get query span from statement: "+text+": ") {
		t.Fatalf("err = %v", err)
	}
}

func parseTiDBForChanges(t *testing.T, texts ...string) []analysis.ParsedStatement {
	t.Helper()
	var statements []analysis.ParsedStatement
	for _, text := range texts {
		list, err := parser.Parse(text)
		if err != nil {
			t.Fatal(err)
		}
		for _, node := range list.Items {
			statements = append(statements, analysis.ParsedStatement{Statement: analysis.Statement{Text: text}, Node: node})
		}
	}
	return statements
}

func TestEngineExtractChangesInTheDefaultDatabase(t *testing.T) {
	statements := append(parseTiDBForChanges(t, "INSERT INTO t VALUES (1), (2);", "\nUPDATE other.t1 SET a = 1;"), analysis.ParsedStatement{})
	changes, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db", DefaultSchema: "s1"}, statements)
	if err != nil {
		t.Fatal(err)
	}
	want := &analysis.Changes{
		Resources:     []analysis.ChangedResource{{Database: "db", Table: "t"}, {Database: "other", Table: "t1"}},
		DMLStatements: []analysis.DMLStatement{{Text: "UPDATE other.t1 SET a = 1", Shape: "UPDATE other . t1 SET a = ?"}},
		DMLCount:      1,
		InsertCount:   2,
	}
	if !reflect.DeepEqual(changes, want) {
		t.Fatalf("changes = %+v", changes)
	}
}

func TestEngineExtractChangesRejectAForeignNode(t *testing.T) {
	_, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db"}, []analysis.ParsedStatement{{Node: "not a node"}})
	if err == nil || err.Error() != "expected TiDB AST" {
		t.Fatalf("err = %v", err)
	}
}

func TestEngineExtractChangesKeepATableWithoutAName(t *testing.T) {
	changes, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db"}, parseTiDBForChanges(t, "TRUNCATE ``"))
	if err != nil || len(changes.Resources) != 1 || changes.Resources[0] != (analysis.ChangedResource{Database: "db", AffectsData: true}) {
		t.Fatalf("changes = %+v, err = %v", changes, err)
	}
}

func tidbBackupCatalog() analysis.Catalog {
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
	script := "UPDATE t SET a = 1 WHERE id = 1;\nUPDATE t SET a = 2 WHERE id = 2;"
	backups, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "db", BackupDatabase: "bbdataarchive", TablePrefix: "p", Catalog: tidbBackupCatalog()}, script)
	if err != nil {
		t.Fatal(err)
	}
	// Each statement has its own backup, which ends where the next one starts.
	if len(backups) != 2 || backups[0].Start != (analysis.Position{Line: 1, Column: 1}) || backups[0].End != (analysis.Position{Line: 1, Column: 33}) || backups[1].Start != backups[0].End {
		t.Fatalf("backups = %+v", backups)
	}
	sql, err := Engine.RestoreSQL(context.Background(), analysis.RestoreRequest{
		Script: script, SourceDatabase: "db", SourceTable: "t", BackupDatabase: "bbdataarchive", BackupTable: backups[0].BackupTable,
		Start: backups[0].Start, End: backups[0].End, Catalog: tidbBackupCatalog(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(sql, "/*\nOriginal SQL:\nUPDATE t SET a = 1 WHERE id = 1;\n*/\nINSERT INTO `db`.`t` (`id`, `a`) SELECT") {
		t.Fatalf("sql = %q", sql)
	}
}

func TestEngineRestoreSQLReadsTheSourceTablesColumnsFirst(t *testing.T) {
	request := analysis.RestoreRequest{Script: "DELETE FROM t;", SourceDatabase: "missing", SourceTable: "t", Start: analysis.Position{Line: 1, Column: 1}, End: analysis.Position{Line: 1, Column: 15}, Catalog: tidbBackupCatalog()}
	if _, err := Engine.RestoreSQL(context.Background(), request); err == nil || err.Error() != "failed to get target table columns: database metadata is nil for missing" {
		t.Fatalf("err = %v", err)
	}
	if _, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "missing", Catalog: tidbBackupCatalog()}, request.Script); err == nil ||
		err.Error() != `failed to classify columns: failed to get database metadata for Database "missing"` {
		t.Fatalf("Backups err = %v", err)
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
	const database = "omni_t_tidb_analysis_backup_comment"
	testcontainer.Reset(t, func(ctx context.Context, db *sql.DB) error {
		for _, statement := range []string{"DROP DATABASE IF EXISTS " + database, "CREATE DATABASE " + database} {
			if _, err := db.ExecContext(ctx, statement); err != nil {
				return err
			}
		}
		return nil
	})
	readBackBackupComment(t, testcontainer.OpenWith(t, testcontainer.Options{Database: database}))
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
