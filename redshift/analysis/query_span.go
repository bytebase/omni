package analysis

import (
	"fmt"
	"sort"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift"
	"github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/catalog"
)

// ColumnResource identifies a source or predicate column. Database is empty
// when the analysis has no database context.
type ColumnResource = analysis.ColumnResource

// QuerySpanResult describes one output column.
type QuerySpanResult struct {
	Name          string
	SourceColumns []ColumnResource
	IsPlainField  bool
}

// QuerySpan contains Redshift SELECT lineage.
type QuerySpan struct {
	Results          []QuerySpanResult
	SourceColumns    []ColumnResource
	PredicateColumns []ColumnResource
}

// parseRedshiftSpan is redshift.Parse behind a variable so a test can prove a
// statement is parsed once per analysis.
var parseRedshiftSpan = redshift.Parse

// GetQuerySpan parses and analyzes a single Redshift SELECT statement.
func GetQuerySpan(c *catalog.Catalog, sql string) (*QuerySpan, error) {
	if c == nil {
		return nil, fmt.Errorf("catalog is nil")
	}
	stmts, err := parseRedshiftSpan(sql)
	if err != nil {
		return nil, err
	}
	if len(stmts) != 1 || stmts[0].Empty() {
		return nil, fmt.Errorf("expected exactly one SELECT statement")
	}
	stmt, ok := stmts[0].AST.(*ast.SelectStmt)
	if !ok {
		return nil, fmt.Errorf("expected SELECT statement, got %T", stmts[0].AST)
	}
	return getQuerySpanFromSelect(c, sql, stmt)
}

// getQuerySpanFromSelect analyzes an already-parsed SELECT. Callers that parsed
// a statement to classify it pass the same AST here, so it is parsed once.
func getQuerySpanFromSelect(c *catalog.Catalog, sql string, stmt *ast.SelectStmt) (*QuerySpan, error) {
	if c == nil {
		return nil, fmt.Errorf("catalog is nil")
	}
	if stmt == nil {
		return nil, fmt.Errorf("expected SELECT statement")
	}
	if stmt.IntoClause != nil {
		return nil, fmt.Errorf("SELECT INTO creates a table and is not a read-only query span")
	}
	q, err := c.AnalyzeSelectStmt(stmt)
	if err != nil {
		return nil, err
	}
	return buildQuerySpan(c, q, stmt), nil
}

func buildQuerySpan(c *catalog.Catalog, q *catalog.Query, stmt *ast.SelectStmt) *QuerySpan {
	span := &QuerySpan{
		Results:          collectResults(c, nil, q),
		SourceColumns:    collectAllSourceColumns(c, q),
		PredicateColumns: collectPredicateColumns(c, q),
	}
	for i := range span.Results {
		span.Results[i].IsPlainField = isPlainOutput([]plainScope{{query: q, sel: stmt}}, i+1, make(map[any]bool))
	}
	return span
}

// collectResults returns the output columns of q, nested in the queries of
// parents: the set operations whose branch it is, whose CTEs it may read.
func collectResults(c *catalog.Catalog, parents []*catalog.Query, q *catalog.Query) []QuerySpanResult {
	if q == nil {
		return nil
	}
	if q.SetOp != catalog.SetOpNone {
		return collectSetOpResults(c, parents, q)
	}
	stack := pushQuery(parents, q)
	var results []QuerySpanResult
	for _, te := range q.TargetList {
		if te == nil || te.ResJunk {
			continue
		}
		results = append(results, QuerySpanResult{
			Name:          te.ResName,
			SourceColumns: collectExprColumns(c, stack, te.Expr),
		})
	}
	return results
}

func collectSetOpResults(c *catalog.Catalog, parents []*catalog.Query, q *catalog.Query) []QuerySpanResult {
	branchParents := pushQuery(parents, q)
	left := collectResults(c, branchParents, q.LArg)
	right := collectResults(c, branchParents, q.RArg)
	resultCount := len(left)
	if len(q.TargetList) > resultCount {
		resultCount = len(q.TargetList)
	}
	results := make([]QuerySpanResult, 0, resultCount)
	for i := 0; i < resultCount; i++ {
		result := QuerySpanResult{}
		if i < len(q.TargetList) && q.TargetList[i] != nil {
			result.Name = q.TargetList[i].ResName
		} else if i < len(left) {
			result.Name = left[i].Name
		}
		if i < len(left) {
			result.SourceColumns = appendUniqueColumns(result.SourceColumns, left[i].SourceColumns...)
		}
		if i < len(right) {
			result.SourceColumns = appendUniqueColumns(result.SourceColumns, right[i].SourceColumns...)
		}
		results = append(results, result)
	}
	return results
}

// plainScope is an analyzed query and the parse tree it was analyzed from.
type plainScope struct {
	query *catalog.Query
	sel   *ast.SelectStmt
}

type plainOutputKey struct {
	query *catalog.Query
	resNo int
}

type plainVarKey struct {
	query *catalog.Query
	v     *catalog.VarExpr
}

// isPlainOutput reports whether output column resNo of the innermost scope
// returns one table column's values as stored, following column references
// through subqueries, CTEs, joins and every branch of a set operation.
func isPlainOutput(scopes []plainScope, resNo int, inProgress map[any]bool) bool {
	s := scopes[len(scopes)-1]
	if s.query == nil || s.sel == nil {
		return false
	}
	key := plainOutputKey{query: s.query, resNo: resNo}
	// Only a recursive CTE reaches its own output again, through plain column
	// references, so the other branches decide.
	if inProgress[key] {
		return true
	}
	inProgress[key] = true
	defer delete(inProgress, key)

	if s.query.SetOp != catalog.SetOpNone {
		return isPlainOutput(appendScope(scopes, s.query.LArg, s.sel.Larg), resNo, inProgress) &&
			isPlainOutput(appendScope(scopes, s.query.RArg, s.sel.Rarg), resNo, inProgress)
	}
	te := outputEntry(s.query, resNo)
	if te == nil {
		return false
	}
	n := 0
	for _, te := range s.query.TargetList {
		if te != nil && !te.ResJunk {
			n++
		}
	}
	if !plainTargetMask(s.sel, n)[resNo-1] {
		return false
	}
	return isPlainVar(scopes, te.Expr, inProgress)
}

func isPlainVar(scopes []plainScope, expr catalog.AnalyzedExpr, inProgress map[any]bool) bool {
	v, ok := expr.(*catalog.VarExpr)
	// A whole-row reference (AttNum 0) returns a composite of every column.
	if !ok || v.AttNum < 1 {
		return false
	}
	level := len(scopes) - 1 - v.LevelsUp
	if level < 0 {
		return false
	}
	scopes = scopes[:level+1]
	s := scopes[level]
	if v.RangeIdx < 0 || v.RangeIdx >= len(s.query.RangeTable) || s.query.RangeTable[v.RangeIdx] == nil {
		return false
	}
	key := plainVarKey{query: s.query, v: v}
	if inProgress[key] {
		return false
	}
	inProgress[key] = true
	defer delete(inProgress, key)

	rte := s.query.RangeTable[v.RangeIdx]
	switch rte.Kind {
	case catalog.RTERelation:
		return true
	case catalog.RTESubquery:
		// The analysis adds one subquery entry per FROM subquery, in order.
		n := 0
		for _, r := range s.query.RangeTable[:v.RangeIdx] {
			if r != nil && r.Kind == catalog.RTESubquery {
				n++
			}
		}
		var subSel *ast.SelectStmt
		if s.sel.FromClause != nil {
			if subs := fromSubselects(s.sel.FromClause.Items, nil); n < len(subs) {
				subSel = subs[n]
			}
		}
		return isPlainOutput(appendScope(scopes, rte.Subquery, subSel), int(v.AttNum), inProgress)
	case catalog.RTECTE:
		for i := level; i >= 0; i-- {
			for _, cte := range scopes[i].query.CTEList {
				if cte != nil && cte.Name == rte.CTEName {
					return isPlainOutput(appendScope(scopes[:i+1], cte.Query, parseCTE(scopes[i].sel, cte.Name)), int(v.AttNum), inProgress)
				}
			}
		}
	case catalog.RTEJoin:
		if int(v.AttNum) <= len(rte.JoinAliasVars) {
			return isPlainVar(scopes, rte.JoinAliasVars[v.AttNum-1], inProgress)
		}
	default:
		return false
	}
	return false
}

func appendScope(scopes []plainScope, q *catalog.Query, sel *ast.SelectStmt) []plainScope {
	next := make([]plainScope, 0, len(scopes)+1)
	next = append(next, scopes...)
	return append(next, plainScope{query: q, sel: sel})
}

// fromSubselects appends to subs the query of each subquery among the FROM
// items, depth first, left to right.
func fromSubselects(items []ast.Node, subs []*ast.SelectStmt) []*ast.SelectStmt {
	for _, item := range items {
		switch v := item.(type) {
		case *ast.JoinExpr:
			subs = fromSubselects([]ast.Node{v.Larg, v.Rarg}, subs)
		case *ast.RangeSubselect:
			sub, _ := v.Subquery.(*ast.SelectStmt)
			subs = append(subs, sub)
		default:
		}
	}
	return subs
}

// parseCTE returns the query of sel's CTE named name when it is a SELECT.
func parseCTE(sel *ast.SelectStmt, name string) *ast.SelectStmt {
	if sel == nil || sel.WithClause == nil || sel.WithClause.Ctes == nil {
		return nil
	}
	for _, item := range sel.WithClause.Ctes.Items {
		if cte, ok := item.(*ast.CommonTableExpr); ok && cte.Ctename == name {
			cteSel, _ := cte.Ctequery.(*ast.SelectStmt)
			return cteSel
		}
	}
	return nil
}

// plainTargetMask returns, for each of the n analyzed output columns of sel,
// whether a star expands to it or sel writes it as a column reference; the
// analysis cannot tell a column reference from a cast to the column's own type.
func plainTargetMask(sel *ast.SelectStmt, n int) []bool {
	mask := make([]bool, n)
	for i := range mask {
		mask[i] = true
	}
	var targets []*ast.ResTarget
	if sel.TargetList != nil {
		for _, item := range sel.TargetList.Items {
			if rt, ok := item.(*ast.ResTarget); ok {
				targets = append(targets, rt)
			}
		}
	}
	firstStar, lastStar := -1, -1
	for i, rt := range targets {
		if expandsStar(rt) {
			if firstStar < 0 {
				firstStar = i
			}
			lastStar = i
		}
	}
	notPlain := func(from, to int) {
		for p := max(from, 0); p < min(to, n); p++ {
			mask[p] = false
		}
	}
	for i, rt := range targets {
		if _, ok := rt.Val.(*ast.ColumnRef); ok || expandsStar(rt) {
			continue
		}
		switch {
		case firstStar < 0 || i < firstStar:
			notPlain(i, i+1)
		case i > lastStar:
			notPlain(n-len(targets)+i, n-len(targets)+i+1)
		default:
			// Between two stars its position is unknown, so none there is plain.
			notPlain(firstStar, n-(len(targets)-1-lastStar))
		}
	}
	return mask
}

// expandsStar reports whether rt is a star, as t.* or (row).*, that expands
// to any number of columns.
func expandsStar(rt *ast.ResTarget) bool {
	if _, ok := redshiftStarTarget(rt); ok {
		return true
	}
	ind, ok := rt.Val.(*ast.A_Indirection)
	if !ok || ind.Indirection == nil || len(ind.Indirection.Items) == 0 {
		return false
	}
	_, ok = ind.Indirection.Items[len(ind.Indirection.Items)-1].(*ast.A_Star)
	return ok
}

func collectAllSourceColumns(c *catalog.Catalog, q *catalog.Query) []ColumnResource {
	seen := make(map[ColumnResource]bool)
	var cols []ColumnResource
	for _, result := range collectResults(c, nil, q) {
		appendSeenColumns(&cols, seen, result.SourceColumns...)
	}
	appendSeenColumns(&cols, seen, collectPredicateColumns(c, q)...)
	return sortedColumns(cols)
}

func collectPredicateColumns(c *catalog.Catalog, q *catalog.Query) []ColumnResource {
	p := &predicateCollector{c: c, seen: make(map[ColumnResource]bool), visited: make(map[*catalog.Query]bool)}
	p.collectQuery([]*catalog.Query{q})
	return sortedColumns(p.cols)
}

// predicateCollector collects the columns that decide which rows a query and
// every query nested in it return: those read by WHERE, JOIN ON, HAVING,
// QUALIFY, START WITH and CONNECT BY conditions, aggregate FILTER, LIMIT and
// OFFSET, the arguments of functions in FROM, and the outputs of INTERSECT and
// EXCEPT branches. The database evaluates conditions on unmasked values, so
// these columns decide which rows come back even when their values are masked.
type predicateCollector struct {
	c       *catalog.Catalog
	seen    map[ColumnResource]bool
	cols    []ColumnResource
	visited map[*catalog.Query]bool
}

// collectQuery collects the predicate columns of the last query of stack.
func (p *predicateCollector) collectQuery(stack []*catalog.Query) {
	q := currentQuery(stack)
	if q == nil || p.visited[q] {
		return
	}
	p.visited[q] = true

	for _, cte := range q.CTEList {
		if cte != nil {
			p.collectQuery(appendQuery(stack, cte.Query))
		}
	}
	p.collectCondition(stack, q.LimitCount)
	p.collectCondition(stack, q.LimitOffset)
	if q.SetOp != catalog.SetOpNone {
		// INTERSECT and EXCEPT keep a row by whether the other branch has it,
		// so their branches' output columns decide which rows come back.
		filters := q.SetOp == catalog.SetOpIntersect || q.SetOp == catalog.SetOpIntersectAll ||
			q.SetOp == catalog.SetOpExcept || q.SetOp == catalog.SetOpExceptAll
		for _, branch := range []*catalog.Query{q.LArg, q.RArg} {
			if filters && branch != nil {
				for _, te := range branch.TargetList {
					if te != nil && !te.ResJunk {
						appendSeenColumns(&p.cols, p.seen, collectExprColumns(p.c, pushQuery(stack, branch), te.Expr)...)
					}
				}
			}
			p.collectQuery(pushQuery(stack, branch))
		}
		return
	}
	for _, rte := range q.RangeTable {
		if rte == nil {
			continue
		}
		if rte.Kind == catalog.RTESubquery {
			p.collectQuery(appendQuery(stack, rte.Subquery))
		}
		// A function in FROM returns the rows its arguments ask for.
		for _, expr := range rte.FuncExprs {
			p.collectCondition(stack, expr)
		}
	}
	if q.JoinTree != nil {
		p.collectCondition(stack, q.JoinTree.Quals)
		for _, node := range q.JoinTree.FromList {
			p.collectJoin(stack, node)
		}
	}
	p.collectCondition(stack, q.StartWithQual)
	p.collectCondition(stack, q.ConnectByQual)
	p.collectCondition(stack, q.HavingQual)
	p.collectCondition(stack, q.QualifyQual)
	for _, te := range q.TargetList {
		if te != nil {
			p.collectNested(stack, te.Expr)
		}
	}
}

func (p *predicateCollector) collectJoin(stack []*catalog.Query, node catalog.JoinNode) {
	join, ok := node.(*catalog.JoinExprNode)
	if !ok || join == nil {
		return
	}
	// The analyzer turns USING and NATURAL joins into equality quals.
	p.collectCondition(stack, join.Quals)
	p.collectJoin(stack, join.Left)
	p.collectJoin(stack, join.Right)
}

// collectCondition collects every column condition reads, including the
// output columns of its subqueries, and the conditions nested in it.
func (p *predicateCollector) collectCondition(stack []*catalog.Query, condition catalog.AnalyzedExpr) {
	if condition == nil {
		return
	}
	appendSeenColumns(&p.cols, p.seen, collectExprColumns(p.c, stack, condition)...)
	p.collectNested(stack, condition)
}

// collectNested collects the conditions nested in expr: the FILTER of an
// aggregate or window function and the conditions of its subqueries. It also
// runs for target entries that are not output, as for ORDER BY or GROUP BY.
func (p *predicateCollector) collectNested(stack []*catalog.Query, expr catalog.AnalyzedExpr) {
	catalog.WalkAnalyzedExpr(expr, func(n catalog.AnalyzedExpr) bool {
		var filter catalog.AnalyzedExpr
		switch v := n.(type) {
		case *catalog.SubLinkExpr:
			if v.SubQuery != nil {
				p.collectQuery(appendQuery(stack, v.SubQuery))
			}
		case *catalog.AggExpr:
			filter = v.AggFilter
		case *catalog.WindowFuncExpr:
			filter = v.AggFilter
		default:
		}
		if filter != nil {
			appendSeenColumns(&p.cols, p.seen, collectExprColumns(p.c, stack, filter)...)
		}
		return true
	})
}

// collectExprColumns returns the columns expr, an expression of the last
// query of stack, reads. The queries before it enclose it, so an outer
// reference or a CTE an enclosing query defines resolves against them.
func collectExprColumns(c *catalog.Catalog, stack []*catalog.Query, expr catalog.AnalyzedExpr) []ColumnResource {
	w := &exprWalker{c: c, seen: make(map[ColumnResource]bool), visited: make(map[queryExpr]bool)}
	w.walkExpr(stack, expr)
	return sortedColumns(w.cols)
}

// exprWalker collects the columns expressions read.
type exprWalker struct {
	c    *catalog.Catalog
	seen map[ColumnResource]bool
	cols []ColumnResource
	// visited stops a walk that comes back to an expression of the same
	// query, as a recursive CTE's reference to itself does.
	visited map[queryExpr]bool
}

type queryExpr struct {
	query *catalog.Query
	expr  catalog.AnalyzedExpr
}

func (w *exprWalker) walkExpr(stack []*catalog.Query, expr catalog.AnalyzedExpr) {
	q := currentQuery(stack)
	key := queryExpr{query: q, expr: expr}
	if expr == nil || w.visited[key] {
		return
	}
	w.visited[key] = true
	catalog.WalkAnalyzedExpr(expr, func(e catalog.AnalyzedExpr) bool {
		switch v := e.(type) {
		case *catalog.VarExpr:
			w.resolveVar(stack, v)
		case *catalog.SetOpColumnExpr:
			// An output column of a set operation reads that column of
			// both branches.
			if q == nil {
				return true
			}
			for _, branch := range []*catalog.Query{q.LArg, q.RArg} {
				if te := outputEntry(branch, int(v.ResNo)); te != nil {
					w.walkExpr(pushQuery(stack, branch), te.Expr)
				}
			}
		case *catalog.SubLinkExpr:
			w.walkExpr(stack, v.TestExpr)
			if v.SubQuery != nil {
				for _, te := range v.SubQuery.TargetList {
					if te != nil && !te.ResJunk {
						w.walkExpr(pushQuery(stack, v.SubQuery), te.Expr)
					}
				}
			}
			return false
		}
		return true
	})
}

// outputEntry returns the target entry of output column resNo (1-based) of
// q, skipping junk entries.
func outputEntry(q *catalog.Query, resNo int) *catalog.TargetEntry {
	if q == nil {
		return nil
	}
	for _, te := range q.TargetList {
		if te == nil || te.ResJunk {
			continue
		}
		if resNo--; resNo == 0 {
			return te
		}
	}
	return nil
}

func (w *exprWalker) resolveVar(stack []*catalog.Query, v *catalog.VarExpr) {
	c := w.c
	// A Var LevelsUp levels out reads the query that many levels up. That
	// stack is a prefix of a stack still in use, so it is copied to extend.
	level := len(stack) - 1 - v.LevelsUp
	if level < 0 || level >= len(stack) {
		return
	}
	extend := pushQuery
	if level < len(stack)-1 {
		extend = appendQuery
	}
	stack = stack[:level+1]
	q := stack[level]
	if q == nil || v.RangeIdx < 0 || v.RangeIdx >= len(q.RangeTable) {
		return
	}
	rte := q.RangeTable[v.RangeIdx]
	colIdx := int(v.AttNum - 1)
	switch rte.Kind {
	case catalog.RTERelation:
		rel := c.GetRelationByOID(rte.RelOID)
		if rel == nil || rel.Schema == nil {
			return
		}
		if rel.AnalyzedQuery != nil && colIdx >= 0 && colIdx < len(rel.AnalyzedQuery.TargetList) {
			w.walkExpr([]*catalog.Query{rel.AnalyzedQuery}, rel.AnalyzedQuery.TargetList[colIdx].Expr)
			return
		}
		// The table's own column name, which an alias column list may hide.
		colName := ""
		if colIdx >= 0 && colIdx < len(rel.Columns) {
			colName = rel.Columns[colIdx].Name
		}
		appendSeenColumns(&w.cols, w.seen, ColumnResource{Database: rte.CatalogName, Schema: rel.Schema.Name, Table: rel.Name, Column: colName})
	case catalog.RTESubquery:
		if rte.Subquery != nil && colIdx >= 0 && colIdx < len(rte.Subquery.TargetList) {
			w.walkExpr(extend(stack, rte.Subquery), rte.Subquery.TargetList[colIdx].Expr)
		}
	case catalog.RTECTE:
		// rte.CTEIndex indexes the list of the query that defines the CTE,
		// which may enclose q, so the name is matched from q outward.
		for i := level; i >= 0; i-- {
			if stack[i] == nil {
				continue
			}
			for _, cte := range stack[i].CTEList {
				if cte == nil || cte.Name != rte.CTEName {
					continue
				}
				if cte.Query != nil && colIdx >= 0 && colIdx < len(cte.Query.TargetList) {
					w.walkExpr(appendQuery(stack[:i+1], cte.Query), cte.Query.TargetList[colIdx].Expr)
				}
				return
			}
		}
	case catalog.RTEJoin:
		// Only a FULL JOIN USING column references the join itself; it
		// reads both inputs.
		if colIdx >= 0 && colIdx < len(rte.JoinAliasVars) {
			w.walkExpr(stack, rte.JoinAliasVars[colIdx])
		}
	}
}

func currentQuery(stack []*catalog.Query) *catalog.Query {
	if len(stack) == 0 {
		return nil
	}
	return stack[len(stack)-1]
}

// pushQuery returns stack with q appended, reusing stack's array. The caller
// passes its whole stack and is done with the result before it pushes
// another query, so no stack in use shares the slot q takes.
func pushQuery(stack []*catalog.Query, q *catalog.Query) []*catalog.Query {
	return append(stack, q)
}

// appendQuery returns stack with q appended in a new array, for a stack that
// is a prefix of one still in use.
func appendQuery(stack []*catalog.Query, q *catalog.Query) []*catalog.Query {
	return append(stack[:len(stack):len(stack)], q)
}

func appendUniqueColumns(cols []ColumnResource, items ...ColumnResource) []ColumnResource {
	seen := make(map[ColumnResource]bool)
	for _, col := range cols {
		seen[col] = true
	}
	appendSeenColumns(&cols, seen, items...)
	return cols
}

func appendSeenColumns(cols *[]ColumnResource, seen map[ColumnResource]bool, items ...ColumnResource) {
	for _, col := range items {
		if col.Column == "" || seen[col] {
			continue
		}
		seen[col] = true
		*cols = append(*cols, col)
	}
}

func sortedColumns(cols []ColumnResource) []ColumnResource {
	sort.Slice(cols, func(i, j int) bool {
		if cols[i].Schema != cols[j].Schema {
			return cols[i].Schema < cols[j].Schema
		}
		if cols[i].Table != cols[j].Table {
			return cols[i].Table < cols[j].Table
		}
		return cols[i].Column < cols[j].Column
	})
	return cols
}
