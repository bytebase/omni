package analysis

import (
	"fmt"
	"sort"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift"
	"github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/catalog"
)

// querySpanResult describes one output column.
type querySpanResult struct {
	Name          string
	SourceColumns []analysis.ColumnResource
	IsPlainField  bool
}

// QuerySpan contains Redshift SELECT lineage.
type QuerySpan struct {
	Results          []querySpanResult
	SourceColumns    []analysis.ColumnResource
	PredicateColumns []analysis.ColumnResource
}

// parseRedshiftSpan is redshift.Parse behind a variable so a test can prove a
// statement is parsed once per analysis.
var parseRedshiftSpan = redshift.Parse

// getQuerySpan parses and analyzes a single Redshift SELECT statement.
func getQuerySpan(c *catalog.Catalog, sql string) (*QuerySpan, error) {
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
	return buildQuerySpan(c, q), nil
}

func buildQuerySpan(c *catalog.Catalog, q *catalog.Query) *QuerySpan {
	span := &QuerySpan{
		Results:          collectResults(c, nil, q),
		SourceColumns:    collectAllSourceColumns(c, q),
		PredicateColumns: collectPredicateColumns(c, q),
	}
	plain := newPlainChecker(c)
	for i := range span.Results {
		span.Results[i].IsPlainField = plain.isPlainOutput([]*catalog.Query{q}, i+1)
	}
	return span
}

// collectResults returns the output columns of q, nested in the queries of
// parents: the set operations whose branch it is, whose CTEs it may read.
func collectResults(c *catalog.Catalog, parents []*catalog.Query, q *catalog.Query) []querySpanResult {
	if q == nil {
		return nil
	}
	if q.SetOp != catalog.SetOpNone {
		return collectSetOpResults(c, parents, q)
	}
	stack := pushQuery(parents, q)
	var results []querySpanResult
	for _, te := range q.TargetList {
		if te == nil || te.ResJunk {
			continue
		}
		results = append(results, querySpanResult{
			Name:          te.ResName,
			SourceColumns: collectExprColumns(c, stack, te.Expr),
		})
	}
	return results
}

func collectSetOpResults(c *catalog.Catalog, parents []*catalog.Query, q *catalog.Query) []querySpanResult {
	branchParents := pushQuery(parents, q)
	left := collectResults(c, branchParents, q.LArg)
	right := collectResults(c, branchParents, q.RArg)
	resultCount := len(left)
	if len(q.TargetList) > resultCount {
		resultCount = len(q.TargetList)
	}
	results := make([]querySpanResult, 0, resultCount)
	for i := 0; i < resultCount; i++ {
		result := querySpanResult{}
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

type plainKey struct {
	query  *catalog.Query
	attNum int
}

// plainChecker decides which output columns are plain, remembering each
// output it has decided, since CTEs can read one CTE along many paths.
type plainChecker struct {
	cat        *catalog.Catalog
	done       map[plainKey]bool
	inProgress map[plainKey]bool
	// assumed counts the outputs still in progress that were assumed plain.
	assumed int
}

func newPlainChecker(cat *catalog.Catalog) *plainChecker {
	return &plainChecker{cat: cat, done: make(map[plainKey]bool), inProgress: make(map[plainKey]bool)}
}

// isPlainOutput reports whether output column attNum of the last query of
// stack returns one table column's values as stored, following column
// references through subqueries, CTEs, joins and every branch of a set
// operation.
func (c *plainChecker) isPlainOutput(stack []*catalog.Query, attNum int) bool {
	q := stack[len(stack)-1]
	if q == nil {
		return false
	}
	key := plainKey{query: q, attNum: attNum}
	if plain, ok := c.done[key]; ok {
		return plain
	}
	// Only a recursive CTE reaches its own output again, through plain column
	// references, so the other branches decide.
	if c.inProgress[key] {
		c.assumed++
		return true
	}
	c.inProgress[key] = true
	assumed := c.assumed

	var plain bool
	if q.SetOp != catalog.SetOpNone {
		plain = c.isPlainOutput(appendQuery(stack, q.LArg), attNum) &&
			c.isPlainOutput(appendQuery(stack, q.RArg), attNum)
	} else {
		te := outputEntry(q, attNum)
		plain = te != nil && c.isPlainVar(stack, te.Expr)
	}
	delete(c.inProgress, key)
	// A plain result that rested on an assumption may not hold once the
	// assumed output is decided; a result that is not plain holds anyway.
	if !plain || c.assumed == assumed {
		c.done[key] = plain
	}
	return plain
}

func (c *plainChecker) isPlainVar(stack []*catalog.Query, expr catalog.AnalyzedExpr) bool {
	v, ok := expr.(*catalog.VarExpr)
	// A whole-row reference (AttNum 0) returns a composite of every column.
	if !ok || v.AttNum < 1 {
		return false
	}
	level := len(stack) - 1 - v.LevelsUp
	if level < 0 {
		return false
	}
	stack = stack[:level+1]
	q := stack[level]
	if q == nil || v.RangeIdx < 0 || v.RangeIdx >= len(q.RangeTable) || q.RangeTable[v.RangeIdx] == nil {
		return false
	}
	rte := q.RangeTable[v.RangeIdx]
	switch rte.Kind {
	case catalog.RTERelation:
		// A view's column is read through its definition, as its lineage is.
		if rel := c.cat.GetRelationByOID(rte.RelOID); rel != nil && rel.AnalyzedQuery != nil {
			return c.isPlainOutput([]*catalog.Query{rel.AnalyzedQuery}, int(v.AttNum))
		}
		return true
	case catalog.RTESubquery:
		return c.isPlainOutput(appendQuery(stack, rte.Subquery), int(v.AttNum))
	case catalog.RTECTE:
		for i := level; i >= 0; i-- {
			for _, cte := range stack[i].CTEList {
				if cte != nil && cte.Name == rte.CTEName {
					return c.isPlainOutput(appendQuery(stack[:i+1], cte.Query), int(v.AttNum))
				}
			}
		}
	case catalog.RTEJoin:
		if int(v.AttNum) <= len(rte.JoinAliasVars) {
			return c.isPlainVar(stack, rte.JoinAliasVars[v.AttNum-1])
		}
	default:
		return false
	}
	return false
}

func collectAllSourceColumns(c *catalog.Catalog, q *catalog.Query) []analysis.ColumnResource {
	seen := make(map[analysis.ColumnResource]bool)
	var cols []analysis.ColumnResource
	for _, result := range collectResults(c, nil, q) {
		appendSeenColumns(&cols, seen, result.SourceColumns...)
	}
	appendSeenColumns(&cols, seen, collectPredicateColumns(c, q)...)
	return sortedColumns(cols)
}

func collectPredicateColumns(c *catalog.Catalog, q *catalog.Query) []analysis.ColumnResource {
	p := &predicateCollector{c: c, seen: make(map[analysis.ColumnResource]bool), visited: make(map[*catalog.Query]bool)}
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
	seen    map[analysis.ColumnResource]bool
	cols    []analysis.ColumnResource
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
func collectExprColumns(c *catalog.Catalog, stack []*catalog.Query, expr catalog.AnalyzedExpr) []analysis.ColumnResource {
	w := &exprWalker{c: c, seen: make(map[analysis.ColumnResource]bool), visited: make(map[queryExpr]bool)}
	w.walkExpr(stack, expr)
	return sortedColumns(w.cols)
}

// exprWalker collects the columns expressions read.
type exprWalker struct {
	c    *catalog.Catalog
	seen map[analysis.ColumnResource]bool
	cols []analysis.ColumnResource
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
		appendSeenColumns(&w.cols, w.seen, analysis.ColumnResource{Database: rte.CatalogName, Schema: rel.Schema.Name, Table: rel.Name, Column: colName})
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

func appendUniqueColumns(cols []analysis.ColumnResource, items ...analysis.ColumnResource) []analysis.ColumnResource {
	seen := make(map[analysis.ColumnResource]bool)
	for _, col := range cols {
		seen[col] = true
	}
	appendSeenColumns(&cols, seen, items...)
	return cols
}

func appendSeenColumns(cols *[]analysis.ColumnResource, seen map[analysis.ColumnResource]bool, items ...analysis.ColumnResource) {
	for _, col := range items {
		if col.Column == "" || seen[col] {
			continue
		}
		seen[col] = true
		*cols = append(*cols, col)
	}
}

func sortedColumns(cols []analysis.ColumnResource) []analysis.ColumnResource {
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
