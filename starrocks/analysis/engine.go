package analysis

import (
	"context"
	"errors"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/starrocks/ast"
	"github.com/bytebase/omni/starrocks/parser"
)

// Engine is StarRocks's implementation of the omni/analysis capability interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter        = Engine
	_ analysis.Parser          = Engine
	_ analysis.StatementRanger = Engine
	_ analysis.Diagnoser       = Engine
	_ analysis.QueryValidator  = Engine
	_ analysis.Explainer       = Engine
)

// Parse parses each non-empty segment into its first node, if it holds one. A
// segment holding only white space the lexer does not skip, such as U+00A0, is
// empty. A syntax error is positioned in the script.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	var parsed []analysis.ParsedStatement
	for _, segment := range splitScript(script) {
		if segment.Empty || strings.TrimSpace(segment.Text) == "" {
			continue
		}
		statement := analysis.ParsedStatement{Statement: segment}
		file, err := parser.Parse(segment.Text)
		if err != nil {
			return nil, syntaxError(segment.Text, err, analysis.PositionAt(script, segment.Start))
		}
		if file != nil && len(file.Stmts) > 0 {
			statement.Node = file.Stmts[0]
		}
		parsed = append(parsed, statement)
	}
	return parsed, nil
}

var _ analysis.QuerySpanResolver = Engine

// QuerySpans resolves the tables each statement reads, an unqualified one in
// the default database or the one an earlier USE switched to, without the
// catalog: the span carries no column lineage. A syntax error is positioned in
// the script.
func (engine) QuerySpans(_ context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	spans := make([]*analysis.ResolvedSpan, 0, len(statements))
	database := request.DefaultDatabase
	for _, statement := range statements {
		span, use, err := resolveQuerySpan(statement.Text, ResolveOptions{
			DefaultDatabase:     database,
			IgnoreCaseSensitive: request.IgnoreCaseSensitive,
		})
		if err != nil {
			return nil, syntaxError(statement.Text, err, statement.Start)
		}
		if database != request.DefaultDatabase {
			span.Database = database
		}
		if use != "" {
			database = use
		}
		// Without the catalog the results name columns only as written.
		span.Results = []analysis.QuerySpanResult{}
		span.PredicateColumns = analysis.ColumnSet{}
		spans = append(spans, span)
	}
	return spans, nil
}

var _ analysis.ChangeExtractor = Engine

// ExtractChanges reports what the statements write, an unqualified name in the
// default database. A statement without a node changes nothing.
func (engine) ExtractChanges(request analysis.ChangeRequest, statements []analysis.ParsedStatement) (*analysis.Changes, error) {
	changes := &analysis.Changes{}
	for _, statement := range statements {
		if statement.Node == nil {
			continue
		}
		node, ok := statement.Node.(ast.Node)
		if !ok {
			return nil, errors.New("expected astNode for StarRocks")
		}
		statementChanges := ExtractChangedResources(node, request.DefaultDatabase, statement.Text)
		changes.Resources = append(changes.Resources, statementChanges.Resources...)
		for _, text := range statementChanges.DMLStatements {
			changes.DMLStatements = append(changes.DMLStatements, analysis.DMLStatement{Text: text, Shape: statementShape(text)})
		}
		changes.DMLCount += statementChanges.DMLCount
		changes.InsertCount += statementChanges.InsertCount
	}
	return changes, nil
}

// syntaxError positions the first parse error of text, which starts at base in
// the script; any other error is returned as is.
func syntaxError(text string, err error, base analysis.Position) error {
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) {
		return err
	}
	return &analysis.SyntaxError{
		Position:   analysis.PositionAt(text, parseErr.Position).Shift(base),
		Message:    parseErr.Error(),
		RawMessage: parseErr.Message,
	}
}
