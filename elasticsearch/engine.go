package elasticsearch

import "github.com/bytebase/omni/analysis"

// Engine is Elasticsearch's implementation of the omni/analysis capability
// interfaces.
var Engine engine

type engine struct{}

var (
	_ analysis.StrictSplitter  = Engine
	_ analysis.StatementRanger = Engine
	_ analysis.Diagnoser       = Engine
)

// SplitStrict returns no statement for a script that holds no request, and
// fails only on a script the console parser cannot decode.
func (engine) SplitStrict(script string) ([]analysis.Statement, error) {
	return splitRequests(script)
}

// StatementRanges returns an empty, non-nil list for a script with no request.
func (engine) StatementRanges(script string) []analysis.LSPRange {
	// GetStatementRanges reports a script it cannot parse as having no
	// requests; its error is always nil.
	ranges, _ := GetStatementRanges(script)
	converted := make([]analysis.LSPRange, 0, len(ranges))
	for _, r := range ranges {
		converted = append(converted, analysis.LSPRange{
			Start: analysis.LSPPosition{Line: r.Start.Line, Character: r.Start.Character},
			End:   analysis.LSPPosition{Line: r.End.Line, Character: r.End.Character},
		})
	}
	return converted
}

// Diagnose marks the one character at each position Diagnose reports. That
// column is already 1-based, but the editor has always drawn it as a 0-based
// character, one past the error; the added column keeps the marker there.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	// Diagnose reports a script it cannot parse as having no errors; its
	// error is always nil.
	diagnostics, _ := Diagnose(script)
	var converted []analysis.Diagnostic
	for _, d := range diagnostics {
		converted = append(converted, analysis.Diagnostic{
			Start:    analysis.Position{Line: d.Range.Start.Line + 1, Column: d.Range.Start.Column + 1},
			Severity: analysis.DiagnosticSeverity(d.Severity),
			Message:  d.Message,
		})
	}
	return converted
}
