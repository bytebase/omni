package analysis

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

func TestEngineSplitAndParse(t *testing.T) {
	script := "SELECT 1;\n-- lead\nSELECT 2;\n;"
	segments := splitScript(script)
	if len(segments) != 3 || segments[0].Text != "SELECT 1;" || segments[1].Text != "\n-- lead\nSELECT 2;" || !segments[2].Empty {
		t.Fatalf("Split = %+v", segments)
	}
	for _, s := range segments {
		if script[s.Start:s.End] != s.Text {
			t.Fatalf("segment %+v does not tile the script", s)
		}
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
	inserts, err := Engine.Parse("INSERT INTO t VALUES (1)")
	if err != nil {
		t.Fatal(err)
	}
	if types := Engine.StatementTypes(inserts[0]); len(types) != 1 || types[0] != analysis.Insert {
		t.Fatalf("StatementTypes = %v", types)
	}
	if types := Engine.StatementTypes(analysis.ParsedStatement{}); types != nil {
		t.Fatalf("StatementTypes of no node = %v", types)
	}
}

func TestEngineParseErrorIsPositionedInTheScript(t *testing.T) {
	for script, want := range map[string]analysis.SyntaxError{
		"SELECT 1;\nSELEC 2;": {
			Position:   analysis.Position{Line: 2, Column: 1},
			Message:    `Syntax error at line 2: syntax error at or near "SELEC"`,
			RawMessage: `syntax error at or near "SELEC"`,
		},
		"SELECT 1; SELEC 2;": {
			Position:   analysis.Position{Line: 1, Column: 11},
			Message:    `Syntax error at line 1: syntax error at or near "SELEC"`,
			RawMessage: `syntax error at or near "SELEC"`,
		},
		"SELECT 1;\n  SELECT 2; SELECT * FROM;": {
			Position:   analysis.Position{Line: 2, Column: 26},
			Message:    `Syntax error at line 2: syntax error at or near ";"`,
			RawMessage: `syntax error at or near ";"`,
		},
	} {
		_, err := Engine.Parse(script)
		var syntaxErr *analysis.SyntaxError
		if !errors.As(err, &syntaxErr) || *syntaxErr != want {
			t.Fatalf("Parse(%q) err = %#v", script, err)
		}
	}
}

func TestEngineDiagnose(t *testing.T) {
	if diagnostics := Engine.Diagnose("SELECT 1;"); diagnostics == nil || len(diagnostics) != 0 {
		t.Fatalf("Diagnose of valid SQL = %#v", diagnostics)
	}
	diagnostics := Engine.Diagnose("SELECT 1;\nSELECT * FROM")
	if len(diagnostics) != 1 || diagnostics[0].Start.Line != 2 {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
}

func TestEngineStatementRanges(t *testing.T) {
	r := func(sl, sc, el, ec uint32) analysis.LSPRange {
		return analysis.LSPRange{Start: analysis.LSPPosition{Line: sl, Character: sc}, End: analysis.LSPPosition{Line: el, Character: ec}}
	}
	for _, tc := range []struct {
		script string
		want   []analysis.LSPRange
	}{
		{"", nil},
		{"  \n -- c\n", nil},
		{"SELECT 1", []analysis.LSPRange{r(0, 0, 0, 8)}},
		{"  SELECT 1;\n\n  SELECT 2;  ", []analysis.LSPRange{r(0, 2, 0, 11), r(2, 2, 2, 11)}},
		// An astral character counts two UTF-16 code units.
		{"SELECT '😀'; SELECT 2", []analysis.LSPRange{r(0, 0, 0, 12), r(0, 13, 0, 21)}},
		{"SELECT ';', $$a;b$$ /* ; */ -- ;\n;", []analysis.LSPRange{r(0, 0, 1, 1)}},
		{"CREATE FUNCTION f() RETURNS int AS $$\nBEGIN\n  RETURN 1;\nEND;\n$$ LANGUAGE plpgsql;\nSELECT f();", []analysis.LSPRange{r(0, 0, 4, 20), r(5, 0, 5, 11)}},
		// A statement that does not parse still has its range.
		{"SELECT FROM WHERE;\nSELECT 'unterminated", []analysis.LSPRange{r(0, 0, 0, 18), r(1, 0, 1, 20)}},
	} {
		if got := Engine.StatementRanges(tc.script); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("StatementRanges(%q) = %v, want %v", tc.script, got, tc.want)
		}
	}
}

func TestEngineValidateExplainAndLimit(t *testing.T) {
	if readOnly, returnsData, err := Engine.ValidateQuery("SELECT 1; SELECT 2"); err != nil || !readOnly || !returnsData {
		t.Fatalf("ValidateQuery = %v %v %v", readOnly, returnsData, err)
	}
	if readOnly, _, err := Engine.ValidateQuery("DELETE FROM t"); err != nil || readOnly {
		t.Fatalf("ValidateQuery(DELETE) = %v %v", readOnly, err)
	}
	for format, want := range map[analysis.ExplainFormat]string{
		analysis.ExplainFormatDefault: "EXPLAIN SELECT 1",
		analysis.ExplainFormatText:    "EXPLAIN SELECT 1",
		analysis.ExplainFormatJSON:    "EXPLAIN (FORMAT JSON) SELECT 1",
		analysis.ExplainFormatXML:     "EXPLAIN (FORMAT XML) SELECT 1",
		analysis.ExplainFormatYAML:    "EXPLAIN (FORMAT YAML) SELECT 1",
	} {
		if got, err := Engine.Explain("SELECT 1", format); err != nil || got != want {
			t.Fatalf("Explain(%d) = %q, %v", format, got, err)
		}
	}
	if _, err := Engine.Explain("EXPLAIN ANALYZE SELECT 1", analysis.ExplainFormatDefault); !errors.Is(err, analysis.ErrExplainAnalyzeExecutes) {
		t.Fatalf("Explain(EXPLAIN ANALYZE) err = %v", err)
	}
	if ranges := Engine.StatementRanges("SELECT 1;\nSELECT 2"); len(ranges) != 2 || ranges[1].Start.Line != 1 {
		t.Fatalf("StatementRanges = %+v", ranges)
	}
}

func spanEngineCatalog() analysis.Catalog {
	return spanEngineCatalogWithSearchPath(`"$user", public`)
}

func spanEngineCatalogWithSearchPath(searchPath string) analysis.Catalog {
	schema := func(name string, tables ...string) *metadata.SchemaMetadata {
		s := &metadata.SchemaMetadata{Name: name}
		for _, table := range tables {
			s.Tables = append(s.Tables, &metadata.TableMetadata{Name: table, Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}})
		}
		return s
	}
	db := &metadata.DatabaseSchemaMetadata{Name: "db", SearchPath: searchPath, Schemas: []*metadata.SchemaMetadata{schema("public", "t", "p"), schema("s1", "t"), schema("s2", "t"), schema("Mixed", "t")}}
	return analysis.Catalog{GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
		if name != "db" {
			return nil, nil
		}
		return &analysis.Database{Name: name, Metadata: db, ObjectCaseSensitive: true}, nil
	}}
}

func TestEngineQuerySpansResolveAlongTheSelectedSchema(t *testing.T) {
	statements := []analysis.QuerySpanStatement{{Text: "SELECT id FROM t;"}, {Text: "\nSELECT id FROM public.t;"}}
	for schema, want := range map[string]string{"": "public", "s1": "s1"} {
		spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", DefaultSchema: schema, Catalog: spanEngineCatalog()}, statements)
		if err != nil {
			t.Fatal(err)
		}
		if len(spans) != 2 || !spans[0].Results[0].SourceColumns[analysis.ColumnResource{Database: "db", Schema: want, Table: "t", Column: "id"}] {
			t.Fatalf("schema %q: spans = %+v", schema, spans)
		}
	}
}

func TestEngineQuerySpansCarryTheSearchPathAcrossTheScript(t *testing.T) {
	for _, tc := range []struct {
		name, schema string
		noSyncedPath bool
		script       []string
		wantSchema   string
		wantTable    string
	}{
		{name: "SET", script: []string{"SET search_path TO s2", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "SET with =", script: []string{"SET search_path = s2", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "RESET without a synced path", noSyncedPath: true, script: []string{"SET search_path TO s2", "RESET search_path", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "SET SESSION", script: []string{"SET SESSION search_path TO s2", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "a later SET wins", script: []string{"SET search_path TO s2", "SET search_path TO s1", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "RESET", script: []string{"SET search_path TO s2", "RESET search_path", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "RESET ALL", script: []string{"SET search_path TO s2", "RESET ALL", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "SET TO DEFAULT", script: []string{"SET search_path TO s2", "SET search_path TO DEFAULT", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "DISCARD ALL", script: []string{"SET search_path TO s2", "DISCARD ALL", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "another setting", script: []string{"SET search_path TO s2", "RESET statement_timeout", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "SET LOCAL in a transaction", script: []string{"BEGIN", "SET LOCAL search_path TO s2", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "SET LOCAL ends with its transaction", script: []string{"BEGIN", "SET LOCAL search_path TO s2", "COMMIT", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "ROLLBACK undoes a SET", script: []string{"BEGIN", "SET search_path TO s2", "ROLLBACK", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "ROLLBACK TO undoes a SET after the savepoint", script: []string{"BEGIN", "SAVEPOINT p", "SET search_path TO s2", "ROLLBACK TO p", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "ROLLBACK TO keeps a SET before the savepoint", script: []string{"BEGIN", "SET search_path TO s2", "SAVEPOINT p", "SET search_path TO s1", "ROLLBACK TO p", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "ROLLBACK TO the outer savepoint", script: []string{"BEGIN", "SAVEPOINT p", "SAVEPOINT q", "SET search_path TO s2", "ROLLBACK TO p", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "RELEASE keeps a SET and the savepoint is gone", script: []string{"BEGIN", "SAVEPOINT p", "SET search_path TO s2", "RELEASE p", "ROLLBACK TO p", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "the driver sets the selected schema before each statement", schema: "s1", script: []string{"SET search_path TO s2", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "RESET restores the selected schema", schema: "s1", script: []string{"SET search_path TO s2", "RESET search_path", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "a quoted schema", script: []string{`SET search_path TO "Mixed"`, "SELECT id FROM t"}, wantSchema: "Mixed"},
		{name: "the first schema of many", script: []string{"SET search_path TO s2, public", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "a later schema of many", script: []string{"SET search_path TO s2, public", "SELECT id FROM p"}, wantSchema: "public", wantTable: "p"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var statements []analysis.QuerySpanStatement
			for _, text := range tc.script {
				statements = append(statements, analysis.QuerySpanStatement{Text: text})
			}
			catalog := spanEngineCatalog()
			if tc.noSyncedPath {
				catalog = spanEngineCatalogWithSearchPath("")
			}
			spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", DefaultSchema: tc.schema, Catalog: catalog}, statements)
			if err != nil {
				t.Fatal(err)
			}
			table := tc.wantTable
			if table == "" {
				table = "t"
			}
			want := analysis.ColumnSet{{Database: "db", Schema: tc.wantSchema, Table: table, Column: "id"}: true}
			if got := spans[len(spans)-1]; len(got.Results) != 1 || !reflect.DeepEqual(got.Results[0].SourceColumns, want) {
				t.Fatalf("span = %+v, want source %v", got, want)
			}
		})
	}
}

func TestEngineQuerySpansNeedASyncedDefaultDatabase(t *testing.T) {
	statements := []analysis.QuerySpanStatement{{Text: "SELECT 1"}}
	_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "other", Catalog: spanEngineCatalog()}, statements)
	if err == nil || err.Error() != `database metadata for database "other" not found (database not synced)` {
		t.Fatalf("err = %v", err)
	}
	if _, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db"}, statements); err == nil {
		t.Fatal("a catalog without GetDatabase must fail")
	}
}

func TestEngineQuerySpansPositionASyntaxErrorInItsStatement(t *testing.T) {
	text := "SELECT 1;\nSELECT * FROM"
	_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: spanEngineCatalog()}, []analysis.QuerySpanStatement{{Text: text, Start: analysis.Position{Line: 5, Column: 1}}})
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("err = %v", err)
	}
	if err != error(syntaxErr) || syntaxErr.Position != analysis.PositionAt(text, len(text)).Shift(analysis.Position{Line: 5, Column: 1}) {
		t.Fatalf("err = %v at %+v", err, syntaxErr.Position)
	}
}

func changeEngineRequest(schema string) analysis.ChangeRequest {
	table := func(name, index string) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: name, Indexes: []*metadata.IndexMetadata{{Name: index}}}
	}
	db := &metadata.DatabaseSchemaMetadata{Name: "db", SearchPath: `"$user", public`, Schemas: []*metadata.SchemaMetadata{
		{Name: "public", Tables: []*metadata.TableMetadata{table("t", "t_idx")}},
		{Name: "s1", Tables: []*metadata.TableMetadata{table("t", "s1_idx")}},
	}}
	return analysis.ChangeRequest{DefaultDatabase: "db", DefaultSchema: schema, Database: &analysis.Database{Name: "db", Metadata: db, ObjectCaseSensitive: true}}
}

func parseForChanges(t *testing.T, script string) []analysis.ParsedStatement {
	t.Helper()
	statements, err := Engine.Parse(script)
	if err != nil {
		t.Fatal(err)
	}
	return statements
}

func TestEngineExtractChangesResolveAlongTheSelectedSchema(t *testing.T) {
	for schema, want := range map[string]string{"": "public", "s1": "s1"} {
		changes, err := Engine.ExtractChanges(changeEngineRequest(schema), parseForChanges(t, "UPDATE t SET a = 1;"))
		if err != nil {
			t.Fatal(err)
		}
		if len(changes.Resources) != 1 || changes.Resources[0].Schema != want || changes.DMLCount != 1 {
			t.Fatalf("schema %q: changes = %+v", schema, changes)
		}
	}
}

func TestEngineExtractChangesFindTheTableOfAnIndex(t *testing.T) {
	changes, err := Engine.ExtractChanges(changeEngineRequest(""), parseForChanges(t, "DROP INDEX s1_idx; DROP INDEX s1.s1_idx;"))
	if err != nil {
		t.Fatal(err)
	}
	if len(changes.Resources) != 1 || changes.Resources[0].Schema != "s1" || changes.Resources[0].Table != "t" {
		t.Fatalf("changes = %+v", changes.Resources)
	}
}

func TestEngineExtractChangesWithoutSyncedMetadataResolveInPublic(t *testing.T) {
	request := changeEngineRequest("")
	request.Database = nil
	changes, err := Engine.ExtractChanges(request, parseForChanges(t, "UPDATE t SET a = 1;"))
	if err != nil {
		t.Fatal(err)
	}
	if want := (analysis.ChangedResource{Database: "db", Schema: "public", Table: "t"}); len(changes.Resources) != 1 || changes.Resources[0] != want {
		t.Fatalf("changes = %+v", changes.Resources)
	}
}

func TestEngineExtractChangesNeedPostgreSQLNodes(t *testing.T) {
	for _, node := range []any{nil, "not a node"} {
		_, err := Engine.ExtractChanges(changeEngineRequest(""), []analysis.ParsedStatement{{Node: node}})
		if err == nil || err.Error() != "expected AST for PostgreSQL" {
			t.Fatalf("node %v: err = %v", node, err)
		}
	}
}

func backupEngineCatalog() analysis.Catalog {
	db := &metadata.DatabaseSchemaMetadata{Name: "db", SearchPath: `"$user", public`, Schemas: []*metadata.SchemaMetadata{{
		Name: "public",
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "a", Type: "int"}},
			Indexes: []*metadata.IndexMetadata{{Name: "t_pk", Primary: true, Unique: true, Expressions: []string{"id"}}},
		}},
	}}}
	return analysis.Catalog{GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
		if name != "db" {
			return nil, nil
		}
		return &analysis.Database{Name: name, Metadata: db, ObjectCaseSensitive: true}, nil
	}}
}

func TestEngineBackupsRoundTripThroughRestoreSQL(t *testing.T) {
	script := "SET ROLE admin;\nUPDATE t SET a = 1;"
	backups, err := Engine.Backups(context.Background(), analysis.BackupRequest{DefaultDatabase: "db", BackupDatabase: "bbdataarchive", TablePrefix: "p", Catalog: backupEngineCatalog()}, script)
	if err != nil {
		t.Fatal(err)
	}
	if len(backups) != 1 || backups[0].SourceSchema != "public" || backups[0].Start != (analysis.Position{Line: 2, Column: 0}) || backups[0].End != (analysis.Position{Line: 2, Column: 19}) {
		t.Fatalf("backups = %+v", backups)
	}
	if !strings.HasPrefix(backups[0].Statement, "SET ROLE admin;CREATE TABLE ") {
		t.Fatalf("backup = %s", backups[0].Statement)
	}
	sql, err := Engine.RestoreSQL(context.Background(), analysis.RestoreRequest{
		Script: script, SourceDatabase: "db", SourceTable: "t", BackupSchema: "bbdataarchive", BackupTable: backups[0].BackupTable,
		Start: backups[0].Start, End: backups[0].End, Catalog: backupEngineCatalog(),
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(sql, "SET ROLE admin;\n") || !strings.Contains(sql, `"public"."t"`) {
		t.Fatalf("sql = %s", sql)
	}
}

func TestEngineRestoreSQLCoversEveryUpdateOfTheTable(t *testing.T) {
	db := &metadata.DatabaseSchemaMetadata{Name: "db", SearchPath: "public", Schemas: []*metadata.SchemaMetadata{
		{Name: "public", Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "z", Type: "int"}}}}},
		{Name: "s1", Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "a", Type: "int"}, {Name: "b", Type: "int"}},
			Indexes: []*metadata.IndexMetadata{
				{Name: "t_pk", Primary: true, Unique: true, IsConstraint: true, Expressions: []string{"id"}},
				{Name: "t_b_key", Unique: true, IsConstraint: true, Expressions: []string{"b"}},
			},
		}}},
	}}
	catalog := analysis.Catalog{GetDatabase: func(context.Context, string) (*analysis.Database, error) {
		return &analysis.Database{Name: "db", Metadata: db, ObjectCaseSensitive: true}, nil
	}}
	// The second UPDATE of s1.t changes the primary key, so the conflict key
	// is t_b_key. The unqualified t is public.t, whose column is no column of
	// s1.t, and u resolves to no table.
	script := "UPDATE s1.t SET a = 1 WHERE id = 1;\nUPDATE t SET z = 1;\nUPDATE u SET z = 1;\nUPDATE s1.t SET id = 5 WHERE id = 2;"
	sql, err := Engine.RestoreSQL(context.Background(), analysis.RestoreRequest{
		Script: script, SourceDatabase: "db", SourceSchema: "s1", SourceTable: "t", BackupSchema: "bbdataarchive", BackupTable: "b",
		Start: analysis.Position{Line: 1, Column: 0}, End: analysis.Position{Line: 4, Column: 36}, Catalog: catalog,
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `INSERT INTO "s1"."t" ("id", "a", "b") SELECT "id", "a", "b" FROM "bbdataarchive"."b" ON CONFLICT ON CONSTRAINT "t_b_key" DO UPDATE SET "a" = EXCLUDED."a", "id" = EXCLUDED."id";`
	if !strings.HasSuffix(sql, "\n*/\n"+want) {
		t.Fatalf("sql = %q", sql)
	}
}

func TestEngineRestoreSQLNeedsAStatementInRange(t *testing.T) {
	_, err := Engine.RestoreSQL(context.Background(), analysis.RestoreRequest{
		Script: "UPDATE t SET a = 1;", SourceDatabase: "db", SourceTable: "t",
		Start: analysis.Position{Line: 2}, End: analysis.Position{Line: 3}, Catalog: backupEngineCatalog(),
	})
	if err == nil || err.Error() != "no original SQL" {
		t.Fatalf("err = %v", err)
	}
	if _, err := Engine.Backups(context.Background(), analysis.BackupRequest{DefaultDatabase: "other", Catalog: backupEngineCatalog()}, "UPDATE t SET a = 1;"); err == nil ||
		err.Error() != `failed to prepare transformation: database metadata for database "other" not found (database not synced)` {
		t.Fatalf("err = %v", err)
	}
}

// commentedName holds every character a backup comment's statement escapes.
const commentedName = "a'b\"c\\"

func TestBackupComment(t *testing.T) {
	tests := []struct {
		request analysis.BackupCommentRequest
		want    string
	}{
		{
			analysis.BackupCommentRequest{BackupDatabase: "bbdataarchive", BackupTable: "_t", Label: "task 101", SourceDatabase: "db", SourceSchema: "s", SourceTable: "test"},
			`COMMENT ON TABLE "bbdataarchive"."_t" IS 'task 101, source table (s, test)'`,
		},
		{
			analysis.BackupCommentRequest{BackupDatabase: "bbdataarchive", BackupTable: "_t", Label: "task 101", SourceDatabase: "db", SourceTable: "test"},
			`COMMENT ON TABLE "bbdataarchive"."_t" IS 'task 101, source table (public, test)'`,
		},
		{
			analysis.BackupCommentRequest{BackupDatabase: commentedName, BackupTable: commentedName, Label: "task 1", SourceSchema: commentedName, SourceTable: commentedName},
			`COMMENT ON TABLE "a'b""c\"."a'b""c\" IS E'task 1, source table (a''b"c\\, a''b"c\\)'`,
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
	db := testcontainer.Open(t)
	table := quoteIdentifier(commentedName) + "." + quoteIdentifier(commentedName)
	if _, err := db.Exec("CREATE SCHEMA " + quoteIdentifier(commentedName) + "; CREATE TABLE " + table + " (id INT)"); err != nil {
		t.Fatal(err)
	}
	statement, err := Engine.BackupComment(analysis.BackupCommentRequest{BackupDatabase: commentedName, BackupTable: commentedName, Label: "task 1", SourceSchema: commentedName, SourceTable: commentedName})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
	var comment string
	if err := db.QueryRow("SELECT obj_description($1::regclass, 'pg_class')", table).Scan(&comment); err != nil {
		t.Fatal(err)
	}
	if want := analysis.BackupCommentText("task 1", commentedName, commentedName); comment != want {
		t.Errorf("comment = %q, want %q", comment, want)
	}
}
