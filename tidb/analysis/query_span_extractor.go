package analysis

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/parser"
)

// rowIDColumnName is TiDB's hidden row handle: readable on a table without a
// clustered index, listed in no catalog, so never in synced metadata.
// https://docs.pingcap.com/tidb/stable/tidb-rowid/
const rowIDColumnName = "_tidb_rowid"

type querySpanExtractor struct {
	defaultDatabase string
	// use is the database a USE statement switches the session to.
	use       string
	statement string
	metaCache map[string]Database
	catalog   Catalog

	ctes []*pseudoTable
	// outerScopes resolves correlated subquery column references, innermost last.
	outerScopes      []outerScope
	tableSourcesFrom []tableSource
	// windows is the WINDOW clause of the current SELECT, which OVER w
	// names.
	windows []*ast.WindowDef
	// windowsRead holds the named windows a window function has extracted,
	// whose nested queries the WINDOW clause pass must not extract again.
	windowsRead map[*ast.WindowDef]bool

	// clause, selectItems, groupBy, and inAggregate are the position in the
	// current SELECT that decides how an unqualified name resolves.
	clause      clause
	selectItems []analysis.QuerySpanResult
	groupBy     []ast.ExprNode
	inAggregate bool
	// inCondition and outputInCondition hide an EXISTS subquery's output,
	// which decides nothing: inCondition within a condition of this SELECT,
	// outputInCondition when this query's own output feeds a condition.
	inCondition       bool
	outputInCondition bool

	// predicateColumns is shared with the extractors of nested queries.
	predicateColumns analysis.ColumnSet
	// ctePredicateColumns holds each CTE's predicate columns until a query
	// reads the CTE; TiDB never evaluates an unreferenced CTE.
	ctePredicateColumns map[*pseudoTable]analysis.ColumnSet
	// accessTables are the tables the statement reads, for the name fallback.
	accessTables analysis.ColumnSet

	// baseTableSources marks the aliases and joins built only from base
	// tables; pseudoTable drops that identity.
	baseTableSources map[tableSource]bool

	// viewResolutionStack tracks the views currently being expanded so a
	// cyclic view reference (a view that transitively references itself) is
	// reported as an error instead of recursing until the stack overflows.
	viewResolutionStack map[string]bool
}

func newQuerySpanExtractor(defaultDatabase string, catalog Catalog) *querySpanExtractor {
	return &querySpanExtractor{
		defaultDatabase:     defaultDatabase,
		metaCache:           make(map[string]Database),
		catalog:             catalog,
		baseTableSources:    make(map[tableSource]bool),
		predicateColumns:    make(analysis.ColumnSet),
		ctePredicateColumns: make(map[*pseudoTable]analysis.ColumnSet),
	}
}

func (q *querySpanExtractor) getQuerySpan(statement string) (*analysis.ResolvedSpan, error) {
	q.statement = statement

	list, err := parser.Parse(statement)
	if err != nil {
		return nil, err
	}
	if list == nil || len(list.Items) != 1 {
		got := 0
		if list != nil {
			got = len(list.Items)
		}
		return nil, fmt.Errorf("expecting 1 statement, but got %d", got)
	}

	node := list.Items[0]
	if use, ok := node.(*ast.UseStmt); ok {
		q.use = use.Database
	}

	accessNode := node
	includeUncached := false
	if explain, ok := node.(*ast.ExplainStmt); ok {
		if explain.Stmt == nil {
			return nil, errors.New("EXPLAIN by digest or connection is not supported: referenced tables cannot be determined")
		}
		// A plan carries the tables it reads. System tables are left out: they are
		// not tracked databases, and a plain EXPLAIN may mix them with user tables.
		if !explain.Analyze {
			sourceColumns, behindViews := q.getAccessTables(explain.Stmt, true)
			for _, tables := range []analysis.ColumnSet{sourceColumns, behindViews} {
				for resource := range tables {
					if isSystemResource(resource) {
						delete(tables, resource)
					}
				}
			}
			return &analysis.ResolvedSpan{Type: analysis.Explain, Results: []analysis.QuerySpanResult{}, SourceColumns: sourceColumns, TablesBehindViews: behindViews, PredicateColumns: q.predicateColumns}, nil
		}
		accessNode = explain.Stmt
		includeUncached = true
	}
	accessTables, behindViews := q.getAccessTables(accessNode, includeUncached)
	// The tables behind a view are among the tables a query reads, so a view
	// over user and system tables mixes them in the query itself.
	readTables, _ := mergeColumnSet(accessTables, behindViews)
	allSystems, mixed := isMixedQuery(readTables)
	if mixed {
		return nil, ErrMixUserSystemTables
	}

	queryType, isExplainAnalyze := getQueryType(node, allSystems)
	if skipQuerySpan(node, queryType) {
		return &analysis.ResolvedSpan{
			Type:              queryType,
			ExplainAnalyze:    isExplainAnalyze,
			Results:           []analysis.QuerySpanResult{},
			SourceColumns:     accessTables,
			TablesBehindViews: behindViews,
			PredicateColumns:  q.predicateColumns,
		}, nil
	}
	q.accessTables = accessTables

	// For EXPLAIN ANALYZE SELECT, we determine the query type and access tables from the inner SELECT statement.
	if isExplainAnalyze {
		q.collectExplainedQueryColumns(accessNode)
		return &analysis.ResolvedSpan{
			Type:              queryType,
			ExplainAnalyze:    true,
			Results:           []analysis.QuerySpanResult{},
			SourceColumns:     accessTables,
			TablesBehindViews: behindViews,
			PredicateColumns:  q.predicateColumns,
		}, nil
	}

	tableSource, err := q.extractTableSourceFromNode(node)
	if err != nil {
		// Surface NotFoundError on the span so the caller can resync stale metadata and retry.
		var resourceNotFound *analysis.ResourceNotFoundError
		if errors.As(err, &resourceNotFound) {
			sourceColumns := make(analysis.ColumnSet, len(accessTables)+1)
			for k := range accessTables {
				sourceColumns[k] = true
			}
			behind := make(analysis.ColumnSet, len(behindViews)+1)
			for k := range behindViews {
				behind[k] = true
			}
			// Add the not-found target only when it carries a distinct ACL/resync anchor.
			// For unqualified column-not-found, target.Table is empty and the FROM tables
			// in accessTables already provide the right table-level ACL keys, so skip.
			// A target only a view's definition reads anchors the resync and no ACL.
			target := notFoundSyncTarget(resourceNotFound, q.defaultDatabase)
			switch {
			case !q.statementNames(accessNode, target):
				behind[analysis.ColumnResource{Database: target.Database, Schema: target.Schema, Table: target.Table}] = true
			case len(sourceColumns) == 0 || target.Table != "":
				sourceColumns[target] = true
			default:
			}
			return &analysis.ResolvedSpan{
				Type:              queryType,
				Results:           []analysis.QuerySpanResult{},
				SourceColumns:     sourceColumns,
				TablesBehindViews: behind,
				PredicateColumns:  q.predicateColumns,
				NotFoundError:     resourceNotFound,
			}, nil
		}
		return nil, err
	}
	if tableSource == nil {
		return &analysis.ResolvedSpan{
			Type:              queryType,
			Results:           []analysis.QuerySpanResult{},
			SourceColumns:     accessTables,
			TablesBehindViews: behindViews,
			PredicateColumns:  q.predicateColumns,
		}, nil
	}

	return &analysis.ResolvedSpan{
		Type:              queryType,
		Results:           tableSource.GetQuerySpanResult(),
		SourceColumns:     accessTables,
		TablesBehindViews: behindViews,
		PredicateColumns:  q.predicateColumns,
	}, nil
}

// statementNames reports whether node itself names target's table, or with no
// table its database, rather than reading it only through a view. TiDB
// compares names without case.
func (q *querySpanExtractor) statementNames(node ast.Node, target analysis.ColumnResource) bool {
	c := &accessTableCollector{}
	ast.Walk(c, node)
	for _, table := range c.tables {
		databaseName := table.Schema
		if databaseName == "" {
			databaseName = q.defaultDatabase
		}
		if strings.EqualFold(databaseName, target.Database) && (target.Table == "" || strings.EqualFold(table.Name, target.Table)) {
			return true
		}
	}
	return false
}

// notFoundSyncTarget derives a sync target for the resync loop, falling back to defaultDatabase when the error lacks one.
func notFoundSyncTarget(e *analysis.ResourceNotFoundError, defaultDatabase string) analysis.ColumnResource {
	r := analysis.ColumnResource{Database: defaultDatabase}
	if e.Database != nil && *e.Database != "" {
		r.Database = *e.Database
	}
	if e.Schema != nil {
		r.Schema = *e.Schema
	}
	if e.Table != nil {
		r.Table = *e.Table
	}
	if e.Column != nil {
		r.Column = *e.Column
	}
	return r
}

func skipQuerySpan(node ast.Node, queryType analysis.QueryType) bool {
	if queryType == analysis.Select {
		return false
	}

	// This is for internal view in a SELECT statement.
	if _, ok := node.(*ast.CreateViewStmt); ok {
		return false
	}

	return true
}

func isMixedQuery(m analysis.ColumnSet) (bool, bool) {
	hasSystem, hasUser := false, false

	for table := range m {
		if isSystemResource(table) {
			hasSystem = true
		} else {
			hasUser = true
		}
	}

	if hasSystem && hasUser {
		return false, true
	}

	return !hasUser && hasSystem, false
}

func isSystemResource(resource analysis.ColumnResource) bool {
	database := resource.Database
	database = strings.ToLower(database)
	return systemDatabases[database]
}

var systemDatabases = map[string]bool{
	"information_schema": true,
	"mysql":              true,
	"performance_schema": true,
	"sys":                true,
	// TiDB only
	"metrics_schema": true,
}

// getAccessTables returns the tables and views node names, and the tables and
// views behind the views among them that node does not name.
func (q *querySpanExtractor) getAccessTables(node ast.Node, includeUncached bool) (analysis.ColumnSet, analysis.ColumnSet) {
	named, behindViews := make(analysis.ColumnSet), make(analysis.ColumnSet)
	q.collectAccessTables(named, behindViews, node, q.defaultDatabase, includeUncached, map[string]bool{})
	for table := range named {
		delete(behindViews, table)
	}
	return named, behindViews
}

// collectAccessTables adds to accesses the tables and views node reads, with
// unqualified names in defaultDatabase, and to behindViews the tables behind
// each view it reads, as TiDB's plan reads them. A name the metadata has is
// spelled as the metadata stores it, since TiDB compares names without case.
func (q *querySpanExtractor) collectAccessTables(accesses, behindViews analysis.ColumnSet, node ast.Node, defaultDatabase string, includeUncached bool, seenViews map[string]bool) {
	// A reference to a CTE in scope reads no table, even where a table of
	// that name exists.
	c := &accessTableCollector{}
	ast.Walk(c, node)
	for _, table := range c.tables {
		databaseName := table.Schema
		if databaseName == "" {
			databaseName = defaultDatabase
		}
		storedDatabase, storedTable, view, ok := q.lookupTableOrView(databaseName, table.Name)
		if !ok {
			// ANALYZE executes before metadata can be refreshed. Keep every
			// physical target for authorization.
			if includeUncached {
				accesses[analysis.ColumnResource{Database: databaseName, Table: table.Name}] = true
			}
			continue
		}
		accesses[analysis.ColumnResource{Database: storedDatabase, Table: storedTable}] = true
		key := viewResolutionKey(strings.ToLower(storedDatabase), strings.ToLower(storedTable))
		if view == nil || seenViews[key] {
			continue
		}
		seenViews[key] = true
		// The definition TiDB stored always parses; a synced one that does
		// not names no further tables.
		list, err := parser.Parse(view.Definition)
		if err != nil || list == nil {
			continue
		}
		for _, stmt := range list.Items {
			q.collectAccessTables(behindViews, behindViews, stmt, storedDatabase, includeUncached, seenViews)
		}
	}
}

// lookupTableOrView finds a table or view by name, ignoring case as TiDB
// does, and returns the names the metadata stores, and the view's metadata
// when it is a view.
func (q *querySpanExtractor) lookupTableOrView(databaseName, tableName string) (string, string, *metadata.ViewMetadata, bool) {
	dbMetadata, err := q.getDatabaseMetadata(databaseName)
	if err != nil || dbMetadata == nil || !dbMetadata.HasSchema() {
		return "", "", nil, false
	}
	for _, table := range dbMetadata.ListTableNames() {
		if strings.EqualFold(table, tableName) {
			return dbMetadata.Name(), table, nil, true
		}
	}
	for _, view := range dbMetadata.ListViewNames() {
		if strings.EqualFold(view, tableName) {
			if meta := dbMetadata.GetView(view); meta != nil {
				return dbMetadata.Name(), view, meta, true
			}
		}
	}
	return "", "", nil, false
}

// accessTableCollector walks an omni AST collecting the base TableRef nodes a
// statement reads, skipping references to in-scope CTEs and the alias-only
// tables named by a locking clause.
type accessTableCollector struct {
	tables        []*ast.TableRef
	cteScopes     []map[string]bool
	lockingTables map[*ast.TableRef]bool
}

func (c *accessTableCollector) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		return nil
	}
	return c.enter(node)
}

func (c *accessTableCollector) enter(node ast.Node) ast.Visitor {
	// Locking clauses reference FROM aliases, whose physical sources are visited separately.
	if sel, ok := node.(*ast.SelectStmt); ok && sel.ForUpdate != nil {
		if c.lockingTables == nil {
			c.lockingTables = make(map[*ast.TableRef]bool)
		}
		for _, table := range sel.ForUpdate.Tables {
			c.lockingTables[table] = true
		}
	}
	// A recursive CTE's name is visible inside its own definition.
	if cte, ok := node.(*ast.CommonTableExpr); ok && cte.Recursive && len(c.cteScopes) > 0 {
		c.cteScopes[len(c.cteScopes)-1][strings.ToLower(cte.Name)] = true
	}
	if table, ok := node.(*ast.TableRef); ok {
		if c.lockingTables[table] {
			return nil
		}
		if table.Schema == "" {
			for _, scope := range c.cteScopes {
				if scope[strings.ToLower(table.Name)] {
					return nil
				}
			}
		}
		c.tables = append(c.tables, table)
		return nil
	}
	switch node.(type) {
	case *ast.SelectStmt, *ast.UpdateStmt, *ast.DeleteStmt:
		c.cteScopes = append(c.cteScopes, make(map[string]bool))
		return &accessTableScopeGuard{c: c}
	}
	if cte, ok := node.(*ast.CommonTableExpr); ok {
		// A non-recursive CTE becomes visible only after its definition.
		return &accessTableCTEGuard{c: c, name: strings.ToLower(cte.Name)}
	}
	return c
}

// accessTableScopeGuard pops the CTE scope its enclosing query pushed.
type accessTableScopeGuard struct {
	c *accessTableCollector
}

func (g *accessTableScopeGuard) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		g.c.cteScopes = g.c.cteScopes[:len(g.c.cteScopes)-1]
		return nil
	}
	return g.c.enter(node)
}

// accessTableCTEGuard registers the CTE name in the enclosing scope on leave.
type accessTableCTEGuard struct {
	c    *accessTableCollector
	name string
}

func (g *accessTableCTEGuard) Visit(node ast.Node) ast.Visitor {
	if node == nil {
		if len(g.c.cteScopes) > 0 {
			g.c.cteScopes[len(g.c.cteScopes)-1][g.name] = true
		}
		return nil
	}
	return g.c.enter(node)
}

// extractTableSourceFromNode extracts the output columns of a query node (a
// SELECT, a set operation, or a CREATE VIEW body) as a table source.
func (q *querySpanExtractor) extractTableSourceFromNode(node ast.Node) (tableSource, error) {
	if node == nil {
		return nil, nil
	}
	switch node := node.(type) {
	case *ast.SelectStmt:
		return q.extractSelect(node)
	case *ast.CreateViewStmt:
		tableSource, err := q.extractTableSourceFromNode(node.Select)
		if err != nil {
			return nil, err
		}
		querySpanResult := tableSource.GetQuerySpanResult()

		viewName := ""
		if node.Name != nil {
			viewName = node.Name.Name
		}
		if len(node.Columns) == 0 {
			return &pseudoTable{Name: viewName, Columns: querySpanResult}, nil
		}

		if len(node.Columns) != len(querySpanResult) {
			return nil, fmt.Errorf("The used SELECT statements have a different number of columns for view %s", viewName)
		}

		var columns []analysis.QuerySpanResult
		for i, item := range querySpanResult {
			columns = append(columns, analysis.QuerySpanResult{
				Name:          strings.ToLower(node.Columns[i]),
				SourceColumns: item.SourceColumns,
				IsPlainField:  item.IsPlainField,
			})
		}
		return &pseudoTable{Name: viewName, Columns: columns}, nil
	}
	return nil, nil
}

func (q *querySpanExtractor) extractNonRecursiveCTE(node *ast.CommonTableExpr) (*pseudoTable, error) {
	tableSource, err := q.extractTableSourceFromNode(node.Select)
	if err != nil {
		return nil, fmt.Errorf("failed to extract table source from CTE query: %w", err)
	}
	querySpanResults := tableSource.GetQuerySpanResult()
	if len(node.Columns) > 0 {
		if len(node.Columns) != len(querySpanResults) {
			return nil, fmt.Errorf("cte table expr has %d columns, but alias has %d columns", len(querySpanResults), len(node.Columns))
		}
		for i, name := range node.Columns {
			// The column name for MySQL is case insensitive.
			querySpanResults[i].Name = strings.ToLower(name)
		}
	}

	return &pseudoTable{
		Name:    node.Name,
		Columns: querySpanResults,
	}, nil
}

func (q *querySpanExtractor) extractRecursiveCTE(node *ast.CommonTableExpr) (*pseudoTable, error) {
	// omni folds UNION/INTERSECT/EXCEPT into SelectStmt; a recursive CTE whose
	// body is not a set operation has no recursive arm.
	selectStmt := ast.UnwrapParenSource(node.Select)
	if selectStmt == nil || selectStmt.SetOp == ast.SetOpNone {
		return q.extractNonRecursiveCTE(node)
	}

	// The CTE may hide an outer CTE of the same name with its own inner WITH; in
	// that case the recursion does not reference itself and it is non-recursive.
	for _, cte := range selectStmt.CTEs {
		if strings.EqualFold(cte.Name, node.Name) {
			return q.extractNonRecursiveCTE(node)
		}
	}

	// The body's own WITH clause must be visible to the anchor, e.g. the `seed`
	// in `WITH RECURSIVE r AS (WITH seed AS (...) SELECT ... FROM seed UNION ALL
	// SELECT ... FROM r) ...`. The fixpoint loop below re-registers these via
	// extractSelect, so this scope is scoped to the initial anchor extraction.
	previousInnerCteLength := len(q.ctes)
	if err := q.processCTEs(selectStmt.CTEs); err != nil {
		q.ctes = q.ctes[:previousInnerCteLength]
		return nil, err
	}
	initialTableSource, err := q.extractRecursiveCTEAnchor(selectStmt)
	q.ctes = q.ctes[:previousInnerCteLength]
	if err != nil {
		return nil, fmt.Errorf("failed to extract table source from initial part of recursive CTE: %w", err)
	}
	initialQuerySpanResult := cloneQuerySpanResults(initialTableSource.GetQuerySpanResult())
	if len(node.Columns) > 0 {
		if len(node.Columns) != len(initialQuerySpanResult) {
			return nil, fmt.Errorf("cte table expr has %d columns, but alias has %d columns", len(initialQuerySpanResult), len(node.Columns))
		}
		for i, name := range node.Columns {
			// The column name for MySQL is case insensitive.
			initialQuerySpanResult[i].Name = strings.ToLower(name)
		}
	}

	cteTableResource := &pseudoTable{
		Name:    node.Name,
		Columns: initialQuerySpanResult,
	}

	// Simulate the recursive process: iterate until the source column sets of
	// the CTE columns stop growing. The number of iterations never exceeds the
	// number of columns.
	q.ctes = append(q.ctes, cteTableResource)
	defer func() {
		q.ctes = q.ctes[:len(q.ctes)-1]
	}()
	for {
		recursiveTableSource, err := q.extractSelect(node.Select)
		if err != nil {
			return nil, fmt.Errorf("failed to extract table source from recursive part of recursive CTE: %w", err)
		}
		recursiveQuerySpanResult := recursiveTableSource.GetQuerySpanResult()
		if len(recursiveQuerySpanResult) != len(initialQuerySpanResult) {
			return nil, fmt.Errorf("cte table expr has %d columns, but recursive part has %d columns", len(initialQuerySpanResult), len(recursiveQuerySpanResult))
		}

		changed := false
		for i, spanQueryResult := range recursiveQuerySpanResult {
			// A recursive column also returns values the recursion derives.
			initialQuerySpanResult[i].IsPlainField = false
			newResourceColumns, hasDiff := mergeColumnSet(initialQuerySpanResult[i].SourceColumns, spanQueryResult.SourceColumns)
			if hasDiff {
				changed = true
				initialQuerySpanResult[i].SourceColumns = newResourceColumns
			}
		}

		if !changed {
			break
		}
		cteTableResource.Columns = cloneQuerySpanResults(initialQuerySpanResult)
	}
	cteTableResource.Columns = initialQuerySpanResult
	return cteTableResource, nil
}

// extractRecursiveCTEAnchor extracts the non-recursive anchor of a recursive
// CTE: the leftmost SELECT of its set-operation tree.
func (q *querySpanExtractor) extractRecursiveCTEAnchor(stmt *ast.SelectStmt) (tableSource, error) {
	stmt = ast.UnwrapParenSource(stmt)
	if stmt == nil || stmt.SetOp == ast.SetOpNone {
		return q.extractSelect(stmt)
	}
	if stmt.Left != nil {
		return q.extractRecursiveCTEAnchor(stmt.Left)
	}
	return q.extractRecursiveCTEAnchor(stmt.Right)
}

func (q *querySpanExtractor) extractCTE(node *ast.CommonTableExpr) (*pseudoTable, error) {
	if node.Recursive {
		return q.extractRecursiveCTE(node)
	}
	return q.extractNonRecursiveCTE(node)
}

// processCTEs extracts each CTE into its own predicate set, which
// findTableSchema merges into the reading query's.
func (q *querySpanExtractor) processCTEs(ctes []*ast.CommonTableExpr) error {
	for _, cte := range ctes {
		readerPredicateColumns := q.predicateColumns
		q.predicateColumns = make(analysis.ColumnSet)
		tableSource, err := q.extractCTE(cte)
		ctePredicateColumns := q.predicateColumns
		q.predicateColumns = readerPredicateColumns
		if err != nil {
			return err
		}
		q.ctePredicateColumns[tableSource] = ctePredicateColumns
		q.ctes = append(q.ctes, tableSource)
	}
	return nil
}

func (q *querySpanExtractor) extractSelect(node *ast.SelectStmt) (tableSource, error) {
	if node == nil {
		return new(pseudoTable), nil
	}
	originalPosition := q.position()
	defer q.setPosition(originalPosition)
	q.setPosition(selectPosition{})
	if len(node.CTEs) > 0 {
		previousCteOuterLength := len(q.ctes)
		defer func() {
			q.ctes = q.ctes[:previousCteOuterLength]
		}()
		if err := q.processCTEs(node.CTEs); err != nil {
			return nil, err
		}
	}

	var table tableSource
	var err error
	switch {
	case node.ParenSource != nil:
		table, err = q.extractSelect(node.ParenSource)
	case node.SetOp != ast.SetOpNone:
		table, err = q.extractSetOp(node)
	case node.TableSource != nil:
		table = new(pseudoTable)
		if node.TableSource.Table != nil {
			table, err = q.findTableSchema(node.TableSource.Table.Schema, node.TableSource.Table.Name)
		}
	case node.ValuesSource != nil:
		table, err = q.extractValues(node.ValuesSource)
	default:
		return q.extractQuerySpecification(node)
	}
	if err != nil {
		return nil, err
	}
	// The ORDER BY and LIMIT written after a parenthesized query, a TABLE or
	// VALUES primary, or a set operation belong to the wrapper.
	q.selectItems = table.GetQuerySpanResult()
	q.collectTrailingClauses(node.OrderBy, node.Limit)
	return table, nil
}

// extractQuerySpecification extracts a SELECT ... FROM ... block,
// recording the columns its conditions read as it resolves each clause.
func (q *querySpanExtractor) extractQuerySpecification(node *ast.SelectStmt) (tableSource, error) {
	q.clause = clauseFrom
	var fromFieldList []tableSource
	if len(node.From) > 0 {
		previousTableSourcesFromLength := len(q.tableSourcesFrom)
		defer func() {
			q.tableSourcesFrom = q.tableSourcesFrom[:previousTableSourcesFromLength]
		}()
		for _, tableExpr := range node.From {
			tableSource, err := q.extractTableSource(tableExpr)
			if err != nil {
				return nil, fmt.Errorf("failed to extract table source from FROM clause: %w", err)
			}
			if tableSource == nil {
				continue
			}
			q.tableSourcesFrom = append(q.tableSourcesFrom, tableSource)
			fromFieldList = append(fromFieldList, tableSource)
		}
	}

	previousWindows, previousWindowsRead := q.windows, q.windowsRead
	q.windows, q.windowsRead = node.WindowClause, make(map[*ast.WindowDef]bool)
	defer func() { q.windows, q.windowsRead = previousWindows, previousWindowsRead }()

	q.clause = clauseWhere
	q.collectConditionColumns(node.Where)

	q.clause = clauseSelectList
	result := new(pseudoTable)
	for _, field := range node.TargetList {
		q.selectItems = result.Columns
		columns, err := q.extractTargetColumns(field, fromFieldList)
		if err != nil {
			return nil, err
		}
		result.Columns = append(result.Columns, columns...)
	}
	q.selectItems = result.Columns

	q.groupBy = nil
	for _, item := range node.GroupBy {
		if item != nil {
			q.groupBy = append(q.groupBy, item.Expr)
		}
	}
	q.clause = clauseGroupBy
	for _, expr := range q.groupBy {
		q.collectNestedQueryColumns(expr)
	}
	q.clause = clauseHaving
	q.collectConditionColumns(node.Having)
	q.clause = clauseOrderBy
	for _, window := range node.WindowClause {
		if window != nil && !q.windowsRead[window] {
			q.collectNestedQueryColumns(window)
		}
	}
	q.collectTrailingClauses(node.OrderBy, node.Limit)
	return result, nil
}

// extractTargetColumns resolves one select-list item to its output columns,
// expanding `*` and `table.*` against the FROM sources.
func (q *querySpanExtractor) extractTargetColumns(field ast.ExprNode, fromFieldList []tableSource) ([]analysis.QuerySpanResult, error) {
	expr := field
	name := ""
	if resTarget, ok := field.(*ast.ResTarget); ok {
		expr = resTarget.Val
		name = resTarget.Name
	}

	// Bare `*`.
	if _, ok := expr.(*ast.StarExpr); ok {
		var columns []analysis.QuerySpanResult
		for _, tableSource := range fromFieldList {
			columns = append(columns, tableSource.GetQuerySpanResult()...)
		}
		return columns, nil
	}

	// `table.*` / `db.table.*`.
	if columnRef, ok := expr.(*ast.ColumnRef); ok && columnRef.Star {
		return q.extractTableWildcard(columnRef.Schema, columnRef.Table, fromFieldList)
	}

	sourceColumnSet, err := q.extractSourceColumnSetFromExpression(expr)
	if err != nil {
		return nil, err
	}
	if name == "" {
		name = q.deriveFieldName(expr)
	}
	return []analysis.QuerySpanResult{{
		Name:          name,
		SourceColumns: sourceColumnSet,
		IsPlainField:  q.isPlainColumnRef(expr),
	}}, nil
}

// isPlainColumnRef reports whether expr, parenthesized or not, names a FROM
// column that is itself plain.
func (q *querySpanExtractor) isPlainColumnRef(expr ast.ExprNode) bool {
	for {
		paren, ok := expr.(*ast.ParenExpr)
		if !ok {
			break
		}
		expr = paren.Expr
	}
	ref, ok := expr.(*ast.ColumnRef)
	if !ok || ref.Star {
		return false
	}
	field, ok := findFieldInTables(q.tableSourcesFrom, ref.Schema, ref.Table, ref.Column)
	return ok && field.IsPlainField
}

func (q *querySpanExtractor) extractTableWildcard(databaseName, tableName string, fromFieldList []tableSource) ([]analysis.QuerySpanResult, error) {
	for _, tableSource := range fromFieldList {
		// A qualifier without a database names a table or alias of any
		// database in FROM.
		sameDatabase := databaseName == "" || strings.EqualFold(databaseName, tableSource.GetDatabaseName())
		sameTable := strings.EqualFold(tableName, tableSource.GetTableName())
		if sameDatabase && sameTable {
			return tableSource.GetQuerySpanResult(), nil
		}
	}
	if sources, ok := q.getAllTableColumnSources(databaseName, tableName); ok {
		return sources, nil
	}
	return nil, &analysis.ResourceNotFoundError{
		Err:      errors.New("failed to find table to calculate asterisk"),
		Database: &databaseName,
		Table:    &tableName,
	}
}

// deriveFieldName reproduces the auto-derived name of an unaliased select item:
// a bare column's name, else the item's original source text.
func (q *querySpanExtractor) deriveFieldName(expr ast.ExprNode) string {
	if columnRef, ok := expr.(*ast.ColumnRef); ok && !columnRef.Star {
		return columnRef.Column
	}
	// TiDB names a string literal by its value, without quotes or an
	// introducer.
	if lit, ok := expr.(*ast.StringLit); ok {
		if lit.Concatenated {
			return lit.FirstSegment
		}
		return lit.Value
	}
	if loc := expr.GetLoc(); loc.Start >= 0 && loc.End > loc.Start && loc.End <= len(q.statement) {
		return strings.TrimSpace(q.statement[loc.Start:loc.End])
	}
	return ""
}

func (q *querySpanExtractor) extractValues(node *ast.ValuesStmt) (tableSource, error) {
	result := new(pseudoTable)
	if node == nil {
		return result, nil
	}
	for i, row := range node.Rows {
		for j, expr := range row {
			sourceColumnSet, err := q.extractSourceColumnSetFromExpression(expr)
			if err != nil {
				return nil, err
			}
			if i == 0 {
				result.Columns = append(result.Columns, analysis.QuerySpanResult{
					Name:          q.deriveFieldName(expr),
					SourceColumns: sourceColumnSet,
				})
				continue
			}
			if j < len(result.Columns) {
				result.Columns[j].SourceColumns, _ = mergeColumnSet(result.Columns[j].SourceColumns, sourceColumnSet)
			}
		}
	}
	return result, nil
}

func (q *querySpanExtractor) extractSourceColumnSetFromExpressionList(list []ast.ExprNode) (analysis.ColumnSet, error) {
	result := make(analysis.ColumnSet)
	for _, node := range list {
		sourceColumnSet, err := q.extractSourceColumnSetFromExpression(node)
		if err != nil {
			return nil, err
		}
		result, _ = mergeColumnSet(result, sourceColumnSet)
	}
	return result, nil
}

func (q *querySpanExtractor) extractSourceColumnSetFromExpression(in ast.ExprNode) (analysis.ColumnSet, error) {
	if in == nil {
		return analysis.ColumnSet{}, nil
	}

	switch node := in.(type) {
	case *ast.ColumnRef:
		if node.Star {
			return analysis.ColumnSet{}, nil
		}
		database, table, column := node.Schema, node.Table, node.Column
		sources, ok := q.getFieldColumnSource(database, table, column)
		if ok {
			return sources, nil
		}
		// The row handle carries no column data, hence no lineage.
		if q.isRowIDReference(database, table, column) {
			return analysis.ColumnSet{}, nil
		}
		return analysis.ColumnSet{}, &analysis.ResourceNotFoundError{
			Err:      errors.New("cannot find the column ref"),
			Database: &database,
			Table:    &table,
			Column:   &column,
		}
	case *ast.BinaryExpr:
		return q.extractSourceColumnSetFromExpressionList([]ast.ExprNode{node.Left, node.Right})
	case *ast.UnaryExpr:
		return q.extractSourceColumnSetFromExpression(node.Operand)
	case *ast.FuncCallExpr:
		var exprs []ast.ExprNode
		exprs = append(exprs, node.Args...)
		for _, item := range node.OrderBy {
			if item != nil {
				exprs = append(exprs, item.Expr)
			}
		}
		exprs = append(exprs, q.windowExprs(node.Over)...)
		// HAVING resolves the arguments of an aggregate like a GROUP BY name.
		inAggregate := q.inAggregate
		if q.clause == clauseHaving && node.Over == nil && isAggregateFunction(node.Name) {
			q.inAggregate = true
		}
		sourceColumns, err := q.extractSourceColumnSetFromExpressionList(exprs)
		q.inAggregate = inAggregate
		return sourceColumns, err
	case *ast.CastExpr:
		return q.extractSourceColumnSetFromExpression(node.Expr)
	case *ast.ConvertExpr:
		return q.extractSourceColumnSetFromExpression(node.Expr)
	case *ast.InExpr:
		nodeList := []ast.ExprNode{node.Expr}
		nodeList = append(nodeList, node.List...)
		sourceColumnSet, err := q.extractSourceColumnSetFromExpressionList(nodeList)
		if err != nil {
			return nil, err
		}
		if node.Select != nil {
			selectColumns, err := q.extractSubquerySourceColumnSet(node.Select)
			if err != nil {
				return nil, err
			}
			sourceColumnSet, _ = mergeColumnSet(sourceColumnSet, selectColumns)
		}
		return sourceColumnSet, nil
	case *ast.LikeExpr:
		return q.extractSourceColumnSetFromExpressionList([]ast.ExprNode{node.Expr, node.Pattern, node.Escape})
	case *ast.SubqueryExpr:
		return q.extractSubquerySourceColumnSet(node.Select)
	case *ast.ExistsExpr:
		sourceColumns, err := q.extractSubquerySourceColumnSet(node.Select)
		if err != nil {
			return nil, err
		}
		if q.inCondition || q.outputInCondition {
			// EXISTS reports whether a row comes back, not what the row holds.
			return analysis.ColumnSet{}, nil
		}
		return sourceColumns, nil
	case *ast.IsExpr:
		return q.extractSourceColumnSetFromExpression(node.Expr)
	case *ast.BetweenExpr:
		return q.extractSourceColumnSetFromExpressionList([]ast.ExprNode{node.Expr, node.Low, node.High})
	case *ast.CaseExpr:
		var nodeList []ast.ExprNode
		nodeList = append(nodeList, node.Operand)
		for _, whenClause := range node.Whens {
			if whenClause == nil {
				continue
			}
			nodeList = append(nodeList, whenClause.Cond, whenClause.Result)
		}
		nodeList = append(nodeList, node.Default)
		return q.extractSourceColumnSetFromExpressionList(nodeList)
	case *ast.ParenExpr:
		return q.extractSourceColumnSetFromExpression(node.Expr)
	case *ast.RowExpr:
		return q.extractSourceColumnSetFromExpressionList(node.Items)
	case *ast.MatchExpr:
		var nodeList []ast.ExprNode
		for _, column := range node.Columns {
			nodeList = append(nodeList, column)
		}
		nodeList = append(nodeList, node.Against)
		return q.extractSourceColumnSetFromExpressionList(nodeList)
	case *ast.IntervalExpr:
		return q.extractSourceColumnSetFromExpression(node.Value)
	case *ast.CollateExpr:
		return q.extractSourceColumnSetFromExpression(node.Expr)
	case *ast.ExtractExpr:
		return q.extractSourceColumnSetFromExpression(node.Expr)
	case *ast.MemberOfExpr:
		return q.extractSourceColumnSetFromExpressionList([]ast.ExprNode{node.Value, node.Array})
	case *ast.PositionExpr:
		return q.extractSourceColumnSetFromExpressionList([]ast.ExprNode{node.Substr, node.Str})
	default:
		// Literals, variable references, default values, keyword arguments and
		// the like carry no column lineage.
	}
	return analysis.ColumnSet{}, nil
}

// windowExprs returns the PARTITION BY and ORDER BY expressions of a window,
// with those of the named windows it builds on (OVER w, OVER (w ORDER BY
// ...)), which decide its value as much as its own do.
func (q *querySpanExtractor) windowExprs(w *ast.WindowDef) []ast.ExprNode {
	var exprs []ast.ExprNode
	seen := map[*ast.WindowDef]bool{}
	for w != nil && !seen[w] {
		seen[w] = true
		exprs = append(exprs, w.PartitionBy...)
		for _, item := range w.OrderBy {
			if item != nil {
				exprs = append(exprs, item.Expr)
			}
		}
		ref := w.RefName
		w = nil
		for _, def := range q.windows {
			if def != nil && ref != "" && strings.EqualFold(def.Name, ref) {
				w = def
				if q.windowsRead != nil {
					q.windowsRead[def] = true
				}
				break
			}
		}
	}
	return exprs
}

// extractSubquerySourceColumnSet extracts the merged source columns of a
// query nested in an expression of the current SELECT.
func (q *querySpanExtractor) extractSubquerySourceColumnSet(selectStmt *ast.SelectStmt) (analysis.ColumnSet, error) {
	if selectStmt == nil {
		return analysis.ColumnSet{}, nil
	}
	tableSource, err := q.cloneWithScope(q.scopeForSubquery()).extractTableSourceFromNode(selectStmt)
	if err != nil {
		return analysis.ColumnSet{}, fmt.Errorf("failed to extract table source from subquery: %w", err)
	}
	sourceColumnSet := analysis.ColumnSet{}
	for _, field := range tableSource.GetQuerySpanResult() {
		sourceColumnSet, _ = mergeColumnSet(sourceColumnSet, field.SourceColumns)
	}
	return sourceColumnSet, nil
}

// cloneWithScope returns an extractor for a nested query that sees scope
// as its nearest enclosing SELECT. The nested query records its predicate
// columns into the same set.
func (q *querySpanExtractor) cloneWithScope(scope outerScope) *querySpanExtractor {
	outerScopes := slices.Clone(q.outerScopes)
	if len(scope.tables) > 0 || len(scope.items) > 0 {
		outerScopes = append(outerScopes, scope)
	}
	return &querySpanExtractor{
		defaultDatabase:     q.defaultDatabase,
		statement:           q.statement,
		metaCache:           q.metaCache,
		catalog:             q.catalog,
		ctes:                q.ctes,
		outerScopes:         outerScopes,
		outputInCondition:   q.inCondition || q.outputInCondition,
		predicateColumns:    q.predicateColumns,
		ctePredicateColumns: q.ctePredicateColumns,
		accessTables:        q.accessTables,
		baseTableSources:    q.baseTableSources,
		viewResolutionStack: cloneViewResolutionStack(q.viewResolutionStack),
	}
}

func (q *querySpanExtractor) getAllTableColumnSources(databaseName, tableName string) ([]analysis.QuerySpanResult, bool) {
	for _, tables := range q.tableScopes() {
		for _, tableSource := range tables {
			if tableSourceMatches(tableSource, databaseName, tableName) {
				return tableSource.GetQuerySpanResult(), true
			}
		}
	}
	return nil, false
}

// getFieldColumnSource resolves a column reference: the current SELECT first,
// by the rules of the clause the reference is in, then each enclosing SELECT
// outward, its tables before the select list it exposes.
func (q *querySpanExtractor) getFieldColumnSource(databaseName, tableName, fieldName string) (analysis.ColumnSet, bool) {
	if sources, ok := q.resolveInCurrentSelect(databaseName, tableName, fieldName); ok {
		return sources, true
	}
	for i := len(q.outerScopes) - 1; i >= 0; i-- {
		scope := q.outerScopes[i]
		if sources, ok := q.findColumnInTables(scope.tables, databaseName, tableName, fieldName); ok {
			return sources, true
		}
		// TiDB qualifies a select item by the table it reads, so a qualified
		// name can mean one too; the span does not keep that table, so any
		// qualifier matches.
		if sources, ok := selectItemsNamed(scope.items, fieldName); ok {
			return sources, true
		}
	}
	return analysis.ColumnSet{}, false
}

func (*querySpanExtractor) findColumnInTables(tables []tableSource, databaseName, tableName, fieldName string) (analysis.ColumnSet, bool) {
	if field, ok := findFieldInTables(tables, databaseName, tableName, fieldName); ok {
		return field.SourceColumns, true
	}
	return analysis.ColumnSet{}, false
}

// findFieldInTables searches tables first to last, so a USING or NATURAL
// column resolves to the first table's column before the join's merged one.
func findFieldInTables(tables []tableSource, databaseName, tableName, fieldName string) (analysis.QuerySpanResult, bool) {
	for _, tableSource := range tables {
		if !tableSourceMatches(tableSource, databaseName, tableName) {
			continue
		}
		if field, ok := querySpanResultNamed(tableSource.GetQuerySpanResult(), fieldName); ok {
			return field, true
		}
	}
	return analysis.QuerySpanResult{}, false
}

// tableScopes returns the table sources a name can resolve to, nearest first.
func (q *querySpanExtractor) tableScopes() [][]tableSource {
	scopes := [][]tableSource{q.tableSourcesFrom}
	for i := len(q.outerScopes) - 1; i >= 0; i-- {
		scopes = append(scopes, q.outerScopes[i].tables)
	}
	return scopes
}

// tableSourceMatches reports whether a reference qualified by databaseName and
// tableName can name tableSource. TiDB compares names without case.
func tableSourceMatches(tableSource tableSource, databaseName, tableName string) bool {
	if databaseName != "" && !strings.EqualFold(databaseName, tableSource.GetDatabaseName()) {
		return false
	}
	return tableName == "" || strings.EqualFold(tableName, tableSource.GetTableName())
}

// isRowIDReference reports whether an unresolved column reference is the row
// handle. Every table source it can bind to must be built from base tables,
// where TiDB rejects this name for a real column (ERROR 1166). A view or
// subquery can own one that cached metadata lacks, and only the not-found
// error triggers the resync that finds it.
func (q *querySpanExtractor) isRowIDReference(databaseName, tableName, fieldName string) bool {
	if !strings.EqualFold(fieldName, rowIDColumnName) {
		return false
	}
	candidates := q.candidateTableSources(databaseName, tableName)
	for _, tableSource := range candidates {
		if !q.isBaseTableSource(tableSource) {
			return false
		}
	}
	return len(candidates) > 0
}

func (q *querySpanExtractor) isBaseTableSource(tableSource tableSource) bool {
	if _, ok := tableSource.(*physicalTable); ok {
		return true
	}
	return q.baseTableSources[tableSource]
}

// candidateTableSources returns the table sources a column reference with the
// given qualifiers can bind to, in resolution order.
func (q *querySpanExtractor) candidateTableSources(databaseName, tableName string) []tableSource {
	var candidates []tableSource
	for _, tables := range q.tableScopes() {
		for _, tableSource := range tables {
			if tableSourceMatches(tableSource, databaseName, tableName) {
				candidates = append(candidates, tableSource)
			}
		}
	}
	return candidates
}

func (q *querySpanExtractor) extractTableSource(tableExpr ast.TableExpr) (tableSource, error) {
	switch t := tableExpr.(type) {
	case nil:
		return nil, nil
	case *ast.TableRef:
		tableSource, err := q.findTableSchema(t.Schema, t.Name)
		if err != nil {
			return nil, err
		}
		if t.Alias == "" {
			return tableSource, nil
		}
		aliased := &pseudoTable{Name: t.Alias, Database: tableSource.GetDatabaseName(), Columns: tableSource.GetQuerySpanResult()}
		if q.isBaseTableSource(tableSource) {
			q.baseTableSources[aliased] = true
		}
		return aliased, nil
	case *ast.SubqueryExpr:
		return q.extractDerivedTable(t)
	case *ast.JoinClause:
		return q.extractJoin(t)
	default:
		return nil, fmt.Errorf("unsupported table source %T", tableExpr)
	}
}

func (q *querySpanExtractor) extractDerivedTable(node *ast.SubqueryExpr) (tableSource, error) {
	// A derived table sees the queries enclosing its SELECT, not the FROM
	// clause it sits in: TiDB has no LATERAL.
	tableSource, err := q.cloneWithScope(outerScope{}).extractTableSourceFromNode(node.Select)
	if err != nil {
		return nil, err
	}
	results := cloneQuerySpanResults(tableSource.GetQuerySpanResult())
	if len(node.Columns) > 0 {
		if len(node.Columns) != len(results) {
			return nil, fmt.Errorf("derived table column list length %d doesn't match result column length %d", len(node.Columns), len(results))
		}
		for i := range node.Columns {
			results[i].Name = strings.ToLower(node.Columns[i])
		}
	}
	name := node.Alias
	if name == "" {
		name = tableSource.GetTableName()
	}
	return &pseudoTable{Name: name, Columns: results}, nil
}

func (q *querySpanExtractor) extractJoin(node *ast.JoinClause) (tableSource, error) {
	leftTableSource, err := q.extractTableSource(node.Left)
	if err != nil {
		return nil, fmt.Errorf("failed to extract table source from left table: %w", err)
	}
	if leftTableSource != nil {
		q.tableSourcesFrom = append(q.tableSourcesFrom, leftTableSource)
	}
	rightTableSource, err := q.extractTableSource(node.Right)
	if err != nil {
		return nil, fmt.Errorf("failed to extract table source from right table: %w", err)
	}
	if rightTableSource == nil {
		return leftTableSource, nil
	}
	q.tableSourcesFrom = append(q.tableSourcesFrom, rightTableSource)
	if on, ok := node.Condition.(*ast.OnCondition); ok && on != nil {
		q.collectConditionColumns(on.Expr)
	}
	if leftTableSource != nil {
		// USING and NATURAL compare the joined columns of both sides.
		for _, name := range joinedColumnNames(node, leftTableSource, rightTableSource) {
			q.recordJoinedColumn(leftTableSource, name)
			q.recordJoinedColumn(rightTableSource, name)
		}
	}
	joined := q.mergeJoinTableSource(node, leftTableSource, rightTableSource)
	if leftTableSource != nil && q.isBaseTableSource(leftTableSource) && q.isBaseTableSource(rightTableSource) {
		q.baseTableSources[joined] = true
	}
	return joined, nil
}

// mergeJoinTableSource returns the columns a join exposes, in the order TiDB
// returns them. A column merged by USING or NATURAL carries both sides'
// sources, as in matched rows both sides hold its value. Merged columns come
// first, in the order of the join's first table, then that table's other
// columns, then the other table's. The first table is the right one for
// NATURAL RIGHT JOIN and RIGHT JOIN ... USING, but not for RIGHT JOIN ... ON.
func (*querySpanExtractor) mergeJoinTableSource(node *ast.JoinClause, leftTableSource, rightTableSource tableSource) *pseudoTable {
	first, second := leftTableSource.GetQuerySpanResult(), rightTableSource.GetQuerySpanResult()
	// Column names in TiDB are case insensitive.
	joined := make(map[string]bool)
	for _, name := range joinedColumnNames(node, leftTableSource, rightTableSource) {
		joined[strings.ToLower(name)] = true
	}
	if node.Type == ast.JoinNaturalRight || node.Type == ast.JoinRight && len(joined) > 0 {
		first, second = second, first
	}
	result := new(pseudoTable)
	for _, field := range first {
		if !joined[strings.ToLower(field.Name)] {
			continue
		}
		for _, other := range second {
			if strings.EqualFold(other.Name, field.Name) {
				field.SourceColumns, _ = mergeColumnSet(field.SourceColumns, other.SourceColumns)
				break
			}
		}
		result.Columns = append(result.Columns, field)
	}
	for _, side := range [][]analysis.QuerySpanResult{first, second} {
		for _, field := range side {
			if !joined[strings.ToLower(field.Name)] {
				result.Columns = append(result.Columns, field)
			}
		}
	}
	return result
}

// joinedColumnNames returns the columns a join merges: the USING list, or for
// a NATURAL join every column name both sides share.
func joinedColumnNames(node *ast.JoinClause, leftTableSource, rightTableSource tableSource) []string {
	switch node.Type {
	case ast.JoinNatural, ast.JoinNaturalLeft, ast.JoinNaturalRight:
		var names []string
		second := rightTableSource.GetQuerySpanResult()
		for _, field := range leftTableSource.GetQuerySpanResult() {
			if _, ok := querySpanResultNamed(second, field.Name); ok {
				names = append(names, field.Name)
			}
		}
		return names
	default:
		if usingCondition, ok := node.Condition.(*ast.UsingCondition); ok && usingCondition != nil {
			return usingCondition.Columns
		}
		return nil
	}
}

func (q *querySpanExtractor) findTableSchema(databaseName string, tableName string) (tableSource, error) {
	// Each CTE name in one WITH clause must be unique, but we can use the same
	// name in a different-level CTE, so we loop in reverse to use the closest.
	if databaseName == "" {
		for i := len(q.ctes) - 1; i >= 0; i-- {
			cte := q.ctes[i]
			// TiDB fixes lower_case_table_names at 2, so `FROM c` reads CTE `C`
			// even when a base table `c` exists.
			if strings.EqualFold(cte.Name, tableName) {
				mergeSourceColumnSetInto(q.predicateColumns, q.ctePredicateColumns[cte])
				return cte, nil
			}
		}
	}

	if databaseName == "" {
		databaseName = q.defaultDatabase
	}

	dbMetadata, err := q.getDatabaseMetadata(databaseName)
	if err != nil {
		return nil, fmt.Errorf("failed to get database metadata for %q: %w", databaseName, err)
	}
	if dbMetadata == nil {
		return nil, &analysis.ResourceNotFoundError{
			Database: &databaseName,
		}
	}
	emptySchema := ""
	if !dbMetadata.HasSchema() {
		return nil, &analysis.ResourceNotFoundError{
			Database: &databaseName,
			Schema:   &emptySchema,
		}
	}
	lowerTableName := strings.ToLower(tableName)
	for _, table := range dbMetadata.ListTableNames() {
		if lowerTableName == strings.ToLower(table) {
			var columns []string
			tableMeta := dbMetadata.GetTable(table)
			if tableMeta != nil {
				for _, column := range tableMeta.GetColumns() {
					columns = append(columns, column.Name)
				}
				return &physicalTable{
					Database: dbMetadata.Name(),
					Name:     tableMeta.Name,
					Columns:  columns,
				}, nil
			}
		}
	}

	for _, view := range dbMetadata.ListViewNames() {
		if lowerTableName == strings.ToLower(view) {
			viewMeta := dbMetadata.GetView(view)
			if viewMeta != nil {
				columns, err := q.getColumnsForView(dbMetadata.Name(), viewMeta.Name, viewMeta.Definition)
				if err != nil {
					return nil, err
				}
				// A view's columns take the names it stores, which a column
				// list gives and its definition need not.
				if stored := viewMeta.GetColumns(); len(stored) == len(columns) {
					renamed := make([]analysis.QuerySpanResult, len(columns))
					for i, column := range columns {
						column.Name = stored[i].Name
						renamed[i] = column
					}
					columns = renamed
				}
				return &physicalView{
					Database: dbMetadata.Name(),
					Name:     viewMeta.Name,
					Columns:  columns,
				}, nil
			}
		}
	}

	return nil, &analysis.ResourceNotFoundError{
		Database: &databaseName,
		Schema:   &emptySchema,
		Table:    &tableName,
	}
}

func (q *querySpanExtractor) getColumnsForView(databaseName, viewName, definition string) ([]analysis.QuerySpanResult, error) {
	key := viewResolutionKey(databaseName, viewName)
	if q.viewResolutionStack[key] {
		return nil, fmt.Errorf("cyclic view reference detected while resolving %q", viewName)
	}
	// A view's definition resolves in the view's database.
	newQ := newQuerySpanExtractor(databaseName, q.catalog)
	newQ.viewResolutionStack = cloneViewResolutionStack(q.viewResolutionStack)
	newQ.viewResolutionStack[key] = true
	span, err := newQ.getQuerySpan(definition)
	if err != nil {
		return nil, fmt.Errorf("failed to get columns for view %q: %w", viewName, err)
	}
	if span.NotFoundError != nil {
		return nil, span.NotFoundError
	}
	return span.Results, nil
}

func viewResolutionKey(databaseName, viewName string) string {
	return databaseName + "\x00" + viewName
}

func cloneViewResolutionStack(in map[string]bool) map[string]bool {
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func cloneQuerySpanResults(results []analysis.QuerySpanResult) []analysis.QuerySpanResult {
	clone := make([]analysis.QuerySpanResult, len(results))
	copy(clone, results)
	return clone
}

func (q *querySpanExtractor) getDatabaseMetadata(databaseName string) (Database, error) {
	if meta, ok := q.metaCache[databaseName]; ok {
		return meta, nil
	}
	if q.catalog.GetDatabase == nil {
		return nil, errors.New("the catalog cannot look databases up")
	}
	meta, err := q.catalog.GetDatabase(databaseName)
	if err != nil {
		return nil, err
	}
	q.metaCache[databaseName] = meta
	return meta, nil
}

func (q *querySpanExtractor) extractSetOp(node *ast.SelectStmt) (tableSource, error) {
	if node == nil || node.SetOp == ast.SetOpNone {
		return q.extractSelect(node)
	}
	left, err := q.extractSelect(node.Left)
	if err != nil {
		return nil, err
	}
	right, err := q.extractSelect(node.Right)
	if err != nil {
		return nil, err
	}
	merged, err := mergeTableSource(left, right)
	if err != nil {
		return nil, err
	}
	// INTERSECT and EXCEPT keep a row by whether the other branch has it, so
	// both branches' output decides which rows come back.
	if node.SetOp == ast.SetOpIntersect || node.SetOp == ast.SetOpExcept {
		for _, column := range merged.GetQuerySpanResult() {
			mergeSourceColumnSetInto(q.predicateColumns, column.SourceColumns)
		}
	}
	return merged, nil
}

func mergeTableSource(left, right tableSource) (tableSource, error) {
	leftSpanResult, rightSpanResult := left.GetQuerySpanResult(), right.GetQuerySpanResult()

	if len(leftSpanResult) != len(rightSpanResult) {
		return nil, fmt.Errorf("left table source has %d columns, but right table source has %d columns", len(leftSpanResult), len(rightSpanResult))
	}

	var result []analysis.QuerySpanResult
	for i, leftResult := range leftSpanResult {
		rightResult := rightSpanResult[i]
		newResourceColumns, _ := mergeColumnSet(leftResult.SourceColumns, rightResult.SourceColumns)
		result = append(result, analysis.QuerySpanResult{
			Name:          leftResult.Name,
			SourceColumns: newResourceColumns,
			IsPlainField:  leftResult.IsPlainField && rightResult.IsPlainField,
		})
	}
	return &pseudoTable{
		Name:    "",
		Columns: result,
	}, nil
}
