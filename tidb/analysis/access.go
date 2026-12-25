package analysis

import (
	"context"
	"errors"
	"fmt"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/tidb/ast"
	"github.com/bytebase/omni/tidb/parser"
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
	q := newQuerySpanExtractor(opts.DefaultDatabase, opts.Catalog)
	node, access, err := q.getAccess(statement, true)
	if err != nil {
		return nil, "", err
	}
	query := node
	if explain, ok := node.(*ast.ExplainStmt); ok && explain.Analyze {
		query = explain.Stmt
	}
	if sel, ok := query.(*ast.SelectStmt); ok && hasSelectInto(sel) {
		return nil, "", errors.New("SELECT ... INTO sends its rows to a file, where they are not masked")
	}
	return access, q.use, nil
}

// getAccess parses one statement and returns its node and what it accesses:
// the part of its span that needs no lineage. It names a table the metadata
// lacks when includeUncached is set; a span names it through NotFoundError.
func (q *querySpanExtractor) getAccess(statement string, includeUncached bool) (ast.Node, *analysis.StatementAccess, error) {
	list, err := parser.Parse(statement)
	if err != nil {
		return nil, nil, err
	}
	if list == nil || len(list.Items) != 1 {
		got := 0
		if list != nil {
			got = len(list.Items)
		}
		return nil, nil, fmt.Errorf("expecting 1 statement, but got %d", got)
	}

	node := list.Items[0]
	if use, ok := node.(*ast.UseStmt); ok {
		q.use = use.Database
	}
	accessNode := node
	explain, isExplain := node.(*ast.ExplainStmt)
	if isExplain {
		if explain.Stmt == nil {
			return nil, nil, errors.New("EXPLAIN by digest or connection is not supported: referenced tables cannot be determined")
		}
		accessNode, includeUncached = explain.Stmt, true
	}
	reads := q.getAccessTables(accessNode, includeUncached)
	access := &analysis.StatementAccess{
		Tables:            reads.named,
		TablesBehindViews: reads.behindViews,
		Unexpanded:        reads.unexpanded,
		HasConditions:     hasConditions(accessNode),
	}
	// A plan carries the tables it reads. System tables are left out: they are
	// not tracked databases, and a plain EXPLAIN may mix them with user tables.
	if isExplain && !explain.Analyze {
		for _, tables := range []analysis.ColumnSet{access.Tables, access.TablesBehindViews} {
			for resource := range tables {
				if isSystemResource(resource) {
					delete(tables, resource)
				}
			}
		}
		access.Type = analysis.Explain
		return node, access, nil
	}
	allSystems, mixed := isMixedQuery(access.Tables)
	if mixed {
		return nil, nil, ErrMixUserSystemTables
	}
	access.Type, access.ExplainAnalyze = getQueryType(node, allSystems)
	return node, access, nil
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
			found = found || n.Type == ast.JoinNatural || n.Type == ast.JoinNaturalLeft || n.Type == ast.JoinNaturalRight
		case *ast.OnCondition:
			found = found || !constant(n.Expr)
		case *ast.UsingCondition:
			found = true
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
