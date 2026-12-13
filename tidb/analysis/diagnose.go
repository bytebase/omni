package analysis

import (
	"cmp"
	"errors"

	"github.com/bytebase/omni/analysis"
)

// Diagnose reports the script's first syntax error as Parse finds it, parsed in
// the text of its statement through the ";" that follows. An error that is not a
// syntax error is marked at the script's start.
func (e engine) Diagnose(script string) []analysis.Diagnostic {
	diagnostics := []analysis.Diagnostic{}
	_, err := e.Parse(script)
	if err == nil {
		return diagnostics
	}
	diagnostic := analysis.Diagnostic{Start: analysis.Position{Line: 1, Column: 1}, Message: err.Error()}
	var syntaxErr *analysis.SyntaxError
	if errors.As(err, &syntaxErr) {
		diagnostic.Start = syntaxErr.Position
		diagnostic.Message = cmp.Or(syntaxErr.RawMessage, syntaxErr.Message)
	}
	return append(diagnostics, diagnostic)
}
