package analysis

import (
	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift/parser"
)

// StatementRanges returns each statement's range through its trailing ";",
// skipping empty segments.
//
// A script that parses gives each statement's first token as its start, so the
// comments and whitespace before it are not in the range. A script the parser
// rejects falls back to the splitter's own boundaries, which keep them.
func (engine) StatementRanges(script string) []analysis.LSPRange {
	_, parseErr := parser.Parse(script)
	var ranges []analysis.ByteRange
	for _, segment := range parser.Split(script) {
		if segment.Empty() {
			continue
		}
		start := segment.ByteStart
		if parseErr == nil {
			start += leadingTriviaLen(segment.Text)
		}
		ranges = append(ranges, analysis.ByteRange{Start: start, End: segment.ByteEnd})
	}
	return analysis.LSPRanges(script, ranges)
}

// leadingTriviaLen returns the length of the whitespace, semicolons and
// comments a segment holds before its first statement token.
func leadingTriviaLen(statement string) int {
	i := 0
	for i < len(statement) {
		switch {
		case isTriviaSpace(statement[i]) || statement[i] == ';':
			i++
		case statement[i] == '-' && i+1 < len(statement) && statement[i+1] == '-':
			i += 2
			for i < len(statement) && statement[i] != '\n' {
				i++
			}
		case statement[i] == '/' && i+1 < len(statement) && statement[i+1] == '*':
			i += 2
			depth := 1
			for i < len(statement) && depth > 0 {
				if statement[i] == '/' && i+1 < len(statement) && statement[i+1] == '*' {
					depth++
					i += 2
				} else if statement[i] == '*' && i+1 < len(statement) && statement[i+1] == '/' {
					depth--
					i += 2
				} else {
					i++
				}
			}
		default:
			return i
		}
	}
	return i
}

func isTriviaSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}
