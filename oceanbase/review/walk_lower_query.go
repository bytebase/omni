package review

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/review/walk"
)

// queryNeeds checks that each table a view's or CREATE TABLE ... AS's query
// reads exists (1146). ctes are the names, folded, of the WITH clauses around
// the query. One of them, or of the query's own, may be what a name reads, and
// is left alone, as is DUAL where no table has the name.
func (b *builder) queryNeeds(sel *ast.SelectStmt, ctes []string) {
	if sel == nil {
		return
	}
	ctes = slices.Clone(ctes)
	for _, c := range sel.CTEs {
		ctes = append(ctes, strings.ToLower(c.Name))
	}
	ast.Inspect(sel, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectStmt:
			if x != sel {
				b.queryNeeds(x, ctes)
				return false
			}
		case *ast.ForUpdate:
			// A locking clause names the query's tables by alias.
			return false
		case *ast.TableRef:
			if x.Schema == "" && (b.w.lost || b.w.noDatabase || slices.Contains(ctes, strings.ToLower(x.Name)) || strings.EqualFold(x.Name, "dual")) {
				return true
			}
			r, st := b.ref(x)
			if st != refOK {
				return true
			}
			if f, temp, _ := b.resolve(r); !temp && f == walk.Absent {
				b.need(relKey(r.db, r.name), walk.Present, nil, r.rng, notFound("", r.written, ""), "")
			}
		}
		return true
	})
}
