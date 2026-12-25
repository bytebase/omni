package analysis

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oceanbase/ast"
	"github.com/bytebase/omni/oceanbase/parser"
)

var _ analysis.AccessResolver = Engine

// Accesses reads each statement in the default database, or in the one an
// earlier USE switched to, as QuerySpans does.
func (engine) Accesses(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.StatementAccess, error) {
	return resolveStatements(ctx, request, statements, resolveAccess, func(access *analysis.StatementAccess, database string) { access.Database = database })
}

// resolveAccess returns what one statement accesses, and the database a USE
// statement switches the session to.
func resolveAccess(statement string, opts resolveOptions) (*analysis.StatementAccess, string, error) {
	q := newQuerySpanExtractor(opts.DefaultDatabase, opts.Catalog, opts.IgnoreCaseSensitive)
	root, access, err := q.getAccess(statement)
	if err != nil {
		return nil, "", err
	}
	// QuerySpans refuses the same statement, as one without lineage.
	if sel, ok := root.(*ast.SelectStmt); ok && access.Type == analysis.Select {
		if writesFile, assignsVariables := selectIntoTargets(sel); writesFile || assignsVariables {
			return nil, "", errors.New("SELECT ... INTO sends its rows to a variable or a file, where they are not masked")
		}
	}
	return access, q.use, nil
}

// getAccess parses one statement and returns its node and what it accesses:
// the part of its span that needs no lineage. The node is nil for text that
// holds no statement.
func (q *querySpanExtractor) getAccess(statement string) (ast.Node, *analysis.StatementAccess, error) {
	stmts, err := parser.Parse(statement)
	if err != nil {
		return nil, nil, err
	}
	if stmts == nil || len(stmts.Items) == 0 {
		return nil, &analysis.StatementAccess{Type: analysis.Select, Tables: analysis.ColumnSet{}}, nil
	}
	if len(stmts.Items) != 1 {
		return nil, nil, fmt.Errorf("expected exactly 1 statement, got %d", len(stmts.Items))
	}

	root := stmts.Items[0]
	if use, ok := root.(*ast.UseStmt); ok && use.Catalog == "" {
		q.use = use.Database
	}
	tables := q.storedNames(collectAccessTables(root, q.defaultDatabase))
	allSystems, mixed := isMixedQuery(tables, q.ignoreCaseSensitive)
	if mixed {
		return nil, nil, ErrMixUserSystemTables
	}
	explain, isExplain := root.(*ast.ExplainStmt)
	access := &analysis.StatementAccess{
		Type:           classifyQueryType(root, allSystems, statement),
		ExplainAnalyze: isExplain && explain.Analyze,
		Tables:         tables,
		HasConditions:  hasConditions(root),
	}
	if allSystems {
		access.Tables = analysis.ColumnSet{}
	}
	access.TablesBehindViews, access.Unexpanded = q.expandViews(access.Tables)
	return root, access, nil
}

// expandViews returns the tables and views that the views among tables read,
// through views over views, as OceanBase's plan reads them, leaving out tables
// itself, and the names whose own reads it cannot tell.
func (q *querySpanExtractor) expandViews(tables analysis.ColumnSet) (behind, unexpanded analysis.ColumnSet) {
	behind, unexpanded = analysis.ColumnSet{}, analysis.ColumnSet{}
	seen := make(analysis.ColumnSet, len(tables))
	var queue []analysis.ColumnResource
	for t := range tables {
		seen[t] = true
		queue = append(queue, t)
	}
	for len(queue) > 0 {
		t := queue[0]
		queue = queue[1:]
		database, view, ok := q.lookupRelation(t.Database, t.Table)
		if !ok {
			// The catalog holds no system table.
			if !isSystemResource(t, q.ignoreCaseSensitive) {
				unexpanded[t] = true
			}
			continue
		}
		if view == nil {
			continue
		}
		// The definition OceanBase stored always parses, but the synced one may be
		// missing or cut short.
		list, err := parser.Parse(view.Definition)
		if err != nil || list == nil || len(list.Items) != 1 {
			unexpanded[t] = true
			continue
		}
		for read := range collectAccessTables(list.Items[0], database) {
			if !seen[read] {
				seen[read] = true
				behind[read] = true
				queue = append(queue, read)
			}
		}
	}
	return behind, unexpanded
}

// lookupRelation looks up the table or view databaseName.name names. It
// returns its database as the catalog spells it, and the view, nil for a
// table; ok is false when the catalog has neither.
func (q *querySpanExtractor) lookupRelation(databaseName, name string) (string, *metadata.ViewMetadata, bool) {
	if q.catalog.ListDatabaseNames == nil || q.catalog.GetDatabase == nil {
		return "", nil, false
	}
	names, err := q.catalog.ListDatabaseNames()
	if err != nil {
		return "", nil, false
	}
	for _, db := range names {
		if db != databaseName && !(q.ignoreCaseSensitive && strings.EqualFold(db, databaseName)) {
			continue
		}
		database, err := q.catalog.GetDatabase(db)
		if err != nil || database == nil || !database.HasSchema() {
			return "", nil, false
		}
		tableName, viewName := name, name
		if q.ignoreCaseSensitive {
			tableName, viewName = foldedName(database.ListTableNames(), name), foldedName(database.ListViewNames(), name)
		}
		if database.GetTable(tableName) != nil {
			return database.Name(), nil, true
		}
		view := database.GetView(viewName)
		return database.Name(), view, view != nil
	}
	return "", nil, false
}

// foldedName returns the entry of names that matches name without case, or "".
func foldedName(names []string, name string) string {
	for _, n := range names {
		if strings.EqualFold(n, name) {
			return n
		}
	}
	return ""
}

// hasConditions reports whether root has a clause predicateColumns holds the
// columns of, other than one of constants alone.
func hasConditions(root ast.Node) bool {
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			found = found || n.SetOp == ast.SetOpIntersect || n.SetOp == ast.SetOpExcept || !constant(n.Where, n.Having) ||
				n.Limit != nil && !constant(n.Limit.Count, n.Limit.Offset)
		case *ast.JoinClause:
			found = found || n.Type == ast.JoinNatural || n.Type == ast.JoinNaturalLeft || n.Type == ast.JoinNaturalRight || n.Type == ast.JoinNaturalFull
		case *ast.OnCondition:
			found = found || !constant(n.Expr)
		case *ast.UsingCondition:
			found = true
		// Each returns a row per match or element of its argument.
		case *ast.JsonTableExpr:
			found = found || !constant(n.Expr)
		case *ast.UnnestExpr:
			found = found || !constant(n.Args...)
		case *ast.RbIterateExpr:
			found = found || !constant(n.Arg)
		case *ast.TableCollectionExpr:
			found = found || !constant(n.Expr)
		default:
		}
		return !found
	})
	return found
}

// constant reports whether exprs are made of literals alone. A node this does
// not list counts as reading something.
func constant(exprs ...ast.ExprNode) bool {
	only := true
	for _, expr := range exprs {
		ast.Inspect(expr, func(n ast.Node) bool {
			switch n.(type) {
			case *ast.IntLit, *ast.FloatLit, *ast.StringLit, *ast.BoolLit, *ast.NullLit, *ast.HexLit, *ast.BitLit, *ast.TemporalLit,
				*ast.ParenExpr, *ast.BinaryExpr, *ast.UnaryExpr:
			default:
				only = false
			}
			return only
		})
	}
	return only
}
