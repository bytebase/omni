package analysis

import (
	"context"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/cosmosdb"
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

// Split returns the one query cosmosdb.Parse accepts, and its error for
// a script it rejects.
func (engine) Split(script string) ([]analysis.Statement, error) {
	statements, err := cosmosdb.Parse(script)
	if err != nil {
		return nil, err
	}
	var segments []analysis.Statement
	for _, statement := range statements {
		segments = append(segments, analysis.Statement{
			Text:  statement.Text,
			Empty: statement.Empty(),
			Start: statement.ByteStart,
			End:   statement.ByteEnd,
		})
	}
	return segments, nil
}

// ValidateQuery returns the parser's own error for a script it rejects.
func (engine) ValidateQuery(script string) (bool, bool, error) {
	return ValidateQuery(script)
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
	schema, err := db.SchemaFor(request.Container)
	if err != nil {
		return nil, err
	}
	return NewMasking(analysis.SpanDocuments[*QueryAnalysis](request.Spans), schema), nil
}
