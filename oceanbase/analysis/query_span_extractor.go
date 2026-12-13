package analysis

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/oceanbase/parser"
)

type querySpanExtractor struct {
	defaultDatabase string
	// use is the database a USE statement switches the session to.
	use string

	catalog Catalog

	ignoreCaseSensitive bool

	// ctes records common table expressions visible to the current select scope.
	ctes []*pseudoTable

	// windows is the WINDOW clause of the current SELECT, which OVER w
	// names.
	windows []*ast.WindowDef
	// windowSources holds the columns each window of the current SELECT reads,
	// so a named window is extracted once however many functions name it.
	windowSources map[*ast.WindowDef]analysis.ColumnSet

	// outerScopes holds enclosing select scopes (outermost first, innermost last)
	// with their table sources and active lambda parameter bindings.
	outerScopes []outerScope

	// tableSourceFrom is the set of table sources visible from the current FROM clause.
	tableSourceFrom []tableSource

	// priorTableInFrom resolves lateral expressions in FROM against preceding FROM items.
	priorTableInFrom []tableSource

	// lambdaParams holds lowered parameter names bound by enclosing LambdaExprs in
	// the current select scope.
	lambdaParams map[string]bool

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
	// reads the CTE; a CTE no query reads decides no row.
	ctePredicateColumns map[*pseudoTable]analysis.ColumnSet
	// accessTables are the tables the statement reads, for the name fallback.
	accessTables analysis.ColumnSet

	viewResolutionStack map[string]bool
	// source is the original SQL text, used to slice expression names via Loc.
	source string
}

func newQuerySpanExtractor(defaultDatabase string, catalog Catalog, ignoreCaseSensitive bool) *querySpanExtractor {
	return &querySpanExtractor{
		defaultDatabase:     defaultDatabase,
		catalog:             catalog,
		ignoreCaseSensitive: ignoreCaseSensitive,
		predicateColumns:    make(analysis.ColumnSet),
		ctePredicateColumns: make(map[*pseudoTable]analysis.ColumnSet),
	}
}

type joinType int

const (
	join joinType = iota
	innerJoin
	crossJoin
	straightJoin
	leftOuterJoin
	rightOuterJoin
	naturalInnerJoin
	naturalLeftOuterJoin
	naturalRightOuterJoin
	fullOuterJoin
	naturalFullOuterJoin
)

// joinTableSources returns the columns a join exposes, in the order MySQL
// returns them. A column merged by USING or NATURAL is COALESCE(left, right),
// and in matched rows both sides hold its value, so it carries both sides'
// sources. Merged columns come first, in the order of the join's first table
// (the right one for RIGHT JOIN), then that table's other columns, then the
// other table's.
func joinTableSources(l, r tableSource, tp joinType, using []string) tableSource {
	switch tp {
	case join, innerJoin, crossJoin, straightJoin, leftOuterJoin, rightOuterJoin,
		naturalInnerJoin, naturalLeftOuterJoin, naturalRightOuterJoin,
		fullOuterJoin, naturalFullOuterJoin:
	default:
		return nil
	}
	first, second := l.GetQuerySpanResult(), r.GetQuerySpanResult()
	names := joinedColumnNames(l, r, tp, using)
	if len(names) == 0 {
		return &pseudoTable{Columns: append(append([]analysis.QuerySpanResult{}, first...), second...)}
	}
	if tp == rightOuterJoin || tp == naturalRightOuterJoin {
		first, second = second, first
	}
	isFullJoin := tp == fullOuterJoin || tp == naturalFullOuterJoin
	joined := make(map[string]bool)
	for _, name := range names {
		joined[strings.ToLower(name)] = true
	}
	firstUnk, firstIsUnk := l.(*unknownColumnsTable)
	secondUnk, secondIsUnk := r.(*unknownColumnsTable)
	if tp == rightOuterJoin || tp == naturalRightOuterJoin {
		firstUnk, firstIsUnk, secondUnk, secondIsUnk = secondUnk, secondIsUnk, firstUnk, firstIsUnk
	}
	var columns []analysis.QuerySpanResult
	emittedJoined := make(map[string]bool, len(names))
	for _, field := range first {
		lower := strings.ToLower(field.Name)
		if !joined[lower] {
			continue
		}
		emittedJoined[lower] = true
		if other, ok := querySpanResultNamed(second, field.Name); ok {
			field.SourceColumns, _ = mergeColumnSet(field.SourceColumns, other.SourceColumns)
		} else if secondIsUnk && len(secondUnk.SourceColumns) > 0 {
			field.SourceColumns, _ = mergeColumnSet(field.SourceColumns, secondUnk.SourceColumns)
		}
		if isFullJoin {
			field.IsPlainField = false
		}
		columns = append(columns, field)
	}
	// If the first side is an unknown-columns source (remote/external/collection), still
	// expose the USING columns known from the second side at the leading position.
	for _, field := range second {
		lower := strings.ToLower(field.Name)
		if joined[lower] && !emittedJoined[lower] {
			if firstIsUnk && len(firstUnk.SourceColumns) > 0 {
				field.SourceColumns, _ = mergeColumnSet(field.SourceColumns, firstUnk.SourceColumns)
			}
			field.IsPlainField = false
			columns = append(columns, field)
		}
	}
	for _, side := range [][]analysis.QuerySpanResult{first, second} {
		for _, field := range side {
			if !joined[strings.ToLower(field.Name)] {
				columns = append(columns, field)
			}
		}
	}
	return &pseudoTable{
		Columns: columns,
	}
}

// joinedColumnNames returns the columns a join merges: the USING list, or for
// a NATURAL join every column name both sides share.
func joinedColumnNames(l, r tableSource, tp joinType, using []string) []string {
	switch tp {
	case naturalInnerJoin, naturalLeftOuterJoin, naturalRightOuterJoin, naturalFullOuterJoin:
		var names []string
		rightColumns := r.GetQuerySpanResult()
		for _, field := range l.GetQuerySpanResult() {
			if _, ok := querySpanResultNamed(rightColumns, field.Name); ok {
				names = append(names, field.Name)
			}
		}
		return names
	default:
		return using
	}
}

func querySpanResultNamed(results []analysis.QuerySpanResult, name string) (analysis.QuerySpanResult, bool) {
	for _, result := range results {
		if strings.EqualFold(result.Name, name) {
			return result, true
		}
	}
	return analysis.QuerySpanResult{}, false
}

func (q *querySpanExtractor) matchesSourceQualifiers(catalogName, databaseName, tableName string, tableSource tableSource) bool {
	if tableSource.HasAlias() {
		// An aliased relation takes no catalog, and only the database of
		// the table or view it names: OceanBase resolves db.alias.column,
		// and stores a view over a view in that form.
		if catalogName != "" {
			return false
		}
		if databaseName != "" {
			db := tableSource.GetDatabaseName()
			if db == "" || (databaseName != db && !(q.ignoreCaseSensitive && strings.EqualFold(databaseName, db))) {
				return false
			}
		}
		if tableName == "" {
			return true
		}
		if q.ignoreCaseSensitive {
			return strings.EqualFold(tableName, tableSource.GetEffectiveName())
		}
		return tableName == tableSource.GetEffectiveName()
	}
	if catalogName != "" && !strings.EqualFold(catalogName, tableSource.GetCatalogName()) {
		return false
	}
	if q.ignoreCaseSensitive {
		if databaseName != "" && !strings.EqualFold(databaseName, tableSource.GetDatabaseName()) {
			return false
		}
		if tableName != "" && !strings.EqualFold(tableName, tableSource.GetTableName()) {
			return false
		}
	} else {
		if databaseName != "" && databaseName != tableSource.GetDatabaseName() {
			return false
		}
		if tableName != "" && tableName != tableSource.GetTableName() {
			return false
		}
	}
	return true
}

func (q *querySpanExtractor) getAllTableColumnSources(catalogName, databaseName, tableName string) ([]analysis.QuerySpanResult, bool) {
	findInTableSource := func(tableSource tableSource, wantUnknown bool, localUnknownOnly bool) ([]analysis.QuerySpanResult, bool) {
		unk, isUnknown := tableSource.(*unknownColumnsTable)
		if isUnknown != wantUnknown {
			return nil, false
		}
		if isUnknown && localUnknownOnly && !unk.Local {
			return nil, false
		}
		if !q.matchesSourceQualifiers(catalogName, databaseName, tableName, tableSource) {
			return nil, false
		}
		return tableSource.GetQuerySpanResult(), true
	}

	for _, wantUnknown := range []bool{false, true} {
		for i := len(q.tableSourceFrom) - 1; i >= 0; i-- {
			if querySpanResult, ok := findInTableSource(q.tableSourceFrom[i], wantUnknown, true); ok {
				return querySpanResult, true
			}
		}
	}
	for sIdx := len(q.outerScopes) - 1; sIdx >= 0; sIdx-- {
		sources := q.outerScopes[sIdx].tables
		for _, wantUnknown := range []bool{false, true} {
			for i := len(sources) - 1; i >= 0; i-- {
				if querySpanResult, ok := findInTableSource(sources[i], wantUnknown, true); ok {
					return querySpanResult, true
				}
			}
		}
	}
	for i := len(q.tableSourceFrom) - 1; i >= 0; i-- {
		if querySpanResult, ok := findInTableSource(q.tableSourceFrom[i], true, false); ok {
			return querySpanResult, true
		}
	}
	for sIdx := len(q.outerScopes) - 1; sIdx >= 0; sIdx-- {
		sources := q.outerScopes[sIdx].tables
		for i := len(sources) - 1; i >= 0; i-- {
			if querySpanResult, ok := findInTableSource(sources[i], true, false); ok {
				return querySpanResult, true
			}
		}
	}
	return nil, false
}

// getFieldColumnSource resolves a column reference as OceanBase does: the
// current SELECT first, by the rules of the clause the reference is in, then
// each enclosing SELECT outward, its tables before the select list it
// exposes. A lambda parameter is no column, and remote and external
// relations, whose columns are unknown, are tried only after every known
// one.
func (q *querySpanExtractor) getFieldColumnSource(catalogName, databaseName, tableName, fieldName string) (analysis.QuerySpanResult, error) {
	unqualified := catalogName == "" && databaseName == "" && tableName == ""
	lowerField := strings.ToLower(fieldName)
	if unqualified && q.lambdaParams[lowerField] {
		return analysis.QuerySpanResult{Name: fieldName, SourceColumns: analysis.ColumnSet{}}, nil
	}
	if source, ok := q.resolveInCurrentSelect(catalogName, databaseName, tableName, fieldName); ok {
		return source, nil
	}
	for i := len(q.outerScopes) - 1; i >= 0; i-- {
		scope := q.outerScopes[i]
		if unqualified && scope.lambdaParams[lowerField] {
			return analysis.QuerySpanResult{Name: fieldName, SourceColumns: analysis.ColumnSet{}}, nil
		}
		if unqualified && scope.having && !q.inAggregate {
			if group := groupByColumnNamed(scope.groupBy, fieldName); group != nil {
				if source, ok := q.findColumnInTables(scope.tables, group.Catalog, group.Schema, group.Table, fieldName); ok {
					return source, nil
				}
			}
			if source, ok := selectItemsNamed(scope.items, fieldName); ok {
				return source, nil
			}
		}
		if source, ok := q.findColumnInTables(scope.tables, catalogName, databaseName, tableName, fieldName); ok {
			return source, nil
		}
		if unqualified {
			if source, ok := selectItemsNamed(scope.items, fieldName); ok {
				return source, nil
			}
		}
	}
	for _, tables := range q.tableScopes() {
		for i := len(tables) - 1; i >= 0; i-- {
			if source, ok := q.columnOfTable(tables[i], true, false, catalogName, databaseName, tableName, fieldName); ok {
				return source, nil
			}
		}
	}

	return analysis.QuerySpanResult{}, &analysis.ResourceNotFoundError{
		Database: &databaseName,
		Table:    &tableName,
		Column:   &fieldName,
	}
}

// tableScopes returns the table sources a name can resolve to, nearest first.
func (q *querySpanExtractor) tableScopes() [][]tableSource {
	scopes := [][]tableSource{q.tableSourceFrom, q.priorTableInFrom}
	for i := len(q.outerScopes) - 1; i >= 0; i-- {
		scopes = append(scopes, q.outerScopes[i].tables)
	}
	return scopes
}

// findColumnInTables searches tables last to first, so a join's merged
// columns, appended after its operands, win for an unqualified name. Known
// relations come before local table functions and collections, whose
// columns are unknown; remote and external relations are not searched.
func (q *querySpanExtractor) findColumnInTables(tables []tableSource, catalogName, databaseName, tableName, fieldName string) (analysis.QuerySpanResult, bool) {
	for _, wantUnknown := range []bool{false, true} {
		for i := len(tables) - 1; i >= 0; i-- {
			if source, ok := q.columnOfTable(tables[i], wantUnknown, true, catalogName, databaseName, tableName, fieldName); ok {
				return source, true
			}
		}
	}
	return analysis.QuerySpanResult{}, false
}

// columnOfTable resolves fieldName in table when the reference's qualifiers
// name it. A relation whose columns are unknown resolves every name, to the
// columns its arguments read; wantUnknown selects those relations, and
// localOnly leaves out the remote and external ones among them.
func (q *querySpanExtractor) columnOfTable(table tableSource, wantUnknown, localOnly bool, catalogName, databaseName, tableName, fieldName string) (analysis.QuerySpanResult, bool) {
	unk, isUnknown := table.(*unknownColumnsTable)
	if isUnknown != wantUnknown {
		return analysis.QuerySpanResult{}, false
	}
	if isUnknown && localOnly && !unk.Local {
		return analysis.QuerySpanResult{}, false
	}
	if !q.matchesSourceQualifiers(catalogName, databaseName, tableName, table) {
		return analysis.QuerySpanResult{}, false
	}
	if isUnknown {
		sources, _ := mergeColumnSet(analysis.ColumnSet{}, unk.SourceColumns)
		return analysis.QuerySpanResult{Name: fieldName, SourceColumns: sources}, true
	}
	for _, column := range table.GetQuerySpanResult() {
		if strings.EqualFold(column.Name, fieldName) {
			return column, true
		}
	}
	return analysis.QuerySpanResult{}, false
}

func (q *querySpanExtractor) findTableSchema(databaseName, tableName string) (tableSource, error) {
	if databaseName == "" {
		for i := len(q.ctes) - 1; i >= 0; i-- {
			table := q.ctes[i]
			if table.Name == tableName {
				mergeSourceColumnSetInto(q.predicateColumns, q.ctePredicateColumns[table])
				return table, nil
			}
		}
	}

	if databaseName == "" {
		databaseName = q.defaultDatabase
	}

	var dbMetadata database
	allDatabaseNames, err := q.catalog.ListDatabaseNames()
	if err != nil {
		return nil, fmt.Errorf("failed to list databases: %w", err)
	}
	if q.ignoreCaseSensitive {
		for _, db := range allDatabaseNames {
			if strings.EqualFold(db, databaseName) {
				dbMetadata, err = q.catalog.GetDatabase(db)
				if err != nil {
					return nil, fmt.Errorf("failed to get database metadata for database %q: %w", db, err)
				}
				break
			}
		}
	} else {
		for _, db := range allDatabaseNames {
			if db == databaseName {
				dbMetadata, err = q.catalog.GetDatabase(db)
				if err != nil {
					return nil, fmt.Errorf("failed to get database metadata for database %q: %w", db, err)
				}
				break
			}
		}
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

	var tableSchema *metadata.TableMetadata
	if q.ignoreCaseSensitive {
		for _, table := range dbMetadata.ListTableNames() {
			if strings.EqualFold(table, tableName) {
				tableSchema = dbMetadata.GetTable(table)
				break
			}
		}
	} else {
		tableSchema = dbMetadata.GetTable(tableName)
	}
	if tableSchema != nil {
		columnNames := make([]string, 0, len(tableSchema.GetColumns()))
		for _, column := range tableSchema.GetColumns() {
			columnNames = append(columnNames, column.Name)
		}
		return &physicalTable{
			Name:     tableSchema.Name,
			Schema:   emptySchema,
			Database: dbMetadata.Name(),
			Columns:  columnNames,
		}, nil
	}

	var viewSchema *metadata.ViewMetadata
	if q.ignoreCaseSensitive {
		for _, view := range dbMetadata.ListViewNames() {
			if strings.EqualFold(view, tableName) {
				viewSchema = dbMetadata.GetView(view)
				break
			}
		}
	} else {
		viewSchema = dbMetadata.GetView(tableName)
	}
	if viewSchema != nil {
		columns, err := q.getColumnsForView(dbMetadata.Name(), viewSchema.Name, viewSchema.Definition)
		if err != nil {
			return nil, fmt.Errorf("failed to get columns for view %q: %w", tableName, err)
		}
		// A view's columns take the names it stores, which a column list
		// (CREATE VIEW v (a, b) AS ...) sets apart from its definition's.
		if stored := viewSchema.GetColumns(); len(stored) == len(columns) {
			renamed := make([]analysis.QuerySpanResult, len(columns))
			for i, column := range columns {
				column.Name = stored[i].Name
				renamed[i] = column
			}
			columns = renamed
		}
		return &physicalView{
			Name:     viewSchema.Name,
			Schema:   emptySchema,
			Database: dbMetadata.Name(),
			Columns:  columns,
		}, nil
	}

	return nil, &analysis.ResourceNotFoundError{
		Database: &databaseName,
		Schema:   &emptySchema,
		Table:    &tableName,
	}
}

func (q *querySpanExtractor) getColumnsForView(databaseName, viewName, definition string) ([]analysis.QuerySpanResult, error) {
	key := mysqlViewResolutionKey(databaseName, viewName)
	if q.viewResolutionStack[key] {
		return nil, fmt.Errorf("cyclic view reference detected while resolving %q", viewName)
	}

	// A view's definition resolves in the view's database, not the session's.
	newQ := newQuerySpanExtractor(databaseName, q.catalog, q.ignoreCaseSensitive)
	newQ.viewResolutionStack = cloneViewResolutionStack(q.viewResolutionStack)
	newQ.viewResolutionStack[key] = true
	span, err := newQ.getQuerySpan(definition)
	if err != nil {
		return nil, fmt.Errorf("failed to get query span for view: %w", err)
	}
	if span.NotFoundError != nil {
		return nil, span.NotFoundError
	}
	return span.Results, nil
}

func mysqlViewResolutionKey(databaseName, viewName string) string {
	return databaseName + "\x00" + viewName
}

func cloneViewResolutionStack(in map[string]bool) map[string]bool {
	out := make(map[string]bool, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func isMixedQuery(m analysis.ColumnSet, ignoreCaseSensitive bool) (bool, bool) {
	hasSystem, hasUser := false, false
	for table := range m {
		if isSystemResource(table, ignoreCaseSensitive) {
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

var reservedSystemDatabases = map[string]bool{
	"information_schema": true,
	"performance_schema": true,
}

var onDiskSystemDatabases = map[string]bool{
	"mysql": true,
}

func isSystemResource(resource analysis.ColumnResource, ignoreCaseSensitive bool) bool {
	if reservedSystemDatabases[strings.ToLower(resource.Database)] {
		return true
	}
	database := resource.Database
	if ignoreCaseSensitive {
		database = strings.ToLower(database)
	}
	return onDiskSystemDatabases[database]
}

// getQuerySpan resolves one statement; view definitions recurse through it.
func (q *querySpanExtractor) getQuerySpan(statement string) (*analysis.ResolvedSpan, error) {
	q.source = statement

	stmts, err := parser.Parse(statement)
	if err != nil {
		return nil, err
	}
	if stmts == nil || len(stmts.Items) == 0 {
		return &analysis.ResolvedSpan{
			Type:             analysis.Select,
			SourceColumns:    analysis.ColumnSet{},
			Results:          []analysis.QuerySpanResult{},
			PredicateColumns: analysis.ColumnSet{},
		}, nil
	}
	if len(stmts.Items) != 1 {
		return nil, fmt.Errorf("expected exactly 1 statement, got %d", len(stmts.Items))
	}

	root := stmts.Items[0]
	if use, ok := root.(*ast.UseStmt); ok && use.Catalog == "" {
		q.use = use.Database
	}
	accessTables := q.storedNames(collectAccessTables(root, q.defaultDatabase))
	allSystems, mixed := isMixedQuery(accessTables, q.ignoreCaseSensitive)
	if mixed {
		return nil, ErrMixUserSystemTables
	}

	queryType := classifyQueryType(root, allSystems, q.source)
	if allSystems {
		accessTables = analysis.ColumnSet{}
	}
	explain, isExplain := root.(*ast.ExplainStmt)
	explainAnalyze := isExplain && explain.Analyze

	var results []analysis.QuerySpanResult
	predicateColumns := analysis.ColumnSet{}
	var behindViews analysis.ColumnSet
	if queryType == analysis.Select {
		q.accessTables = accessTables
		behindViews = q.tablesBehindViews(accessTables)
		tableSource, err := q.extractSelectRoot(root)
		if err != nil {
			var resourceNotFound *analysis.ResourceNotFoundError
			if errors.As(err, &resourceNotFound) {
				return &analysis.ResolvedSpan{
					Type:              analysis.Select,
					SourceColumns:     accessTables,
					TablesBehindViews: behindViews,
					Results:           []analysis.QuerySpanResult{},
					PredicateColumns:  q.predicateColumns,
					NotFoundError:     resourceNotFound,
				}, nil
			}
			return nil, err
		}
		results = tableSource.GetQuerySpanResult()
		predicateColumns = q.predicateColumns
	}
	return &analysis.ResolvedSpan{
		Type:              queryType,
		ExplainAnalyze:    explainAnalyze,
		SourceColumns:     accessTables,
		TablesBehindViews: behindViews,
		Results:           results,
		PredicateColumns:  predicateColumns,
	}, nil
}

// storedNames spells each table of tables as the catalog stores it, when
// names compare without case: OceanBase with lower_case_table_names set
// stores and checks shop.mixedcase for a query that writes `MixedCase`. A
// table the catalog lacks keeps the name it was written with.
func (q *querySpanExtractor) storedNames(tables analysis.ColumnSet) analysis.ColumnSet {
	if !q.ignoreCaseSensitive || q.catalog.ListDatabaseNames == nil || q.catalog.GetDatabase == nil {
		return tables
	}
	names, err := q.catalog.ListDatabaseNames()
	if err != nil {
		return tables
	}
	// stored returns the spelling of name in list: itself when the list
	// holds it, else the one entry that matches it without case.
	stored := func(list []string, name string) (string, bool) {
		folded := ""
		for _, n := range list {
			if n == name {
				return n, true
			}
			if strings.EqualFold(n, name) {
				if folded != "" {
					return "", false
				}
				folded = n
			}
		}
		return folded, folded != ""
	}
	out := make(analysis.ColumnSet, len(tables))
	for t := range tables {
		if db, ok := stored(names, t.Database); ok {
			database, err := q.catalog.GetDatabase(db)
			if err == nil && database != nil && database.HasSchema() {
				if table, ok := stored(append(database.ListTableNames(), database.ListViewNames()...), t.Table); ok {
					t.Database, t.Table = database.Name(), table
				}
			}
		}
		out[t] = true
	}
	return out
}

// tablesBehindViews returns the tables and views that the views among tables
// read, through views over views, as OceanBase's plan reads them, leaving out
// tables itself.
func (q *querySpanExtractor) tablesBehindViews(tables analysis.ColumnSet) analysis.ColumnSet {
	seen := make(analysis.ColumnSet, len(tables))
	behind := analysis.ColumnSet{}
	var queue []analysis.ColumnResource
	for t := range tables {
		seen[t] = true
		queue = append(queue, t)
	}
	for len(queue) > 0 {
		t := queue[0]
		queue = queue[1:]
		database, view := q.lookupView(t.Database, t.Table)
		if view == nil {
			continue
		}
		list, err := parser.Parse(view.Definition)
		if err != nil || list == nil || len(list.Items) != 1 {
			// The definition OceanBase stored always parses; a synced one that
			// does not names no further tables.
			continue
		}
		for read := range collectAccessTables(list.Items[0], database) {
			if !seen[read] {
				seen[read] = true
				behind[read] = true
				queue = append(queue, read)
			}
		}
	}
	return behind
}

// lookupView returns the view databaseName.name names, and its database as
// the catalog spells it, or nil when it is no view.
func (q *querySpanExtractor) lookupView(databaseName, name string) (string, *metadata.ViewMetadata) {
	if q.catalog.ListDatabaseNames == nil || q.catalog.GetDatabase == nil {
		return "", nil
	}
	names, err := q.catalog.ListDatabaseNames()
	if err != nil {
		return "", nil
	}
	for _, db := range names {
		if db != databaseName && !(q.ignoreCaseSensitive && strings.EqualFold(db, databaseName)) {
			continue
		}
		database, err := q.catalog.GetDatabase(db)
		if err != nil || database == nil || !database.HasSchema() {
			return "", nil
		}
		if q.ignoreCaseSensitive {
			for _, view := range database.ListViewNames() {
				if strings.EqualFold(view, name) {
					return database.Name(), database.GetView(view)
				}
			}
			return "", nil
		}
		return database.Name(), database.GetView(name)
	}
	return "", nil
}

func (q *querySpanExtractor) extractSelectRoot(root ast.Node) (*pseudoTable, error) {
	switch n := root.(type) {
	case *ast.SelectStmt:
		return q.extractSelectStmt(n)
	case *ast.ExplainStmt:
		return &pseudoTable{}, nil
	case *ast.TableStmt:
		return q.extractTableStmt(n)
	case *ast.ValuesStmt:
		return q.extractValuesStmt(n)
	default:
		return &pseudoTable{}, nil
	}
}

func (q *querySpanExtractor) extractSelectStmt(stmt *ast.SelectStmt) (*pseudoTable, error) {
	if stmt == nil {
		return &pseudoTable{}, nil
	}
	if stmt.Into != nil {
		return nil, errors.New("meet unsupported select statement with into")
	}

	originalTableSourceFrom := q.tableSourceFrom
	originalPriorLength := len(q.priorTableInFrom)
	originalCTELength := len(q.ctes)
	originalPosition := q.position()
	defer func() {
		q.tableSourceFrom = originalTableSourceFrom
		q.priorTableInFrom = q.priorTableInFrom[:originalPriorLength]
		q.ctes = q.ctes[:originalCTELength]
		q.setPosition(originalPosition)
	}()
	q.setPosition(selectPosition{})

	if err := q.processCTEs(stmt.CTEs); err != nil {
		return nil, err
	}
	var table *pseudoTable
	var err error
	switch {
	case stmt.ParenSource != nil:
		table, err = q.extractSelectStmt(stmt.ParenSource)
	case stmt.TableSource != nil:
		table, err = q.extractTableStmt(stmt.TableSource)
	case stmt.ValuesSource != nil:
		table, err = q.extractValuesStmt(stmt.ValuesSource)
	case stmt.SetOp != ast.SetOpNone:
		table, err = q.extractSetOp(stmt)
	default:
		return q.extractQuerySpecification(stmt)
	}
	if err != nil {
		return nil, err
	}
	// The ORDER BY and LIMIT written after a parenthesized query, a TABLE or
	// VALUES primary, or a set operation belong to the wrapper.
	q.selectItems = table.GetQuerySpanResult()
	q.collectTrailingClauses(stmt.OrderBy, stmt.Limit)
	return table, nil
}

// extractQuerySpecification extracts a SELECT ... FROM ... block,
// recording the columns its conditions read as it resolves each clause.
func (q *querySpanExtractor) extractQuerySpecification(stmt *ast.SelectStmt) (*pseudoTable, error) {
	q.clause = clauseFrom
	fromSources, err := q.extractTableSources(stmt.From)
	if err != nil {
		return nil, err
	}
	q.tableSourceFrom = append(q.tableSourceFrom, fromSources...)

	q.clause = clauseWhere
	q.collectConditionColumns(stmt.Where)

	q.clause = clauseSelectList
	q.windows = stmt.WindowClause
	q.windowSources = nil
	results, err := q.extractTargetList(stmt.TargetList, fromSources)
	if err != nil {
		return nil, err
	}
	q.selectItems = results

	// OceanBase GROUP BY items carry an optional ASC/DESC; span extraction
	// only cares about the expression each one groups on.
	q.groupBy = make([]ast.ExprNode, 0, len(stmt.GroupBy))
	for _, item := range stmt.GroupBy {
		if item != nil {
			q.groupBy = append(q.groupBy, item.Expr)
		}
	}
	q.clause = clauseGroupBy
	for _, item := range stmt.GroupBy {
		if item != nil {
			q.collectNestedQueryColumns(item.Expr)
		}
	}
	q.clause = clauseHaving
	q.collectConditionColumns(stmt.Having)
	q.clause = clauseOrderBy
	for _, window := range stmt.WindowClause {
		// A window a function named was extracted with the function.
		if _, ok := q.windowSources[window]; !ok {
			q.collectNestedQueryColumns(window)
		}
	}
	q.collectTrailingClauses(stmt.OrderBy, stmt.Limit)
	return &pseudoTable{
		Columns: results,
	}, nil
}

func (q *querySpanExtractor) extractTableStmt(stmt *ast.TableStmt) (*pseudoTable, error) {
	if stmt == nil || stmt.Table == nil {
		return &pseudoTable{}, nil
	}
	if stmt.Into != nil {
		return nil, errors.New("meet unsupported table statement with into")
	}
	if stmt.Table.Catalog != "" || stmt.Table.Dblink != "" {
		return &pseudoTable{}, nil
	}
	// A TABLE primary carries only its table; the ORDER BY and LIMIT after it
	// belong to the SelectStmt wrapper, which handles them.
	tableSource, err := q.findTableSchema(stmt.Table.Schema, stmt.Table.Name)
	if err != nil {
		return nil, err
	}
	q.selectItems = tableSource.GetQuerySpanResult()
	return &pseudoTable{Columns: tableSource.GetQuerySpanResult()}, nil
}

// extractValuesStmt merges every row into its column, since each row is
// returned.
func (q *querySpanExtractor) extractValuesStmt(stmt *ast.ValuesStmt) (*pseudoTable, error) {
	if stmt == nil || len(stmt.Rows) == 0 {
		return &pseudoTable{}, nil
	}
	// OceanBase names a VALUES column by its position. Every row is
	// returned, so each adds its sources to its column.
	var columns []analysis.QuerySpanResult
	for i, row := range stmt.Rows {
		for j, expr := range row {
			field, err := q.extractExpr(expr)
			if err != nil {
				return nil, err
			}
			if i == 0 {
				field.Name = fmt.Sprintf("column_%d", j)
				columns = append(columns, field)
				continue
			}
			if j < len(columns) {
				columns[j].SourceColumns, _ = mergeColumnSet(columns[j].SourceColumns, field.SourceColumns)
				columns[j].IsPlainField = columns[j].IsPlainField && field.IsPlainField
			}
		}
	}
	q.selectItems = columns
	// A VALUES primary carries only its rows; the SelectStmt wrapper holds any
	// trailing ORDER BY and LIMIT.
	return &pseudoTable{Columns: columns}, nil
}

func (q *querySpanExtractor) extractSetOp(stmt *ast.SelectStmt) (*pseudoTable, error) {
	if stmt == nil || stmt.SetOp == ast.SetOpNone {
		return q.extractSelectStmt(stmt)
	}
	left, err := q.extractSelectStmt(stmt.Left)
	if err != nil {
		return nil, err
	}
	right, err := q.extractSelectStmt(stmt.Right)
	if err != nil {
		return nil, err
	}
	leftResults := left.GetQuerySpanResult()
	rightResults := right.GetQuerySpanResult()
	if len(leftResults) != len(rightResults) {
		return nil, fmt.Errorf("MySQL UNION operator left has %d fields, right has %d fields", len(leftResults), len(rightResults))
	}
	// INTERSECT and EXCEPT keep a row by whether the other branch has it, so
	// both branches' output decides which rows come back.
	filters := stmt.SetOp == ast.SetOpIntersect || stmt.SetOp == ast.SetOpExcept
	results := make([]analysis.QuerySpanResult, 0, len(leftResults))
	for i := range leftResults {
		sourceColumns, _ := mergeColumnSet(leftResults[i].SourceColumns, rightResults[i].SourceColumns)
		if filters {
			mergeSourceColumnSetInto(q.predicateColumns, sourceColumns)
		}
		results = append(results, analysis.QuerySpanResult{
			Name:          leftResults[i].Name,
			SourceColumns: sourceColumns,
			IsPlainField:  leftResults[i].IsPlainField && rightResults[i].IsPlainField,
		})
	}
	return &pseudoTable{Columns: results}, nil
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
		if tableSource != nil {
			q.ctePredicateColumns[tableSource] = ctePredicateColumns
			q.ctes = append(q.ctes, tableSource)
		}
	}
	return nil
}

func (q *querySpanExtractor) extractCTE(cte *ast.CommonTableExpr) (*pseudoTable, error) {
	if cte == nil {
		return nil, nil
	}
	if cte.Recursive {
		return q.extractRecursiveCTE(cte)
	}
	return q.extractNonRecursiveCTE(cte)
}

func (q *querySpanExtractor) extractNonRecursiveCTE(cte *ast.CommonTableExpr) (*pseudoTable, error) {
	tableSource, err := q.extractSelectStmt(cte.Select)
	if err != nil {
		return nil, err
	}
	results := cloneQuerySpanResults(tableSource.GetQuerySpanResult())
	if len(cte.Columns) > 0 {
		if len(cte.Columns) != len(results) {
			return nil, fmt.Errorf("MySQL CTE column list should have the same length, but got %d and %d", len(cte.Columns), len(results))
		}
		for i := range cte.Columns {
			results[i].Name = cte.Columns[i]
		}
	}
	return &pseudoTable{Name: cte.Name, Columns: results}, nil
}

func (q *querySpanExtractor) extractRecursiveCTE(cte *ast.CommonTableExpr) (*pseudoTable, error) {
	selectStmt := ast.UnwrapParenSource(cte.Select)
	if selectStmt == nil || selectStmt.SetOp == ast.SetOpNone {
		return q.extractNonRecursiveCTE(cte)
	}
	initialTable, err := q.extractRecursiveCTEAnchor(selectStmt)
	if err != nil {
		return nil, err
	}
	results := cloneQuerySpanResults(initialTable.GetQuerySpanResult())
	if len(cte.Columns) > 0 {
		if len(cte.Columns) != len(results) {
			return nil, fmt.Errorf("The common table expression and column names list have different column counts")
		}
		for i := range cte.Columns {
			results[i].Name = cte.Columns[i]
		}
	}
	cteInfo := &pseudoTable{Name: cte.Name, Columns: results}
	q.ctes = append(q.ctes, cteInfo)
	defer func() {
		q.ctes = q.ctes[:len(q.ctes)-1]
	}()

	for {
		recursiveTable, err := q.extractSelectStmt(cte.Select)
		if err != nil {
			return nil, err
		}
		recursiveResults := recursiveTable.GetQuerySpanResult()
		if len(recursiveResults) != len(cteInfo.Columns) {
			return nil, fmt.Errorf("The common table expression and column names list have different column counts")
		}
		changed := false
		for i := range recursiveResults {
			var ok bool
			cteInfo.Columns[i].SourceColumns, ok = mergeColumnSet(cteInfo.Columns[i].SourceColumns, recursiveResults[i].SourceColumns)
			cteInfo.Columns[i].IsPlainField = false
			changed = changed || ok
		}
		if !changed {
			break
		}
	}
	return cteInfo, nil
}

func (q *querySpanExtractor) extractRecursiveCTEAnchor(stmt *ast.SelectStmt) (*pseudoTable, error) {
	stmt = ast.UnwrapParenSource(stmt)
	if stmt == nil || stmt.SetOp == ast.SetOpNone {
		return q.extractSelectStmt(stmt)
	}
	if stmt.Left != nil {
		return q.extractRecursiveCTEAnchor(stmt.Left)
	}
	return q.extractRecursiveCTEAnchor(stmt.Right)
}

func cloneQuerySpanResults(results []analysis.QuerySpanResult) []analysis.QuerySpanResult {
	clone := make([]analysis.QuerySpanResult, len(results))
	copy(clone, results)
	return clone
}

func (q *querySpanExtractor) extractTableSources(tableExprs []ast.TableExpr) ([]tableSource, error) {
	var result []tableSource
	for _, tableExpr := range tableExprs {
		tableSource, err := q.extractTableSource(tableExpr)
		if err != nil {
			return nil, err
		}
		if tableSource == nil {
			continue
		}
		q.priorTableInFrom = append(q.priorTableInFrom, tableSource)
		result = append(result, tableSource)
	}
	return result, nil
}

func (q *querySpanExtractor) extractTableSource(tableExpr ast.TableExpr) (tableSource, error) {
	switch t := tableExpr.(type) {
	case nil:
		return nil, nil
	case *ast.TableRef:
		if isDualTable(t) {
			return &pseudoTable{Name: t.Name}, nil
		}
		// A table read through a database link or named in another catalog is
		// remote: its columns are not the local catalog's, so nothing of a
		// same-named local table's is.
		if t.Dblink != "" || t.Catalog != "" {
			// Its columns are known only when the query runs, so the source has a
			// name and no known ones: any column reference to it resolves, as it
			// does for an external table's. Once aliased, qualifiers no longer
			// apply to the relation.
			if t.Alias != "" {
				return &unknownColumnsTable{pseudoTable: pseudoTable{Name: t.Alias, Aliased: true}}, nil
			}
			return &unknownColumnsTable{pseudoTable: pseudoTable{Name: t.Name, DBName: t.Schema, CatalogName: t.Catalog}}, nil
		}
		tableSource, err := q.findTableSchema(t.Schema, t.Name)
		if err != nil {
			return nil, err
		}
		if t.Alias == "" {
			return tableSource, nil
		}
		// An alias keeps the database of the table or view it names, which
		// OceanBase still matches in db.alias.column.
		return &pseudoTable{
			Name:    t.Alias,
			DBName:  tableSource.GetDatabaseName(),
			Aliased: true,
			Columns: tableSource.GetQuerySpanResult(),
		}, nil
	case *ast.SubqueryExpr:
		return q.extractSubquery(t)
	case *ast.JoinClause:
		return q.extractJoin(t)
	case *ast.JsonTableExpr:
		return q.extractJSONTable(t)
	case *ast.UnnestExpr:
		return q.extractTableFunction(t.Alias, t.Columns, t.Args)
	case *ast.RbIterateExpr:
		var columns []string
		if t.Column != "" {
			columns = []string{t.Column}
		}
		return q.extractTableFunction(t.Alias, columns, []ast.ExprNode{t.Arg})
	case *ast.TableCollectionExpr:
		return q.extractTableCollection(t)
	case *ast.ExternalTableRef:
		// The file's columns are known only when the query runs, so the source
		// has a name and no columns; any column reference to it resolves.
		name := t.Alias
		if name == "" {
			name = t.Path
		}
		return &unknownColumnsTable{pseudoTable: pseudoTable{Name: name}}, nil
	default:
		return nil, fmt.Errorf("unsupported omni MySQL table source %T", tableExpr)
	}
}

func (q *querySpanExtractor) extractTableCollection(t *ast.TableCollectionExpr) (tableSource, error) {
	field, err := q.extractExpr(t.Expr)
	if err != nil {
		return nil, err
	}
	// TABLE(expr) returns a row per element of the collection.
	mergeSourceColumnSetInto(q.predicateColumns, field.SourceColumns)
	return &unknownColumnsTable{
		pseudoTable:   pseudoTable{Name: t.Alias, Aliased: t.Alias != ""},
		SourceColumns: field.SourceColumns,
		Local:         true,
	}, nil
}

// extractTableFunction reads a table function in FROM — UNNEST or RB_ITERATE —
// as a pseudo table named by its alias (or its column argument), whose columns
// are the names it declares and whose lineage is the arguments' columns. When
// no column list is declared and any argument is an expression rather than a
// bare column, the runtime output column names are unknown while argument
// lineage is retained on the unknownColumnsTable.
func (q *querySpanExtractor) extractTableFunction(alias string, columns []string, args []ast.ExprNode) (tableSource, error) {
	fields := make([]analysis.QuerySpanResult, len(args))
	all := analysis.ColumnSet{}
	for i, arg := range args {
		field, err := q.extractExpr(arg)
		if err != nil {
			return nil, err
		}
		fields[i] = field
		all, _ = mergeColumnSet(all, field.SourceColumns)
	}
	// A table function returns a row per element of its arguments.
	mergeSourceColumnSetInto(q.predicateColumns, all)
	var result []analysis.QuerySpanResult
	// Without a column alias list the function's outputs are its bare column
	// arguments; expression-backed arguments produce runtime-named columns.
	if len(columns) == 0 {
		allCols := len(args) > 0
		for _, arg := range args {
			col, ok := arg.(*ast.ColumnRef)
			if !ok || col.Star {
				allCols = false
				break
			}
		}
		if !allCols {
			return &unknownColumnsTable{
				pseudoTable:   pseudoTable{Name: alias, Aliased: alias != ""},
				SourceColumns: all,
				Local:         true,
			}, nil
		}
		name := alias
		if name == "" {
			name = q.exprName(args[0])
		}
		for i, field := range fields {
			col := args[i].(*ast.ColumnRef)
			result = append(result, analysis.QuerySpanResult{Name: col.Column, SourceColumns: field.SourceColumns, IsPlainField: field.IsPlainField})
		}
		return &pseudoTable{Name: name, Aliased: alias != "", Columns: result}, nil
	}
	name := alias
	if name == "" && len(args) > 0 {
		name = q.exprName(args[0])
	}
	for i, column := range columns {
		// UNNEST's outputs follow its arguments: the i-th output is the i-th
		// argument's elements. With no such pairing, each reads them all.
		sources := all
		if len(columns) == len(fields) {
			sources = fields[i].SourceColumns
		}
		result = append(result, analysis.QuerySpanResult{Name: column, SourceColumns: sources})
	}
	return &pseudoTable{Name: name, Aliased: alias != "", Columns: result}, nil
}

func (q *querySpanExtractor) extractJSONTable(expr *ast.JsonTableExpr) (tableSource, error) {
	if expr == nil {
		return nil, nil
	}
	name := expr.Alias
	if name == "" {
		name = q.exprName(expr.Expr)
	}
	field, err := q.extractExpr(expr.Expr)
	if err != nil {
		return nil, err
	}
	// JSON_TABLE returns a row per match in the document.
	mergeSourceColumnSetInto(q.predicateColumns, field.SourceColumns)
	var columns []analysis.QuerySpanResult
	for _, column := range flattenJSONTableColumns(expr.Columns) {
		columns = append(columns, analysis.QuerySpanResult{
			Name:          column.Name,
			SourceColumns: field.SourceColumns,
			IsPlainField:  field.IsPlainField,
		})
	}
	return &pseudoTable{Name: name, Columns: columns}, nil
}

func flattenJSONTableColumns(columns []*ast.JsonTableColumn) []*ast.JsonTableColumn {
	var result []*ast.JsonTableColumn
	for _, column := range columns {
		if column == nil {
			continue
		}
		if column.Nested {
			result = append(result, flattenJSONTableColumns(column.NestedCols)...)
			continue
		}
		result = append(result, column)
	}
	return result
}

func (q *querySpanExtractor) extractJoin(join *ast.JoinClause) (tableSource, error) {
	if join == nil {
		return nil, nil
	}
	left, err := q.extractTableSource(join.Left)
	if err != nil {
		return nil, err
	}
	if left != nil {
		q.tableSourceFrom = append(q.tableSourceFrom, left)
	}
	right, err := q.extractTableSource(join.Right)
	if err != nil {
		return nil, err
	}
	if right != nil {
		q.tableSourceFrom = append(q.tableSourceFrom, right)
	}

	var using []string
	switch condition := join.Condition.(type) {
	case *ast.OnCondition:
		if condition != nil {
			q.collectConditionColumns(condition.Expr)
		}
	case *ast.UsingCondition:
		if condition != nil {
			using = condition.Columns
		}
	default:
	}
	tp := toJoinType(join.Type)
	if left != nil && right != nil {
		// USING and NATURAL compare the joined columns of both sides.
		for _, name := range joinedColumnNames(left, right, tp, using) {
			q.recordJoinedColumn(left, name)
			q.recordJoinedColumn(right, name)
		}
	}
	return joinTableSources(left, right, tp, using), nil
}

func toJoinType(joinType ast.JoinType) joinType {
	switch joinType {
	case ast.JoinInner:
		return innerJoin
	case ast.JoinLeft:
		return leftOuterJoin
	case ast.JoinRight:
		return rightOuterJoin
	case ast.JoinCross:
		return crossJoin
	case ast.JoinNatural:
		return naturalInnerJoin
	case ast.JoinStraight:
		return straightJoin
	case ast.JoinNaturalLeft:
		return naturalLeftOuterJoin
	case ast.JoinNaturalRight:
		return naturalRightOuterJoin
	case ast.JoinFull:
		return fullOuterJoin
	case ast.JoinNaturalFull:
		return naturalFullOuterJoin
	default:
		return join
	}
}

func (q *querySpanExtractor) extractSubquery(expr *ast.SubqueryExpr) (*pseudoTable, error) {
	if expr == nil {
		return &pseudoTable{}, nil
	}
	// A derived table cannot see the FROM clause it sits in unless it is
	// LATERAL, and then only the items before it: earlier FROM items, and the
	// operands extractJoin has already added for the join it is in.
	scope := outerScope{lambdaParams: q.lambdaParams}
	if expr.Lateral {
		scope.tables = slices.Concat(q.tableSourceFrom, q.priorTableInFrom)
	}
	subqueryExtractor := q.cloneWithScope(scope)
	tableSource, err := subqueryExtractor.extractSelectStmt(expr.Select)
	if err != nil {
		return nil, err
	}
	results := cloneQuerySpanResults(tableSource.GetQuerySpanResult())
	if len(expr.Columns) > 0 {
		if len(expr.Columns) != len(results) {
			return nil, fmt.Errorf("derived table column list length %d doesn't match result column length %d", len(expr.Columns), len(results))
		}
		for i := range expr.Columns {
			results[i].Name = expr.Columns[i]
		}
	}
	if expr.Alias == "" {
		return &pseudoTable{Name: tableSource.Name, Columns: results}, nil
	}
	return &pseudoTable{
		Name:    expr.Alias,
		Columns: results,
	}, nil
}

// cloneForSubquery returns the extractor for a query nested in an
// expression of the current SELECT, which sees its tables, its lambda
// parameters and, where OceanBase allows, its select list.
func (q *querySpanExtractor) cloneForSubquery() *querySpanExtractor {
	return q.cloneWithScope(outerScope{
		tables:       slices.Concat(q.tableSourceFrom, q.priorTableInFrom),
		items:        q.selectItemsVisibleToSubquery(),
		lambdaParams: q.lambdaParams,
		having:       q.clause == clauseHaving && !q.inAggregate,
		groupBy:      q.groupBy,
	})
}

// cloneWithScope returns an extractor for a nested query that sees scope
// as its nearest enclosing SELECT. The nested query records its predicate
// columns into the same set.
func (q *querySpanExtractor) cloneWithScope(scope outerScope) *querySpanExtractor {
	outerScopes := slices.Clone(q.outerScopes)
	if len(scope.tables) > 0 || len(scope.items) > 0 || len(scope.lambdaParams) > 0 {
		outerScopes = append(outerScopes, scope)
	}
	return &querySpanExtractor{
		defaultDatabase:     q.defaultDatabase,
		catalog:             q.catalog,
		ctes:                q.ctes,
		outerScopes:         outerScopes,
		tableSourceFrom:     []tableSource{},
		ignoreCaseSensitive: q.ignoreCaseSensitive,
		outputInCondition:   q.inCondition || q.outputInCondition,
		predicateColumns:    q.predicateColumns,
		ctePredicateColumns: q.ctePredicateColumns,
		accessTables:        q.accessTables,
		viewResolutionStack: cloneViewResolutionStack(q.viewResolutionStack),
		source:              q.source,
	}
}

// windowSourceColumns returns the columns the PARTITION BY and ORDER BY of a
// window read, with those of the named windows it builds on (OVER w, OVER (w
// ORDER BY ...)), which decide its value as much as its own do.
func (q *querySpanExtractor) windowSourceColumns(w *ast.WindowDef) (analysis.ColumnSet, error) {
	result := analysis.ColumnSet{}
	seen := map[*ast.WindowDef]bool{}
	for w != nil && !seen[w] {
		seen[w] = true
		sources, ok := q.windowSources[w]
		if !ok {
			exprs := slices.Clone(w.PartitionBy)
			for _, item := range w.OrderBy {
				if item != nil {
					exprs = append(exprs, item.Expr)
				}
			}
			var err error
			sources, err = q.mergeExprSources(exprs...)
			if err != nil {
				return nil, err
			}
			if q.windowSources == nil {
				q.windowSources = make(map[*ast.WindowDef]analysis.ColumnSet)
			}
			q.windowSources[w] = sources
		}
		result, _ = mergeColumnSet(result, sources)
		ref := w.RefName
		w = nil
		for _, def := range q.windows {
			if def != nil && ref != "" && strings.EqualFold(def.Name, ref) {
				w = def
				break
			}
		}
	}
	return result, nil
}

func (q *querySpanExtractor) extractTargetList(targets []ast.ExprNode, fromSources []tableSource) ([]analysis.QuerySpanResult, error) {
	var result []analysis.QuerySpanResult
	for _, target := range targets {
		switch t := target.(type) {
		case *ast.ResTarget:
			if _, ok := t.Val.(*ast.StarExpr); ok {
				fields, err := q.extractTableWild("", "", "", fromSources)
				if err != nil {
					return nil, err
				}
				result = append(result, fields...)
				continue
			}
			if columnRef, ok := t.Val.(*ast.ColumnRef); ok && columnRef.Star {
				fields, err := q.extractColumnWild(columnRef, fromSources)
				if err != nil {
					return nil, err
				}
				result = append(result, fields...)
				continue
			}
		case *ast.StarExpr:
			fields, err := q.extractTableWild("", "", "", fromSources)
			if err != nil {
				return nil, err
			}
			result = append(result, fields...)
			continue
		case *ast.ColumnRef:
			if t.Star {
				fields, err := q.extractColumnWild(t, fromSources)
				if err != nil {
					return nil, err
				}
				result = append(result, fields...)
				continue
			}
		default:
		}

		// A subquery in this item can name the items before it.
		q.selectItems = result
		field, err := q.extractTarget(target)
		if err != nil {
			return nil, err
		}
		result = append(result, field)
	}
	return result, nil
}

func (q *querySpanExtractor) extractTarget(target ast.ExprNode) (analysis.QuerySpanResult, error) {
	switch t := target.(type) {
	case *ast.ResTarget:
		field, err := q.extractExpr(t.Val)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		if t.Name != "" {
			field.Name = t.Name
		}
		return field, nil
	default:
		return q.extractExpr(target)
	}
}

func (q *querySpanExtractor) extractExpr(expr ast.ExprNode) (analysis.QuerySpanResult, error) {
	switch e := expr.(type) {
	case nil:
		return analysis.QuerySpanResult{
			SourceColumns: analysis.ColumnSet{},
			IsPlainField:  true,
		}, nil
	case *ast.ResTarget:
		return q.extractTarget(e)
	case *ast.ColumnRef:
		if e.Star {
			return analysis.QuerySpanResult{}, fmt.Errorf("asterisk is not a scalar expression")
		}
		// A column of a view, derived table or CTE is plain only if that
		// query's column is.
		source, err := q.getFieldColumnSource(e.Catalog, e.Schema, e.Table, e.Column)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{
			Name:          e.Column,
			SourceColumns: source.SourceColumns,
			IsPlainField:  source.IsPlainField,
		}, nil
	case *ast.StarExpr:
		return analysis.QuerySpanResult{}, fmt.Errorf("asterisk is not a scalar expression")
	case *ast.IntLit, *ast.FloatLit, *ast.StringLit, *ast.BoolLit, *ast.NullLit, *ast.HexLit, *ast.BitLit, *ast.TemporalLit:
		return analysis.QuerySpanResult{
			Name:          q.exprName(e),
			SourceColumns: analysis.ColumnSet{},
			IsPlainField:  true,
		}, nil
	case *ast.VariableRef:
		return analysis.QuerySpanResult{
			Name:          q.exprName(e),
			SourceColumns: analysis.ColumnSet{},
			IsPlainField:  true,
		}, nil
	case *ast.ParenExpr:
		field, err := q.extractExpr(e.Expr)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		field.Name = q.exprName(e)
		return field, nil
	case *ast.BinaryExpr:
		sourceColumns, err := q.mergeExprSources(e.Left, e.Right)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.UnaryExpr:
		sourceColumns, err := q.mergeExprSources(e.Operand)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.FuncCallExpr:
		exprs := append([]ast.ExprNode{}, e.Args...)
		exprs = append(exprs, e.Separator)
		for _, item := range e.OrderBy {
			if item != nil {
				exprs = append(exprs, item.Expr)
			}
		}
		// HAVING resolves the arguments of an aggregate like a GROUP BY name, and
		// so does a query nested in HAVING, in an aggregate of its own.
		inAggregate := q.inAggregate
		if e.Over == nil && isAggregateFunction(e.Name) {
			q.inAggregate = true
		}
		sourceColumns, err := q.mergeExprSources(exprs...)
		q.inAggregate = inAggregate
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		windowColumns, err := q.windowSourceColumns(e.Over)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		sourceColumns, _ = mergeColumnSet(sourceColumns, windowColumns)
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.SubqueryExpr:
		sourceColumns, isPlain, err := q.extractSelectSourceColumns(e.Select)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: isPlain}, nil
	case *ast.ExistsExpr:
		sourceColumns, _, err := q.extractSelectSourceColumns(e.Select)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		if q.inCondition || q.outputInCondition {
			// EXISTS reports whether a row comes back, not what the row holds.
			sourceColumns = analysis.ColumnSet{}
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.CaseExpr:
		var exprs []ast.ExprNode
		exprs = append(exprs, e.Operand)
		for _, when := range e.Whens {
			if when == nil {
				continue
			}
			exprs = append(exprs, when.Cond, when.Result)
		}
		exprs = append(exprs, e.Default)
		sourceColumns, err := q.mergeExprSources(exprs...)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.BetweenExpr:
		sourceColumns, err := q.mergeExprSources(e.Expr, e.Low, e.High)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.InExpr:
		exprs := append([]ast.ExprNode{e.Expr}, e.List...)
		sourceColumns, err := q.mergeExprSources(exprs...)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		if e.Select != nil {
			selectSourceColumns, _, err := q.extractSelectSourceColumns(e.Select)
			if err != nil {
				return analysis.QuerySpanResult{}, err
			}
			sourceColumns, _ = mergeColumnSet(sourceColumns, selectSourceColumns)
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.LikeExpr:
		sourceColumns, err := q.mergeExprSources(e.Expr, e.Pattern, e.Escape)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.IsExpr:
		sourceColumns, err := q.mergeExprSources(e.Expr)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.CastExpr:
		sourceColumns, err := q.mergeExprSources(e.Expr)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.ExtractExpr:
		sourceColumns, err := q.mergeExprSources(e.Expr)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.IntervalExpr:
		sourceColumns, err := q.mergeExprSources(e.Value)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.CollateExpr:
		sourceColumns, err := q.mergeExprSources(e.Expr)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.MatchExpr:
		exprs := make([]ast.ExprNode, 0, len(e.Columns)+1)
		for _, column := range e.Columns {
			exprs = append(exprs, column)
		}
		exprs = append(exprs, e.Against)
		sourceColumns, err := q.mergeExprSources(exprs...)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.ConvertExpr:
		sourceColumns, err := q.mergeExprSources(e.Expr)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.DefaultExpr:
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: analysis.ColumnSet{}, IsPlainField: true}, nil
	case *ast.RowExpr:
		sourceColumns, err := q.mergeExprSources(e.Items...)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.MemberOfExpr:
		sourceColumns, err := q.mergeExprSources(e.Value, e.Array)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.KeywordArg:
		// Keyword arguments (TIMESTAMPDIFF(SECOND, ...), GET_FORMAT(DATE, ...))
		// are unit selectors, not column references — no lineage.
		return analysis.QuerySpanResult{Name: e.Keyword, SourceColumns: analysis.ColumnSet{}, IsPlainField: false}, nil
	case *ast.WeightStringExpr:
		sourceColumns, err := q.mergeExprSources(e.Expr)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.QuantifiedExpr:
		// any_expr's `ALL (expr)` is one expression, whose columns are the
		// comparison's.
		sourceColumns, err := q.mergeExprSources(e.Expr)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.OdbcEscapeExpr:
		sourceColumns, err := q.mergeExprSources(e.Expr)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.LambdaExpr:
		savedLambda := q.lambdaParams
		next := make(map[string]bool, len(q.lambdaParams)+len(e.Params))
		for k, v := range q.lambdaParams {
			next[k] = v
		}
		for _, param := range e.Params {
			if param != "" {
				next[strings.ToLower(param)] = true
			}
		}
		q.lambdaParams = next
		sourceColumns, err := q.mergeExprSources(e.Body)
		q.lambdaParams = savedLambda
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.RemoteSequenceExpr:
		// A sequence read through a database link is no column of a table here.
		return analysis.QuerySpanResult{Name: q.exprName(e)}, nil
	case *ast.GroupingSet:
		sourceColumns, err := q.mergeExprSources(e.Items...)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.PositionExpr:
		sourceColumns, err := q.mergeExprSources(e.Substr, e.Str)
		if err != nil {
			return analysis.QuerySpanResult{}, err
		}
		return analysis.QuerySpanResult{Name: q.exprName(e), SourceColumns: sourceColumns, IsPlainField: false}, nil
	case *ast.ParamMarkerExpr:
		return analysis.QuerySpanResult{Name: "?", SourceColumns: analysis.ColumnSet{}, IsPlainField: false}, nil
	default:
		return analysis.QuerySpanResult{}, fmt.Errorf("unsupported omni MySQL expression %T", expr)
	}
}

func (q *querySpanExtractor) extractSelectSourceColumns(selectStmt *ast.SelectStmt) (analysis.ColumnSet, bool, error) {
	subqueryExtractor := q.cloneForSubquery()
	tableSource, err := subqueryExtractor.extractSelectStmt(selectStmt)
	if err != nil {
		return nil, false, err
	}
	spanResults := tableSource.GetQuerySpanResult()
	sourceColumns := make(analysis.ColumnSet)
	for _, field := range spanResults {
		sourceColumns, _ = mergeColumnSet(sourceColumns, field.SourceColumns)
	}
	isPlain := false
	if len(spanResults) == 1 {
		isPlain = spanResults[0].IsPlainField
	}
	return sourceColumns, isPlain, nil
}

func (q *querySpanExtractor) mergeExprSources(exprs ...ast.ExprNode) (analysis.ColumnSet, error) {
	result := make(analysis.ColumnSet)
	for _, expr := range exprs {
		if expr == nil {
			continue
		}
		field, err := q.extractExpr(expr)
		if err != nil {
			return nil, err
		}
		result, _ = mergeColumnSet(result, field.SourceColumns)
	}
	return result, nil
}

func (q *querySpanExtractor) extractColumnWild(columnRef *ast.ColumnRef, fromSources []tableSource) ([]analysis.QuerySpanResult, error) {
	if columnRef == nil {
		return nil, nil
	}
	return q.extractTableWild(columnRef.Catalog, columnRef.Schema, columnRef.Table, fromSources)
}

func (q *querySpanExtractor) extractTableWild(catalogName, databaseName, tableName string, fromSources []tableSource) ([]analysis.QuerySpanResult, error) {
	if catalogName == "" && databaseName == "" && tableName == "" {
		var result []analysis.QuerySpanResult
		for _, fromSource := range fromSources {
			result = append(result, fromSource.GetQuerySpanResult()...)
		}
		return result, nil
	}

	result, ok := q.getAllTableColumnSources(catalogName, databaseName, tableName)
	if !ok {
		return nil, &analysis.ResourceNotFoundError{
			Database: &databaseName,
			Table:    &tableName,
		}
	}
	return result, nil
}

func (q *querySpanExtractor) exprName(expr ast.ExprNode) string {
	switch e := expr.(type) {
	case *ast.ColumnRef:
		var parts []string
		if e.Catalog != "" {
			parts = append(parts, e.Catalog)
		}
		if e.Schema != "" {
			parts = append(parts, e.Schema)
		}
		if e.Table != "" {
			parts = append(parts, e.Table)
		}
		if e.Star {
			parts = append(parts, "*")
		} else {
			parts = append(parts, e.Column)
		}
		return strings.Join(parts, ".")
	case *ast.BinaryExpr:
		// OceanBase names an expression by its text as written.
		if loc, ok := nodeLoc(e); ok {
			if name := q.slice(loc); name != "" {
				return name
			}
		}
		return q.exprName(e.Left) + binaryOpName(e) + q.exprName(e.Right)
	case *ast.InExpr:
		if loc, ok := nodeLoc(e); ok {
			if name := q.slice(loc); name != "" {
				return name
			}
		}
		var list []string
		for _, expr := range e.List {
			list = append(list, q.exprName(expr))
		}
		operator := " in "
		if e.Not {
			operator = " not in "
		}
		return q.exprName(e.Expr) + operator + "(" + strings.Join(list, ", ") + ")"
	case *ast.IntLit:
		if name := q.slice(e.Loc); name != "" {
			return name
		}
		return strconv.FormatInt(e.Value, 10)
	case *ast.FloatLit:
		if name := q.slice(e.Loc); name != "" {
			return name
		}
		return e.Value
	case *ast.StringLit:
		// OceanBase names a string literal by its value, without quotes or an
		// introducer.
		return e.Value
	case *ast.BoolLit:
		if name := q.slice(e.Loc); name != "" {
			return name
		}
		return strconv.FormatBool(e.Value)
	case *ast.NullLit:
		if name := q.slice(e.Loc); name != "" {
			return name
		}
		return "NULL"
	case *ast.HexLit:
		if name := q.slice(e.Loc); name != "" {
			return name
		}
		return e.Value
	case *ast.BitLit:
		if name := q.slice(e.Loc); name != "" {
			return name
		}
		return e.Value
	case *ast.TemporalLit:
		if name := q.slice(e.Loc); name != "" {
			return name
		}
		return e.Value
	default:
		if loc, ok := nodeLoc(e); ok {
			return q.slice(loc)
		}
		return ""
	}
}

func binaryOpName(expr *ast.BinaryExpr) string {
	if expr == nil {
		return ""
	}
	if expr.OriginalOp != "" {
		return expr.OriginalOp
	}
	return binaryOpNames[expr.Op]
}

var binaryOpNames = map[ast.BinaryOp]string{
	ast.BinOpAdd:         "+",
	ast.BinOpSub:         "-",
	ast.BinOpMul:         "*",
	ast.BinOpDiv:         "/",
	ast.BinOpMod:         "%",
	ast.BinOpEq:          "=",
	ast.BinOpNe:          "!=",
	ast.BinOpLt:          "<",
	ast.BinOpGt:          ">",
	ast.BinOpLe:          "<=",
	ast.BinOpGe:          ">=",
	ast.BinOpAnd:         " and ",
	ast.BinOpOr:          " or ",
	ast.BinOpXor:         " xor ",
	ast.BinOpBitAnd:      "&",
	ast.BinOpBitOr:       "|",
	ast.BinOpBitXor:      "^",
	ast.BinOpShiftLeft:   "<<",
	ast.BinOpShiftRight:  ">>",
	ast.BinOpDivInt:      " div ",
	ast.BinOpRegexp:      " regexp ",
	ast.BinOpLikeEscape:  " like ",
	ast.BinOpNullSafeEq:  "<=>",
	ast.BinOpAssign:      ":=",
	ast.BinOpJsonExtract: "->",
	ast.BinOpJsonUnquote: "->>",
	ast.BinOpSoundsLike:  " sounds like ",
}

func (q *querySpanExtractor) slice(loc ast.Loc) string {
	if loc.Start < 0 || loc.End <= loc.Start || loc.End > len(q.source) {
		return ""
	}
	return strings.TrimSpace(q.source[loc.Start:loc.End])
}

func nodeLoc(node ast.Node) (ast.Loc, bool) {
	if loc, ok := exprNodeLoc(node); ok {
		return loc, true
	}
	return literalNodeLoc(node)
}

func exprNodeLoc(node ast.Node) (ast.Loc, bool) {
	switch n := node.(type) {
	case *ast.ResTarget:
		return n.Loc, true
	case *ast.ColumnRef:
		return n.Loc, true
	case *ast.BinaryExpr:
		return n.Loc, true
	case *ast.UnaryExpr:
		return n.Loc, true
	case *ast.FuncCallExpr:
		return n.Loc, true
	case *ast.SubqueryExpr:
		return n.Loc, true
	case *ast.CaseExpr:
		return n.Loc, true
	case *ast.BetweenExpr:
		return n.Loc, true
	case *ast.InExpr:
		return n.Loc, true
	case *ast.LikeExpr:
		return n.Loc, true
	case *ast.IsExpr:
		return n.Loc, true
	case *ast.ExistsExpr:
		return n.Loc, true
	case *ast.CastExpr:
		return n.Loc, true
	case *ast.ExtractExpr:
		return n.Loc, true
	case *ast.IntervalExpr:
		return n.Loc, true
	case *ast.CollateExpr:
		return n.Loc, true
	case *ast.MatchExpr:
		return n.Loc, true
	case *ast.ConvertExpr:
		return n.Loc, true
	case *ast.DefaultExpr:
		return n.Loc, true
	case *ast.RowExpr:
		return n.Loc, true
	case *ast.MemberOfExpr:
		return n.Loc, true
	case *ast.ParenExpr:
		return n.Loc, true
	case *ast.StarExpr:
		return n.Loc, true
	case *ast.QuantifiedExpr:
		return n.Loc, true
	case *ast.OdbcEscapeExpr:
		return n.Loc, true
	case *ast.LambdaExpr:
		return n.Loc, true
	case *ast.RemoteSequenceExpr:
		return n.Loc, true
	case *ast.GroupingSet:
		return n.Loc, true
	case *ast.PositionExpr:
		return n.Loc, true
	case *ast.ParamMarkerExpr:
		return n.Loc, true
	default:
		return ast.Loc{}, false
	}
}

func literalNodeLoc(node ast.Node) (ast.Loc, bool) {
	switch n := node.(type) {
	case *ast.IntLit:
		return n.Loc, true
	case *ast.FloatLit:
		return n.Loc, true
	case *ast.StringLit:
		return n.Loc, true
	case *ast.BoolLit:
		return n.Loc, true
	case *ast.NullLit:
		return n.Loc, true
	case *ast.HexLit:
		return n.Loc, true
	case *ast.BitLit:
		return n.Loc, true
	case *ast.TemporalLit:
		return n.Loc, true
	case *ast.VariableRef:
		return n.Loc, true
	default:
		return ast.Loc{}, false
	}
}

func classifyQueryType(node ast.Node, allSystems bool, source string) analysis.QueryType {
	switch n := node.(type) {
	case *ast.SelectStmt, *ast.TableStmt, *ast.ValuesStmt:
		if allSystems {
			return analysis.SelectInfoSchema
		}
		return analysis.Select
	case *ast.ExplainStmt:
		if isDescribeStatement(source, n.Loc) {
			return analysis.SelectInfoSchema
		}
		// EXPLAIN INTO stores the plan in the table it names.
		if n.Into != "" {
			return analysis.DML
		}
		if n.Analyze {
			switch n.Stmt.(type) {
			case *ast.SelectStmt, *ast.TableStmt, *ast.ValuesStmt:
				return analysis.Select
			default:
				return analysis.DML
			}
		}
		return analysis.Explain
	case *ast.ShowStmt, *ast.HelpStmt:
		return analysis.SelectInfoSchema
	case *ast.SetStmt, *ast.SetTransactionStmt, *ast.SetResourceGroupStmt:
		if setsBeyondSession(n) {
			return analysis.DDL
		}
		return analysis.Select
	case *ast.SetRoleStmt:
		return analysis.Select
	case *ast.UseStmt:
		// QuerySpans follows USE to the statements after it. A catalog other
		// than the default one holds databases the catalog does not sync.
		if n.Catalog != "" {
			return analysis.QueryTypeUnknown
		}
		return analysis.Select
	case *ast.SetPasswordStmt, *ast.SetDefaultRoleStmt,
		// alter_system_stmt administers the cluster: its parameters, zones,
		// servers, replicas, backups and merges. AUDIT and NOAUDIT set what the
		// server audits, and ObjectDDLStmt is a tenant's, a pool's or another
		// OceanBase object's DDL.
		*ast.AlterSystemStmt, *ast.AuditStmt, *ast.ObjectDDLStmt,
		*ast.CreateDatabaseStmt, *ast.CreateTableStmt, *ast.CreateIndexStmt, *ast.CreateViewStmt,
		*ast.CreateMaterializedViewStmt, *ast.CreateMaterializedViewLogStmt,
		*ast.CreateEventStmt, *ast.CreateTriggerStmt, *ast.CreateFunctionStmt,
		*ast.CreateUserStmt, *ast.CreateRoleStmt, *ast.CreateTablespaceStmt, *ast.CreateServerStmt,
		*ast.CreateLogfileGroupStmt, *ast.CreateSpatialRefSysStmt, *ast.CreateResourceGroupStmt,
		*ast.AlterDatabaseStmt, *ast.AlterTableStmt, *ast.AlterViewStmt, *ast.AlterEventStmt,
		*ast.AlterMaterializedViewStmt, *ast.AlterMaterializedViewLogStmt,
		*ast.AlterUserStmt, *ast.AlterRoutineStmt, *ast.AlterTablespaceStmt, *ast.AlterServerStmt,
		*ast.AlterLogfileGroupStmt, *ast.AlterResourceGroupStmt, *ast.AlterInstanceStmt,
		*ast.DropDatabaseStmt, *ast.DropTableStmt, *ast.DropIndexStmt, *ast.DropViewStmt,
		*ast.DropMaterializedViewLogStmt,
		*ast.DropEventStmt, *ast.DropTriggerStmt, *ast.DropRoutineStmt,
		*ast.DropUserStmt, *ast.DropRoleStmt, *ast.DropTablespaceStmt, *ast.DropServerStmt,
		*ast.DropLogfileGroupStmt, *ast.DropSpatialRefSysStmt, *ast.DropResourceGroupStmt,
		*ast.RenameTableStmt, *ast.RenameUserStmt, *ast.TruncateStmt, *ast.ImportTableStmt,
		*ast.GrantStmt, *ast.RevokeStmt, *ast.GrantRoleStmt, *ast.RevokeRoleStmt,
		*ast.InstallPluginStmt, *ast.UninstallPluginStmt, *ast.InstallComponentStmt,
		*ast.UninstallComponentStmt, *ast.CloneStmt,
		// purge_stmt and flashback_stmt destroy and restore a table (or a
		// database, a tenant or the recycle bin) as DDL does, and so do a
		// catalog's, a database link's and a restore point's own statements.
		*ast.PurgeStmt, *ast.FlashbackStmt, *ast.RestorePointStmt, *ast.DatabaseLinkStmt:
		return analysis.DDL
	case *ast.CatalogStmt:
		// SET CATALOG is a session statement; CREATE and DROP CATALOG are DDL.
		if n.Action == "SET" {
			return analysis.Select
		}
		return analysis.DDL
	case *ast.InsertStmt, *ast.UpdateStmt, *ast.DeleteStmt, *ast.BeginStmt, *ast.CommitStmt,
		*ast.RollbackStmt, *ast.SavepointStmt, *ast.LockTablesStmt, *ast.UnlockTablesStmt,
		*ast.LoadDataStmt, *ast.PrepareStmt, *ast.ExecuteStmt, *ast.DeallocateStmt,
		*ast.CallStmt, *ast.DoStmt, *ast.HandlerOpenStmt, *ast.HandlerReadStmt, *ast.HandlerCloseStmt,
		*ast.AnalyzeTableStmt, *ast.OptimizeTableStmt, *ast.CheckTableStmt, *ast.RepairTableStmt,
		*ast.ChecksumTableStmt,
		*ast.FlushStmt, *ast.KillStmt, *ast.ShutdownStmt, *ast.RestartStmt, *ast.XAStmt,
		// dump_memory_stmt writes the observer's memory diagnostics to its log
		// and sets its leak reporting, which outlives the session.
		*ast.DumpMemoryStmt,
		// method_opt is DBMS_STATS' statistics method and runs nothing; it keeps
		// ANALYZE's class rather than staying unknown, which Bytebase denies.
		*ast.MethodOptStmt,
		*ast.SignalStmt, *ast.ResignalStmt, *ast.GetDiagnosticsStmt, *ast.DeclareVarStmt,
		*ast.DeclareConditionStmt, *ast.DeclareHandlerStmt, *ast.DeclareCursorStmt,
		*ast.BeginEndBlock, *ast.CaseStmtNode,
		*ast.IfStmt, *ast.WhileStmt, *ast.RepeatStmt, *ast.LoopStmt, *ast.LeaveStmt,
		*ast.IterateStmt, *ast.ReturnStmt, *ast.OpenCursorStmt, *ast.FetchCursorStmt,
		*ast.CloseCursorStmt, *ast.LockInstanceStmt, *ast.UnlockInstanceStmt, *ast.BinlogStmt,
		*ast.CacheIndexStmt, *ast.LoadIndexIntoCacheStmt, *ast.ResetPersistStmt,
		*ast.ChangeReplicationSourceStmt, *ast.ChangeReplicationFilterStmt,
		*ast.StartReplicaStmt, *ast.StopReplicaStmt, *ast.ResetReplicaStmt,
		*ast.PurgeBinaryLogsStmt, *ast.ResetMasterStmt,
		*ast.StartGroupReplicationStmt, *ast.StopGroupReplicationStmt:
		return analysis.DML
	default:
		return analysis.QueryTypeUnknown
	}
}

func isDescribeStatement(source string, loc ast.Loc) bool {
	statement := strings.TrimSpace(source)
	if loc.Start >= 0 && loc.End > loc.Start && loc.End <= len(source) {
		statement = strings.TrimSpace(source[loc.Start:loc.End])
	}
	upper := strings.ToUpper(statement)
	fields := strings.Fields(upper)
	return len(fields) > 0 && (fields[0] == "DESCRIBE" || fields[0] == "DESC")
}

// collectAccessTablesFromMviewRefresh visits the expressions a materialized
// view refresh clause holds. START WITH and NEXT are bit_exprs, so either may
// carry a subquery that reads a table.
func collectAccessTablesFromMviewRefresh(result analysis.ColumnSet, refresh *ast.MviewRefreshInfo, scope *accessScope) {
	if refresh == nil {
		return
	}
	collectAccessTablesFromExpr(result, refresh.StartWith, scope)
	collectAccessTablesFromExpr(result, refresh.Next, scope)
}

func collectAccessTables(root ast.Node, defaultDatabase string) analysis.ColumnSet {
	result := make(analysis.ColumnSet)
	collectAccessTablesFromNode(result, root, &accessScope{defaultDatabase: defaultDatabase})
	return result
}

// accessScope is what an unqualified table name in a statement resolves
// against: a CTE of an enclosing WITH clause, which is no table, or else a
// table of the default database.
type accessScope struct {
	defaultDatabase string
	ctes            []string
	parent          *accessScope
}

// with returns the scope in which ctes are also visible.
func (s *accessScope) with(ctes []string) *accessScope {
	if len(ctes) == 0 {
		return s
	}
	return &accessScope{defaultDatabase: s.defaultDatabase, ctes: ctes, parent: s}
}

// isCTE reports whether an unqualified table name names a CTE in scope.
// OceanBase compares CTE names without case.
func (s *accessScope) isCTE(name string) bool {
	for ; s != nil; s = s.parent {
		for _, cte := range s.ctes {
			if strings.EqualFold(cte, name) {
				return true
			}
		}
	}
	return false
}

func collectAccessTablesFromNode(result analysis.ColumnSet, node ast.Node, scope *accessScope) {
	switch n := node.(type) {
	case nil:
	case *ast.SelectStmt:
		if n == nil {
			return
		}
		// A CTE's body sees the CTEs before it, and in a WITH RECURSIVE
		// itself too; the query after the WITH sees them all.
		var names []string
		recursive := false
		for _, cte := range n.CTEs {
			if cte != nil {
				names = append(names, cte.Name)
				recursive = recursive || cte.Recursive
			}
		}
		for i, cte := range n.CTEs {
			if cte == nil {
				continue
			}
			visible := names[:i]
			if recursive {
				visible = names[:i+1]
			}
			collectAccessTablesFromNode(result, cte.Select, scope.with(visible))
		}
		scope = scope.with(names)
		if n.Left != nil {
			collectAccessTablesFromNode(result, n.Left, scope)
		}
		if n.Right != nil {
			collectAccessTablesFromNode(result, n.Right, scope)
		}
		if inner := n.ParenSource; inner != nil {
			collectAccessTablesFromNode(result, inner, scope)
		}
		if tableStmt := n.TableSource; tableStmt != nil {
			collectAccessTablesFromNode(result, tableStmt, scope)
		}
		if valuesStmt := n.ValuesSource; valuesStmt != nil {
			collectAccessTablesFromNode(result, valuesStmt, scope)
		}
		for _, target := range n.TargetList {
			collectAccessTablesFromExpr(result, target, scope)
		}
		for _, tableExpr := range n.From {
			collectAccessTablesFromTableExpr(result, tableExpr, scope)
		}
		collectAccessTablesFromExpr(result, n.Where, scope)
		for _, groupBy := range n.GroupBy {
			if groupBy != nil {
				collectAccessTablesFromExpr(result, groupBy.Expr, scope)
			}
		}
		collectAccessTablesFromExpr(result, n.Having, scope)
		for _, orderBy := range n.OrderBy {
			if orderBy != nil {
				collectAccessTablesFromExpr(result, orderBy.Expr, scope)
			}
		}
		// INTO OUTFILE's partition key and its FORMAT list may hold a subquery.
		if n.Into != nil {
			collectAccessTablesFromExpr(result, n.Into.PartitionBy, scope)
			for _, prop := range n.Into.ExternalFormat {
				if prop != nil {
					collectAccessTablesFromExpr(result, prop.Value, scope)
				}
			}
		}
	case *ast.PurgeStmt:
		// PURGE TABLE names the table it empties out of the recycle bin.
		if n.Kind == "TABLE" {
			collectAccessTablesFromTableRef(result, n.Name, scope)
		}
	case *ast.FlashbackStmt:
		// FLASHBACK restores the table it names, and may rename it: both names
		// are resources the statement touches.
		if n.Kind == "TABLE" {
			collectAccessTablesFromTableRef(result, n.Name, scope)
			collectAccessTablesFromTableRef(result, n.RenameTo, scope)
		}
	case *ast.ExplainStmt:
		collectAccessTablesFromNode(result, n.Stmt, scope)
	case *ast.InsertStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
		for _, row := range n.Values {
			for _, expr := range row {
				collectAccessTablesFromExpr(result, expr, scope)
			}
		}
		collectAccessTablesFromNode(result, n.Select, scope)
		collectAccessTablesFromNode(result, n.TableSource, scope)
		for _, assignment := range n.SetList {
			if assignment != nil {
				collectAccessTablesFromExpr(result, assignment.Value, scope)
			}
		}
		for _, assignment := range n.OnDuplicateKey {
			if assignment != nil {
				collectAccessTablesFromExpr(result, assignment.Value, scope)
			}
		}
	case *ast.LoadDataStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
		if n.Source != nil {
			collectAccessTablesFromTableExpr(result, n.Source, scope)
		}
		collectAccessTablesFromNode(result, n.SourceQuery, scope)
		for _, column := range n.Columns {
			collectAccessTablesFromExpr(result, column, scope)
		}
		for _, assignment := range n.SetList {
			if assignment != nil {
				collectAccessTablesFromExpr(result, assignment.Value, scope)
			}
		}
	case *ast.UpdateStmt:
		for _, tableExpr := range n.Tables {
			collectAccessTablesFromTableExpr(result, tableExpr, scope)
		}
		for _, assignment := range n.SetList {
			if assignment != nil {
				collectAccessTablesFromExpr(result, assignment.Value, scope)
			}
		}
		collectAccessTablesFromExpr(result, n.Where, scope)
		for _, orderBy := range n.OrderBy {
			if orderBy != nil {
				collectAccessTablesFromExpr(result, orderBy.Expr, scope)
			}
		}
	case *ast.DeleteStmt:
		for _, tableExpr := range n.Tables {
			collectAccessTablesFromTableExpr(result, tableExpr, scope)
		}
		for _, tableExpr := range n.Using {
			collectAccessTablesFromTableExpr(result, tableExpr, scope)
		}
		collectAccessTablesFromExpr(result, n.Where, scope)
		for _, orderBy := range n.OrderBy {
			if orderBy != nil {
				collectAccessTablesFromExpr(result, orderBy.Expr, scope)
			}
		}
	case *ast.CreateTableStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
		collectAccessTablesFromTableRef(result, n.Like, scope)
		collectAccessTablesFromNode(result, n.Select, scope)
	case *ast.CreateIndexStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
		for _, column := range n.Columns {
			if column != nil {
				collectAccessTablesFromExpr(result, column.Expr, scope)
			}
		}
	case *ast.CreateViewStmt:
		collectAccessTablesFromTableRef(result, n.Name, scope)
		collectAccessTablesFromNode(result, n.Select, scope)
	case *ast.AlterViewStmt:
		collectAccessTablesFromTableRef(result, n.Name, scope)
		collectAccessTablesFromNode(result, n.Select, scope)
	case *ast.CreateMaterializedViewStmt:
		collectAccessTablesFromTableRef(result, n.Name, scope)
		collectAccessTablesFromNode(result, n.Select, scope)
		if n.MviewOptions != nil {
			collectAccessTablesFromMviewRefresh(result, n.MviewOptions.Refresh, scope)
		}
	case *ast.CreateMaterializedViewLogStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
		if n.Purge != nil {
			collectAccessTablesFromExpr(result, n.Purge.StartWith, scope)
			collectAccessTablesFromExpr(result, n.Purge.Next, scope)
		}
	case *ast.AlterMaterializedViewStmt:
		collectAccessTablesFromTableRef(result, n.Name, scope)
		for _, action := range n.Actions {
			if action != nil {
				collectAccessTablesFromMviewRefresh(result, action.Refresh, scope)
			}
		}
	case *ast.AlterMaterializedViewLogStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
		for _, action := range n.Actions {
			if action != nil {
				collectAccessTablesFromExpr(result, action.StartWith, scope)
				collectAccessTablesFromExpr(result, action.Next, scope)
			}
		}
	case *ast.DropMaterializedViewLogStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
	case *ast.AlterTableStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
		for _, command := range n.Commands {
			if command == nil {
				continue
			}
			collectAccessTablesFromExpr(result, command.DefaultExpr, scope)
			collectAccessTablesFromTableRef(result, command.ExchangeTable, scope)
			collectAccessTablesFromOrderBy(result, command.OrderByItems, scope)
		}
	case *ast.DropTableStmt:
		collectAccessTablesFromTableRefs(result, n.Tables, scope)
	case *ast.DropIndexStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
	case *ast.DropViewStmt:
		collectAccessTablesFromTableRefs(result, n.Views, scope)
	case *ast.RenameTableStmt:
		for _, pair := range n.Pairs {
			if pair == nil {
				continue
			}
			collectAccessTablesFromTableRef(result, pair.Old, scope)
			collectAccessTablesFromTableRef(result, pair.New, scope)
		}
	case *ast.TruncateStmt:
		collectAccessTablesFromTableRefs(result, n.Tables, scope)
	case *ast.AnalyzeTableStmt:
		collectAccessTablesFromTableRefs(result, n.Tables, scope)
	case *ast.OptimizeTableStmt:
		collectAccessTablesFromTableRefs(result, n.Tables, scope)
	case *ast.CheckTableStmt:
		collectAccessTablesFromTableRefs(result, n.Tables, scope)
	case *ast.RepairTableStmt:
		collectAccessTablesFromTableRefs(result, n.Tables, scope)
	case *ast.TableStmt:
		if n == nil {
			return
		}
		collectAccessTablesFromTableRef(result, n.Table, scope)
		collectAccessTablesFromOrderBy(result, n.OrderBy, scope)
		collectAccessTablesFromLimit(result, n.Limit, scope)
	case *ast.ValuesStmt:
		for _, row := range n.Rows {
			for _, expr := range row {
				collectAccessTablesFromExpr(result, expr, scope)
			}
		}
		collectAccessTablesFromOrderBy(result, n.OrderBy, scope)
		collectAccessTablesFromLimit(result, n.Limit, scope)
	case *ast.CallStmt:
		for _, arg := range n.Args {
			collectAccessTablesFromExpr(result, arg, scope)
		}
	case *ast.SetStmt:
		for _, assignment := range n.Assignments {
			if assignment != nil {
				collectAccessTablesFromExpr(result, assignment.Value, scope)
			}
		}
	case *ast.DoStmt:
		for _, expr := range n.Exprs {
			collectAccessTablesFromExpr(result, expr, scope)
		}
	case *ast.HandlerOpenStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
	case *ast.HandlerReadStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
		// The key's values are read as well: one may hold a subquery.
		for _, value := range n.Values {
			collectAccessTablesFromExpr(result, value, scope)
		}
		collectAccessTablesFromExpr(result, n.Where, scope)
	case *ast.HandlerCloseStmt:
		collectAccessTablesFromTableRef(result, n.Table, scope)
	case *ast.LockTablesStmt:
		for _, table := range n.Tables {
			if table != nil {
				collectAccessTablesFromTableRef(result, table.Table, scope)
			}
		}
	default:
	}
}

func collectAccessTablesFromOrderBy(result analysis.ColumnSet, orderByItems []*ast.OrderByItem, scope *accessScope) {
	for _, orderBy := range orderByItems {
		if orderBy != nil {
			collectAccessTablesFromExpr(result, orderBy.Expr, scope)
		}
	}
}

func collectAccessTablesFromLimit(result analysis.ColumnSet, limit *ast.Limit, scope *accessScope) {
	if limit == nil {
		return
	}
	collectAccessTablesFromExpr(result, limit.Count, scope)
	collectAccessTablesFromExpr(result, limit.Offset, scope)
}

func collectAccessTablesFromTableRefs(result analysis.ColumnSet, tableRefs []*ast.TableRef, scope *accessScope) {
	for _, tableRef := range tableRefs {
		collectAccessTablesFromTableRef(result, tableRef, scope)
	}
}

func collectAccessTablesFromTableRef(result analysis.ColumnSet, tableRef *ast.TableRef, scope *accessScope) {
	if tableRef == nil {
		return
	}
	if isDualTable(tableRef) {
		return
	}
	// A database link's table, and one a catalog qualifies, is not the local
	// catalog's resource.
	if tableRef.Dblink != "" || tableRef.Catalog != "" {
		return
	}
	database := tableRef.Schema
	if database == "" {
		if scope.isCTE(tableRef.Name) {
			return
		}
		database = scope.defaultDatabase
	}
	result[analysis.ColumnResource{
		Database: database,
		Table:    tableRef.Name,
	}] = true
}

func isDualTable(tableRef *ast.TableRef) bool {
	return tableRef != nil && tableRef.Schema == "" && tableRef.Catalog == "" && tableRef.Dblink == "" && strings.EqualFold(tableRef.Name, "dual")
}

func collectAccessTablesFromTableExpr(result analysis.ColumnSet, tableExpr ast.TableExpr, scope *accessScope) {
	switch n := tableExpr.(type) {
	case *ast.TableRef:
		collectAccessTablesFromTableRef(result, n, scope)
		if n.Flashback != nil {
			collectAccessTablesFromExpr(result, n.Flashback.Snapshot, scope)
		}
	case *ast.JoinClause:
		collectAccessTablesFromTableExpr(result, n.Left, scope)
		collectAccessTablesFromTableExpr(result, n.Right, scope)
		switch condition := n.Condition.(type) {
		case *ast.OnCondition:
			collectAccessTablesFromExpr(result, condition.Expr, scope)
		default:
		}
	case *ast.SubqueryExpr:
		collectAccessTablesFromNode(result, n.Select, scope)
		if n.Flashback != nil {
			collectAccessTablesFromExpr(result, n.Flashback.Snapshot, scope)
		}
	case *ast.JsonTableExpr:
		collectAccessTablesFromExpr(result, n.Expr, scope)
		collectAccessTablesFromExpr(result, n.Path, scope)
	case *ast.UnnestExpr:
		for _, arg := range n.Args {
			collectAccessTablesFromExpr(result, arg, scope)
		}
	case *ast.RbIterateExpr:
		collectAccessTablesFromExpr(result, n.Arg, scope)
	case *ast.TableCollectionExpr:
		collectAccessTablesFromExpr(result, n.Expr, scope)
	case *ast.ExternalTableRef:
		// A format or property value may hold an expression, as FIELD_DELIMITER
		// = (SELECT a FROM t1) does.
		for _, prop := range n.Source {
			if prop != nil {
				collectAccessTablesFromExpr(result, prop.Value, scope)
			}
		}
		for _, prop := range n.Format {
			if prop != nil {
				collectAccessTablesFromExpr(result, prop.Value, scope)
			}
		}
	default:
	}
}

func collectAccessTablesFromExpr(result analysis.ColumnSet, expr ast.ExprNode, scope *accessScope) {
	switch e := expr.(type) {
	case nil:
	case *ast.ResTarget:
		collectAccessTablesFromExpr(result, e.Val, scope)
	case *ast.BinaryExpr:
		collectAccessTablesFromExpr(result, e.Left, scope)
		collectAccessTablesFromExpr(result, e.Right, scope)
	case *ast.UnaryExpr:
		collectAccessTablesFromExpr(result, e.Operand, scope)
	case *ast.QuantifiedExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
	case *ast.OdbcEscapeExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
	case *ast.LambdaExpr:
		collectAccessTablesFromExpr(result, e.Body, scope)
	case *ast.GroupingSet:
		for _, item := range e.Items {
			collectAccessTablesFromExpr(result, item, scope)
		}
	case *ast.FuncCallExpr:
		for _, arg := range e.Args {
			collectAccessTablesFromExpr(result, arg, scope)
		}
		collectAccessTablesFromExpr(result, e.Separator, scope)
		for _, orderBy := range e.OrderBy {
			if orderBy != nil {
				collectAccessTablesFromExpr(result, orderBy.Expr, scope)
			}
		}
		if e.Over != nil {
			for _, partitionBy := range e.Over.PartitionBy {
				collectAccessTablesFromExpr(result, partitionBy, scope)
			}
			for _, orderBy := range e.Over.OrderBy {
				if orderBy != nil {
					collectAccessTablesFromExpr(result, orderBy.Expr, scope)
				}
			}
		}
	case *ast.SubqueryExpr:
		collectAccessTablesFromNode(result, e.Select, scope)
	case *ast.CaseExpr:
		collectAccessTablesFromExpr(result, e.Operand, scope)
		for _, when := range e.Whens {
			if when == nil {
				continue
			}
			collectAccessTablesFromExpr(result, when.Cond, scope)
			collectAccessTablesFromExpr(result, when.Result, scope)
		}
		collectAccessTablesFromExpr(result, e.Default, scope)
	case *ast.BetweenExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
		collectAccessTablesFromExpr(result, e.Low, scope)
		collectAccessTablesFromExpr(result, e.High, scope)
	case *ast.InExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
		for _, item := range e.List {
			collectAccessTablesFromExpr(result, item, scope)
		}
		collectAccessTablesFromNode(result, e.Select, scope)
	case *ast.LikeExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
		collectAccessTablesFromExpr(result, e.Pattern, scope)
		collectAccessTablesFromExpr(result, e.Escape, scope)
	case *ast.IsExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
	case *ast.ExistsExpr:
		collectAccessTablesFromNode(result, e.Select, scope)
	case *ast.CastExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
	case *ast.ExtractExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
	case *ast.IntervalExpr:
		collectAccessTablesFromExpr(result, e.Value, scope)
	case *ast.CollateExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
	case *ast.MatchExpr:
		for _, column := range e.Columns {
			collectAccessTablesFromExpr(result, column, scope)
		}
		collectAccessTablesFromExpr(result, e.Against, scope)
	case *ast.ConvertExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
	case *ast.RowExpr:
		for _, item := range e.Items {
			collectAccessTablesFromExpr(result, item, scope)
		}
	case *ast.MemberOfExpr:
		collectAccessTablesFromExpr(result, e.Value, scope)
		collectAccessTablesFromExpr(result, e.Array, scope)
	case *ast.ParenExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
	case *ast.WeightStringExpr:
		collectAccessTablesFromExpr(result, e.Expr, scope)
	case *ast.PositionExpr:
		collectAccessTablesFromExpr(result, e.Substr, scope)
		collectAccessTablesFromExpr(result, e.Str, scope)
	default:
	}
}
