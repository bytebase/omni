package analysis

import (
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

// Engine is Databricks's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.Splitter        = Engine
	_ analysis.Diagnoser       = Engine
	_ analysis.StatementRanger = Engine
	_ analysis.Explainer       = Engine
	_ analysis.QueryValidator  = Engine
)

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
