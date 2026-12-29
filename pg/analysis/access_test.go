package analysis

import (
	"context"
	"maps"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/span"
	metadatapb "github.com/bytebase/omni/metadata"
)

// checkAccess holds a statement's access to its span (span.CheckAccess). A
// span here does not say that a name is missing from the synced metadata: it
// leaves the name out, as it leaves out table functions, which may turn a
// statement over system tables alone into one over a user's too. It does not
// list the tables behind views either.
func checkAccess(t testing.TB, statement string, resolved *analysis.ResolvedSpan, access *analysis.StatementAccess, err error) {
	t.Helper()
	if err == nil {
		known := *access
		known.Tables, known.TablesBehindViews = maps.Clone(access.Tables), nil
		for table := range access.Tables {
			if access.Unexpanded[table] || isSystemResource(table) || table.Schema == "" {
				if !resolved.SourceColumns[table] {
					delete(known.Tables, table)
				}
			}
		}
		if resolved.Type == analysis.SelectInfoSchema && len(access.Unexpanded) > 0 && access.Type == analysis.Select {
			known.Type = resolved.Type
		}
		access = &known
	}
	span.CheckAccess(t, statement, resolved, access, err)
}

// accessOf returns what statement accesses in the database db, whose search
// path is app, public.
func accessOf(t *testing.T, statement string) *analysis.StatementAccess {
	t.Helper()
	columns := []*metadatapb.ColumnMetadata{column("id", "int4"), column("name", "text")}
	view := func(name, definition string) *metadatapb.ViewMetadata {
		return &metadatapb.ViewMetadata{Name: name, Definition: definition, Columns: columns}
	}
	database := &metadatapb.DatabaseSchemaMetadata{Name: "db", SearchPath: `"$user", app, public`, Schemas: []*metadatapb.SchemaMetadata{
		{
			Name:   "public",
			Tables: []*metadatapb.TableMetadata{{Name: "t", Columns: columns, Partitions: []*metadatapb.TablePartitionMetadata{{Name: "t_1"}}}, {Name: "x", Columns: columns}},
			Views: []*metadatapb.ViewMetadata{
				view("v", " SELECT t.id,\n    t.name\n   FROM public.t;"),
				view("over_v", "SELECT v.id, v.name FROM public.v, app.a"),
				view("over_function", "SELECT r.id, r.name FROM public.rows_of(1) r(id, name), pg_class c, generate_series(1, 2) g(g)"),
				view("over_dropped", "SELECT id, name FROM public.dropped"),
			},
			MaterializedViews: []*metadatapb.MaterializedViewMetadata{{Name: "mv", Definition: "SELECT over_v.id FROM public.over_v"}},
			Functions: []*metadatapb.FunctionMetadata{
				{Name: "rows_of", Definition: "CREATE FUNCTION public.rows_of(n integer) RETURNS TABLE(id integer, name text) LANGUAGE sql AS $$ SELECT id, name FROM public.x WHERE id = n $$"},
				{Name: "upper", Definition: "CREATE FUNCTION public.upper(n integer) RETURNS bigint LANGUAGE sql AS $$ SELECT count(*) FROM public.x WHERE name = 'guess' $$"},
			},
			Sequences: []*metadatapb.SequenceMetadata{{Name: "s"}},
		},
		{
			Name:      "app",
			Tables:    []*metadatapb.TableMetadata{{Name: "a", Columns: columns}},
			Functions: []*metadatapb.FunctionMetadata{{Name: "generate_subscripts", Definition: "CREATE FUNCTION app.generate_subscripts(d date) RETURNS SETOF date LANGUAGE sql AS $$ SELECT d $$"}},
		},
	}}
	request := analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: analysis.Catalog{GetDatabase: func(context.Context, string) (*analysis.Database, error) {
		return &analysis.Database{Name: "db", Metadata: database, ObjectCaseSensitive: true}, nil
	}}}
	statements := []analysis.QuerySpanStatement{{Text: statement, Start: analysis.Position{Line: 1, Column: 1}}}
	accesses, err := Engine.Accesses(context.Background(), request, statements)
	require.NoError(t, err)
	spans, err := Engine.QuerySpans(context.Background(), request, statements)
	require.NoError(t, err)
	checkAccess(t, statement, spans[0], accesses[0], nil)
	return accesses[0]
}

func TestAccessNames(t *testing.T) {
	for _, tc := range []struct {
		statement          string
		tables, unexpanded []string
	}{
		{"SELECT * FROM t, a", []string{"db.app.a", "db.public.t"}, nil},
		{"SELECT * FROM t_1", []string{"db.public.t_1"}, nil},
		{"SELECT last_value FROM s", []string{"db.public.s"}, nil},
		// A name the metadata does not have may be in any schema of the path.
		{"SELECT * FROM t, created", []string{"db.app.created", "db.public.created", "db.public.t"}, []string{"db.app.created", "db.public.created"}},
		{"SELECT * FROM app.created", []string{"db.app.created"}, []string{"db.app.created"}},
		{"SELECT * FROM db.app.created", []string{"db.app.created"}, []string{"db.app.created"}},
		{"CREATE TABLE app.created (id int REFERENCES t)", []string{"db.app.created", "db.public.t"}, []string{"db.app.created"}},
		// Views of pg_catalog the lists of system tables lack.
		{"SELECT * FROM pg_stat_user_tables", []string{"db.pg_stat_user_tables"}, nil},
		{"SELECT * FROM t, pg_stat_user_tables", []string{"db.pg_stat_user_tables", "db.public.t"}, nil},
		// A table function, wherever its rows are read, and not what it reads.
		{"SELECT * FROM rows_of(1)", []string{"db.public.rows_of"}, []string{"db.public.rows_of"}},
		{"SELECT id FROM a WHERE id IN (SELECT r.id FROM a.b.rows_of(1) r)", []string{"db.app.a", "db.b.rows_of"}, []string{"db.b.rows_of"}},
		{"SELECT * FROM ROWS FROM (rows_of(1), other(2) AS (x int), generate_series(1, 2)) AS f", []string{"db.app.other", "db.public.other", "db.public.rows_of"}, []string{"db.app.other", "db.public.other", "db.public.rows_of"}},
		{"SELECT * FROM generate_series(1, 2), pg_catalog.unnest(ARRAY[1]), CURRENT_DATE", nil, nil},
		// The path has an overload of this built-in function.
		{"SELECT * FROM generate_subscripts(CURRENT_DATE)", []string{"db.app.generate_subscripts"}, []string{"db.app.generate_subscripts"}},
		// One called in an expression returns a value.
		{"SELECT rows_of(1) FROM a", []string{"db.app.a"}, nil},
		// Names that are no table's.
		{"CREATE TYPE pair AS (a int, b int)", nil, nil},
		{"CREATE SEQUENCE created", nil, nil},
		{"ALTER SEQUENCE created RESTART", nil, nil},
		{"ALTER INDEX created RENAME TO other", nil, nil},
		{"ALTER INDEX created SET (fillfactor = 70)", nil, nil},
		{"ALTER SEQUENCE created SET SCHEMA app", nil, nil},
		{"REINDEX INDEX created", nil, nil},
		{"REINDEX TABLE app.created", []string{"db.app.created"}, []string{"db.app.created"}},
		{"SELECT y.id FROM t AS y FOR UPDATE OF y", []string{"db.public.t"}, nil},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			access := accessOf(t, tc.statement)
			require.ElementsMatch(t, tc.tables, columnNames(access.Tables))
			require.ElementsMatch(t, tc.unexpanded, columnNames(access.Unexpanded))
		})
	}
}

// TestAccessConditionsOfOverload holds HasConditions to covering the body of a
// function that shares a built-in one's name.
func TestAccessConditionsOfOverload(t *testing.T) {
	for statement, conditions := range map[string]bool{
		"SELECT upper(1)":                        true,
		"SELECT public.upper(1)":                 true,
		"SELECT upper(1) FROM a":                 true,
		"SELECT pg_catalog.upper('a')":           false,
		"SELECT lower('a'), length(name) FROM t": false,
	} {
		t.Run(statement, func(t *testing.T) {
			require.Equal(t, conditions, accessOf(t, statement).HasConditions)
		})
	}
}

func TestAccessBehindViews(t *testing.T) {
	for _, tc := range []struct {
		statement          string
		behind, unexpanded []string
	}{
		{"SELECT * FROM v", []string{"db.public.t"}, nil},
		{"SELECT * FROM v, t", nil, nil},
		{"SELECT * FROM mv", []string{"db.app.a", "db.public.over_v", "db.public.t", "db.public.v"}, nil},
		{"SELECT * FROM over_function", []string{"db.pg_class", "db.public.rows_of"}, []string{"db.public.rows_of"}},
		{"SELECT * FROM over_dropped", []string{"db.public.dropped"}, []string{"db.public.dropped"}},
		{"INSERT INTO t SELECT * FROM over_v", []string{"db.app.a", "db.public.v"}, nil},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			access := accessOf(t, tc.statement)
			require.ElementsMatch(t, tc.behind, columnNames(access.TablesBehindViews))
			require.ElementsMatch(t, tc.unexpanded, columnNames(access.Unexpanded))
		})
	}
}
