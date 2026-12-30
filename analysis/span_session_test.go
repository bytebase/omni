package analysis_test

import (
	"context"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	bigquery "github.com/bytebase/omni/bigquery/analysis"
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
	starrocks "github.com/bytebase/omni/starrocks/analysis"
	tidb "github.com/bytebase/omni/tidb/analysis"
	trino "github.com/bytebase/omni/trino/analysis"
)

// sessionSpanEngine is one engine's catalog for TestSpanFollowsSessionDefaults:
// databases db and db2, each with table t in the default schema and in s2.
type sessionSpanEngine struct {
	resolver analysis.QuerySpanResolver
	// schema is the default schema the catalog stores t in.
	schema string
	// upper spells every identifier in upper case, as a case-folding engine
	// stores it.
	upper bool
}

// sessionSpanCase runs script and then reads t. switchType is what the script's
// last statement is typed, and reads names the table the read resolves to, in
// database the read's span reports it runs in ("" for the request's).
type sessionSpanCase struct {
	engine        string
	defaultSchema string
	script        []string
	switchType    analysis.QueryType
	reads         string
	database      string
}

// TestSpanFollowsSessionDefaults holds every engine's QuerySpans to its
// contract: a statement that switches the session's default database or
// schema switches it for the statements after it, as the engine's driver runs
// them, and one the span cannot follow is QueryTypeUnknown. Bytebase checks
// each statement against its span, so a span that resolves a later statement
// in another database than the one it runs in checks one table and reads
// another.
func TestSpanFollowsSessionDefaults(t *testing.T) {
	engines := map[string]sessionSpanEngine{
		"mysql":       {resolver: mysql.Engine},
		"mariadb":     {resolver: mariadb.Engine},
		"tidb":        {resolver: tidb.Engine},
		"oceanbase":   {resolver: oceanbase.Engine},
		"doris":       {resolver: doris.Engine},
		"starrocks":   {resolver: starrocks.Engine},
		"mssql":       {resolver: mssql.Engine, schema: "dbo"},
		"snowflake":   {resolver: snowflake.Engine, schema: "PUBLIC", upper: true},
		"databricks":  {resolver: databricks.Engine, schema: "default"},
		"trino":       {resolver: trino.Engine, schema: "public"},
		"pg":          {resolver: pg.Engine, schema: "public"},
		"redshift":    {resolver: redshift.Engine, schema: "public"},
		"cockroachdb": {resolver: cockroachdb.Engine, schema: "public"},
		"oracle":      {resolver: oracle.Engine, upper: true},
		"bigquery":    {resolver: bigquery.Engine},
	}
	selectType, unknown := analysis.Select, analysis.QueryTypeUnknown
	cases := []sessionSpanCase{}
	for _, engine := range []string{"mysql", "mariadb", "tidb", "oceanbase", "doris", "starrocks"} {
		cases = append(cases,
			sessionSpanCase{engine: engine, script: []string{"USE db2"}, switchType: selectType, reads: "db2.t", database: "db2"},
			sessionSpanCase{engine: engine, script: []string{"USE db2", "USE db"}, switchType: selectType, reads: "db.t"},
		)
	}
	cases = append(cases,
		sessionSpanCase{engine: "mariadb", script: []string{"SET STATEMENT max_statement_time = 1 FOR USE db2"}, switchType: selectType, reads: "db2.t", database: "db2"},
		sessionSpanCase{engine: "oceanbase", script: []string{"USE cat.db2"}, switchType: unknown, reads: "db.t"},
		sessionSpanCase{engine: "doris", script: []string{"USE internal.db2"}, switchType: selectType, reads: "db2.t", database: "db2"},
		sessionSpanCase{engine: "doris", script: []string{"USE cat.db2"}, switchType: unknown, reads: "db.t"},
		sessionSpanCase{engine: "doris", script: []string{"SWITCH cat"}, switchType: unknown, reads: "db.t"},
		sessionSpanCase{engine: "starrocks", script: []string{"USE default_catalog.db2"}, switchType: selectType, reads: "db2.t", database: "db2"},
		sessionSpanCase{engine: "starrocks", script: []string{"USE cat.db2"}, switchType: unknown, reads: "db.t"},
		sessionSpanCase{engine: "starrocks", script: []string{"SET CATALOG default_catalog"}, switchType: unknown, reads: "db.t"},

		sessionSpanCase{engine: "mssql", script: []string{"USE db2"}, switchType: selectType, reads: "db2.dbo.t", database: "db2"},
		sessionSpanCase{engine: "mssql", script: []string{"IF 1 = 1 USE db2"}, switchType: unknown, reads: "db.dbo.t"},
		sessionSpanCase{engine: "mssql", script: []string{"BEGIN TRY USE db2 END TRY BEGIN CATCH END CATCH"}, switchType: unknown, reads: "db.dbo.t"},

		// The driver sets the selected schema, or PUBLIC, before each
		// statement, so only the database carries.
		sessionSpanCase{engine: "snowflake", script: []string{"USE DATABASE db2"}, switchType: selectType, reads: "DB2.PUBLIC.T", database: "DB2"},
		sessionSpanCase{engine: "snowflake", script: []string{"USE db2"}, switchType: selectType, reads: "DB2.PUBLIC.T", database: "DB2"},
		sessionSpanCase{engine: "snowflake", script: []string{"USE SCHEMA db2.PUBLIC"}, switchType: selectType, reads: "DB2.PUBLIC.T", database: "DB2"},
		sessionSpanCase{engine: "snowflake", defaultSchema: "PUBLIC", script: []string{"USE SCHEMA db2.s2"}, switchType: selectType, reads: "DB2.PUBLIC.T", database: "DB2"},
		sessionSpanCase{engine: "snowflake", script: []string{"USE SCHEMA s2"}, switchType: unknown, reads: "DB.PUBLIC.T"},
		sessionSpanCase{engine: "snowflake", script: []string{"USE ROLE r"}, switchType: selectType, reads: "DB.PUBLIC.T"},
		sessionSpanCase{engine: "snowflake", script: []string{"BEGIN USE DATABASE db2; END"}, switchType: unknown, reads: "DB.PUBLIC.T"},

		// The driver runs each statement in the request's catalog and schema.
		sessionSpanCase{engine: "databricks", script: []string{"USE CATALOG db2"}, switchType: selectType, reads: "db.default.t"},
		sessionSpanCase{engine: "databricks", script: []string{"USE db2.s2"}, switchType: selectType, reads: "db.default.t"},

		sessionSpanCase{engine: "trino", script: []string{"USE db2.s2"}, switchType: selectType, reads: "db2.s2.t", database: "db2"},
		sessionSpanCase{engine: "trino", script: []string{"USE s2"}, switchType: selectType, reads: "db.s2.t"},
		sessionSpanCase{engine: "trino", defaultSchema: "public", script: []string{"USE db2.s2"}, switchType: selectType, reads: "db2.public.t", database: "db2"},

		sessionSpanCase{engine: "cockroachdb", script: []string{"USE db2"}, switchType: selectType, reads: "db2.public.t", database: "db2"},
		sessionSpanCase{engine: "cockroachdb", script: []string{"SET database = db2"}, switchType: selectType, reads: "db2.public.t", database: "db2"},
		sessionSpanCase{engine: "cockroachdb", script: []string{"USE db2", "RESET database"}, switchType: selectType, reads: "db.public.t"},
		sessionSpanCase{engine: "cockroachdb", script: []string{"BEGIN", "SET LOCAL database = db2"}, switchType: unknown, reads: "db.public.t"},
		sessionSpanCase{engine: "cockroachdb", script: []string{"SELECT set_config('application_name', 'x', false)"}, switchType: unknown, reads: "db.public.t"},

		sessionSpanCase{engine: "oracle", script: []string{"ALTER SESSION SET CURRENT_SCHEMA = db2"}, switchType: selectType, reads: "DB2.T", database: "DB2"},
		sessionSpanCase{engine: "oracle", defaultSchema: "DB", script: []string{"ALTER SESSION SET CURRENT_SCHEMA = db2"}, switchType: selectType, reads: "DB.T"},
		sessionSpanCase{engine: "oracle", script: []string{"ALTER SESSION SET CURRENT_SCHEMA = db2 NLS_DATE_FORMAT = 'YYYY'"}, switchType: analysis.DDL, reads: "DB2.T", database: "DB2"},

		// Every BigQuery statement runs as a job of its own, so a script
		// variable does not outlast its statement.
		sessionSpanCase{engine: "bigquery", script: []string{"SET @@dataset_id = 'db2'"}, switchType: selectType, reads: "db.t"},
	)
	for _, engine := range []string{"pg", "redshift", "cockroachdb"} {
		cases = append(cases,
			sessionSpanCase{engine: engine, script: []string{"SET search_path TO s2"}, switchType: selectType, reads: "db.s2.t"},
			sessionSpanCase{engine: engine, script: []string{"SET search_path TO s2", "RESET search_path"}, switchType: selectType, reads: "db.public.t"},
			// Outside BEGIN each statement commits on its own.
			sessionSpanCase{engine: engine, script: []string{"SET LOCAL search_path TO s2"}, switchType: selectType, reads: "db.public.t"},
			sessionSpanCase{engine: engine, script: []string{"BEGIN", "SET LOCAL search_path TO s2"}, switchType: selectType, reads: "db.s2.t"},
			// The driver sets the selected schema's search path before each
			// statement.
			sessionSpanCase{engine: engine, defaultSchema: "public", script: []string{"SET search_path TO s2"}, switchType: selectType, reads: "db.public.t"},
			sessionSpanCase{engine: engine, script: []string{"SELECT set_config('search_path', 's2', false)"}, switchType: unknown, reads: "db.public.t"},
			sessionSpanCase{engine: engine, script: []string{"SELECT 1 WHERE (SELECT pg_catalog.set_config('search_path', 's2', false)) IS NOT NULL"}, switchType: unknown, reads: "db.public.t"},
			sessionSpanCase{engine: engine, script: []string{`SELECT "set_config"('search_path', 's2', false)`}, switchType: unknown, reads: "db.public.t"},
			sessionSpanCase{engine: engine, script: []string{"WITH c AS (SELECT set_config('search_path', 's2', false)) SELECT * FROM c"}, switchType: unknown, reads: "db.public.t"},
			sessionSpanCase{engine: engine, script: []string{"SELECT 'set_config(search_path)'"}, switchType: selectType, reads: "db.public.t"},
			sessionSpanCase{engine: engine, script: []string{"EXPLAIN SELECT set_config('search_path', 's2', false)"}, switchType: analysis.Explain, reads: "db.public.t"},
		)
	}
	cases = append(cases,
		sessionSpanCase{engine: "pg", script: []string{"SELECT * FROM (VALUES (1)) AS set_config(id)"}, switchType: selectType, reads: "db.public.t"},
		sessionSpanCase{engine: "cockroachdb", script: []string{"SELECT * FROM (VALUES (1)) AS set_config(id)"}, switchType: selectType, reads: "db.public.t"},
		sessionSpanCase{engine: "pg", script: []string{"SELECT DISTINCT ON (1) set_config('search_path', 's2', false)"}, switchType: unknown, reads: "db.public.t"},
		sessionSpanCase{engine: "cockroachdb", script: []string{"SELECT DISTINCT ON (1) set_config('search_path', 's2', false)"}, switchType: unknown, reads: "db.public.t"},
		sessionSpanCase{engine: "pg", script: []string{"SELECT set_config('application_name', 'x', false)"}, switchType: selectType, reads: "db.public.t"},
		sessionSpanCase{engine: "pg", script: []string{"SELECT set_config(current_setting('x'), 's2', false)"}, switchType: unknown, reads: "db.public.t"},
	)
	for _, c := range cases {
		e := engines[c.engine]
		t.Run(c.engine+"/"+c.defaultSchema+"/"+strings.Join(c.script, ";"), func(t *testing.T) {
			read := "SELECT * FROM t"
			statements := make([]analysis.QuerySpanStatement, 0, len(c.script)+1)
			for _, text := range append(append([]string{}, c.script...), read) {
				statements = append(statements, analysis.QuerySpanStatement{Text: text, Start: analysis.Position{Line: 1, Column: 1}})
			}
			spans, err := e.resolver.QuerySpans(context.Background(), analysis.QuerySpanRequest{
				Instance:        "instance",
				DefaultDatabase: sessionIdent(e, "db"),
				DefaultSchema:   c.defaultSchema,
				Catalog:         sessionSpanCatalog(e),
			}, statements)
			require.NoError(t, err)
			require.Len(t, spans, len(statements))
			require.Equal(t, c.switchType, spans[len(spans)-2].Type)
			last := spans[len(spans)-1]
			require.Equal(t, analysis.Select, last.Type)
			require.Equal(t, []string{c.reads}, sortedTables(last.SourceColumns))
			require.Equal(t, c.database, last.Database)
		})
	}
}

func sessionSpanCatalog(e sessionSpanEngine) analysis.Catalog {
	database := func(name string) *metadata.DatabaseSchemaMetadata {
		var schemas []*metadata.SchemaMetadata
		for _, schema := range []string{e.schema, sessionIdent(e, "s2")} {
			schemas = append(schemas, &metadata.SchemaMetadata{
				Name:   schema,
				Tables: []*metadata.TableMetadata{{Name: sessionIdent(e, "t"), Columns: []*metadata.ColumnMetadata{{Name: sessionIdent(e, "id"), Type: "int"}}}},
			})
		}
		return &metadata.DatabaseSchemaMetadata{Name: name, Schemas: schemas}
	}
	databases := map[string]*metadata.DatabaseSchemaMetadata{}
	for _, name := range []string{sessionIdent(e, "db"), sessionIdent(e, "db2")} {
		databases[name] = database(name)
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
			return []string{sessionIdent(e, "db"), sessionIdent(e, "db2")}, nil
		},
		GetDatabase: get,
		GetInstanceDatabase: func(ctx context.Context, _, name string) (*analysis.Database, error) {
			return get(ctx, name)
		},
	}
}

func sessionIdent(e sessionSpanEngine, name string) string {
	if e.upper {
		return strings.ToUpper(name)
	}
	return name
}
