package analysis

import (
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/hive/parser"
)

// Engine is Hive's implementation of the omni/analysis capability interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter       = Engine
	_ analysis.QueryValidator = Engine
	_ analysis.Explainer      = Engine
)

func (engine) Split(script string) ([]analysis.Statement, error) {
	return splitScript(script), nil
}

func splitScript(script string) []analysis.Statement {
	segments := parser.Split(script)
	if len(segments) == 0 {
		return nil
	}
	statements := make([]analysis.Statement, 0, len(segments))
	for _, seg := range segments {
		statements = append(statements, analysis.Statement{
			Text:  seg.Text,
			Empty: seg.Empty(),
			Start: seg.ByteStart,
			End:   seg.ByteEnd,
		})
	}
	return statements
}

func (engine) ValidateQuery(script string) (bool, bool, error) {
	readOnly, returnsData, err := ValidateQuery(script)
	return readOnly, returnsData, syntaxError(script, err, analysis.Position{Line: 1, Column: 1})
}

// syntaxError converts a parse error in text, which starts at base in the
// script, into a *analysis.SyntaxError. Any other error is returned as is.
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

// Explain plans with EXPLAIN FORMATTED when asked for JSON and with EXPLAIN
// otherwise.
func (engine) Explain(statement string, format analysis.ExplainFormat) (string, error) {
	return ExplainStatement(statement, format), nil
}
