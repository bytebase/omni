package completion

import (
	"cmp"
	"context"
	"regexp"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/starrocks/parser"
)

// Complete completes the statement of script at the caret. An unqualified name
// is in the default database; another database is loaded when a name in the
// statement is qualified by it. Without the catalog's metadata, completion
// offers keywords only.
func (engine) Complete(ctx context.Context, request analysis.CompletionRequest, script string, caretLine, caretOffset int) []analysis.Candidate {
	cat := newCatalog(ctx, request)
	stmt, pos := statementAtCaret(script, analysis.CaretOffset(script, caretLine, caretOffset))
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

// bareIdentifier is an identifier StarRocks's lexer reads as one unquoted word.
var bareIdentifier = regexp.MustCompile(`^[A-Za-z_$][A-Za-z0-9_$]*$`)

// quoteIdentifierIfNeeded backtick-quotes name unless StarRocks reads it back
// bare: a word of identifier characters that is not a reserved keyword.
// Inside an open backtick only embedded backticks are doubled.
func quoteIdentifierIfNeeded(name string, caretInBackticks bool) string {
	if caretInBackticks {
		return strings.ReplaceAll(name, "`", "``")
	}
	if bareIdentifier.MatchString(name) {
		if kind, ok := parser.KeywordToken(name); !ok || !parser.IsReserved(kind) {
			return name
		}
	}
	return "`" + strings.ReplaceAll(name, "`", "``") + "`"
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
