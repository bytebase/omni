// Package analysis provides parser-backed SQL analysis for Databricks SQL:
// statement splitting (including compound BEGIN ... END blocks), statement
// classification, read-only query validation, EXPLAIN rewriting and
// inspection, syntax diagnostics, statement ranges, and view dependency
// extraction / DDL qualification.
package analysis

import (
	"strings"
	"unicode"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

// Split splits script into Databricks SQL segments at top-level semicolons
// using databricks/parser's lexer, keeping compound BEGIN ... END scripting
// blocks and procedure bodies intact. Each segment's Text includes leading whitespace and
// comments since the previous segment, the terminating semicolon when present,
// and any same-line trailing comment after the semicolon, so byte offsets stay
// contiguous with script[Start:End]. Empty segments (lone semicolons,
// whitespace, or comment-only chunks) are retained with Empty set to true.
func (engine) Split(script string) ([]analysis.Statement, error) {
	segments := parser.Split(script)
	if len(segments) == 0 {
		return nil, nil
	}
	statements := make([]analysis.Statement, 0, len(segments))
	for _, seg := range segments {
		statements = append(statements, analysis.Statement{
			Text:  seg.Text,
			Empty: seg.Empty(),
			Start: seg.ByteStart,
			End:   seg.ByteEnd,
		})
	}
	return statements, nil
}

// TrimStatement drops surrounding whitespace and trailing semicolons from
// statement so a split segment's terminator does not reach the server.
func TrimStatement(statement string) string {
	return strings.TrimLeftFunc(strings.TrimRightFunc(statement, isSpaceOrSemicolon), unicode.IsSpace)
}

func isSpaceOrSemicolon(r rune) bool {
	return unicode.IsSpace(r) || r == ';'
}
