package analysis

import (
	"context"
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/document"
	"github.com/bytebase/omni/mongo/ast"
	"github.com/bytebase/omni/mongo/parser"
)

// Engine is MongoDB's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter          = Engine
	_ analysis.Parser            = Engine
	_ analysis.StatementRanger   = Engine
	_ analysis.Diagnoser         = Engine
	_ analysis.Explainer         = Engine
	_ analysis.QuerySpanResolver = Engine
)

// Split fails the whole script on a statement it cannot parse, so no
// statement is silently dropped (BYT-9950). The error is parser.Parse's.
func (engine) Split(script string) ([]analysis.Statement, error) {
	nodes, err := parser.Parse(script)
	if err != nil {
		return nil, err
	}
	var segments []analysis.Statement
	for _, node := range nodes {
		segments = append(segments, segment(script, node))
	}
	return segments, nil
}

// Parse is strict like Split. Its *SyntaxError reads as parser.Parse's
// error does.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	nodes, err := parser.Parse(script)
	if err != nil {
		var parseErr *parser.ParseError
		if errors.As(err, &parseErr) {
			return nil, &analysis.SyntaxError{
				Position:   analysis.Position{Line: parseErr.Line, Column: parseErr.Column},
				Message:    parseErr.Error(),
				RawMessage: parseErr.Message,
			}
		}
		return nil, err
	}
	var parsed []analysis.ParsedStatement
	for _, node := range nodes {
		parsed = append(parsed, analysis.ParsedStatement{Statement: segment(script, node), Node: node})
	}
	return parsed, nil
}

func segment(script string, node ast.Node) analysis.Statement {
	start, end := node.GetLoc().Start, parser.StatementEnd(script, node)
	return analysis.Statement{Text: script[start:end], Start: start, End: end}
}

// StatementRanges parses best effort, so the statements before and after one
// the user is still typing keep their ranges.
func (engine) StatementRanges(script string) []analysis.LSPRange {
	var ranges []analysis.ByteRange
	for _, node := range parser.ParseBestEffort(script).Nodes {
		ranges = append(ranges, analysis.ByteRange{Start: node.GetLoc().Start, End: parser.StatementEnd(script, node)})
	}
	return analysis.LSPRanges(script, ranges)
}

// QuerySpans classifies each statement as classifyStatement does, and a
// statement that is a single read carries its analysis as the span's Document.
func (engine) QuerySpans(_ context.Context, _ analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	var spans []*analysis.ResolvedSpan
	for _, statement := range statements {
		nodes, err := parser.Parse(statement.Text)
		if err != nil {
			return nil, err
		}
		span := &analysis.ResolvedSpan{Type: analysis.DML}
		if len(nodes) == 1 {
			a := Analyze(nodes[0])
			span.Type = queryTypeOf(a)
			if a != nil && a.Operation.IsRead() {
				span.Document = a
			}
		}
		spans = append(spans, span)
	}
	return spans, nil
}

var _ analysis.DocumentMasker = Engine

// DocumentMasking masks the statements by the schemas of the instance's
// databases, each loaded once.
func (engine) DocumentMasking(request analysis.DocumentMaskingRequest) (document.Masking, error) {
	return NewMasking(request.Database, request.Load).Statements(analysis.SpanDocuments[*StatementAnalysis](request.Spans)), nil
}
