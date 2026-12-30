package analysis

import (
	"cmp"
	"slices"
	"strings"

	"github.com/bytebase/omni/databricks/deparse"
	"github.com/bytebase/omni/databricks/parser"
)

// QualifyReads completes the names query reads tables and views by, and returns
// the full names it reads. Databricks states a view's query as it was written,
// with names that resolve in the session that wrote it. resolve returns the full
// name of one, or none to leave it as written. A query the parser does not
// accept is returned unchanged, and reads nothing.
func QualifyReads(query string, resolve func(parts []string) []string) (qualified string, reads []string) {
	res, err := parser.Parse(query)
	if err != nil || res == nil || len(res.Statements) != 1 {
		return query, nil
	}
	ps, ok := res.Statements[0].(*parser.ParsedStmt)
	if !ok || ps.Kind != parser.StmtQuery {
		return query, nil
	}
	refs := slices.SortedFunc(slices.Values(ps.TableRefs), func(a, b parser.TableRef) int {
		return cmp.Compare(a.Loc.Start, b.Loc.Start)
	})
	var b strings.Builder
	kept := 0
	for _, ref := range refs {
		if !isName(ref.Parts) {
			continue
		}
		full := ref.Parts
		if len(full) < 3 {
			if full = resolve(ref.Parts); full == nil {
				continue
			}
			if ref.Loc.Start >= kept && ref.Loc.End > ref.Loc.Start {
				b.WriteString(query[kept:ref.Loc.Start])
				b.WriteString(deparse.QualifiedName(full...))
				kept = ref.Loc.End
			}
		}
		reads = append(reads, strings.ToLower(strings.Join(full, ".")))
	}
	b.WriteString(query[kept:])
	slices.Sort(reads)
	return b.String(), slices.Compact(reads)
}

// isName reports whether parts name an object of a catalog, not files, as in
// delta.`/path`. Unity Catalog allows no slash in a name.
func isName(parts []string) bool {
	return len(parts) > 0 && !slices.ContainsFunc(parts, func(part string) bool { return strings.Contains(part, "/") })
}
