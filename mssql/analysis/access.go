package analysis

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/mssql/ast"
	"github.com/bytebase/omni/mssql/parser"
)

var _ analysis.AccessResolver = Engine

// Accesses reads the statements as one batch, as QuerySpans does: the plan
// options and USE a statement sets hold for the ones after it.
func (engine) Accesses(ctx context.Context, request analysis.QuerySpanRequest, statements []analysis.QuerySpanStatement) ([]*analysis.StatementAccess, error) {
	return resolveStatements(ctx, request, statements, resolveAccess, func(access *analysis.StatementAccess, database string) { access.Database = database })
}

// resolveAccess returns what one statement accesses, and the database a USE
// statement switches the session to. A query that reads another server is
// refused with the *linkedServerError it has for want of lineage: no grant on
// the connected instance covers what it reads. A write through a linked
// server returns no rows and names the table with Server set.
func resolveAccess(statement string, opts ResolveOptions) (*analysis.StatementAccess, string, error) {
	q := opts.extractor()
	root, err := q.parse(statement)
	if err != nil {
		return nil, "", err
	}
	access := &analysis.StatementAccess{Type: analysis.Select, Tables: analysis.ColumnSet{}}
	if root != nil {
		if classifyQueryType(root, false) == analysis.Select {
			if err := linkedServerRead(root); err != nil {
				return nil, "", err
			}
		}
		tables := q.collectAccessTables(root)
		for t := range q.userTableFunctions(root) {
			tables[t] = true
		}
		if access, err = q.getAccess(root, tables); err != nil {
			return nil, "", err
		}
	}
	if opts.PlanOutput != nil {
		markPlanOutput(&access.Type, &access.ExplainAnalyze, q.setOption, opts.PlanOutput)
	}
	return access, q.use, nil
}

// parse returns the statement's node, or nil for text that runs nothing here:
// an empty one, a bare "GO" batch separator, or a USE, whose database it
// records in q.use for the statements after it. It records a SET of session
// options in q.setOption.
func (q *querySpanExtractor) parse(statement string) (ast.Node, error) {
	list, err := parser.Parse(statement)
	if err != nil {
		return nil, err
	}
	if len(list.Items) == 0 {
		return nil, nil
	}
	if len(list.Items) != 1 {
		return nil, fmt.Errorf("expected exactly 1 statement, got %d", len(list.Items))
	}
	switch root := list.Items[0].(type) {
	case *ast.GoStmt:
		return nil, nil
	case *ast.UseStmt:
		q.use = root.Database
		return nil, nil
	case *ast.SetOptionStmt:
		q.setOption = root
		return root, nil
	default:
		return root, nil
	}
}

// getAccess returns what root accesses, given the tables it names: the part
// of its span that needs no lineage, apart from the plan options of its batch.
func (q *querySpanExtractor) getAccess(root ast.Node, tables analysis.ColumnSet) (*analysis.StatementAccess, error) {
	allSystems, mixed := isMixedQuery(tables, q.ignoreServerCase)
	if mixed {
		return nil, errMixUserSystemTables
	}
	access := &analysis.StatementAccess{
		Type:          classifyQueryType(root, allSystems),
		Tables:        tables,
		HasConditions: hasConditions(root),
	}
	if !allSystems {
		var hidden bool
		access.Tables, access.TablesBehindViews, access.Unexpanded, hidden = q.resolveAccessTables(tables)
		access.ReadsKnown = !hidden && len(access.Unexpanded) == 0 && returnsRows(root) && q.untracedError(root) == nil && !readsElsewhere(root)
	}
	return access, nil
}

// readsElsewhere reports whether node reads what no table it names holds: it
// calls a function that is not built in, or reads another server or a file. A
// call of such a function names its schema, but for a table function, which
// userTableFunctions returns, and so does the method of a CLR type's value.
func readsElsewhere(node ast.Node) bool {
	found := false
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncCallExpr:
			found = found || n.Name == nil || n.Name.Schema != "" || n.Name.Database != ""
		case *ast.MethodCallExpr, *ast.AdHocTableRef, *ast.PredictTableRef:
			found = true
		case *ast.TableRef:
			found = found || n.Server != ""
		default:
		}
		return !found
	})
	inspectTableFunctions(node, func(fn *ast.FuncCallExpr, _ bool) {
		found = found || fn.Name != nil && fn.Name.Schema == "" && !readsArguments[strings.ToUpper(fn.Name.Object)]
	})
	return found
}

// computesElsewhere reports whether a column of table is computed by what
// readsElsewhere reports.
func computesElsewhere(table *metadata.TableMetadata) bool {
	return slices.ContainsFunc(table.GetColumns(), func(column *metadata.ColumnMetadata) bool {
		// A computed column's type is its definition: AS (expression).
		expression, computed := strings.CutPrefix(column.GetType(), "AS ")
		if !computed {
			return false
		}
		list, err := parser.Parse("SELECT " + strings.TrimSuffix(expression, " PERSISTED"))
		return err != nil || len(list.Items) != 1 || readsElsewhere(list.Items[0])
	})
}

// linkedServerRead returns a *linkedServerError when root reads a relation of
// another server anywhere in it, or nil.
func linkedServerRead(root ast.Node) error {
	var found error
	ast.Inspect(root, func(n ast.Node) bool {
		if found != nil {
			return false
		}
		switch n := n.(type) {
		case *ast.TableRef:
			if n.Server != "" {
				found = linkedTableError(n.Server, n.Database, n.Schema, n.Object)
			}
		case *ast.AdHocTableRef:
			found = &linkedServerError{}
		case *ast.FuncCallExpr:
			found = linkedFunctionError(n)
		default:
		}
		return true
	})
	return found
}

// builtinTableFunctions are the table functions a call without a schema names
// before any of the default schema's.
//
// https://learn.microsoft.com/en-us/sql/t-sql/functions/functions
var builtinTableFunctions = map[string]bool{
	"AI_GENERATE_CHUNKS":    true,
	"CHANGETABLE":           true,
	"GENERATE_SERIES":       true,
	"OPENDATASOURCE":        true,
	"OPENJSON":              true,
	"OPENQUERY":             true,
	"OPENROWSET":            true,
	"OPENXML":               true,
	"REGEXP_MATCHES":        true,
	"REGEXP_SPLIT_TO_TABLE": true,
	"STRING_SPLIT":          true,
	"VECTOR_SEARCH":         true,
}

// readsArguments are the built-in table functions whose rows are made of their
// arguments alone.
var readsArguments = map[string]bool{
	"GENERATE_SERIES":       true,
	"OPENJSON":              true,
	"OPENXML":               true,
	"REGEXP_MATCHES":        true,
	"REGEXP_SPLIT_TO_TABLE": true,
	"STRING_SPLIT":          true,
}

// userTableFunctions returns the user-defined table functions root reads rows
// from, as resources named like its tables. What one reads is not known here.
func (q *querySpanExtractor) userTableFunctions(root ast.Node) analysis.ColumnSet {
	functions := analysis.ColumnSet{}
	inspectTableFunctions(root, func(fn *ast.FuncCallExpr, xmlNodes bool) {
		if fn.Name == nil || xmlNodes || fn.Name.Schema == "" && builtinTableFunctions[strings.ToUpper(fn.Name.Object)] {
			return
		}
		addAccessTable(fn.Name, q.defaultDatabase, q.defaultSchema, functions)
	})
	return functions
}

// inspectTableFunctions calls f for each function call root reads rows from,
// as against one that returns a value in an expression. xmlNodes is set for
// the nodes() method of an xml column, the one method that is a table source.
// The parser reads its receiver as the qualifier of a function, and SQL Server
// tells the two apart by the text alone, whatever schemas, columns and
// functions exist: x.nodes('/r') AS n(c) is the method, since a method needs a
// column alias, and x.nodes('/r') AS n is the function nodes of schema x. The
// method's name is case-sensitive.
//
// https://learn.microsoft.com/en-us/sql/t-sql/xml/nodes-method-xml-data-type
func inspectTableFunctions(root ast.Node, f func(fn *ast.FuncCallExpr, xmlNodes bool)) {
	source := func(n ast.Node) {
		if fn, ok := n.(*ast.FuncCallExpr); ok {
			f(fn, false)
		}
	}
	list := func(from *ast.List) {
		if from != nil {
			for _, item := range from.Items {
				source(item)
			}
		}
	}
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			list(n.FromClause)
		case *ast.UpdateStmt:
			list(n.FromClause)
		case *ast.DeleteStmt:
			list(n.FromClause)
		case *ast.MergeStmt:
			source(n.Source)
		case *ast.JoinClause:
			source(n.Left)
			source(n.Right)
		case *ast.AliasedTableRef:
			if fn, ok := n.Table.(*ast.FuncCallExpr); ok {
				f(fn, n.Columns != nil && fn.Name != nil && fn.Name.Schema != "" && fn.Name.Object == "nodes")
			}
		case *ast.PivotExpr:
			source(n.Source)
		case *ast.UnpivotExpr:
			source(n.Source)
		case *ast.PredictTableRef:
			source(n.Data)
		default:
		}
		return true
	})
}

// hasConditions reports whether root has a clause predicateColumns holds the
// columns of, other than one of constants alone.
func hasConditions(root ast.Node) bool {
	found := false
	ast.Inspect(root, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.SelectStmt:
			found = found || n.Op == ast.SetOpIntersect || n.Op == ast.SetOpExcept ||
				!constant(n.WhereClause, n.HavingClause, n.OffsetClause) ||
				n.Top != nil && !constant(n.Top.Count) || n.FetchClause != nil && !constant(n.FetchClause.Count)
		case *ast.JoinClause:
			found = found || n.Using != nil || !constant(n.Condition)
		// UNPIVOT drops a row whose value is NULL, and a full-text or semantic
		// search returns the rows whose text matches.
		case *ast.UnpivotExpr, *ast.FullTextTableRef, *ast.SemanticTableRef:
			found = true
		default:
		}
		return !found
	})
	// A table function's arguments, and the document of nodes(), decide how
	// many rows it returns.
	inspectTableFunctions(root, func(fn *ast.FuncCallExpr, xmlNodes bool) {
		found = found || xmlNodes || fn.Args != nil && !constant(fn.Args)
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
			case *ast.Literal, *ast.List, *ast.ParenExpr, *ast.BinaryExpr, *ast.UnaryExpr:
			default:
				only = false
			}
			return only
		})
	}
	return only
}
