package analysis

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/document"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/mongo/parser"
)

func TestEngineSplitStrict(t *testing.T) {
	if segments, err := Engine.SplitStrict("// comment\n"); segments != nil || err != nil {
		t.Fatalf("SplitStrict(comment) = %#v, %v", segments, err)
	}
	segments, err := Engine.SplitStrict("show dbs;\ndb.a.find({})\n")
	want := []analysis.Statement{{Text: "show dbs;", Start: 0, End: 9}, {Text: "db.a.find({})", Start: 10, End: 23}}
	if err != nil || len(segments) != 2 || segments[0] != want[0] || segments[1] != want[1] {
		t.Fatalf("SplitStrict = %+v, %v", segments, err)
	}
	var parseErr *parser.ParseError
	if _, err := Engine.SplitStrict("db.a.find();\nthis is not mongosh"); !errors.As(err, &parseErr) {
		t.Fatalf("SplitStrict(invalid) error = %v", err)
	}
}

func TestEngineParse(t *testing.T) {
	parsed, err := Engine.Parse("show dbs;\ndb.a.find({})")
	if err != nil || len(parsed) != 2 || parsed[1].Text != "db.a.find({})" || parsed[1].Start != 10 || parsed[0].Node == nil || parsed[1].Node == nil {
		t.Fatalf("Parse = %+v, %v", parsed, err)
	}
	_, err = Engine.Parse("db.a.find(\n{")
	var syntaxErr *analysis.SyntaxError
	if !errors.As(err, &syntaxErr) || syntaxErr.Position.Line != 2 || syntaxErr.RawMessage == "" || syntaxErr.Message != syntaxErr.RawMessage+" (line 2, column 2)" {
		t.Fatalf("Parse(invalid) error = %#v", err)
	}
}

func TestEngineStatementRanges(t *testing.T) {
	if ranges := Engine.StatementRanges("// comment\n"); ranges != nil {
		t.Fatalf("StatementRanges of no statement = %#v", ranges)
	}
	ranges := Engine.StatementRanges("db.a.find({});\nfoo bar\ndb.c.find({})")
	if len(ranges) != 2 || ranges[0].End != (analysis.LSPPosition{Character: 14}) || ranges[1].Start != (analysis.LSPPosition{Line: 2}) {
		t.Fatalf("StatementRanges = %+v", ranges)
	}
	// Characters count UTF-16 code units: the Devanagari name is 9, the emoji 2.
	ranges = Engine.StatementRanges("db[\"मिलन-भेंट\"].find()\ndb[\"😀\"].find()")
	if len(ranges) != 2 || ranges[0].End != (analysis.LSPPosition{Character: 22}) || ranges[1].End != (analysis.LSPPosition{Line: 1, Character: 15}) {
		t.Fatalf("StatementRanges = %+v", ranges)
	}
}

func TestEngineDiagnose(t *testing.T) {
	if diagnostics := Engine.Diagnose("db.a.find({})"); diagnostics != nil {
		t.Fatalf("Diagnose of a valid script = %#v", diagnostics)
	}
	diagnostics := Engine.Diagnose("db.a.find(\ndb.b.find({})\ndb.c.find(")
	if len(diagnostics) != 2 || diagnostics[1].Start != (analysis.Position{Line: 3, Column: 11}) {
		t.Fatalf("Diagnose reported %d errors: %+v", len(diagnostics), diagnostics)
	}
	for _, d := range diagnostics {
		if d.Start.Line < 1 || d.Start.Column < 1 || d.End != (analysis.Position{}) || d.Severity != analysis.SeverityError || d.Message == "" {
			t.Fatalf("diagnostic = %+v", d)
		}
	}
}

func TestEngineExplainIgnoresFormat(t *testing.T) {
	for _, format := range []analysis.ExplainFormat{analysis.ExplainFormatDefault, analysis.ExplainFormatJSON, analysis.ExplainFormatYAML} {
		got, err := Engine.Explain("db.a.find({})", format)
		if err != nil || got != `db.a.find({}).explain("queryPlanner")` {
			t.Fatalf("Explain(%d) = %q, %v", format, got, err)
		}
	}
	if _, err := Engine.Explain("db.a.insertOne({})", analysis.ExplainFormatDefault); err == nil {
		t.Fatal("Explain(insertOne) succeeded")
	}
}

func TestEngineQuerySpans(t *testing.T) {
	span := func(statement string) *analysis.ResolvedSpan {
		t.Helper()
		spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: statement}})
		if err != nil || len(spans) != 1 {
			t.Fatalf("QuerySpans(%q) = %v, %v", statement, spans, err)
		}
		return spans[0]
	}
	find := span(`db["users"].findOne({"contact.phone": "123"})`)
	if find.Type != analysis.Select || find.Document.(*StatementAnalysis).Operation != OpFindOne {
		t.Fatalf("findOne span = %+v", find)
	}
	if got := span("db.users.getIndexes()").Type; got != analysis.SelectInfoSchema {
		t.Fatalf("getIndexes type = %v", got)
	}
	// Only a single read carries an analysis.
	for _, statement := range []string{`db.users.insertOne({name: "bob"})`, `db.users.find().explain()`, `db.users.find({}); db.users.findOne({})`} {
		if got := span(statement).Document; got != nil {
			t.Fatalf("QuerySpans(%q).Document = %+v", statement, got)
		}
	}
	if _, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: "db.users.find({"}}); err == nil {
		t.Fatal("QuerySpans(invalid) returned no error")
	}
}

// TestEngineQuerySpansTypeCorpus types every statement of the compat corpus
// that both mongosh and omni accept, through the path Bytebase reads.
func TestEngineQuerySpansTypeCorpus(t *testing.T) {
	f, err := compat.ReadFile(filepath.Join("..", "parser", "testdata", "compat.tsv"))
	if err != nil {
		t.Fatal(err)
	}
	accepted := 0
	for _, row := range f.Rows {
		if row.Omni != compat.Accept || row.Expected != compat.Accept {
			continue
		}
		accepted++
		segments, err := Engine.SplitStrict(row.Statement)
		if err != nil {
			t.Errorf("SplitStrict(%q): %v", row.Statement, err)
			continue
		}
		statements := make([]analysis.QuerySpanStatement, 0, len(segments))
		for _, segment := range segments {
			statements = append(statements, analysis.QuerySpanStatement{Text: segment.Text})
		}
		spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, statements)
		if err != nil {
			t.Errorf("QuerySpans(%q): %v", row.Statement, err)
			continue
		}
		for _, span := range spans {
			if span.Type == analysis.QueryTypeUnknown {
				t.Errorf("QuerySpans(%q) type = QueryTypeUnknown", row.Statement)
			}
		}
	}
	if accepted == 0 {
		t.Fatal("the corpus holds no accepted statement")
	}
}

func TestEngineDocumentMasking(t *testing.T) {
	ctx := context.Background()
	spans, err := Engine.QuerySpans(ctx, analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: `db.users.find({email: "a"})`}, {Text: `db.users.find({name: "a"})`}})
	if err != nil {
		t.Fatal(err)
	}
	var loaded []string
	masking, err := Engine.DocumentMasking(analysis.DocumentMaskingRequest{Spans: spans, Database: "hr", Load: func(name string) (*document.Database, error) {
		loaded = append(loaded, name)
		return &document.Database{Tables: []document.Table{{Name: "users", Schema: &document.Schema{Type: document.Object, Properties: map[string]*document.Schema{"email": {Tag: "PII"}}}}}}, nil
	}})
	if err != nil {
		t.Fatal(err)
	}
	var refusal *document.Refusal
	if err := masking.Check(ctx); !errors.As(err, &refusal) || !refusal.Condition || !slices.Equal(loaded, []string{"hr"}) {
		t.Errorf("Check = %v after loading %v, want the first statement's condition refused after loading hr once", err, loaded)
	}
}
