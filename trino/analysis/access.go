package analysis

import (
	"context"
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/trino/ast"
	"github.com/bytebase/omni/trino/parser"
)

var _ analysis.AccessResolver = Engine

// Accesses reads each statement in the default catalog and schema, or in those
// an earlier USE switched to, as QuerySpans does.
//
// A Trino catalog is a database, and so are system and any other catalog of
// Trino's own: their tables are named, and a statement may name them beside
// others.
//
// Accesses refuses nothing that QuerySpans answers. A query whose text a
// connector's table function runs in another system names the function alone.
func (engine) Accesses(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.StatementAccess, error) {
	return resolveStatements(ctx, request, statements, resolveAccess, func(access *analysis.StatementAccess, database string) { access.Database = database })
}

// resolveAccess returns what one statement accesses, and the statement when it
// is a USE.
func resolveAccess(statement string, opts resolveOptions) (*analysis.StatementAccess, *parser.UseStmt, error) {
	q := newResolver(opts.DefaultDatabase, opts.DefaultSchema, opts)
	_, access, names, err := q.getAccess(statement)
	if err != nil {
		return nil, nil, err
	}
	if names != nil {
		access.Tables, access.TablesBehindViews, access.Unexpanded = q.resolveNames(names)
	}
	return access, q.use, nil
}

// getAccess parses the one statement in text and returns its node, what it
// accesses and the names that was read from: the part of its span that needs
// no lineage. Tables holds the names as written; resolveNames looks them up.
// The node is nil for text that holds no statement.
func (q *resolver) getAccess(text string) (ast.Node, *analysis.StatementAccess, *statementNames, error) {
	single, err := onlyStatement(text)
	if err != nil {
		return nil, nil, nil, err
	}
	if single == "" {
		return nil, &analysis.StatementAccess{Tables: analysis.ColumnSet{}}, nil, nil
	}
	file, err := parseTrinoSpan(single)
	if err != nil {
		return nil, nil, nil, parser.FirstError(err)
	}
	if file == nil || len(file.Stmts) == 0 {
		return nil, nil, nil, fmt.Errorf("failed to parse Trino statement: %s", single)
	}
	node := file.Stmts[0]
	if use, ok := node.(*parser.UseStmt); ok {
		q.use = use
	}
	names, err := readNames(node)
	if err != nil {
		return nil, nil, nil, err
	}
	access := &analysis.StatementAccess{Tables: analysis.ColumnSet{}, HasConditions: names.conditions}
	for _, t := range names.tables {
		access.Tables[q.resourceOf(t)] = true
	}
	for _, fn := range names.functions {
		access.Tables[q.resourceOf(fn)] = true
	}
	// EXPLAIN ANALYZE classifies as the statement it runs.
	access.Type, access.ExplainAnalyze = queryTypeOf(node)
	// A query or EXPLAIN that reads only system tables reads metadata. The
	// tables decide it, not the text: a literal or a catalog named
	// "hive_catalog" must not lower a user-table read to bb.sql.info.
	if (access.Type == analysis.Select || access.Type == analysis.Explain) && readsOnlySystemTables(access.Tables) {
		access.Type = analysis.SelectInfoSchema
	}
	return node, access, names, nil
}

// onlyStatement returns the text of the one statement text holds, or "" when it
// holds none.
func onlyStatement(text string) (string, error) {
	stmts, err := splitSpanStatements(text)
	if err != nil {
		return "", err
	}
	single, count := "", 0
	for _, s := range stmts {
		if s.Empty || strings.TrimSpace(s.Text) == "" {
			continue
		}
		count++
		single = s.Text
	}
	if count > 1 {
		return "", fmt.Errorf("expected exactly 1 statement, got %d", count)
	}
	return single, nil
}

// resourceOf is the resource t names in the session.
func (q *resolver) resourceOf(t TableAccess) analysis.ColumnResource {
	db, schema := q.resolveCatalogSchema(t.Catalog, t.Schema)
	return analysis.ColumnResource{Database: db, Schema: schema, Table: relationName(t.Table)}
}

// resolveNames returns the tables names holds, as the catalog spells them,
// the tables and views that the views among them read through views over
// views, and the names whose own reads it cannot tell. A definition's names
// are in its view's catalog and schema, as its lineage reads them.
func (q *resolver) resolveNames(names *statementNames) (named, behind, unexpanded analysis.ColumnSet) {
	named, behind, unexpanded = analysis.ColumnSet{}, analysis.ColumnSet{}, analysis.ColumnSet{}
	type view struct {
		analysis.ColumnResource
		definition string
	}
	var views []view
	seen := analysis.ColumnSet{}
	// add records a relation session names in into, and queues it when it is a
	// view.
	add := func(session *resolver, t TableAccess, into analysis.ColumnSet) {
		r := session.resourceOf(t)
		if isSystemSchemaTable(r.Database, r.Schema) {
			into[r] = true
			return
		}
		// A lookup that fails says as little of the name as a catalog without it.
		schemaMeta, tableMeta, viewMeta, err := q.findRelation(r.Database, r.Schema, r.Table)
		switch {
		case err != nil:
			unexpanded[r] = true
		case tableMeta != nil:
			r.Schema, r.Table = schemaMeta.GetName(), tableMeta.GetName()
		case viewMeta != nil:
			r.Schema, r.Table = schemaMeta.GetName(), viewMeta.GetName()
			if !seen[r] {
				seen[r] = true
				views = append(views, view{ColumnResource: r, definition: viewMeta.GetDefinition()})
			}
		default:
			unexpanded[r] = true
		}
		into[r] = true
	}
	for _, t := range names.tables {
		add(q, t, named)
	}
	for _, fn := range names.functions {
		r := q.resourceOf(fn)
		named[r], unexpanded[r] = true, true
	}
	for len(views) > 0 {
		v := views[0]
		views = views[1:]
		reads, err := readView(v.definition)
		if err != nil {
			unexpanded[v.ColumnResource] = true
			continue
		}
		session := newResolver(v.Database, v.Schema, q.opts)
		for _, t := range reads.tables {
			add(session, t, behind)
		}
		for _, fn := range reads.functions {
			unexpanded[session.resourceOf(fn)] = true
		}
	}
	for r := range named {
		delete(behind, r)
	}
	return named, behind, unexpanded
}

// readView returns the names in a view's definition, the text of its query.
func readView(definition string) (*statementNames, error) {
	file, err := parser.Parse(definition)
	if err != nil {
		return nil, err
	}
	if file == nil || len(file.Stmts) != 1 || spanQueryNode(file.Stmts[0]) == nil {
		return nil, fmt.Errorf("the definition holds no query")
	}
	return readNames(file.Stmts[0])
}

// statementNames is what a statement names in its text.
type statementNames struct {
	// tables are the tables and views, as written; a name of a WITH query is
	// none.
	tables []TableAccess
	// functions are the table functions whose rows come from somewhere other
	// than their arguments and the tables named here.
	functions []TableAccess
	// conditions is analysis.StatementAccess.HasConditions.
	conditions bool
}

// readNames returns the names in root, a statement. It walks the whole tree,
// so a table is named wherever the statement holds it.
func readNames(root ast.Node) (*statementNames, error) {
	r := &nameReader{withQueries: map[string]int{}}
	r.read(root)
	return &r.names, r.err
}

type nameReader struct {
	names statementNames
	// withQueries counts the WITH queries in scope by lower-cased name.
	withQueries map[string]int
	err         error
}

func (r *nameReader) read(root any) {
	parser.Inspect(root, func(node any) bool {
		if r.err != nil {
			return false
		}
		r.condition(node)
		switch n := node.(type) {
		case *parser.Query:
			if n.With != nil {
				r.readWith(n)
				return false
			}

		// The statements the walk does not visit. What EXECUTE IMMEDIATE runs is
		// a string, a value whose names are not read, as on the other engines.
		case *parser.SubqueryExpr:
			if n.Query == nil {
				r.readText(n.RawText)
				return false
			}
		case *parser.PrepareStmt:
			r.read(n.Statement())
		case *parser.ShowStmt:
			switch n.Kind {
			case parser.ShowStatsForQuery:
				r.readText(n.QueryText)
			case parser.ShowCreateTable, parser.ShowCreateView, parser.ShowCreateMaterializedView, parser.ShowColumns, parser.ShowStats:
				r.table(n.Name)
			}

		// What a query reads: a table, or a WITH query by its bare name.
		case *parser.TableRelation:
			r.relation(n.Name)
		case *parser.TableQuery:
			r.relation(n.Name)
		case *parser.TableArgument:
			r.relation(n.Name)
		case *parser.TableFunctionCall:
			r.function(n)

		// What a statement writes, defines or describes.
		case *parser.InsertStmt:
			r.table(n.Target)
		case *parser.UpdateStmt:
			r.table(n.Target)
		case *parser.DeleteStmt:
			r.table(n.Target)
		case *parser.MergeStmt:
			r.table(n.Target)
		case *parser.TruncateStmt:
			r.table(n.Target)
		case *parser.AnalyzeStmt:
			r.table(n.Name)
		case *parser.RefreshMaterializedViewStmt:
			r.table(n.Name)
		case *parser.CreateTableStmt:
			r.table(n.Name)
		case *parser.LikeClause:
			r.table(n.Source)
		case *parser.CreateTableAsStmt:
			r.table(n.Name)
		case *parser.CreateViewStmt:
			r.table(n.Name)
		case *parser.CreateMaterializedViewStmt:
			r.table(n.Name)
		case *parser.AlterTableStmt:
			if n.EntityKind == "" || holdsRows(n.EntityKind) {
				r.table(n.Name)
				r.renamed(n.Name, n.NewName)
			}
		case *parser.AlterViewStmt:
			r.table(n.Name)
			r.renamed(n.Name, n.NewName)
		case *parser.AlterMaterializedViewStmt:
			r.table(n.Name)
			r.renamed(n.Name, n.NewName)
		case *parser.DropStmt:
			if n.Object != parser.DropSchema {
				r.table(n.Name)
			}
		case *parser.BranchStmt:
			r.table(n.Table)
		case *parser.CommentStmt:
			name := n.Name
			if n.Object == parser.CommentOnColumn && name != nil && len(name.Parts) > 1 {
				name = &ast.QualifiedName{Parts: name.Parts[:len(name.Parts)-1]}
			}
			r.table(name)
		case *parser.GrantTarget:
			if n.Qualifier == nil || holdsRows(n.Qualifier.Value) {
				r.table(n.Object)
			}
		}
		return true
	})
}

// holdsRows reports whether kind, the word before a name in GRANT or ALTER,
// is a table's or a view's.
func holdsRows(kind string) bool {
	switch strings.ToUpper(kind) {
	case "TABLE", "VIEW", "MATERIALIZED VIEW":
		return true
	}
	return false
}

// readWith reads a query with a WITH clause. Trino resolves each WITH query
// before it adds its name to the scope, so WITH t AS (SELECT * FROM t) reads
// the table t; under RECURSIVE the name is the query's own.
func (r *nameReader) readWith(q *parser.Query) {
	var added []string
	for _, with := range q.With.CTEs {
		name := strings.ToLower(identName(with.Name))
		if q.With.Recursive {
			r.withQueries[name]++
		}
		r.read(with.Query)
		if !q.With.Recursive {
			r.withQueries[name]++
		}
		added = append(added, name)
	}
	rest := *q
	rest.With = nil
	r.read(&rest)
	for _, name := range added {
		r.withQueries[name]--
	}
}

// readText reads a statement the tree holds as text, which the parse of the
// tree validated.
func (r *nameReader) readText(text string) {
	file, err := parser.Parse(text)
	if err != nil {
		r.err = fmt.Errorf("failed to read a nested statement: %v", err)
		return
	}
	r.read(file)
}

func (r *nameReader) table(name *ast.QualifiedName) {
	if t, ok := tableAccessOf(name); ok {
		r.names.tables = append(r.names.tables, t)
	}
}

// relation adds the relation a query reads by name.
func (r *nameReader) relation(name *ast.QualifiedName) {
	if parts := normalizedParts(name); len(parts) == 1 && r.withQueries[strings.ToLower(parts[0])] > 0 {
		return
	}
	r.table(name)
}

// renamed adds the new name of a table or view. Trino resolves it in the old
// one's catalog and schema.
func (r *nameReader) renamed(from, to *ast.QualifiedName) {
	if from == nil || to == nil {
		return
	}
	parts := to.Parts
	if missing := len(from.Parts) - len(to.Parts); missing > 0 {
		parts = append(append([]*ast.Identifier(nil), from.Parts[:missing]...), to.Parts...)
	}
	r.table(&ast.QualifiedName{Parts: parts})
}

// function adds the table function call reads rows from.
//
// Trino's own two return their arguments' rows alone. Any other belongs to a
// connector, in the schema system of its catalog, and reads the system the
// catalog connects to: query, raw_query, procedure and query_range run a text
// there, and sheet reads the spreadsheet a text names. The function is named
// then, and not what its text reads. The function table_changes of Iceberg and
// Delta Lake names a table of the catalog in two strings.
//
// https://trino.io/docs/current/functions/table.html
func (r *nameReader) function(call *parser.TableFunctionCall) {
	parts := normalizedParts(call.Name)
	for i := range parts {
		parts[i] = strings.ToLower(parts[i])
	}
	if len(parts) == 3 && parts[0] == "system" && parts[1] == "builtin" {
		parts = parts[2:]
	}
	if len(parts) == 1 && (parts[0] == "sequence" || parts[0] == "exclude_columns") {
		return
	}
	if len(parts) > 1 && parts[len(parts)-2] == "system" && parts[len(parts)-1] == "table_changes" {
		schema, table := stringArgument(call, "schema_name", 0), stringArgument(call, "table_name", 1)
		if schema != "" && table != "" {
			t := TableAccess{Schema: schema, Table: table}
			if len(parts) > 2 {
				t.Catalog = parts[len(parts)-3]
			}
			r.names.tables = append(r.names.tables, t)
			return
		}
	}
	t, ok := tableAccessOf(call.Name)
	if !ok {
		return
	}
	r.names.functions = append(r.names.functions, t)
}

// stringArgument returns the string literal call passes as the argument name,
// or as the one at position when its arguments have no names, or "".
func stringArgument(call *parser.TableFunctionCall, name string, position int) string {
	for i, arg := range call.Args {
		if arg.Name == nil && i != position || arg.Name != nil && !strings.EqualFold(arg.Name.Value, name) {
			continue
		}
		if literal, ok := arg.Expr.(*parser.Literal); ok && literal.Kind == parser.LiteralString && !literal.Unicode {
			return literal.Value
		}
		return ""
	}
	return ""
}

// condition sets conditions when node is a clause predicateRefs holds the
// columns of, other than one of constants alone, or MATCH_RECOGNIZE, whose
// matches are the rows it returns.
func (r *nameReader) condition(node any) {
	if r.names.conditions {
		return
	}
	found := false
	switch n := node.(type) {
	case *parser.QuerySpec:
		found = !constant(n.Where) || !constant(n.Having)
	case *parser.Join:
		found = n.Natural || len(n.Using) > 0 || !constant(n.On)
	case *parser.SetOperation:
		found = !strings.EqualFold(n.Op, "UNION")
	case *parser.FuncCall:
		found = !constant(n.Filter)
	case *parser.ListaggExpr:
		found = !constant(n.Filter)
	case *parser.UnnestRelation:
		found = !constant(n.Exprs)
	case *parser.JSONTableRelation:
		found = !constant(n.Path)
	case *parser.TableFunctionArgument:
		found = !constant(n.Expr)
	case *parser.NearestRelation, *parser.PatternRecognition:
		found = true
	case *parser.WithFunctionStmt:
		found = !constantFunctions(n.Functions)
	case *parser.Query:
		found = !constantFunctions(n.Functions)
	}
	r.names.conditions = found
}

func constantFunctions(functions []parser.FunctionSpecification) bool {
	for _, fn := range functions {
		if !constant(fn.Body) {
			return false
		}
	}
	return true
}

// constant reports whether root, an expression, several, or none, is made of
// literals alone. A node this does not list, a function's call among them,
// counts as reading something.
func constant(root any) bool {
	only := true
	parser.Inspect(root, func(node any) bool {
		switch node.(type) {
		case *parser.Literal, *parser.IntervalLiteral, *parser.TypeConstructor,
			*parser.ParenExpr, *parser.UnaryExpr, *parser.BinaryExpr, *parser.ComparisonExpr, *parser.LogicalExpr, *parser.NotExpr,
			*parser.BetweenExpr, *parser.InListExpr, *parser.LikeExpr, *parser.IsNullExpr, *parser.IsDistinctFromExpr, *parser.IsBooleanExpr,
			*parser.CaseExpr, *parser.WhenClause, *parser.CastExpr, *parser.DataType, *parser.TypeParam, *parser.RowField,
			*parser.ArrayConstructor, *parser.RowConstructor,
			*parser.JSONPathInvocation, *parser.JSONValueExpr, *parser.JSONFormat, *parser.JSONArgument,
			*parser.ReturnStatement, *ast.Identifier:
		default:
			only = false
		}
		return only
	})
	return only
}
