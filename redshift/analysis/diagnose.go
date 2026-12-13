package analysis

import (
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift"
	"github.com/bytebase/omni/redshift/parser"
)

// Diagnose reports the script's first syntax error. It parses the script
// whole, as the editor shows it.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	diagnostics := []analysis.Diagnostic{}
	_, err := redshift.Parse(script)
	if err == nil {
		return diagnostics
	}
	diagnostic := analysis.Diagnostic{Start: analysis.Position{Line: 1, Column: 1}, Message: err.Error()}
	var parseErr *parser.ParseError
	if errors.As(err, &parseErr) {
		diagnostic = analysis.Diagnostic{Start: analysis.PositionAt(script, parseErr.Position), Message: parseErr.Message}
	}
	return append(diagnostics, diagnostic)
}
