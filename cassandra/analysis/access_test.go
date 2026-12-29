package analysis

import (
	"context"
	"errors"
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
)

// checkedSpan is resolveQuerySpan, holding resolveAccess to the span it
// returns. A span lists no table of a statement that neither reads nor writes
// rows, or that is a TRUNCATE.
func checkedSpan(t testing.TB, statement string, opts resolveOptions) (*analysis.ResolvedSpan, error) {
	t.Helper()
	resolved, err := resolveQuerySpan(statement, opts)
	if err != nil {
		return nil, err
	}
	access, accessErr := resolveAccess(statement, opts)
	checked := *resolved
	if accessErr == nil && resolved.Type != analysis.Select && len(resolved.SourceColumns) == 0 {
		checked.SourceColumns = access.Tables
	}
	span.CheckAccess(t, statement, &checked, access, accessErr)
	return resolved, nil
}

// accessMetadata is keyspaces ks and ks2 as cassandra/driver's sync stores
// them: table t in both, and in ks table Mixed and materialized view mv over
// t, and view bare, whose base table is not stored.
func accessMetadata(keyspace string) (*metadata.DatabaseSchemaMetadata, error) {
	columns := []*metadata.ColumnMetadata{{Name: "id", Type: "int"}, {Name: "name", Type: "text"}}
	schema := &metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{{Name: "t", Columns: columns}}}
	switch keyspace {
	case "ks":
		schema.Tables = append(schema.Tables, &metadata.TableMetadata{Name: "Mixed", Columns: columns})
		schema.MaterializedViews = []*metadata.MaterializedViewMetadata{
			{Name: "mv", Columns: columns, DependencyColumns: []*metadata.DependencyColumn{{Table: "t", Column: "id"}, {Table: "t", Column: "name"}}},
			{Name: "bare", Columns: columns},
		}
	case "ks2":
	case "broken":
		return nil, errors.New("metadata store is down")
	default:
		return nil, nil
	}
	return &metadata.DatabaseSchemaMetadata{Name: keyspace, Schemas: []*metadata.SchemaMetadata{schema}}, nil
}

func tableNames(tables analysis.ColumnSet) []string {
	var names []string
	for table := range tables {
		names = append(names, table.String())
	}
	slices.Sort(names)
	return names
}

func TestAccessNames(t *testing.T) {
	for _, tc := range []struct {
		statement                  string
		queryType                  analysis.QueryType
		tables, behind, unexpanded []string
		conditions                 bool
	}{
		{statement: "-- nothing"},
		{statement: "SELECT * FROM t", queryType: analysis.Select, tables: []string{"ks.t"}},
		{statement: "SELECT JSON * FROM T", queryType: analysis.Select, tables: []string{"ks.t"}},
		{statement: `SELECT id FROM ks."Mixed" WHERE id = 1`, queryType: analysis.Select, tables: []string{"ks.Mixed"}, conditions: true},
		{statement: "SELECT id FROM KS2.t WHERE token(id) > 0 LIMIT 5", queryType: analysis.Select, tables: []string{"ks2.t"}, conditions: true},
		{statement: "SELECT id FROM t PER PARTITION LIMIT 1 LIMIT 10 ALLOW FILTERING", queryType: analysis.Select, tables: []string{"ks.t"}},
		// A user-defined function has no statement to read a table with.
		{statement: "SELECT ks2.f(name) FROM t", queryType: analysis.Select, tables: []string{"ks.t"}},

		// A materialized view is over one table of its keyspace.
		{statement: "SELECT * FROM mv", queryType: analysis.Select, tables: []string{"ks.mv"}, behind: []string{"ks.t"}},
		{statement: "SELECT count(*) FROM mv WHERE name = 'a'", queryType: analysis.Select, tables: []string{"ks.mv"}, behind: []string{"ks.t"}, conditions: true},
		{statement: "SELECT * FROM bare", queryType: analysis.Select, tables: []string{"ks.bare"}, unexpanded: []string{"ks.bare"}},

		// What the catalog does not hold, or cannot look up, may be a view. A
		// table of Cassandra's own is none.
		{statement: "SELECT id FROM gone", queryType: analysis.Select, tables: []string{"ks.gone"}, unexpanded: []string{"ks.gone"}},
		{statement: "SELECT id FROM mixed", queryType: analysis.Select, tables: []string{"ks.mixed"}, unexpanded: []string{"ks.mixed"}},
		{statement: "SELECT id FROM nosuch.t", queryType: analysis.Select, tables: []string{"nosuch.t"}, unexpanded: []string{"nosuch.t"}},
		{statement: "SELECT id FROM broken.t", queryType: analysis.Select, tables: []string{"broken.t"}, unexpanded: []string{"broken.t"}},
		{statement: "SELECT * FROM broken.t", queryType: analysis.Select, tables: []string{"broken.t"}, unexpanded: []string{"broken.t"}},
		{statement: "SELECT * FROM system.local", queryType: analysis.Select, tables: []string{"system.local"}},
		{statement: "SELECT * FROM system_schema.tables WHERE keyspace_name = 'ks'", queryType: analysis.Select, tables: []string{"system_schema.tables"}, conditions: true},
		{statement: "SELECT * FROM system_views.clients", queryType: analysis.Select, tables: []string{"system_views.clients"}},

		// What a statement writes.
		{statement: "INSERT INTO t (id, name) VALUES (1, 'a') IF NOT EXISTS", queryType: analysis.DML, tables: []string{"ks.t"}},
		{statement: `INSERT INTO ks2.t JSON '{"id": 1}'`, queryType: analysis.DML, tables: []string{"ks2.t"}},
		{statement: "UPDATE t SET name = 'a' WHERE id = 1 IF name = 'b'", queryType: analysis.DML, tables: []string{"ks.t"}, conditions: true},
		{statement: "DELETE name FROM t WHERE id = 1", queryType: analysis.DML, tables: []string{"ks.t"}, conditions: true},
		{statement: "BEGIN BATCH INSERT INTO t (id) VALUES (1); DELETE FROM ks2.t WHERE id = 1; APPLY BATCH", queryType: analysis.DML, tables: []string{"ks.t", "ks2.t"}, conditions: true},
		{statement: "BEGIN BATCH INSERT INTO t (id) VALUES (1); INSERT INTO ks2.t (id) VALUES (1); APPLY BATCH", queryType: analysis.DML, tables: []string{"ks.t", "ks2.t"}},
		{statement: "TRUNCATE TABLE t", queryType: analysis.DML, tables: []string{"ks.t"}},
		{statement: "USE ks2", queryType: analysis.DML},

		// What a statement defines or describes.
		{statement: "CREATE TABLE n (id int PRIMARY KEY)", queryType: analysis.DDL, tables: []string{"ks.n"}, unexpanded: []string{"ks.n"}},
		{statement: "ALTER TABLE t ADD c int", queryType: analysis.DDL, tables: []string{"ks.t"}},
		{statement: "DROP TABLE IF EXISTS ks2.t", queryType: analysis.DDL, tables: []string{"ks2.t"}},
		{statement: "CREATE INDEX i ON t (name)", queryType: analysis.DDL, tables: []string{"ks.t"}},
		{statement: "DROP INDEX i", queryType: analysis.DDL},
		{statement: "CREATE MATERIALIZED VIEW mv2 AS SELECT id, name FROM t WHERE name IS NOT NULL AND id IS NOT NULL PRIMARY KEY (name, id)", queryType: analysis.DDL, tables: []string{"ks.mv2", "ks.t"}, unexpanded: []string{"ks.mv2"}},
		{statement: "ALTER MATERIALIZED VIEW mv WITH comment = 'x'", queryType: analysis.DDL, tables: []string{"ks.mv"}, behind: []string{"ks.t"}},
		{statement: "DROP MATERIALIZED VIEW mv", queryType: analysis.DDL, tables: []string{"ks.mv"}, behind: []string{"ks.t"}},
		{statement: "CREATE TRIGGER g ON t USING 'x'", queryType: analysis.DDL, tables: []string{"ks.t"}},
		{statement: "DROP TRIGGER g ON t", queryType: analysis.DDL, tables: []string{"ks.t"}},
		{statement: "CREATE TYPE ty (a int)", queryType: analysis.DDL},
		{statement: "GRANT SELECT ON t TO alice", queryType: analysis.DDL, tables: []string{"ks.t"}},
		{statement: "GRANT SELECT ON KEYSPACE ks TO alice", queryType: analysis.DDL},
		{statement: "REVOKE SELECT ON TABLE ks2.t FROM alice", queryType: analysis.DDL, tables: []string{"ks2.t"}},
		{statement: "LIST ALL PERMISSIONS ON t", queryType: analysis.SelectInfoSchema, tables: []string{"ks.t"}},
		{statement: "DESCRIBE TABLE t", queryType: analysis.SelectInfoSchema, tables: []string{"ks.t"}},
		{statement: "DESCRIBE MATERIALIZED VIEW mv", queryType: analysis.SelectInfoSchema, tables: []string{"ks.mv"}, behind: []string{"ks.t"}},
		{statement: "DESCRIBE ks2.t", queryType: analysis.SelectInfoSchema, tables: []string{"ks2.t"}},
		{statement: "DESCRIBE KEYSPACE ks2", queryType: analysis.SelectInfoSchema},
		{statement: "DESCRIBE TABLES", queryType: analysis.SelectInfoSchema},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			access, err := resolveAccess(tc.statement, resolveOptions{DefaultKeyspace: "ks", GetDatabaseMetadata: accessMetadata})
			require.NoError(t, err)
			require.Equal(t, tc.queryType, access.Type)
			require.Equal(t, tc.tables, tableNames(access.Tables))
			require.Equal(t, tc.behind, tableNames(access.TablesBehindViews))
			require.Equal(t, tc.unexpanded, tableNames(access.Unexpanded))
			require.Equal(t, tc.conditions, access.HasConditions)
		})
	}
}

// TestAccessesWithoutTheCatalog holds Accesses to naming a relation, and to
// saying that it may be a materialized view, when its keyspace cannot be looked
// up.
func TestAccessesWithoutTheCatalog(t *testing.T) {
	statements := []analysis.QuerySpanStatement{{Text: "SELECT name FROM mv", Start: analysis.Position{Line: 1, Column: 1}}}
	mv := analysis.ColumnResource{Database: "ks", Table: "mv"}
	for name, get := range map[string]func(context.Context, string) (*analysis.Database, error){
		"no catalog": nil,
		"unsynced":   func(context.Context, string) (*analysis.Database, error) { return nil, nil },
		"unreadable": func(context.Context, string) (*analysis.Database, error) { return nil, errors.New("store is down") },
	} {
		t.Run(name, func(t *testing.T) {
			request := analysis.QuerySpanRequest{DefaultDatabase: "ks", Catalog: analysis.Catalog{GetDatabase: get}}
			accesses, err := Engine.Accesses(context.Background(), request, statements)
			require.NoError(t, err)
			require.Len(t, accesses, 1)
			require.Equal(t, analysis.ColumnSet{mv: true}, accesses[0].Tables)
			require.Equal(t, analysis.ColumnSet{mv: true}, accesses[0].Unexpanded)
			require.Empty(t, accesses[0].TablesBehindViews)
		})
	}
}

// TestAccessesKeepTheKeyspace holds Accesses to reading each statement of a
// script in the default keyspace, as QuerySpans does.
func TestAccessesKeepTheKeyspace(t *testing.T) {
	var statements []analysis.QuerySpanStatement
	for _, text := range []string{"SELECT id FROM t", "USE ks2", "SELECT id FROM t"} {
		statements = append(statements, analysis.QuerySpanStatement{Text: text, Start: analysis.Position{Line: 1, Column: 1}})
	}
	request := analysis.QuerySpanRequest{DefaultDatabase: "ks"}
	accesses, err := Engine.Accesses(context.Background(), request, statements)
	require.NoError(t, err)
	spans, err := Engine.QuerySpans(context.Background(), request, statements)
	require.NoError(t, err)
	require.Len(t, accesses, 3)
	for i, access := range accesses {
		require.Equal(t, spans[i].SourceColumns, access.Tables)
		require.Empty(t, access.Database)
	}
	require.Equal(t, []string{"ks.t"}, tableNames(accesses[2].Tables))
}

// TestAccessDecidesEveryName fails when cassandra/ast declares a node that
// holds an object's name and getAccess says nothing of it, so a new statement
// cannot name a table unnoticed. A field that names no table is listed here.
func TestAccessDecidesEveryName(t *testing.T) {
	noTable := map[string]bool{
		"ColumnMask.Function": true, "CreateFunctionStmt.Name": true, "DropFunctionStmt.Name": true,
		"CreateAggregateStmt.Name": true, "DropAggregateStmt.Name": true,
		"CreateTypeStmt.Name": true, "AlterTypeStmt.Name": true, "DropTypeStmt.Name": true,
		"DropIndexStmt.Name": true,
	}
	fset := token.NewFileSet()
	source, err := goparser.ParseFile(fset, "access.go", nil, 0)
	require.NoError(t, err)
	read := map[string]bool{}
	goast.Inspect(source, func(n goast.Node) bool {
		clause, ok := n.(*goast.CaseClause)
		if !ok || len(clause.List) != 1 {
			return true
		}
		star, ok := clause.List[0].(*goast.StarExpr)
		if !ok {
			return true
		}
		node := star.X.(*goast.SelectorExpr).Sel.Name
		goast.Inspect(clause, func(n goast.Node) bool {
			if call, ok := n.(*goast.CallExpr); ok {
				if fn, ok := call.Fun.(*goast.Ident); ok && fn.Name == "name" {
					read[node+"."+call.Args[0].(*goast.SelectorExpr).Sel.Name] = true
				}
			}
			return true
		})
		return true
	})
	nodes, err := goparser.ParseFile(fset, "../ast/node.go", nil, 0)
	require.NoError(t, err)
	names := 0
	goast.Inspect(nodes, func(n goast.Node) bool {
		spec, ok := n.(*goast.TypeSpec)
		if !ok {
			return true
		}
		node, ok := spec.Type.(*goast.StructType)
		if !ok {
			return false
		}
		for _, field := range node.Fields.List {
			star, ok := field.Type.(*goast.StarExpr)
			if !ok {
				continue
			}
			if ident, ok := star.X.(*goast.Ident); !ok || ident.Name != "QualifiedName" {
				continue
			}
			for _, name := range field.Names {
				names++
				key := spec.Name.Name + "." + name.Name
				if read[key] == noTable[key] {
					t.Errorf("%s: read as a table %t, listed as none %t", key, read[key], noTable[key])
				}
			}
		}
		return false
	})
	require.NotZero(t, names)
}
