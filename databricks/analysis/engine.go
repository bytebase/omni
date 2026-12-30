package analysis

import (
	"errors"
	"fmt"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

// Engine is Databricks's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter        = Engine
	_ analysis.Parser          = Engine
	_ analysis.Diagnoser       = Engine
	_ analysis.StatementRanger = Engine
	_ analysis.Explainer       = Engine
	_ analysis.QueryValidator  = Engine
)

// Parse parses each statement of script into a *parser.ParsedStmt, positioned in
// the statement's Text. A syntax error is positioned in the script.
func (engine) Parse(script string) ([]analysis.ParsedStatement, error) {
	var parsed []analysis.ParsedStatement
	for _, seg := range parser.Split(script) {
		if seg.Empty() {
			continue
		}
		result, err := parser.Parse(seg.Text)
		if err != nil {
			if lexErr := firstLexError(seg.Text); lexErr != nil {
				err = lexErr
			}
			return nil, syntaxError(script, offsetParseError(err, seg.ByteStart))
		}
		if len(result.Statements) != 1 {
			return nil, fmt.Errorf("expected one statement, got %d", len(result.Statements))
		}
		parsed = append(parsed, analysis.ParsedStatement{
			Statement: analysis.Statement{Text: seg.Text, Start: seg.ByteStart, End: seg.ByteEnd},
			Node:      result.Statements[0],
		})
	}
	return parsed, nil
}

// syntaxError converts a *parser.ParseError in script into a *SyntaxError; any
// other error is returned as is.
func syntaxError(script string, err error) error {
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) {
		return err
	}
	return &analysis.SyntaxError{
		Position:   analysis.PositionAt(script, parseErr.Position),
		Message:    err.Error(),
		RawMessage: parseErr.Message,
	}
}
