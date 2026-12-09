package analysis

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/doris/ast"
	"github.com/bytebase/omni/doris/parser"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/metadata"
)

func TestEngineSplitKeepsSemicolonsAndEmptySegments(t *testing.T) {
	script := "SELECT 1;\n;"
	segments := SplitStatements(script)
	if len(segments) != 2 || segments[0].Text != "SELECT 1;" || !segments[1].Empty {
		t.Fatalf("Split = %+v", segments)
	}
	for _, s := range segments {
		if script[s.Start:s.End] != s.Text {
			t.Fatalf("segment %+v does not tile the script", s)
		}
	}
}

func TestEngineParseKeepsEverySegment(t *testing.T) {
	parsed, err := Engine.Parse("SELECT 1;\n;\u00a0")
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed) != 3 || parsed[0].Text != "SELECT 1;" || !parsed[1].Empty || parsed[1].Node != nil || parsed[2].Text != "\u00a0" || !parsed[2].Empty || parsed[2].Node != nil {
		t.Fatalf("Parse = %+v", parsed)
	}
	if _, ok := parsed[0].Node.(*ast.SelectStmt); !ok {
		t.Fatalf("node = %T", parsed[0].Node)
	}
	if parsed, err := Engine.Parse(""); err != nil || parsed == nil || len(parsed) != 0 {
		t.Fatalf("Parse(\"\") = %#v, %v", parsed, err)
	}
	var syntaxErr *analysis.SyntaxError
	if _, err := Engine.Parse("SELECT 1; SELEC 2"); !errors.As(err, &syntaxErr) || syntaxErr.Position != (analysis.Position{Line: 1, Column: 11}) || syntaxErr.Message != "unknown or unsupported statement starting with SELEC" {
		t.Fatalf("Parse err = %+v", err)
	}
}

func TestEngineRangesAndDiagnose(t *testing.T) {
	if ranges := Engine.StatementRanges(""); ranges != nil {
		t.Fatalf("StatementRanges of no statement = %+v", ranges)
	}
	if ranges := Engine.StatementRanges("SELECT 1;\nSELECT 2"); len(ranges) != 2 || ranges[1].Start.Line != 1 {
		t.Fatalf("StatementRanges = %+v", ranges)
	}
	if diagnostics := Engine.Diagnose("SELECT 1;"); diagnostics == nil || len(diagnostics) != 0 {
		t.Fatalf("Diagnose of valid SQL = %#v", diagnostics)
	}
	diagnostics := Engine.Diagnose("SELECT 1;\nSELECT * FROM")
	if len(diagnostics) != 1 || diagnostics[0].Start.Line != 2 || diagnostics[0].Severity != analysis.SeverityError {
		t.Fatalf("Diagnose = %+v", diagnostics)
	}
}

func TestEngineSyntaxErrorIsPositionedInTheScript(t *testing.T) {
	_, _, err := Engine.ValidateQuery("SELECT 1;\nSELECT * FROM")
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("err = %v", err)
	}
	if syntaxErr.Position.Line != 2 || syntaxErr.Message == "" || syntaxErr.Message != syntaxErr.RawMessage {
		t.Fatalf("err = %+v", syntaxErr)
	}
	if _, err := Engine.Explain("SELECT 1; SELECT 2", analysis.ExplainFormatDefault); err == nil || errors.As(err, &syntaxErr) {
		t.Fatalf("Explain of two statements err = %v", err)
	}
}

func TestEngineParseRejectsAnUnterminatedComment(t *testing.T) {
	_, err := Engine.Parse("SELECT 1;\n/* c")
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) {
		t.Fatalf("err = %v", err)
	}
	if syntaxErr.Position != (analysis.Position{Line: 2, Column: 1}) {
		t.Fatalf("err = %+v", syntaxErr)
	}
}

// The pinned server dropped t after each script read as not read-only, and
// ran only SELECT 1 for the others: a hint ends where its comment does.
func TestEngineValidateQueryEndsHintsAndCommentsWhereDorisDoes(t *testing.T) {
	for script, want := range map[string]bool{
		"SELECT 1 /*+ '*/; DROP TABLE t; -- '*/":  false,
		`SELECT 1 /*+ "*/; DROP TABLE t; -- "*/`:  false,
		"SELECT 1 /*+ `*/; DROP TABLE t; -- `*/":  false,
		"SELECT 1 /*+ -- */; DROP TABLE t":        false,
		"SELECT 1 /*+ x /* y */ */; DROP TABLE t": false,
		"SELECT 1 -- x\r; DROP TABLE t":           false,
		"SELECT 1 /*+ x /* y */; DROP TABLE t":    true,
		"SELECT 1 /*+ x /*+ y */; DROP TABLE t":   true,
		"SELECT 1 /*+ x; DROP TABLE t":            true,
		"SELECT 1 /*+":                            true,
		"SELECT 1 -- x \\\n; DROP TABLE t":        true,
	} {
		if readOnly, _, err := Engine.ValidateQuery(script); err != nil || readOnly != want {
			t.Errorf("ValidateQuery(%q) = %v, %v, want %v", script, readOnly, err, want)
		}
	}
}

func TestEngineExplainIgnoresFormatAndLimit(t *testing.T) {
	for _, format := range []analysis.ExplainFormat{analysis.ExplainFormatDefault, analysis.ExplainFormatJSON} {
		if got, err := Engine.Explain("SELECT 1", format); err != nil || got != "EXPLAIN SELECT 1" {
			t.Fatalf("Explain(%d) = %q, %v", format, got, err)
		}
	}
	if got := Engine.ResultLimit("SELECT * FROM t", 10, ""); got != "SELECT * FROM t LIMIT 10" {
		t.Fatalf("ResultLimit = %q", got)
	}
}

func TestEngineQuerySpansReadTablesInTheDefaultDatabaseWithoutTheCatalog(t *testing.T) {
	unread := analysis.Catalog{GetDatabase: func(context.Context, string) (*analysis.Database, error) {
		return nil, errors.New("the catalog is read")
	}}
	statements := []analysis.QuerySpanStatement{{Text: "SELECT id FROM t;"}, {Text: "\nSELECT * FROM other.t1"}}
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", DefaultSchema: "s1", Catalog: unread}, statements)
	if err != nil {
		t.Fatal(err)
	}
	if len(spans) != 2 || !spans[0].SourceColumns[analysis.ColumnResource{Database: "db", Table: "t"}] || !spans[1].SourceColumns[analysis.ColumnResource{Database: "other", Table: "t1"}] {
		t.Fatalf("spans = %+v", spans)
	}
	if spans[0].Type != analysis.Select || spans[0].Results == nil || len(spans[0].Results) != 0 || spans[0].PredicateColumns == nil || len(spans[0].PredicateColumns) != 0 {
		t.Fatalf("span = %+v, want a table-level span", spans[0])
	}
}

func TestEngineQuerySpansFoldSystemDatabasesOnlyWhenIgnoringCase(t *testing.T) {
	for ignore, want := range map[bool]analysis.QueryType{false: analysis.Select, true: analysis.SelectInfoSchema} {
		spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", IgnoreCaseSensitive: ignore}, []analysis.QuerySpanStatement{{Text: "SELECT * FROM MYSQL.user"}})
		if err != nil || spans[0].Type != want {
			t.Fatalf("ignore case %v: spans = %+v, err = %v", ignore, spans, err)
		}
	}
}

func TestEngineQuerySpansNameTablesAsTheCatalogWhenIgnoringCase(t *testing.T) {
	db := &metadata.DatabaseSchemaMetadata{Name: "Db1", Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{{Name: "Orders"}, {Name: "orders"}, {Name: "Items"}},
		Views:  []*metadata.ViewMetadata{{Name: "Totals"}},
	}}}
	catalog := analysis.Catalog{GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
		if name != "Db1" {
			return nil, nil
		}
		return &analysis.Database{Name: name, Metadata: db}, nil
	}}
	for _, c := range []struct {
		statement, database, written, canonical string
	}{
		{"SELECT * FROM ITEMS", "Db1", "ITEMS", "Items"},
		{"SELECT * FROM Db1.totals", "Db1", "totals", "Totals"},
		{"SELECT * FROM orders", "Db1", "orders", "orders"},
		{"SELECT * FROM Orders", "Db1", "Orders", "Orders"},
		{"SELECT * FROM missing", "Db1", "missing", "missing"},
		// Database names stay case-sensitive.
		{"SELECT * FROM DB1.ITEMS", "DB1", "ITEMS", "ITEMS"},
	} {
		for ignore, table := range map[bool]string{false: c.written, true: c.canonical} {
			spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "Db1", IgnoreCaseSensitive: ignore, Catalog: catalog}, []analysis.QuerySpanStatement{{Text: c.statement}})
			if err != nil {
				t.Fatal(err)
			}
			want := analysis.ColumnResource{Database: c.database, Table: table}
			if len(spans[0].SourceColumns) != 1 || !spans[0].SourceColumns[want] {
				t.Errorf("%q, ignore case %v: SourceColumns = %v, want %v", c.statement, ignore, spans[0].SourceColumns, want)
			}
		}
	}
}

func TestEngineQuerySpansShiftASyntaxErrorToItsStatementStart(t *testing.T) {
	text := "SELECT a FROM t xx yy"
	start := analysis.Position{Line: 4, Column: 3}
	_, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db"}, []analysis.QuerySpanStatement{{Text: text, Start: start}})
	_, _, unshifted := Engine.ValidateQuery(text)
	var syntaxErr, want *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) || !errors.As(unshifted, &want) {
		t.Fatalf("err = %v, ValidateQuery err = %v", err, unshifted)
	}
	if syntaxErr.Position != want.Position.Shift(start) || syntaxErr.Message != want.Message || syntaxErr.RawMessage != want.RawMessage {
		t.Fatalf("err = %+v, want %+v shifted to %+v", syntaxErr, want, start)
	}
}

func parseDorisForChanges(t *testing.T, script string) []analysis.ParsedStatement {
	t.Helper()
	var statements []analysis.ParsedStatement
	for _, statement := range SplitStatements(script) {
		if statement.Empty {
			continue
		}
		file, err := parser.Parse(statement.Text)
		if err != nil {
			t.Fatal(err)
		}
		statements = append(statements, analysis.ParsedStatement{Statement: statement, Node: file.Stmts[0]})
	}
	return statements
}

func TestEngineExtractChangesResolveInTheDefaultDatabaseAndDropTableIDs(t *testing.T) {
	request := analysis.ChangeRequest{DefaultDatabase: "db", DefaultSchema: "s1"}
	changes, err := Engine.ExtractChanges(request, parseDorisForChanges(t, "INSERT INTO t VALUES (1), (2); UPDATE other.t1 SET a = 1; INSERT INTO DORIS_INTERNAL_TABLE_ID(7) SELECT 1; CREATE VIEW v2.x AS SELECT 1;"))
	if err != nil {
		t.Fatal(err)
	}
	want := &analysis.Changes{
		Resources: []analysis.ChangedResource{
			{Database: "db", Table: "t"},
			{Database: "other", Table: "t1"},
			{Database: "v2", DatabaseOnly: true},
		},
		DMLStatements: []analysis.DMLStatement{{Text: "UPDATE other.t1 SET a = 1;", Shape: "UPDATE other . t1 SET a = ? ;"}, {Text: "INSERT INTO DORIS_INTERNAL_TABLE_ID(7) SELECT 1;", Shape: "INSERT INTO DORIS_INTERNAL_TABLE_ID ( ? ) SELECT ? ;"}},
		DMLCount:      2,
		InsertCount:   2,
	}
	if !reflect.DeepEqual(changes, want) {
		t.Fatalf("changes = %+v, want %+v", changes, want)
	}
}

func TestEngineExtractChangesSkipAMissingNodeAndRejectAForeignOne(t *testing.T) {
	changes, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db"}, []analysis.ParsedStatement{{Node: nil}})
	if err != nil || !reflect.DeepEqual(changes, &analysis.Changes{}) {
		t.Fatalf("changes = %+v, err = %v", changes, err)
	}
	if _, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db"}, []analysis.ParsedStatement{{Node: "not a node"}}); err == nil || err.Error() != "expected astNode for Doris" {
		t.Fatalf("err = %v", err)
	}
}

// TestEngineQuerySpansTypeEveryAcceptedStatement runs every compat.tsv
// statement that both Doris and omni's parser accept through QuerySpans, the
// path Bytebase reads a statement's type from, and fails on one left Unknown
// or typed as a write when the read-only check admits it.
func TestEngineQuerySpansTypeEveryAcceptedStatement(t *testing.T) {
	file, err := compat.ReadFile(filepath.Join("..", "parser", "testdata", "compat.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	counts := map[QueryType]int{}
	for _, row := range file.Rows {
		if row.Omni != compat.Accept || row.Expected != compat.Accept {
			continue
		}
		var statements []analysis.QuerySpanStatement
		for _, segment := range SplitStatements(row.Statement) {
			if !segment.Empty {
				statements = append(statements, analysis.QuerySpanStatement{Text: segment.Text})
			}
		}
		if len(statements) == 0 {
			continue
		}
		spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db"}, statements)
		if errors.Is(err, ErrMixUserSystemTables) {
			continue
		}
		if err != nil {
			t.Errorf("QuerySpans(%q): %v", row.Statement, err)
			continue
		}
		readOnly, _, err := Engine.ValidateQuery(row.Statement)
		if err != nil {
			t.Errorf("ValidateQuery(%q): %v", row.Statement, err)
		}
		for i, span := range spans {
			counts[span.Type]++
			if readOnly && !isRead(span.Type) && !isSessionRebind(t, statements[i].Text) {
				t.Errorf("QuerySpans(%q).Type = %s, but ValidateQuery admits it as read-only", statements[i].Text, span.Type)
			}
			if span.Type == QueryTypeUnknown && !isSessionRebind(t, statements[i].Text) {
				t.Errorf("QuerySpans(%q).Type = Unknown", statements[i].Text)
			}
		}
	}
	t.Logf("types: %v", counts)
}

// isSessionRebind reports whether text rebinds the session to another
// catalog, which stays Unknown: see followedUse.
func isSessionRebind(t *testing.T, text string) bool {
	t.Helper()
	file, err := parser.Parse(text)
	if err != nil || len(file.Stmts) != 1 {
		return false
	}
	use, ok := file.Stmts[0].(*ast.UseStmt)
	if !ok {
		return false
	}
	_, followed := followedUse(use)
	return !followed
}

func isRead(queryType QueryType) bool {
	return queryType == analysis.Select || queryType == analysis.SelectInfoSchema || queryType == analysis.Explain
}
