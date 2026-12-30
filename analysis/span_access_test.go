package analysis_test

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	bigquery "github.com/bytebase/omni/bigquery/analysis"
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
	tidb "github.com/bytebase/omni/tidb/analysis"
	trino "github.com/bytebase/omni/trino/analysis"
)

// accessEngine is an engine that states a statement's access.
type accessEngine struct {
	resolver interface {
		analysis.AccessResolver
		analysis.QuerySpanResolver
	}
	// schema is the one unqualified names are in.
	schema string
	// upper is set where an unquoted name is the upper-case one.
	upper bool
	// noViewSpans is set where a query of a view has no lineage.
	noViewSpans bool
	// use switches the session to the database named after it, by default USE.
	use string
	// guesses is set where QuerySpans answers for a query it cannot trace,
	// from the query's names or a view's synced columns.
	guesses bool
	// oneDatabase is set where a statement names no other database's table.
	oneDatabase bool
	// noUse is set where no statement changes the session's database alone.
	// Trino's USE names a schema too, and trino/analysis tests it.
	noUse bool
	// queryViews is set where a sync stores a view's query alone as its
	// definition, though the engine has schemas.
	queryViews bool
}

// name returns the catalog's spelling of an unquoted name.
func (e accessEngine) name(name string) string {
	if e.upper {
		return strings.ToUpper(name)
	}
	return name
}

// in names tables of database as the engine's resources do.
func (e accessEngine) in(database string, tables ...string) []string {
	var names []string
	for _, table := range tables {
		if e.schema != "" {
			table = e.schema + "." + table
		}
		names = append(names, e.name(database+"."+table))
	}
	return names
}

// accessResolvers is every engine that states a statement's access, but
// Cassandra: a CQL query reads one table, and a view there has no query, so
// cassandra/analysis has tests of its own.
var accessResolvers = map[string]accessEngine{
	"mysql":     {resolver: mysql.Engine},
	"mariadb":   {resolver: mariadb.Engine},
	"oceanbase": {resolver: oceanbase.Engine},
	"tidb":      {resolver: tidb.Engine},
	"mssql":     {resolver: mssql.Engine, schema: "dbo"},
	"oracle":    {resolver: oracle.Engine, upper: true, guesses: true, use: "ALTER SESSION SET CURRENT_SCHEMA = "},
	"pg":        {resolver: pg.Engine, schema: "public", guesses: true, noUse: true},
	"redshift":  {resolver: redshift.Engine, schema: "public", guesses: true, noUse: true},
	"snowflake": {resolver: snowflake.Engine, schema: "PUBLIC", upper: true, noViewSpans: true},
	"spanner":   {resolver: spanner.Engine, guesses: true, oneDatabase: true, noUse: true},
	"bigquery":  {resolver: bigquery.Engine, guesses: true, noUse: true},
	"trino":     {resolver: trino.Engine, schema: "public", guesses: true, noUse: true, queryViews: true},
}

// accessCatalog has table t in databases db and db2, and in db: view v over
// t, view cut whose definition does not parse, view hidden whose definition is
// the comment a sync stores for one the server does not show, view blank whose
// definition is empty, view outerv, which reads t, cut and a table gone that no
// longer exists, view mixedv over t and a system table, view sysv over a system
// table alone, and view oversysv over sysv.
func accessCatalog(e accessEngine) analysis.Catalog {
	columns := []*metadata.ColumnMetadata{{Name: e.name("id"), Type: "int"}, {Name: e.name("name"), Type: "text"}}
	view := func(name, query string) *metadata.ViewMetadata {
		if e.schema != "" && !e.queryViews {
			query = fmt.Sprintf("CREATE VIEW %s.%s AS %s", e.schema, name, query)
		}
		return &metadata.ViewMetadata{Name: e.name(name), Definition: query, Columns: columns}
	}
	tables := []*metadata.TableMetadata{{Name: e.name("t"), Columns: columns}, {Name: e.name("u"), Columns: columns}}
	db, db2 := e.name("db"), e.name("db2")
	databases := map[string]*metadata.DatabaseSchemaMetadata{
		db: {Name: db, Schemas: []*metadata.SchemaMetadata{{Name: e.schema, Tables: tables, Views: []*metadata.ViewMetadata{
			view("v", "SELECT id, name FROM t"),
			view("cut", "SELECT id, name FROM t WHERE"),
			{Name: e.name("hidden"), Definition: "/* the definition is not visible */", Columns: columns},
			view("outerv", "SELECT t.id, cut.name FROM t, cut, gone"),
			view("mixedv", "SELECT t.id FROM t, INFORMATION_SCHEMA.TABLES"),
			view("sysv", "SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES"),
			view("oversysv", "SELECT * FROM sysv"),
			{Name: e.name("blank"), Columns: columns},
		}}}},
		db2: {Name: db2, Schemas: []*metadata.SchemaMetadata{{Name: e.schema, Tables: tables}}},
	}
	get := func(_ context.Context, name string) (*analysis.Database, error) {
		database, ok := databases[name]
		if !ok {
			return nil, nil
		}
		return &analysis.Database{Name: name, Metadata: database, ObjectCaseSensitive: true}, nil
	}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{db, db2}, nil },
		GetDatabase:       get,
		GetInstanceDatabase: func(ctx context.Context, _, name string) (*analysis.Database, error) {
			return get(ctx, name)
		},
	}
}

func accessRequest(e accessEngine) analysis.QuerySpanRequest {
	return analysis.QuerySpanRequest{Instance: "instance", DefaultDatabase: e.name("db"), DefaultSchema: e.schema, Catalog: accessCatalog(e)}
}

func accessStatements(script ...string) []analysis.QuerySpanStatement {
	var statements []analysis.QuerySpanStatement
	for _, text := range script {
		statements = append(statements, analysis.QuerySpanStatement{Text: text, Start: analysis.Position{Line: 1, Column: 1}})
	}
	return statements
}

// TestAccesses holds every engine to the contract on StatementAccess: it
// names what the statement names, whether the catalog has it or not, says
// which of those names it cannot see behind, and does so where the statement
// has no span.
func TestAccesses(t *testing.T) {
	for name, e := range accessResolvers {
		in := e.in
		other := "db2.t"
		if e.schema != "" {
			other = "db2." + e.schema + ".t"
		}
		for _, tc := range []struct {
			statement                  string
			tables, behind, unexpanded []string
			conditions                 bool
			// noLineage is set for a query QuerySpans fails on or says it
			// misses a name of, unless the engine lists some columns for it.
			noLineage bool
			// view is set for a query of a view that has lineage where the
			// engine's spans read views.
			view bool
			// databases is set for a statement that names two databases.
			databases bool
		}{
			{statement: "SELECT * FROM t", tables: in("db", "t")},
			{statement: "SELECT t.id FROM t, " + other + " x", tables: append(in("db", "t"), in("db2", "t")...), databases: true},
			{statement: "WITH c AS (SELECT id FROM t) SELECT * FROM c", tables: in("db", "t")},
			{statement: "INSERT INTO t (id) SELECT id FROM u", tables: in("db", "t", "u")},
			// A view is named, and what it reads is not.
			{statement: "SELECT * FROM v", tables: in("db", "v"), behind: in("db", "t"), view: true},
			{statement: "SELECT v.id FROM v, t", tables: in("db", "t", "v"), view: true},
			{statement: "INSERT INTO u (id) SELECT id FROM v", tables: in("db", "u", "v"), behind: in("db", "t")},
			// A name the catalog does not have.
			{statement: "SELECT * FROM created", tables: in("db", "created"), unexpanded: in("db", "created"), noLineage: true},
			{statement: "SELECT t.id FROM t, created, also", tables: in("db", "also", "created", "t"), unexpanded: in("db", "also", "created"), noLineage: true},
			{statement: "INSERT INTO created SELECT id FROM t", tables: in("db", "created", "t"), unexpanded: in("db", "created")},
			// A view whose definition says nothing, and one over it.
			{statement: "SELECT * FROM cut", tables: in("db", "cut"), unexpanded: in("db", "cut"), noLineage: true},
			{statement: "SELECT * FROM hidden", tables: in("db", "hidden"), unexpanded: in("db", "hidden"), noLineage: true},
			{statement: "SELECT * FROM blank", tables: in("db", "blank"), unexpanded: in("db", "blank"), noLineage: true},
			{statement: "SELECT id FROM (SELECT * FROM blank) AS x", tables: in("db", "blank"), unexpanded: in("db", "blank"), noLineage: true},
			{statement: "SELECT * FROM outerv", tables: in("db", "outerv"), behind: in("db", "cut", "gone", "t"), unexpanded: in("db", "cut", "gone"), noLineage: true},
			// The columns of no table.
			{statement: "SELECT nosuch.* FROM t", tables: in("db", "t"), noLineage: true},
			{statement: "SELECT id FROM cut WHERE name = 'a'", tables: in("db", "cut"), unexpanded: in("db", "cut"), conditions: true, noLineage: true},
		} {
			if tc.databases && e.oneDatabase {
				continue
			}
			t.Run(name+"/"+tc.statement, func(t *testing.T) {
				accesses, err := e.resolver.Accesses(context.Background(), accessRequest(e), accessStatements(tc.statement))
				require.NoError(t, err)
				require.Len(t, accesses, 1)
				access := accesses[0]
				require.Equal(t, tc.tables, sortedTables(access.Tables))
				require.Equal(t, tc.behind, sortedTables(access.TablesBehindViews))
				require.Equal(t, tc.unexpanded, sortedTables(access.Unexpanded))
				require.Equal(t, tc.conditions, access.HasConditions)

				if e.guesses && tc.noLineage {
					return
				}
				spans, err := e.resolver.QuerySpans(context.Background(), accessRequest(e), accessStatements(tc.statement))
				require.Equal(t, tc.noLineage || tc.view && e.noViewSpans, err != nil || spans[0].LookupFailure() != nil, "%v", err)
			})
		}
	}
}

// TestAccessesHasConditions holds HasConditions to the clauses that decide
// which rows a query returns, constants aside.
func TestAccessesHasConditions(t *testing.T) {
	all := []string{"spanner", "bigquery", "pg", "redshift", "mysql", "mariadb", "oceanbase", "tidb", "snowflake", "mssql", "oracle"}
	googleSQL, exceptGoogleSQL, exceptMSSQL := all[:2], all[2:], all[:9]
	for _, tc := range []struct {
		engines   []string
		statement string
		want      bool
	}{
		{all, "SELECT id FROM t WHERE name = 'a'", true},
		{all, "SELECT id FROM t WHERE 1 = 1", false},
		{all, "SELECT id FROM t WHERE EXISTS (SELECT 1 FROM u)", true},
		{all, "SELECT COUNT(*) FROM t GROUP BY name HAVING MAX(id) > 1", true},
		{all, "SELECT name, COUNT(*) FROM t GROUP BY name ORDER BY name", false},
		{all, "SELECT t.id FROM t JOIN u ON t.id = u.id", true},
		{all, "SELECT t.id FROM t CROSS JOIN u", false},
		{all, "SELECT id FROM t UNION ALL SELECT id FROM u", false},
		{exceptGoogleSQL, "SELECT id FROM t UNION SELECT id FROM u", false},
		{exceptGoogleSQL, "SELECT id FROM t INTERSECT SELECT id FROM u", true},
		{exceptGoogleSQL, "SELECT id FROM t EXCEPT SELECT id FROM u", true},
		{googleSQL, "SELECT id FROM t INTERSECT DISTINCT SELECT id FROM u", true},
		{googleSQL, "SELECT id FROM t EXCEPT DISTINCT SELECT id FROM u", true},
		{all, "SELECT (SELECT MAX(u.id) FROM u WHERE u.name = t.name) FROM t", true},
		{all, "SELECT q.id FROM (SELECT id FROM t WHERE name = 'a') q", true},
		{all, "SELECT id FROM t ORDER BY (SELECT MAX(u.id) FROM u WHERE u.name = 'a')", true},
		// The condition is the view's, written by its owner.
		{all, "SELECT * FROM v", false},
		{exceptMSSQL, "SELECT id FROM t LIMIT 10 OFFSET 5", false},
		{exceptMSSQL, "SELECT t.id FROM t JOIN u USING (id)", true},
		{exceptMSSQL, "SELECT * FROM t NATURAL JOIN u", true},
		{exceptMSSQL, "SELECT * FROM t NATURAL LEFT JOIN u", true},
		{[]string{"mysql", "tidb"}, "EXPLAIN ANALYZE SELECT id FROM t WHERE name = 'a'", true},
		{[]string{"mysql", "mariadb", "oceanbase"}, "SELECT j.a FROM t, JSON_TABLE(t.name, '$[*]' COLUMNS (a INT PATH '$')) AS j", true},
		{[]string{"mssql", "snowflake"}, "SELECT TOP 10 id FROM t", false},
		{[]string{"mssql"}, "SELECT TOP (@n) id FROM t", true},
		{[]string{"mssql"}, "SELECT id FROM t ORDER BY id OFFSET 0 ROWS FETCH NEXT 10 ROWS ONLY", false},
		{[]string{"mssql"}, "SELECT s.value FROM t CROSS APPLY STRING_SPLIT(t.name, ',') AS s", true},
		{[]string{"mssql"}, "SELECT s.value FROM STRING_SPLIT('a,b', ',') AS s", false},
		{[]string{"mssql", "snowflake"}, "SELECT p.k FROM t UNPIVOT (val FOR k IN (id, name)) AS p", true},
		{[]string{"oracle"}, "SELECT id FROM t WHERE ROWNUM <= 10", false},
		{[]string{"oracle"}, "SELECT id FROM t ORDER BY id OFFSET 5 ROWS FETCH NEXT 10 ROWS ONLY", false},
		{[]string{"oracle"}, "SELECT LEVEL FROM dual CONNECT BY LEVEL <= 10", false},
		{[]string{"oracle"}, "SELECT id FROM t CONNECT BY PRIOR id = name", true},
		{[]string{"oracle"}, "SELECT t.id FROM t JOIN u USING (id)", true},
		{[]string{"oracle"}, "SELECT j.a FROM t, JSON_TABLE(t.name, '$[*]' COLUMNS (a NUMBER PATH '$')) j", true},
		{[]string{"snowflake"}, "SELECT * FROM t UNPIVOT INCLUDE NULLS (val FOR k IN (id, name)) AS p", false},
		{[]string{"snowflake"}, "SELECT * FROM t PIVOT (MAX(id) FOR name IN ('a', 'b')) AS p", false},
		{[]string{"snowflake"}, "SELECT * FROM t PIVOT (MAX(id) FOR name IN (ANY)) AS p", true},
		{[]string{"snowflake"}, "SELECT id FROM t ORDER BY id OFFSET 5 FETCH NEXT 10 ROWS ONLY", false},
		{[]string{"snowflake"}, "SELECT id FROM t LIMIT 10 OFFSET (SELECT MAX(id) FROM u)", true},
		{[]string{"snowflake"}, "SELECT id FROM t QUALIFY ROW_NUMBER() OVER (ORDER BY name) = 1", true},
		{[]string{"snowflake"}, "SELECT id FROM t CONNECT BY PRIOR id = name", true},
		{[]string{"snowflake"}, "SELECT id FROM t MINUS SELECT id FROM u", true},
		{[]string{"snowflake"}, "SELECT t.id FROM t ASOF JOIN u MATCH_CONDITION (t.id >= u.id)", true},
		{[]string{"snowflake"}, "SELECT f.value FROM t, LATERAL FLATTEN(INPUT => t.name) AS f", true},
		{[]string{"snowflake"}, "SELECT * FROM TABLE(GENERATOR(ROWCOUNT => 3))", false},
		{[]string{"snowflake"}, "SELECT * FROM t MATCH_RECOGNIZE (ORDER BY id MEASURES FIRST(name) AS n PATTERN (a+) DEFINE a AS id > 1)", true},
		{googleSQL, "SELECT id FROM t LIMIT @n", true},
		{googleSQL, "SELECT id FROM t |> WHERE name = 'a'", true},
		{googleSQL, "SELECT id FROM t |> LIMIT 10", false},
		{googleSQL, "SELECT x.id FROM GRAPH_TABLE(g MATCH (n) COLUMNS(n.id)) AS x", false},
		{googleSQL, "SELECT x.id FROM GRAPH_TABLE(g MATCH (n)-[e]->(m) COLUMNS(n.id)) AS x", true},
		{[]string{"bigquery"}, "SELECT id FROM t WHERE TRUE QUALIFY RANK() OVER (ORDER BY id) = 1", true},
	} {
		for _, name := range tc.engines {
			t.Run(name+"/"+tc.statement, func(t *testing.T) {
				e := accessResolvers[name]
				accesses, err := e.resolver.Accesses(context.Background(), accessRequest(e), accessStatements(tc.statement))
				require.NoError(t, err)
				require.Equal(t, tc.want, accesses[0].HasConditions)
			})
		}
	}
}

// TestAccessesReadsKnown holds ReadsKnown to a query that returns nothing but
// what the tables it names, and those behind its views, hold, on the engines
// that tell. The others leave it unset for every statement.
func TestAccessesReadsKnown(t *testing.T) {
	telling := []string{"mssql", "snowflake", "redshift"}
	snowflake, redshift := telling[1:2], telling[2:]
	withView := func(e accessEngine) analysis.Catalog {
		catalog := accessCatalog(e)
		database, err := catalog.GetDatabase(context.Background(), e.name("db"))
		require.NoError(t, err)
		schema := database.Metadata.GetSchemas()[0]
		for name, query := range map[string]string{
			"plainv":     "SELECT UPPER(name) AS name FROM t WHERE id = 1",
			"callsv":     "SELECT s.f(id) AS id FROM t",
			"over_calls": "SELECT * FROM callsv",
			"over_v":     "SELECT * FROM v",
			"nestedv":    "SELECT id FROM t WHERE id IN (SELECT s.f(id) FROM u)",
		} {
			schema.Views = append(schema.Views, &metadata.ViewMetadata{Name: e.name(name), Definition: fmt.Sprintf("CREATE VIEW %s.%s AS %s", e.schema, name, query)})
		}
		schema.Functions = []*metadata.FunctionMetadata{{Name: e.name("initcap")}}
		schema.Tables = append(schema.Tables,
			&metadata.TableMetadata{Name: e.name("doubled"), Columns: []*metadata.ColumnMetadata{{Name: e.name("id"), Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_VIRTUAL, Expression: "ID * 2"}}}},
			&metadata.TableMetadata{Name: e.name("computed"), Columns: []*metadata.ColumnMetadata{{Name: e.name("id"), Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_VIRTUAL, Expression: "S.F(ID)"}}}})
		return catalog
	}
	for _, tc := range []struct {
		engines   []string
		statement string
		want      bool
	}{
		{telling, "SELECT id, UPPER(name), COUNT(*) OVER (PARTITION BY name) FROM t WHERE id = 1", true},
		{telling, "WITH c AS (SELECT id FROM t) SELECT * FROM c UNION ALL SELECT MAX(id) FROM u", true},
		{telling, "SELECT * FROM v", true},
		{telling, "SELECT * FROM plainv", true},
		{telling, "SELECT * FROM over_v WHERE id = 1", true},
		{telling, "SELECT nosuchcolumn FROM t", true},
		// Another function, in the statement and behind its views.
		{telling, "SELECT s.f(id) FROM t", false},
		{telling, "SELECT id FROM t WHERE id = s.f(1)", false},
		{telling, "SELECT (SELECT MAX(s.f(id)) FROM u) FROM t", false},
		{telling, "SELECT id FROM t ORDER BY s.f(id)", false},
		{telling, "SELECT * FROM callsv", false},
		{telling, "SELECT * FROM over_calls", false},
		{telling, "SELECT * FROM nestedv", false},
		{telling, "SELECT t.id FROM t, callsv", false},
		// A name whose own reads are unknown.
		{telling, "SELECT * FROM created", false},
		{telling, "SELECT * FROM cut", false},
		{telling, "SELECT * FROM hidden", false},
		{telling, "SELECT * FROM outerv", false},
		// The system's tables.
		{telling, "SELECT * FROM INFORMATION_SCHEMA.TABLES", false},
		{telling, "SELECT * FROM mixedv", false},
		{telling, "SELECT * FROM oversysv", false},
		// No query.
		{telling, "INSERT INTO u (id) SELECT id FROM t", false},
		{telling, "DELETE FROM t", false},
		{telling, "CREATE VIEW w AS SELECT id FROM t", false},

		{snowflake, "SELECT DATEADD(day, 1, id), id::text, name:a.b FROM t", true},
		{snowflake, "SELECT * FROM t PIVOT (MAX(id) FOR name IN ('a', 'b')) AS p", true},
		{snowflake, "SELECT f.value FROM t, LATERAL FLATTEN(INPUT => t.name) AS f", true},
		{snowflake, "SELECT $1 FROM t", true},
		{snowflake, "SELECT * FROM doubled", true},
		{snowflake, "SELECT * FROM computed", false},
		{snowflake, "SELECT id, $x FROM t", false},
		{snowflake, "SELECT id, :x FROM t", false},
		{snowflake, "SELECT id, GETVARIABLE('X') FROM t", false},
		{snowflake, "SELECT GET_DDL('TABLE', 'U') FROM t", false},
		{snowflake, "SELECT id, f(id) FROM t", false},
		{snowflake, `SELECT "upper"(name) FROM t`, false},
		{snowflake, "SELECT rank!PREDICT(id) FROM t", false},
		{snowflake, "SELECT t.id FROM t, TABLE(f(t.id))", false},
		{snowflake, "SELECT * FROM TABLE(INFORMATION_SCHEMA.QUERY_HISTORY())", false},
		{snowflake, "SELECT id FROM t ->> SELECT * FROM $1", false},
		{snowflake, "SELECT t.id FROM t, $1 AS r", false},
		{snowflake, "SHOW TABLES", false},
		{snowflake, "EXPLAIN SELECT id FROM t", false},

		{redshift, "SELECT DATEADD(day, 1, id), NVL(name, 'a'), LEN(name), GETDATE(), SYSDATE FROM t", true},
		{redshift, "SELECT LISTAGG(name, ',') WITHIN GROUP (ORDER BY id) FROM t", true},
		{redshift, "SELECT EXTRACT(year FROM id), TRIM(name), SUBSTRING(name FROM 1 FOR 2), POSITION('a' IN name), id AT TIME ZONE 'UTC' FROM t WHERE name LIKE 'a!%' ESCAPE '!'", true},
		{redshift, "SELECT pg_catalog.upper(name) FROM t", true},
		// The database defines an INITCAP, which its arguments may choose.
		{redshift, "SELECT INITCAP(name) FROM t", false},
		{redshift, "SELECT id, f(id) FROM t", false},
		{redshift, "SELECT id, current_setting('app.x') FROM t", false},
		{redshift, "SELECT id, $1 FROM t", false},
		{redshift, "SELECT id INTO w FROM t", false},
		{redshift, "WITH d AS (DELETE FROM t RETURNING id) SELECT * FROM d", false},
		{redshift, "SELECT t.id FROM t, pg_get_late_binding_view_cols() AS c", false},
		{redshift, "SELECT * FROM pg_tables", false},
		{redshift, "SET search_path TO s", false},
		{redshift, "FETCH ALL FROM c", false},
		{redshift, "EXPLAIN SELECT id FROM t", false},
	} {
		for _, name := range tc.engines {
			t.Run(name+"/"+tc.statement, func(t *testing.T) {
				e := accessResolvers[name]
				request := accessRequest(e)
				request.Catalog = withView(e)
				accesses, err := e.resolver.Accesses(context.Background(), request, accessStatements(tc.statement))
				require.NoError(t, err)
				require.Equal(t, tc.want, accesses[0].ReadsKnown)
			})
		}
	}
	for name, e := range accessResolvers {
		if slices.Contains(telling, name) {
			continue
		}
		accesses, err := e.resolver.Accesses(context.Background(), accessRequest(e), accessStatements("SELECT id FROM t"))
		require.NoError(t, err)
		require.False(t, accesses[0].ReadsKnown, name)
	}
}

// TestAccessesFollowSessionDefaults holds Accesses to following the session's
// database from one statement to the next, as QuerySpans does.
// TestAccessesFollowSearchPath holds pg and redshift, whose session stays in its
// database.
func TestAccessesFollowSessionDefaults(t *testing.T) {
	for name, e := range accessResolvers {
		if e.noUse {
			continue
		}
		use := cmp.Or(e.use, "USE ")
		t.Run(name, func(t *testing.T) {
			accesses, err := e.resolver.Accesses(context.Background(), accessRequest(e), accessStatements("SELECT * FROM t", use+"db2", "SELECT * FROM t", use+"db", "SELECT * FROM t"))
			require.NoError(t, err)
			var databases, reads []string
			for _, access := range accesses {
				databases = append(databases, access.Database)
				for table := range access.Tables {
					reads = append(reads, table.Database)
				}
			}
			db, db2 := e.name("db"), e.name("db2")
			require.Equal(t, []string{"", "", db2, db2, ""}, databases)
			require.Equal(t, []string{db, db2, db}, reads)
		})
	}
}

// TestAccessesRefuse holds Accesses to refusing the queries that authorizing
// their tables and masking their result does not cover, whether or not they
// have lineage.
func TestAccessesRefuse(t *testing.T) {
	for _, tc := range []struct {
		engines   []string
		statement string
		want      string
	}{
		{[]string{"mysql", "mariadb", "oceanbase", "tidb"}, "SELECT * FROM t, information_schema.tables", analysis.ErrMixUserSystemTables.Error()},
		{[]string{"mssql"}, "SELECT * FROM t, sys.objects", analysis.ErrMixUserSystemTables.Error()},
		{[]string{"oracle"}, "SELECT * FROM t, sys.dba_users", analysis.ErrMixUserSystemTables.Error()},
		{[]string{"spanner", "bigquery"}, "SELECT * FROM t, INFORMATION_SCHEMA.TABLES", analysis.ErrMixUserSystemTables.Error()},
		{[]string{"spanner"}, "SELECT * FROM t, SPANNER_SYS.QUERY_STATS_TOP_MINUTE", analysis.ErrMixUserSystemTables.Error()},
		{[]string{"mysql", "mariadb", "oceanbase"}, "SELECT name INTO @x FROM t", "SELECT ... INTO"},
		{[]string{"mysql", "mariadb", "oceanbase"}, "SELECT name FROM cut INTO @x", "SELECT ... INTO"},
		{[]string{"mysql", "mariadb", "oceanbase", "tidb"}, "SELECT name FROM cut INTO OUTFILE '/tmp/x'", "SELECT ... INTO"},
		{[]string{"mysql", "mariadb", "oceanbase", "tidb"}, "SELECT id FROM t UNION SELECT name FROM cut INTO OUTFILE '/tmp/x'", "SELECT ... INTO"},
		{[]string{"mysql", "mariadb", "oceanbase", "tidb"}, "SELECT table_name FROM information_schema.tables INTO OUTFILE '/tmp/x'", "SELECT ... INTO"},
		{[]string{"mysql", "tidb"}, "EXPLAIN ANALYZE SELECT name FROM t INTO OUTFILE '/tmp/x'", "SELECT ... INTO"},
		{[]string{"mysql"}, "EXPLAIN ANALYZE SELECT name INTO @x FROM t", "SELECT ... INTO"},
		{[]string{"mariadb"}, "ANALYZE SELECT name FROM t INTO OUTFILE '/tmp/x'", "SELECT ... INTO"},
		{[]string{"mariadb"}, "ANALYZE SELECT name INTO @x FROM t", "SELECT ... INTO"},
		{[]string{"mssql"}, "SELECT * FROM srv.db.dbo.t", `linked server "srv"`},
		{[]string{"mssql"}, "SELECT * FROM OPENQUERY(srv, 'SELECT id FROM t')", `linked server "srv"`},
		{[]string{"bigquery"}, "SELECT * FROM EXTERNAL_QUERY('connection', 'SELECT id FROM t')", "EXTERNAL_QUERY"},
		{[]string{"bigquery"}, "SELECT * FROM project.elsewhere.t", "project"},
		{[]string{"snowflake"}, "SELECT id FROM TABLE(RESULT_SCAN(LAST_QUERY_ID()))", "RESULT_SCAN"},
		{[]string{"snowflake"}, "SELECT * FROM IDENTIFIER($x)", "IDENTIFIER($x)"},
	} {
		for _, name := range tc.engines {
			t.Run(name+"/"+tc.statement, func(t *testing.T) {
				e := accessResolvers[name]
				_, err := e.resolver.Accesses(context.Background(), accessRequest(e), accessStatements(tc.statement))
				require.ErrorContains(t, err, tc.want)
			})
		}
	}
}

// TestAccessesAllowSystemTables holds Accesses to allowing a statement that
// reads system tables without naming a user table beside them.
func TestAccessesAllowSystemTables(t *testing.T) {
	all := []string{"pg", "redshift", "mysql", "mariadb", "oceanbase", "tidb", "mssql", "spanner", "bigquery", "snowflake"}
	for _, tc := range []struct {
		engines   []string
		statement string
		want      analysis.QueryType
	}{
		{all[:9], "SELECT * FROM INFORMATION_SCHEMA.TABLES", analysis.SelectInfoSchema},
		{[]string{"snowflake"}, "SELECT * FROM INFORMATION_SCHEMA.TABLES", analysis.Select},
		{all, "SELECT * FROM mixedv", analysis.Select},
		{[]string{"mysql", "mariadb", "oceanbase"}, "SELECT COUNT(*) INTO @n FROM INFORMATION_SCHEMA.TABLES", analysis.SelectInfoSchema},
		{[]string{"mssql"}, "DECLARE @n INT = (SELECT COUNT(*) FROM sys.objects)", analysis.SelectInfoSchema},
		{[]string{"oracle"}, "SELECT * FROM sys.dba_users", analysis.SelectInfoSchema},
	} {
		for _, name := range tc.engines {
			t.Run(name+"/"+tc.statement, func(t *testing.T) {
				e := accessResolvers[name]
				accesses, err := e.resolver.Accesses(context.Background(), accessRequest(e), accessStatements(tc.statement))
				require.NoError(t, err)
				require.Equal(t, tc.want, accesses[0].Type)
			})
		}
	}
}

// TestSpansOfViewOverSystemTables holds MySQL, MariaDB and OceanBase to telling
// a view that reads system tables alone, which has no lineage to trace, from one
// whose definition the catalog lacks.
func TestSpansOfViewOverSystemTables(t *testing.T) {
	for _, name := range []string{"mysql", "mariadb", "oceanbase"} {
		for _, view := range []string{"sysv", "oversysv"} {
			t.Run(name+"/"+view, func(t *testing.T) {
				e := accessResolvers[name]
				spans, err := e.resolver.QuerySpans(context.Background(), accessRequest(e), accessStatements("SELECT * FROM "+view))
				require.NoError(t, err)
				require.NoError(t, spans[0].LookupFailure())
			})
		}
	}
}

// TestAccessesNameTablesInAnyClause holds the MySQL family to naming a table
// that only a subquery reads, wherever the statement holds the subquery and
// whether or not its span models the clause.
func TestAccessesNameTablesInAnyClause(t *testing.T) {
	all := []string{"mysql", "mariadb", "oceanbase", "tidb"}
	for _, tc := range []struct {
		engines   []string
		statement string
	}{
		{all, "SELECT POSITION('a' IN (SELECT name FROM u)) FROM t"},
		{all, "SELECT id FROM t WHERE POSITION((SELECT name FROM u) IN name) > 0"},
		{all, "SELECT CASE WHEN id = 1 THEN (SELECT name FROM u) END FROM t"},
		{all, "SELECT RANK() OVER w FROM t WINDOW w AS (ORDER BY (SELECT MAX(id) FROM u))"},
		{all, "SELECT RANK() OVER (w ORDER BY id) FROM t WINDOW w AS (PARTITION BY (SELECT MAX(id) FROM u))"},
		{[]string{"mariadb"}, "SELECT id FROM t FOR SYSTEM_TIME AS OF (SELECT NOW() FROM u)"},
		{[]string{"mariadb"}, "SELECT id FROM t FOR SYSTEM_TIME BETWEEN (SELECT MIN(name) FROM u) AND NOW()"},
		// The tables a locking clause names are the query's own.
		{[]string{"mysql", "tidb"}, "SELECT x.id FROM t AS x JOIN u ON x.id = u.id FOR UPDATE OF x"},
		// A sequence is no table.
		{[]string{"mariadb"}, "SELECT NEXT VALUE FOR s, PREVIOUS VALUE FOR s FROM t, u"},
	} {
		for _, name := range tc.engines {
			t.Run(name+"/"+tc.statement, func(t *testing.T) {
				e := accessResolvers[name]
				accesses, err := e.resolver.Accesses(context.Background(), accessRequest(e), accessStatements(tc.statement))
				require.NoError(t, err)
				require.Equal(t, e.in("db", "t", "u"), sortedTables(accesses[0].Tables))
			})
		}
	}
}
