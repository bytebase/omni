package analysis

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/catalog"
)

var _ analysis.AccessResolver = Engine

// Accesses reads each statement under the search path QuerySpans reads it
// under.
func (engine) Accesses(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.StatementAccess, error) {
	return resolveStatements(ctx, request, statements, (*querySpanResolver).resolveAccess)
}

// resolveAccess returns what one statement accesses. It names the tables of
// every statement, where a span has those of a query and of an UNLOAD alone.
func (q *querySpanResolver) resolveAccess(statement string) (*analysis.StatementAccess, error) {
	access := &analysis.StatementAccess{
		Type:              analysis.Select,
		Tables:            analysis.ColumnSet{},
		TablesBehindViews: analysis.ColumnSet{},
		Unexpanded:        analysis.ColumnSet{},
	}
	root, err := parseOne(statement)
	if err != nil || root == nil {
		return access, err
	}
	if q.scriptSearchPath != nil {
		q.scriptSearchPath.changes.Apply(root)
	}
	access.Type = accessType(root)
	query, queryType := root, access.Type
	if unload, ok := root.(*ast.UnloadStmt); ok {
		if query, err = parseOne(unload.Query); err != nil || query == nil {
			return access, err
		}
		queryType = accessType(query)
	}
	named, err := q.collectAccessTables(query)
	if err != nil {
		return nil, err
	}
	allSystems, mixed := isMixedQuery(named.tables)
	// A query with a name the metadata has nowhere is answered whatever else it
	// names, as its span is.
	if mixed && queryType == analysis.Select && len(named.missing) == 0 {
		return nil, errMixUserSystemTables
	}
	q.addNames(access.Tables, access.Unexpanded, query, named)
	if allSystems && access.Type == analysis.Select && len(access.Unexpanded) == 0 {
		access.Type, access.Tables = analysis.SelectInfoSchema, analysis.ColumnSet{}
	}
	var known bool
	if access.TablesBehindViews, known, err = q.expandViews(access.Tables, access.Unexpanded); err != nil {
		return nil, err
	}
	// SET and FETCH have the type of a query too.
	if _, ok := root.(*ast.SelectStmt); ok && known && access.Type == analysis.Select && len(access.Unexpanded) == 0 {
		elsewhere, err := q.callsElsewhere(query)
		if err != nil {
			return nil, err
		}
		access.ReadsKnown = !elsewhere
	}
	access.HasConditions = hasConditions(query)
	return access, nil
}

// accessType returns the type of statement root, which is not known for one
// that sets the search path by a call.
func accessType(root ast.Node) analysis.QueryType {
	// A plain EXPLAIN runs nothing, so it calls nothing.
	if explain, ok := root.(*ast.ExplainStmt); (!ok || hasExplainAnalyze(explain)) && callsSearchPathSetConfig(root) {
		return analysis.QueryTypeUnknown
	}
	return querySpanType(root, false /* allSystems */)
}

// parseOne returns the node of the one statement text holds, or nil when it
// holds none.
func parseOne(text string) (ast.Node, error) {
	nodes, err := parseRedshiftSpan(text)
	if err != nil || len(nodes) == 0 {
		return nil, err
	}
	if len(nodes) != 1 {
		return nil, fmt.Errorf("expected exactly 1 statement, got %d", len(nodes))
	}
	return nodes[0], nil
}

// addNames adds to tables the names node holds: named, its tables and views,
// and the table functions it reads rows from. It adds to unexpanded those
// whose own reads the synced metadata does not tell: the functions, and the
// tables it lacks, apart from system tables. An unqualified name it has nowhere
// may be in any schema of the search path, so it is added in each.
func (q *querySpanResolver) addNames(tables, unexpanded analysis.ColumnSet, node ast.Node, named *namedTables) {
	add := func(name analysis.ColumnResource) {
		tables[name] = true
		if !isSystemResource(name) && !q.accessTableExists(name) {
			unexpanded[name] = true
		}
	}
	addAlongPath := func(name analysis.ColumnResource) {
		for _, schema := range q.searchPath {
			name.Schema = schema
			add(name)
		}
	}
	for name := range named.tables {
		if name.Schema == "" && !isSystemResource(name) {
			// Its database is not synced.
			addAlongPath(name)
			continue
		}
		add(name)
	}
	for _, name := range named.missing {
		if !name.locked {
			addAlongPath(name.ColumnResource)
		}
	}
	for _, call := range tableFunctionCalls(node) {
		schema, function := functionCallName(call.Funcname)
		if function == "" || isBuiltinFunction(schema, function) {
			continue
		}
		name := analysis.ColumnResource{Database: q.defaultDatabase, Schema: schema, Table: function}
		if schema != "" {
			tables[name], unexpanded[name] = true, true
			continue
		}
		for _, schema := range q.searchPath {
			name.Schema = schema
			tables[name], unexpanded[name] = true, true
		}
	}
}

// tableFunctionCalls returns the calls of the functions node reads rows from.
func tableFunctionCalls(node ast.Node) []*ast.FuncCall {
	var calls []*ast.FuncCall
	ast.Inspect(node, func(n ast.Node) bool {
		if from, ok := n.(*ast.RangeFunction); ok {
			for _, function := range functionsInFrom(from) {
				if call, ok := function.(*ast.FuncCall); ok {
					calls = append(calls, call)
				}
			}
		}
		return true
	})
	return calls
}

// functionsInFrom returns the expressions a function in FROM reads rows from:
// one, or each of a ROWS FROM.
func functionsInFrom(from *ast.RangeFunction) []ast.Node {
	var functions []ast.Node
	if from.Functions != nil {
		for _, item := range from.Functions.Items {
			// The expression, and the column definitions ROWS FROM gives it.
			if list, ok := item.(*ast.List); ok && len(list.Items) > 0 {
				item = list.Items[0]
			}
			functions = append(functions, item)
		}
	}
	return functions
}

// builtinFunctions holds the names of the functions a call that names no schema
// finds before any of the search path's: those of PostgreSQL, and the ones
// Redshift adds that return rows.
//
// https://docs.aws.amazon.com/redshift/latest/dg/r_System_information_functions.html
var builtinFunctions = sync.OnceValue(func() map[string]bool {
	names := map[string]bool{
		"pg_get_cols":                   true,
		"pg_get_grantee_by_iam_role":    true,
		"pg_get_iam_role_by_user":       true,
		"pg_get_late_binding_view_cols": true,
		"pg_get_session_roles":          true,
	}
	for i := range catalog.BuiltinProcs {
		names[catalog.BuiltinProcs[i].Name] = true
	}
	return names
})

// isBuiltinFunction reports whether a function name, qualified by schema or by
// none, names one Redshift itself defines.
func isBuiltinFunction(schema, name string) bool {
	if schema != "" {
		return isSystemSchema(schema)
	}
	return builtinFunctions()[name]
}

// expandViews returns the tables and views that the views among tables read,
// through views over views, leaving out tables itself, and adds to unexpanded
// those whose own reads it cannot tell. A definition is read in its view's
// database, with an unqualified name looked up in the view's schema first.
// known is false when tables return what the user tables among them all do not
// hold: a system table's rows, or what callsElsewhere reports of a view.
func (q *querySpanResolver) expandViews(tables, unexpanded analysis.ColumnSet) (behind analysis.ColumnSet, known bool, err error) {
	behind, known = analysis.ColumnSet{}, true
	queue := make([]analysis.ColumnResource, 0, len(tables))
	for name := range tables {
		queue = append(queue, name)
	}
	for len(queue) > 0 {
		view := queue[0]
		queue = queue[1:]
		known = known && !isSystemResource(view)
		definition, ok, err := q.viewDefinition(view)
		if err != nil {
			return nil, false, err
		}
		if !ok {
			continue
		}
		query := definedQuery(definition)
		if query == nil {
			unexpanded[view] = true
			continue
		}
		searchPath := append([]string{view.Schema}, slices.DeleteFunc(slices.Clone(q.searchPath), func(schema string) bool { return schema == view.Schema })...)
		inView := newQuerySpanResolver(view.Database, searchPath, q.loadDatabase)
		named, err := inView.collectAccessTables(query)
		if err != nil {
			return nil, false, err
		}
		if known {
			elsewhere, err := inView.callsElsewhere(query)
			if err != nil {
				return nil, false, err
			}
			known = !elsewhere
		}
		reads := analysis.ColumnSet{}
		inView.addNames(reads, unexpanded, query, named)
		for read := range reads {
			if !tables[read] && !behind[read] {
				behind[read] = true
				queue = append(queue, read)
			}
		}
	}
	return behind, known, nil
}

// viewDefinition returns the definition the sync stored for the view or
// materialized view named name, and false when it has neither.
func (q *querySpanResolver) viewDefinition(name analysis.ColumnResource) (string, bool, error) {
	database, err := q.getDatabaseMetadata(name.Database)
	if err != nil {
		return "", false, err
	}
	schema := schemaMetadata(database, name.Schema)
	if view := findFunctionView(schema, name.Table); view != nil {
		return view.GetDefinition(), true, nil
	}
	if view := findFunctionMaterializedView(schema, name.Table); view != nil {
		return view.GetDefinition(), true, nil
	}
	return "", false, nil
}

// definedQuery returns the query of a view's definition, stored alone or in
// its CREATE statement, or nil when the definition is neither.
func definedQuery(definition string) ast.Node {
	node, err := parseOne(definition)
	if err != nil {
		return nil
	}
	switch n := node.(type) {
	case *ast.SelectStmt:
		return n
	case *ast.ViewStmt:
		return n.Query
	case *ast.CreateTableAsStmt:
		return n.Query
	}
	return nil
}

// hasConditions reports whether root has a query with a clause the span's
// PredicateColumns hold the columns of, other than one of constants alone. A
// user-defined function has none: its body is an expression with no FROM.
//
// https://docs.aws.amazon.com/redshift/latest/dg/udf-creating-a-scalar-sql-udf.html
func hasConditions(root ast.Node) bool {
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			found = found || n.Op == ast.SETOP_INTERSECT || n.Op == ast.SETOP_EXCEPT ||
				!constant(n.WhereClause, n.StartWith, n.ConnectBy, n.HavingClause, n.QualifyClause, n.LimitCount, n.LimitOffset)
		case *ast.JoinExpr:
			found = found || n.IsNatural || n.UsingClause != nil || !constant(n.Quals)
		case *ast.JsonAggConstructor:
			found = found || !constant(n.Agg_filter)
		case *ast.FuncCall:
			found = found || !constant(n.AggFilter)
		case *ast.RangeFunction:
			// What a function in FROM is called with decides its rows.
			for _, function := range functionsInFrom(n) {
				if call, ok := function.(*ast.FuncCall); ok {
					function = call.Args
				}
				found = found || !constant(function)
			}
		case *ast.RangeTableFunc, *ast.JsonTable:
			// Its rows are the matches in the document.
			found = true
		default:
		}
		return !found
	})
	return found
}

// constant reports whether nodes are made of literals alone. A node this does
// not list counts as reading something.
func constant(nodes ...ast.Node) bool {
	only := true
	for _, node := range nodes {
		ast.Inspect(node, func(n ast.Node) bool {
			switch n.(type) {
			case nil, *ast.List, *ast.A_Const, *ast.String, *ast.Integer, *ast.Float, *ast.Boolean, *ast.BitString,
				*ast.A_Expr, *ast.BoolExpr, *ast.TypeCast, *ast.TypeName:
			default:
				only = false
			}
			return only
		})
	}
	return only
}
