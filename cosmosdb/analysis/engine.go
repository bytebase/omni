package analysis

import (
	"context"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/cosmosdb/ast"
	"github.com/bytebase/omni/cosmosdb/parser"
	"github.com/bytebase/omni/document"
)

// Engine is Cosmos DB's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter          = Engine
	_ analysis.QueryValidator    = Engine
	_ analysis.QuerySpanResolver = Engine
)

// Split returns the one query parseQuery accepts, and its error for a script
// it rejects.
func (engine) Split(script string) ([]analysis.Statement, error) {
	query, err := parseQuery(script)
	if err != nil || query == nil {
		return nil, err
	}
	start := query.StmtLocation
	text := strings.TrimRight(script[start:start+query.StmtLen], " \t\n\r\f")
	return []analysis.Statement{{Text: text, Start: start, End: start + len(text)}}, nil
}

// parseQuery parses the one query script holds, nil for a blank script.
func parseQuery(script string) (*ast.RawStmt, error) {
	if strings.TrimSpace(script) == "" {
		return nil, nil
	}
	list, err := parser.Parse(script)
	if err != nil {
		return nil, err
	}
	return list.Items[0].(*ast.RawStmt), nil
}

// QuerySpans returns each query's analysis as its span's Document, which is
// nil for a blank statement. The span names no tables. Every query is a Select:
// the language reads only, as ValidateQuery says.
func (engine) QuerySpans(_ context.Context, _ analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	var spans []*analysis.ResolvedSpan
	for _, statement := range statements {
		a, err := AnalyzeQuery(statement.Text)
		if err != nil {
			return nil, err
		}
		span := &analysis.ResolvedSpan{}
		if a != nil {
			span.Type = analysis.Select
			span.Document = a
		}
		spans = append(spans, span)
	}
	return spans, nil
}

var _ analysis.DocumentMasker = Engine

// DocumentMasking masks the request by the schema of the container it queries.
func (engine) DocumentMasking(request analysis.DocumentMaskingRequest) (document.Masking, error) {
	db, err := request.Load(request.Database)
	if err != nil {
		return nil, err
	}
	return NewMasking(analysis.SpanDocuments[*QueryAnalysis](request.Spans), db.Schema(request.Container)), nil
}
