package analysis

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/snowflake/ast"
	"github.com/bytebase/omni/snowflake/parser"
)

var _ analysis.AccessResolver = Engine

// Accesses reads each statement in the default database, or in the one an
// earlier USE switched to, as QuerySpans does.
func (engine) Accesses(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.StatementAccess, error) {
	relations := &relationLookup{catalog: request.Catalog, databases: map[string]*analysis.Lookup{}}
	return resolveStatements(request, statements, func(database, statement string) (*analysis.StatementAccess, string, error) {
		return resolveAccess(ctx, statement, requestOptions(ctx, request, database), relations)
	}, func(access *analysis.StatementAccess, database string) { access.Database = database })
}

// resolveAccess returns what one statement accesses, and the database a USE
// statement switches the session to. A query that reads rows its text does not
// name the source of is refused only where its lineage does not resolve either.
// Where it does, the access holds what the text names, as the span does.
func resolveAccess(ctx context.Context, statement string, opts resolveOptions, relations *relationLookup) (*analysis.StatementAccess, string, error) {
	q := opts.extractor()
	node, queryType, sources, err := q.getAccess(statement)
	if err != nil {
		return nil, "", err
	}
	if node == nil {
		return &analysis.StatementAccess{Type: analysis.Select, Tables: analysis.ColumnSet{}}, "", nil
	}
	unnamed := q.unnamedSource(node, sources)
	if unnamed != nil && !q.resolvesLineage(node, queryType, sources) {
		return nil, "", unnamed
	}

	access := &analysis.StatementAccess{
		Type:              queryType,
		Tables:            analysis.ColumnSet{},
		TablesBehindViews: analysis.ColumnSet{},
		Unexpanded:        analysis.ColumnSet{},
		HasConditions:     hasConditions(node),
	}
	for _, name := range sources.tables {
		for _, r := range relations.first(ctx, q.candidates(name, searchesPublic(node))) {
			access.Tables[r] = true
		}
	}
	tablesKnown := relations.expand(ctx, access)
	for _, name := range sources.functions {
		// A table of a function's name says nothing of the function, and the
		// schema whose overload takes the arguments is not known.
		for _, r := range q.candidates(name, searchesPublic(node)) {
			access.Tables[r], access.Unexpanded[r] = true, true
			delete(access.TablesBehindViews, r)
		}
	}
	for _, name := range sources.selectors {
		// It is in no schema, and no grant names it.
		access.Unexpanded[analysis.ColumnResource{Table: name}] = true
	}
	access.ReadsKnown = queryType == analysis.Select && isQuery(node) && tablesKnown && len(access.Unexpanded) == 0 &&
		unnamed == nil && !sources.elsewhere
	return access, q.use, nil
}

// isQuery reports whether node is a query by itself, and not one of a result
// pipe, whose first statement may return what no table holds, as SHOW does.
func isQuery(node ast.Node) bool {
	switch node.(type) {
	case *ast.SelectStmt, *ast.SetOperationStmt, *ast.QueryExpr:
		return true
	default:
		return false
	}
}

// unnamedSource says why the text of node, which names sources, does not name
// everything the statement reads or the database it leaves the session in, or
// returns nil.
func (q *querySpanExtractor) unnamedSource(node ast.Node, sources *namedSources) error {
	if sources.unnamed != nil {
		return sources.unnamed
	}
	if _, ok := node.(*ast.UseStmt); !ok && holdsUse(node) {
		return errors.New("a USE in a result pipe switches the database of the statements after it")
	}
	if isUnnamedDatabase(q.defaultDatbase) {
		for _, name := range slices.Concat(sources.tables, sources.functions) {
			if name.Database.IsEmpty() {
				return fmt.Errorf("%s is in the database a USE %s switched to, which the text does not name", name, q.defaultDatbase)
			}
		}
	}
	return nil
}

// resolvesLineage reports whether the lineage of node, a statement of type
// queryType, resolves. Only a query has one to resolve. A column that
// IDENTIFIER(...) names keeps the lineage unknown, but it adds no source, so it
// does not count here.
func (q *querySpanExtractor) resolvesLineage(node ast.Node, queryType analysis.QueryType, sources *namedSources) bool {
	if queryType != analysis.Select || isSessionCommand(node) {
		return true
	}
	q.ignoreIdentifierColumns = true
	_, err := q.extractLineage(node, sources)
	return err == nil
}

// searchesPublic reports whether node looks a name up along the search path, as
// a query does. A statement that writes looks in the current schema alone.
//
// https://docs.snowflake.com/en/sql-reference/name-resolution
func searchesPublic(node ast.Node) bool {
	if explain, ok := node.(*ast.ExplainStmt); ok {
		node = explain.Stmt
	}
	return QueryTypeOf(node) == analysis.Select
}

// candidates returns the objects name may be, in the order they are looked up.
// Where public is searched, an unqualified name is in the current schema or else
// in PUBLIC, the default search path.
func (q *querySpanExtractor) candidates(name *ast.ObjectName, public bool) []analysis.ColumnResource {
	current := tableResource(name, q.defaultDatbase, q.defaultSchema)
	if !public || !unqualified(name) || q.defaultSchema == publicSchema {
		return []analysis.ColumnResource{current}
	}
	inPublic := current
	inPublic.Schema = publicSchema
	return []analysis.ColumnResource{current, inPublic}
}

// relationLookup looks relations up in the catalog.
type relationLookup struct {
	catalog analysis.Catalog
	// names are the instance's databases, once listed.
	names  []string
	listed bool
	// databases caches the databases looked up, nil for one the catalog does
	// not have.
	databases map[string]*analysis.Lookup
}

// lookup returns what reading the relation r names reads, and whether the
// catalog has it: no relation for a table, and nil for a relation whose reads
// the catalog does not tell. A name is matched as the catalog spells it, as t
// and "t" are two tables. An error of the catalog leaves the relation unknown.
func (l *relationLookup) lookup(ctx context.Context, r analysis.ColumnResource) (reads *namedSources, found bool) {
	schema := l.database(ctx, r.Database).Schema(r.Schema)
	if schema == nil {
		return nil, false
	}
	if table := schema.Table(r.Table); table != nil {
		return columnSources(table.GetColumns()), true
	}
	if table := schema.ExternalTable(r.Table); table != nil {
		return columnSources(table.GetColumns()), true
	}
	if view := schema.View(r.Table); view != nil {
		return definitionSources(view.GetDefinition()), true
	}
	if view := schema.MaterializedView(r.Table); view != nil {
		return definitionSources(view.GetDefinition()), true
	}
	for _, stream := range schema.Proto().GetStreams() {
		if stream.GetName() == r.Table {
			// A stream reads the changes of its table.
			table, errs := parser.ParseObjectName(stream.GetTableName())
			if len(errs) > 0 {
				return nil, true
			}
			return &namedSources{tables: []*ast.ObjectName{table}}, true
		}
	}
	return nil, false
}

// first returns the first of candidates that the catalog has, or all of them
// when it has none.
func (l *relationLookup) first(ctx context.Context, candidates []analysis.ColumnResource) []analysis.ColumnResource {
	if len(candidates) > 1 {
		for i, r := range candidates {
			if _, found := l.lookup(ctx, r); found {
				return candidates[i : i+1]
			}
		}
	}
	return candidates
}

func (l *relationLookup) database(ctx context.Context, name string) *analysis.Lookup {
	if found, ok := l.databases[name]; ok {
		return found
	}
	if l.catalog.ListDatabaseNames == nil || l.catalog.GetDatabase == nil {
		return nil
	}
	if !l.listed {
		l.listed = true
		if names, err := l.catalog.ListDatabaseNames(ctx); err == nil {
			l.names = names
		}
	}
	var found *analysis.Lookup
	if listed(l.names, name) {
		if database, err := l.catalog.GetDatabase(ctx, name); err == nil && database != nil {
			if database.ObjectCaseSensitive {
				found = database.Lookup(true)
			} else {
				found = analysis.NewLookup(database.Metadata, true, true)
			}
		}
	}
	l.databases[name] = found
	return found
}

// definitionSources returns what a view's definition names, or nil when it
// does not say: only a role that owns a secure view sees its definition.
//
// https://docs.snowflake.com/en/user-guide/views-secure
func definitionSources(definition string) *namedSources {
	file, err := parser.Parse(definition)
	if err != nil || len(file.Stmts) != 1 {
		return nil
	}
	sources := sourcesOf(file.Stmts[0])
	if sources.unnamed != nil {
		return nil
	}
	return sources
}

// columnSources returns what reading columns reads beside their table: a
// virtual column is computed by its expression.
func columnSources(columns []*metadata.ColumnMetadata) *namedSources {
	sources := &namedSources{}
	for _, column := range columns {
		expression := column.GetGeneration().GetExpression()
		if expression == "" {
			continue
		}
		computed := definitionSources("SELECT " + expression)
		sources.elsewhere = sources.elsewhere || computed == nil || computed.elsewhere
	}
	return sources
}

// expand sets what the views in access.Tables read, through nested views, and
// the names whose own reads are unknown. It reports whether the tables it
// found, as against the names it did not, hold all that access.Tables return.
func (l *relationLookup) expand(ctx context.Context, access *analysis.StatementAccess) bool {
	known := true
	seen := make(analysis.ColumnSet, len(access.Tables))
	var queue []analysis.ColumnResource
	for r := range access.Tables {
		seen[r] = true
		queue = append(queue, r)
	}
	behind := func(r analysis.ColumnResource) {
		if !access.Tables[r] {
			access.TablesBehindViews[r] = true
		}
	}
	for len(queue) > 0 {
		r := queue[0]
		queue = queue[1:]
		if r.Schema == informationSchema {
			// The catalog holds no system view.
			known = false
			continue
		}
		reads, _ := l.lookup(ctx, r)
		if reads == nil {
			access.Unexpanded[r] = true
			continue
		}
		known = known && !reads.elsewhere
		// An unqualified name in a view is in the view's schema.
		//
		// https://docs.snowflake.com/en/sql-reference/name-resolution
		for read := range tableResources(reads.tables, r.Database, r.Schema) {
			behind(read)
			if !seen[read] {
				seen[read] = true
				queue = append(queue, read)
			}
		}
		for function := range tableResources(reads.functions, r.Database, r.Schema) {
			behind(function)
			access.Unexpanded[function] = true
		}
	}
	return known
}

// hasConditions reports whether node has a clause predicateColumns holds the
// columns of, other than one of constants alone, or a table clause that keeps
// some rows and drops others.
func hasConditions(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			found = found || !constant(n.Top, n.Where, n.Having, n.Qualify, n.StartWith, n.Limit, n.Offset) || len(n.ConnectBy) > 0 ||
				n.Fetch != nil && !constant(n.Fetch.Count)
		case *ast.QueryExpr:
			found = found || !constant(n.Limit, n.Offset) || n.Fetch != nil && !constant(n.Fetch.Count)
		case *ast.SetOperationStmt:
			found = found || n.Op == ast.SetOpIntersect || n.Op == ast.SetOpExcept
		case *ast.JoinExpr:
			found = found || n.Natural || len(n.Using) > 0 || !constant(n.On, n.MatchCondition)
		case *ast.TableRef:
			// The arguments of a table function decide the rows it returns.
			found = found || n.FuncCall != nil && (n.FuncCall.Over != nil || !constant(n.FuncCall.Args...)) ||
				n.SemanticView != nil && !constant(n.SemanticView.Where)
		case *ast.MatchRecognizeClause:
			found = true
		case *ast.PivotInClause:
			// The values of the column name the columns of the result.
			found = found || n.Kind != ast.PivotInValues
		case *ast.UnpivotClause:
			// UNPIVOT drops a row whose value is NULL unless told otherwise.
			found = found || n.NullsMode != ast.UnpivotIncludeNulls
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
			case *ast.Literal, *ast.ParenExpr, *ast.BinaryExpr, *ast.UnaryExpr, *ast.CallArg:
			default:
				only = false
			}
			return only
		})
	}
	return only
}
