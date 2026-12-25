package catalog

import (
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
	mysqlparser "github.com/bytebase/omni/mysql/parser"
)

// viewUpdatable is a view's IS_UPDATABLE as MySQL decides it when it stores
// the view (is_updatable_view, sql/sql_view.cc in mysql:8.0.46). db is the
// view's database, which an unqualified name reads; sel is its body.
//
//   - The query must be able to merge into an outer one
//     (Query_expression::is_mergeable): no set operation, GROUP BY,
//     aggregate, HAVING, DISTINCT, LIMIT or window function, and a FROM
//     clause with a relation in it. ALGORITHM = TEMPTABLE rules a merge out.
//   - FROM must hold a relation rows can be written through: a base table, a
//     derived table, a table function or an updatable view; a view that is
//     not updatable and an INFORMATION_SCHEMA table are not. No relation may
//     be the inner side of an outer join.
//   - One column of the select list must be a column, written as it is or
//     under COLLATE (field_for_view_update); a column of a derived table or
//     a view counts whatever it is computed from.
//   - A base table that is the only relation in FROM must not be read again
//     by a subquery, or by a view or common table expression a subquery
//     reads.
func (c *Catalog) viewUpdatable(db *Database, sel *nodes.SelectStmt, algorithm string) bool {
	if sel == nil || strings.EqualFold(algorithm, "TEMPTABLE") {
		return false
	}
	ctes := map[string]*nodes.CommonTableExpr{}
	// A parenthesized query's trailing ORDER BY is the query's too: mysql:8.0.46
	// stores (SELECT a FROM t) ORDER BY (SELECT MAX(a) FROM t) as not updatable.
	var orderBy []*nodes.OrderByItem
	for {
		for _, cte := range sel.CTEs {
			if cte != nil && cte.Name != "" {
				ctes[toLower(cte.Name)] = cte
			}
		}
		orderBy = append(orderBy, sel.OrderBy...)
		if sel.ParenSource == nil {
			break
		}
		if sel.Limit != nil {
			return false
		}
		sel = sel.ParenSource
	}
	if sel.SetOp != nodes.SetOpNone || sel.ValuesSource != nil {
		return false
	}
	if sel.DistinctKind != nodes.DistinctNone && sel.DistinctKind != nodes.DistinctAll {
		return false
	}
	if len(sel.GroupBy) > 0 || sel.Having != nil || sel.Limit != nil {
		return false
	}
	from := sel.From
	hasColumn := false
	if sel.TableSource != nil {
		// TABLE t is SELECT * FROM t.
		from = []nodes.TableExpr{sel.TableSource.Table}
		hasColumn = true
	}
	for _, target := range sel.TargetList {
		if groupsOrWindows(target) {
			return false
		}
		if rt, ok := target.(*nodes.ResTarget); ok {
			target = rt.Val
		}
		if isViewUpdateColumn(target) {
			hasColumn = true
		}
	}
	for _, item := range orderBy {
		if item != nil && groupsOrWindows(item.Expr) {
			return false
		}
	}
	if len(from) == 0 || !hasColumn {
		return false
	}
	var leaves []nodes.TableExpr
	outerJoined := false
	var walk func(nodes.TableExpr)
	walk = func(te nodes.TableExpr) {
		switch te := te.(type) {
		case *nodes.JoinClause:
			switch te.Type {
			case nodes.JoinLeft, nodes.JoinRight, nodes.JoinNaturalLeft, nodes.JoinNaturalRight:
				outerJoined = true
			}
			walk(te.Left)
			walk(te.Right)
		case nil:
		default:
			leaves = append(leaves, te)
		}
	}
	for _, te := range from {
		walk(te)
	}
	if outerJoined {
		return false
	}
	writable := false
	for _, leaf := range leaves {
		if c.writableViewSource(db, leaf, ctes) {
			writable = true
			break
		}
	}
	if !writable {
		return false
	}
	if len(leaves) == 1 && sel.TableSource == nil {
		if ref, ok := leaves[0].(*nodes.TableRef); ok && c.isBaseTableRef(db, ref, ctes) {
			if c.subqueriesRead(db, sel, orderBy, ref, ctes) {
				return false
			}
		}
	}
	return true
}

// groupsOrWindows reports an aggregate or a window function of the query
// block an expression is in, not of a subquery in it.
func groupsOrWindows(e nodes.Node) bool {
	found := false
	nodes.Inspect(e, func(n nodes.Node) bool {
		if found {
			return false
		}
		switch n := n.(type) {
		case *nodes.SelectStmt:
			return false
		case *nodes.FuncCallExpr:
			// A spaced gated keyword is a generic call and a qualified name a
			// stored function, so neither is the aggregate (see
			// analyzeFuncCall). ANY_VALUE is a function, not an aggregate.
			if n.Over != nil || (n.Schema == "" && !n.SpacedParen && isAggregateFunc(n.Name) && !strings.EqualFold(n.Name, "any_value")) {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

// isViewUpdateColumn reports a select-list expression that is a column, as
// it is or under COLLATE.
func isViewUpdateColumn(e nodes.Node) bool {
	for {
		switch x := e.(type) {
		case *nodes.ParenExpr:
			e = x.Expr
		case *nodes.CollateExpr:
			e = x.Expr
		case *nodes.ColumnRef, *nodes.StarExpr:
			return true
		default:
			return false
		}
	}
}

// writableViewSource reports a relation of a view's FROM clause that rows
// can be written through.
func (c *Catalog) writableViewSource(db *Database, te nodes.TableExpr, ctes map[string]*nodes.CommonTableExpr) bool {
	ref, ok := te.(*nodes.TableRef)
	if !ok {
		// A derived table or a table function.
		return true
	}
	if ref.Schema == "" && ctes[toLower(ref.Name)] != nil {
		return true
	}
	dbName := ref.Schema
	if dbName == "" && db != nil {
		dbName = db.Name
	}
	if strings.EqualFold(dbName, "information_schema") {
		return false
	}
	if refDB := c.GetDatabase(dbName); refDB != nil {
		if v := refDB.Views[refDB.relationKey(ref.Name)]; v != nil {
			return v.IsUpdatable
		}
	}
	return true
}

// isBaseTableRef reports a reference that names a base table: not a common
// table expression and not a view.
func (c *Catalog) isBaseTableRef(db *Database, ref *nodes.TableRef, ctes map[string]*nodes.CommonTableExpr) bool {
	if ref.Schema == "" && ctes[toLower(ref.Name)] != nil {
		return false
	}
	dbName := ref.Schema
	if dbName == "" && db != nil {
		dbName = db.Name
	}
	refDB := c.GetDatabase(dbName)
	return refDB == nil || refDB.Views[refDB.relationKey(ref.Name)] == nil
}

// subqueriesRead reports whether a subquery of sel's select list, WHERE
// clause or ORDER BY (orderBy), or a view or common table expression one
// reads, reads the relation from names. A common table expression is read
// where a reference names it, by the declarations in scope there.
func (c *Catalog) subqueriesRead(db *Database, sel *nodes.SelectStmt, orderBy []*nodes.OrderByItem, from *nodes.TableRef, ctes map[string]*nodes.CommonTableExpr) bool {
	want := c.relationRefKey(db, from)
	seenCTE := map[*nodes.CommonTableExpr]bool{}
	seenView := map[*View]bool{}
	found := false
	readView := func(v *View) {
		// Every view is read once, so a chain of any length ends.
		queue := []*View{v}
		for len(queue) > 0 && !found {
			v := queue[0]
			queue = queue[1:]
			if seenView[v] {
				continue
			}
			seenView[v] = true
			list, err := mysqlparser.Parse(v.Definition)
			if err != nil || list == nil || len(list.Items) != 1 {
				continue
			}
			body, ok := list.Items[0].(*nodes.SelectStmt)
			if !ok {
				continue
			}
			for _, ref := range selectTableRefs(body) {
				if c.relationRefKey(v.Database, ref) == want {
					found = true
					return
				}
				if under := c.viewOfRef(v.Database, ref); under != nil {
					queue = append(queue, under)
				}
			}
		}
	}
	// inspect walks root with the common table expressions scope declares,
	// which hold root's own when declared is set.
	var inspect func(root nodes.Node, scope map[string]*nodes.CommonTableExpr, declared bool)
	inspect = func(root nodes.Node, scope map[string]*nodes.CommonTableExpr, declared bool) {
		nodes.Inspect(root, func(n nodes.Node) bool {
			if found {
				return false
			}
			switch n := n.(type) {
			case *nodes.SelectStmt:
				if len(n.CTEs) == 0 || (n == root && declared) {
					return true
				}
				inner := make(map[string]*nodes.CommonTableExpr, len(scope)+len(n.CTEs))
				for k, cte := range scope {
					inner[k] = cte
				}
				for _, cte := range n.CTEs {
					if cte != nil && cte.Name != "" {
						inner[toLower(cte.Name)] = cte
					}
				}
				inspect(n, inner, true)
				return false
			case *nodes.CommonTableExpr:
				return false
			case *nodes.TableRef:
				if n == from {
					return false
				}
				if n.Schema == "" {
					if cte := scope[toLower(n.Name)]; cte != nil {
						if !seenCTE[cte] {
							seenCTE[cte] = true
							inspect(cte.Select, scope, false)
						}
						return false
					}
				}
				if c.relationRefKey(db, n) == want {
					found = true
				} else if v := c.viewOfRef(db, n); v != nil {
					readView(v)
				}
				return false
			}
			return true
		})
	}
	for _, target := range sel.TargetList {
		inspect(target, ctes, false)
	}
	inspect(sel.Where, ctes, false)
	for _, item := range orderBy {
		if item != nil {
			inspect(item.Expr, ctes, false)
		}
	}
	return found
}

// relationRefKey is the key a table reference names its relation by: its
// database's and its own, compared as the server compares such names.
func (c *Catalog) relationRefKey(db *Database, ref *nodes.TableRef) string {
	dbName := ref.Schema
	if dbName == "" && db != nil {
		dbName = db.Name
	}
	return c.databaseKey(dbName) + "." + c.relationKey(ref.Name)
}

// viewOfRef returns the view a table reference names, or nil.
func (c *Catalog) viewOfRef(db *Database, ref *nodes.TableRef) *View {
	dbName := ref.Schema
	if dbName == "" && db != nil {
		dbName = db.Name
	}
	if refDB := c.GetDatabase(dbName); refDB != nil {
		return refDB.Views[refDB.relationKey(ref.Name)]
	}
	return nil
}
