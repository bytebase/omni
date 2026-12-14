package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/mongo/parser"
)

// Diagnose reports every syntax error a best-effort parse recovers from, not
// only the first.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	var diagnostics []analysis.Diagnostic
	for _, parseErr := range parser.ParseBestEffort(script).Errors {
		diagnostics = append(diagnostics, analysis.Diagnostic{
			Start:   analysis.Position{Line: parseErr.Line, Column: parseErr.Column},
			Message: parseErr.Message,
		})
	}
	return diagnostics
}
