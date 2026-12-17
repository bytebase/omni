package review

import (
	"strings"

	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/review/walk"
)

// queryNeeds checks that each table a view's or CREATE TABLE ... AS's query
// reads exists (1146). A name some WITH clause of the query defines may be
// that CTE, and is left alone, as is DUAL where no table has the name.
func (b *builder) queryNeeds(sel *ast.SelectStmt) {
	if sel == nil {
		return
	}
	ctes := make(map[string]bool)
	ast.Inspect(sel, func(n ast.Node) bool {
		if c, ok := n.(*ast.CommonTableExpr); ok {
			ctes[strings.ToLower(c.Name)] = true
		}
		return true
	})
	ast.Inspect(sel, func(n ast.Node) bool {
		if _, ok := n.(*ast.ForUpdate); ok {
			// A locking clause names the query's tables by alias.
			return false
		}
		tr, ok := n.(*ast.TableRef)
		if !ok {
			return true
		}
		if tr.Schema == "" && (b.w.lost || b.w.noDatabase || ctes[strings.ToLower(tr.Name)] || strings.EqualFold(tr.Name, "dual")) {
			return true
		}
		r, st := b.ref(tr)
		if st != refOK {
			return true
		}
		if f, temp, _ := b.resolve(r); !temp && f == walk.Absent {
			b.need(relKey(r.db, r.name), walk.Present, nil, r.rng, notFound("", r.written, ""), "")
		}
		return true
	})
}
