package analysis

import (
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/snowflake/ast"
)

// collectSelectPredicates records the columns that decide which rows a SELECT
// returns: those its conditions and row limits read, and the conditions of
// the queries nested in its other clauses. The GROUP BY, ORDER BY and window
// keys only group or order rows. Snowflake evaluates the conditions on
// unmasked values, so they decide which rows come back even when masked.
func (q *querySpanExtractor) collectSelectPredicates(stmt *ast.SelectStmt) {
	q.collectConditionColumns(stmt.Top)
	q.collectConditionColumns(stmt.Where)
	if stmt.GroupBy != nil {
		for _, item := range stmt.GroupBy.Items {
			q.collectNestedQueryColumns(item)
		}
	}
	q.collectConditionColumns(stmt.Having)
	q.collectConditionColumns(stmt.Qualify)
	q.collectConditionColumns(stmt.StartWith)
	for _, condition := range stmt.ConnectBy {
		q.collectConditionColumns(condition)
	}
	q.collectTailPredicates(stmt.OrderBy, stmt.Limit, stmt.Offset, stmt.Fetch)
}

// collectTailPredicates records the columns the clauses that end a query read
// to decide which rows return.
func (q *querySpanExtractor) collectTailPredicates(orderBy []*ast.OrderItem, limit, offset ast.Node, fetch *ast.FetchClause) {
	for _, item := range orderBy {
		if item != nil {
			q.collectNestedQueryColumns(item.Expr)
		}
	}
	q.collectConditionColumns(limit)
	q.collectConditionColumns(offset)
	if fetch != nil {
		q.collectConditionColumns(fetch.Count)
	}
}

// recordSetOperationOutputs records the output columns of the branches of an
// INTERSECT or EXCEPT, which keeps a row by whether the other branch has it.
func (q *querySpanExtractor) recordSetOperationOutputs(op ast.SetOp, branches ...*derivedTable) {
	if op != ast.SetOpIntersect && op != ast.SetOpExcept {
		return
	}
	for _, branch := range branches {
		for _, column := range branch.querySpanResult() {
			mergeSourceColumnSetInto(q.predicateColumns, column.SourceColumns)
		}
	}
}

// collectJoinConditions records the columns a join's ON and ASOF
// MATCH_CONDITION read, resolved against the joined relations.
func (q *querySpanExtractor) collectJoinConditions(join *ast.JoinExpr, joined tableSource) {
	if join.On == nil && join.MatchCondition == nil {
		return
	}
	restore := q.withFromSource(joined)
	defer restore()
	q.collectConditionColumns(join.On)
	q.collectConditionColumns(join.MatchCondition)
}

// collectTableFunctionArguments records the columns a table function in FROM
// reads, such as FLATTEN's input: the function returns rows for each of its
// argument values. An argument may name any relation before it in FROM.
func (q *querySpanExtractor) collectTableFunctionArguments(call *ast.FuncCallExpr) {
	var prior []analysis.QuerySpanResult
	for _, member := range q.fromScopes[len(q.fromScopes)-1].members {
		prior = slices.Concat(prior, member.querySpanResult())
	}
	restore := q.withFromSource(&derivedTable{Columns: prior})
	defer restore()
	q.collectConditionColumns(call)
}

// withFromSource makes source the FROM relation of the SELECT whose FROM
// clause is being extracted, until the returned function restores it.
func (q *querySpanExtractor) withFromSource(source tableSource) func() {
	// Nested queries may grow the slice, so the scope is addressed by index.
	i := len(q.fromScopes) - 1
	saved := q.fromScopes[i].source
	q.fromScopes[i].source = source
	return func() { q.fromScopes[i].source = saved }
}

// collectConditionColumns records the columns expr reads, the outputs of the
// subqueries it compares, and the conditions nested in it.
func (q *querySpanExtractor) collectConditionColumns(expr ast.Node) {
	if expr == nil {
		return
	}
	inCondition := q.inCondition
	q.inCondition = true
	q.conditionColumns(expr, nil)
	q.inCondition = inCondition
}

// conditionColumns records the columns expr reads. bound holds the parameters
// of the lambdas enclosing expr, which name no column.
func (q *querySpanExtractor) conditionColumns(expr ast.Node, bound map[string]bool) {
	ast.Inspect(expr, func(node ast.Node) bool {
		if ref, ok := identifierColumn(node); ok {
			if ref == nil || !q.recordResolvedColumn(ref) {
				q.setUntraced(node)
			}
			return false
		}
		switch n := node.(type) {
		case *ast.ColumnRef:
			q.recordColumnRef(n, bound)
			return false
		case *ast.StarExpr:
			columns, err := q.starColumns(n)
			if err != nil {
				q.setUntraced(n)
			}
			for _, column := range columns {
				mergeSourceColumnSetInto(q.predicateColumns, column.SourceColumns)
			}
			return false
		case *ast.DollarRef:
			if n.Positional {
				if field, err := q.resolvePositionalRef(n); err == nil {
					mergeSourceColumnSetInto(q.predicateColumns, field.SourceColumns)
				}
			}
			return false
		case *ast.LambdaExpr:
			inner := make(map[string]bool, len(bound)+len(n.Params))
			for name := range bound {
				inner[name] = true
			}
			for _, param := range n.Params {
				inner[normalizeIdentifier(param)] = true
			}
			q.conditionColumns(n.Body, inner)
			return false
		case *ast.SubqueryExpr:
			q.collectNestedQuery(n.Query, true)
			return false
		case *ast.ExistsExpr:
			q.collectNestedQuery(n.Query, false)
			return false
		default:
			return true
		}
	})
}

// collectNestedQueryColumns records the predicate columns of the queries
// nested in node, whose own value only groups or orders the rows.
func (q *querySpanExtractor) collectNestedQueryColumns(node ast.Node) {
	if node == nil {
		return
	}
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SubqueryExpr:
			q.collectNestedQuery(n.Query, false)
			return false
		case *ast.ExistsExpr:
			q.collectNestedQuery(n.Query, false)
			return false
		default:
			return true
		}
	})
}

// collectNestedQuery extracts a nested query, which records its own predicate
// columns, and records its output when a condition compares it. A query that
// cannot be resolved has every column it names recorded by name.
func (q *querySpanExtractor) collectNestedQuery(query ast.Node, compared bool) {
	inCondition, outputInCondition := q.inCondition, q.outputInCondition
	q.outputInCondition = inCondition || outputInCondition
	q.inCondition = false
	table, err := q.extractPseudoTableFromQueryNode(query)
	q.inCondition, q.outputInCondition = inCondition, outputInCondition
	if err != nil {
		q.recordColumnsNamedIn(query)
		return
	}
	if !compared || table == nil {
		return
	}
	for _, column := range table.querySpanResult() {
		mergeSourceColumnSetInto(q.predicateColumns, column.SourceColumns)
	}
}

// recordColumnRef records the columns ref reads: those of the column or the
// select item it resolves to, else every column it could mean by name.
func (q *querySpanExtractor) recordColumnRef(ref *ast.ColumnRef, bound map[string]bool) {
	_, _, table, column := normalizeColumnRef(ref)
	if len(ref.Parts) == 1 && bound[column] {
		return
	}
	if !q.recordResolvedColumn(ref) {
		q.recordColumnsNamed(table, column)
	}
}

// recordResolvedColumn records the columns behind the one ref resolves to in
// the innermost FROM scope that has it, else behind the select item it names.
// It reports whether ref names either.
func (q *querySpanExtractor) recordResolvedColumn(ref *ast.ColumnRef) bool {
	database, schema, table, column := normalizeColumnRef(ref)
	if field, err := q.getField(database, schema, table, column); err == nil {
		mergeSourceColumnSetInto(q.predicateColumns, field.SourceColumns)
		return true
	}
	if table == "" {
		// Snowflake lets a condition name a select-list alias.
		for i := len(q.fromScopes) - 1; i >= 0; i-- {
			for _, item := range q.fromScopes[i].items {
				if item.Name == column {
					mergeSourceColumnSetInto(q.predicateColumns, item.SourceColumns)
					return true
				}
			}
		}
	}
	return false
}

// recordColumnsNamedIn over-approximates the columns node reads by name, for
// a nested query that could not be resolved.
func (q *querySpanExtractor) recordColumnsNamedIn(node ast.Node) {
	ast.Inspect(node, func(n ast.Node) bool {
		ref, ok := identifierColumn(n)
		if ok && ref == nil {
			q.setUntraced(n)
			return false
		}
		if !ok {
			ref, ok = n.(*ast.ColumnRef)
		}
		if ok {
			_, _, table, column := normalizeColumnRef(ref)
			q.recordColumnsNamed(table, column)
		}
		return !ok
	})
}

// recordColumnsNamed records every column called column that a reference
// could mean: in any visible relation or select list, and in any table the
// statement names. A qualifier that names a visible relation limits the
// tables to the ones it names.
func (q *querySpanExtractor) recordColumnsNamed(table, column string) {
	qualifierMatched := false
	for _, scope := range q.fromScopes {
		for _, source := range scope.candidates(true) {
			if table != "" {
				if !strings.EqualFold(source.tableName(), table) {
					continue
				}
				qualifierMatched = true
			}
			for _, field := range columnsNamed(source, func(name string) bool { return strings.EqualFold(name, column) }) {
				mergeSourceColumnSetInto(q.predicateColumns, field.SourceColumns)
			}
		}
		if table == "" {
			for _, item := range scope.items {
				if strings.EqualFold(item.Name, column) {
					mergeSourceColumnSetInto(q.predicateColumns, item.SourceColumns)
				}
			}
		}
	}
	for access := range q.accessTables {
		if table != "" && qualifierMatched && !strings.EqualFold(access.Table, table) {
			continue
		}
		catalog := q.accessTableColumns(access)
		if catalog == nil {
			continue
		}
		for _, name := range catalog.Columns {
			if strings.EqualFold(name, column) {
				q.predicateColumns[analysis.ColumnResource{Database: catalog.Database, Schema: catalog.Schema, Table: catalog.Name, Column: name}] = true
			}
		}
	}
}

// accessTableColumns returns the catalog table a statement names, or nil when
// the catalog has no such table, as for a CTE name.
func (q *querySpanExtractor) accessTableColumns(access analysis.ColumnResource) *catalogTable {
	if table, ok := q.tableColumns[access]; ok {
		return table
	}
	var result *catalogTable
	if q.resolveTable != nil {
		if table, err := q.resolveTable(access.Database, access.Schema, access.Table); err == nil && table != nil {
			result = &catalogTable{Database: access.Database, Schema: access.Schema, Name: table.Name, Columns: table.Columns}
		}
	}
	q.tableColumns[access] = result
	return result
}

func mergeSourceColumnSetInto(dst, src analysis.ColumnSet) {
	for column := range src {
		dst[column] = true
	}
}
