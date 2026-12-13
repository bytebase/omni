package analysis

import "github.com/bytebase/omni/analysis"

// Diagnose reports the script's first syntax error under CockroachDB's
// grammar, at the start of the failing statement when CockroachDB's parser did
// not locate it.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	diagnostics := []analysis.Diagnostic{}
	_, info, err := ParseRaw(script)
	if err == nil {
		return diagnostics
	}
	return append(diagnostics, analysis.Diagnostic{
		Start:   analysis.PositionAt(script, info.Position),
		Message: info.Message,
	})
}
