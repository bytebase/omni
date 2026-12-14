package analysis

import (
	"unicode"
	"unicode/utf8"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/tidb/parser"
)

// StatementRanges returns the range of each top-level statement in a script,
// for editors that run the statement under the cursor. It splits lexically,
// so a statement with a syntax error keeps its range and so do the statements
// around it.
//
// A range starts at the statement's first non-whitespace byte and ends past
// its ';' when present. With a custom DELIMITER the range stops before the
// delimiter. A script with no statements returns nil.
func (engine) StatementRanges(script string) []analysis.LSPRange {
	var ranges []analysis.ByteRange
	for _, seg := range parser.Split(script) {
		// A segment holding no statement (a lone ';') has no range to run.
		if seg.Empty() {
			continue
		}
		start := min(seg.ByteStart+leadingWhitespaceBytes(script, seg.ByteStart, seg.ByteEnd), seg.ByteEnd)
		end := seg.ByteEnd + delimLenAt(script, seg.ByteEnd)
		ranges = append(ranges, analysis.ByteRange{Start: start, End: end})
	}
	return analysis.LSPRanges(script, ranges)
}

// leadingWhitespaceBytes returns the number of leading Unicode whitespace
// bytes within sql[start:end].
func leadingWhitespaceBytes(sql string, start, end int) int {
	if start < 0 {
		start = 0
	}
	if end > len(sql) {
		end = len(sql)
	}
	i := start
	for i < end {
		r, size := utf8.DecodeRuneInString(sql[i:])
		if !unicode.IsSpace(r) {
			break
		}
		i += size
	}
	return i - start
}

// delimLenAt returns 1 when the default ';' delimiter sits at sql[byteEnd],
// and 0 otherwise, including for a custom DELIMITER.
func delimLenAt(sql string, byteEnd int) int {
	if byteEnd < 0 || byteEnd >= len(sql) {
		return 0
	}
	if sql[byteEnd] == ';' {
		return 1
	}
	return 0
}
