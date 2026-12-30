package completion

import (
	"cmp"
	"context"
	"slices"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

// Engine is Databricks' completion as Bytebase calls it.
var Engine engine

type engine struct{}

var _ analysis.Completer = Engine

// Complete completes the statement of a script at the 1-based line and 0-based
// UTF-16 code-unit caretOffset, as an editor reports a caret. A database of the
// request is a Unity Catalog catalog; the default schema, "default" when empty
// as in a new session, resolves names with no schema. Only the default catalog
// and the catalogs the names at the caret go through are loaded.
func (engine) Complete(ctx context.Context, request analysis.CompletionRequest, script string, caretLine, caretOffset int) []analysis.Candidate {
	stmt, caret := statementAt(script, analysis.CaretOffset(script, caretLine, caretOffset))
	candidates := complete(stmt, caret, newCatalog(ctx, request), request.ReadOnly)

	type key struct {
		typ  analysis.CandidateType
		text string
	}
	seen := make(map[key]bool, len(candidates))
	candidates = slices.DeleteFunc(candidates, func(c analysis.Candidate) bool {
		k := key{c.Type, c.Text}
		defer func() { seen[k] = true }()
		return seen[k]
	})
	slices.SortFunc(candidates, func(a, b analysis.Candidate) int {
		return cmp.Or(cmp.Compare(a.Type, b.Type), cmp.Compare(a.Text, b.Text))
	})
	return candidates
}

// statementAt isolates the statement holding the byte offset, so that no other
// statement of the script changes its completion. A caret after a semicolon is
// in the next statement.
func statementAt(script string, offset int) (string, int) {
	for _, seg := range parser.Split(script) {
		if offset >= seg.ByteStart && offset <= seg.ByteEnd {
			if offset == seg.ByteEnd && offset > seg.ByteStart && script[offset-1] == ';' {
				continue
			}
			return seg.Text, offset - seg.ByteStart
		}
	}
	return "", 0
}
