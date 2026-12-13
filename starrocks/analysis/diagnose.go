package analysis

import (
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/starrocks/parser"
)

// Diagnose returns the syntax diagnostics of a script. The parser's
// "statement parsing is not yet supported" dispatch stubs are filtered out:
// they report a parser gap, not an error in the SQL.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	positions := analysis.NewPositions(script)
	parsed := parser.Diagnose(script)
	diagnostics := make([]analysis.Diagnostic, 0, len(parsed))
	for _, diagnostic := range parsed {
		if strings.HasSuffix(diagnostic.Msg, "statement parsing is not yet supported") {
			continue
		}
		diagnostics = append(diagnostics, analysis.Diagnostic{
			Start:   positions.At(diagnostic.Loc.Start),
			Message: diagnostic.Msg,
		})
	}
	return diagnostics
}
