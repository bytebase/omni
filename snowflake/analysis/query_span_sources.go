package analysis

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

// inspectReads calls visit for the nodes of expr as ast.Inspect does, but for
// the references that read no column: a function's date part and a lambda's
// parameters.
func (q *querySpanExtractor) inspectReads(expr ast.Node, visit func(ast.Node) bool) {
	parts := map[ast.Node]bool{}
	ast.Inspect(expr, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.FuncCallExpr:
			if part := datePart(n); part != nil {
				parts[part] = true
			}
		case *ast.ColumnRef:
			if parts[n] || len(n.Parts) == 1 && q.lambda[normalizeIdentifier(n.Parts[0])] {
				return false
			}
		case *ast.LambdaExpr:
			outer := q.lambda
			q.lambda = make(map[string]bool, len(outer)+len(n.Params))
			maps.Copy(q.lambda, outer)
			for _, param := range n.Params {
				q.lambda[normalizeIdentifier(param)] = true
			}
			q.inspectReads(n.Body, visit)
			q.lambda = outer
			return false
		default:
		}
		return visit(node)
	})
}

// datePartArguments is which argument of a function is a date part, a word
// that names no column even where there is one of its name. Any other function
// takes a date part as a string alone.
//
// https://docs.snowflake.com/en/sql-reference/functions-date-time#supported-date-and-time-parts
var datePartArguments = map[string]int{
	"DATEADD": 0, "DATEDIFF": 0, "DATE_PART": 0, "DATE_TRUNC": 0, "EXTRACT": 0, "LAST_DAY": 1,
	"TIMEADD": 0, "TIMEDIFF": 0, "TIMESTAMPADD": 0, "TIMESTAMPDIFF": 0,
}

// datePart returns the argument of call that is a date part, or nil.
func datePart(call *ast.FuncCallExpr) ast.Node {
	i, ok := datePartArguments[normalizeIdentifier(call.Name.Name)]
	if !ok || !unqualified(&call.Name) || i >= len(call.Args) {
		return nil
	}
	return call.Args[i]
}

// readTables returns what names, the relations the statement node names, are in
// the catalog: each the first of its candidates that is there, or all of them
// when none is.
func (q *querySpanExtractor) readTables(node ast.Node, names []*ast.ObjectName) analysis.ColumnSet {
	tables := analysis.ColumnSet{}
	for _, name := range names {
		candidates := q.candidates(name, !q.inView && searchesPublic(node))
		if len(candidates) > 1 {
			found := slices.IndexFunc(candidates, func(r analysis.ColumnResource) bool {
				_, err := q.resolveTable(r.Database, r.Schema, r.Table)
				return err == nil
			})
			if found >= 0 {
				candidates = candidates[found : found+1]
			}
		}
		for _, r := range candidates {
			tables[r] = true
		}
	}
	return tables
}

// tracedViews holds the views, the streams and the functions a statement reads,
// each traced once, and those being traced.
type tracedViews struct {
	sources   map[analysis.ColumnResource]tableSource
	tracing   map[analysis.ColumnResource]bool
	functions map[*metadata.FunctionMetadata]*userFunction
}

// relation returns table, which the catalog has as r. A column of a view is
// read from the view's and from every column its query reads for it.
func (q *querySpanExtractor) relation(r analysis.ColumnResource, table *Table) (tableSource, error) {
	r.Table = table.Name
	if !table.View && table.StreamOf == nil {
		return &catalogTable{Database: r.Database, Schema: r.Schema, Name: table.Name, Columns: table.Columns}, nil
	}
	if source, ok := q.views.sources[r]; ok {
		return source, nil
	}
	if q.views.tracing[r] {
		return nil, fmt.Errorf("the view %s reads itself", r)
	}
	q.views.tracing[r] = true
	defer delete(q.views.tracing, r)

	trace := q.traceView
	if table.StreamOf != nil {
		trace = q.traceStream
	}
	source, err := trace(r, table)
	if err != nil {
		return nil, err
	}
	q.views.sources[r] = source
	return source, nil
}

// traceView resolves the query of the view r in the view's own schema.
//
// https://docs.snowflake.com/en/sql-reference/name-resolution
func (q *querySpanExtractor) traceView(r analysis.ColumnResource, view *Table) (tableSource, error) {
	query, names, err := viewQuery(view.Definition)
	if err != nil {
		// Only a role that owns a secure view sees its definition.
		return nil, fmt.Errorf("the columns that the view %s reads are not known: %w", r, err)
	}
	v := q.definitionExtractor(r.Database, r.Schema, view.Definition)

	source := &derivedTable{Database: r.Database, Schema: r.Schema, Name: r.Table}
	if sources := sourcesOf(query); v.readsSystemAlone(sources) {
		for _, name := range view.Columns {
			source.Columns = append(source.Columns, analysis.QuerySpanResult{Name: name, SourceColumns: analysis.ColumnSet{}, IsPlainField: true})
		}
	} else {
		result, err := v.extractLineage(query, sources)
		if err = cmp.Or(err, v.untraced); err != nil {
			return nil, fmt.Errorf("failed to trace the view %s: %w", r, err)
		}
		source.Columns = slices.Clone(result.querySpanResult())
	}
	if len(view.Columns) > 0 {
		names = view.Columns
	}
	if len(names) > 0 && len(names) != len(source.Columns) {
		return nil, fmt.Errorf("the view %s has %d columns and its query returns %d", r, len(names), len(source.Columns))
	}
	for i := range source.Columns {
		column := &source.Columns[i]
		if len(names) > 0 {
			column.Name = names[i]
		}
		own := r
		own.Column = column.Name
		column.SourceColumns, _ = mergeColumnSet(column.SourceColumns, analysis.ColumnSet{own: true})
	}
	return source, nil
}

// definitionExtractor returns an extractor for text, the query of a view or a
// function in schema, which shares what q traced.
func (q *querySpanExtractor) definitionExtractor(database, schema, text string) *querySpanExtractor {
	v := newQuerySpanExtractor(database, schema, q.resolveTable, q.ignoreCaseSensitive)
	v.resolveFunctions, v.statementText, v.views, v.inView = q.resolveFunctions, text, q.views, true
	return v
}

// viewQuery returns the query of a view, which is what a sync stores as its
// definition, and the names definition gives the columns, if any: a CREATE VIEW,
// as an earlier sync stored it, can.
func viewQuery(definition string) (query ast.Node, names []string, err error) {
	file, err := parser.Parse(definition)
	if err != nil {
		return nil, nil, err
	}
	if len(file.Stmts) != 1 {
		return nil, nil, errors.New("the catalog has no definition of it")
	}
	var columns []*ast.ViewColumn
	switch n := file.Stmts[0].(type) {
	case *ast.CreateViewStmt:
		query, columns = n.Query, n.Columns
	case *ast.CreateMaterializedViewStmt:
		query, columns = n.Query, n.Columns
	default:
		if !isQuery(n) {
			return nil, nil, errors.New("its definition is no query")
		}
		query = n
	}
	for _, column := range columns {
		names = append(names, normalizeIdentifier(column.Name))
	}
	return query, names, nil
}

// changeColumns and viewChangeColumns are what the changes of a table and of a
// view add to its columns, in order.
//
// https://docs.snowflake.com/en/user-guide/streams-intro#stream-columns
var (
	changeColumns     = []string{"METADATA$ACTION", "METADATA$ISUPDATE", "METADATA$ROW_ID"}
	viewChangeColumns = []string{"METADATA$ROW_ID", "METADATA$ACTION", "METADATA$ISUPDATE"}
)

// traceStream resolves the relation whose changes the stream r reads.
func (q *querySpanExtractor) traceStream(r analysis.ColumnResource, stream *Table) (tableSource, error) {
	of := tableResource(stream.StreamOf, r.Database, r.Schema)
	table, err := q.resolveTable(of.Database, of.Schema, of.Table)
	if err != nil {
		return nil, err
	}
	source, err := q.relation(of, table)
	if err != nil {
		return nil, err
	}
	added := changeColumns
	if table.View {
		added = viewChangeColumns
	}
	changes := withChangeColumns(source, added)
	changes.Database, changes.Schema, changes.Name = r.Database, r.Schema, r.Table
	return changes, nil
}

// withChangeColumns returns source with the columns that reading its changes
// adds.
func withChangeColumns(source tableSource, added []string) *derivedTable {
	changes := &derivedTable{Database: source.databaseName(), Schema: source.schemaName(), Name: source.tableName()}
	changes.Columns = slices.Clone(source.querySpanResult())
	for _, name := range added {
		changes.Columns = append(changes.Columns, analysis.QuerySpanResult{Name: name, SourceColumns: analysis.ColumnSet{}})
	}
	return changes
}

// valuesTable returns the columns of a VALUES clause, COLUMN1 and up.
//
// https://docs.snowflake.com/en/sql-reference/constructs/values
func (q *querySpanExtractor) valuesTable(values *ast.ValuesClause) (*derivedTable, error) {
	table := &derivedTable{}
	for _, row := range values.Rows {
		for i, value := range row {
			sources, err := q.collectSourceColumnsFromExpr(value)
			if err != nil {
				return nil, err
			}
			if i == len(table.Columns) {
				table.Columns = append(table.Columns, analysis.QuerySpanResult{Name: "COLUMN" + strconv.Itoa(i+1)})
			}
			table.Columns[i].SourceColumns, _ = mergeColumnSet(table.Columns[i].SourceColumns, sources)
		}
	}
	return table, nil
}

// spreadColumns returns the columns that ** makes of an array: one for each
// element, which only the text of an array states.
//
// https://docs.snowflake.com/en/sql-reference/operators-expansion
func (q *querySpanExtractor) spreadColumns(spread *ast.UnaryExpr) ([]analysis.QuerySpanResult, error) {
	array, ok := spread.Expr.(*ast.ArrayLiteralExpr)
	if !ok {
		return nil, fmt.Errorf("the text of the statement does not say how many columns %s returns", q.sourceText(spread))
	}
	var columns []analysis.QuerySpanResult
	for i, element := range array.Elements {
		sources, err := q.collectSourceColumnsFromExpr(element)
		if err != nil {
			return nil, err
		}
		name := fmt.Sprintf("%s[%d]", strings.ToUpper(q.sourceText(spread)), i+1)
		columns = append(columns, analysis.QuerySpanResult{Name: name, SourceColumns: sources})
	}
	return columns, nil
}

// tableFunctionColumns are the columns of the built-in table functions that
// return rows made from their arguments.
//
// https://docs.snowflake.com/en/user-guide/data-load-dirtables-query
// https://docs.snowflake.com/en/sql-reference/functions/flatten
// https://docs.snowflake.com/en/sql-reference/functions/split_to_table
// https://docs.snowflake.com/en/sql-reference/functions/strtok_split_to_table
var tableFunctionColumns = map[string][]string{
	"DIRECTORY":             {"RELATIVE_PATH", "SIZE", "LAST_MODIFIED", "MD5", "ETAG", "FILE_URL"},
	"FLATTEN":               {"SEQ", "KEY", "PATH", "INDEX", "VALUE", "THIS"},
	"SPLIT_TO_TABLE":        {"SEQ", "INDEX", "VALUE"},
	"STRTOK_SPLIT_TO_TABLE": {"SEQ", "INDEX", "VALUE"},
}

// tableFunction returns the relation of a table function in FROM: a user-defined
// one, or a built-in one, whose columns are known for the functions above alone
// and read its arguments. The function returns rows for each of its argument
// values, so they are predicate columns too. An argument may name any relation
// before it in FROM.
func (q *querySpanExtractor) tableFunction(call *ast.FuncCallExpr) (*derivedTable, error) {
	var prior []analysis.QuerySpanResult
	for _, member := range q.fromScopes[len(q.fromScopes)-1].members {
		prior = append(prior, member.querySpanResult()...)
	}
	restore := q.withFromSource(&derivedTable{Columns: prior})
	defer restore()

	if table, err := q.userTable(call); table != nil || err != nil {
		q.untraced = cmp.Or(q.untraced, err)
		return table, err
	}
	name := normalizeIdentifier(call.Name.Name)
	table := &derivedTable{Name: name}
	if !unqualified(&call.Name) || tableFunctionColumns[name] == nil {
		q.collectConditionColumns(call)
		return table, nil
	}
	// A query in an argument is read once: twice at each level would take twice
	// as long for each function nested in another's argument.
	sources, err := q.collectSourceColumnsFromExpr(call)
	if err != nil {
		return nil, err
	}
	mergeSourceColumnSetInto(q.predicateColumns, sources)
	for _, column := range tableFunctionColumns[name] {
		table.Columns = append(table.Columns, analysis.QuerySpanResult{Name: column, SourceColumns: sources})
	}
	return table, nil
}

// extractClauseTable returns the relation that ref's PIVOT, UNPIVOT or
// MATCH_RECOGNIZE makes of what stands before it, whose name and alias it hides.
func (q *querySpanExtractor) extractClauseTable(ref *ast.TableRef) (tableSource, error) {
	source := ref.Nested
	if source == nil {
		bare := *ref
		bare.Pivot, bare.Unpivot, bare.MatchRecognize = nil, nil, nil
		bare.Alias, bare.Columns = ast.Ident{}, nil
		source = &bare
	}
	input, err := q.extractTableSourceFromTableRef(source)
	if err != nil {
		return nil, err
	}
	restore := q.withFromSource(input)
	defer restore()

	var columns []analysis.QuerySpanResult
	alias := ref.Alias
	switch {
	case ref.Pivot != nil:
		alias = ref.Pivot.Alias
		columns, err = q.pivotColumns(input, ref.Pivot)
	case ref.Unpivot != nil:
		alias = ref.Unpivot.Alias
		columns, err = unpivotColumns(input, ref.Unpivot)
	default:
		alias = ref.MatchRecognize.Alias
		columns, err = q.matchColumns(input, ref.MatchRecognize)
	}
	if err != nil {
		return nil, err
	}
	return aliased(alias, ref.Columns, columns), nil
}

// pivotColumns returns the columns of input that pivot does not read, then one
// for each value of the pivot column.
//
// https://docs.snowflake.com/en/sql-reference/constructs/pivot
func (q *querySpanExtractor) pivotColumns(input tableSource, pivot *ast.PivotClause) ([]analysis.QuerySpanResult, error) {
	if pivot.In == nil || pivot.In.Kind != ast.PivotInValues {
		return nil, errors.New("the columns of a PIVOT whose values the text does not list are not supported for query span extraction yet")
	}
	read, sources := map[string]bool{}, analysis.ColumnSet{}
	var readErr error
	for _, node := range []ast.Node{pivot.Agg, pivot.ForColumn, pivot.DefaultVal} {
		if node == nil {
			continue
		}
		q.inspectReads(node, func(node ast.Node) bool {
			field, ok, err := q.resolveColumn(node)
			if ok {
				readErr = cmp.Or(readErr, err)
				read[field.Name] = true
				mergeSourceColumnSetInto(sources, field.SourceColumns)
			}
			return !ok
		})
	}
	if readErr != nil {
		return nil, readErr
	}
	columns := slices.DeleteFunc(slices.Clone(input.querySpanResult()), func(c analysis.QuerySpanResult) bool { return read[c.Name] })
	for _, value := range pivot.In.Values {
		columns = append(columns, analysis.QuerySpanResult{Name: q.pivotName(value, pivot.AggAlias), SourceColumns: sources})
	}
	return columns, nil
}

// pivotName is the name of value's column: its alias, or else the value as
// Snowflake writes it, with the aggregate's alias after either.
func (q *querySpanExtractor) pivotName(value *ast.PivotValue, aggregate ast.Ident) string {
	suffix := ""
	if !aggregate.IsEmpty() {
		suffix = "_" + normalizeIdentifier(aggregate)
	}
	if !value.Alias.IsEmpty() {
		return normalizeIdentifier(value.Alias) + suffix
	}
	if literal, ok := value.Value.(*ast.Literal); ok {
		switch literal.Kind {
		case ast.LitString:
			return "'" + strings.ReplaceAll(literal.Value, "'", "''") + suffix + "'"
		case ast.LitInt, ast.LitFloat:
			if number, err := strconv.ParseFloat(literal.Value, 64); err == nil {
				return strconv.FormatFloat(number, 'f', -1, 64) + suffix
			}
		default:
		}
	}
	return strings.ToUpper(q.sourceText(value.Value)) + suffix
}

// unpivotColumns returns the columns of input that unpivot does not list, then
// the one of the listed columns' names and the one of their values.
//
// https://docs.snowflake.com/en/sql-reference/constructs/unpivot
func unpivotColumns(input tableSource, unpivot *ast.UnpivotClause) ([]analysis.QuerySpanResult, error) {
	value := analysis.QuerySpanResult{Name: normalizeIdentifier(unpivot.ValueColumn), SourceColumns: analysis.ColumnSet{}}
	columns := slices.Clone(input.querySpanResult())
	for _, listed := range unpivot.Columns {
		name := normalizeIdentifier(listed.Column)
		i := slices.IndexFunc(columns, func(c analysis.QuerySpanResult) bool { return c.Name == name })
		if i < 0 {
			return nil, fmt.Errorf("no matching column %q in UNPIVOT", name)
		}
		mergeSourceColumnSetInto(value.SourceColumns, columns[i].SourceColumns)
		columns = slices.Delete(columns, i, i+1)
	}
	names := analysis.QuerySpanResult{Name: normalizeIdentifier(unpivot.NameColumn), SourceColumns: analysis.ColumnSet{}}
	return append(columns, names, value), nil
}

// matchColumns returns the partition columns of match, or every column of input
// where it returns all rows, then its measures.
//
// https://docs.snowflake.com/en/sql-reference/constructs/match_recognize
func (q *querySpanExtractor) matchColumns(input tableSource, match *ast.MatchRecognizeClause) ([]analysis.QuerySpanResult, error) {
	// A measure and a condition may name a column of the rows a symbol of the
	// pattern matched, as in UP.AMOUNT.
	scope := len(q.fromScopes) - 1
	members, pseudo := q.fromScopes[scope].members, q.fromScopes[scope].pseudo
	defer func() { q.fromScopes[scope].members, q.fromScopes[scope].pseudo = members, pseudo }()
	q.fromScopes[scope].members = nil
	q.fromScopes[scope].pseudo = map[string]bool{"CLASSIFIER": true, "MATCH_NUMBER": true, "MATCH_SEQUENCE_NUMBER": true}
	for _, symbol := range patternSymbols(match) {
		q.addJoinMember(nil, &derivedTable{Name: symbol, Columns: input.querySpanResult()})
	}
	for _, define := range match.Define {
		q.collectConditionColumns(define.Cond)
	}

	var columns []analysis.QuerySpanResult
	if match.RowsPerMatch != nil && match.RowsPerMatch.Kind == ast.AllRowsPerMatch {
		columns = slices.Clone(input.querySpanResult())
	} else {
		for _, partition := range match.PartitionBy {
			_, column, err := q.extractQuerySpanResultFromTargetExpr(partition)
			if err != nil {
				return nil, err
			}
			columns = append(columns, column)
		}
	}
	for _, measure := range match.Measures {
		sources, err := q.collectSourceColumnsFromExpr(measure.Expr)
		if err != nil {
			return nil, err
		}
		columns = append(columns, analysis.QuerySpanResult{Name: normalizeIdentifier(measure.Alias), SourceColumns: sources})
	}
	return columns, nil
}

// patternSymbols returns the symbols that the pattern of match and its DEFINE
// name.
func patternSymbols(match *ast.MatchRecognizeClause) []string {
	var symbols []string
	if match.Pattern != nil {
		for _, word := range strings.FieldsFunc(match.Pattern.Raw, func(r rune) bool {
			return r != '_' && r != '$' && !unicode.IsLetter(r) && !unicode.IsDigit(r)
		}) {
			symbols = append(symbols, strings.ToUpper(word))
		}
	}
	for _, define := range match.Define {
		symbols = append(symbols, normalizeIdentifier(define.Symbol))
	}
	return symbols
}
