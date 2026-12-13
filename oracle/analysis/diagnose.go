package analysis

import (
	"errors"
	"strings"
	"unicode"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oracle/parser"
)

// Diagnose reports the script's first syntax error. The last statement may
// omit its ";". An error the parser did not locate is marked at the script's
// start.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	trimmed := strings.TrimRightFunc(script, unicode.IsSpace)
	if len(trimmed) > 0 && !strings.HasSuffix(trimmed, ";") {
		script += ";"
	}

	_, err := Parse(script)
	if err == nil {
		return []analysis.Diagnostic{}
	}
	diagnostic := analysis.Diagnostic{Start: analysis.Position{Line: 1, Column: 1}, Message: err.Error()}
	var parseErr *parser.ParseError
	if errors.As(err, &parseErr) {
		diagnostic.Message = parseErr.Message
		if parseErr.Position >= 0 {
			diagnostic.Start = analysis.PositionAt(script, parseErr.Position)
		}
	}
	return []analysis.Diagnostic{diagnostic}
}
