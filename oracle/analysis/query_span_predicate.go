package analysis

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	oracleast "github.com/bytebase/omni/oracle/ast"
)

// cloneForSubquery returns the extractor for a query nested in an expression
// of the current one, which sees the current FROM clause as its nearest
// enclosing scope. The nested query records its predicate columns into the
// same set.
func (q *querySpanExtractor) cloneForSubquery() *querySpanExtractor {
	child := q.clone()
	child.outerTableSources = append(cloneTableSourceSlice(q.outerTableSources), q.tableSourcesFrom...)
	child.outputInCondition = q.inCondition || q.outputInCondition
	child.inCondition = false
	child.outerSelectItems = slices.Concat(q.outerSelectItems, q.selectItems)
	child.selectItems = nil
	return child
}

// collectSelectClauses records what the clauses after a query's FROM clause
// decide: its WHERE, START WITH, CONNECT BY, HAVING and QUALIFY conditions,
// the queries nested in GROUP BY, WINDOW and ORDER BY, whose keys only group
// or order rows, and the row limit. The clauses after WHERE can name the
// items of selectItems by alias.
func (q *querySpanExtractor) collectSelectClauses(stmt *oracleast.SelectStmt, selectItems []analysis.QuerySpanResult) {
	q.collectConditionColumns(stmt.WhereClause)
	if hierarchical := stmt.Hierarchical; hierarchical != nil {
		q.collectConditionColumns(hierarchical.StartWith)
		q.collectConditionColumns(hierarchical.ConnectBy)
	}
	q.selectItems = selectItems
	defer func() { q.selectItems = nil }()
	if stmt.GroupClause != nil {
		q.collectNestedQueryColumns(stmt.GroupClause)
	}
	q.collectConditionColumns(stmt.HavingClause)
	q.collectConditionColumns(stmt.QualifyClause)
	for _, window := range stmt.WindowDefs {
		if window != nil {
			q.collectNestedQueryColumns(window)
		}
	}
	q.collectTrailingClauses(stmt, selectItems)
}

// collectTrailingClauses records the queries nested in ORDER BY, which can
// name the items of selectItems by alias, and the OFFSET and FETCH FIRST row
// counts.
func (q *querySpanExtractor) collectTrailingClauses(stmt *oracleast.SelectStmt, selectItems []analysis.QuerySpanResult) {
	q.selectItems = selectItems
	defer func() { q.selectItems = nil }()
	if stmt.OrderBy != nil {
		q.collectNestedQueryColumns(stmt.OrderBy)
	}
	if fetch := stmt.FetchFirst; fetch != nil {
		q.collectConditionColumns(fetch.Offset)
		q.collectConditionColumns(fetch.Count)
	}
}

// collectConditionColumns records the columns expr reads, where the database
// evaluates it on unmasked values to decide which rows come back.
func (q *querySpanExtractor) collectConditionColumns(expr oracleast.ExprNode) {
	if expr == nil {
		return
	}
	inCondition := q.inCondition
	q.inCondition = true
	sourceColumns, err := q.extractExprSourceColumns(expr)
	q.inCondition = inCondition
	if err != nil {
		q.recordColumnsNamedIn(expr)
		return
	}
	mergeSourceColumnSetInto(q.predicateColumns, sourceColumns)
}

// collectMatchRecognizeCondition records the columns a MATCH_RECOGNIZE
// DEFINE condition reads. A pattern variable qualifies a name as a table
// alias would.
func (q *querySpanExtractor) collectMatchRecognizeCondition(expr oracleast.ExprNode) {
	if expr == nil {
		return
	}
	inCondition := q.inCondition
	q.inCondition = true
	sourceColumns, err := q.extractExprSourceColumnsWithResolver(expr, func(node *oracleast.ColumnRef) analysis.ColumnSet {
		if sourceColumns, ok := q.lookupFieldColumnSource(node.Schema, node.Table, node.Column); ok {
			return sourceColumns
		}
		return q.getFieldColumnSource("", "", node.Column)
	})
	q.inCondition = inCondition
	if err != nil {
		q.recordColumnsNamedIn(expr)
		return
	}
	mergeSourceColumnSetInto(q.predicateColumns, sourceColumns)
}

// collectNestedQueryColumns records the predicate columns of the queries
// nested in node, whose own value only groups or orders the rows.
func (q *querySpanExtractor) collectNestedQueryColumns(node oracleast.Node) {
	oracleast.Inspect(node, func(n oracleast.Node) bool {
		sel, ok := n.(*oracleast.SelectStmt)
		if !ok {
			return true
		}
		if _, err := q.cloneForSubquery().extractSelect(sel); err != nil {
			q.recordColumnsNamedIn(sel)
		}
		return false
	})
}

// setChainFilters reports whether a chain of set operations compares its
// branches' rows. omni nests an unparenthesized chain to the right while
// Oracle evaluates it left to right, so one INTERSECT or MINUS anywhere in
// the chain may compare every branch.
func setChainFilters(stmt *oracleast.SelectStmt) bool {
	for s := stmt; s != nil && s.Op != oracleast.SETOP_NONE; s = s.Rarg {
		switch s.Op {
		case oracleast.SETOP_INTERSECT, oracleast.SETOP_MINUS, oracleast.SETOP_EXCEPT:
			return true
		default:
		}
	}
	return false
}

// joinedColumnNames returns the names a USING or NATURAL join compares, or
// nil for another join.
func joinedColumnNames(join *oracleast.JoinClause, left, right spanTable) []string {
	if left == nil || right == nil {
		return nil
	}
	var names []string
	switch {
	case isNaturalJoin(join.Type):
		inRight := map[string]bool{}
		for _, field := range right.GetQuerySpanResult() {
			inRight[field.Name] = true
		}
		for _, field := range left.GetQuerySpanResult() {
			if inRight[field.Name] {
				names = append(names, field.Name)
			}
		}
	case len(listItems(join.Using)) != 0:
		names = stringList(join.Using)
	default:
	}
	return names
}

// recordJoinedColumn records the column name of one side of a USING or
// NATURAL join.
func (q *querySpanExtractor) recordJoinedColumn(table spanTable, name string) {
	for _, field := range table.GetQuerySpanResult() {
		if field.Name == name {
			mergeSourceColumnSetInto(q.predicateColumns, field.SourceColumns)
			return
		}
	}
	q.recordColumnsNamed("", "", name)
}

// recordColumnsNamedIn over-approximates the columns node reads by name, for
// a condition the extractor could not resolve.
func (q *querySpanExtractor) recordColumnsNamedIn(node oracleast.Node) {
	oracleast.Inspect(node, func(n oracleast.Node) bool {
		if ref, ok := n.(*oracleast.ColumnRef); ok && ref.Column != "*" {
			q.recordColumnsNamed(ref.Schema, ref.Table, ref.Column)
		}
		return true
	})
}

// recordColumnsNamed records every column called columnName that the
// reference could mean: in any visible relation, and in any table the
// statement names. A qualifier that names no visible relation is ignored.
func (q *querySpanExtractor) recordColumnsNamed(schemaName, tableName, columnName string) {
	matches := func(database, table string) bool {
		return (schemaName == "" || strings.EqualFold(schemaName, database)) &&
			(tableName == "" || strings.EqualFold(tableName, table))
	}
	qualifierMatched := false
	if schemaName == "" && tableName == "" {
		for _, items := range [][]analysis.QuerySpanResult{q.selectItems, q.outerSelectItems} {
			named, _ := selectItemsNamed(items, columnName)
			mergeSourceColumnSetInto(q.predicateColumns, named)
		}
	}
	for _, sources := range [][]spanTable{q.tableSourcesFrom, q.outerTableSources} {
		for _, source := range sources {
			if source == nil || !matches(source.GetDatabaseName(), source.GetTableName()) {
				continue
			}
			qualifierMatched = true
			for _, field := range source.GetQuerySpanResult() {
				if strings.EqualFold(field.Name, columnName) {
					mergeSourceColumnSetInto(q.predicateColumns, field.SourceColumns)
				}
			}
		}
	}
	for _, access := range q.accessTables {
		if qualifierMatched && !matches(access.Database, access.Table) {
			continue
		}
		db, err := q.getDatabaseMetadata(access.Database)
		if err != nil || db == nil || !db.HasSchema() {
			continue
		}
		table := db.GetTable(access.Table)
		if table == nil {
			continue
		}
		for _, column := range table.GetColumns() {
			if strings.EqualFold(column.Name, columnName) {
				q.predicateColumns[analysis.ColumnResource{Database: access.Database, Table: table.Name, Column: column.Name}] = true
			}
		}
	}
}

// selectItemsNamed returns the sources of every select item called name.
func selectItemsNamed(items []analysis.QuerySpanResult, name string) (analysis.ColumnSet, bool) {
	sourceColumns := analysis.ColumnSet{}
	found := false
	for _, item := range items {
		if item.Name == name {
			mergeSourceColumnSetInto(sourceColumns, item.SourceColumns)
			found = true
		}
	}
	return sourceColumns, found
}

func mergeSourceColumnSetInto(dst, src analysis.ColumnSet) {
	for column := range src {
		dst[column] = true
	}
}
