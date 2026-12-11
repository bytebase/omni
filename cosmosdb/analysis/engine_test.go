package analysis

import (
	"context"
	"errors"
	"go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/cosmosdb/parser"
	"github.com/bytebase/omni/document"
	"github.com/bytebase/omni/enginetest/compat"
)

func TestEngineSplit(t *testing.T) {
	if segments, err := Engine.Split(" \n\t"); segments != nil || err != nil {
		t.Fatalf("Split(blank) = %#v, %v", segments, err)
	}
	segments, err := Engine.Split("\n  SELECT 1 \n")
	want := []analysis.Statement{{Text: "SELECT 1", Start: 3, End: 11}}
	if err != nil || len(segments) != 1 || segments[0] != want[0] {
		t.Fatalf("Split = %+v, %v", segments, err)
	}
	var parseErr *parser.ParseError
	if _, err := Engine.Split("SELECT 1; SELECT 2"); !errors.As(err, &parseErr) {
		t.Fatalf("Split(two queries) error = %v", err)
	}
}

func TestEngineValidateQuery(t *testing.T) {
	for _, script := range []string{"", "SELECT * FROM c", "SELECT c.id FROM c WHERE c.a = 1"} {
		if readOnly, returnsData, err := Engine.ValidateQuery(script); err != nil || !readOnly || !returnsData {
			t.Fatalf("ValidateQuery(%q) = %v %v %v", script, readOnly, returnsData, err)
		}
	}
	readOnly, returnsData, err := Engine.ValidateQuery("SELECT FROM")
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) || readOnly || returnsData {
		t.Fatalf("ValidateQuery(invalid) = %v %v %v", readOnly, returnsData, err)
	}
}

func TestEngineQuerySpans(t *testing.T) {
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{
		{Text: `SELECT c.category FROM container c WHERE c.addresses[1].country = 'Canada'`},
		{Text: "  "},
	})
	if err != nil || len(spans) != 2 {
		t.Fatalf("QuerySpans = %v, %v", spans, err)
	}
	a := spans[0].Document.(*QueryAnalysis)
	if a.Projections[0].SourcePaths[0].String() != "container.category" || a.Predicates[0].String() != "container.addresses[1].country" {
		t.Fatalf("Document = %+v", a)
	}
	if spans[0].Type != analysis.Select {
		t.Fatalf("query span type = %v, want Select", spans[0].Type)
	}
	if spans[1].Document != nil || spans[1].Type != analysis.QueryTypeUnknown {
		t.Fatalf("blank span = %+v", spans[1])
	}
	if _, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: "SELECT FROM"}}); err == nil {
		t.Fatal("QuerySpans(invalid) returned no error")
	}
}

// TestEngineQuerySpansTypeCorpus types every query of the compat corpus that
// both Cosmos DB and omni accept, through the path Bytebase reads.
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
		segments, err := Engine.Split(row.Statement)
		if err != nil {
			t.Errorf("Split(%q): %v", row.Statement, err)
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
			if span.Type != analysis.Select {
				t.Errorf("QuerySpans(%q) type = %v, want Select", row.Statement, span.Type)
			}
		}
	}
	if accepted == 0 {
		t.Fatal("the corpus holds no accepted query")
	}
}

// TestEngineQuerySpansTypeStatementNodes fails when the AST gains a statement
// node: QuerySpans types every query Select, which holds only while SELECT is
// the one statement the parser builds.
func TestEngineQuerySpansTypeStatementNodes(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join("..", "ast", "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	var statements []string
	for _, path := range paths {
		file, err := goparser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil || fn.Name.Name != "stmtNode" {
				continue
			}
			receiver := fn.Recv.List[0].Type
			if star, ok := receiver.(*ast.StarExpr); ok {
				receiver = star.X
			}
			statements = append(statements, receiver.(*ast.Ident).Name)
		}
	}
	slices.Sort(statements)
	if !slices.Equal(statements, []string{"SelectStmt"}) {
		t.Fatalf("statement nodes = %v; type each new one in QuerySpans", statements)
	}
}

func TestEngineDocumentMasking(t *testing.T) {
	ctx := context.Background()
	spans, err := Engine.QuerySpans(ctx, analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: `SELECT * FROM c WHERE c.email = "a"`}})
	if err != nil {
		t.Fatal(err)
	}
	tagged := &document.Schema{Type: document.Object, Properties: map[string]*document.Schema{"email": {Tag: "PII"}}}
	request := analysis.DocumentMaskingRequest{Spans: spans, Database: "db", Container: "users", Load: func(name string) (*document.Database, error) {
		if name != "db" {
			return nil, errors.New("unexpected database " + name)
		}
		return &document.Database{Tables: []document.Table{{Name: "orders"}, {Name: "users", Schema: tagged}}}, nil
	}}
	masking, err := Engine.DocumentMasking(request)
	if err != nil {
		t.Fatal(err)
	}
	var refusal *document.Refusal
	if err := masking.Check(ctx); !errors.As(err, &refusal) || !refusal.Condition {
		t.Errorf("Check = %v, want the condition on users' email refused", err)
	}
	request.Container = "orders"
	if masking, err = Engine.DocumentMasking(request); err != nil || masking.Check(ctx) != nil {
		t.Errorf("masking of orders = %v; want one that allows the query", err)
	}

	down := errors.New("down")
	request.Load = func(string) (*document.Database, error) { return nil, down }
	if _, err := Engine.DocumentMasking(request); !errors.Is(err, down) {
		t.Errorf("DocumentMasking of a database that does not load = %v", err)
	}

	// Database.Default resolves an unlisted container and propagates errors.
	defaultErr := errors.New("default err")
	request.Container = "unlisted"
	request.Load = func(string) (*document.Database, error) {
		return &document.Database{
			Tables: []document.Table{{Name: "orders"}},
			Default: func(table string) (*document.Schema, error) {
				if table == "broken" {
					return nil, defaultErr
				}
				return &document.Schema{Type: document.Object, Default: &document.Schema{Tag: "PII"}}, nil
			},
		}, nil
	}
	masking, err = Engine.DocumentMasking(request)
	if err != nil {
		t.Fatal(err)
	}
	if err := masking.Check(ctx); !errors.As(err, &refusal) || !refusal.Condition {
		t.Errorf("Check via Database.Default = %v, want condition refusal", err)
	}
	request.Container = "orders"
	if masking, err = Engine.DocumentMasking(request); err != nil || masking.Check(ctx) != nil {
		t.Errorf("masking of listed nil container = %v, %v; want allowed", masking, err)
	}
	request.Container = "broken"
	if _, err := Engine.DocumentMasking(request); !errors.Is(err, defaultErr) {
		t.Errorf("DocumentMasking with Default error = %v, want %v", err, defaultErr)
	}
}
