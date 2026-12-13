package analysis

import (
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/clickhouse/parser"
)

// Engine is ClickHouse's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter       = Engine
	_ analysis.Diagnoser      = Engine
	_ analysis.QueryValidator = Engine
	_ analysis.Explainer      = Engine
)

// syntaxError converts a parse error in script into a *analysis.SyntaxError.
// Any other error is returned as is.
func syntaxError(script string, err error) error {
	var parseErr *parser.ParseError
	if !errors.As(err, &parseErr) {
		return err
	}
	return &analysis.SyntaxError{
		Position:   analysis.PositionAt(script, parseErr.Position),
		Message:    parseErr.Error(),
		RawMessage: parseErr.Message,
	}
}
