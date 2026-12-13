package analysis

import (
	"strings"
	"unicode"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/starrocks/parser"
)

// StatementRanges returns the range of each statement in a script.
//
// Empty (whitespace-only) segments are skipped, and a range includes the
// trailing ';' when present. A comment-only script — or comment-only text
// after the last statement — still gets a range, because an editor that counts
// statement positions must not lose ground to a buffer of comments.
func (engine) StatementRanges(script string) []analysis.LSPRange {
	trimmed := strings.TrimRightFunc(script, unicode.IsSpace)

	var segments []parser.Segment
	for _, segment := range parser.Split(trimmed) {
		if !segment.Empty() {
			segments = append(segments, segment)
		}
	}
	if len(segments) == 0 {
		// No segment holds a statement. An editor still wants a range
		// covering the non-whitespace span.
		return analysis.LSPRanges(script, commentOnlyRanges(trimmed))
	}

	var ranges []analysis.ByteRange
	for _, segment := range segments {
		// Skip only leading whitespace — leading comments are kept inside the
		// range, matching the prior ANTLR-helper behaviour, which includes
		// hidden-channel tokens but excludes pure whitespace.
		trimStart := segment.ByteStart
		for trimStart < segment.ByteEnd && isRangeSpace(trimmed[trimStart]) {
			trimStart++
		}
		end := segment.ByteEnd
		if end < len(trimmed) && trimmed[end] == ';' {
			end++
		}
		ranges = append(ranges, analysis.ByteRange{Start: trimStart, End: end})
	}

	// Trailing comment-only content: the loop above skips comment-only
	// segments, so any non-whitespace bytes between the last segment's end and
	// the end of the trimmed input would otherwise be lost. Redundant
	// delimiters open no statement, so a run of them alone adds no range.
	if len(segments) > 0 {
		i := segments[len(segments)-1].ByteEnd
		for i < len(trimmed) && (isRangeSpace(trimmed[i]) || trimmed[i] == ';') {
			i++
		}
		if i < len(trimmed) {
			ranges = append(ranges, analysis.ByteRange{Start: i, End: len(trimmed)})
		}
	}

	return analysis.LSPRanges(script, ranges)
}

// commentOnlyRanges emits a single range covering the non-whitespace span of
// trimmed, or nil when nothing in it looks like a comment. Pure delimiters
// (a single ';') are not turned into ranges; the legacy helper dropped
// single-terminator inputs.
func commentOnlyRanges(trimmed string) []analysis.ByteRange {
	if !containsCommentMarker(trimmed) {
		return nil
	}
	start := 0
	for start < len(trimmed) && isRangeSpace(trimmed[start]) {
		start++
	}
	if start >= len(trimmed) {
		return nil
	}
	return []analysis.ByteRange{{Start: start, End: len(trimmed)}}
}

// containsCommentMarker reports whether s contains one of the comment
// introducers parser.Split's lexer skips (`--`, `/*`). Neither engine has a
// `//` or a `#` comment, so those are not markers: they leave a chunk the
// splitter keeps. A string literal could false-positive, but this runs only
// when the splitter found no segments at all.
func containsCommentMarker(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if i+1 < len(s) {
			if c == '-' && s[i+1] == '-' {
				return true
			}
			if c == '/' && s[i+1] == '*' {
				return true
			}
		}
	}
	return false
}

func isRangeSpace(c byte) bool {
	return c == ' ' || c == '\t' || c == '\n' || c == '\r'
}
