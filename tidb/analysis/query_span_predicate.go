package analysis

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/tidb/ast"
)

// clause is where a name sits in a SELECT, which decides what it can resolve
// to. The rules follow mysql/analysis; query_span_predicate_corpus_test.go
// names where TiDB answers differently.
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
	// predicates.
	clauseOrderBy
)

// outerScope is what an enclosing SELECT shows a query nested in it.
type outerScope struct {
	tables []tableSource
	// items is the select list the nested query can name, set only for a
	// query nested in HAVING.
	items []analysis.QuerySpanResult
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

// scopeForSubquery is what the current SELECT shows a query nested in one of
// its expressions. Unlike MySQL, TiDB shows a query nested in HAVING the
// select list and nothing else, and every other nested query the FROM clause
// alone.
func (q *querySpanExtractor) scopeForSubquery() outerScope {
	if q.clause == clauseHaving {
		return outerScope{items: q.selectItems}
	}
	return outerScope{tables: slices.Clone(q.tableSourcesFrom)}
}

// resolveInCurrentSelect resolves a name in the SELECT being extracted.
func (q *querySpanExtractor) resolveInCurrentSelect(databaseName, tableName, fieldName string) (analysis.ColumnSet, bool) {
	fromClause := func(databaseName, tableName string) (analysis.ColumnSet, bool) {
		return q.findColumnInTables(q.tableSourcesFrom, databaseName, tableName, fieldName)
	}
	if databaseName != "" || tableName != "" {
		return fromClause(databaseName, tableName)
	}
	switch {
	case q.clause == clauseHaving && !q.inAggregate:
		if group := q.groupByColumnNamed(fieldName); group != nil {
			if columns, ok := fromClause(group.Schema, group.Table); ok {
				return columns, true
			}
		}
		if columns, ok := selectItemsNamed(q.selectItems, fieldName); ok {
			return columns, true
		}
		return fromClause("", "")
	case q.clause == clauseHaving, q.clause == clauseGroupBy:
		if columns, ok := fromClause("", ""); ok {
			return columns, true
		}
		return selectItemsNamed(q.selectItems, fieldName)
	default:
		return fromClause("", "")
	}
}

func (q *querySpanExtractor) groupByColumnNamed(name string) *ast.ColumnRef {
	for _, expr := range q.groupBy {
		if ref, ok := expr.(*ast.ColumnRef); ok && !ref.Star && strings.EqualFold(ref.Column, name) {
			return ref
		}
	}
	return nil
}

// selectItemsNamed returns the sources of every select item called name.
func selectItemsNamed(items []analysis.QuerySpanResult, name string) (analysis.ColumnSet, bool) {
	result := make(analysis.ColumnSet)
	found := false
	for _, item := range items {
		if strings.EqualFold(item.Name, name) {
			mergeSourceColumnSetInto(result, item.SourceColumns)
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
	sourceColumns, err := q.extractSourceColumnSetFromExpression(expr)
	q.inCondition = inCondition
	if err != nil {
		q.recordColumnsNamedIn(expr)
		return
	}
	mergeSourceColumnSetInto(q.predicateColumns, sourceColumns)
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
		if _, err := q.extractSubquerySourceColumnSet(sel); err != nil {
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

// collectExplainedQueryColumns records the predicate columns of the query
// EXPLAIN ANALYZE runs, whose plan reports the rows each condition kept. The
// plan is not a result set, so the query's lineage is dropped.
func (q *querySpanExtractor) collectExplainedQueryColumns(stmt ast.Node) {
	if _, err := q.extractTableSourceFromNode(stmt); err != nil {
		q.recordColumnsNamedIn(stmt)
	}
}

func (q *querySpanExtractor) recordJoinedColumn(table tableSource, name string) {
	if field, ok := querySpanResultNamed(table.GetQuerySpanResult(), name); ok {
		mergeSourceColumnSetInto(q.predicateColumns, field.SourceColumns)
		return
	}
	q.recordColumnsNamed("", "", name)
}

// recordColumnsNamedIn over-approximates the columns node reads by name, for
// a condition the extractor could not resolve.
func (q *querySpanExtractor) recordColumnsNamedIn(node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		if ref, ok := n.(*ast.ColumnRef); ok && !ref.Star {
			q.recordColumnsNamed(ref.Schema, ref.Table, ref.Column)
		}
		return true
	})
}

// recordColumnsNamed records every column called fieldName that the reference
// could mean: in any visible table or select list, and in any table the
// statement reads. A qualifier that names none of them is ignored.
func (q *querySpanExtractor) recordColumnsNamed(databaseName, tableName, fieldName string) {
	qualifierMatched := false
	for _, tables := range q.tableScopes() {
		for _, table := range tables {
			if !tableSourceMatches(table, databaseName, tableName) {
				continue
			}
			qualifierMatched = true
			for _, column := range table.GetQuerySpanResult() {
				if strings.EqualFold(column.Name, fieldName) {
					mergeSourceColumnSetInto(q.predicateColumns, column.SourceColumns)
				}
			}
		}
	}
	if databaseName == "" && tableName == "" {
		items, _ := selectItemsNamed(q.selectItems, fieldName)
		mergeSourceColumnSetInto(q.predicateColumns, items)
		for _, scope := range q.outerScopes {
			items, _ := selectItemsNamed(scope.items, fieldName)
			mergeSourceColumnSetInto(q.predicateColumns, items)
		}
	}

	for access := range q.accessTables {
		if access.Table == "" {
			continue
		}
		if tableName != "" && qualifierMatched && !tableSourceMatches(&physicalTable{Database: access.Database, Name: access.Table}, databaseName, tableName) {
			continue
		}
		for _, column := range q.metadataColumnsNamed(access.Database, access.Table, fieldName) {
			q.predicateColumns[analysis.ColumnResource{Database: access.Database, Table: access.Table, Column: column}] = true
		}
	}
}

func (q *querySpanExtractor) metadataColumnsNamed(databaseName, tableName, fieldName string) []string {
	database, err := q.getDatabaseMetadata(databaseName)
	if err != nil || database == nil || !database.HasSchema() {
		return nil
	}
	var names []string
	for _, name := range database.ListTableNames() {
		if !strings.EqualFold(name, tableName) {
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

// isAggregateFunction reports whether TiDB resolves a HAVING name inside the
// function as a GROUP BY name. ANY_VALUE is not one of them.
// https://docs.pingcap.com/tidb/stable/aggregate-group-by-functions/
func isAggregateFunction(name string) bool {
	switch strings.ToLower(name) {
	case "approx_count_distinct", "approx_percentile", "avg", "bit_and", "bit_or",
		"bit_xor", "count", "group_concat", "json_arrayagg", "json_objectagg",
		"max", "min", "std", "stddev", "stddev_pop", "stddev_samp", "sum",
		"var_pop", "var_samp", "variance":
		return true
	default:
		return false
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

func mergeSourceColumnSetInto(dst, src analysis.ColumnSet) {
	for column := range src {
		dst[column] = true
	}
}
