package completion

import (
	"bytes"
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/cockroachdb/cockroachdb-parser/pkg/sql/lexbase"
	crparser "github.com/cockroachdb/cockroachdb-parser/pkg/sql/parser"

	"github.com/bytebase/omni/analysis"
)

// Complete completes the statement of a script at the 1-based line and 0-based
// UTF-16 code-unit caretOffset, as an editor reports a caret. The default
// schema resolves unqualified names before "public". Without the default
// database's metadata it offers only keywords and statement-local names such
// as CTEs.
func (engine) Complete(ctx context.Context, request analysis.CompletionRequest, statement string, caretLine, caretOffset int) []analysis.Candidate {
	var cat *catalog
	if loadDatabase := request.Catalog.MetadataLoader(); loadDatabase != nil && request.DefaultDatabase != "" {
		if meta, err := loadDatabase(ctx, request.DefaultDatabase); err == nil && meta != nil {
			cat = newCatalog(meta, request.DefaultSchema)
		}
	}

	stmt, pos := statementAtCaret(statement, analysis.CaretOffset(statement, caretLine, caretOffset))
	got := complete(ctx, stmt, pos, cat)

	type key struct {
		typ  analysis.CandidateType
		text string
	}
	seen := make(map[key]bool, len(got.candidates))
	result := make([]analysis.Candidate, 0, len(got.candidates))
	for _, c := range got.candidates {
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

// QuoteIdentifierIfNeeded double-quotes name when CockroachDB would not read
// it back bare: it has upper case or special characters, or is a reserved
// keyword. Inside an open double quote only embedded quotes are doubled.
func QuoteIdentifierIfNeeded(name string, caretInQuotes bool) string {
	if caretInQuotes {
		return strings.ReplaceAll(name, `"`, `""`)
	}
	var buf bytes.Buffer
	lexbase.EncodeRestrictedSQLIdent(&buf, name, lexbase.EncNoFlags)
	return buf.String()
}

// statementAtCaret isolates the statement holding bytePos, so neither
// earlier statements nor broken later ones affect completion or its cost. A
// caret right after a statement's semicolon starts the next statement.
func statementAtCaret(script string, bytePos int) (string, int) {
	bytePos = max(0, min(bytePos, len(script)))
	start := 0
	for {
		n, ok := splitFirst(script[start:])
		if !ok {
			return script[start:], bytePos - start
		}
		end := start + n
		if bytePos < end {
			return script[start:end], bytePos - start
		}
		start = end
		if bytePos == end && strings.TrimSpace(script[end:]) == "" {
			return "", 0
		}
	}
}

// splitFirst returns the length of the first statement of script through
// its semicolon, or false when no semicolon ends one.
func splitFirst(script string) (n int, ok bool) {
	defer func() {
		if recover() != nil {
			n, ok = 0, false
		}
	}()
	return crparser.SplitFirstStatement(script)
}
