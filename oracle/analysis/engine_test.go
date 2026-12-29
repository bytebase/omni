package analysis

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oracle/ast"
	"github.com/bytebase/omni/oracle/internal/testcontainer"
)

func TestEngineSplitAndParse(t *testing.T) {
	script := "SELECT 1 FROM DUAL;\n;\nSELECT 2 FROM DUAL;"
	segments := SplitStatements(script)
	if len(segments) != 3 || segments[0].Text != "SELECT 1 FROM DUAL" || !segments[1].Empty || segments[2].Text != "\nSELECT 2 FROM DUAL" {
		t.Fatalf("Split = %+v", segments)
	}

	parsed, err := Engine.Parse(script)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 2 || parsed[1].Text != "\nSELECT 2 FROM DUAL" {
		t.Fatalf("Parse kept %d statements: %+v", len(parsed), parsed)
	}
	if _, ok := parsed[0].Node.(*ast.SelectStmt); !ok {
		t.Fatalf("node = %T, want the statement inside the RawStmt", parsed[0].Node)
	}
	if parsed, err := Engine.Parse(""); err != nil || parsed != nil {
		t.Fatalf("Parse of an empty script = %#v, %v", parsed, err)
	}
}

func TestEngineParseErrorIsPositionedInTheScript(t *testing.T) {
	for _, tc := range []struct {
		script string
		want   analysis.Position
	}{
		// A column on the segment's first line moves by the segment's column.
		{"SELECT 1 FROM DUAL; SELECT * FROM", analysis.Position{Line: 1, Column: 34}},
		{"SELECT 1 FROM DUAL;\n  SELECT * FROM", analysis.Position{Line: 2, Column: 16}},
	} {
		_, err := Engine.Parse(tc.script)
		var syntaxErr *analysis.SyntaxError
		if !errors.As(err, &syntaxErr) {
			t.Fatalf("Parse(%q) err = %v", tc.script, err)
		}
		if syntaxErr.Position != tc.want || syntaxErr.RawMessage != "syntax error at end of input" {
			t.Fatalf("Parse(%q) err = %+v", tc.script, syntaxErr)
		}
	}
	_, err := Engine.Parse("SELECT 1 FROM DUAL;\n  SELECT * FROM")
	if err.Error() != "Syntax error at line 2:16: syntax error at end of input" {
		t.Fatalf("message = %q", err.Error())
	}
}

func TestEngineDiagnose(t *testing.T) {
	if diagnostics := Engine.Diagnose("SELECT 1 FROM DUAL;"); diagnostics == nil || len(diagnostics) != 0 {
		t.Fatalf("Diagnose of valid SQL = %#v", diagnostics)
	}
	diagnostics := Engine.Diagnose("SELECT 1 FROM DUAL;\nSELECT * FROM")
	if len(diagnostics) != 1 || diagnostics[0].Start != (analysis.Position{Line: 2, Column: 14}) || diagnostics[0].Message != "syntax error at end of input" {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
}

func TestEngineValidateQuery(t *testing.T) {
	if readOnly, returnsData, err := Engine.ValidateQuery("SELECT 1 FROM DUAL"); err != nil || !readOnly || !returnsData {
		t.Fatalf("ValidateQuery = %v %v %v", readOnly, returnsData, err)
	}
	_, _, err := Engine.ValidateQuery("SELECT 1 FROM DUAL;\nSELECT * FROM")
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) || syntaxErr.Message != "Syntax error at line 2:14: syntax error at end of input" {
		t.Fatalf("ValidateQuery err = %#v", err)
	}
	readOnly, _, err := Engine.ValidateQuery("SELECT 1 FROM DUAL\x00; DELETE FROM t")
	if err == nil || readOnly {
		t.Fatalf("ValidateQuery on NUL-smuggled DELETE = readOnly=%v err=%v, want error", readOnly, err)
	}
}

func oracleChangeStatements(t *testing.T, script string) []analysis.ParsedStatement {
	t.Helper()
	statements, err := Engine.Parse(script)
	if err != nil {
		t.Fatal(err)
	}
	return statements
}

// oracleSpanCatalog has APP on the connected instance i and SCHEMA1 on remote,
// which i's link REMOTE reaches; reads counts each instance database read.
func oracleSpanCatalog(reads map[string]int) analysis.Catalog {
	instances := map[string]map[string]*metadata.DatabaseSchemaMetadata{
		"i": {"APP": {Name: "APP", Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "T", Columns: []*metadata.ColumnMetadata{{Name: "A"}}}},
		}}}},
		"remote": {"SCHEMA1": {Name: "SCHEMA1", Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "LT1", Columns: []*metadata.ColumnMetadata{{Name: "LC1"}}}},
			Views:  []*metadata.ViewMetadata{{Name: "LV1", Definition: "SELECT LC1 FROM LT1"}},
		}}}},
	}
	return analysis.Catalog{
		GetInstanceDatabase: func(_ context.Context, instance, name string) (*analysis.Database, error) {
			reads[instance+"."+name]++
			if m := instances[instance][name]; m != nil {
				return &analysis.Database{Name: name, Metadata: m, ObjectCaseSensitive: true}, nil
			}
			return nil, nil
		},
		GetLinkedDatabase: func(_ context.Context, instance, link, schema string) (*analysis.Database, error) {
			if instance != "i" || link != "REMOTE" || instances["remote"][schema] == nil {
				return nil, nil
			}
			return &analysis.Database{Name: schema, Metadata: instances["remote"][schema], ObjectCaseSensitive: true, Instance: "remote"}, nil
		},
	}
}

func oracleQuerySpans(t *testing.T, reads map[string]int, texts ...string) []*analysis.ResolvedSpan {
	t.Helper()
	statements := make([]analysis.QuerySpanStatement, 0, len(texts))
	for _, text := range texts {
		statements = append(statements, analysis.QuerySpanStatement{Text: text})
	}
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{Instance: "i", DefaultDatabase: "APP", Catalog: oracleSpanCatalog(reads)}, statements)
	if err != nil {
		t.Fatal(err)
	}
	return spans
}

func TestEngineQuerySpansReadEachInstanceDatabaseOncePerScript(t *testing.T) {
	reads := map[string]int{}
	spans := oracleQuerySpans(t, reads, "SELECT A FROM T", "SELECT A FROM APP.T")
	for _, span := range spans {
		if !span.SourceColumns[analysis.ColumnResource{Database: "APP", Table: "T"}] {
			t.Fatalf("span = %+v", span)
		}
	}
	if !reflect.DeepEqual(reads, map[string]int{"i.APP": 1}) {
		t.Fatalf("reads = %v", reads)
	}
}

func TestEngineQuerySpansResolveALinkedViewOnTheInstanceTheLinkReaches(t *testing.T) {
	reads := map[string]int{}
	span := oracleQuerySpans(t, reads, "SELECT * FROM SCHEMA1.LV1@REMOTE")[0]
	if !span.SourceColumns[analysis.ColumnResource{Instance: "remote", Server: "REMOTE", Database: "SCHEMA1", Table: "LV1"}] {
		t.Fatalf("source columns = %v", span.SourceColumns)
	}
	if len(span.Results) != 1 || !span.Results[0].SourceColumns[analysis.ColumnResource{Database: "SCHEMA1", Table: "LT1", Column: "LC1"}] {
		t.Fatalf("results = %+v", span.Results)
	}
	if reads["remote.SCHEMA1"] == 0 || reads["i.SCHEMA1"] != 0 {
		t.Fatalf("reads = %v", reads)
	}
}

func TestEngineQuerySpansKeepAnUnresolvedLinkAsWritten(t *testing.T) {
	span := oracleQuerySpans(t, map[string]int{}, "DELETE FROM SCHEMA1.LT1@NOLINK")[0]
	if !reflect.DeepEqual(span.SourceColumns, analysis.ColumnSet{{Server: "NOLINK", Database: "SCHEMA1", Table: "LT1"}: true}) {
		t.Fatalf("source columns = %v", span.SourceColumns)
	}
}

func TestEngineQuerySpansPositionASyntaxError(t *testing.T) {
	_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{Instance: "i", DefaultDatabase: "APP", Catalog: oracleSpanCatalog(map[string]int{})}, []analysis.QuerySpanStatement{{Text: "SELECT * FROM", Start: analysis.Position{Line: 3, Column: 1}}})
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) || syntaxErr.Position != (analysis.Position{Line: 3, Column: 14}) {
		t.Fatalf("err = %T %v", err, err)
	}
}

func oracleChangeDatabase() *analysis.Database {
	table := &metadata.TableMetadata{Name: "T", Indexes: []*metadata.IndexMetadata{{Name: "T_IDX"}}}
	return &analysis.Database{Name: "ORCL", ObjectCaseSensitive: true, Metadata: &metadata.DatabaseSchemaMetadata{
		Name: "ORCL", Schemas: []*metadata.SchemaMetadata{{Name: "S1", Tables: []*metadata.TableMetadata{table}}},
	}}
}

func TestEngineExtractChangesTakeTheDefaultDatabaseAsTheSchema(t *testing.T) {
	changes, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "S1", DefaultSchema: "S2"}, oracleChangeStatements(t, "UPDATE t SET a = 1;"))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(changes.Resources, []analysis.ChangedResource{{Database: "S1", Table: "T"}}) || changes.DMLCount != 1 {
		t.Fatalf("changes = %+v", changes)
	}
	if !reflect.DeepEqual(changes.DMLStatements, []analysis.DMLStatement{{Text: "UPDATE t SET a = 1;", Shape: "UPDATE t SET a = ? ;"}}) {
		t.Fatalf("DML statements = %+v", changes.DMLStatements)
	}
}

func TestEngineExtractChangesFindTheTableOfADroppedIndex(t *testing.T) {
	request := analysis.ChangeRequest{DefaultDatabase: "S1", Database: oracleChangeDatabase()}
	changes, err := Engine.ExtractChanges(request, oracleChangeStatements(t, `DROP INDEX t_idx; DROP INDEX s1.t_idx; DROP INDEX "t_idx"; DROP INDEX s2.t_idx;`))
	if err != nil {
		t.Fatal(err)
	}
	want := []analysis.ChangedResource{{Database: "S1", Table: "T"}, {Database: "S1", Table: "T"}}
	if !reflect.DeepEqual(changes.Resources, want) {
		t.Fatalf("changes = %+v", changes.Resources)
	}
	request.Database = nil
	if changes, err := Engine.ExtractChanges(request, oracleChangeStatements(t, "DROP INDEX t_idx;")); err != nil || len(changes.Resources) != 0 {
		t.Fatalf("without metadata: changes = %+v, err = %v", changes, err)
	}
}

func TestEngineExtractChangesSkipANilOrForeignNode(t *testing.T) {
	changes, err := Engine.ExtractChanges(analysis.ChangeRequest{}, []analysis.ParsedStatement{{Node: nil}, {Node: "not a node"}})
	if err != nil || len(changes.Resources) != 0 || changes.DMLCount != 0 {
		t.Fatalf("changes = %+v, err = %v", changes, err)
	}
}

func oracleBackupCatalog() analysis.Catalog {
	db := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "NUMBER"}, {Name: "a", Type: "NUMBER"}},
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

func oracleBackups(t *testing.T, version string, script string) []analysis.Backup {
	t.Helper()
	backups, err := Engine.Backups(context.Background(), analysis.BackupRequest{SourceDatabase: "db", BackupDatabase: "BBDATAARCHIVE", TablePrefix: "p", Version: version}, script)
	if err != nil {
		t.Fatal(err)
	}
	return backups
}

func oracleRestoreRequest(script string, backup analysis.Backup) analysis.RestoreRequest {
	return analysis.RestoreRequest{
		Script: script, SourceDatabase: "db", SourceTable: backup.SourceTable, BackupDatabase: "BBDATAARCHIVE", BackupTable: backup.BackupTable,
		Start: backup.Start, End: backup.End, Catalog: oracleBackupCatalog(),
	}
}

// The restore quotes only the range's statements on the source table.
func TestEngineBackupsRoundTripThroughRestoreSQL(t *testing.T) {
	script := "UPDATE \"t\" SET \"a\" = 1 WHERE \"id\" = 1;\nDELETE FROM \"t1\";\nUPDATE \"t\" SET \"a\" = 2;"
	backups := oracleBackups(t, "", script)
	if len(backups) != 2 || backups[0].SourceTable != "t" || backups[0].Start != (analysis.Position{Line: 1, Column: 0}) || backups[0].End != (analysis.Position{Line: 3, Column: 21}) {
		t.Fatalf("backups = %+v", backups)
	}
	sql, err := Engine.RestoreSQL(context.Background(), oracleRestoreRequest(script, backups[0]))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(sql, "/*\nOriginal SQL:\nUPDATE \"t\" SET \"a\" = 1 WHERE \"id\" = 1\nUPDATE \"t\" SET \"a\" = 2\n*/\n") ||
		!strings.Contains(sql, `MERGE INTO "db"."t"`) || !strings.Contains(sql, `"BBDATAARCHIVE"."`+backups[0].BackupTable+`"`) {
		t.Fatalf("sql = %s", sql)
	}
}

func TestEngineRestoreSQLCoversEveryUpdateOfTheTable(t *testing.T) {
	db := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{
			Name:    "t",
			Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "NUMBER"}, {Name: "a", Type: "NUMBER"}, {Name: "b", Type: "NUMBER"}},
			Indexes: []*metadata.IndexMetadata{
				{Name: "t_pk", Primary: true, Unique: true, Expressions: []string{"id"}},
				{Name: "t_b", Unique: true, Expressions: []string{"b"}},
			},
		}},
	}}}
	// The second UPDATE of t changes the primary key, so t_b keys the MERGE.
	script := "UPDATE \"t\" SET \"a\" = 1 WHERE \"id\" = 1;\nUPDATE \"t1\" SET \"z\" = 1;\nUPDATE \"t\" SET \"id\" = 5 WHERE \"id\" = 2;"
	backups := oracleBackups(t, "", script)
	if len(backups) != 2 || backups[0].SourceTable != "t" {
		t.Fatalf("backups = %+v", backups)
	}
	request := oracleRestoreRequest(script, backups[0])
	request.Catalog = analysis.Catalog{GetDatabase: func(context.Context, string) (*analysis.Database, error) {
		return &analysis.Database{Name: "db", Metadata: db, ObjectCaseSensitive: true}, nil
	}}
	sql, err := Engine.RestoreSQL(context.Background(), request)
	if err != nil {
		t.Fatal(err)
	}
	want := "MERGE INTO \"db\".\"t\" t\nUSING \"BBDATAARCHIVE\".\"" + backups[0].BackupTable + "\" b\n  ON( t.\"b\" = b.\"b\")\n" +
		"WHEN MATCHED THEN\n  UPDATE SET t.\"a\" = b.\"a\", t.\"id\" = b.\"id\"\nWHEN NOT MATCHED THEN\n INSERT (\"id\", \"a\", \"b\") VALUES (b.\"id\", b.\"a\", b.\"b\");"
	if !strings.HasSuffix(sql, "\n*/\n"+want) {
		t.Fatalf("sql = %s", sql)
	}
}

func TestEngineBackupsEndAtTheLastCharacterOrAfterAMultiByteOne(t *testing.T) {
	for script, want := range map[string]analysis.Position{
		`DELETE FROM "t" WHERE 2 = a;`: {Line: 1, Column: 26},
		`DELETE FROM "t" WHERE 2 = 名;`: {Line: 1, Column: 27},
	} {
		if backups := oracleBackups(t, "", script); len(backups) != 1 || backups[0].End != want {
			t.Fatalf("%s: backups = %+v", script, backups)
		}
	}
}

func TestEngineBackupsCapTheTableNameByTheVersion(t *testing.T) {
	script := `UPDATE "` + strings.Repeat("a", 40) + `" SET "a" = 1;`
	for _, version := range []string{"", "12.1.0.2.0", "19c"} {
		if backups := oracleBackups(t, version, script); len(backups) != 1 || len(backups[0].BackupTable) > 30 {
			t.Fatalf("version %q: backups = %+v", version, backups)
		}
	}
	if backups := oracleBackups(t, "Oracle Database 12c Release 12.2.0.1.0", script); len(backups) != 1 || len(backups[0].BackupTable) <= 30 {
		t.Fatalf("12.2: backups = %+v", backups)
	}
}

func TestEngineRestoreSQLErrors(t *testing.T) {
	script := `UPDATE "t" SET "a" = 1;`
	request := oracleRestoreRequest(script, analysis.Backup{SourceTable: "t1", BackupTable: "p_t", Start: analysis.Position{Line: 1}, End: analysis.Position{Line: 2}})
	if _, err := Engine.RestoreSQL(context.Background(), request); err == nil || err.Error() != "no DML statement found in extracted SQL" {
		t.Fatalf("err = %v", err)
	}
	request.SourceTable, request.SourceDatabase = "t", "other"
	if _, err := Engine.RestoreSQL(context.Background(), request); err == nil || err.Error() != `database metadata for database "other" not found (database not synced)` {
		t.Fatalf("err = %v", err)
	}
	request.Script = `UPDATE "t" SET "a" = (`
	if _, err := Engine.RestoreSQL(context.Background(), request); err == nil || !strings.HasPrefix(err.Error(), "failed to extract single SQL: failed to prepare transformation: ") {
		t.Fatalf("err = %v", err)
	}
}

func TestEngineQuerySpansWithoutADatabaseLookupFailCleanly(t *testing.T) {
	_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB"}, []analysis.QuerySpanStatement{{Text: "SELECT A FROM T"}})
	if err == nil || !strings.Contains(err.Error(), "the catalog cannot look databases up") {
		t.Fatalf("err = %v", err)
	}
	if _, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB"}, []analysis.QuerySpanStatement{{Text: "SELECT 1 FROM DUAL"}}); err != nil {
		t.Fatalf("a statement that reads no table needs no lookup: %v", err)
	}
}

// oracleSynonymCatalog has APP, with its private synonyms and the instance's
// public ones, and OTHER on the connected instance i.
func oracleSynonymCatalog(objectCaseSensitive bool) analysis.Catalog {
	databases := map[string]*metadata.DatabaseSchemaMetadata{
		"APP": {
			Name: "APP",
			Schemas: []*metadata.SchemaMetadata{{
				Tables: []*metadata.TableMetadata{{Name: "T", Columns: []*metadata.ColumnMetadata{{Name: "A"}}}},
				Views:  []*metadata.ViewMetadata{{Name: "V", Definition: "SELECT A FROM T"}},
				Synonyms: []*metadata.SynonymMetadata{
					{Name: "S", TargetSchema: "APP", TargetName: "T"},
					{Name: "SV", TargetSchema: "APP", TargetName: "V"},
					{Name: "GONE", TargetSchema: "APP", TargetName: "NOPE"},
					{Name: "T", TargetSchema: "OTHER", TargetName: "U"},
				},
			}},
			PublicSynonyms: []*metadata.SynonymMetadata{{Name: "PUB", TargetSchema: "OTHER", TargetName: "U"}},
		},
		"OTHER": {Name: "OTHER", Schemas: []*metadata.SchemaMetadata{{
			Tables: []*metadata.TableMetadata{{Name: "U", Columns: []*metadata.ColumnMetadata{{Name: "C"}}}},
		}}},
	}
	return analysis.Catalog{
		GetInstanceDatabase: func(_ context.Context, instance, name string) (*analysis.Database, error) {
			if m := databases[name]; instance == "i" && m != nil {
				return &analysis.Database{Name: name, Metadata: m, ObjectCaseSensitive: objectCaseSensitive}, nil
			}
			return nil, nil
		},
	}
}

func oracleSynonymSpan(t *testing.T, objectCaseSensitive bool, text string) *analysis.ResolvedSpan {
	t.Helper()
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{Instance: "i", DefaultDatabase: "APP", Catalog: oracleSynonymCatalog(objectCaseSensitive)}, []analysis.QuerySpanStatement{{Text: text}})
	if err != nil {
		t.Fatal(err)
	}
	return spans[0]
}

func TestEngineQuerySpansResolveAPrivateSynonymToItsTable(t *testing.T) {
	for _, text := range []string{"SELECT A FROM S", "SELECT A FROM APP.S", "SELECT S.A FROM S"} {
		span := oracleSynonymSpan(t, true, text)
		if span.NotFoundError != nil {
			t.Fatalf("%s: not found = %v", text, span.NotFoundError)
		}
		if !reflect.DeepEqual(span.SourceColumns, analysis.ColumnSet{{Database: "APP", Table: "T"}: true}) {
			t.Fatalf("%s: source columns = %v", text, span.SourceColumns)
		}
		if len(span.Results) != 1 || !reflect.DeepEqual(span.Results[0].SourceColumns, analysis.ColumnSet{{Database: "APP", Table: "T", Column: "A"}: true}) {
			t.Fatalf("%s: results = %+v", text, span.Results)
		}
	}
}

func TestEngineQuerySpansResolveAPublicSynonymToATableInAnotherSchema(t *testing.T) {
	span := oracleSynonymSpan(t, true, "SELECT C FROM PUB")
	if span.NotFoundError != nil {
		t.Fatalf("not found = %v", span.NotFoundError)
	}
	if !reflect.DeepEqual(span.SourceColumns, analysis.ColumnSet{{Database: "OTHER", Table: "U"}: true}) {
		t.Fatalf("source columns = %v", span.SourceColumns)
	}
	if len(span.Results) != 1 || !reflect.DeepEqual(span.Results[0].SourceColumns, analysis.ColumnSet{{Database: "OTHER", Table: "U", Column: "C"}: true}) {
		t.Fatalf("results = %+v", span.Results)
	}
	// A public synonym answers an unqualified name only.
	if oracleSynonymSpan(t, true, "SELECT C FROM APP.PUB").NotFoundError == nil {
		t.Fatal("APP.PUB resolved through the public synonym")
	}
}

func TestEngineQuerySpansResolveASynonymToAView(t *testing.T) {
	span := oracleSynonymSpan(t, true, "SELECT A FROM SV")
	if !reflect.DeepEqual(span.SourceColumns, analysis.ColumnSet{{Database: "APP", Table: "V"}: true}) {
		t.Fatalf("source columns = %v", span.SourceColumns)
	}
	if !reflect.DeepEqual(span.TablesBehindViews, analysis.ColumnSet{{Database: "APP", Table: "T"}: true}) {
		t.Fatalf("tables behind views = %v", span.TablesBehindViews)
	}
	if len(span.Results) != 1 || !reflect.DeepEqual(span.Results[0].SourceColumns, analysis.ColumnSet{{Database: "APP", Table: "T", Column: "A"}: true}) {
		t.Fatalf("results = %+v", span.Results)
	}
}

// CREATE FORCE VIEW stores a view over one that does not exist yet, so two views
// may read each other. Following them for ever overflows the stack, which kills
// the process.
func TestEngineQuerySpansRefuseViewsThatReadEachOther(t *testing.T) {
	columns := []*metadata.ColumnMetadata{{Name: "A", Type: "NUMBER"}}
	app := &analysis.Database{Name: "APP", ObjectCaseSensitive: true, Metadata: &metadata.DatabaseSchemaMetadata{Name: "APP", Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{Name: "T", Columns: columns}},
		Views: []*metadata.ViewMetadata{
			{Name: "V", Definition: "SELECT A FROM W", Columns: columns},
			{Name: "W", Definition: "SELECT A FROM V", Columns: columns},
			{Name: "OVER_M", Definition: "SELECT A FROM M", Columns: columns},
			{Name: "TWICE", Definition: "SELECT X.A FROM ONCE X JOIN ONCE Y ON X.A = Y.A", Columns: columns},
			{Name: "ONCE", Definition: "SELECT A FROM T", Columns: columns},
		},
		MaterializedViews: []*metadata.MaterializedViewMetadata{{Name: "M", Definition: "SELECT A FROM OVER_M"}},
	}}}}
	request := analysis.QuerySpanRequest{Instance: "i", DefaultDatabase: "APP", Catalog: analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"APP"}, nil },
		GetInstanceDatabase: func(_ context.Context, _, name string) (*analysis.Database, error) {
			if name != "APP" {
				return nil, nil
			}
			return app, nil
		},
	}}
	for _, tc := range []struct{ view, cycle string }{
		{"V", `cyclic view reference detected while resolving "V"`},
		{"M", `cyclic view reference detected while resolving "M"`},
		{"TWICE", ""}, // reads one view twice, and never itself
	} {
		_, err := Engine.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{{Text: "SELECT A FROM " + tc.view}})
		switch {
		case tc.cycle == "" && err != nil:
			t.Errorf("%s: %v", tc.view, err)
		case tc.cycle != "" && (err == nil || !strings.Contains(err.Error(), tc.cycle)):
			t.Errorf("%s: error = %v, want %q", tc.view, err, tc.cycle)
		}
	}
}

func TestEngineQuerySpansReportASynonymWhoseTargetIsMissing(t *testing.T) {
	span := oracleSynonymSpan(t, true, "SELECT A FROM GONE")
	if span.NotFoundError == nil || *span.NotFoundError.Table != "GONE" {
		t.Fatalf("not found = %v", span.NotFoundError)
	}
}

func TestEngineQuerySpansPreferATableToASynonymOfItsName(t *testing.T) {
	span := oracleSynonymSpan(t, true, "SELECT A FROM T")
	if !reflect.DeepEqual(span.SourceColumns, analysis.ColumnSet{{Database: "APP", Table: "T"}: true}) {
		t.Fatalf("source columns = %v", span.SourceColumns)
	}
}

func TestEngineQuerySpansMatchSynonymsAsTheDatabaseMatchesTables(t *testing.T) {
	span := oracleSynonymSpan(t, false, `SELECT C FROM "pub"`)
	if !reflect.DeepEqual(span.SourceColumns, analysis.ColumnSet{{Database: "OTHER", Table: "U"}: true}) {
		t.Fatalf("case-insensitive source columns = %v", span.SourceColumns)
	}
	if oracleSynonymSpan(t, true, `SELECT C FROM "pub"`).NotFoundError == nil {
		t.Fatal(`"pub" resolved in a case-sensitive database`)
	}
}

func TestBackupComment(t *testing.T) {
	tests := []struct {
		request analysis.BackupCommentRequest
		want    string
	}{
		{
			analysis.BackupCommentRequest{BackupDatabase: "BBDATAARCHIVE", BackupTable: "_T", Label: "task 101", SourceDatabase: "APP", SourceTable: "TEST"},
			`COMMENT ON TABLE "BBDATAARCHIVE"."_T" IS 'task 101, source table (APP, TEST)'`,
		},
		{
			analysis.BackupCommentRequest{BackupDatabase: "BBDATAARCHIVE", BackupTable: "_T_A'B", Label: "task 1", SourceDatabase: "A'B", SourceTable: "A'B"},
			`COMMENT ON TABLE "BBDATAARCHIVE"."_T_A'B" IS 'task 1, source table (A''B, A''B)'`,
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
	db := testcontainer.Open(t, "SYSTEM")
	const name = "A'B c"
	if _, err := db.Exec("CREATE TABLE " + Engine.QuoteIdentifier(name) + " (id NUMBER)"); err != nil {
		t.Fatal(err)
	}
	statement, err := Engine.BackupComment(analysis.BackupCommentRequest{BackupDatabase: "SYSTEM", BackupTable: name, Label: "task 1", SourceDatabase: name, SourceTable: name})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(statement); err != nil {
		t.Fatalf("%s: %v", statement, err)
	}
	var comment string
	if err := db.QueryRow("SELECT COMMENTS FROM ALL_TAB_COMMENTS WHERE OWNER = 'SYSTEM' AND TABLE_NAME = " + quoteString(name)).Scan(&comment); err != nil {
		t.Fatal(err)
	}
	if want := analysis.BackupCommentText("task 1", name, name); comment != want {
		t.Errorf("comment = %q, want %q", comment, want)
	}
}
