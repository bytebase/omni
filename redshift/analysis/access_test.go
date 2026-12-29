package analysis

import (
	"cmp"
	"context"
	"errors"
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/redshift/ast"
	"github.com/bytebase/omni/redshift/parser"
)

// checkAccess holds a statement's access to its span (span.CheckAccess). A
// span here lists the tables of a query and of an UNLOAD alone, leaves out
// table functions, has a resource with no table for a function whose tables it
// cannot trace, and does not list the tables behind views.
func checkAccess(t testing.TB, statement string, resolved *analysis.ResolvedSpan, access *analysis.StatementAccess, err error) {
	t.Helper()
	if resolved.LookupError != nil {
		// Such a span lists no tables.
		resolved = &analysis.ResolvedSpan{Type: access.Type, SourceColumns: access.Tables, TablesBehindViews: access.TablesBehindViews}
	} else if err == nil {
		spanned, known := *resolved, *access
		spanned.SourceColumns = maps.Clone(resolved.SourceColumns)
		maps.DeleteFunc(spanned.SourceColumns, func(table analysis.ColumnResource, _ bool) bool { return table.Table == "" })
		known.Tables, known.TablesBehindViews = maps.Clone(access.Tables), nil
		maps.DeleteFunc(known.Tables, func(table analysis.ColumnResource, _ bool) bool {
			return !spanned.SourceColumns[table] && (access.Unexpanded[table] || access.Type != analysis.Select)
		})
		resolved, access = &spanned, &known
	}
	span.CheckAccess(t, statement, resolved, access, err)
}

// checkedSpan is q's span of statement, held to the statement's access.
func checkedSpan(t testing.TB, q *querySpanResolver, statement string) (*analysis.ResolvedSpan, error) {
	t.Helper()
	resolved, err := q.getQuerySpan(statement)
	if err == nil {
		access, err := q.resolveAccess(statement)
		checkAccess(t, statement, resolved, access, err)
	}
	return resolved, err
}

// TestAccessesAgreeWithSpans holds the access of every statement of the
// parser's corpus to its span, over a catalog that has the tables the
// statement names.
func TestAccessesAgreeWithSpans(t *testing.T) {
	for _, statement := range acceptedCorpusStatements(t) {
		schemas := map[string]*metadata.SchemaMetadata{}
		columns := []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}
		ast.Inspect(statement.Node.(ast.Node), func(n ast.Node) bool {
			if column, ok := n.(*ast.ColumnRef); ok {
				if parts := redshiftColumnRefParts(column); len(parts) > 0 {
					columns = append(columns, &metadata.ColumnMetadata{Name: parts[len(parts)-1], Type: "int"})
				}
			}
			return true
		})
		ast.Inspect(statement.Node.(ast.Node), func(n ast.Node) bool {
			if table, ok := n.(*ast.RangeVar); ok {
				name := cmp.Or(table.Schemaname, "public")
				if schemas[name] == nil {
					schemas[name] = &metadata.SchemaMetadata{Name: name}
				}
				schemas[name].Tables = append(schemas[name].Tables, &metadata.TableMetadata{Name: table.Relname, Columns: columns})
			}
			return true
		})
		database := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: slices.Collect(maps.Values(schemas))}
		q := newQuerySpanResolver("db", nil, func(string) (*metadata.DatabaseSchemaMetadata, error) { return database, nil })
		if _, err := checkedSpan(t, q, statement.Text); err != nil {
			// A statement with no lineage still has an access, but for one
			// that names tables of both kinds or unloads what does not parse.
			var parseErr *parser.ParseError
			if _, err := q.resolveAccess(statement.Text); err != nil && !errors.Is(err, errMixUserSystemTables) && !errors.As(err, &parseErr) {
				t.Errorf("%s: %v", statement.Text, err)
			}
		}
	}
}

// TestAccessNames holds Accesses to the names a Redshift statement can write,
// in the database db under the search path app, public.
func TestAccessNames(t *testing.T) {
	columns := []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}
	databases := map[string]*metadata.DatabaseSchemaMetadata{
		"db": {Name: "db", SearchPath: `"$user", app, public`, Schemas: []*metadata.SchemaMetadata{
			{
				Name:   "public",
				Tables: []*metadata.TableMetadata{{Name: "t", Columns: columns}},
				Views: []*metadata.ViewMetadata{
					{Name: "v", Definition: "CREATE VIEW public.v AS SELECT id FROM t;", Columns: columns},
					{Name: "over_other", Definition: "SELECT id FROM other.public.w", Columns: columns},
				},
				MaterializedViews: []*metadata.MaterializedViewMetadata{{Name: "mv", Definition: "CREATE MATERIALIZED VIEW public.mv AS SELECT id FROM v;"}},
			},
			{Name: "app", Tables: []*metadata.TableMetadata{{Name: "a", Columns: columns}}},
			{Name: "lake", ExternalTables: []*metadata.ExternalTableMetadata{{Name: "e"}}},
		}},
		"other": {Name: "other", Schemas: []*metadata.SchemaMetadata{{
			Name:   "public",
			Tables: []*metadata.TableMetadata{{Name: "t", Columns: columns}, {Name: "u", Columns: columns}},
			Views:  []*metadata.ViewMetadata{{Name: "w", Definition: "SELECT id FROM t", Columns: columns}},
		}}},
	}
	request := analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: analysis.Catalog{GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
		if databases[name] == nil {
			return nil, nil
		}
		return &analysis.Database{Name: name, Metadata: databases[name], ObjectCaseSensitive: true}, nil
	}}}
	for _, tc := range []struct {
		statement                  string
		queryType                  analysis.QueryType
		tables, behind, unexpanded []string
	}{
		{"SELECT * FROM t, a, lake.e", analysis.Select, []string{"db.app.a", "db.lake.e", "db.public.t"}, nil, nil},
		{"SELECT * FROM created", analysis.Select, []string{"db.app.created", "db.public.created"}, nil, []string{"db.app.created", "db.public.created"}},
		{"SELECT * FROM public.created", analysis.Select, []string{"db.public.created"}, nil, []string{"db.public.created"}},
		{"SELECT * FROM stl_query", analysis.SelectInfoSchema, nil, nil, nil},
		{"SELECT * FROM pg_get_late_binding_view_cols() cols(a name)", analysis.Select, nil, nil, nil},
		{"SELECT * FROM pg_class, f_rows(1)", analysis.Select, []string{"db.app.f_rows", "db.pg_class", "db.public.f_rows"}, nil, []string{"db.app.f_rows", "db.public.f_rows"}},
		// A table of another database of the cluster, and one's view.
		{"SELECT * FROM other.public.u", analysis.Select, []string{"other.public.u"}, nil, nil},
		{"SELECT * FROM other.public.w", analysis.Select, []string{"other.public.w"}, []string{"other.public.t"}, nil},
		{"SELECT * FROM unsynced.public.u", analysis.Select, []string{"unsynced.public.u"}, nil, []string{"unsynced.public.u"}},
		{"SELECT * FROM over_other", analysis.Select, []string{"db.public.over_other"}, []string{"other.public.t", "other.public.w"}, nil},
		{"SELECT * FROM mv", analysis.Select, []string{"db.public.mv"}, []string{"db.public.t", "db.public.v"}, nil},
		// Statements whose span lists no table.
		{"INSERT INTO t SELECT id FROM v", analysis.DML, []string{"db.public.t", "db.public.v"}, nil, nil},
		{"CREATE TABLE app.copied AS SELECT * FROM t", analysis.DDL, []string{"db.app.copied", "db.public.t"}, nil, []string{"db.app.copied"}},
		{"EXPLAIN SELECT * FROM t", analysis.Explain, []string{"db.public.t"}, nil, nil},
		{"SELECT set_config('search_path', 'app', false), id FROM t", analysis.QueryTypeUnknown, []string{"db.public.t"}, nil, nil},
		{"UNLOAD ('SELECT * FROM v') TO 's3://b/k' IAM_ROLE DEFAULT", analysis.DML, []string{"db.public.v"}, []string{"db.public.t"}, nil},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			accesses, err := Engine.Accesses(context.Background(), request, []analysis.QuerySpanStatement{{Text: tc.statement}})
			require.NoError(t, err)
			access := accesses[0]
			require.Equal(t, tc.queryType, access.Type)
			require.Equal(t, tc.tables, tableNames(access.Tables))
			require.Equal(t, tc.behind, tableNames(access.TablesBehindViews))
			require.Equal(t, tc.unexpanded, tableNames(access.Unexpanded))
		})
	}
}

func tableNames(tables analysis.ColumnSet) []string {
	var names []string
	for table := range tables {
		names = append(names, table.String())
	}
	slices.Sort(names)
	return names
}
