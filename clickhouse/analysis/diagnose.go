package analysis

import (
	"errors"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/clickhouse/parser"
)

// Diagnose parses the script with ClickHouse's grammar, one statement at a
// time, and reports its first syntax error. An error the parser did not locate
// is marked at the script's start.
func (engine) Diagnose(script string) []analysis.Diagnostic {
	for _, seg := range parser.Split(script) {
		if seg.Empty() {
			continue
		}
		_, err := parser.Parse(seg.Text)
		if err == nil {
			continue
		}
		diagnostic := analysis.Diagnostic{Start: analysis.Position{Line: 1, Column: 1}, Message: err.Error()}
		var parseErr *parser.ParseError
		if errors.As(err, &parseErr) {
			diagnostic.Message = parseErr.Message
			if offset := seg.ByteStart + parseErr.Position; offset >= 0 {
				diagnostic.Start = analysis.PositionAt(script, offset)
			}
		}
		return []analysis.Diagnostic{diagnostic}
	}
	return []analysis.Diagnostic{}
}
