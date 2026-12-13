package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/snowflake/parser"
)

// Split cuts a script into statements with parser.Split, keeping each
// statement's trailing ';' in its text and range. It returns nil for an empty
// script.
//
// A segment holding no statement (a lone ';', a comment) is returned with Empty
// set, so a caller that accounts for every delimiter sees one entry per ';'; a
// caller that executes or classifies statements skips it.
func (engine) Split(script string) ([]analysis.Statement, error) {
	return splitScript(script), nil
}

// splitScript is Split, which never fails, for this package's own callers.
func splitScript(script string) []analysis.Statement {
	var stmts []analysis.Statement
	for _, seg := range parser.Split(script) {
		// parser.Split excludes the ';' from the segment and points ByteEnd at it.
		text := seg.Text
		end := seg.ByteEnd
		if end < len(script) && script[end] == ';' {
			text = script[seg.ByteStart : end+1]
			end++
		}
		stmts = append(stmts, analysis.Statement{
			Text:  text,
			Empty: seg.Empty(),
			Start: seg.ByteStart,
			End:   end,
		})
	}
	return stmts
}
