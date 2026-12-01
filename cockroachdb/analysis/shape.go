package analysis

import (
	"strings"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/lexbase"
	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/scanner"

	"github.com/bytebase/omni/analysis"
)

// statementShape is text's analysis.StatementShape under CockroachDB's scanner,
// or text itself when it does not scan.
func statementShape(text string) string {
	inspected := scanner.Inspect(text)
	last := inspected[len(inspected)-1]
	if last.ID == lexbase.ERROR {
		return text
	}
	tokens := make([]analysis.ShapeToken, 0, len(inspected)-1)
	for _, token := range inspected[:len(inspected)-1] {
		var literal bool
		switch token.ID {
		case lexbase.SCONST, lexbase.BCONST, lexbase.BITCONST, lexbase.ICONST, lexbase.FCONST:
			literal = true
		default:
		}
		// A quoted token's End runs past the whitespace the scanner read looking for a continuation.
		start := int(token.Start)
		end := start + len(strings.TrimRight(text[start:token.End], " \t\r\n\f"))
		tokens = append(tokens, analysis.ShapeToken{Start: start, End: end, Literal: literal})
	}
	return analysis.StatementShape(text, tokens)
}
