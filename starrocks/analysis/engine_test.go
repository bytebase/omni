package analysis

import (
	"context"
	"errors"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/starrocks/ast"
	"github.com/bytebase/omni/starrocks/parser"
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

func TestEngineRejectsAnUnterminatedHint(t *testing.T) {
	for _, tc := range []struct {
		script string
		want   analysis.Position
	}{
		{"/*+ x", analysis.Position{Line: 1, Column: 1}},
		{"SELECT 1;\n/*+ x", analysis.Position{Line: 2, Column: 1}},
		{"SELECT 1;/*+", analysis.Position{Line: 1, Column: 10}},
		{"SELECT 1 /*+ x", analysis.Position{Line: 1, Column: 10}},
		{"SELECT /*+ x */ 1 /*+ y", analysis.Position{Line: 1, Column: 19}},
	} {
		_, err := Engine.Parse(tc.script)
		var syntaxErr *analysis.SyntaxError
		if !errors.As(err, &syntaxErr) || syntaxErr.Position != tc.want || !strings.Contains(syntaxErr.Message, "unterminated optimizer hint") {
			t.Errorf("Parse(%q) = %v, want an unterminated hint at %+v", tc.script, err, tc.want)
		}
		if diags := Engine.Diagnose(tc.script); len(diags) == 0 {
			t.Errorf("Diagnose(%q) reports nothing", tc.script)
		}
		if _, _, err := Engine.ValidateQuery(tc.script); err == nil {
			t.Errorf("ValidateQuery(%q) accepts it", tc.script)
		}
	}
	for _, script := range []string{"SELECT /*+ SET_VAR(a=1) */ 1", "SELECT 1; /*+ x */", "SELECT 1 /*+ x -- y */", "SELECT 1 /*+ x /* y */", "SELECT 1 /*+ ; -- */"} {
		if _, err := Engine.Parse(script); err != nil {
			t.Errorf("Parse(%q) = %v", script, err)
		}
	}
}

// The pinned server dropped t after each script: a -- comment ends at a
// carriage return.
func TestEngineValidateQueryEndsALineCommentAtACarriageReturn(t *testing.T) {
	for _, script := range []string{"SELECT 1 -- x\r; DROP TABLE t", "SELECT 1 --x\n; DROP TABLE t"} {
		if readOnly, _, err := Engine.ValidateQuery(script); err != nil || readOnly {
			t.Errorf("ValidateQuery(%q) = %v, %v, want a statement that is not read-only", script, readOnly, err)
		}
	}
}

func TestEngineExplainIgnoresFormatAndLimit(t *testing.T) {
	for _, format := range []analysis.ExplainFormat{analysis.ExplainFormatDefault, analysis.ExplainFormatJSON} {
		if got, err := Engine.Explain("SELECT 1", format); err != nil || got != "EXPLAIN SELECT 1" {
			t.Fatalf("Explain(%d) = %q, %v", format, got, err)
		}
	}
	if got, err := Engine.Explain("TRACE ALL SELECT 1", analysis.ExplainFormatJSON); err != nil || got != "EXPLAIN SELECT 1" {
		t.Fatalf("Explain(TRACE) = %q, %v", got, err)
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
		spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db", IgnoreCaseSensitive: ignore}, []analysis.QuerySpanStatement{{Text: "SELECT * FROM SYS.grants_to_roles"}})
		if err != nil || spans[0].Type != want {
			t.Fatalf("ignore case %v: spans = %+v, err = %v", ignore, spans, err)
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

func parseStarRocksForChanges(t *testing.T, script string) []analysis.ParsedStatement {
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

func TestEngineExtractChangesResolveInTheDefaultDatabase(t *testing.T) {
	request := analysis.ChangeRequest{DefaultDatabase: "db", DefaultSchema: "s1"}
	changes, err := Engine.ExtractChanges(request, parseStarRocksForChanges(t, "INSERT INTO t VALUES (1), (2); UPDATE other.t1 SET a = 1; CREATE VIEW v2.x AS SELECT 1;"))
	if err != nil {
		t.Fatal(err)
	}
	want := &analysis.Changes{
		Resources: []analysis.ChangedResource{
			{Database: "db", Table: "t"},
			{Database: "other", Table: "t1"},
			{Database: "v2", DatabaseOnly: true},
		},
		DMLStatements: []analysis.DMLStatement{{Text: "UPDATE other.t1 SET a = 1;", Shape: "UPDATE other . t1 SET a = ? ;"}},
		DMLCount:      1,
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
	if _, err := Engine.ExtractChanges(analysis.ChangeRequest{DefaultDatabase: "db"}, []analysis.ParsedStatement{{Node: "not a node"}}); err == nil || err.Error() != "expected astNode for StarRocks" {
		t.Fatalf("err = %v", err)
	}
}

// TestEngineQuerySpansTypeEveryAcceptedStatement runs every compat.tsv
// statement that both StarRocks and omni's parser accept through QuerySpans, the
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
// catalog, which stays Unknown: see followedUse and SET CATALOG.
func isSessionRebind(t *testing.T, text string) bool {
	t.Helper()
	file, err := parser.Parse(text)
	if err != nil || len(file.Stmts) != 1 {
		return false
	}
	switch n := file.Stmts[0].(type) {
	case *ast.UseStmt:
		_, followed := followedUse(n)
		return !followed
	case *ast.SetStmt:
		return n.Type == "CATALOG"
	default:
		return false
	}
}

func isRead(queryType QueryType) bool {
	return queryType == analysis.Select || queryType == analysis.SelectInfoSchema || queryType == analysis.Explain
}

func TestEngineQuerySpansMarkExplainAnalyze(t *testing.T) {
	statements := []analysis.QuerySpanStatement{{Text: "EXPLAIN ANALYZE SELECT * FROM t"}, {Text: "EXPLAIN SELECT * FROM t"}, {Text: "SELECT * FROM t"}}
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "db"}, statements)
	if err != nil {
		t.Fatal(err)
	}
	if !spans[0].ExplainAnalyze || spans[1].ExplainAnalyze || spans[2].ExplainAnalyze {
		t.Errorf("ExplainAnalyze = %v, %v, %v, want true, false, false", spans[0].ExplainAnalyze, spans[1].ExplainAnalyze, spans[2].ExplainAnalyze)
	}
}
