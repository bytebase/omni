package analysis

import (
	"cmp"
	"slices"
	"strings"

	"github.com/bytebase/omni/databricks/deparse"
	"github.com/bytebase/omni/databricks/parser"
)

// QualifyReads completes the names statement, a query or a script, uses tables,
// views and routines by, and returns the full names of the tables and views.
// Databricks states the text of a view or routine as it was written, with names
// that resolve in the session that wrote it. resolve returns the full name of
// one, or none to leave it as written. Text the parser does not accept is
// returned unchanged, and reads nothing.
func QualifyReads(statement string, resolve func(parts []string, kind parser.NameKind) []string) (qualified string, reads []string) {
	return qualify("", statement, resolve)
}

// QualifyExpression is QualifyReads for the text of one expression.
func QualifyExpression(expression string, resolve func(parts []string, kind parser.NameKind) []string) string {
	qualified, _ := qualify("SELECT ", expression, resolve)
	return qualified
}

// qualify is QualifyReads for text that is a statement after prefix.
func qualify(prefix, text string, resolve func(parts []string, kind parser.NameKind) []string) (qualified string, reads []string) {
	res, err := parser.Parse(prefix + text)
	if err != nil || len(res.Statements) != 1 {
		return text, nil
	}
	names := slices.SortedFunc(slices.Values(res.Names), func(a, b parser.NameRef) int {
		return cmp.Compare(a.Loc.Start, b.Loc.Start)
	})
	var b strings.Builder
	kept := 0
	for _, ref := range names {
		if ref.Kind == parser.NamePath || !isName(ref.Parts) {
			continue
		}
		full := ref.Parts
		if len(full) < 3 {
			if full = resolve(ref.Parts, ref.Kind); full == nil {
				continue
			}
			if start, end := ref.Loc.Start-len(prefix), ref.Loc.End-len(prefix); start >= kept && end > start {
				b.WriteString(text[kept:start])
				b.WriteString(deparse.QualifiedName(full...))
				kept = end
			}
		}
		if ref.Kind == parser.NameTable {
			reads = append(reads, strings.ToLower(strings.Join(full, ".")))
		}
	}
	b.WriteString(text[kept:])
	slices.Sort(reads)
	return b.String(), slices.Compact(reads)
}

// IsQuery reports whether text is one query.
func IsQuery(text string) bool {
	res, err := parser.Parse(text)
	if err != nil || len(res.Statements) != 1 {
		return false
	}
	ps, ok := res.Statements[0].(*parser.ParsedStmt)
	return ok && ps.Kind == parser.StmtQuery
}

// isName reports whether parts name an object of a catalog, not files, as in
// delta.`/path`. Unity Catalog allows no slash in a name.
func isName(parts []string) bool {
	return len(parts) > 0 && !slices.ContainsFunc(parts, func(part string) bool { return strings.Contains(part, "/") })
}
