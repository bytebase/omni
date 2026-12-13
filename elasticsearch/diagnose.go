package elasticsearch

import "github.com/bytebase/omni/analysis"

// Diagnose marks the one character each syntax error of the script is about. A
// script the console parser cannot decode reports none.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	parseResult, _, _ := parseREST(script, false)
	if parseResult == nil {
		return nil
	}

	var diagnostics []analysis.Diagnostic
	for _, err := range parseResult.Errors {
		if err == nil {
			continue
		}
		diagnostics = append(diagnostics, analysis.Diagnostic{
			Start:   analysis.Position{Line: err.Position.Line + 1, Column: err.Position.Column},
			Message: err.Message,
		})
	}
	return diagnostics
}
