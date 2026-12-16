package catalog

// AnalyzedExprChildren returns the expressions nested directly in expr, in
// field order, leaving out nil ones. It does not enter a query: the
// expressions of SubLinkExpr.SubQuery belong to that *Query, so a caller that
// follows subqueries reads them from it with its own range table.
//
// Every AnalyzedExpr node is handled here.
// TestAnalyzedExprChildrenCoversEveryField fails when a node, or an
// expression field of one, is added without it.
//
// pg: src/backend/nodes/nodeFuncs.c — expression_tree_walker
func AnalyzedExprChildren(expr AnalyzedExpr) []AnalyzedExpr {
	var out []AnalyzedExpr
	add := func(exprs ...AnalyzedExpr) {
		for _, e := range exprs {
			if e != nil {
				out = append(out, e)
			}
		}
	}
	switch v := expr.(type) {
	case *FuncCallExpr:
		add(v.Args...)
	case *AggExpr:
		add(v.Args...)
		for _, sb := range v.AggOrder {
			if sb != nil {
				add(sb.Expr)
			}
		}
		add(v.AggFilter)
	case *WindowFuncExpr:
		add(v.Args...)
		add(v.AggFilter)
	case *OpExpr:
		add(v.Left, v.Right)
	case *DistinctExprQ:
		add(v.Left, v.Right)
	case *ScalarArrayOpExpr:
		add(v.Left, v.Right)
	case *NullIfExprQ:
		add(v.Args...)
	case *RelabelExpr:
		add(v.Arg)
	case *CoerceViaIOExpr:
		add(v.Arg)
	case *CaseExprQ:
		add(v.Arg)
		for _, w := range v.When {
			if w != nil {
				add(w.Condition, w.Result)
			}
		}
		add(v.Default)
	case *CoalesceExprQ:
		add(v.Args...)
	case *BoolExprQ:
		add(v.Args...)
	case *NullTestExpr:
		add(v.Arg)
	case *BooleanTestExpr:
		add(v.Arg)
	case *SubLinkExpr:
		add(v.TestExpr)
	case *MinMaxExprQ:
		add(v.Args...)
	case *ArrayExprQ:
		add(v.Elements...)
	case *RowExprQ:
		add(v.Args...)
	case *CollateExprQ:
		add(v.Arg)
	case *FieldSelectExprQ:
		add(v.Arg)
	case *SubscriptingRefExpr:
		add(v.ContainerExpr)
		for _, s := range v.Subscripts {
			add(s.Lower, s.Upper)
		}
	case *NamedArgExprQ:
		add(v.Arg)
	case *RowCompareExprQ:
		add(v.LArgs...)
		add(v.RArgs...)
	case *GroupingFuncExpr:
		add(v.Args...)
	case *XmlExprQ:
		add(v.NamedArgs...)
		add(v.Args...)
	case *JsonConstructorExprQ:
		add(v.Args...)
		for _, sb := range v.AggOrder {
			if sb != nil {
				add(sb.Expr)
			}
		}
		add(v.AggFilter)
	case *JsonExprQ:
		add(v.Expr, v.Path)
		add(v.Passing...)
		for _, b := range []*JsonBehaviorQ{v.OnEmpty, v.OnError} {
			if b != nil {
				add(b.Expr)
			}
		}
	case *JsonIsPredicateExpr:
		add(v.Expr)
	case *JsonValueExprQ:
		add(v.Expr)
	case *VarExpr, *ConstExpr, *SQLValueFuncExpr, *CoerceToDomainValueExpr,
		*ParamExpr, *SetOpColumnExpr, *SetToDefaultExpr, *CurrentOfExprQ, *MergeActionExprQ:
		// Leaves.
	}
	return out
}

// WalkAnalyzedExpr calls fn for expr and, when fn returns true, walks each
// expression nested in it the same way, depth first in field order. It does
// not enter subqueries; see AnalyzedExprChildren.
func WalkAnalyzedExpr(expr AnalyzedExpr, fn func(AnalyzedExpr) bool) {
	if expr == nil || !fn(expr) {
		return
	}
	for _, child := range AnalyzedExprChildren(expr) {
		WalkAnalyzedExpr(child, fn)
	}
}

// walkQueryParts calls rte, when not nil, for each range table entry of q,
// expr for each of the query's own expressions, and sub for each query
// directly under it. It enters no subquery of an expression.
//
// pg: src/backend/nodes/nodeFuncs.c — query_tree_walker, range_table_walker
func walkQueryParts(q *Query, rte func(*RangeTableEntry), expr func(AnalyzedExpr), sub func(*Query)) {
	if q == nil {
		return
	}
	// The columns of a join are read from its inputs, so their expressions
	// are not walked here.
	for _, r := range q.RangeTable {
		if rte != nil {
			rte(r)
		}
		sub(r.Subquery)
		for _, e := range r.FuncExprs {
			expr(e)
		}
		for _, row := range r.ValuesLists {
			for _, e := range row {
				expr(e)
			}
		}
		if tf := r.TableFunc; tf != nil {
			expr(tf.DocExpr)
			expr(tf.RowExpr)
			for _, ns := range tf.Namespaces {
				expr(ns.Expr)
			}
			for _, col := range tf.Columns {
				expr(col.ColExpr)
				expr(col.DefaultExpr)
			}
		}
		if ts := r.Tablesample; ts != nil {
			for _, e := range ts.Args {
				expr(e)
			}
			expr(ts.Repeatable)
		}
	}
	sub(q.LArg)
	sub(q.RArg)
	for _, cte := range q.CTEList {
		sub(cte.Query)
		if cte.Cycle != nil {
			expr(cte.Cycle.MarkValue)
			expr(cte.Cycle.MarkDefault)
		}
	}
	// Junk entries carry the ORDER BY, GROUP BY, DISTINCT ON and window
	// expressions that are not in the output.
	for _, te := range q.TargetList {
		expr(te.Expr)
	}
	if q.JoinTree != nil {
		for _, jn := range q.JoinTree.FromList {
			walkJoinConditions(jn, expr)
		}
		expr(q.JoinTree.Quals)
	}
	expr(q.HavingQual)
	for _, wc := range q.WindowClause {
		expr(wc.StartOffset)
		expr(wc.EndOffset)
	}
	expr(q.LimitCount)
	expr(q.LimitOffset)
	if q.DML != nil {
		q.DML.parts(expr, sub)
	}
}

func walkJoinConditions(jn JoinNode, expr func(AnalyzedExpr)) {
	if j, ok := jn.(*JoinExprNode); ok {
		walkJoinConditions(j.Left, expr)
		walkJoinConditions(j.Right, expr)
		expr(j.Quals)
	}
}
