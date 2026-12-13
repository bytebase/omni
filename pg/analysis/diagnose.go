package analysis

import (
	"errors"
	"strings"
	"unicode"

	"github.com/bytebase/omni/analysis"
	omnipg "github.com/bytebase/omni/pg"
	"github.com/bytebase/omni/pg/parser"
)

// Diagnose reports the script's first syntax error. The last statement may
// omit its ";". An error the parser did not locate is marked at the script's
// start.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	diagnostics := []analysis.Diagnostic{}
	if trimmed := strings.TrimRightFunc(script, unicode.IsSpace); trimmed != "" && !strings.HasSuffix(trimmed, ";") {
		script += ";"
	}
	_, err := omnipg.Parse(script)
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
