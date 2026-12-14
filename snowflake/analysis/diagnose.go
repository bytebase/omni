package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/snowflake/parser"
)

// Diagnose reports every syntax error of each statement, tokens left over after
// one included.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	positions := analysis.NewPositions(script)
	found := parser.ParseStrict(script).Errors
	result := make([]analysis.Diagnostic, 0, len(found))
	for _, parseErr := range found {
		result = append(result, analysis.Diagnostic{
			Start:   positions.At(max(parseErr.Position, 0)),
			Message: parseErr.Message,
		})
	}
	return result
}
