package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/bigquery/parser"
)

// Diagnose reports every syntax error except the parser's "statement parsing is
// not yet supported" stubs, which mark valid statements it does not model.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	positions := analysis.NewPositions(script)
	result := []analysis.Diagnostic{}
	// Parse, not ParseBestEffort, which accepts a statement's parsed prefix and
	// drops the junk after it.
	_, err := parser.Parse(script)
	for _, parseErr := range parser.AllErrors(err) {
		if strings.HasSuffix(parseErr.Message, "statement parsing is not yet supported") {
			continue
		}
		result = append(result, analysis.Diagnostic{
			Start:   positions.At(max(parseErr.Position, 0)),
			Message: parseErr.Message,
		})
	}
	return result
}
