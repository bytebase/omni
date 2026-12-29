package analysis

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/ast"
	"github.com/bytebase/omni/pg/catalog"
)

var _ analysis.AccessResolver = Engine

// Accesses reads each statement under the search path QuerySpans reads it
// under.
func (engine) Accesses(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.StatementAccess, error) {
	return resolveStatements(ctx, request, statements, (*querySpanExtractor).resolveAccess)
}

// resolveAccess returns what one statement accesses.
func (e *querySpanExtractor) resolveAccess(statement string) (*analysis.StatementAccess, error) {
	root, access, missing, err := e.getAccess(statement)
	if err != nil {
		return nil, err
	}
	switch access.Type {
	case analysis.DML, analysis.DDL, analysis.Explain:
	default:
		if function := dblinkRead(root); function != "" {
			return nil, fmt.Errorf("%s reads the tables of another server, which cannot be authorized here", function)
		}
	}
	access.Unexpanded = analysis.ColumnSet{}
	if err := e.addUnknownNames(access.Tables, access.Unexpanded, root, missing, e.searchPath); err != nil {
		return nil, err
	}
	if access.Type == analysis.SelectInfoSchema && len(access.Unexpanded) > 0 {
		access.Type = analysis.Select
	}
	access.TablesBehindViews, err = e.expandViews(access.Tables, access.Unexpanded)
	if err != nil {
		return nil, err
	}
	access.HasConditions, err = e.hasConditions(root)
	if err != nil {
		return nil, err
	}
	return access, nil
}

// getAccess parses one statement, records its search path change, and returns
// its node and the part of its access that its span holds too: Type,
// ExplainAnalyze, and in Tables the names the synced metadata has. missing
// holds the other names, as written.
func (e *querySpanExtractor) getAccess(statement string) (root ast.Node, access *analysis.StatementAccess, missing []analysis.ColumnResource, err error) {
	nodes, err := parseNodes(statement)
	if err != nil {
		return nil, nil, nil, err
	}
	if len(nodes) != 1 {
		return nil, nil, nil, fmt.Errorf("expected exactly 1 statement, got %d", len(nodes))
	}
	root = nodes[0]
	if e.scriptSearchPath != nil {
		e.scriptSearchPath.apply(root)
	}
	tables, missing, err := e.relationsNamed(root, e.searchPath)
	if err != nil {
		return nil, nil, nil, err
	}
	access = &analysis.StatementAccess{Tables: analysis.ColumnSet{}}
	for _, table := range tables {
		access.Tables[table] = true
	}
	allSystems, mixed := isMixedQuery(access.Tables)
	if mixed {
		return nil, nil, nil, errMixUserSystemTables
	}
	access.Type, access.ExplainAnalyze = classifyQueryType(root, allSystems)
	// A plain EXPLAIN runs nothing, so it calls nothing.
	if callsSearchPathSetConfig(root) && (access.Type != analysis.Explain || access.ExplainAnalyze) {
		access.Type = analysis.QueryTypeUnknown
	}
	return root, access, missing, nil
}

// addUnknownNames adds to tables the names node holds whose own reads the
// synced metadata does not tell: missing, the relations it lacks, and the table
// functions node reads rows from. It adds them to unexpanded as well, apart
// from system relations. An unqualified name the metadata has nowhere may be in
// any schema of searchPath, so it is added in each.
func (e *querySpanExtractor) addUnknownNames(tables, unexpanded analysis.ColumnSet, node ast.Node, missing []analysis.ColumnResource, searchPath []string) error {
	database, err := e.getDatabaseMetadata(e.defaultDatabase)
	if err != nil {
		return err
	}
	add := func(name analysis.ColumnResource, schemas []string) {
		for _, schema := range schemas {
			name.Schema = schema
			tables[name] = true
			if !IsSystemSchema(schema) {
				unexpanded[name] = true
			}
		}
	}
	for _, name := range missing {
		if name.Schema == "" && catalog.IsSystemRelation("pg_catalog", name.Table) {
			// One the lists behind isSystemResource lack.
			tables[name] = true
			continue
		}
		add(name, schemasOf(name.Schema, searchPath))
	}
	for _, call := range tableFunctionCalls(node) {
		schema, name := functionName(call)
		schemas := functionSchemas(database, call, searchPath)
		if len(schemas) == 0 {
			if isBuiltinFunction(call) {
				continue
			}
			schemas = schemasOf(schema, searchPath)
		}
		add(analysis.ColumnResource{Database: e.defaultDatabase, Table: name}, schemas)
	}
	return nil
}

// functionName returns the name of the function call calls and the schema that
// qualifies it, or "" for either it does not have.
func functionName(call *ast.FuncCall) (schema, name string) {
	written := astStrings(call.Funcname)
	if len(written) > 1 {
		schema = written[len(written)-2]
	}
	if len(written) > 0 {
		name = written[len(written)-1]
	}
	return schema, name
}

// functionSchemas returns the schemas the function call calls may be in, of
// those where database has one of its name. A name built in may have an
// overload in the search path, which a call whose arguments fit it better runs.
func functionSchemas(database database, call *ast.FuncCall, searchPath []string) []string {
	if database == nil {
		return nil
	}
	schema, name := functionName(call)
	return slices.DeleteFunc(schemasOf(schema, searchPath), func(schema string) bool {
		return len(database.SearchFunctions([]string{schema}, name)) == 0
	})
}

// schemasOf returns the schemas a name qualified by schema, or by none, may be
// in. The user $user stands for is not known here.
func schemasOf(schema string, searchPath []string) []string {
	if schema != "" {
		return []string{schema}
	}
	schemas := slices.DeleteFunc(slices.Clone(searchPath), func(s string) bool { return s == "$user" })
	if len(schemas) == 0 {
		return []string{""}
	}
	return schemas
}

// tableFunctionCalls returns the calls of the functions node reads rows from.
func tableFunctionCalls(node ast.Node) []*ast.FuncCall {
	var calls []*ast.FuncCall
	ast.Inspect(node, func(n ast.Node) bool {
		if from, ok := n.(*ast.RangeFunction); ok {
			for _, function := range functionsInFrom(from) {
				if call, ok := function.(*ast.FuncCall); ok && len(astStrings(call.Funcname)) > 0 {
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
				functions = append(functions, list.Items[0])
			}
		}
	}
	return functions
}

// expandViews returns the tables and views that the views among tables read,
// through views over views, leaving out tables itself, and adds to unexpanded
// those whose own reads it cannot tell. A definition's unqualified name is
// looked up in the view's own schema first.
func (e *querySpanExtractor) expandViews(tables, unexpanded analysis.ColumnSet) (analysis.ColumnSet, error) {
	behind := analysis.ColumnSet{}
	queue := sortedColumnSet(tables)
	for len(queue) > 0 {
		view := queue[0]
		queue = queue[1:]
		definition, ok, err := e.viewDefinition(view)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		query := definedQuery(definition)
		if query == nil {
			unexpanded[view] = true
			continue
		}
		searchPath := []string{view.Schema}
		for _, schema := range e.searchPath {
			if schema != view.Schema {
				searchPath = append(searchPath, schema)
			}
		}
		known, missing, err := e.relationsNamed(query, searchPath)
		if err != nil {
			return nil, err
		}
		reads := analysis.ColumnSet{}
		for _, table := range known {
			reads[table] = true
		}
		if err := e.addUnknownNames(reads, unexpanded, query, missing, searchPath); err != nil {
			return nil, err
		}
		for _, read := range sortedColumnSet(reads) {
			if !tables[read] && !behind[read] {
				behind[read] = true
				queue = append(queue, read)
			}
		}
	}
	return behind, nil
}

// viewDefinition returns the definition the sync stored for the view or
// materialized view named name, and false when it has neither.
func (e *querySpanExtractor) viewDefinition(name analysis.ColumnResource) (string, bool, error) {
	if name.Database != e.defaultDatabase {
		return "", false, nil
	}
	database, err := e.getDatabaseMetadata(name.Database)
	if err != nil || database == nil {
		return "", false, err
	}
	for _, schema := range database.Metadata().GetSchemas() {
		if schema.GetName() != name.Schema {
			continue
		}
		for _, view := range schema.GetViews() {
			if view.GetName() == name.Table {
				return view.GetDefinition(), true, nil
			}
		}
		for _, view := range schema.GetMaterializedViews() {
			if view.GetName() == name.Table {
				return view.GetDefinition(), true, nil
			}
		}
	}
	return "", false, nil
}

// definedQuery returns the query of a view's definition, stored alone or in
// its CREATE statement, or nil when the definition is neither.
func definedQuery(definition string) ast.Node {
	nodes, err := parseNodes(definition)
	if err != nil || len(nodes) != 1 {
		return nil
	}
	switch n := nodes[0].(type) {
	case *ast.SelectStmt:
		return n
	case *ast.ViewStmt:
		return n.Query
	case *ast.CreateTableAsStmt:
		return n.Query
	}
	return nil
}

// dblinkRead returns the function of the dblink extension through which node
// runs a query on another server, or "".
//
// https://www.postgresql.org/docs/18/dblink.html
func dblinkRead(node ast.Node) string {
	found := ""
	ast.Inspect(node, func(n ast.Node) bool {
		if call, ok := n.(*ast.FuncCall); ok {
			switch _, name := functionName(call); name {
			case "dblink", "dblink_exec", "dblink_open", "dblink_fetch", "dblink_send_query", "dblink_get_result":
				found = name
			}
		}
		return found == ""
	})
	return found
}

// builtinFunctionsReturnSet holds the names of the functions PostgreSQL itself
// defines, and whether one of the name returns a set.
var builtinFunctionsReturnSet = sync.OnceValue(func() map[string]bool {
	returnSet := make(map[string]bool, len(catalog.BuiltinProcs))
	for i := range catalog.BuiltinProcs {
		function := &catalog.BuiltinProcs[i]
		returnSet[function.Name] = returnSet[function.Name] || function.RetSet
	}
	return returnSet
})

// isBuiltinFunction reports whether PostgreSQL itself defines a function of the
// name call has.
func isBuiltinFunction(call *ast.FuncCall) bool {
	schema, name := functionName(call)
	if schema != "" {
		return IsSystemSchema(schema)
	}
	_, ok := builtinFunctionsReturnSet()[name]
	return ok
}

// hasConditions reports whether root has a query with a clause the span's
// PredicateColumns hold the columns of, other than one of constants alone.
func (e *querySpanExtractor) hasConditions(root ast.Node) (bool, error) {
	database, err := e.getDatabaseMetadata(e.defaultDatabase)
	if err != nil {
		return false, err
	}
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			found = found || n.Op == ast.SETOP_INTERSECT || n.Op == ast.SETOP_EXCEPT ||
				!constant(n.WhereClause, n.HavingClause, n.LimitCount, n.LimitOffset)
		case *ast.JoinExpr:
			found = found || n.IsNatural || n.UsingClause != nil || !constant(n.Quals)
		case *ast.JsonAggConstructor:
			found = found || !constant(n.Agg_filter)
		case *ast.FuncCall:
			// The body of a function that is not built in may have conditions.
			found = found || !isBuiltinFunction(n) || len(functionSchemas(database, n, e.searchPath)) > 0 || !constant(n.AggFilter)
			if _, name := functionName(n); builtinFunctionsReturnSet()[name] {
				found = found || !constant(n.Args)
			}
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
	return found, nil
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
