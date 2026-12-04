package analysis

import (
	"context"
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/document"
	"github.com/bytebase/omni/mongo"
	"github.com/bytebase/omni/mongo/ast"
	"github.com/bytebase/omni/mongo/parser"
)

// Engine is MongoDB's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.StrictSplitter    = Engine
	_ analysis.Parser            = Engine
	_ analysis.StatementRanger   = Engine
	_ analysis.Diagnoser         = Engine
	_ analysis.Explainer         = Engine
	_ analysis.QuerySpanResolver = Engine
)

// SplitStrict fails the whole script on a statement it cannot parse, so no
// statement is silently dropped (BYT-9950). The error is mongo.Parse's.
func (engine) SplitStrict(script string) ([]analysis.Statement, error) {
	statements, err := mongo.Parse(script)
	if err != nil {
		return nil, err
	}
	var segments []analysis.Statement
	for _, statement := range statements {
		if !statement.Empty() {
			segments = append(segments, segment(statement))
		}
	}
	return segments, nil
}

// Parse is strict like SplitStrict. Its *SyntaxError reads as mongo.Parse's
// error does.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	statements, err := mongo.Parse(script)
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
	for _, statement := range statements {
		if !statement.Empty() {
			parsed = append(parsed, analysis.ParsedStatement{Statement: segment(statement), Node: statement.AST})
		}
	}
	return parsed, nil
}

func segment(statement mongo.Statement) analysis.Statement {
	return analysis.Statement{Text: statement.Text, Start: statement.ByteStart, End: statement.ByteEnd}
}

// StatementRanges parses best effort, so the statements before and after one
// the user is still typing keep their ranges.
func (engine) StatementRanges(script string) []analysis.LSPRange {
	var ranges []analysis.ByteRange
	for _, statement := range mongo.ParseBestEffort(script).Statements {
		if !statement.Empty() {
			ranges = append(ranges, analysis.ByteRange{Start: statement.ByteStart, End: statement.ByteEnd})
		}
	}
	return analysis.LSPRanges(script, ranges)
}

// Diagnose reports every syntax error a best-effort parse recovers from, not
// only the first.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	var diagnostics []analysis.Diagnostic
	for _, parseErr := range mongo.ParseBestEffort(script).Errors {
		diagnostics = append(diagnostics, analysis.Diagnostic{
			Start:    analysis.Position{Line: parseErr.Line, Column: parseErr.Column},
			Severity: analysis.SeverityError,
			Message:  parseErr.Message,
		})
	}
	return diagnostics
}

// Explain ignores format: MongoDB states a plan as one document.
func (engine) Explain(statement string, _ analysis.ExplainFormat) (string, error) {
	return ExplainStatement(statement)
}

// QuerySpans classifies each statement as ClassifyStatement does, and a
// statement that is a single read carries its analysis as the span's Document.
func (engine) QuerySpans(_ context.Context, _ analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	var spans []*analysis.ResolvedSpan
	for _, statement := range statements {
		parsed, err := mongo.Parse(statement.Text)
		if err != nil {
			return nil, err
		}
		var nodes []ast.Node
		for i := range parsed {
			if !parsed[i].Empty() {
				nodes = append(nodes, parsed[i].AST)
			}
		}
		span := &analysis.ResolvedSpan{Type: DML}
		if len(nodes) == 1 {
			a := Analyze(nodes[0])
			span.Type = QueryTypeOf(a)
			if len(parsed) == 1 && a != nil && a.Operation.IsRead() {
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
