package analysis

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/redshift/ast"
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
}

func TestEngineParseKeepsEmptySegmentsAndDropsOneHoldingNoStatement(t *testing.T) {
	// The lexer stops at a NUL byte, so the last segment holds no statement.
	parsed, err := Engine.Parse("SELECT 1; ;\nSELECT 2; \x00")
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 3 || parsed[1].Text != " ;" || !parsed[1].Empty || parsed[1].Node != nil || parsed[2].Text != "\nSELECT 2;" {
		t.Fatalf("Parse = %+v", parsed)
	}
	if _, ok := parsed[0].Node.(*ast.SelectStmt); !ok {
		t.Fatalf("node = %T", parsed[0].Node)
	}
}

func TestEngineParseErrorIsPositionedInTheScript(t *testing.T) {
	for script, want := range map[string]analysis.SyntaxError{
		"SELECT 1; SELECT * FROM": {
			Position:   analysis.Position{Line: 1, Column: 24},
			Message:    "Syntax error at line 1: syntax error at end of input",
			RawMessage: "syntax error at end of input",
		},
		"SELECT 1;\n  SELECT * FROM t WHERE;": {
			Position:   analysis.Position{Line: 2, Column: 24},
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

func TestEngineValidateQueryPositionsASyntaxErrorInTheScript(t *testing.T) {
	if readOnly, returnsData, err := Engine.ValidateQuery("SET search_path TO public"); err != nil || !readOnly || returnsData {
		t.Fatalf("ValidateQuery(SET) = %v %v %v", readOnly, returnsData, err)
	}
	_, _, err := Engine.ValidateQuery("SELECT 1;\n  SELECT * FROM;")
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("err = %v", err)
	}
	if syntaxErr.Position != (analysis.Position{Line: 2, Column: 16}) || syntaxErr.Message != `Syntax error at line 2: syntax error at or near ";"` || syntaxErr.RawMessage != `syntax error at or near ";"` {
		t.Fatalf("err = %+v", syntaxErr)
	}
}

func TestEngineDiagnoseAndRanges(t *testing.T) {
	if diagnostics := Engine.Diagnose("SELECT 1;"); diagnostics == nil || len(diagnostics) != 0 {
		t.Fatalf("Diagnose of valid SQL = %#v", diagnostics)
	}
	diagnostics := Engine.Diagnose("SELECT 1;\nSELECT * FROM")
	if len(diagnostics) != 1 || diagnostics[0].Start.Line != 2 || diagnostics[0].Severity != analysis.SeverityError || diagnostics[0].Message != "syntax error at end of input" {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
	if ranges := Engine.StatementRanges("SELECT 1;\n  SELECT 2;"); len(ranges) != 2 || ranges[1].Start != (analysis.LSPPosition{Line: 1, Character: 2}) {
		t.Fatalf("StatementRanges = %+v", ranges)
	}
	if ranges := Engine.StatementRanges(";"); ranges != nil {
		t.Fatalf("StatementRanges of no statement = %+v", ranges)
	}
	// An LSP character counts UTF-16 units: the emoji is two.
	if ranges := Engine.StatementRanges("/*🙂*/ SELECT 1;"); len(ranges) != 1 || ranges[0].Start != (analysis.LSPPosition{Character: 7}) || ranges[0].End != (analysis.LSPPosition{Character: 16}) {
		t.Fatalf("StatementRanges after an emoji = %+v", ranges)
	}
}

func TestEngineExplainAndLimit(t *testing.T) {
	for _, format := range []analysis.ExplainFormat{analysis.ExplainFormatDefault, analysis.ExplainFormatJSON, analysis.ExplainFormatXML} {
		if got, err := Engine.Explain("SELECT 1", format); err != nil || got != "EXPLAIN SELECT 1" {
			t.Fatalf("Explain(%d) = %q, %v", format, got, err)
		}
	}
	if _, err := Engine.Explain("EXPLAIN ANALYZE SELECT 1", analysis.ExplainFormatDefault); !errors.Is(err, analysis.ErrExplainAnalyzeExecutes) {
		t.Fatalf("Explain(EXPLAIN ANALYZE) err = %v", err)
	}
	if got := Engine.ResultLimit("SELECT 1", 10, ""); got != "SELECT 1 LIMIT 10" {
		t.Fatalf("ResultLimit = %q", got)
	}
	if got := Engine.ResultLimit("SELECT 1; SELECT 2;", 10, ""); got != "WITH result AS (\nSELECT 1; SELECT 2\n) SELECT * FROM result LIMIT 10;" {
		t.Fatalf("ResultLimit fallback = %q", got)
	}
}

func TestEngineExtractChangesReadTheScript(t *testing.T) {
	request := analysis.ChangeRequest{DefaultDatabase: "db", Script: "TRUNCATE t; INSERT INTO t VALUES (1), (2); SET search_path TO s1; DELETE FROM t;"}
	changes, err := Engine.ExtractChanges(request, nil)
	if err != nil {
		t.Fatal(err)
	}
	wantResources := []analysis.ChangedResource{
		{Database: "db", Schema: "public", Table: "t"},
		{Database: "db", Schema: "s1", Table: "t"},
		{Database: "db", Schema: "public", Table: "t", AffectsData: true},
	}
	if !slices.Equal(changes.Resources, wantResources) {
		t.Fatalf("resources = %+v", changes.Resources)
	}
	// The script's own extractor prefixes the search path, so SearchPath stays nil.
	wantDML := []analysis.DMLStatement{{Text: "SET LOCAL search_path TO \"s1\";\nDELETE FROM t;", Shape: "SET LOCAL search_path TO \"s1\" ; DELETE FROM t ;"}}
	if !reflect.DeepEqual(changes.DMLStatements, wantDML) || changes.DMLCount != 1 || changes.InsertCount != 2 {
		t.Fatalf("changes = %+v", changes)
	}
	if _, err := Engine.ExtractChanges(analysis.ChangeRequest{Script: "DELETE FROM"}, nil); err == nil {
		t.Fatal("want the script's syntax error")
	}
}

func redshiftSpanCatalog() analysis.Catalog {
	schema := func(name string, tables ...string) *metadata.SchemaMetadata {
		s := &metadata.SchemaMetadata{Name: name}
		for _, table := range tables {
			s.Tables = append(s.Tables, &metadata.TableMetadata{Name: table, Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}})
		}
		return s
	}
	db := &metadata.DatabaseSchemaMetadata{Name: "db", SearchPath: `"$user", s1, public`, Schemas: []*metadata.SchemaMetadata{schema("public", "t", "p"), schema("s1", "t"), schema("s2", "t"), schema("Mixed", "t")}}
	return analysis.Catalog{GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
		if name != "db" {
			return nil, nil
		}
		return &analysis.Database{Name: name, Metadata: db, ObjectCaseSensitive: true}, nil
	}}
}

func redshiftQuerySpan(t *testing.T, schema, statement string) *analysis.ResolvedSpan {
	t.Helper()
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", DefaultSchema: schema, Catalog: redshiftSpanCatalog()}, []analysis.QuerySpanStatement{{Text: statement}})
	if err != nil {
		t.Fatal(err)
	}
	return spans[0]
}

func TestEngineQuerySpansReplaceTheSearchPathWithASelectedSchema(t *testing.T) {
	for _, tc := range []struct{ schema, want string }{{"", "s1"}, {"public", "public"}, {"s2", "s2"}} {
		span := redshiftQuerySpan(t, tc.schema, "SELECT id FROM t")
		if !span.Results[0].SourceColumns[analysis.ColumnResource{Database: "db", Schema: tc.want, Table: "t", Column: "id"}] {
			t.Fatalf("schema %q: span = %+v", tc.schema, span)
		}
	}
	if span := redshiftQuerySpan(t, "s2", "SELECT id FROM p"); span.NotFoundError == nil {
		t.Fatalf("a selected schema must not fall back to public: span = %+v", span)
	}
}

func TestEngineQuerySpansCarryTheSearchPathAcrossTheScript(t *testing.T) {
	for _, tc := range []struct {
		name, schema string
		script       []string
		wantSchema   string
		wantTable    string
	}{
		{name: "SET", script: []string{"SET search_path TO s2", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "SET with =", script: []string{"SET search_path = s2", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "SET SESSION", script: []string{"SET SESSION search_path TO s2", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "SET LOCAL outside a transaction ends with its statement", script: []string{"SET LOCAL search_path TO s2", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "a later SET wins", script: []string{"SET search_path TO s2", "SET search_path TO public", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "RESET", script: []string{"SET search_path TO s2", "RESET search_path", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "RESET ALL", script: []string{"SET search_path TO s2", "RESET ALL", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "SET TO DEFAULT", script: []string{"SET search_path TO s2", "SET search_path TO DEFAULT", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "another setting", script: []string{"SET search_path TO s2", "RESET statement_timeout", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "the driver sets the selected schema before each statement", schema: "public", script: []string{"SET search_path TO s2", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "RESET restores the selected schema", schema: "public", script: []string{"SET search_path TO s2", "RESET search_path", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "a quoted schema", script: []string{`SET search_path TO "Mixed"`, "SELECT id FROM t"}, wantSchema: "Mixed"},
		{name: "a quoted $user", script: []string{`SET search_path TO "$user", s2`, "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "the first schema of many", script: []string{"SET search_path TO s2, public", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "a later schema of many", script: []string{"SET search_path TO s2, public", "SELECT id FROM p"}, wantSchema: "public", wantTable: "p"},
		{name: "SET LOCAL in a transaction", script: []string{"BEGIN", "SET LOCAL search_path TO s2", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "SET LOCAL ends at COMMIT", script: []string{"BEGIN", "SET LOCAL search_path TO s2", "COMMIT", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "SET LOCAL ends at ROLLBACK", script: []string{"BEGIN", "SET search_path TO public", "SET LOCAL search_path TO s2", "ROLLBACK", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "SET LOCAL ends at END", script: []string{"START TRANSACTION", "SET SESSION search_path TO public", "SET LOCAL search_path TO s2", "END", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "COMMIT keeps a SET", script: []string{"BEGIN", "SET search_path TO s2", "COMMIT", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "ROLLBACK undoes a SET", script: []string{"BEGIN", "SET search_path TO s2", "ROLLBACK", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "ABORT undoes a SET", script: []string{"SET search_path TO public", "BEGIN", "SET search_path TO s2", "ABORT", "SELECT id FROM t"}, wantSchema: "public"},
		{name: "ROLLBACK undoes a RESET", script: []string{"SET search_path TO s2", "BEGIN", "RESET search_path", "ROLLBACK", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "a nested BEGIN keeps the outer transaction", script: []string{"BEGIN", "SET search_path TO s2", "BEGIN", "ROLLBACK", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "TRUNCATE commits its transaction", script: []string{"BEGIN", "SET search_path TO s2", "TRUNCATE t", "ROLLBACK", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "TRUNCATE ends a SET LOCAL", script: []string{"BEGIN", "SET LOCAL search_path TO s2", "TRUNCATE t", "SELECT id FROM t"}, wantSchema: "s1"},
		{name: "ROLLBACK outside a transaction keeps a SET", script: []string{"SET search_path TO s2", "ROLLBACK", "SELECT id FROM t"}, wantSchema: "s2"},
		{name: "ROLLBACK restores the selected schema", schema: "public", script: []string{"BEGIN", "SET search_path TO s2", "ROLLBACK", "SELECT id FROM t"}, wantSchema: "public"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var statements []analysis.QuerySpanStatement
			for _, text := range tc.script {
				statements = append(statements, analysis.QuerySpanStatement{Text: text})
			}
			spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", DefaultSchema: tc.schema, Catalog: redshiftSpanCatalog()}, statements)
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

func TestEngineQuerySpansReportAMissingResourceTypedAndACatalogErrorAsALookupError(t *testing.T) {
	span := redshiftQuerySpan(t, "", "SELECT * FROM nope")
	if span.NotFoundError == nil || *span.NotFoundError.Table != "nope" || span.LookupError != nil {
		t.Fatalf("missing table: span = %+v", span)
	}
	span = redshiftQuerySpan(t, "", "SELECT nope FROM t")
	if span.NotFoundError != nil || span.LookupError == nil || !strings.Contains(span.LookupError.Error(), `column "nope" does not exist`) {
		t.Fatalf("missing column: span = %+v", span)
	}
}

func TestEngineQuerySpansNeedASyncedDefaultDatabase(t *testing.T) {
	statements := []analysis.QuerySpanStatement{{Text: "SELECT 1"}}
	_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "other", Catalog: redshiftSpanCatalog()}, statements)
	if err == nil || err.Error() != `database metadata for database "other" not found (database not synced)` {
		t.Fatalf("err = %v", err)
	}
	if _, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db"}, statements); err == nil {
		t.Fatal("a catalog without GetDatabase must fail")
	}
}

func TestEngineQuerySpansPositionASyntaxErrorInTheScript(t *testing.T) {
	text := "SELECT * FROM t WHERE"
	_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: redshiftSpanCatalog()}, []analysis.QuerySpanStatement{{Text: text, Start: analysis.Position{Line: 5, Column: 3}}})
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("err = %v", err)
	}
	if syntaxErr.Position != (analysis.Position{Line: 5, Column: 24}) || syntaxErr.Message != "Syntax error at line 5: syntax error at end of input" || err.Error() != "failed to get query span from statement: "+text+": "+syntaxErr.Message {
		t.Fatalf("err = %v at %+v", err, syntaxErr.Position)
	}
}

func TestEngineQuerySpansReturnAMixedTablesErrorUnwrapped(t *testing.T) {
	_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: redshiftSpanCatalog()}, []analysis.QuerySpanStatement{{Text: "SELECT * FROM pg_class JOIN t ON true"}})
	if err != analysis.ErrMixUserSystemTables {
		t.Fatalf("err = %v", err)
	}
}
