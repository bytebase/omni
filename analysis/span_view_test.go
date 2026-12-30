package analysis_test

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	bigquery "github.com/bytebase/omni/bigquery/analysis"
	cassandra "github.com/bytebase/omni/cassandra/analysis"
	cockroachdb "github.com/bytebase/omni/cockroachdb/analysis"
	databricks "github.com/bytebase/omni/databricks/analysis"
	doris "github.com/bytebase/omni/doris/analysis"
	mariadb "github.com/bytebase/omni/mariadb/analysis"
	"github.com/bytebase/omni/metadata"
	mssql "github.com/bytebase/omni/mssql/analysis"
	mysql "github.com/bytebase/omni/mysql/analysis"
	oceanbase "github.com/bytebase/omni/oceanbase/analysis"
	oracle "github.com/bytebase/omni/oracle/analysis"
	pg "github.com/bytebase/omni/pg/analysis"
	redshift "github.com/bytebase/omni/redshift/analysis"
	snowflake "github.com/bytebase/omni/snowflake/analysis"
	spanner "github.com/bytebase/omni/spanner/analysis"
	starrocks "github.com/bytebase/omni/starrocks/analysis"
	tidb "github.com/bytebase/omni/tidb/analysis"
	trino "github.com/bytebase/omni/trino/analysis"
)

// viewSpanEngine is one engine's catalog for TestSpanNamesAViewAndNotItsTables:
// table t and a view v over it in database db, and, where an engine reads
// across databases, a view v2 in database db2 over db's t.
type viewSpanEngine struct {
	resolver analysis.QuerySpanResolver
	db, db2  string
	schema   string
	// upper spells every identifier in upper case, as a case-folding engine
	// stores it.
	upper bool
	// crossFrom is how v2's definition names db's t.
	crossFrom string
	// createView stores a definition as its whole CREATE VIEW statement.
	createView bool
	// materialized reads a materialized view, the only view the engine has,
	// whose base table its metadata names in DependencyColumns.
	materialized bool
	// behind is what TablesBehindViews holds for a read of v. An engine that
	// does not resolve a view's definition holds nothing.
	behind []string
}

// TestSpanNamesAViewAndNotItsTables holds every engine's query span to the
// contract on ResolvedSpan.SourceColumns: a read of a view names the view and
// never what the view reads, which goes to TablesBehindViews. Bytebase
// authorizes a statement on SourceColumns, and a reader granted a view reads
// it whatever the view reads.
func TestSpanNamesAViewAndNotItsTables(t *testing.T) {
	mysqlFamily := func(r analysis.QuerySpanResolver, behind []string) viewSpanEngine {
		return viewSpanEngine{resolver: r, db: "db", db2: "db2", crossFrom: "db.t", behind: behind}
	}
	engines := map[string]viewSpanEngine{
		"mysql":       mysqlFamily(mysql.Engine, []string{"db.t"}),
		"mariadb":     mysqlFamily(mariadb.Engine, []string{"db.t"}),
		"tidb":        mysqlFamily(tidb.Engine, []string{"db.t"}),
		"oceanbase":   mysqlFamily(oceanbase.Engine, []string{"db.t"}),
		"doris":       mysqlFamily(doris.Engine, nil),
		"starrocks":   mysqlFamily(starrocks.Engine, nil),
		"bigquery":    mysqlFamily(bigquery.Engine, []string{"db.t"}),
		"spanner":     {resolver: spanner.Engine, db: "db", behind: []string{"db.t"}},
		"pg":          {resolver: pg.Engine, db: "db", schema: "public"},
		"redshift":    {resolver: redshift.Engine, db: "db", schema: "public"},
		"cockroachdb": {resolver: cockroachdb.Engine, db: "db", schema: "public"},
		"mssql":       {resolver: mssql.Engine, db: "db", db2: "db2", schema: "dbo", crossFrom: "db.dbo.t", createView: true, behind: []string{"db.dbo.t"}},
		"oracle":      {resolver: oracle.Engine, db: "DB", db2: "DB2", upper: true, crossFrom: "DB.T", behind: []string{"DB.T"}},
		"snowflake":   {resolver: snowflake.Engine, db: "DB", db2: "DB2", schema: "PUBLIC", upper: true, crossFrom: "DB.PUBLIC.T", createView: true, behind: []string{"DB.PUBLIC.T"}},
		"databricks":  {resolver: databricks.Engine, db: "db", db2: "db2", schema: "default", crossFrom: "db.default.t", behind: []string{"db.default.t"}},
		"cassandra":   {resolver: cassandra.Engine, db: "db", materialized: true, behind: []string{"db.t"}},
	}
	for name, e := range engines {
		t.Run(name, func(t *testing.T) {
			span := resolveViewSpan(t, e, e.db, "v")
			require.Equal(t, []string{tableName(e, e.db, "v")}, sortedTables(span.SourceColumns))
			require.Equal(t, e.behind, sortedTables(span.TablesBehindViews))
			if e.db2 == "" {
				return
			}
			span = resolveViewSpan(t, e, e.db2, "v2")
			require.Equal(t, []string{tableName(e, e.db2, "v2")}, sortedTables(span.SourceColumns))
			require.Equal(t, e.behind, sortedTables(span.TablesBehindViews))
		})
	}
}

// TestTrinoSpanNamesWhatAViewReads records the one engine that still breaks
// the contract above: Trino's span lists every column a view reads among its
// source columns, so Bytebase demands a grant on the tables behind a view.
// It must name the view alone, and this test fails once it does, to move
// Trino into TestSpanNamesAViewAndNotItsTables.
func TestTrinoSpanNamesWhatAViewReads(t *testing.T) {
	e := viewSpanEngine{resolver: trino.Engine, db: "db", schema: "public"}
	span := resolveViewSpan(t, e, e.db, "v")
	require.Equal(t, []string{"db.public.t", "db.public.v"}, sortedTables(span.SourceColumns))
}

func resolveViewSpan(t *testing.T, e viewSpanEngine, database, view string) *analysis.ResolvedSpan {
	t.Helper()
	spans, err := e.resolver.QuerySpans(context.Background(), analysis.QuerySpanRequest{
		Instance:        "instance",
		DefaultDatabase: database,
		DefaultSchema:   e.schema,
		Catalog:         viewSpanCatalog(e),
	}, []analysis.QuerySpanStatement{{Text: "SELECT * FROM " + ident(e, view), Start: analysis.Position{Line: 1, Column: 1}}})
	require.NoError(t, err)
	require.Len(t, spans, 1)
	require.Nil(t, spans[0].NotFoundError)
	return spans[0]
}

func viewSpanCatalog(e viewSpanEngine) analysis.Catalog {
	columns := func() []*metadata.ColumnMetadata {
		return []*metadata.ColumnMetadata{{Name: ident(e, "id"), Type: "int"}, {Name: ident(e, "name"), Type: "text"}}
	}
	definition := func(view, from string) string {
		query := fmt.Sprintf("SELECT %s, %s FROM %s", ident(e, "id"), ident(e, "name"), from)
		if e.createView {
			return fmt.Sprintf("CREATE VIEW %s.%s AS %s", e.schema, ident(e, view), query)
		}
		return query
	}
	schema := &metadata.SchemaMetadata{
		Name:   e.schema,
		Tables: []*metadata.TableMetadata{{Name: ident(e, "t"), Columns: columns()}},
	}
	if e.materialized {
		schema.MaterializedViews = []*metadata.MaterializedViewMetadata{{
			Name: ident(e, "v"),
			DependencyColumns: []*metadata.DependencyColumn{
				{Schema: e.schema, Table: ident(e, "t"), Column: ident(e, "id")},
				{Schema: e.schema, Table: ident(e, "t"), Column: ident(e, "name")},
			},
		}}
	} else {
		schema.Views = []*metadata.ViewMetadata{{Name: ident(e, "v"), Definition: definition("v", ident(e, "t")), Columns: columns()}}
	}
	databases := map[string]*metadata.DatabaseSchemaMetadata{
		e.db: {Name: e.db, Schemas: []*metadata.SchemaMetadata{schema}},
	}
	if e.db2 != "" {
		databases[e.db2] = &metadata.DatabaseSchemaMetadata{Name: e.db2, Schemas: []*metadata.SchemaMetadata{{
			Name:  e.schema,
			Views: []*metadata.ViewMetadata{{Name: ident(e, "v2"), Definition: definition("v2", e.crossFrom), Columns: columns()}},
		}}}
	}
	get := func(_ context.Context, name string) (*analysis.Database, error) {
		database, ok := databases[name]
		if !ok {
			return nil, nil
		}
		return &analysis.Database{Name: name, Metadata: database, ObjectCaseSensitive: !e.upper}, nil
	}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) {
			var names []string
			for name := range databases {
				names = append(names, name)
			}
			slices.Sort(names)
			return names, nil
		},
		GetDatabase: get,
		GetInstanceDatabase: func(ctx context.Context, _, name string) (*analysis.Database, error) {
			return get(ctx, name)
		},
	}
}

func ident(e viewSpanEngine, name string) string {
	if e.upper {
		return strings.ToUpper(name)
	}
	return name
}

func tableName(e viewSpanEngine, database, table string) string {
	return strings.Join(slices.DeleteFunc([]string{database, e.schema, ident(e, table)}, func(s string) bool { return s == "" }), ".")
}

// sortedTables lists the tables of set, a column of one standing for its
// table, or nil for none.
func sortedTables(set analysis.ColumnSet) []string {
	var out []string
	for c := range set {
		name := strings.Join(slices.DeleteFunc([]string{c.Database, c.Schema, c.Table}, func(s string) bool { return s == "" }), ".")
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	slices.Sort(out)
	return out
}
