// Package analysis judges PartiQL statements for Bytebase: where each ends,
// what it is, and whether it only reads.
package analysis

import (
	"errors"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/dynamodb"
	"github.com/bytebase/omni/dynamodb/parser"
)

// Engine is DynamoDB PartiQL's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter       = Engine
	_ analysis.Parser         = Engine
	_ analysis.QueryValidator = Engine
)

// Split cuts the script lexically; a segment's text ends at its own
// semicolon.
func (engine) Split(script string) ([]analysis.Statement, error) {
	return splitScript(script), nil
}

func splitScript(script string) []analysis.Statement {
	segments := dynamodb.Split(script)
	if len(segments) == 0 {
		return nil
	}
	statements := make([]analysis.Statement, 0, len(segments))
	for _, s := range segments {
		statements = append(statements, analysis.Statement{
			Text:  s.Text,
			Empty: s.Empty(),
			Start: s.ByteStart,
			End:   s.ByteEnd,
		})
	}
	return statements
}

// Parse parses each non-empty segment on its own, a segment of whitespace
// alone counting as empty; its node is the segment's first statement. A syntax
// error is positioned in the script, and its Message is the parser's, which
// names the error's byte offset in the segment.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	var parsed []analysis.ParsedStatement
	for _, segment := range splitScript(script) {
		if segment.Empty || strings.TrimSpace(segment.Text) == "" {
			continue
		}
		statement := analysis.ParsedStatement{Statement: segment}
		list, err := parser.Parse(segment.Text)
		if err != nil {
			return nil, syntaxError(segment.Text, err, analysis.PositionAt(script, segment.Start))
		}
		if len(list.Items) > 0 {
			statement.Node = list.Items[0]
		}
		parsed = append(parsed, statement)
	}
	return parsed, nil
}

// syntaxError positions a parse error of text, which starts at base in the
// script; any other error is returned as is.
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
