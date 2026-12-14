package parser

import (
	"strings"
	"unicode/utf8"

	"github.com/bytebase/omni/mssql/ast"
)

// Segment is one segment of a T-SQL script. Empty marks a GO batch separator, a
// lone semicolon, and whitespace or comments alone.
type Segment struct {
	Text      string
	ByteStart int
	ByteEnd   int
	Empty     bool
}

// StatementSegments returns the segment of each statement of list, which Parse
// or ParseScript read from sql. A segment starts where the one before it ends,
// and ends at the semicolon after its statement or, with none there, at the
// statement's last token.
func StatementSegments(sql string, list *ast.List) []Segment {
	segments := make([]Segment, 0, len(list.Items))
	start := 0
	for _, item := range list.Items {
		end := ast.NodeLoc(item).End
		if end <= start {
			end = len(sql)
		}
		semicolon := end
		for semicolon < len(sql) && strings.IndexByte(" \t\n\r", sql[semicolon]) >= 0 {
			semicolon++
		}
		if semicolon < len(sql) && sql[semicolon] == ';' {
			end = semicolon + 1
		}
		segments = append(segments, Segment{Text: sql[start:end], ByteStart: start, ByteEnd: end})
		start = end
	}
	return segments
}

// Split splits a T-SQL script into statement segments.
//
// When Parse succeeds, Split derives statement boundaries from the parsed AST so
// semicolon-less T-SQL statements and compound bodies (such as CREATE PROCEDURE
// with internal semicolons) stay intact while GO batch separators, lone
// semicolons, and trailing comment-only segments become Empty segments. When
// Parse fails on incomplete or invalid SQL, Split falls back to
// splitBySemicolon.
//
// Returned segments are contiguous: seg[0].ByteStart == 0 and
// seg[i].ByteStart == seg[i-1].ByteEnd.
func Split(sql string) []Segment {
	if len(sql) == 0 {
		return nil
	}
	list, err := Parse(sql)
	if err != nil {
		return splitBySemicolon(sql, 0, true)
	}

	result := make([]Segment, 0, len(list.Items))
	prevByte := 0

	emit := func(endByte int, empty bool) {
		result = append(result, Segment{
			Text:      sql[prevByte:endByte],
			ByteStart: prevByte,
			ByteEnd:   endByte,
			Empty:     empty,
		})
		prevByte = endByte
	}

	// emitPreGapSemicolons emits an Empty segment for each top-level semicolon
	// in sql[prevByte:limit] (skipping comments) so parsed and fallback paths
	// agree on separator counts.
	emitPreGapSemicolons := func(limit int) {
		i := prevByte
		for i < limit {
			switch sql[i] {
			case '-':
				if isTSQLLineComment(sql, i, limit) {
					i = LineCommentEnd(sql[:limit], i)
				} else {
					i++
				}
			case '/':
				if i+1 < limit && sql[i+1] == '*' {
					i, _ = BlockCommentEnd(sql[:limit], i)
				} else {
					i++
				}
			case ';':
				i++
				emit(i, true)
			default:
				i++
			}
		}
	}

	for i, segment := range StatementSegments(sql, list) {
		node := list.Items[i]
		contentStart := ast.NodeLoc(node).Start
		if contentStart > prevByte && contentStart <= segment.ByteEnd {
			emitPreGapSemicolons(contentStart)
		}

		_, isGo := node.(*ast.GoStmt)
		emit(segment.ByteEnd, isGo || isOnlyTSQLSpace(sql[prevByte:segment.ByteEnd]))
	}

	// Process any unparsed tail through the lexical splitter so lone semicolons
	// and comments become Empty segments while malformed trailing tokens (such
	// as unterminated strings or block comments) stay non-empty.
	if prevByte < len(sql) {
		atLineStart := prevByte == 0 || sql[prevByte-1] == '\n'
		result = append(result, splitBySemicolon(sql, prevByte, atLineStart)...)
	}
	if len(result) == 0 {
		return nil
	}
	return result
}

// splitBySemicolon splits sql[start:] lexically at top-level semicolons and
// standalone GO batch separator lines without parsing. It skips single-quoted
// strings (with ” escapes), double-quoted identifiers ("" escapes), bracketed
// identifiers (]] escapes), line comments (--, honoring SQL Server's --(*
// exception), and nested block comments (/* ... */). It never fails;
// unterminated strings, identifiers, or block comments stay non-empty so
// callers that parse each segment surface the exact lexical error. atLineStart
// reports that only spaces and tabs stand before start on its line.
func splitBySemicolon(sql string, start int, atLineStart bool) []Segment {
	var result []Segment
	hasContent := false
	lastContentEnd := start

	emit := func(end int, empty bool) {
		result = append(result, Segment{
			Text:      sql[start:end],
			ByteStart: start,
			ByteEnd:   end,
			Empty:     empty,
		})
		start = end
		hasContent = false
		lastContentEnd = end
	}

	i := start
	for i < len(sql) {
		ch := sql[i]
		if ch == '\n' || ch == '\r' {
			i++
			atLineStart = ch == '\n'
			continue
		}
		if size, ok := matchTSQLInlineSpace(sql, i); ok {
			// Only spaces and tabs may precede GO on its line.
			atLineStart = atLineStart && (ch == ' ' || ch == '\t')
			i += size
			continue
		}
		switch ch {
		case '-':
			if isTSQLLineComment(sql, i, len(sql)) {
				i = LineCommentEnd(sql, i)
				atLineStart = sql[i-1] == '\n'
			} else if strings.HasPrefix(sql[i:], "--(*") {
				// SQL Server rejects --(* as an illegal ODBC initiator rather
				// than a line comment; advance past all four bytes as content.
				i += 4
				hasContent = true
				lastContentEnd = i
				atLineStart = false
			} else {
				i++
				hasContent = true
				lastContentEnd = i
				atLineStart = false
			}
		case '/':
			if i+1 < len(sql) && sql[i+1] == '*' {
				end, closed := BlockCommentEnd(sql, i)
				i = end
				if !closed {
					// Unterminated block comment is malformed SQL, not empty trivia.
					hasContent = true
					lastContentEnd = i
				}
				atLineStart = false
			} else {
				i++
				hasContent = true
				lastContentEnd = i
				atLineStart = false
			}
		case '\'':
			i = skipTSQLDelimited(sql, i, '\'')
			hasContent = true
			lastContentEnd = i
			atLineStart = false
		case '"':
			i = skipTSQLDelimited(sql, i, '"')
			hasContent = true
			lastContentEnd = i
			atLineStart = false
		case '[':
			i = skipTSQLDelimited(sql, i, ']')
			hasContent = true
			lastContentEnd = i
			atLineStart = false
		case ';':
			i++
			emit(i, !hasContent)
			atLineStart = false
		case 'g', 'G':
			if atLineStart {
				atLineStart = false
				if _, _, ok := GoSeparator(sql[i:]); ok {
					if hasContent {
						emit(lastContentEnd, false)
					}
					// The separator runs to its line break: the rest is a
					// comment, whatever it holds.
					if lineEnd := strings.IndexAny(sql[i:], "\r\n"); lineEnd >= 0 {
						i += lineEnd
					} else {
						i = len(sql)
					}
					emit(i, true)
					continue
				}
			}
			i++
			hasContent = true
			lastContentEnd = i
		default:
			i++
			hasContent = true
			lastContentEnd = i
			atLineStart = false
		}
	}

	if start < len(sql) && !isOnlyTSQLSpace(sql[start:]) {
		emit(len(sql), !hasContent)
	}
	return result
}

// isTSQLLineComment reports whether sql[i:limit] opens a valid T-SQL line
// comment. SQL Server rejects "--(*" (OdbcInitiator) instead of treating it as
// a comment.
func isTSQLLineComment(sql string, i, limit int) bool {
	return i+1 < limit && sql[i] == '-' && sql[i+1] == '-' && !strings.HasPrefix(sql[i:limit], "--(*")
}

// skipTSQLDelimited skips a T-SQL string literal ('...'), double-quoted
// identifier ("..."), or bracketed identifier ([...]), where doubling close
// escapes it.
func skipTSQLDelimited(sql string, i int, close byte) int {
	i++ // skip opener
	for i < len(sql) {
		if sql[i] == close {
			i++
			if i < len(sql) && sql[i] == close {
				i++
				continue
			}
			return i
		}
		i++
	}
	return i
}

// matchTSQLInlineSpace checks whether sql[i:] starts with a SQL Server
// non-newline whitespace character (WS_CHAR_WO_NEWLINE in TSql160.g) and
// returns its UTF-8 byte length.
func matchTSQLInlineSpace(sql string, i int) (int, bool) {
	ch := sql[i]
	if ch < 0x80 {
		if ch <= 0x20 && ch != '\n' && ch != '\r' {
			return 1, true
		}
		return 0, false
	}
	r, size := utf8.DecodeRuneInString(sql[i:])
	if isTSQLInlineSpaceRune(r) {
		return size, true
	}
	return 0, false
}

func isTSQLInlineSpaceRune(r rune) bool {
	if r <= 0x20 {
		return r != '\n' && r != '\r'
	}
	switch {
	case r == 0x0085, r == 0x00a0, r == 0x1680,
		r >= 0x2000 && r <= 0x200b,
		r == 0x2028, r == 0x2029, r == 0x202f, r == 0x205f, r == 0x3000:
		return true
	default:
		return false
	}
}

func isOnlyTSQLSpace(s string) bool {
	for i := 0; i < len(s); {
		if s[i] == '\n' || s[i] == '\r' {
			i++
			continue
		}
		size, ok := matchTSQLInlineSpace(s, i)
		if !ok {
			return false
		}
		i += size
	}
	return true
}
