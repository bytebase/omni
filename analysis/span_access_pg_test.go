package analysis_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// The rows of span_access_test.go's tests that are PostgreSQL's and Redshift's
// own.

// TestAccessesFollowSearchPath holds Accesses to following the session's
// search_path from one statement to the next, as QuerySpans does.
func TestAccessesFollowSearchPath(t *testing.T) {
	for _, name := range []string{"pg", "redshift"} {
		t.Run(name, func(t *testing.T) {
			request := analysis.QuerySpanRequest{DefaultDatabase: "db"}
			tables := []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "int"}}}}
			request.Catalog.GetDatabase = func(context.Context, string) (*analysis.Database, error) {
				return &analysis.Database{Name: "db", ObjectCaseSensitive: true, Metadata: &metadata.DatabaseSchemaMetadata{
					Name: "db", SearchPath: `"$user", public`,
					Schemas: []*metadata.SchemaMetadata{{Name: "public", Tables: tables}, {Name: "app", Tables: tables}},
				}}, nil
			}
			script := accessStatements(
				"SELECT * FROM t", "SELECT * FROM created",
				"SET search_path TO app, public", "SELECT * FROM t", "SELECT * FROM created",
				"BEGIN", "SET LOCAL search_path TO public", "SELECT * FROM t", "COMMIT", "SELECT * FROM t",
				"RESET search_path", "SELECT * FROM t",
			)
			accesses, err := accessResolvers[name].resolver.Accesses(context.Background(), request, script)
			require.NoError(t, err)
			var reads [][]string
			for _, access := range accesses {
				if len(access.Tables) > 0 {
					reads = append(reads, sortedTables(access.Tables))
				}
			}
			// A name no schema has may be in any of the path's.
			require.Equal(t, [][]string{
				{"db.public.t"}, {"db.public.created"},
				{"db.app.t"}, {"db.app.created", "db.public.created"},
				{"db.public.t"}, {"db.app.t"},
				{"db.public.t"},
			}, reads)
		})
	}
}

func TestPostgresAccesses(t *testing.T) {
	postgres, redshift, both := []string{"pg"}, []string{"redshift"}, []string{"pg", "redshift"}
	access := func(name, statement string) (*analysis.StatementAccess, error) {
		e := accessResolvers[name]
		accesses, err := e.resolver.Accesses(context.Background(), accessRequest(e), accessStatements(statement))
		if err != nil {
			return nil, err
		}
		return accesses[0], nil
	}
	for _, tc := range []struct {
		engines    []string
		statement  string
		conditions bool
	}{
		{both, "SELECT id FROM t WHERE NOT (1 = 2 AND NULL IS NULL)", true},
		{both, "SELECT id FROM t LIMIT (SELECT MAX(id) FROM u)", true},
		{both, "SELECT COUNT(*) FILTER (WHERE name = 'a') FROM t", true},
		{both, "SELECT JSON_ARRAYAGG(id) FILTER (WHERE name = 'a') FROM t", true},
		{both, "SELECT JSON_OBJECTAGG(id : name) FROM t", false},
		{both, "INSERT INTO t SELECT * FROM u WHERE name = 'a'", true},
		{both, "INSERT INTO t SELECT * FROM u", false},
		{both, "SELECT g FROM generate_series(1, 10) AS g", false},
		{both, "SELECT g FROM t, generate_series(1, t.id) AS g", true},
		{both, "SELECT x FROM t, COALESCE(t.name, 'a') AS x", true},
		{postgres, "SELECT generate_series(1, id) FROM t", true},
		{postgres, "SELECT unnest(ARRAY[1, 2]), upper(name) FROM t", true},
		{postgres, "SELECT mine(1) FROM t", true},
		{postgres, "SELECT id FROM t LIMIT ALL", false},
		{postgres, "SELECT id FROM t FETCH FIRST 5 ROWS ONLY", false},
		{postgres, "EXPLAIN ANALYZE SELECT id FROM t WHERE name = 'a'", true},
		{both, "SELECT j.a FROM t, JSON_TABLE(t.name::jsonb, '$[*]' COLUMNS (a int PATH '$')) AS j", true},
		{both, "SELECT x.a FROM t, XMLTABLE('/r' PASSING t.name::xml COLUMNS a int PATH '@a') AS x", true},
		{redshift, "SELECT TOP 10 id FROM t", false},
		{redshift, "SELECT id FROM t QUALIFY row_number() OVER (ORDER BY id) = 1", true},
		{redshift, "SELECT id FROM t START WITH id = 1 CONNECT BY PRIOR id = name", true},
		{redshift, "UNLOAD ('SELECT id FROM t WHERE name = 1') TO 's3://b/k' IAM_ROLE DEFAULT", true},
		{redshift, "UNLOAD ('SELECT id FROM t') TO 's3://b/k' IAM_ROLE DEFAULT", false},
	} {
		for _, name := range tc.engines {
			t.Run(name+"/conditions/"+tc.statement, func(t *testing.T) {
				a, err := access(name, tc.statement)
				require.NoError(t, err)
				require.Equal(t, tc.conditions, a.HasConditions)
			})
		}
	}
	for _, tc := range []struct {
		engines   []string
		statement string
		err       string
	}{
		{both, "SELECT * FROM t, pg_class", analysis.ErrMixUserSystemTables.Error()},
		{both, "SELECT * FROM cut, pg_catalog.pg_class", analysis.ErrMixUserSystemTables.Error()},
		{redshift, "UNLOAD ('SELECT t.id FROM t, pg_class') TO 's3://b/k' IAM_ROLE DEFAULT", analysis.ErrMixUserSystemTables.Error()},
	} {
		for _, name := range tc.engines {
			t.Run(name+"/refuse/"+tc.statement, func(t *testing.T) {
				_, err := access(name, tc.statement)
				require.ErrorContains(t, err, tc.err)
			})
		}
	}
	for _, tc := range []struct {
		engines   []string
		statement string
		queryType analysis.QueryType
	}{
		{both, "SELECT relname FROM pg_class, pg_catalog.pg_namespace", analysis.SelectInfoSchema},
		{both, "SELECT relname FROM pg_class, generate_series(1, 2)", analysis.SelectInfoSchema},
		{both, "SELECT * FROM pg_class, created", analysis.Select},
		{redshift, "SELECT * FROM t, pg_class, created", analysis.Select},
		{redshift, "UNLOAD ('SELECT * FROM t, pg_class, created') TO 's3://b/k' IAM_ROLE DEFAULT", analysis.DML},
		{redshift, "UNLOAD ('SELECT set_config(''search_path'', ''a'', false), t.id FROM t, pg_class') TO 's3://b/k' IAM_ROLE DEFAULT", analysis.DML},
		{postgres, "SELECT * FROM pg_class, public.created", analysis.Select},
		{postgres, "SELECT * FROM pg_class, public.pgstattuple('t')", analysis.Select},
		{both, "CREATE TABLE snap AS SELECT * FROM pg_class", analysis.DDL},
		{redshift, "INSERT INTO t SELECT oid FROM pg_class", analysis.DML},
		{postgres, "EXPLAIN SELECT * FROM dblink('SELECT 1') AS r(id int)", analysis.Explain},
	} {
		for _, name := range tc.engines {
			t.Run(name+"/system tables/"+tc.statement, func(t *testing.T) {
				a, err := access(name, tc.statement)
				require.NoError(t, err)
				require.Equal(t, tc.queryType, a.Type)
			})
		}
	}
	// What a function reads by the text it is given is not named, and the
	// statement is not refused. One in FROM is named like any table function.
	for _, tc := range []struct {
		engines            []string
		statement          string
		tables, unexpanded []string
	}{
		{both, "SELECT * FROM dblink('host=x', 'SELECT id FROM t') AS r(id int)", []string{"db.public.dblink"}, []string{"db.public.dblink"}},
		{both, "SELECT * FROM crosstab('SELECT id FROM t') AS r(id int)", []string{"db.public.crosstab"}, []string{"db.public.crosstab"}},
		{both, "SELECT id, (SELECT r.id FROM app.dblink('SELECT 1') AS r(id int)) FROM t", []string{"db.app.dblink", "db.public.t"}, []string{"db.app.dblink"}},
		{both, "SELECT * FROM dblink_get_result('c') AS r(id int)", []string{"db.public.dblink_get_result"}, []string{"db.public.dblink_get_result"}},
		{both, "EXPLAIN ANALYZE SELECT * FROM t, dblink_fetch('c', 5) AS r(id int)", []string{"db.public.dblink_fetch", "db.public.t"}, []string{"db.public.dblink_fetch"}},
		{both, "SELECT dblink_send_query('c', 'SELECT id FROM t'), dblink_exec('DELETE FROM t')", nil, nil},
		{both, "SELECT query_to_xml('SELECT id FROM t', true, false, ''), id FROM u", []string{"db.public.u"}, nil},
	} {
		for _, name := range tc.engines {
			t.Run(name+"/text argument/"+tc.statement, func(t *testing.T) {
				a, err := access(name, tc.statement)
				require.NoError(t, err)
				require.ElementsMatch(t, tc.tables, sortedTables(a.Tables))
				require.ElementsMatch(t, tc.unexpanded, sortedTables(a.Unexpanded))
			})
		}
	}
	// A table is named wherever the statement holds the query that reads it.
	for _, tc := range []struct {
		engines   []string
		statement string
	}{
		{both, "SELECT CASE WHEN id = 1 THEN (SELECT name FROM u) END FROM t"},
		{both, "SELECT COUNT(*) FILTER (WHERE EXISTS (SELECT 1 FROM u)) FROM t"},
		{both, "SELECT RANK() OVER w FROM t WINDOW w AS (ORDER BY (SELECT MAX(id) FROM u))"},
		{both, "SELECT id FROM t LIMIT (SELECT MAX(id) FROM u)"},
		{both, "SELECT DISTINCT ON ((SELECT MAX(id) FROM u)) id FROM t"},
		{both, "SELECT g FROM t, generate_series(1, (SELECT MAX(id) FROM u)) AS g"},
		{both, "WITH u AS (SELECT * FROM u), v AS (SELECT * FROM u) SELECT * FROM v, t"},
		{both, "WITH t AS (SELECT * FROM u) INSERT INTO t SELECT * FROM t"},
		{both, "WITH c AS (SELECT id FROM u) DELETE FROM t USING c WHERE t.id = c.id"},
		{both, "PREPARE p AS SELECT * FROM t, u"},
		{both, "EXPLAIN SELECT * FROM t, u"},
		{both, "SELECT x.id FROM t AS x JOIN u ON x.id = u.id FOR UPDATE OF x"},
		{postgres, "SELECT id FROM t TABLESAMPLE SYSTEM ((SELECT MAX(id) FROM u))"},
		{postgres, "SELECT id FROM t GROUP BY GROUPING SETS ((id), ((SELECT MAX(id) FROM u)))"},
		{postgres, "WITH c AS (DELETE FROM t RETURNING id) SELECT * FROM c, u"},
		{postgres, "COPY (SELECT * FROM t, u) TO STDOUT"},
		{postgres, "DECLARE c CURSOR FOR SELECT * FROM t, u"},
		{redshift, "SELECT id FROM t QUALIFY RANK() OVER (ORDER BY (SELECT MAX(id) FROM u)) = 1"},
		{redshift, "SELECT id FROM t START WITH id = (SELECT MAX(id) FROM u) CONNECT BY PRIOR id = id"},
		{redshift, "UNLOAD ('SELECT * FROM t WHERE id IN (SELECT id FROM u)') TO 's3://b/k' IAM_ROLE DEFAULT"},
	} {
		for _, name := range tc.engines {
			t.Run(name+"/tables/"+tc.statement, func(t *testing.T) {
				a, err := access(name, tc.statement)
				require.NoError(t, err)
				require.Equal(t, []string{"db.public.t", "db.public.u"}, sortedTables(a.Tables))
			})
		}
	}
}
