package analysis

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/oceanbase/ast"
)

// clause is where a name sits in a SELECT, which decides what it can resolve
// to. Bytebase's query_span_predicate_test.go checks each rule against MySQL and MariaDB,
// whose rules OceanBase's MySQL mode follows.
type clause int

const (
	// clauseSelectList, clauseFrom, and clauseWhere see the FROM clause only.
	clauseSelectList clause = iota
	clauseFrom
	clauseWhere
	// clauseGroupBy sees the FROM clause, then the select list.
	clauseGroupBy
	// clauseHaving sees a GROUP BY column, then the select list, then the FROM
	// clause; inside an aggregate it resolves like clauseGroupBy.
	clauseHaving
	// clauseOrderBy resolves no names itself, since the ORDER BY keys are not
	// predicates; queries nested in it see the select list.
	clauseOrderBy
)

// outerScope is what an enclosing SELECT shows a query nested in it.
type outerScope struct {
	tables []tableSource
	// items is the select list the nested query can name, set only where
	// OceanBase lets it: the select list (items before it), GROUP BY, HAVING,
	// and ORDER BY.
	items []analysis.QuerySpanResult
	// lambdaParams holds the lowered names the enclosing LambdaExprs bind.
	lambdaParams map[string]bool
	// having marks a query nested in HAVING outside an aggregate, which
	// resolves a name as HAVING does: a column of groupBy, then a select item,
	// then the FROM clause. MySQL looks in the FROM clause first.
	having  bool
	groupBy []ast.ExprNode
}

// selectPosition is the per-SELECT state a nested SELECT saves and restores.
type selectPosition struct {
	clause      clause
	selectItems []analysis.QuerySpanResult
	groupBy     []ast.ExprNode
	inAggregate bool
	inCondition bool
}

func (q *querySpanExtractor) position() selectPosition {
	return selectPosition{
		clause:      q.clause,
		selectItems: q.selectItems,
		groupBy:     q.groupBy,
		inAggregate: q.inAggregate,
		inCondition: q.inCondition,
	}
}

func (q *querySpanExtractor) setPosition(p selectPosition) {
	q.clause = p.clause
	q.selectItems = p.selectItems
	q.groupBy = p.groupBy
	q.inAggregate = p.inAggregate
	q.inCondition = p.inCondition
}

func (q *querySpanExtractor) selectItemsVisibleToSubquery() []analysis.QuerySpanResult {
	switch q.clause {
	case clauseSelectList, clauseGroupBy, clauseHaving, clauseOrderBy:
		return q.selectItems
	default:
		return nil
	}
}

// resolveInCurrentSelect resolves a name in the SELECT being extracted.
func (q *querySpanExtractor) resolveInCurrentSelect(catalogName, databaseName, tableName, fieldName string) (analysis.QuerySpanResult, bool) {
	fromClause := func(catalogName, databaseName, tableName string) (analysis.QuerySpanResult, bool) {
		// One search over both, so a known relation in either comes before a
		// table function or collection in either.
		return q.findColumnInTables(slices.Concat(q.priorTableInFrom, q.tableSourceFrom), catalogName, databaseName, tableName, fieldName)
	}
	if catalogName != "" || databaseName != "" || tableName != "" {
		return fromClause(catalogName, databaseName, tableName)
	}
	switch {
	case q.clause == clauseHaving && !q.inAggregate:
		// MySQL warns when a GROUP BY column and a select alias share the name
		// and takes the column; MariaDB refuses the query.
		if group := groupByColumnNamed(q.groupBy, fieldName); group != nil {
			if columns, ok := fromClause(group.Catalog, group.Schema, group.Table); ok {
				return columns, true
			}
		}
		if columns, ok := selectItemsNamed(q.selectItems, fieldName); ok {
			return columns, true
		}
		return fromClause("", "", "")
	case q.clause == clauseHaving, q.clause == clauseGroupBy:
		if columns, ok := fromClause("", "", ""); ok {
			return columns, true
		}
		return selectItemsNamed(q.selectItems, fieldName)
	default:
		return fromClause("", "", "")
	}
}

func groupByColumnNamed(groupBy []ast.ExprNode, name string) *ast.ColumnRef {
	for _, expr := range groupBy {
		if ref, ok := expr.(*ast.ColumnRef); ok && !ref.Star && strings.EqualFold(ref.Column, name) {
			return ref
		}
	}
	return nil
}

// selectItemsNamed returns the sources of every select item called name, a
// plain field only if each item is. Two different items with one name make
// OceanBase refuse the query.
func selectItemsNamed(items []analysis.QuerySpanResult, name string) (analysis.QuerySpanResult, bool) {
	result := analysis.QuerySpanResult{Name: name, SourceColumns: make(analysis.ColumnSet), IsPlainField: true}
	found := false
	for _, item := range items {
		if strings.EqualFold(item.Name, name) {
			mergeSourceColumnSetInto(result.SourceColumns, item.SourceColumns)
			result.IsPlainField = result.IsPlainField && item.IsPlainField
			found = true
		}
	}
	return result, found
}

// collectConditionColumns records the columns expr reads, where the database
// evaluates it on unmasked values to decide which rows come back.
func (q *querySpanExtractor) collectConditionColumns(expr ast.ExprNode) {
	if expr == nil {
		return
	}
	inCondition := q.inCondition
	q.inCondition = true
	field, err := q.extractExpr(expr)
	q.inCondition = inCondition
	if err != nil {
		q.recordColumnsNamedIn(expr)
		return
	}
	mergeSourceColumnSetInto(q.predicateColumns, field.SourceColumns)
}

// collectNestedQueryColumns records the predicate columns of the queries
// nested in node, whose own value only groups or orders the rows.
func (q *querySpanExtractor) collectNestedQueryColumns(node ast.Node) {
	if node == nil {
		return
	}
	ast.Inspect(node, func(n ast.Node) bool {
		sel, ok := n.(*ast.SelectStmt)
		if !ok {
			return true
		}
		if _, _, err := q.extractSelectSourceColumns(sel); err != nil {
			q.recordColumnsNamedIn(sel)
		}
		return false
	})
}

// collectTrailingClauses records what ORDER BY and LIMIT decide: the queries
// nested in ORDER BY, and the row count. The ORDER BY keys only order rows.
func (q *querySpanExtractor) collectTrailingClauses(orderBy []*ast.OrderByItem, limit *ast.Limit) {
	q.clause = clauseOrderBy
	for _, item := range orderBy {
		if item != nil {
			q.collectNestedQueryColumns(item.Expr)
		}
	}
	if limit != nil {
		q.collectConditionColumns(limit.Count)
		q.collectConditionColumns(limit.Offset)
	}
}

func (q *querySpanExtractor) recordJoinedColumn(table tableSource, name string) {
	if unk, ok := table.(*unknownColumnsTable); ok {
		mergeSourceColumnSetInto(q.predicateColumns, unk.SourceColumns)
		return
	}
	if field, ok := querySpanResultNamed(table.GetQuerySpanResult(), name); ok {
		mergeSourceColumnSetInto(q.predicateColumns, field.SourceColumns)
		return
	}
	q.recordColumnsNamed("", "", "", name)
}

// recordColumnsNamedIn over-approximates the columns node reads by name, for
// a condition the extractor could not resolve.
func (q *querySpanExtractor) recordColumnsNamedIn(node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		if ref, ok := n.(*ast.ColumnRef); ok && !ref.Star {
			q.recordColumnsNamed(ref.Catalog, ref.Schema, ref.Table, ref.Column)
		}
		return true
	})
}

// recordColumnsNamed records every column called fieldName that the reference
// could mean: in any visible table or select list, and in any table the
// statement reads. A relation whose columns are unknown could hold any name,
// so its arguments' columns count. A qualifier that names none of them is
// ignored.
func (q *querySpanExtractor) recordColumnsNamed(catalogName, databaseName, tableName, fieldName string) {
	qualifierMatched := false
	recordTables := func(tables []tableSource) {
		for _, table := range tables {
			if !q.matchesSourceQualifiers(catalogName, databaseName, tableName, table) {
				continue
			}
			qualifierMatched = true
			if unk, ok := table.(*unknownColumnsTable); ok {
				mergeSourceColumnSetInto(q.predicateColumns, unk.SourceColumns)
				continue
			}
			for _, column := range table.GetQuerySpanResult() {
				if strings.EqualFold(column.Name, fieldName) {
					mergeSourceColumnSetInto(q.predicateColumns, column.SourceColumns)
				}
			}
		}
	}
	for _, tables := range q.tableScopes() {
		recordTables(tables)
	}
	if catalogName == "" && databaseName == "" && tableName == "" {
		items, _ := selectItemsNamed(q.selectItems, fieldName)
		mergeSourceColumnSetInto(q.predicateColumns, items.SourceColumns)
		for _, scope := range q.outerScopes {
			items, _ := selectItemsNamed(scope.items, fieldName)
			mergeSourceColumnSetInto(q.predicateColumns, items.SourceColumns)
		}
	}

	for access := range q.accessTables {
		if access.Table == "" {
			continue
		}
		if tableName != "" && qualifierMatched && !q.matchesSourceQualifiers(catalogName, databaseName, tableName, &physicalTable{Database: access.Database, Name: access.Table}) {
			continue
		}
		for _, column := range q.metadataColumnsNamed(access.Database, access.Table, fieldName) {
			q.predicateColumns[analysis.ColumnResource{Database: access.Database, Table: access.Table, Column: column}] = true
		}
	}
}

func (q *querySpanExtractor) metadataColumnsNamed(databaseName, tableName, fieldName string) []string {
	if q.catalog.GetDatabase == nil {
		return nil
	}
	database, err := q.catalog.GetDatabase(databaseName)
	if err != nil || database == nil {
		return nil
	}
	if !database.HasSchema() {
		return nil
	}
	var names []string
	for _, name := range database.ListTableNames() {
		if name != tableName && (!q.ignoreCaseSensitive || !strings.EqualFold(name, tableName)) {
			continue
		}
		for _, column := range database.GetTable(name).GetColumns() {
			if strings.EqualFold(column.Name, fieldName) {
				names = append(names, column.Name)
			}
		}
	}
	return names
}

// isAggregateFunction reports whether OceanBase resolves a HAVING name inside
// the function as a GROUP BY name. ANY_VALUE is not one of them. The second
// group is the aggregates OceanBase's MySQL mode adds to MySQL's.
func isAggregateFunction(name string) bool {
	switch strings.ToLower(name) {
	case "avg", "bit_and", "bit_or", "bit_xor", "count", "group_concat",
		"json_arrayagg", "json_objectagg", "max", "min", "std", "stddev",
		"stddev_pop", "stddev_samp", "sum", "var_pop", "var_samp", "variance",
		"approx_count_distinct", "approx_count_distinct_synopsis",
		"approx_count_distinct_synopsis_merge", "array_agg", "hybrid_hist",
		"listagg", "percentile_cont", "percentile_disc", "rb_and_agg",
		"rb_and_cardinality_agg", "rb_build_agg", "rb_or_agg",
		"rb_or_cardinality_agg", "sum_opnsize", "top_k_fre_hist":
		return true
	default:
		return false
	}
}

func mergeSourceColumnSetInto(dst, src analysis.ColumnSet) {
	for column := range src {
		dst[column] = true
	}
}
