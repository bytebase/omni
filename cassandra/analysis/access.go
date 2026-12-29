package analysis

import (
	"context"
	"fmt"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/cassandra/ast"
	"github.com/bytebase/omni/cassandra/parser"
)

var _ analysis.AccessResolver = Engine

// Accesses reads each statement in the default keyspace, as QuerySpans does. A
// CQL statement reads the tables it names alone: it has no subquery, and the
// body of a user-defined function cannot query.
func (engine) Accesses(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.StatementAccess, error) {
	return resolveStatements(ctx, request, statements, resolveAccess)
}

// resolveAccess returns what one statement accesses. A name is unexpanded when
// its keyspace has no such relation or cannot be looked up, since it may be a
// materialized view's. What is behind a materialized view never is: Cassandra
// takes one over a table alone, of the view's own keyspace.
//
// https://cassandra.apache.org/doc/5.0/cassandra/developing/cql/mvs.html
func resolveAccess(statement string, opts resolveOptions) (*analysis.StatementAccess, error) {
	stmt, access, err := getAccess(statement, opts)
	if err != nil || stmt == nil {
		return access, err
	}
	access.TablesBehindViews, access.Unexpanded = analysis.ColumnSet{}, analysis.ColumnSet{}
	for named := range access.Tables {
		if isSystemKeyspace(named.Database) {
			continue
		}
		rel, found, err := opts.relation(named.Database, named.Table)
		switch {
		case err != nil || !found || rel.view && len(rel.dependencies) == 0:
			access.Unexpanded[named] = true
		default:
			rel.addBaseTables(access.TablesBehindViews, named.Database)
		}
	}
	for named := range access.Tables {
		delete(access.TablesBehindViews, named)
	}
	return access, nil
}

// getAccess parses the one statement in text and returns its node, and what it
// accesses as far as the text tells: the part of its span that needs no
// lineage. The node is nil for text that holds no statement.
func getAccess(text string, opts resolveOptions) (ast.Node, *analysis.StatementAccess, error) {
	list, err := parser.Parse(text)
	if err != nil {
		return nil, nil, err
	}
	switch len(list.Items) {
	case 0:
		return nil, &analysis.StatementAccess{Tables: analysis.ColumnSet{}}, nil
	case 1:
	default:
		return nil, nil, fmt.Errorf("expecting only one statement to get query span, but got %d", len(list.Items))
	}
	stmt := list.Items[0].(*ast.RawStmt).Stmt
	access := &analysis.StatementAccess{Type: queryType(stmt), Tables: analysis.ColumnSet{}}
	name := func(qn *ast.QualifiedName) {
		if keyspace, table := opts.qualifiedNameParts(qn); table != "" {
			access.Tables[analysis.ColumnResource{Database: keyspace, Table: table}] = true
		}
	}
	ast.Inspect(stmt, func(node ast.Node) bool {
		switch n := node.(type) {
		// Every relation of a WHERE reads a column or an index of one.
		case *ast.SelectStmt:
			name(n.From)
			access.HasConditions = len(n.Where) > 0
		case *ast.InsertStmt:
			name(n.Table)
		case *ast.UpdateStmt:
			name(n.Table)
			access.HasConditions = true
		case *ast.DeleteStmt:
			name(n.From)
			access.HasConditions = true
		case *ast.TruncateStmt:
			name(n.Table)
		case *ast.CreateTableStmt:
			name(n.Name)
		case *ast.AlterTableStmt:
			name(n.Name)
		case *ast.DropTableStmt:
			name(n.Name)
		case *ast.CreateIndexStmt:
			name(n.Table)
		case *ast.CreateMVStmt:
			name(n.Name)
			name(n.FromTable)
		case *ast.AlterMVStmt:
			name(n.Name)
		case *ast.DropMVStmt:
			name(n.Name)
		case *ast.CreateTriggerStmt:
			name(n.Table)
		case *ast.DropTriggerStmt:
			name(n.Table)
		case *ast.Resource:
			if n.Type == "TABLE" {
				name(n.Name)
			}
		case *ast.DescribeStmt:
			switch n.Kind {
			// DESCRIBE [ks.]name may name a keyspace or an index too.
			case ast.DescribeName, ast.DescribeTable, ast.DescribeMaterializedView:
				name(n.Name)
			}
		}
		return true
	})
	return stmt, access, nil
}

// isSystemKeyspace reports whether a keyspace is Cassandra's own, which a sync
// leaves out (SchemaConstants.java, isSystemKeyspace).
func isSystemKeyspace(keyspace string) bool {
	switch keyspace {
	case "system", "system_schema", // LOCAL_SYSTEM_KEYSPACE_NAMES
		"system_virtual_schema", "system_views", // VIRTUAL_SYSTEM_KEYSPACE_NAMES
		"system_traces", "system_auth", "system_distributed": // REPLICATED_SYSTEM_KEYSPACE_NAMES
		return true
	}
	return false
}
