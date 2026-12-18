package review

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/mysql/ast"
	"github.com/bytebase/omni/review"
	"github.com/bytebase/omni/review/walk"
)

// queryTablesFail fails a view's query that reads a table the ledger shows doesn't
// exist (1146): MySQL opens every table a view's query reads before it
// resolves anything in it. ctes are the names, folded, of the WITH clauses
// around the query. One of them, or of the query's own, may be what a name
// reads, and is left alone, as are the tables of a CTE's own query, which
// MySQL doesn't open when nothing reads it.
func (b *builder) queryTablesFail(sel *ast.SelectStmt, ctes []string) bool {
	if sel == nil {
		return false
	}
	branches := make(map[*ast.SelectStmt]bool)
	addBranches(branches, sel)
	ctes = slices.Clone(ctes)
	for s := range branches {
		for _, c := range s.CTEs {
			ctes = append(ctes, strings.ToLower(c.Name))
		}
	}
	failed := false
	ast.Inspect(sel, func(n ast.Node) bool {
		if failed {
			return false
		}
		switch x := n.(type) {
		case *ast.SelectStmt:
			if !branches[x] {
				failed = b.queryTablesFail(x, ctes)
				return false
			}
		case *ast.ForUpdate:
			// A locking clause names the query's tables by alias.
			return false
		case *ast.CommonTableExpr:
			// MySQL opens a CTE's tables only where the query reads it.
			return false
		}
		tr, ok := n.(*ast.TableRef)
		if !ok {
			return true
		}
		if tr.Schema == "" && (slices.Contains(ctes, strings.ToLower(tr.Name)) || b.isDual(tr)) {
			return true
		}
		r, st := b.ref(tr)
		switch st {
		case refFailed:
			failed = true
			return false
		case refUnknown:
			return true
		}
		if tf, _ := b.l.Lookup(tempKey(r.db, r.name)); tf != walk.Absent {
			return true
		}
		k := relKey(r.db, r.name)
		if f, _ := b.l.Lookup(k); f == walk.Absent {
			b.fail(rangeOf(tr.Loc), []walk.Key{k}, review.ObjectNotFound, notFound("table", r.written, ""))
			failed = true
		}
		return !failed
	})
	return failed
}

// addBranches adds a query and the branches of its set operation to a set. They
// share the names their WITH clauses define: MySQL lets a later branch read a
// name that a parenthesized one before it defines.
func addBranches(set map[*ast.SelectStmt]bool, sel *ast.SelectStmt) {
	if sel == nil {
		return
	}
	set[sel] = true
	addBranches(set, sel.ParenSource)
	addBranches(set, sel.Left)
	addBranches(set, sel.Right)
}

// isDual reports whether a table reference is the keyword DUAL, which reads
// no table; a quoted `dual` names one.
func (b *builder) isDual(tr *ast.TableRef) bool {
	if tr == nil || tr.Schema != "" || !strings.EqualFold(tr.Name, "dual") {
		return false
	}
	start := tr.Loc.Start
	return start >= 0 && start < len(b.w.sql) && b.w.sql[start] != '`' && b.w.sql[start] != '"'
}
