package analysis

import (
	"context"
	"errors"
	"fmt"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/cassandra/ast"
	"github.com/bytebase/omni/cassandra/parser"
	"github.com/bytebase/omni/metadata"
)

// Engine is Cassandra's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter          = Engine
	_ analysis.Parser            = Engine
	_ analysis.QueryValidator    = Engine
	_ analysis.QuerySpanResolver = Engine
)

// Split cuts the script lexically; a segment's text excludes its semicolon,
// which an empty segment holds with the whitespace around it.
func (engine) Split(script string) ([]analysis.Statement, error) {
	return splitScript(script), nil
}

func splitScript(script string) []analysis.Statement {
	var statements []analysis.Statement
	end := 0
	gap := func(start int) {
		if start > end {
			statements = append(statements, analysis.Statement{Text: script[end:start], Empty: true, Start: end, End: start})
		}
	}
	for _, s := range parser.Split(script) {
		gap(s.ByteStart)
		statements = append(statements, analysis.Statement{Text: s.Text, Empty: s.Empty, Start: s.ByteStart, End: s.ByteEnd})
		end = s.ByteEnd
	}
	gap(len(script))
	return statements
}

// Parse parses each non-empty segment and returns one statement per node it
// holds, each carrying its segment. A syntax error is positioned in the script.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	var parsed []analysis.ParsedStatement
	for _, segment := range splitScript(script) {
		if segment.Empty {
			continue
		}
		list, err := parser.Parse(segment.Text)
		if err != nil {
			return nil, syntaxError(segment.Text, err, analysis.PositionAt(script, segment.Start))
		}
		for _, item := range list.Items {
			parsed = append(parsed, analysis.ParsedStatement{Statement: segment, Node: item.(*ast.RawStmt).Stmt})
		}
	}
	return parsed, nil
}

// syntaxError positions a parse error of text in the script that holds text
// at start; any other error is returned as is.
func syntaxError(text string, err error, start analysis.Position) error {
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) {
		return err
	}
	position := analysis.PositionAt(text, parseErr.Position).Shift(start)
	return &analysis.SyntaxError{
		Position:   position,
		Message:    fmt.Sprintf("Syntax error at line %d: %s", position.Line, parseErr.Message),
		RawMessage: parseErr.Message,
	}
}

// QuerySpans resolves each statement in the default keyspace, expanding a star
// from the keyspace's synced metadata as stored.
func (engine) QuerySpans(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.ResolvedSpan, error) {
	return resolveStatements(ctx, request, statements, resolveQuerySpan)
}

// resolveStatements resolves each statement in the default keyspace. A USE does
// not switch it for the next: the driver's sessions refuse the statement.
func resolveStatements[T any](
	ctx context.Context,
	request analysis.QuerySpanRequest,
	statements []analysis.QuerySpanStatement,
	resolve func(statement string, opts resolveOptions) (T, error),
) ([]T, error) {
	opts := resolveOptions{DefaultKeyspace: request.DefaultDatabase}
	if load := request.Catalog.MetadataLoader(); load != nil {
		opts.GetDatabaseMetadata = func(keyspace string) (*metadata.DatabaseSchemaMetadata, error) {
			return load(ctx, keyspace)
		}
	}
	results := make([]T, 0, len(statements))
	for _, statement := range statements {
		result, err := resolve(statement.Text, opts)
		if err != nil {
			return nil, syntaxError(statement.Text, err, statement.Start)
		}
		results = append(results, result)
	}
	return results, nil
}
