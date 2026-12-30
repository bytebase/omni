package analysis

import (
	"strings"
	"unicode"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

// StatementRanges returns the range of each statement of a script, from the
// first character that is no space, so the comments before a statement are in
// its range, through its ";" and a comment after that on the same line. It
// splits as Split does, so a statement that does not parse has its range too.
func (engine) StatementRanges(script string) []analysis.LSPRange {
	var ranges []analysis.ByteRange
	for _, seg := range parser.Split(script) {
		if seg.Empty() {
			continue
		}
		ranges = append(ranges, analysis.ByteRange{
			Start: seg.ByteEnd - len(strings.TrimLeftFunc(seg.Text, unicode.IsSpace)),
			End:   seg.ByteStart + len(strings.TrimRightFunc(seg.Text, unicode.IsSpace)),
		})
	}
	return analysis.LSPRanges(script, ranges)
}
