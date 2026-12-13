package completion

import (
	"cmp"
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/snowflake/parser"
)

// Complete completes the statement of a script at the 1-based line and 0-based
// UTF-16 code-unit caretOffset, as an editor reports a caret. The default
// schema, PUBLIC when empty as in a Snowflake session, resolves names with no
// schema. The catalog is asked for the default database, and for another one a
// name in the statement is qualified by. Without the default database's
// metadata it offers only keywords, built-in functions and statement-local
// names.
func (engine) Complete(ctx context.Context, request analysis.CompletionRequest, statement string, caretLine, caretOffset int) []analysis.Candidate {
	cat := newCatalog(ctx, request)
	stmt, pos := statementAtCaret(statement, analysis.CaretOffset(statement, caretLine, caretOffset))
	got := complete(stmt, pos, cat)

	type key struct {
		typ  analysis.CandidateType
		text string
	}
	seen := make(map[key]bool, len(got))
	result := make([]analysis.Candidate, 0, len(got))
	for _, c := range got {
		k := key{c.Type, c.Text}
		if seen[k] {
			continue
		}
		seen[k] = true
		result = append(result, c)
	}
	slices.SortFunc(result, func(a, b analysis.Candidate) int {
		return cmp.Or(cmp.Compare(a.Type, b.Type), cmp.Compare(a.Text, b.Text))
	})
	return result
}

// bareIdentifier is an identifier Snowflake reads back unchanged without
// quotes: unquoted identifiers resolve upper case.
var bareIdentifier = regexp.MustCompile(`^[A-Z_][A-Z0-9_$]*$`)

// QuoteIdentifierIfNeeded double-quotes name unless Snowflake reads it back
// bare: an unquoted identifier resolves upper case, so a name with lower
// case or special characters, or a reserved keyword, needs quotes. Inside an
// open double quote only embedded quotes are doubled.
func QuoteIdentifierIfNeeded(name string, caretInQuotes bool) string {
	if caretInQuotes {
		return strings.ReplaceAll(name, `"`, `""`)
	}
	if bareIdentifier.MatchString(name) && !parser.IsReservedKeyword(name) {
		return name
	}
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

// statementAtCaret isolates the statement holding bytePos, so neither
// earlier statements nor broken later ones affect completion or its cost.
// Split leaves each semicolon between two segments, so a caret right after
// one is in the next statement, and a caret past the last one, where Split
// may return no segment, starts a statement.
func statementAtCaret(script string, bytePos int) (string, int) {
	bytePos = max(0, min(bytePos, len(script)))
	for _, seg := range parser.Split(script) {
		if bytePos >= seg.ByteStart && bytePos <= seg.ByteEnd {
			return seg.Text, bytePos - seg.ByteStart
		}
	}
	return "", 0
}
