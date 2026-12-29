package catalog

import (
	"fmt"
	"slices"
	"strings"

	nodes "github.com/bytebase/omni/mysql/ast"
)

// AnalyzeSelectStmt performs semantic analysis on a parsed SELECT statement,
// returning a resolved Query IR.
func (c *Catalog) AnalyzeSelectStmt(stmt *nodes.SelectStmt) (*Query, error) {
	return c.analyzeSelectStmtInternal(stmt, nil)
}

// analyzeSelectStmtInternal is the core analysis routine. parentScope is non-nil
// when analyzing a subquery (for correlated column resolution).
func (c *Catalog) analyzeSelectStmtInternal(stmt *nodes.SelectStmt, parentScope *analyzerScope) (*Query, error) {
	return c.analyzeSelectStmtWithCTEs(stmt, parentScope, nil)
}

// analyzeSelectStmtWithCTEs is the full internal analysis routine.
// inheritedCTEMap provides CTE definitions inherited from an enclosing context
// (e.g., a recursive CTE body referencing itself or a subquery referencing an outer CTE).
func (c *Catalog) analyzeSelectStmtWithCTEs(stmt *nodes.SelectStmt, parentScope *analyzerScope, inheritedCTEMap map[string]*CommonTableExprQ) (*Query, error) {
	return c.analyzeSelectStmtIn(stmt, parentScope, inheritedCTEMap, nil, "")
}

// analyzeSelectStmtIn analyzes stmt with optional inherited CTEs, an optional
// reachableCTEs filter (when non-nil, unreachable CTEs are skipped to match
// MySQL's lazy CTE resolution), and optional source SQL text (used for MySQL's
// expression-derived output column names).
func (c *Catalog) analyzeSelectStmtIn(stmt *nodes.SelectStmt, parentScope *analyzerScope, inheritedCTEMap map[string]*CommonTableExprQ, reachableCTEs map[*nodes.CommonTableExpr]bool, source string) (*Query, error) {
	// Handle parenthesized query expressions: (SELECT ...) or WITH c AS (...) (SELECT ...).
	if stmt.ParenSource != nil {
		q := &Query{
			CommandType: CmdSelect,
			JoinTree:    &JoinTreeQ{},
		}
		cteMap, err := c.analyzeCTEs(stmt.CTEs, q, parentScope, inheritedCTEMap, reachableCTEs, source)
		if err != nil {
			return nil, err
		}
		cteMap = mergeCTEMaps(cteMap, inheritedCTEMap)
		return c.analyzeSelectStmtIn(stmt.ParenSource, parentScope, cteMap, reachableCTEs, source)
	}

	// Handle set operations (UNION/INTERSECT/EXCEPT).
	if stmt.SetOp != nodes.SetOpNone {
		return c.analyzeSetOpIn(stmt, parentScope, inheritedCTEMap, reachableCTEs, source)
	}

	// A TABLE query primary is SELECT * FROM t, so analyze that: without it
	// the node has no FROM and no target list, and a consumer reading the
	// result columns (a view's column list, lineage) would see none.
	if stmt.TableSource != nil {
		return c.analyzeTableSourceIn(stmt, parentScope, inheritedCTEMap, reachableCTEs, source)
	}
	if stmt.ValuesSource != nil {
		return c.analyzeValuesSourceIn(stmt, parentScope, inheritedCTEMap, reachableCTEs, source)
	}

	q := &Query{
		CommandType: CmdSelect,
		JoinTree:    &JoinTreeQ{},
	}

	scope := newScopeWithParent(parentScope, c.queryNames())
	scope.reachableCTEs = reachableCTEs
	scope.source = source

	// Step 0: Process CTEs (WITH clause).
	cteMap, err := c.analyzeCTEs(stmt.CTEs, q, parentScope, inheritedCTEMap, reachableCTEs, source)
	if err != nil {
		return nil, err
	}

	// Merge inherited CTE map (for recursive CTE self-references and enclosing CTEs).
	cteMap = mergeCTEMaps(cteMap, inheritedCTEMap)
	scope.ctes = cteMap

	// Step 1: Analyze FROM clause → populate RangeTable and scope.
	if err := analyzeFromClause(c, stmt.From, q, scope, cteMap); err != nil {
		return nil, err
	}

	// Step 2: Analyze target list (SELECT expressions).
	if err := analyzeTargetList(c, stmt.TargetList, q, scope); err != nil {
		return nil, err
	}

	// Step 3: Analyze WHERE clause. Select-list aliases are not visible in
	// WHERE (even inside subqueries in WHERE).
	if stmt.Where != nil {
		savedAliases := scope.selectAliases
		scope.selectAliases = nil
		scope.clause = "where clause"
		analyzed, err := analyzeExpr(c, stmt.Where, scope)
		scope.selectAliases = savedAliases
		if err != nil {
			return nil, err
		}
		q.JoinTree.Quals = analyzed
	}

	// Step 4: GROUP BY
	if len(stmt.GroupBy) > 0 {
		scope.clause = "group statement"
		if err := c.analyzeGroupBy(stmt.GroupBy, q, scope); err != nil {
			return nil, err
		}
	}

	// Step 5: HAVING
	if stmt.Having != nil {
		scope.clause = "having clause"
		analyzed, err := analyzeExpr(c, stmt.Having, scope)
		if err != nil {
			return nil, err
		}
		q.HavingQual = analyzed
	}

	// Step 6: Detect aggregates in target list and having
	q.HasAggs = detectAggregates(q)

	// Step 7: ORDER BY
	if len(stmt.OrderBy) > 0 {
		scope.clause = "order clause"
		if err := c.analyzeOrderBy(stmt.OrderBy, q, scope); err != nil {
			return nil, err
		}
	}

	// Step 8: LIMIT / OFFSET
	if stmt.Limit != nil {
		if err := c.analyzeLimitOffset(stmt.Limit, q, scope); err != nil {
			return nil, err
		}
	}

	// Step 9: DISTINCT
	q.Distinct = stmt.DistinctKind != nodes.DistinctNone && stmt.DistinctKind != nodes.DistinctAll

	return q, nil
}

func mergeCTEMaps(local, inherited map[string]*CommonTableExprQ) map[string]*CommonTableExprQ {
	if len(inherited) == 0 {
		return local
	}
	if local == nil {
		local = make(map[string]*CommonTableExprQ, len(inherited))
	}
	for k, v := range inherited {
		if _, exists := local[k]; !exists {
			local[k] = v
		}
	}
	return local
}

// analyzeTableSourceIn analyzes a TABLE query primary as the SELECT *
// FROM t it stands for. The clauses the node holds (CTEs, ORDER BY, LIMIT,
// locking, INTO) come along unchanged; only the primary is rewritten, on a
// copy, so the caller's AST is left alone.
func (c *Catalog) analyzeTableSourceIn(stmt *nodes.SelectStmt, parentScope *analyzerScope, inheritedCTEMap map[string]*CommonTableExprQ, reachableCTEs map[*nodes.CommonTableExpr]bool, source string) (*Query, error) {
	if stmt.TableSource == nil || stmt.TableSource.Table == nil {
		return nil, fmt.Errorf("TABLE query primary with no table")
	}
	equivalent := *stmt
	equivalent.TableSource = nil
	equivalent.From = []nodes.TableExpr{stmt.TableSource.Table}
	equivalent.TargetList = []nodes.ExprNode{&nodes.StarExpr{Loc: stmt.TableSource.Loc}}
	return c.analyzeSelectStmtIn(&equivalent, parentScope, inheritedCTEMap, reachableCTEs, source)
}

// analyzeValuesSourceIn analyzes a VALUES query primary as the query it
// stands for: one SELECT of a row's expressions per row, combined with
// UNION ALL, which is what a table value constructor is. The clauses the node
// holds (CTEs, ORDER BY, LIMIT, locking, INTO) ride on the result, and only
// the primary is rewritten, on copies, so the caller's AST is left alone.
//
// The output names and arity are the first row's, as the first arm of a union
// gives them (container-verified: MySQL 8.0 answers a single column_0 for
// `VALUES ROW(1), ROW(2)`, and the same for `SELECT 1 AS column_0 UNION ALL
// SELECT 2`). Every row's expressions are real target entries of their own
// arm, so a row that names a table (`VALUES ROW(1), ROW((SELECT a FROM t))`)
// keeps that dependency.
func (c *Catalog) analyzeValuesSourceIn(stmt *nodes.SelectStmt, parentScope *analyzerScope, inheritedCTEMap map[string]*CommonTableExprQ, reachableCTEs map[*nodes.CommonTableExpr]bool, source string) (*Query, error) {
	if stmt.ValuesSource == nil || len(stmt.ValuesSource.Rows) == 0 {
		return nil, fmt.Errorf("VALUES query primary with no rows")
	}
	rows := stmt.ValuesSource.Rows
	loc := stmt.ValuesSource.Loc

	// One arm per row, every arm naming its columns. A union takes its output
	// names from its first arm, as a VALUES result does from its first row, so
	// naming the rest changes nothing about the result -- and leaving them
	// unnamed left the IR deparsing to `select 2 as \`\``, an empty alias.
	arms := make([]*nodes.SelectStmt, 0, len(rows))
	for _, row := range rows {
		targets := make([]nodes.ExprNode, 0, len(row))
		for j, expr := range row {
			targets = append(targets, &nodes.ResTarget{
				Loc:  loc,
				Name: nodes.ValuesColumnName(j),
				Val:  expr,
			})
		}
		arms = append(arms, &nodes.SelectStmt{Loc: loc, TargetList: targets})
	}

	equivalent := *stmt
	equivalent.ValuesSource = nil
	equivalent.From = nil
	if len(arms) == 1 {
		// One row is one SELECT; a union of one arm is not a union.
		equivalent.TargetList = arms[0].TargetList
		return c.analyzeSelectStmtIn(&equivalent, parentScope, inheritedCTEMap, reachableCTEs, source)
	}
	// Left-deep, as the parser builds a UNION ALL chain.
	left := arms[0]
	for _, right := range arms[1 : len(arms)-1] {
		left = &nodes.SelectStmt{Loc: loc, SetOp: nodes.SetOpUnion, SetAll: true, Left: left, Right: right}
	}
	equivalent.SetOp = nodes.SetOpUnion
	equivalent.SetAll = true
	equivalent.Left = left
	equivalent.Right = arms[len(arms)-1]
	return c.analyzeSelectStmtIn(&equivalent, parentScope, inheritedCTEMap, reachableCTEs, source)
}

// analyzeFromClause processes the FROM clause, populating the query's
// RangeTable, JoinTree.FromList, and the scope for column resolution.
func analyzeFromClause(c *Catalog, from []nodes.TableExpr, q *Query, scope *analyzerScope, cteMap map[string]*CommonTableExprQ) error {
	for _, te := range from {
		joinNode, err := analyzeTableExpr(c, te, q, scope, cteMap)
		if err != nil {
			return err
		}
		if joinNode != nil {
			q.JoinTree.FromList = append(q.JoinTree.FromList, joinNode)
		}
	}
	return nil
}

// analyzeTableExpr recursively processes a table expression (TableRef,
// JoinClause, or SubqueryExpr used as a derived table), creating RTEs and
// scope entries as appropriate, and returning a JoinNode for the join tree.
func analyzeTableExpr(c *Catalog, te nodes.TableExpr, q *Query, scope *analyzerScope, cteMap map[string]*CommonTableExprQ) (JoinNode, error) {
	switch ref := te.(type) {
	case *nodes.TableRef:
		// Check if this references a CTE before looking up catalog tables.
		if cteMap != nil && ref.Schema == "" {
			if cteQ, ok := cteMap[c.queryNames().key(ref.Name)]; ok {
				return analyzeCTERef(ref, cteQ, q, scope)
			}
		}
		// Unqualified DUAL with no real table/view of that name is MySQL's dummy
		// single-row table, which contributes no columns to scope.
		if ref.Schema == "" && strings.EqualFold(ref.Name, "dual") {
			db := c.GetDatabase(c.CurrentDatabase())
			if db == nil || (db.openTable(ref.Name) == nil && db.Views[db.relationKey(ref.Name)] == nil) {
				return nil, nil
			}
		}
		rte, cols, err := analyzeTableRef(c, ref)
		if err != nil {
			return nil, err
		}
		idx := len(q.RangeTable)
		q.RangeTable = append(q.RangeTable, rte)
		scope.addWithDB(rte.ERef, rte.DBName, idx, cols)
		return &RangeTableRefQ{RTIndex: idx}, nil

	case *nodes.JoinClause:
		node, _, err := analyzeJoinClause(c, ref, q, scope, cteMap)
		return node, err

	case *nodes.SubqueryExpr:
		return analyzeFromSubquery(c, ref, q, scope, cteMap)

	default:
		return nil, fmt.Errorf("unsupported FROM clause element: %T", te)
	}
}

// analyzeJoinInput analyzes one input of a join, returning with it the buffer
// holding its column names when it is a join itself (see joinColNames).
func analyzeJoinInput(c *Catalog, te nodes.TableExpr, q *Query, scope *analyzerScope, cteMap map[string]*CommonTableExprQ) (JoinNode, *joinColNames, error) {
	if jc, ok := te.(*nodes.JoinClause); ok {
		return analyzeJoinClause(c, jc, q, scope, cteMap)
	}
	node, err := analyzeTableExpr(c, te, q, scope, cteMap)
	return node, nil, err
}

// analyzeJoinClause processes a JOIN clause, creating RTEs for the join and
// its children, and returning a JoinExprNodeQ and the buffer holding the
// join's column names.
func analyzeJoinClause(c *Catalog, jc *nodes.JoinClause, q *Query, scope *analyzerScope, cteMap map[string]*CommonTableExprQ) (JoinNode, *joinColNames, error) {
	// Recursively process left and right sides.
	left, leftBuf, err := analyzeJoinInput(c, jc.Left, q, scope, cteMap)
	if err != nil {
		return nil, nil, err
	}
	right, rightBuf, err := analyzeJoinInput(c, jc.Right, q, scope, cteMap)
	if err != nil {
		return nil, nil, err
	}

	// Map AST JoinType to IR JoinTypeQ and detect NATURAL.
	var joinType JoinTypeQ
	natural := false
	switch jc.Type {
	case nodes.JoinInner:
		joinType = JoinInner
	case nodes.JoinLeft:
		joinType = JoinLeft
	case nodes.JoinRight:
		joinType = JoinRight
	case nodes.JoinCross:
		joinType = JoinCross
	case nodes.JoinStraight:
		joinType = JoinStraight
	case nodes.JoinNatural:
		joinType = JoinInner
		natural = true
	case nodes.JoinNaturalLeft:
		joinType = JoinLeft
		natural = true
	case nodes.JoinNaturalRight:
		joinType = JoinRight
		natural = true
	default:
		return nil, nil, fmt.Errorf("unsupported join type: %d", jc.Type)
	}

	// Collect left and right column names for USING/NATURAL coalescing.
	leftCols := collectJoinNodeColNames(left, q)
	rightCols := collectJoinNodeColNames(right, q)

	var usingCols []string
	var quals AnalyzedExpr

	switch cond := jc.Condition.(type) {
	case *nodes.OnCondition:
		scope.clause = "on clause"
		quals, err = analyzeExpr(c, cond.Expr, scope)
		scope.clause = ""
		if err != nil {
			return nil, nil, err
		}
	case *nodes.UsingCondition:
		usingCols = cond.Columns
	case nil:
		// CROSS JOIN or condition resolved via NATURAL below.
	default:
		return nil, nil, fmt.Errorf("unsupported join condition type: %T", cond)
	}

	// For NATURAL JOIN, compute shared columns.
	if natural {
		usingCols = computeNaturalJoinColumns(leftCols, rightCols)
		if scope.hasInvisible {
			usingCols = slices.DeleteFunc(usingCols, func(name string) bool {
				return !scope.hasVisibleColumn(left, name) || !scope.hasVisibleColumn(right, name)
			})
		}
	}

	// Build coalesced column names for the RTEJoin (buildCoalescedColNames),
	// extending an input's buffer where it can.
	colNames := joinColumnNames(leftBuf, leftCols, rightBuf, rightCols, usingCols)

	// Mark the copies of the USING columns the join hides: its left input's in
	// a RIGHT join, its right input's in any other.
	if len(usingCols) > 0 {
		hidden := right
		if joinType == JoinRight {
			hidden = left
		}
		markCoalescedColumns(hidden, q, scope, usingCols)
	}

	// Create the RTEJoin entry.
	rteJoin := &RangeTableEntryQ{
		Kind:      RTEJoin,
		JoinType:  joinType,
		JoinUsing: usingCols,
		ColNames:  colNames.names(),
	}
	rtIdx := len(q.RangeTable)
	q.RangeTable = append(q.RangeTable, rteJoin)

	joinExpr := &JoinExprNodeQ{
		JoinType:    joinType,
		Left:        left,
		Right:       right,
		Quals:       quals,
		UsingClause: usingCols,
		Natural:     natural,
		RTIndex:     rtIdx,
	}

	return joinExpr, colNames, nil
}

// collectJoinNodeColNames returns the column names contributed by a JoinNode.
func collectJoinNodeColNames(node JoinNode, q *Query) []string {
	switch n := node.(type) {
	case *RangeTableRefQ:
		return q.RangeTable[n.RTIndex].ColNames
	case *JoinExprNodeQ:
		return q.RangeTable[n.RTIndex].ColNames
	}
	return nil
}

// computeNaturalJoinColumns finds column names shared between left and right
// (preserving left-side order).
func computeNaturalJoinColumns(leftCols, rightCols []string) []string {
	rightSet := make(map[string]bool, len(rightCols))
	for _, c := range rightCols {
		rightSet[strings.ToLower(c)] = true
	}
	var shared []string
	for _, c := range leftCols {
		if rightSet[strings.ToLower(c)] {
			shared = append(shared, c)
		}
	}
	return shared
}

// buildCoalescedColNames builds the coalesced column list for a JOIN:
// USING columns first (from left), then remaining left columns, then remaining right columns.
func buildCoalescedColNames(leftCols, rightCols, usingCols []string) []string {
	if len(usingCols) == 0 {
		// No coalescing — just concatenate all columns.
		result := make([]string, 0, len(leftCols)+len(rightCols))
		result = append(result, leftCols...)
		result = append(result, rightCols...)
		return result
	}

	usingSet := make(map[string]bool, len(usingCols))
	for _, c := range usingCols {
		usingSet[strings.ToLower(c)] = true
	}

	result := make([]string, 0, len(leftCols)+len(rightCols)-len(usingCols))
	// USING columns first (in USING order, from left side).
	result = append(result, usingCols...)
	// Remaining left columns.
	for _, c := range leftCols {
		if !usingSet[strings.ToLower(c)] {
			result = append(result, c)
		}
	}
	// Remaining right columns (skip USING columns).
	for _, c := range rightCols {
		if !usingSet[strings.ToLower(c)] {
			result = append(result, c)
		}
	}
	return result
}

// markCoalescedColumns marks the USING columns of the input whose copies a join
// hides as coalesced in scope.
func markCoalescedColumns(hiddenNode JoinNode, q *Query, scope *analyzerScope, usingCols []string) {
	usingSet := make(map[string]bool, len(usingCols))
	for _, c := range usingCols {
		usingSet[strings.ToLower(c)] = true
	}

	// Walk the node's base tables and mark their USING columns.
	markCoalescedInNode(hiddenNode, q, scope, usingSet)
}

// markCoalescedInNode recursively marks coalesced columns on base tables
// within a join node.
func markCoalescedInNode(node JoinNode, q *Query, scope *analyzerScope, usingSet map[string]bool) {
	switch n := node.(type) {
	case *RangeTableRefQ:
		rte := q.RangeTable[n.RTIndex]
		for _, colName := range rte.ColNames {
			if usingSet[strings.ToLower(colName)] {
				scope.markCoalesced(n.RTIndex, colName)
			}
		}
	case *JoinExprNodeQ:
		// Every join of a right-nested chain `t JOIN (t JOIN (...) USING (a))
		// USING (a)` marks its whole right input again, so a join records the
		// names its subtree is marked for and is walked only for the others.
		marked := scope.markedJoins[n]
		if marked == nil {
			marked = make(map[string]bool, len(usingSet))
			if scope.markedJoins == nil {
				scope.markedJoins = make(map[*JoinExprNodeQ]map[string]bool)
			}
			scope.markedJoins[n] = marked
		}
		todo := make(map[string]bool, len(usingSet))
		for name := range usingSet {
			if !marked[name] {
				todo[name] = true
			}
		}
		if len(todo) == 0 {
			return
		}
		markCoalescedInNode(n.Left, q, scope, todo)
		markCoalescedInNode(n.Right, q, scope, todo)
		for name := range todo {
			marked[name] = true
		}
	}
}

// analyzeFromSubquery processes a subquery used as a derived table in FROM.
func analyzeFromSubquery(c *Catalog, subq *nodes.SubqueryExpr, q *Query, scope *analyzerScope, cteMap map[string]*CommonTableExprQ) (JoinNode, error) {
	// Recursively analyze the inner SELECT. A LATERAL derived table can
	// reference preceding tables in its immediate containing FROM clause; a
	// non-LATERAL derived table cannot, but since MySQL 8.0.14 can reference
	// enclosing ancestor query blocks. A barrier scope at the immediate level
	// skips immediate-block lookup while keeping LevelsUp accurate.
	parentScope := scope
	if !subq.Lateral && scope != nil {
		parentScope = &analyzerScope{
			parent:  scope.parent,
			barrier: true,
		}
	}
	innerQ, err := c.analyzeSelectStmtIn(subq.Select, parentScope, cteMap, scope.reachableCTEs, scope.source)
	if err != nil {
		return nil, err
	}

	// Derive column names from the inner query's non-junk target list.
	var colNames []string
	for _, te := range innerQ.TargetList {
		if !te.ResJunk {
			colNames = append(colNames, te.ResName)
		}
	}

	// If explicit column aliases are provided, use those instead.
	if len(subq.Columns) > 0 {
		colNames = subq.Columns
	}

	alias := subq.Alias
	if alias == "" {
		alias = fmt.Sprintf("__subquery_%d", len(q.RangeTable))
	}

	rte := &RangeTableEntryQ{
		Kind:     RTESubquery,
		Alias:    alias,
		ERef:     alias,
		ColNames: colNames,
		Subquery: innerQ,
		Lateral:  subq.Lateral,
	}

	idx := len(q.RangeTable)
	q.RangeTable = append(q.RangeTable, rte)

	// Build stub columns for scope resolution.
	cols := make([]*Column, len(colNames))
	for i, name := range colNames {
		cols[i] = &Column{Position: i + 1, Name: name}
	}
	scope.add(alias, idx, cols)

	return &RangeTableRefQ{RTIndex: idx}, nil
}

// analyzeTableRef resolves a table reference from the FROM clause against
// the catalog, returning the RTE and the column list.
func analyzeTableRef(c *Catalog, ref *nodes.TableRef) (*RangeTableEntryQ, []*Column, error) {
	dbName := ref.Schema
	if dbName == "" {
		dbName = c.CurrentDatabase()
	}
	if dbName == "" {
		return nil, nil, errNoDatabaseSelected()
	}

	db := c.GetDatabase(dbName)
	if db == nil {
		// A temporary table outlives its database (orphanedTemporary), and
		// the session still reads it: mysql:8.0.46 runs
		// CREATE TABLE z AS SELECT a FROM rel.t after DROP DATABASE rel.
		if tbl := c.orphanedTemporary[c.databaseKey(dbName)][c.relationKey(ref.Name)]; tbl != nil {
			return tableRangeEntry(dbName, tbl, ref), tbl.Columns, nil
		}
		return nil, nil, errUnknownDatabase(dbName)
	}

	// Check for a table first, then a view.
	tbl := db.openTable(ref.Name)
	if tbl != nil {
		return tableRangeEntry(db.Name, tbl, ref), tbl.Columns, nil
	}

	// Check views.
	view := db.Views[db.relationKey(ref.Name)]
	if view != nil {
		eref := ref.Name
		if ref.Alias != "" {
			eref = ref.Alias
		}
		// Build stub columns from view column names.
		cols := make([]*Column, len(view.Columns))
		colNames := make([]string, len(view.Columns))
		for i, name := range view.Columns {
			cols[i] = &Column{Position: i + 1, Name: name}
			colNames[i] = name
		}
		rte := &RangeTableEntryQ{
			Kind:          RTERelation,
			DBName:        db.Name,
			TableName:     view.Name,
			Alias:         ref.Alias,
			ERef:          eref,
			ColNames:      colNames,
			IsView:        true,
			ViewAlgorithm: viewAlgorithmFromString(view.Algorithm),
		}
		return rte, cols, nil
	}

	return nil, nil, errNoSuchTable(dbName, ref.Name)
}

// tableRangeEntry is the range table entry of a table a reference names in
// the database dbName.
func tableRangeEntry(dbName string, tbl *Table, ref *nodes.TableRef) *RangeTableEntryQ {
	eref := ref.Name
	if ref.Alias != "" {
		eref = ref.Alias
	}
	colNames := make([]string, len(tbl.Columns))
	for i, col := range tbl.Columns {
		colNames[i] = col.Name
	}
	return &RangeTableEntryQ{
		Kind:      RTERelation,
		DBName:    dbName,
		TableName: tbl.Name,
		Temporary: tbl.Temporary,
		Alias:     ref.Alias,
		ERef:      eref,
		ColNames:  colNames,
	}
}

// viewAlgorithmFromString converts a string algorithm value to ViewAlgorithm.
func viewAlgorithmFromString(s string) ViewAlgorithm {
	switch strings.ToUpper(s) {
	case "MERGE":
		return ViewAlgMerge
	case "TEMPTABLE":
		return ViewAlgTemptable
	case "UNDEFINED", "":
		return ViewAlgUndefined
	default:
		return ViewAlgUndefined
	}
}

// analyzeGroupBy processes the GROUP BY clause, populating q.GroupClause.
func (c *Catalog) analyzeGroupBy(groupBy []nodes.ExprNode, q *Query, scope *analyzerScope) error {
	for _, expr := range groupBy {
		switch n := expr.(type) {
		case *nodes.IntLit:
			// Ordinal reference: GROUP BY 1 means first SELECT column.
			idx := int(n.Value)
			if idx < 1 || idx > len(q.TargetList) {
				return fmt.Errorf("GROUP BY position %d is not in select list", idx)
			}
			q.GroupClause = append(q.GroupClause, &SortGroupClauseQ{
				TargetIdx: idx,
			})
		case *nodes.ColumnRef:
			// Resolve the column ref, then find matching target entry.
			analyzed, err := analyzeExpr(c, n, scope)
			if err != nil {
				return err
			}
			varExpr, ok := analyzed.(*VarExprQ)
			if !ok {
				return fmt.Errorf("GROUP BY column reference resolved to unexpected type %T", analyzed)
			}
			targetIdx := findMatchingTarget(q.TargetList, varExpr)
			if targetIdx == 0 {
				// Not found in target list — add as junk entry.
				te := &TargetEntryQ{
					Expr:    varExpr,
					ResNo:   len(q.TargetList) + 1,
					ResName: n.Column,
					ResJunk: true,
				}
				q.TargetList = append(q.TargetList, te)
				targetIdx = te.ResNo
			}
			q.GroupClause = append(q.GroupClause, &SortGroupClauseQ{
				TargetIdx: targetIdx,
			})
		default:
			// General expression — analyze and try to match to target list.
			analyzed, err := analyzeExpr(c, expr, scope)
			if err != nil {
				return err
			}
			targetIdx := 0
			for _, te := range q.TargetList {
				if exprEqual(te.Expr, analyzed) {
					targetIdx = te.ResNo
					break
				}
			}
			if targetIdx == 0 {
				te := &TargetEntryQ{
					Expr:    analyzed,
					ResNo:   len(q.TargetList) + 1,
					ResJunk: true,
				}
				q.TargetList = append(q.TargetList, te)
				targetIdx = te.ResNo
			}
			q.GroupClause = append(q.GroupClause, &SortGroupClauseQ{
				TargetIdx: targetIdx,
			})
		}
	}
	return nil
}

// findMatchingTarget finds a TargetEntryQ whose Expr is a VarExprQ matching
// the given VarExprQ (same RangeIdx and AttNum). Returns ResNo (1-based) or 0.
func findMatchingTarget(tl []*TargetEntryQ, v *VarExprQ) int {
	for _, te := range tl {
		if tv, ok := te.Expr.(*VarExprQ); ok {
			if tv.RangeIdx == v.RangeIdx && tv.AttNum == v.AttNum {
				return te.ResNo
			}
		}
	}
	return 0
}

// exprEqual reports whether a and b are VarExprQs with the same RangeIdx and
// AttNum; any other pair compares unequal.
func exprEqual(a, b AnalyzedExpr) bool {
	va, okA := a.(*VarExprQ)
	vb, okB := b.(*VarExprQ)
	if okA && okB {
		return va.RangeIdx == vb.RangeIdx && va.AttNum == vb.AttNum
	}
	return false
}

// detectAggregates returns true if any aggregate function call exists in the
// query's TargetList or HavingQual.
func detectAggregates(q *Query) bool {
	for _, te := range q.TargetList {
		if exprContainsAggregate(te.Expr) {
			return true
		}
	}
	if q.HavingQual != nil {
		return exprContainsAggregate(q.HavingQual)
	}
	return false
}

// exprContainsAggregate recursively walks an AnalyzedExpr looking for
// FuncCallExprQ with IsAggregate=true.
func exprContainsAggregate(expr AnalyzedExpr) bool {
	if expr == nil {
		return false
	}
	switch e := expr.(type) {
	case *FuncCallExprQ:
		if e.IsAggregate {
			return true
		}
		for _, arg := range e.Args {
			if exprContainsAggregate(arg) {
				return true
			}
		}
	case *OpExprQ:
		return exprContainsAggregate(e.Left) || exprContainsAggregate(e.Right)
	case *BoolExprQ:
		for _, arg := range e.Args {
			if exprContainsAggregate(arg) {
				return true
			}
		}
	case *InListExprQ:
		if exprContainsAggregate(e.Arg) {
			return true
		}
		for _, item := range e.List {
			if exprContainsAggregate(item) {
				return true
			}
		}
	case *BetweenExprQ:
		return exprContainsAggregate(e.Arg) || exprContainsAggregate(e.Lower) || exprContainsAggregate(e.Upper)
	case *LikeExprQ:
		return exprContainsAggregate(e.Arg) || exprContainsAggregate(e.Pattern) || exprContainsAggregate(e.Escape)
	case *NullTestExprQ:
		return exprContainsAggregate(e.Arg)
	case *IntervalExprQ:
		return exprContainsAggregate(e.Value)
	case *CollateExprQ:
		return exprContainsAggregate(e.Arg)
	case *SubLinkExprQ:
		// The left operand of IN, ANY and ALL belongs to this query; the
		// subquery is scoped on its own and keeps its own HasAggs.
		return exprContainsAggregate(e.TestExpr)
	case *VarExprQ, *ConstExprQ:
		return false
	}
	return false
}

// analyzeOrderBy processes the ORDER BY clause, populating q.SortClause.
// When an ORDER BY expression is not in the SELECT list, a junk TargetEntryQ
// is added (ResJunk=true).
func (c *Catalog) analyzeOrderBy(orderBy []*nodes.OrderByItem, q *Query, scope *analyzerScope) error {
	for _, item := range orderBy {
		desc := item.Desc
		// MySQL default: ASC → NullsFirst=true, DESC → NullsFirst=false.
		nullsFirst := !desc
		if item.NullsFirst != nil {
			nullsFirst = *item.NullsFirst
		}

		switch n := item.Expr.(type) {
		case *nodes.IntLit:
			// Ordinal reference: ORDER BY 1 means first SELECT column.
			idx := int(n.Value)
			if idx < 1 || idx > len(q.TargetList) {
				return fmt.Errorf("ORDER BY position %d is not in select list", idx)
			}
			q.SortClause = append(q.SortClause, &SortGroupClauseQ{
				TargetIdx:  idx,
				Descending: desc,
				NullsFirst: nullsFirst,
			})
		case *nodes.ColumnRef:
			// Resolve the column ref, then find matching target entry.
			analyzed, err := analyzeExpr(c, n, scope)
			if err != nil {
				return err
			}
			varExpr, ok := analyzed.(*VarExprQ)
			if !ok {
				return fmt.Errorf("ORDER BY column reference resolved to unexpected type %T", analyzed)
			}
			targetIdx := findMatchingTarget(q.TargetList, varExpr)
			if targetIdx == 0 {
				// Not found in target list — add as junk entry.
				te := &TargetEntryQ{
					Expr:    varExpr,
					ResNo:   len(q.TargetList) + 1,
					ResName: n.Column,
					ResJunk: true,
				}
				q.TargetList = append(q.TargetList, te)
				targetIdx = te.ResNo
			}
			q.SortClause = append(q.SortClause, &SortGroupClauseQ{
				TargetIdx:  targetIdx,
				Descending: desc,
				NullsFirst: nullsFirst,
			})
		default:
			// General expression — analyze and try to match to target list.
			analyzed, err := analyzeExpr(c, item.Expr, scope)
			if err != nil {
				return err
			}
			targetIdx := 0
			for _, te := range q.TargetList {
				if exprEqual(te.Expr, analyzed) {
					targetIdx = te.ResNo
					break
				}
			}
			if targetIdx == 0 {
				te := &TargetEntryQ{
					Expr:    analyzed,
					ResNo:   len(q.TargetList) + 1,
					ResJunk: true,
				}
				q.TargetList = append(q.TargetList, te)
				targetIdx = te.ResNo
			}
			q.SortClause = append(q.SortClause, &SortGroupClauseQ{
				TargetIdx:  targetIdx,
				Descending: desc,
				NullsFirst: nullsFirst,
			})
		}
	}
	return nil
}

// analyzeLimitOffset processes the LIMIT/OFFSET clause, populating
// q.LimitCount and q.LimitOffset.
func (c *Catalog) analyzeLimitOffset(limit *nodes.Limit, q *Query, scope *analyzerScope) error {
	if limit.Count != nil {
		analyzed, err := analyzeExpr(c, limit.Count, scope)
		if err != nil {
			return err
		}
		q.LimitCount = analyzed
	}
	if limit.Offset != nil {
		analyzed, err := analyzeExpr(c, limit.Offset, scope)
		if err != nil {
			return err
		}
		q.LimitOffset = analyzed
	}
	return nil
}

// analyzeCTEs processes WITH clause CTEs, returning a map for CTE name lookup.
func (c *Catalog) analyzeCTEs(ctes []*nodes.CommonTableExpr, q *Query, parentScope *analyzerScope, inheritedCTEMap map[string]*CommonTableExprQ, reachableCTEs map[*nodes.CommonTableExpr]bool, source string) (map[string]*CommonTableExprQ, error) {
	if len(ctes) == 0 {
		return nil, nil
	}

	cteMap := make(map[string]*CommonTableExprQ, len(ctes)+len(inheritedCTEMap))
	for k, v := range inheritedCTEMap {
		cteMap[k] = v
	}
	for i, cte := range ctes {
		if reachableCTEs != nil && !reachableCTEs[cte] {
			continue
		}
		if cte.Recursive {
			q.IsRecursive = true
		}

		var innerQ *Query
		var err error

		if cte.Recursive && cte.Select != nil && nodes.UnwrapParenSource(cte.Select).SetOp != nodes.SetOpNone {
			// Recursive CTE: unwrap any surrounding ParenSource wrappers,
			// analyze the anchor arm(s) first to establish columns, register
			// the CTE, then analyze recursive arm(s).
			innerQ, err = c.analyzeRecursiveCTE(cte, parentScope, cteMap, reachableCTEs, source)
		} else {
			innerQ, err = c.analyzeSelectStmtIn(cte.Select, parentScope, cteMap, reachableCTEs, source)
		}
		if err != nil {
			return nil, err
		}

		// Derive column names.
		colNames := cte.Columns
		if len(colNames) == 0 {
			for _, te := range innerQ.TargetList {
				if !te.ResJunk {
					colNames = append(colNames, te.ResName)
				}
			}
		}

		cteQ := &CommonTableExprQ{
			Name:        cte.Name,
			ColumnNames: colNames,
			Query:       innerQ,
			Recursive:   cte.Recursive,
		}
		q.CTEList = append(q.CTEList, cteQ)
		cteMap[c.queryNames().key(cte.Name)] = cteQ
		_ = i
	}
	return cteMap, nil
}

// analyzeRecursiveCTE handles WITH RECURSIVE where the CTE body (possibly
// parenthesized) is a set operation. The leftmost non-recursive arm establishes
// column signatures; subsequent arms may reference the CTE itself.
func (c *Catalog) analyzeRecursiveCTE(cte *nodes.CommonTableExpr, parentScope *analyzerScope, cteMap map[string]*CommonTableExprQ, reachableCTEs map[*nodes.CommonTableExpr]bool, source string) (*Query, error) {
	bodyCTEMap := make(map[string]*CommonTableExprQ, len(cteMap)+1)
	for k, v := range cteMap {
		bodyCTEMap[k] = v
	}

	// Unwrap any outer ParenSource wrappers, analyzing CTEs attached to them.
	stmt := cte.Select
	var wrapperCTEs []*CommonTableExprQ
	for stmt.ParenSource != nil {
		if len(stmt.CTEs) > 0 {
			tmpQ := &Query{CommandType: CmdSelect, JoinTree: &JoinTreeQ{}}
			local, err := c.analyzeCTEs(stmt.CTEs, tmpQ, parentScope, bodyCTEMap, reachableCTEs, source)
			if err != nil {
				return nil, err
			}
			bodyCTEMap = mergeCTEMaps(local, bodyCTEMap)
			wrapperCTEs = append(wrapperCTEs, tmpQ.CTEList...)
		}
		stmt = stmt.ParenSource
	}

	registered := false
	q, err := c.analyzeRecursiveSetOp(cte, stmt, parentScope, bodyCTEMap, reachableCTEs, source, &registered)
	if err != nil {
		return nil, err
	}
	if len(wrapperCTEs) > 0 {
		q.CTEList = append(wrapperCTEs, q.CTEList...)
	}
	return q, nil
}

// analyzeRecursiveSetOp analyzes a (possibly multi-arm left-deep) recursive CTE
// set operation, registering cte in bodyCTEMap as soon as the leftmost anchor
// arm has established the CTE's columns.
func (c *Catalog) analyzeRecursiveSetOp(cte *nodes.CommonTableExpr, stmt *nodes.SelectStmt, parentScope *analyzerScope, bodyCTEMap map[string]*CommonTableExprQ, reachableCTEs map[*nodes.CommonTableExpr]bool, source string, registered *bool) (*Query, error) {
	q := &Query{
		CommandType: CmdSelect,
		JoinTree:    &JoinTreeQ{},
	}
	if len(stmt.CTEs) > 0 {
		local, err := c.analyzeCTEs(stmt.CTEs, q, parentScope, bodyCTEMap, reachableCTEs, source)
		if err != nil {
			return nil, err
		}
		bodyCTEMap = mergeCTEMaps(local, bodyCTEMap)
	}

	// Analyze left arm: if it is itself a set operation, recurse so inner
	// recursive arms see the CTE after the leftmost anchor arm is analyzed.
	var larg *Query
	var err error
	leftUnwrapped := nodes.UnwrapParenSource(stmt.Left)
	if leftUnwrapped != nil && leftUnwrapped.SetOp != nodes.SetOpNone {
		larg, err = c.analyzeRecursiveSetOp(cte, leftUnwrapped, parentScope, bodyCTEMap, reachableCTEs, source, registered)
	} else {
		larg, err = c.analyzeSelectStmtIn(stmt.Left, parentScope, bodyCTEMap, reachableCTEs, source)
	}
	if err != nil {
		return nil, err
	}

	// Register a temporary CTE entry (once, from the leftmost anchor arm) so
	// subsequent arms can reference the CTE itself (shadowing any outer CTE of
	// the same name).
	if !*registered {
		*registered = true
		colNames := cte.Columns
		if len(colNames) == 0 {
			for _, te := range larg.TargetList {
				if !te.ResJunk {
					colNames = append(colNames, te.ResName)
				}
			}
		}
		bodyCTEMap[c.queryNames().key(cte.Name)] = &CommonTableExprQ{
			Name:        cte.Name,
			ColumnNames: colNames,
			Query:       larg, // temporary — replaced by analyzeCTEs
			Recursive:   true,
		}
	}

	// Analyze right arm with the CTE visible via inherited CTE map.
	rarg, err := c.analyzeSelectStmtIn(stmt.Right, parentScope, bodyCTEMap, reachableCTEs, source)
	if err != nil {
		return nil, err
	}

	// Map SetOperation to SetOpType.
	var setOp SetOpType
	switch stmt.SetOp {
	case nodes.SetOpUnion:
		setOp = SetOpUnion
	case nodes.SetOpIntersect:
		setOp = SetOpIntersect
	case nodes.SetOpExcept:
		setOp = SetOpExcept
	}

	// Build result columns from left arm.
	targetList := make([]*TargetEntryQ, 0, len(larg.TargetList))
	for _, te := range larg.TargetList {
		if !te.ResJunk {
			targetList = append(targetList, &TargetEntryQ{
				Expr:    te.Expr,
				ResNo:   te.ResNo,
				ResName: te.ResName,
			})
		}
	}

	q.SetOp = setOp
	q.AllSetOp = stmt.SetAll
	q.LArg = larg
	q.RArg = rarg
	q.TargetList = targetList
	return q, nil
}

// analyzeCTERef creates an RTE and scope entry for a CTE reference in FROM.
func analyzeCTERef(ref *nodes.TableRef, cteQ *CommonTableExprQ, q *Query, scope *analyzerScope) (JoinNode, error) {
	eref := ref.Name
	if ref.Alias != "" {
		eref = ref.Alias
	}

	// Find the CTE's index in the current query's CTEList.
	cteIndex := -1
	for i, c := range q.CTEList {
		if scope.names.same(c.Name, cteQ.Name) {
			cteIndex = i
			break
		}
	}
	if cteIndex < 0 {
		cteIndex = 0 // fallback for recursive self-ref during analysis
	}

	colNames := cteQ.ColumnNames

	rte := &RangeTableEntryQ{
		Kind:     RTECTE,
		Alias:    ref.Alias,
		ERef:     eref,
		ColNames: colNames,
		CTEIndex: cteIndex,
		CTEName:  cteQ.Name,
		Subquery: cteQ.Query,
	}

	idx := len(q.RangeTable)
	q.RangeTable = append(q.RangeTable, rte)

	// Build stub columns for scope resolution.
	cols := make([]*Column, len(colNames))
	for i, name := range colNames {
		cols[i] = &Column{Position: i + 1, Name: name}
	}
	scope.add(eref, idx, cols)

	return &RangeTableRefQ{RTIndex: idx}, nil
}

// analyzeSetOpIn processes a set operation with inherited CTE definitions and
// optional reachable-CTE filtering.
func (c *Catalog) analyzeSetOpIn(stmt *nodes.SelectStmt, parentScope *analyzerScope, inheritedCTEMap map[string]*CommonTableExprQ, reachableCTEs map[*nodes.CommonTableExpr]bool, source string) (*Query, error) {
	// Process CTEs if present on the outer set-op node.
	q := &Query{
		CommandType: CmdSelect,
		JoinTree:    &JoinTreeQ{},
	}

	cteMap, err := c.analyzeCTEs(stmt.CTEs, q, parentScope, inheritedCTEMap, reachableCTEs, source)
	if err != nil {
		return nil, err
	}

	// Merge inherited CTEs.
	cteMap = mergeCTEMaps(cteMap, inheritedCTEMap)

	larg, err := c.analyzeSelectStmtIn(stmt.Left, parentScope, cteMap, reachableCTEs, source)
	if err != nil {
		return nil, err
	}
	rarg, err := c.analyzeSelectStmtIn(stmt.Right, parentScope, cteMap, reachableCTEs, source)
	if err != nil {
		return nil, err
	}

	// Map SetOperation to SetOpType.
	var setOp SetOpType
	switch stmt.SetOp {
	case nodes.SetOpUnion:
		setOp = SetOpUnion
	case nodes.SetOpIntersect:
		setOp = SetOpIntersect
	case nodes.SetOpExcept:
		setOp = SetOpExcept
	}

	// Result columns come from the left arm (MySQL convention).
	targetList := make([]*TargetEntryQ, 0, len(larg.TargetList))
	for _, te := range larg.TargetList {
		if !te.ResJunk {
			targetList = append(targetList, &TargetEntryQ{
				Expr:    te.Expr,
				ResNo:   te.ResNo,
				ResName: te.ResName,
			})
		}
	}

	q.SetOp = setOp
	q.AllSetOp = stmt.SetAll
	q.LArg = larg
	q.RArg = rarg
	q.TargetList = targetList

	// Handle ORDER BY / LIMIT on the outer set-op query using a
	// scope built from result columns.
	if len(stmt.OrderBy) > 0 || stmt.Limit != nil {
		setScope := newScope(c.queryNames())
		// Build stub columns from target list for ORDER BY resolution.
		cols := make([]*Column, len(targetList))
		colNames := make([]string, len(targetList))
		for i, te := range targetList {
			cols[i] = &Column{Position: i + 1, Name: te.ResName}
			colNames[i] = te.ResName
		}
		// Add a virtual table entry for unqualified column resolution.
		setScope.add("__setop__", 0, cols)

		if len(stmt.OrderBy) > 0 {
			if err := c.analyzeOrderBy(stmt.OrderBy, q, setScope); err != nil {
				return nil, err
			}
		}
		if stmt.Limit != nil {
			if err := c.analyzeLimitOffset(stmt.Limit, q, setScope); err != nil {
				return nil, err
			}
		}
	}

	return q, nil
}
