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

// Parse returns every segment of the script, a segment of whitespace alone
// counting as empty, and parses each non-empty one on its own; its node is the
// segment's first statement. A syntax error is positioned in the script, and
// its Message is the parser's, which names the error's byte offset in the
// segment.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	var parsed []analysis.ParsedStatement
	for _, segment := range splitScript(script) {
		if strings.TrimSpace(segment.Text) == "" {
			segment.Empty = true
		}
		statement := analysis.ParsedStatement{Statement: segment}
		if !segment.Empty {
			list, err := parser.Parse(segment.Text)
			if err != nil {
				return nil, segmentSyntaxError(script, segment, err)
			}
			if len(list.Items) > 0 {
				statement.Node = list.Items[0]
			}
		}
		parsed = append(parsed, statement)
	}
	return parsed, nil
}

func segmentSyntaxError(script string, segment analysis.Statement, err error) error {
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) {
		return err
	}
	return &analysis.SyntaxError{
		Position:   analysis.PositionAt(segment.Text, parseErr.Position).Shift(analysis.PositionAt(script, segment.Start)),
		Message:    parseErr.Error(),
		RawMessage: parseErr.Message,
	}
}

// ValidateQuery reports a script of DQL only as read-only and returning rows,
// and anything else it parses as neither. A syntax error's Message is the
// parser's, which names the error's byte offset.
func (engine) ValidateQuery(script string) (bool, bool, error) {
	err := ValidateQuery(script)
	if err == nil {
		return true, true, nil
	}
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) {
		return false, false, nil
	}
	return false, false, &analysis.SyntaxError{
		Position:   analysis.PositionAt(script, parseErr.Position),
		Message:    parseErr.Error(),
		RawMessage: parseErr.Message,
	}
}
