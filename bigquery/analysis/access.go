package analysis

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/bigquery/ast"
	"github.com/bytebase/omni/bigquery/parser"
)

var _ analysis.AccessResolver = Engine

// Accesses resolves each statement in the default database, as QuerySpans
// does.
func (engine) Accesses(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.StatementAccess, error) {
	options := newResolveOptions(ctx, request)
	accesses := make([]*analysis.StatementAccess, 0, len(statements))
	for _, statement := range statements {
		access, err := newQuerySpanResolver(options).resolveAccess(statement.Text)
		if err != nil {
			return nil, syntaxError(statement.Text, err, statement.Start)
		}
		accesses = append(accesses, access)
	}
	return accesses, nil
}

// resolveAccess returns what one statement accesses.
func (q *querySpanResolver) resolveAccess(statement string) (*analysis.StatementAccess, error) {
	single, err := singleStatement(statement)
	if err != nil {
		return nil, err
	}
	if single == "" {
		return &analysis.StatementAccess{Tables: analysis.ColumnSet{}}, nil
	}
	file, err := parseFile(single)
	if err != nil {
		return nil, parser.FirstError(err)
	}
	named := collectTables(file)
	access, err := q.getAccess(classifyFromFile(file), named)
	if err != nil {
		return nil, err
	}
	elsewhere, err := q.readsElsewhere(named)
	if err != nil {
		return nil, err
	}
	if elsewhere != "" {
		// The tables the names here do not tell are no reason to refuse a
		// statement whose span resolves.
		span, err := q.resolveFile(file)
		if err != nil || span.NotFoundError != nil {
			return nil, errors.New(elsewhere)
		}
	}
	access.HasConditions = hasConditions(file)
	return access, nil
}

// readsElsewhere says why the tables a statement names may not be all it reads,
// or are not the catalog's: it reads rows another server returns, through
// EXTERNAL_QUERY, or it names a table with a project and the catalog, which
// holds one project's datasets, has no such table, so the table may be another
// project's. It returns "" for any other statement.
//
// https://cloud.google.com/bigquery/docs/reference/standard-sql/federated_query_functions
func (q *querySpanResolver) readsElsewhere(named *statementTables) (string, error) {
	if named.external {
		return "the statement reads another server through EXTERNAL_QUERY, so the tables it reads are unknown", nil
	}
	for _, t := range named.tables {
		if t.Catalog == "" || t.IsSystem || t.Apart {
			continue
		}
		known, err := q.hasTable(t)
		if err != nil {
			return "", err
		}
		if !known {
			return fmt.Sprintf("the statement names table %s.%s of project %s, which is not among the synced tables and may be another project's", t.Database, t.Table, t.Catalog), nil
		}
	}
	return "", nil
}

// getAccess returns what a statement of type queryType accesses, given what it
// names: the part of its span that needs no lineage.
func (q *querySpanResolver) getAccess(queryType analysis.QueryType, named *statementTables) (*analysis.StatementAccess, error) {
	if named.mixed() {
		return nil, errMixUserSystemTables
	}
	system, _ := named.kinds()
	allSystems := named.allSystem()
	if system && (queryType == analysis.Select || queryType == analysis.SelectInfoSchema) {
		queryType = analysis.Select
		if allSystems {
			queryType = analysis.SelectInfoSchema
		}
	}
	access := &analysis.StatementAccess{
		Type:              queryType,
		Tables:            analysis.ColumnSet{},
		TablesBehindViews: analysis.ColumnSet{},
		Unexpanded:        analysis.ColumnSet{},
	}
	for _, s := range named.sources {
		r := q.tableResource(s)
		access.Tables[r], access.Unexpanded[r] = true, true
	}
	if err := q.addTables(named, access.Tables, access.TablesBehindViews, access.Unexpanded, map[analysis.ColumnResource]bool{}); err != nil {
		return nil, err
	}
	for r := range access.Tables {
		delete(access.TablesBehindViews, r)
	}
	return access, nil
}

// tableResource names t as a table-level resource with the default dataset
// filled in. A resource has no project.
func (q *querySpanResolver) tableResource(t tableAccess) analysis.ColumnResource {
	return analysis.ColumnResource{Database: q.resourceDatabase(t.Database), Schema: t.Schema, Table: t.Table}
}

// hasTable reports whether the metadata has the table or view t names, or a
// table the wildcard table t names matches. Only an error the metadata lookup
// fails with is returned.
func (q *querySpanResolver) hasTable(t tableAccess) (bool, error) {
	if strings.HasSuffix(t.Table, "*") {
		return len(q.physicalTables(t.Database, t.Schema, t.Table)) > 0, nil
	}
	_, _, err := q.tableColumns(t.Database, t.Schema, t.Table)
	var notFound *analysis.ResourceNotFoundError
	if errors.As(err, &notFound) {
		return false, nil
	}
	return err == nil, err
}

// addTables adds the tables and views in named to out, named as written, the
// ones the views among them read, through nested views, to behind, and to
// unexpanded each one whose own reads are unknown. A view in seen was expanded
// already, so a cycle ends. Only an error the metadata lookup fails with is
// returned.
func (q *querySpanResolver) addTables(named *statementTables, out, behind, unexpanded analysis.ColumnSet, seen map[analysis.ColumnResource]bool) error {
	for _, t := range named.tables {
		r := q.tableResource(t)
		out[r] = true
		if t.IsSystem {
			continue
		}
		known, err := q.hasTable(t)
		if err != nil {
			return err
		}
		if !known {
			unexpanded[r] = true
			continue
		}
		view, err := q.findViewMetadata(r.Database, t.Table)
		if err != nil {
			return err
		}
		if view == nil {
			continue
		}
		definition, err := parseFile(view.GetDefinition())
		if err != nil || len(definition.Stmts) == 0 {
			unexpanded[r] = true
			continue
		}
		// BigQuery resolves a view's definition in the view's own dataset.
		opts := q.opts
		opts.DefaultDatabase = r.Database
		child := &querySpanResolver{opts: opts, metaCache: q.metaCache, views: q.views}
		reads := collectTables(definition)
		for _, s := range reads.sources {
			unexpanded[child.tableResource(s)] = true
		}
		if reads.external {
			unexpanded[r] = true
		}
		key := analysis.ColumnResource{Database: r.Database, Table: view.GetName()}
		if seen[key] {
			continue
		}
		seen[key] = true
		if err := child.addTables(reads, behind, behind, unexpanded, seen); err != nil {
			return err
		}
	}
	return nil
}

// statementTables is what a statement names in the positions of a table.
type statementTables struct {
	// tables holds each table and view the statement reads or writes, once for
	// each alias it has there.
	tables []tableAccess
	// ctes holds the names that are a CTE's.
	ctes []tableAccess
	// sources holds the other schema objects the statement reads rows from:
	// property graphs, table functions and models.
	sources []tableAccess
	// arrays holds the paths in FROM clauses that read an array of a FROM item
	// before them, as FROM t, t.tags does, and name no table.
	arrays map[*ast.PathExpr]bool
	// external is set for a statement that reads rows of another server, through
	// EXTERNAL_QUERY.
	external bool
	// mixes is set for a statement that may name system tables beside user
	// tables.
	mixes bool
}

// kinds reports whether the statement names a system table and a user table.
func (s *statementTables) kinds() (system, user bool) {
	for _, t := range s.tables {
		system, user = system || t.IsSystem, user || !t.IsSystem
	}
	return system, user
}

// mixed reports whether the statement is refused for naming user and system
// tables together.
func (s *statementTables) mixed() bool {
	system, user := false, false
	for _, t := range s.tables {
		system, user = system || t.IsSystem && !t.Apart, user || !t.IsSystem && !t.Apart
	}
	return system && user && !s.mixes
}

// allSystem reports whether the statement names system tables alone. Rows from
// a graph or a table function are not a system table's.
func (s *statementTables) allSystem() bool {
	system, user := s.kinds()
	return system && !user && len(s.sources) == 0
}

// collectTables returns what the statements under root name, in any clause. It
// walks the whole tree, following the names the walk has in scope, and knows
// the metadata of none of them.
func collectTables(root ast.Node) *statementTables {
	c := &tableCollector{
		named: &statementTables{arrays: map[*ast.PathExpr]bool{}},
		seen:  map[tableKey]int{},
	}
	c.walk(root)
	return c.named
}

// References returns the names of the tables and views, and of the routines, of a
// project's dataset that the statements under root name, with the project and the
// dataset or without. The name of a CTE in scope is none of them. The dataset can be
// case-insensitive, so its name is matched in any case.
func References(root ast.Node, project, dataset string) (relations, routines []string) {
	// A path is cut at each dot, also one in a project such as example.com:p.
	project = project[strings.LastIndex(project, ".")+1:]
	local := func(t tableAccess) bool {
		return (t.Catalog == "" || t.Catalog == project) && (t.Database == "" || strings.EqualFold(t.Database, dataset))
	}
	for _, t := range collectTables(root).tables {
		if local(t) {
			relations = append(relations, t.Table)
		}
	}
	ast.Inspect(root, func(node ast.Node) bool {
		var routine *ast.PathExpr
		switch n := node.(type) {
		case *ast.FuncCall:
			routine = n.Name
		case *ast.CallStmt:
			routine = n.Proc
		default:
		}
		t, ok := newTableAccess(routine, "")
		if strings.EqualFold(t.Catalog, "SAFE") {
			t.Catalog = ""
		}
		// A call without a dataset is of a built-in function.
		if ok && t.Database != "" && local(t) {
			routines = append(routines, t.Table)
		}
		return true
	})
	return relations, routines
}

// tableKey is what the walk dedups a table on: its name as written, the alias
// it has there, and whether the name is a CTE's there, which it may be in one
// query and not in another.
type tableKey struct {
	CTE      bool
	Catalog  string
	Database string
	Schema   string
	Table    string
	Alias    string
}

type tableCollector struct {
	named *statementTables
	// seen holds the index of each name in named.tables or named.ctes.
	seen map[tableKey]int
	// definition is set in a statement that defines or alters a table or an
	// object over tables, whose expression subqueries set apart.
	definition bool
	// apart is set where a name is kept apart from the others (tableAccess.Apart):
	// a statement was answered with user and system tables named together only
	// there before those names were read, and still is. addTarget adds a table
	// with the name of another query's CTE.
	apart bool
	// scope holds the CTEs a bare table name may be.
	scope *cteScope
	// from holds the names of the FROM items walked so far in the query being
	// walked, lower-cased. A path of several parts that starts with one reads
	// an array of that item. An item hides the name of its table with an
	// alias, and with a PIVOT or UNPIVOT, and is not visible in a subquery
	// among the items after it, in a CTE, or in the other operand of a set
	// operation, all of which the Spanner emulator, on the same GoogleSQL,
	// resolves so. An expression subquery does see it; here a path that starts
	// with it there is named as a table.
	from map[string]bool
	// ranges holds the names in from that the query walked last leaves visible:
	// a FROM-first query's, which the pipe operator after it, and the FROM
	// clause an unaliased subquery of it sits in, may start a path with.
	ranges map[string]bool
}

func (c *tableCollector) walk(node ast.Node) {
	c.named.mixes = c.named.mixes || mayMix(node)
	switch n := node.(type) {
	case *ast.File:
		for _, stmt := range n.Stmts {
			c.walk(stmt)
		}
		c.apart = true
		for _, expr := range n.Unplaced {
			c.walk(expr)
		}
		c.apart = false
		return
	case *ast.SubqueryExpr, *ast.ExistsExpr, *ast.ArraySubqueryExpr:
		apart := c.apart
		c.apart = apart || c.definition
		c.walkChildren(n)
		c.apart = apart
		return
	case *ast.QueryStmt:
		c.walkQuery(n)
		return
	case *ast.SelectStmt:
		c.walkSelect(n)
		return
	case *ast.WithClause:
		c.walkWith(n)
		return
	case *ast.Subpipeline:
		c.walkPipeline(n, c.from)
		return
	case *ast.JoinExpr:
		if n.MatchRecognize == nil {
			c.walkChildren(n)
			return
		}
		// MATCH_RECOGNIZE returns a new table, which hides the joined ones.
		from := maps.Clone(c.from)
		c.walkChildren(n)
		c.from = from
		c.declare(n.MatchRecognize.Alias)
		return
	case *ast.SetOperation:
		c.walkChildren(n)
		c.ranges = nil
		return
	case *ast.TableClause:
		// TABLE t names a table whatever the FROM items are.
		from := c.from
		c.from = nil
		c.walkChildren(n)
		c.from, c.ranges = from, nil
		return
	case *ast.TableExpr:
		c.walkTableExpr(n)
		return
	case *ast.UnnestExpr:
		c.walkChildren(n)
		c.declare(reshapedName(n.Alias, n.Pivot, n.Unpivot, n.MatchRecognize))
		return

	// A property graph has a name among the tables' and reads its element
	// tables, as a view does its own.
	case *ast.GQLStmt:
		c.addSource(n.Name)
	case *ast.GraphTableQuery:
		c.addSource(n.Graph)
	case *ast.GraphSubqueryExpr:
		c.addSource(n.Graph)
	case *ast.GraphExistsExpr:
		c.addSource(n.Graph)
	case *ast.GraphCallOp:
		c.addTableFunction(n.Call)
	case *ast.CallArg:
		switch n.Kind {
		case ast.CallArgTable:
			c.addTable(n.Path, "")
		case ast.CallArgModel:
			c.addSource(n.Path)
		default:
		}

	// The targets and sources of DML.
	case *ast.InsertStmt:
		c.addTarget(n.Target, "")
	case *ast.InsertTable:
		if n.Func != nil {
			c.addTableFunction(n.Func)
		} else {
			c.addTable(n.Path, "")
		}
	case *ast.UpdateStmt:
		c.addTarget(n.Target, n.Alias)
	case *ast.DeleteStmt:
		c.addTarget(n.Target, n.Alias)
	case *ast.MergeStmt:
		c.addTarget(n.Target, n.Alias)
	case *ast.TruncateStmt:
		c.addTarget(n.Target, "")
	case *ast.LoadDataStmt:
		c.addTarget(n.Name, "")
	case *ast.CloneDataStmt:
		c.addTarget(n.Name, "")
	case *ast.CloneDataSource:
		c.addTarget(n.Name, "")
	case *ast.ExportMetadataStmt:
		c.addTarget(n.Path, "")

	// The tables and views DDL names. The name of any other object, as of an
	// index or a schema, is no table's.
	case *ast.CreateTableStmt:
		c.definition = true
		c.addTarget(n.Name, "")
		c.addTarget(n.Like, "")
		c.addTarget(n.Clone, "")
		c.addTarget(n.Copy, "")
	case *ast.ForeignKeyRef:
		c.addTarget(n.Table, "")
	case *ast.CreateViewStmt:
		c.definition = true
		c.addTarget(n.Name, "")
	case *ast.CreateMaterializedViewStmt:
		c.addTarget(n.Name, "")
		c.addTarget(n.ReplicaOf, "")
	case *ast.CreateSnapshotStmt:
		if !n.Schema {
			c.addTarget(n.Name, "")
			c.addTarget(n.CloneSource, "")
		}
	case *ast.CreateRowAccessPolicyStmt:
		c.addTarget(n.Table, "")
	case *ast.AlterRowAccessPolicyStmt:
		c.addTarget(n.Table, "")
	case *ast.DropAllRowAccessPoliciesStmt:
		c.addTarget(n.Table, "")
	case *ast.PrivilegeRestrictionStmt:
		if isTableObject(n.ObjectType) {
			c.addTarget(n.Path, "")
		}
	case *ast.TableAndColumnInfo:
		c.addTarget(n.Path, "")
	case *ast.CreateIndexStmt:
		c.definition = true
		c.addTarget(n.Table, "")
		c.addTarget(n.Interleave, "")
	case *ast.CreatePropertyGraphStmt:
		c.definition = true
	case *ast.SearchVectorIndexStmt:
		c.definition = true
		c.addTarget(n.Table, "")
	case *ast.DefineTableStmt:
		c.addTarget(n.Name, "")
	case *ast.ChangeStreamTrackedTable:
		c.addTarget(n.Name, "")
	case *ast.ElementTableDef:
		c.addTarget(n.Name, "")
	case *ast.AlterStmt:
		c.definition = true
		if n.Object == ast.AlterTable || n.Object == ast.AlterView {
			c.addTarget(n.Name, "")
		}
	case *ast.DropStmt:
		if n.Object == ast.DropTable || n.Object == ast.DropView {
			c.addTarget(n.Name, "")
		}
	case *ast.BQAlterStmt:
		c.definition = true
		if n.Object == ast.BQAlterMaterializedView || n.Object == ast.BQAlterApproxView {
			c.addTarget(n.Name, "")
		}
		c.addTarget(n.OnTable, "")
	case *ast.BQDropStmt:
		if n.Object == ast.BQDropMaterializedView || n.Object == ast.BQDropApproxView || n.Object == ast.BQDropSnapshotTable {
			c.addTarget(n.Name, "")
		}
		c.addTarget(n.OnTable, "")
	case *ast.RenameStmt:
		if isTableObject(n.ObjectType) {
			c.addTarget(n.From, "")
		}
	case *ast.GrantStmt:
		c.addObjects(n.ObjectType, n.Paths)
	case *ast.RevokeStmt:
		c.addObjects(n.ObjectType, n.Paths)
	default:
	}
	c.walkChildren(node)
}

// mayMix reports whether a statement may name user and system tables
// together: a script, whose statements each read their own, and one that
// returns no rows of them and stores none in a table.
func mayMix(node ast.Node) bool {
	switch node.(type) {
	case *ast.ExportDataStmt, *ast.LoadDataStmt, *ast.CloneDataStmt, *ast.ExecuteImmediateStmt, *ast.CreateFunctionStmt, *ast.CreateMaterializedViewStmt,
		*ast.CreateSnapshotStmt, *ast.CreateRowAccessPolicyStmt, *ast.BeginEndBlock, *ast.IfStmt, *ast.CaseStmt,
		*ast.WhileStmt, *ast.LoopStmt, *ast.RepeatStmt, *ast.ForInStmt, *ast.LabeledStmt, *ast.RaiseStmt:
		return true
	default:
		return false
	}
}

// walkChildren walks each child of node.
func (c *tableCollector) walkChildren(node ast.Node) {
	eachChild(node, c.walk)
}

// eachChild calls f for each child of node, in the order ast.Walk visits them.
func eachChild(node ast.Node, f func(ast.Node)) {
	ast.Walk(&childVisitor{f: f}, node)
}

// childVisitor enters the node a walk starts at and hands its children to f.
type childVisitor struct {
	f       func(ast.Node)
	entered bool
}

func (v *childVisitor) Visit(n ast.Node) ast.Visitor {
	switch {
	case n == nil:
	case !v.entered:
		v.entered = true
		return v
	default:
		v.f(n)
	}
	return nil
}

// walkQuery walks a query with the CTEs of its WITH in scope. Its pipe suffix
// sees the FROM items before it after a FROM-first query alone.
func (c *tableCollector) walkQuery(q *ast.QueryStmt) {
	scope, from := c.scope, c.from
	c.scope, c.from = &cteScope{names: map[string]bool{}, parent: scope}, nil
	var visible map[string]bool
	eachChild(q, func(child ast.Node) {
		if pipe, ok := child.(*ast.Subpipeline); ok {
			visible = c.walkPipeline(pipe, visible)
			return
		}
		c.walk(child)
		if child == q.Body {
			visible = c.ranges
		}
	})
	c.scope, c.from, c.ranges = scope, from, visible
}

// walkWith walks the CTEs of a WITH clause and adds each to the innermost
// scope: before its body in a WITH RECURSIVE, after it otherwise, so that a
// name a body reads is an earlier CTE's or a table's.
func (c *tableCollector) walkWith(with *ast.WithClause) {
	from := c.from
	c.from = nil
	for _, cte := range with.CTEs {
		if cte == nil {
			continue
		}
		name := strings.ToLower(cte.Name)
		if with.Recursive {
			c.scope.names[name] = true
		}
		c.walkChildren(cte)
		c.scope.names[name] = true
	}
	c.from = from
}

// walkSelect walks a SELECT, its FROM clause first.
func (c *tableCollector) walkSelect(sel *ast.SelectStmt) {
	outer := c.from
	c.from = map[string]bool{}
	items := make(map[ast.Node]bool, len(sel.From))
	for _, item := range sel.From {
		items[item] = true
		c.walk(item)
	}
	eachChild(sel, func(child ast.Node) {
		if !items[child] {
			c.walk(child)
		}
	})
	c.ranges = nil
	if len(sel.Items) == 0 {
		c.ranges = c.from
	}
	c.from = outer
}

// walkTableExpr walks a FROM item and adds its name to the ones a later item
// may start a path with.
func (c *tableCollector) walkTableExpr(n *ast.TableExpr) {
	name := n.Alias
	if n.Path != nil {
		if len(n.Path.Parts) > 1 && c.from[strings.ToLower(n.Path.Parts[0])] {
			c.named.arrays[n.Path] = true
		} else {
			c.addTable(n.Path, n.Alias)
		}
		if name == "" {
			parts := tablePath(n.Path.Parts)
			name = parts[len(parts)-1]
		}
	}
	if n.Func != nil {
		c.addTableFunction(n.Func)
	}
	eachChild(n, func(child ast.Node) {
		c.walk(child)
		if child == n.Subquery && n.Alias == "" {
			for name := range c.ranges {
				c.declare(name)
			}
		}
	})
	c.declare(reshapedName(name, n.Pivot, n.Unpivot, n.MatchRecognize))
}

// reshapedName returns the name of a FROM item: name, or, after a PIVOT,
// UNPIVOT or MATCH_RECOGNIZE, the alias of that alone.
func reshapedName(name string, pivot *ast.PivotClause, unpivot *ast.UnpivotClause, match *ast.MatchRecognizeClause) string {
	if pivot != nil {
		name = pivot.Alias
	}
	if unpivot != nil {
		name = unpivot.Alias
	}
	if match != nil {
		name = match.Alias
	}
	return name
}

// declare adds the name of a FROM item to the ones in scope.
func (c *tableCollector) declare(name string) {
	if c.from != nil && name != "" {
		c.from[strings.ToLower(name)] = true
	}
}

// walkPipeline walks a pipe suffix whose input has the FROM items named in
// from. A pipe WITH's CTEs are in scope in the operators after it. An operator
// that returns a new table hides the names; one not listed here counts as one,
// which at most names a table too many. It returns the names the last operator
// leaves.
func (c *tableCollector) walkPipeline(p *ast.Subpipeline, from map[string]bool) map[string]bool {
	outerScope, outerFrom := c.scope, c.from
	c.scope = &cteScope{names: map[string]bool{}, parent: outerScope}
	c.from = map[string]bool{}
	maps.Copy(c.from, from)
	for _, op := range p.Ops {
		switch op.(type) {
		case *ast.PipeSetOperation, *ast.PipeRecursiveUnion:
			c.from = nil
		default:
		}
		c.walk(op)
		switch op := op.(type) {
		case *ast.PipeWhere, *ast.PipeOrderBy, *ast.PipeLimitOffset, *ast.PipeDistinct, *ast.PipeTablesample,
			*ast.PipeAssert, *ast.PipeWith, *ast.PipeExtend, *ast.PipeWindow, *ast.PipeSet, *ast.PipeDrop,
			*ast.PipeRename, *ast.PipeJoin, *ast.PipeLog:
		case *ast.PipeAs:
			c.from = map[string]bool{strings.ToLower(op.Alias): true}
		case *ast.PipePivot:
			c.from = map[string]bool{}
			c.declare(reshapedName("", op.Pivot, nil, nil))
		case *ast.PipeUnpivot:
			c.from = map[string]bool{}
			c.declare(reshapedName("", nil, op.Unpivot, nil))
		case *ast.PipeMatchRecognize:
			c.from = map[string]bool{}
			c.declare(reshapedName("", nil, nil, op.Clause))
		default:
			c.from = map[string]bool{}
		}
	}
	left := c.from
	c.scope, c.from = outerScope, outerFrom
	return left
}

// builtinTableFunctions are the table functions BigQuery has of its own. A
// dataset may be called ml, so a name is listed rather than its prefix.
//
// https://cloud.google.com/bigquery/docs/reference/standard-sql/table-functions-built-in
// https://cloud.google.com/bigquery/docs/reference/standard-sql/bigqueryml-syntax-e2e-journey
var builtinTableFunctions = map[string]bool{
	"AI.CAUSAL_EFFECT":            true,
	"AI.CHUNK_DOCUMENT":           true,
	"AI.DETECT_ANOMALIES":         true,
	"AI.EVALUATE":                 true,
	"AI.FORECAST":                 true,
	"AI.GENERATE_EMBEDDING":       true,
	"AI.GENERATE_TABLE":           true,
	"AI.GENERATE_TEXT":            true,
	"AI.KEY_DRIVERS":              true,
	"AI.PARSE_DOCUMENT":           true,
	"AI.PREDICT":                  true,
	"AI.SEARCH":                   true,
	"AI.TRANSLATE":                true,
	"APPENDS":                     true,
	"CHANGES":                     true,
	"EXTERNAL_OBJECT_TRANSFORM":   true,
	"EXTERNAL_QUERY":              true,
	"GAP_FILL":                    true,
	"ML.ADVANCED_WEIGHTS":         true,
	"ML.ANNOTATE_IMAGE":           true,
	"ML.ARIMA_COEFFICIENTS":       true,
	"ML.ARIMA_EVALUATE":           true,
	"ML.CENTROIDS":                true,
	"ML.CONFUSION_MATRIX":         true,
	"ML.DESCRIBE_DATA":            true,
	"ML.DETECT_ANOMALIES":         true,
	"ML.DETECT_CHANGE_POINTS":     true,
	"ML.ENTITY_FEATURES_AT_TIME":  true,
	"ML.EVALUATE":                 true,
	"ML.EXPLAIN_FORECAST":         true,
	"ML.EXPLAIN_PREDICT":          true,
	"ML.FEATURES_AT_TIME":         true,
	"ML.FEATURE_IMPORTANCE":       true,
	"ML.FEATURE_INFO":             true,
	"ML.FORECAST":                 true,
	"ML.GENERATE_EMBEDDING":       true,
	"ML.GENERATE_TEXT":            true,
	"ML.GET_INSIGHTS":             true,
	"ML.GLOBAL_EXPLAIN":           true,
	"ML.HOLIDAY_INFO":             true,
	"ML.METRICS":                  true,
	"ML.PREDICT":                  true,
	"ML.PRINCIPAL_COMPONENTS":     true,
	"ML.PRINCIPAL_COMPONENT_INFO": true,
	"ML.PROCESS_DOCUMENT":         true,
	"ML.RECOMMEND":                true,
	"ML.RECONSTRUCTION_LOSS":      true,
	"ML.ROC_CURVE":                true,
	"ML.SEASONALITY":              true,
	"ML.TFDV_DESCRIBE":            true,
	"ML.TFDV_VALIDATE":            true,
	"ML.TRAINING_INFO":            true,
	"ML.TRANSCRIBE":               true,
	"ML.TRANSFORM":                true,
	"ML.TRANSLATE":                true,
	"ML.TREND":                    true,
	"ML.TRIAL_INFO":               true,
	"ML.UNDERSTAND_TEXT":          true,
	"ML.VALIDATE_DATA_DRIFT":      true,
	"ML.VALIDATE_DATA_SKEW":       true,
	"ML.WEIGHTS":                  true,
	"OBJ.LIST":                    true,
	"RANGE_SESSIONIZE":            true,
	"UNNEST":                      true,
	"VECTOR_SEARCH":               true,
}

// addTableFunction records the function a statement reads rows from, unless
// it is BigQuery's own.
func (c *tableCollector) addTableFunction(call *ast.FuncCall) {
	if call == nil || call.Name == nil {
		return
	}
	name := strings.ToUpper(strings.Join(call.Name.Parts, "."))
	c.named.external = c.named.external || name == "EXTERNAL_QUERY"
	if !builtinTableFunctions[name] {
		c.addSource(call.Name)
	}
}

// addSource records a schema object other than a table that a statement reads
// rows from.
func (c *tableCollector) addSource(path *ast.PathExpr) {
	if t, ok := newTableAccess(path, ""); ok {
		c.named.sources = append(c.named.sources, t)
	}
}

// addTable records the table or the CTE a path names.
func (c *tableCollector) addTable(path *ast.PathExpr, alias string) {
	t, ok := newTableAccess(path, alias)
	if !ok || t.Catalog != "" || t.Database != "" || t.Schema != "" || !c.scope.isCTE(t.Table) {
		c.addTarget(path, alias)
		return
	}
	if _, ok := c.seen[t.key(true)]; !ok {
		c.seen[t.key(true)] = len(c.named.ctes)
		c.named.ctes = append(c.named.ctes, t)
	}
}

// addTarget records the table a path names where a CTE's name is not in
// scope: a statement's target, and the names in DDL.
func (c *tableCollector) addTarget(path *ast.PathExpr, alias string) {
	t, ok := newTableAccess(path, alias)
	if !ok {
		return
	}
	_, cte := c.seen[t.key(true)]
	t.Apart = c.apart || cte
	if i, ok := c.seen[t.key(false)]; ok {
		c.named.tables[i].Apart = c.named.tables[i].Apart && t.Apart
		return
	}
	c.seen[t.key(false)] = len(c.named.tables)
	c.named.tables = append(c.named.tables, t)
}

// addObjects records the objects of a GRANT or REVOKE on tables or views, as
// TABLE and MATERIALIZED VIEW are.
func (c *tableCollector) addObjects(kind []string, names []ast.NamePath) {
	if len(kind) == 0 || !isTableObject(kind[len(kind)-1]) {
		return
	}
	for _, name := range names {
		c.addTarget(&ast.PathExpr{Parts: name.Parts, Loc: name.Loc}, "")
	}
}

// isTableObject reports whether an object-kind word is a table's or a view's.
func isTableObject(kind string) bool {
	return strings.EqualFold(kind, "TABLE") || strings.EqualFold(kind, "VIEW")
}

// newTableAccess reads a path as a table's name. It reports false for no path.
func newTableAccess(path *ast.PathExpr, alias string) (tableAccess, bool) {
	if path == nil || len(path.Parts) == 0 {
		return tableAccess{}, false
	}
	t := tableAccess{Alias: alias, Loc: path.Loc}
	t.Catalog, t.Database, t.Schema, t.Table = bucketNameParts(tablePath(path.Parts))
	t.IsSystem = isSystemSchemaName(t.Schema)
	return t, true
}

func (t tableAccess) key(cte bool) tableKey {
	return tableKey{CTE: cte, Catalog: t.Catalog, Database: t.Database, Schema: t.Schema, Table: t.Table, Alias: t.Alias}
}

// hasConditions reports whether the statements under root have a clause that
// decides which rows a query returns, other than one of constants alone. A
// graph's edges join its nodes.
func hasConditions(root ast.Node) bool {
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			found = found || !constant(n.Where, n.Having, n.Qualify)
		case *ast.QueryStmt:
			found = found || !constant(n.Limit, n.Offset)
		case *ast.SetOperation:
			found = found || n.Op == ast.SetOpIntersect || n.Op == ast.SetOpExcept
		case *ast.JoinExpr:
			found = found || n.Natural || len(n.Using) > 0 || !constant(n.On)
		case *ast.TableExpr:
			// A table function's arguments decide how many rows it returns.
			found = found || n.Func != nil && !constant(n.Func.Args...)
		case *ast.TableClause:
			found = found || !constant(n.Where)
		// UNPIVOT drops a row whose value is NULL.
		case *ast.UnpivotClause:
			found = true
		// MATCH_RECOGNIZE returns the rows that match its pattern.
		case *ast.MatchRecognizeClause:
			found = true
		case *ast.PipeWhere:
			found = found || !constant(n.Expr)
		case *ast.PipeLimitOffset:
			found = found || !constant(n.Limit, n.Offset)
		case *ast.PipeAssert:
			found = found || !constant(n.Conditions...)
		case *ast.GraphEdgePattern, *ast.GraphPropertySpec, *ast.GraphLabelExpr:
			found = true
		case *ast.GraphPatternFiller:
			found = found || !constant(n.Where)
		case *ast.GraphPathPattern:
			found = found || !constant(n.Where)
		case *ast.GraphPattern:
			found = found || !constant(n.Where)
		case *ast.GraphFilterOp:
			found = found || !constant(n.Expr)
		case *ast.GraphPageOp:
			found = found || !constant(n.Skip, n.Limit)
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
			case *ast.Literal, *ast.TypedLiteral, *ast.ParenExpr, *ast.UnaryExpr, *ast.BinaryExpr, *ast.CompareExpr:
			default:
				only = false
			}
			return only
		})
	}
	return only
}
