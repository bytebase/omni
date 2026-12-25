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
	for {
		for _, cte := range sel.CTEs {
			if cte != nil && cte.Name != "" {
				ctes[toLower(cte.Name)] = cte
			}
		}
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
	for _, item := range sel.OrderBy {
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
			if c.subqueriesRead(db, sel, ref, ctes) {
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

// subqueriesRead reports whether a subquery of sel, or a view or common table
// expression one reads, reads the relation from names.
func (c *Catalog) subqueriesRead(db *Database, sel *nodes.SelectStmt, from *nodes.TableRef, ctes map[string]*nodes.CommonTableExpr) bool {
	want := c.relationRefKey(db, from)
	seenCTE := map[*nodes.CommonTableExpr]bool{}
	seenView := map[*View]bool{}
	found := false
	var inspect func(n nodes.Node)
	var readView func(v *View, depth int)
	visit := func(ref *nodes.TableRef) {
		if ref.Schema == "" {
			if cte := ctes[toLower(ref.Name)]; cte != nil {
				if !seenCTE[cte] {
					seenCTE[cte] = true
					inspect(cte.Select)
				}
				return
			}
		}
		if c.relationRefKey(db, ref) == want {
			found = true
			return
		}
		if v := c.viewOfRef(db, ref); v != nil {
			readView(v, 0)
		}
	}
	readView = func(v *View, depth int) {
		if found || seenView[v] || depth > 16 {
			return
		}
		seenView[v] = true
		list, err := mysqlparser.Parse(v.Definition)
		if err != nil || list == nil || len(list.Items) != 1 {
			return
		}
		body, ok := list.Items[0].(*nodes.SelectStmt)
		if !ok {
			return
		}
		for _, ref := range selectTableRefs(body) {
			if c.relationRefKey(v.Database, ref) == want {
				found = true
				return
			}
			if under := c.viewOfRef(v.Database, ref); under != nil {
				readView(under, depth+1)
			}
		}
	}
	inspect = func(n nodes.Node) {
		nodes.Inspect(n, func(n nodes.Node) bool {
			if found {
				return false
			}
			switch n := n.(type) {
			case *nodes.CommonTableExpr:
				// A common table expression is read where a reference names it.
				return false
			case *nodes.TableRef:
				if n != from {
					visit(n)
				}
				return false
			}
			return true
		})
	}
	for _, target := range sel.TargetList {
		inspect(target)
	}
	inspect(sel.Where)
	for _, item := range sel.OrderBy {
		if item != nil {
			inspect(item.Expr)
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
