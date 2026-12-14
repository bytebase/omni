package catalog

import (
	"fmt"

	nodes "github.com/bytebase/omni/redshift/ast"
)

// DefineView creates a view.
//
// pg: src/backend/commands/view.c — DefineView
func (c *Catalog) DefineView(stmt *nodes.ViewStmt) error {
	sel, ok := stmt.Query.(*nodes.SelectStmt)
	if !ok {
		return errInvalidParameterValue("CREATE VIEW requires a SELECT query")
	}
	if sel.IntoClause != nil {
		return &Error{
			Code:    CodeFeatureNotSupported,
			Message: "views must not contain SELECT INTO",
		}
	}

	schema, err := c.resolveTargetSchema(stmt.View.Schemaname)
	if err != nil {
		return err
	}
	viewName := stmt.View.Relname
	query, err := c.analyzeSelectStmt(sel)
	if err != nil {
		return err
	}

	// Apply explicit column names if provided.
	columnNames := stringListItems(stmt.Aliases)
	targets := nonJunkTargetEntries(query.TargetList)
	if len(columnNames) > len(targets) {
		return &Error{
			Code:    CodeDatatypeMismatch,
			Message: fmt.Sprintf("CREATE VIEW specifies %d column names, but query produces %d columns", len(columnNames), len(targets)),
		}
	}
	for i, name := range columnNames {
		targets[i].ResName = name
	}

	// A UNION ALL column whose inputs' collations conflict has none, which
	// a view column of a collatable type cannot take.
	// pg: src/backend/commands/view.c — DefineVirtualRelation
	for _, te := range targets {
		if c.lacksCollation(&queryLevels{query: query}, te.Expr) {
			return &Error{
				Code:    CodeIndeterminateCollation,
				Message: fmt.Sprintf("could not determine which collation to use for view column %q", te.ResName),
			}
		}
	}

	if c.relationNameTaken(schema, viewName) {
		return errDuplicateTable(viewName)
	}
	return c.addRelation(schema, viewName, RelationKindView, queryColumns(query), query)
}

// lacksCollation reports whether expr is of a collatable type with no
// collation: an output column of a UNION ALL whose inputs' collations
// conflict, a plain reference to one through a subquery, CTE, or join, or a
// scalar subquery returning one. A column reference with no collation gives
// an expression over it its type's default collation, but a scalar subquery
// passes its missing collation on, as in PostgreSQL, so an expression over
// it lacks one too unless a COLLATE settles it. levels holds the query expr
// belongs to, and through it the queries enclosing it.
//
// pg: src/backend/parser/parse_collate.c — assign_collations_walker (Var, SubLink)
func (c *Catalog) lacksCollation(levels *queryLevels, expr AnalyzedExpr) bool {
	return c.lacksCollationIn(levels, expr, collationMemo{})
}

// queryLevels is a query and, through outer, the queries enclosing it. A
// level shares the levels above it with every level built on them, so
// following a column down through nested subqueries adds one node per
// subquery; copying a slice of all the levels instead made a column of a
// deeply nested view cost time quadratic in the nesting.
type queryLevels struct {
	query *Query
	outer *queryLevels
}

// up returns the level n above l, or nil when there are not that many.
func (l *queryLevels) up(n int) *queryLevels {
	for ; l != nil && n > 0; n-- {
		l = l.outer
	}
	return l
}

// lacksCollationIn is lacksCollation, keeping in memo the answers of
// explicitCollation for expr and the expressions under it.
func (c *Catalog) lacksCollationIn(levels *queryLevels, expr AnalyzedExpr, memo collationMemo) bool {
	switch v := expr.(type) {
	case *SetOpColumnExpr:
		return v.Collation == 0 && c.typeCollation(v.TypeOID) != 0
	case *VarExpr:
		// An outer reference reads a column of an enclosing query.
		if v.LevelsUp < 0 || v.AttNum <= 0 {
			return false
		}
		owner := levels.up(v.LevelsUp)
		if owner == nil {
			return false
		}
		q := owner.query
		if q == nil || v.RangeIdx < 0 || v.RangeIdx >= len(q.RangeTable) {
			return false
		}
		rte := q.RangeTable[v.RangeIdx]
		var sub *Query
		switch rte.Kind {
		case RTESubquery:
			sub = rte.Subquery
		case RTECTE:
			// The CTE may belong to an enclosing query; find it by name,
			// innermost first, as the analyzer resolved it.
			for l := owner; l != nil && sub == nil; l = l.outer {
				for _, cte := range l.query.CTEList {
					if cte.Name == rte.CTEName {
						sub = cte.Query
					}
				}
			}
		case RTEJoin:
			if int(v.AttNum) <= len(rte.JoinAliasVars) {
				return c.lacksCollationIn(owner, rte.JoinAliasVars[v.AttNum-1], memo)
			}
			return false
		}
		if sub == nil {
			return false
		}
		te := nonJunkTargetEntry(sub.TargetList, int(v.AttNum))
		if te == nil {
			return false
		}
		return c.lacksCollationIn(&queryLevels{query: sub, outer: owner}, te.Expr, memo)
	case *SubLinkExpr:
		if v.SubLinkType != SubLinkExprType || v.SubQuery == nil {
			return false
		}
		te := nonJunkTargetEntry(v.SubQuery.TargetList, 1)
		return te != nil && c.lacksCollationIn(&queryLevels{query: v.SubQuery, outer: levels}, te.Expr, memo)
	case *ConstExpr, *ParamExpr, *CollateExprQ:
		return false
	}
	if c.typeCollation(expr.exprType()) == 0 {
		return false
	}
	if _, ok := memo.explicit(expr); ok {
		return false
	}
	for _, child := range AnalyzedExprChildren(expr) {
		if _, ok := child.(*SubLinkExpr); !ok && !isComputedExpr(child) {
			continue
		}
		if c.lacksCollationIn(levels, child, memo) {
			return true
		}
	}
	return false
}

// isComputedExpr reports whether e is computed from other expressions, as
// opposed to a column reference, constant, or parameter.
func isComputedExpr(e AnalyzedExpr) bool {
	switch e.(type) {
	case *VarExpr, *ConstExpr, *ParamExpr, *SetOpColumnExpr:
		return false
	}
	return true
}
