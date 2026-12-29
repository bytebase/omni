package analysis

import (
	"fmt"
	"slices"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/pg/ast"
)

// extractAccessTables returns every table and view statement names, resolving
// unqualified names through the search path. A name the synced metadata does
// not have, such as a CTE or a pseudo table, is left out; system relations
// are kept as written.
func (e *querySpanExtractor) extractAccessTables(statement string) ([]analysis.ColumnResource, error) {
	nodes, err := parseNodes(statement)
	if err != nil {
		return nil, fmt.Errorf("failed to parse PostgreSQL statement: %w", err)
	}

	if len(nodes) != 1 {
		return nil, fmt.Errorf("expected exactly 1 statement, got %d", len(nodes))
	}
	return e.accessTablesOfNode(nodes[0])
}

// accessTablesOfNode is extractAccessTables for a statement already parsed.
func (e *querySpanExtractor) accessTablesOfNode(node ast.Node) ([]analysis.ColumnResource, error) {
	tables, _, err := e.relationsNamed(node, e.searchPath)
	return tables, err
}

// relationsNamed returns the tables and views node names, unqualified ones
// resolved through searchPath, and as written the names the synced metadata
// does not have.
func (e *querySpanExtractor) relationsNamed(node ast.Node, searchPath []string) (tables, missing []analysis.ColumnResource, err error) {
	extractor := &accessTableExtractor{
		defaultDatabase: e.defaultDatabase,
		searchPath:      searchPath,
		getDatabase:     e.catalog.GetDatabase,
	}

	extractor.walk(node, nil, nil)

	if extractor.err != nil {
		return nil, nil, fmt.Errorf("failed to extract access tables: %w", extractor.err)
	}

	return extractor.accessTables, extractor.missing, nil
}

type accessTableExtractor struct {
	err             error
	defaultDatabase string
	searchPath      []string
	accessTables    []analysis.ColumnResource
	// missing holds the names the synced metadata does not have, as written.
	missing     []analysis.ColumnResource
	getDatabase func(name string) (database, error)
	// targets holds the target relations of the DML statements walked.
	targets map[*ast.RangeVar]bool
	// others holds the names walked that are no table's.
	others map[*ast.RangeVar]bool
}

// walk finds every table reference (RangeVar) under n. ctes holds the names
// of the common table expressions in scope: an unqualified reference to one
// reads the CTE, not a relation, as PostgreSQL's parser resolves it. skip is
// the WITH clause of n, which walkWith has already visited.
func (a *accessTableExtractor) walk(n ast.Node, ctes []string, skip ast.Node) {
	if w := withClauseOf(n); w != nil && skip == nil {
		a.walkWith(n, w, ctes)
		return
	}
	ast.Inspect(n, func(c ast.Node) bool {
		if a.err != nil || (skip != nil && c == skip) {
			return false
		}
		if c != n {
			if w := withClauseOf(c); w != nil {
				a.walkWith(c, w, ctes)
				return false
			}
		}
		if rv := dmlTarget(c); rv != nil {
			// A statement's target is a relation whatever CTE shares its
			// name.
			// pg: src/backend/parser/parse_clause.c — setTargetTable
			if a.targets == nil {
				a.targets = map[*ast.RangeVar]bool{}
			}
			a.targets[rv] = true
		}
		for _, name := range otherNames(c) {
			if a.others == nil {
				a.others = map[*ast.RangeVar]bool{}
			}
			a.others[name] = true
		}
		if rv, ok := c.(*ast.RangeVar); ok && (a.targets[rv] || !(rv.Schemaname == "" && rv.Catalogname == "" && slices.Contains(ctes, rv.Relname))) {
			a.processRangeVar(rv)
		}
		return true
	})
}

// walkWith walks a statement with a WITH clause. A CTE's own query sees the
// CTEs before it, or, in WITH RECURSIVE, every CTE of the clause; the rest of
// the statement sees them all.
func (a *accessTableExtractor) walkWith(n ast.Node, w *ast.WithClause, outer []string) {
	var names []string
	var ctes []*ast.CommonTableExpr
	if w.Ctes != nil {
		for _, item := range w.Ctes.Items {
			if cte, ok := item.(*ast.CommonTableExpr); ok {
				ctes = append(ctes, cte)
				names = append(names, cte.Ctename)
			}
		}
	}
	for i, cte := range ctes {
		visible := names[:i]
		if w.Recursive {
			visible = names
		}
		a.walk(cte, append(slices.Clone(outer), visible...), nil)
	}
	a.walk(n, append(slices.Clone(outer), names...), w)
}

// dmlTarget returns the target relation of an INSERT, UPDATE, DELETE or
// MERGE, or nil.
func dmlTarget(n ast.Node) *ast.RangeVar {
	switch n := n.(type) {
	case *ast.InsertStmt:
		return n.Relation
	case *ast.UpdateStmt:
		return n.Relation
	case *ast.DeleteStmt:
		return n.Relation
	case *ast.MergeStmt:
		return n.Relation
	}
	return nil
}

// otherNames returns the names n holds as it holds a table's that are not one:
// a FROM item's in a locking clause, and a type's, a sequence's or an index's
// in a statement that defines or changes it.
func otherNames(n ast.Node) []*ast.RangeVar {
	object := func(name *ast.RangeVar, kind ast.ObjectType) []*ast.RangeVar {
		switch kind {
		case ast.OBJECT_INDEX, ast.OBJECT_SEQUENCE, ast.OBJECT_TYPE, ast.OBJECT_ATTRIBUTE:
			return []*ast.RangeVar{name}
		default:
			return nil
		}
	}
	switch n := n.(type) {
	case *ast.LockingClause:
		var names []*ast.RangeVar
		if n.LockedRels != nil {
			for _, item := range n.LockedRels.Items {
				if name, ok := item.(*ast.RangeVar); ok {
					names = append(names, name)
				}
			}
		}
		return names
	case *ast.CompositeTypeStmt:
		return []*ast.RangeVar{n.Typevar}
	case *ast.CreateSeqStmt:
		return []*ast.RangeVar{n.Sequence}
	case *ast.AlterSeqStmt:
		return []*ast.RangeVar{n.Sequence}
	case *ast.AlterTableStmt:
		return object(n.Relation, ast.ObjectType(n.ObjType))
	case *ast.RenameStmt:
		return object(n.Relation, n.RenameType)
	case *ast.AlterObjectSchemaStmt:
		return object(n.Relation, n.ObjectType)
	case *ast.ReindexStmt:
		if n.Kind == ast.REINDEX_OBJECT_INDEX {
			return []*ast.RangeVar{n.Relation}
		}
	}
	return nil
}

// withClauseOf returns the WITH clause of a statement that can have one.
func withClauseOf(n ast.Node) *ast.WithClause {
	switch n := n.(type) {
	case *ast.SelectStmt:
		return n.WithClause
	case *ast.InsertStmt:
		return n.WithClause
	case *ast.UpdateStmt:
		return n.WithClause
	case *ast.DeleteStmt:
		return n.WithClause
	case *ast.MergeStmt:
		return n.WithClause
	}
	return nil
}

func (a *accessTableExtractor) processRangeVar(rv *ast.RangeVar) {
	resource := analysis.ColumnResource{
		Database: a.defaultDatabase,
	}

	if rv.Catalogname != "" {
		resource.Database = rv.Catalogname
		resource.Schema = rv.Schemaname
		resource.Table = rv.Relname
	} else if rv.Schemaname != "" {
		resource.Schema = rv.Schemaname
		resource.Table = rv.Relname
	} else {
		resource.Table = rv.Relname
	}

	if !isSystemResource(resource) {
		searchPath := a.searchPath
		if resource.Schema != "" {
			searchPath = []string{resource.Schema}
		}

		databaseMetadata, err := a.getDatabase(a.defaultDatabase)
		if err != nil {
			a.err = fmt.Errorf("failed to get database metadata for database: %s: %w", a.defaultDatabase, err)
			return
		}
		var schemaName, name string
		if databaseMetadata != nil {
			schemaName, name = databaseMetadata.SearchRelation(searchPath, resource.Table)
		}
		// A pseudo table, or a table or a view the sync does not have.
		if schemaName == "" && name == "" {
			if !a.others[rv] {
				a.missing = append(a.missing, resource)
			}
			return
		}
		resource.Schema = schemaName
	}

	a.accessTables = append(a.accessTables, resource)
}

// isMixedQuery checks whether the query accesses the user table and system table at the same time.
func isMixedQuery(m analysis.ColumnSet) (bool, bool) {
	hasSystem, hasUser := false, false
	for table := range m {
		if isSystemResource(table) {
			hasSystem = true
		} else {
			hasUser = true
		}
	}

	if hasSystem && hasUser {
		return false, true
	}

	return !hasUser && hasSystem, false
}

func isSystemResource(resource analysis.ColumnResource) bool {
	// User can access the system table/view by name directly without database/schema name.
	// For example: `SELECT * FROM pg_database`, which will access the system table `pg_database`.
	// Additionally, user can create a table/view with the same name with system table/view and access them
	// by specify the schema name, for example:
	// `CREATE TABLE pg_database(id INT); SELECT * FROM public.pg_database;` which will access the user table `pg_database`.
	if IsSystemSchema(resource.Schema) {
		return true
	}
	if resource.Schema == "" && IsSystemView(resource.Table) {
		return true
	}
	if resource.Schema == "" && IsSystemTable(resource.Table) {
		return true
	}
	return false
}
