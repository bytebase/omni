package analysis

import (
	"context"
	"errors"
	"fmt"
	goast "go/ast"
	goparser "go/parser"
	"go/token"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/compat"
	"github.com/bytebase/omni/enginetest/cputime"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/trino/parser"
)

// checkedSpan is getQuerySpan, holding resolveAccess to the span it returns.
//
// A Trino span states its tables in its own way: SourceColumns holds the
// columns of the tables a query reads, those behind a view among them, and no
// table that a statement writes, defines or describes.
func (q *resolver) checkedSpan(t testing.TB, statement string) (*analysis.ResolvedSpan, error) {
	t.Helper()
	resolved, err := q.getQuerySpan(statement)
	if err != nil {
		return nil, err
	}
	opts := q.opts
	opts.DefaultDatabase, opts.DefaultSchema = q.defaultDatabase, q.defaultSchema
	access, _, accessErr := resolveAccess(statement, opts)
	checked := *resolved
	checked.SourceColumns, checked.TablesBehindViews = analysis.ColumnSet{}, analysis.ColumnSet{}
	for column := range resolved.SourceColumns {
		column.Column = ""
		if accessErr == nil && access.TablesBehindViews[column] {
			checked.TablesBehindViews[column] = true
		} else {
			checked.SourceColumns[column] = true
		}
	}
	if accessErr == nil && resolved.Type != analysis.Select && resolved.Type != analysis.Explain {
		for table := range access.Tables {
			checked.SourceColumns[table] = true
		}
	}
	span.CheckAccess(t, statement, &checked, access, accessErr)
	return resolved, nil
}

// TestAccessOfCompatCorpus holds the access of every statement Trino and the
// parser both accept to its span. A span may list less than MATCH_RECOGNIZE or
// a table function reads, so there the access has what the span lists.
func TestAccessOfCompatCorpus(t *testing.T) {
	file, err := compat.ReadFile("../parser/testdata/compat.tsv")
	require.NoError(t, err)
	checked, unmodeled := 0, 0
	for _, row := range file.Rows {
		if row.Expected != compat.Accept {
			continue
		}
		parsed, err := parser.Parse(row.Statement)
		if err != nil || len(parsed.Stmts) != 1 {
			continue
		}
		modeled := true
		parser.Inspect(parsed.Stmts[0], func(node any) bool {
			switch node.(type) {
			case *parser.PatternRecognition, *parser.TableFunctionCall:
				modeled = false
			}
			return modeled
		})
		q := newResolver("db", "s", resolveOptions{})
		if modeled {
			checked++
			_, err := q.checkedSpan(t, row.Statement)
			require.NoError(t, err, row.Statement)
			continue
		}
		unmodeled++
		resolved, err := q.getQuerySpan(row.Statement)
		require.NoError(t, err, row.Statement)
		access, _, err := resolveAccess(row.Statement, resolveOptions{DefaultDatabase: "db", DefaultSchema: "s"})
		require.NoError(t, err, row.Statement)
		require.Equal(t, resolved.Type, access.Type, row.Statement)
		require.Subset(t, access.Tables, resolved.SourceColumns, row.Statement)
	}
	require.NotZero(t, checked)
	require.NotZero(t, unmodeled)
}

// accessOptions has tables t and u in schema s of catalogs db and db2, tables
// far and Mixed in schema s2 of db, and in schema s of db: view v over t, view vv over v,
// u and s2.far, view info over t and a system table, view fn over a table
// function of a connector, view cte whose WITH query hides a name, and view
// mine, whose own schema an unqualified name is in.
func accessOptions() resolveOptions {
	columns := []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}, {Name: "name", Type: "varchar"}}
	view := func(name, definition string) *metadata.ViewMetadata {
		return &metadata.ViewMetadata{Name: name, Definition: definition, Columns: columns}
	}
	tables := []*metadata.TableMetadata{{Name: "t", Columns: columns}, {Name: "u", Columns: columns}}
	getter, lister := buildMockDatabaseMetadataGetter([]*metadata.DatabaseSchemaMetadata{
		{Name: "db", Schemas: []*metadata.SchemaMetadata{
			{Name: "s", Tables: tables, Views: []*metadata.ViewMetadata{
				view("v", "SELECT id, name FROM t"),
				view("vv", "SELECT v.id, x.name FROM v, u, s2.far AS x"),
				view("info", "SELECT t.id, x.table_name AS name FROM t, information_schema.tables x"),
				view("fn", "SELECT id, name FROM TABLE(db2.system.query(query => 'SELECT id, name FROM secret'))"),
				view("cte", "WITH u AS (SELECT * FROM t) SELECT * FROM u"),
			}},
			{Name: "s2", Tables: []*metadata.TableMetadata{{Name: "far", Columns: columns}, {Name: "Mixed", Columns: columns}}, Views: []*metadata.ViewMetadata{
				view("mine", "SELECT id, name FROM far"),
			}},
		}},
		{Name: "db2", Schemas: []*metadata.SchemaMetadata{{Name: "s", Tables: tables}}},
	})
	return resolveOptions{DefaultDatabase: "db", DefaultSchema: "s", GetDatabaseMetadata: getter, ListDatabases: lister}
}

func accessOf(t *testing.T, statement string) *analysis.StatementAccess {
	t.Helper()
	access, _, err := resolveAccess(statement, accessOptions())
	require.NoError(t, err)
	return access
}

func tableNames(tables analysis.ColumnSet) []string {
	var names []string
	for table := range tables {
		names = append(names, table.String())
	}
	slices.Sort(names)
	return names
}

// TestAccessNamesTablesInAnyClause holds access to naming a table wherever a
// query holds it, whether or not its span models the clause. Trino 482 runs
// each statement.
func TestAccessNamesTablesInAnyClause(t *testing.T) {
	for _, statement := range []string{
		"SELECT id FROM t WHERE id IN (SELECT id FROM u)",
		"SELECT id FROM t WHERE id >= ALL (SELECT id FROM u)",
		"SELECT id FROM t WHERE EXISTS (TABLE u)",
		"SELECT id FROM t WHERE name LIKE (SELECT max(u.name) FROM u)",
		"SELECT id FROM t WHERE id BETWEEN (SELECT min(id) FROM u) AND 5",
		"SELECT (SELECT max(u.id) FROM u) FROM t",
		"SELECT DISTINCT (SELECT max(u.id) FROM u) FROM t",
		"SELECT CASE WHEN EXISTS (SELECT 1 FROM u) THEN 1 END FROM t",
		"SELECT ARRAY[(SELECT max(u.id) FROM u)] FROM t",
		"SELECT ROW((SELECT max(u.id) FROM u), 1) FROM t",
		"SELECT tags[(SELECT 1 FROM u WHERE id = 1)] FROM t",
		"SELECT IF(id = 1, (SELECT max(u.name) FROM u)) FROM t",
		"SELECT try((SELECT max(u.id) FROM u)) FROM t",
		"SELECT CAST((SELECT max(u.id) FROM u) AS varchar) FROM t",
		"SELECT trim((SELECT max(u.name) FROM u) FROM name) FROM t",
		"SELECT substring(name FROM (SELECT 1 FROM u WHERE id = 1)) FROM t",
		"SELECT json_value((SELECT max(u.name) FROM u), 'lax $') FROM t",
		"SELECT json_object('k': (SELECT max(u.name) FROM u)) FROM t",
		"SELECT count(*) FILTER (WHERE t.id > (SELECT max(u.id) FROM u)) FROM t",
		"SELECT listagg(name, ',') WITHIN GROUP (ORDER BY (SELECT max(u.id) FROM u)) FROM t",
		"SELECT rank() OVER (PARTITION BY (SELECT max(u.id) FROM u) ORDER BY id) FROM t",
		"SELECT rank() OVER w FROM t WINDOW w AS (ORDER BY (SELECT max(u.id) FROM u))",
		"SELECT sum(id) OVER (ORDER BY id ROWS BETWEEN (SELECT max(u.id) FROM u) PRECEDING AND CURRENT ROW) FROM t",
		"SELECT name FROM t GROUP BY name HAVING count(*) > (SELECT count(*) FROM u)",
		"SELECT id FROM t GROUP BY GROUPING SETS ((id), ()) HAVING max(id) > (SELECT min(id) FROM u)",
		"SELECT id FROM t ORDER BY (SELECT max(u.id) FROM u)",
		"SELECT * FROM t JOIN u USING (id)",
		"SELECT * FROM (t CROSS JOIN u)",
		"SELECT * FROM t TABLESAMPLE BERNOULLI (100) JOIN u ON t.id = u.id",
		"SELECT * FROM t, LATERAL (SELECT u.id FROM u WHERE u.id = t.id) AS x",
		"SELECT * FROM t CROSS JOIN UNNEST(ARRAY[(SELECT max(u.id) FROM u)]) AS x (n)",
		"SELECT j.a FROM t, JSON_TABLE((SELECT max(u.name) FROM u), 'lax $' COLUMNS (a varchar PATH 'lax $')) AS j",
		"SELECT * FROM t MATCH_RECOGNIZE (ORDER BY id MEASURES (SELECT max(u.id) FROM u) AS m PATTERN (a) DEFINE a AS id > 0)",
		"SELECT * FROM t MATCH_RECOGNIZE (ORDER BY id MEASURES a.id AS m PATTERN (a) DEFINE a AS id > (SELECT min(u.id) FROM u))",
		"SELECT * FROM TABLE(exclude_columns(input => TABLE(SELECT t.* FROM t JOIN u ON t.id = u.id), columns => DESCRIPTOR(tags)))",
		"SELECT id FROM t UNION ALL SELECT id FROM u",
		"SELECT id FROM t EXCEPT (SELECT id FROM u)",
		"WITH a AS (SELECT id FROM t), b AS (SELECT id FROM u) SELECT * FROM a, b",
		"WITH FUNCTION f(x bigint) RETURNS bigint RETURN x + 1 SELECT f(t.id) FROM t JOIN u ON f(u.id) = t.id",
		"EXPLAIN SELECT id FROM t WHERE id IN (SELECT id FROM u)",
		"EXPLAIN ANALYZE VERBOSE SELECT id FROM t WHERE id IN (SELECT id FROM u)",
		"DESCRIBE OUTPUT (SELECT id FROM t WHERE id IN (SELECT id FROM u))",
		"SHOW STATS FOR (SELECT id FROM t WHERE id IN (SELECT id FROM u))",
		"PREPARE q FROM SELECT id FROM t WHERE id IN (SELECT id FROM u)",
	} {
		t.Run(statement, func(t *testing.T) {
			access := accessOf(t, statement)
			require.Equal(t, []string{"db.s.t", "db.s.u"}, tableNames(access.Tables))
			require.Empty(t, access.TablesBehindViews)
			require.Empty(t, access.Unexpanded)
		})
	}
}

func TestAccessNames(t *testing.T) {
	for _, tc := range []struct {
		statement                  string
		tables, behind, unexpanded []string
	}{
		{statement: "SELECT 1"},
		{statement: "-- nothing"},
		// Trino folds a relation's name, quoted or not, and reads the
		// session's catalog and schema for the parts it lacks.
		{statement: `SELECT * FROM T, "U"`, tables: []string{"db.s.t", "db.s.u"}},
		{statement: "SELECT * FROM S.t, DB2.S.t", tables: []string{"db.s.t", "db2.s.t"}},
		{statement: "SELECT * FROM s2.mixed", tables: []string{"db.s2.Mixed"}},

		// The name of a WITH query hides a table's after the query, and from
		// the start under RECURSIVE; it is one part long.
		{statement: "WITH t AS (SELECT * FROM u) SELECT * FROM t", tables: []string{"db.s.u"}},
		{statement: "WITH t AS (SELECT * FROM t) SELECT * FROM t", tables: []string{"db.s.t"}},
		{statement: "WITH a AS (SELECT * FROM t), t AS (SELECT * FROM u) SELECT * FROM a, t", tables: []string{"db.s.t", "db.s.u"}},
		{statement: "WITH RECURSIVE t (n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM t WHERE n < 3) SELECT * FROM t"},
		{statement: "WITH RECURSIVE a (name) AS (SELECT name FROM t), t (name) AS (SELECT name FROM u) SELECT * FROM a", tables: []string{"db.s.t", "db.s.u"}},
		{statement: "WITH t AS (SELECT * FROM u) SELECT * FROM s.t", tables: []string{"db.s.t", "db.s.u"}},
		{statement: "SELECT * FROM (WITH t AS (SELECT * FROM u) SELECT * FROM t) AS x, t", tables: []string{"db.s.t", "db.s.u"}},
		{statement: "WITH T AS (SELECT * FROM u) SELECT (SELECT max(id) FROM t) FROM TABLE(exclude_columns(input => TABLE(t), columns => DESCRIPTOR(name)))", tables: []string{"db.s.u"}},

		// A view is named, and what it reads is behind it.
		{statement: "SELECT * FROM vv", tables: []string{"db.s.vv"}, behind: []string{"db.s.t", "db.s.u", "db.s.v", "db.s2.far"}},
		{statement: "SELECT * FROM vv, v, t", tables: []string{"db.s.t", "db.s.v", "db.s.vv"}, behind: []string{"db.s.u", "db.s2.far"}},
		{statement: "SELECT * FROM cte", tables: []string{"db.s.cte"}, behind: []string{"db.s.t"}},
		{statement: "SELECT * FROM s2.mine", tables: []string{"db.s2.mine"}, behind: []string{"db.s2.far"}},
		{statement: "SELECT * FROM info", tables: []string{"db.s.info"}, behind: []string{"db.information_schema.tables", "db.s.t"}},
		{statement: "SELECT * FROM fn", tables: []string{"db.s.fn"}, unexpanded: []string{"db2.system.query"}},

		// The metadata tables of Iceberg and Hive, and a table as of a
		// version of it.
		{statement: `SELECT * FROM t, "t$partitions"`, tables: []string{"db.s.t", "db.s.t$partitions"}, unexpanded: []string{"db.s.t$partitions"}},
		{statement: "SELECT * FROM t FOR VERSION AS OF 1, u FOR TIMESTAMP AS OF TIMESTAMP '2026-01-01 00:00:00 UTC'", tables: []string{"db.s.t", "db.s.u"}},

		// Trino's own table functions return their arguments' rows. A
		// connector's is named like a view it cannot see behind.
		{statement: "SELECT * FROM TABLE(sequence(start => 1, stop => 3))"},
		{statement: "SELECT * FROM TABLE(system.builtin.exclude_columns(TABLE(t), DESCRIPTOR(name)))", tables: []string{"db.s.t"}},
		{statement: "SELECT * FROM TABLE(db2.system.f(n => 10, input => TABLE(t)))", tables: []string{"db.s.t", "db2.system.f"}, unexpanded: []string{"db2.system.f"}},
		{statement: "SELECT * FROM TABLE(db2.system.table_changes(schema_name => 'S', table_name => 'T', start_snapshot_id => 1, end_snapshot_id => 2))", tables: []string{"db2.s.t"}},
		{statement: "SELECT * FROM TABLE(system.table_changes('s', 't', 1, 2))", tables: []string{"db.s.t"}},

		// What a statement writes, defines or describes.
		{statement: "INSERT INTO t SELECT * FROM u", tables: []string{"db.s.t", "db.s.u"}},
		{statement: "INSERT INTO t SELECT * FROM TABLE(db2.system.query(query => 'SELECT 1'))", tables: []string{"db.s.t", "db2.system.query"}, unexpanded: []string{"db2.system.query"}},
		{statement: "UPDATE t SET name = (SELECT max(name) FROM u)", tables: []string{"db.s.t", "db.s.u"}},
		{statement: "DELETE FROM t WHERE id IN (SELECT id FROM u)", tables: []string{"db.s.t", "db.s.u"}},
		{statement: "MERGE INTO t USING u ON t.id = u.id WHEN MATCHED THEN DELETE", tables: []string{"db.s.t", "db.s.u"}},
		{statement: "TRUNCATE TABLE t", tables: []string{"db.s.t"}},
		{statement: "ANALYZE t", tables: []string{"db.s.t"}},
		{statement: "REFRESH MATERIALIZED VIEW mv", tables: []string{"db.s.mv"}, unexpanded: []string{"db.s.mv"}},
		{statement: "CREATE TABLE n (LIKE t)", tables: []string{"db.s.n", "db.s.t"}, unexpanded: []string{"db.s.n"}},
		{statement: "CREATE TABLE n AS SELECT * FROM t", tables: []string{"db.s.n", "db.s.t"}, unexpanded: []string{"db.s.n"}},
		{statement: "CREATE OR REPLACE VIEW v AS SELECT * FROM u", tables: []string{"db.s.u", "db.s.v"}, behind: []string{"db.s.t"}},
		{statement: "CREATE MATERIALIZED VIEW mv AS SELECT * FROM t", tables: []string{"db.s.mv", "db.s.t"}, unexpanded: []string{"db.s.mv"}},
		{statement: "ALTER TABLE t ADD COLUMN c bigint", tables: []string{"db.s.t"}},
		{statement: "ALTER TABLE s2.far RENAME TO near", tables: []string{"db.s2.far", "db.s2.near"}, unexpanded: []string{"db.s2.near"}},
		{statement: "ALTER VIEW v RENAME TO s2.w", tables: []string{"db.s.v", "db.s2.w"}, behind: []string{"db.s.t"}, unexpanded: []string{"db.s2.w"}},
		{statement: "ALTER MATERIALIZED VIEW mv RENAME TO mv2", tables: []string{"db.s.mv", "db.s.mv2"}, unexpanded: []string{"db.s.mv", "db.s.mv2"}},
		{statement: "ALTER SCHEMA s RENAME TO s3"},
		{statement: "DROP TABLE t", tables: []string{"db.s.t"}},
		{statement: "DROP VIEW v", tables: []string{"db.s.v"}, behind: []string{"db.s.t"}},
		{statement: "DROP SCHEMA s"},
		{statement: "COMMENT ON TABLE t IS 'x'", tables: []string{"db.s.t"}},
		{statement: "COMMENT ON COLUMN s.t.id IS 'x'", tables: []string{"db.s.t"}},
		{statement: "GRANT SELECT ON t TO alice", tables: []string{"db.s.t"}},
		{statement: "REVOKE SELECT ON TABLE t FROM alice", tables: []string{"db.s.t"}},
		{statement: "GRANT CREATE ON SCHEMA s TO alice"},
		{statement: "CREATE BRANCH b IN TABLE t", tables: []string{"db.s.t"}},
		{statement: "SHOW BRANCHES FROM TABLE t", tables: []string{"db.s.t"}},
		{statement: "SHOW CREATE VIEW v", tables: []string{"db.s.v"}, behind: []string{"db.s.t"}},
		{statement: "SHOW COLUMNS FROM t", tables: []string{"db.s.t"}},
		{statement: "DESCRIBE t", tables: []string{"db.s.t"}},
		{statement: "SHOW STATS FOR t", tables: []string{"db.s.t"}},
		{statement: "SHOW GRANTS ON TABLE t", tables: []string{"db.s.t"}},
		{statement: "SHOW TABLES FROM s"},
		{statement: "SHOW CREATE SCHEMA s"},
		{statement: "CALL system.sync_partition_metadata('s', 't', 'FULL')"},
		{statement: "SET SESSION query_max_run_time = '1h'"},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			access := accessOf(t, tc.statement)
			require.Equal(t, tc.tables, tableNames(access.Tables))
			require.Equal(t, tc.behind, tableNames(access.TablesBehindViews))
			require.Equal(t, tc.unexpanded, tableNames(access.Unexpanded))
		})
	}
}

// TestAccessWithoutMetadata holds access to naming what a statement names when
// the lookup of a catalog fails, which fails its span.
func TestAccessWithoutMetadata(t *testing.T) {
	opts := resolveOptions{
		DefaultDatabase:     "db",
		DefaultSchema:       "s",
		ListDatabases:       func() ([]string, error) { return nil, errors.New("unavailable") },
		GetDatabaseMetadata: func(string) (*metadata.DatabaseSchemaMetadata, error) { return nil, errors.New("unavailable") },
	}
	access, _, err := resolveAccess("SELECT * FROM t, system.runtime.nodes", opts)
	require.NoError(t, err)
	require.Equal(t, []string{"db.s.t", "system.runtime.nodes"}, tableNames(access.Tables))
	require.Equal(t, []string{"db.s.t"}, tableNames(access.Unexpanded))
	_, _, err = resolveQuerySpan("SELECT * FROM t, system.runtime.nodes", opts)
	require.ErrorContains(t, err, "unavailable")
}

// TestAccessOfSystemTables holds access to naming system tables beside user
// tables, which Trino joins and QuerySpans resolves, and to the type a span
// has: a statement reads metadata when it names system tables alone.
func TestAccessOfSystemTables(t *testing.T) {
	for _, tc := range []struct {
		statement string
		queryType analysis.QueryType
		tables    []string
	}{
		{"SELECT * FROM system.runtime.nodes", analysis.SelectInfoSchema, []string{"system.runtime.nodes"}},
		{"SELECT * FROM information_schema.tables", analysis.SelectInfoSchema, []string{"db.information_schema.tables"}},
		{"SELECT * FROM db2.information_schema.tables, system.metadata.catalogs", analysis.SelectInfoSchema, []string{"db2.information_schema.tables", "system.metadata.catalogs"}},
		{"EXPLAIN SELECT * FROM system.runtime.nodes", analysis.SelectInfoSchema, []string{"system.runtime.nodes"}},
		{"SELECT * FROM t, system.runtime.nodes", analysis.Select, []string{"db.s.t", "system.runtime.nodes"}},
		{"SELECT node_id FROM system.runtime.nodes WHERE EXISTS (SELECT 1 FROM t)", analysis.Select, []string{"db.s.t", "system.runtime.nodes"}},
		{"SELECT * FROM t JOIN information_schema.tables x ON x.table_name = t.name", analysis.Select, []string{"db.information_schema.tables", "db.s.t"}},
		{"SELECT table_name FROM db2.information_schema.tables UNION SELECT name FROM t", analysis.Select, []string{"db.s.t", "db2.information_schema.tables"}},
		{`SELECT * FROM t, "t$partitions"`, analysis.Select, []string{"db.s.t", "db.s.t$partitions"}},
		{`SELECT * FROM "t$partitions", information_schema.tables`, analysis.Select, []string{"db.information_schema.tables", "db.s.t$partitions"}},
		{"EXPLAIN SELECT * FROM t, system.runtime.nodes", analysis.Explain, []string{"db.s.t", "system.runtime.nodes"}},
		{"INSERT INTO t SELECT 1, node_id FROM system.runtime.nodes", analysis.DML, []string{"db.s.t", "system.runtime.nodes"}},
		// The schema system of a catalog is not Trino's own.
		{"SELECT * FROM db2.system.x", analysis.Select, []string{"db2.system.x"}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			access := accessOf(t, tc.statement)
			require.Equal(t, tc.queryType, access.Type)
			require.Equal(t, tc.tables, tableNames(access.Tables))
			for table := range access.Unexpanded {
				require.False(t, isSystemSchemaTable(table.Database, table.Schema), "%s", table)
			}
			resolved, err := newResolver("db", "s", accessOptions()).getQuerySpan(tc.statement)
			require.NoError(t, err)
			require.Equal(t, resolved.Type, access.Type)
		})
	}
}

// TestAccessNamesAConnectorsFunction holds Accesses to answering, as QuerySpans
// does, for a query that calls a table function with text its connector runs:
// the function is named, like a view it cannot see behind, and so is each table
// the statement itself names.
func TestAccessNamesAConnectorsFunction(t *testing.T) {
	for _, tc := range []struct {
		statement string
		function  string
		tables    []string
	}{
		{statement: "SELECT * FROM TABLE(db2.system.query(query => 'SELECT * FROM t'))", function: "db2.system.query"},
		{statement: "SELECT * FROM TABLE(DB2.SYSTEM.QUERY('SELECT * FROM t'))", function: "db2.system.query"},
		{statement: `SELECT * FROM TABLE("db2"."system"."query"('SELECT * FROM t')) AS q (id)`, function: "db2.system.query"},
		{statement: "SELECT * FROM TABLE(system.query(query => 'SELECT * FROM t'))", function: "db.system.query"},
		{statement: "SELECT * FROM TABLE(db2.system.query(query => concat('SELECT * FROM ', ?)))", function: "db2.system.query"},
		{statement: "SELECT * FROM TABLE(db2.system.raw_query(schema => 's', index => 't', query => '{}'))", function: "db2.system.raw_query"},
		{statement: "SELECT * FROM TABLE(db2.system.query(database => 's', collection => 't', filter => '{}'))", function: "db2.system.query"},
		{statement: "SELECT * FROM TABLE(db2.system.procedure(query => 'EXECUTE p'))", function: "db2.system.procedure"},
		{statement: "SELECT * FROM TABLE(db2.system.query_range('up', TIMESTAMP '2026-01-01', TIMESTAMP '2026-01-02', INTERVAL '1' HOUR))", function: "db2.system.query_range"},
		{statement: "SELECT * FROM TABLE(db2.system.sheet(id => 'x'))", function: "db2.system.sheet"},
		{statement: "SELECT * FROM t WHERE id IN (SELECT id FROM TABLE(db2.system.query(query => 'SELECT id FROM u')))", function: "db2.system.query", tables: []string{"db.s.t"}},
		{statement: "WITH q AS (SELECT * FROM TABLE(db2.system.query(query => 'SELECT 1'))) SELECT 1", function: "db2.system.query"},
		{statement: "EXPLAIN SELECT * FROM TABLE(db2.system.query(query => 'SELECT * FROM t'))", function: "db2.system.query"},
		{statement: "EXPLAIN ANALYZE SELECT * FROM TABLE(db2.system.query(query => 'SELECT * FROM t'))", function: "db2.system.query"},
		{statement: "SHOW STATS FOR (SELECT * FROM TABLE(db2.system.query(query => 'SELECT * FROM t')))", function: "db2.system.query"},
		// A table a function names by anything but a plain string.
		{statement: "SELECT * FROM TABLE(db2.system.table_changes(schema_name => 's', table_name => 't' || '', start_snapshot_id => 1, end_snapshot_id => 2))", function: "db2.system.table_changes"},
		{statement: "SELECT * FROM TABLE(db2.system.table_changes('s', ?, 1, 2))", function: "db2.system.table_changes"},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			access := accessOf(t, tc.statement)
			require.Equal(t, append(tc.tables, tc.function), tableNames(access.Tables))
			require.Equal(t, []string{tc.function}, tableNames(access.Unexpanded))
			resolved, err := newResolver("db", "s", accessOptions()).getQuerySpan(tc.statement)
			require.NoError(t, err)
			require.Equal(t, resolved.Type, access.Type)
		})
	}
}

// TestAccessHasConditions holds HasConditions to the clauses that decide which
// rows Trino returns, constants aside.
func TestAccessHasConditions(t *testing.T) {
	for statement, want := range map[string]bool{
		"SELECT id FROM t WHERE name = 'a'":                                                                               true,
		"SELECT id FROM t WHERE 1 = 1":                                                                                    false,
		"SELECT id FROM t WHERE EXISTS (SELECT 1 FROM u)":                                                                 true,
		"SELECT count(*) FROM t GROUP BY name HAVING max(id) > 1":                                                         true,
		"SELECT name, count(*) FROM t GROUP BY name ORDER BY name":                                                        false,
		"SELECT t.id FROM t JOIN u ON t.id = u.id":                                                                        true,
		"SELECT t.id FROM t JOIN u USING (id)":                                                                            true,
		"SELECT t.id FROM t CROSS JOIN u":                                                                                 false,
		"SELECT id FROM t UNION SELECT id FROM u":                                                                         false,
		"SELECT id FROM t INTERSECT SELECT id FROM u":                                                                     true,
		"SELECT id FROM t EXCEPT SELECT id FROM u":                                                                        true,
		"SELECT (SELECT max(u.id) FROM u WHERE u.name = t.name) FROM t":                                                   true,
		"SELECT q.id FROM (SELECT id FROM t WHERE name = 'a') AS q":                                                       true,
		"SELECT id FROM t ORDER BY (SELECT max(u.id) FROM u WHERE u.name = 'a')":                                          true,
		"EXPLAIN ANALYZE SELECT id FROM t WHERE name = 'a'":                                                               true,
		"SELECT count(*) FILTER (WHERE name = 'a') FROM t":                                                                true,
		"SELECT count(*) FILTER (WHERE true) FROM t":                                                                      false,
		"SELECT * FROM t MATCH_RECOGNIZE (ORDER BY id MEASURES a.id AS m PATTERN (a) DEFINE a AS name = 'a')":             true,
		"SELECT x FROM t CROSS JOIN UNNEST(tags) AS n (x)":                                                                true,
		"SELECT x FROM UNNEST(ARRAY[1, 2]) AS n (x)":                                                                      false,
		"SELECT x FROM UNNEST(SEQUENCE(1, 10)) AS n (x)":                                                                  true,
		"SELECT j.a FROM t, JSON_TABLE(t.name, 'lax $' COLUMNS (a varchar PATH 'lax $')) AS j":                            true,
		"SELECT * FROM t OFFSET 5 ROWS FETCH FIRST 10 ROWS ONLY":                                                          false,
		"SELECT * FROM t TABLESAMPLE BERNOULLI (10)":                                                                      false,
		"SELECT * FROM t WHERE DATE '2026-01-01' < DATE '2026-01-02'":                                                     false,
		"SELECT * FROM t WHERE 1 BETWEEN 0 AND 2 AND 1 IN (1, 2) AND 'a' LIKE 'a%' ESCAPE '!'":                            false,
		"SELECT * FROM t WHERE NULL IS NULL AND 1 IS NOT DISTINCT FROM 1 AND NOT false IS NOT TRUE":                       false,
		"SELECT * FROM t WHERE CASE 1 WHEN 1 THEN CAST(ROW(1) AS ROW(a decimal(10, 2))) IS NOT NULL ELSE false END":       false,
		"SELECT * FROM t WHERE 1 BETWEEN 0 AND id":                                                                        true,
		"SELECT * FROM t WHERE 1 IN (1, id)":                                                                              true,
		"SELECT * FROM t WHERE 1 IN (SELECT id FROM u)":                                                                   true,
		"SELECT * FROM t WHERE CASE WHEN name IS NULL THEN true END":                                                      true,
		"SELECT * FROM t WHERE rand() < 0.5":                                                                              true,
		"SHOW STATS FOR (SELECT * FROM t WHERE id = 1)":                                                                   true,
		"PREPARE q FROM SELECT * FROM t WHERE id = ?":                                                                     true,
		"WITH FUNCTION f(x bigint) RETURNS bigint RETURN x + 1 SELECT f(id) FROM t":                                       true,
		"WITH FUNCTION f() RETURNS bigint RETURN 1 SELECT f() FROM t":                                                     false,
		"SELECT * FROM TABLE(exclude_columns(input => TABLE(SELECT * FROM t WHERE id = 1), columns => DESCRIPTOR(name)))": true,
		"EXPLAIN SELECT * FROM t WHERE id = 1":                                                                            true,
		"SELECT * FROM vv":                                                                                                false,
		"DELETE FROM t WHERE id IN (SELECT id FROM u WHERE name = 'a')":                                                   true,
		"SELECT rank() OVER (PARTITION BY name ORDER BY id) FROM t":                                                       false,
		"SELECT name, count(*) FROM t GROUP BY GROUPING SETS ((name), ()) HAVING 1 = 1":                                   false,
		"SELECT * FROM t WHERE id IN (1, 2)":                                                                              true,
		"SELECT listagg(name, ',') WITHIN GROUP (ORDER BY id) FILTER (WHERE id > 1) FROM t":                               true,
		"SELECT * FROM (SELECT * FROM t) AS q WHERE EXISTS (SELECT 1 FROM system.runtime.nodes)":                          true,
	} {
		t.Run(statement, func(t *testing.T) {
			require.Equal(t, want, accessOf(t, statement).HasConditions)
		})
	}
}

// TestAccessesNestedStayLinear holds Accesses to reading each nested body once.
// Parsing a PREPARE's body again to read its names did it once per level of
// nested PREPAREs, so 9,000 took more than a minute; these take milliseconds.
func TestAccessesNestedStayLinear(t *testing.T) {
	const depth = 2000
	for _, tc := range []struct{ name, sql string }{
		{"PREPARE", strings.Repeat("PREPARE p FROM ", 9000) + "SELECT * FROM t"},
		{"EXPLAIN PREPARE", strings.Repeat("EXPLAIN PREPARE p FROM ", 4500) + "SELECT * FROM t"},
		{"scalar subquery", strings.Repeat("SELECT (", depth) + "SELECT max(id) FROM t" + strings.Repeat(")", depth)},
		{"derived table", strings.Repeat("SELECT * FROM (", depth) + "SELECT * FROM t" + strings.Repeat(")", depth)},
		{"WITH", strings.Repeat("WITH c AS (", depth) + "SELECT * FROM t" + strings.Repeat(") SELECT * FROM c", depth)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var access *analysis.StatementAccess
			cputime.Within(t, 2*time.Second, fmt.Sprintf("Accesses of %d bytes", len(tc.sql)), func() {
				access = accessOf(t, tc.sql)
			})
			require.Equal(t, analysis.ColumnSet{{Database: "db", Schema: "s", Table: "t"}: true}, access.Tables)
		})
	}
}

// TestAccessesFollowUse holds Accesses to the session a USE leaves, one part
// of which is a schema, and to naming the tables there.
func TestAccessesFollowUse(t *testing.T) {
	request := analysis.QuerySpanRequest{DefaultDatabase: "db", Catalog: analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return accessOptions().ListDatabases() },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			meta, err := accessOptions().GetDatabaseMetadata(name)
			if meta == nil {
				return nil, err
			}
			return &analysis.Database{Name: name, Metadata: meta, ObjectCaseSensitive: true}, err
		},
	}}
	script := []string{"USE s", "SELECT * FROM v", "USE DB2.S", "SELECT * FROM t", "SELECT * FROM db.s.v", "USE db.s2", "SELECT * FROM far"}
	var statements []analysis.QuerySpanStatement
	for _, text := range script {
		statements = append(statements, analysis.QuerySpanStatement{Text: text, Start: analysis.Position{Line: 1, Column: 1}})
	}
	accesses, err := Engine.Accesses(context.Background(), request, statements)
	require.NoError(t, err)
	spans, err := Engine.QuerySpans(context.Background(), request, statements)
	require.NoError(t, err)
	var got [][]string
	for i, access := range accesses {
		require.Equal(t, spans[i].Database, access.Database, script[i])
		require.Equal(t, spans[i].Type, access.Type, script[i])
		require.Empty(t, access.Unexpanded, script[i])
		got = append(got, append([]string{access.Database}, tableNames(access.Tables)...))
	}
	require.Equal(t, [][]string{{""}, {"", "db.s.v"}, {""}, {"db2", "db2.s.t"}, {"db2", "db.s.v"}, {"db2"}, {"", "db.s2.far"}}, got)
}

// TestAccessDecidesEveryName fails when the parser declares a node that holds
// an object's name and readNames says nothing of it, so a new clause cannot
// name a table unnoticed. A field that names no table a statement reads or
// writes is listed here.
func TestAccessDecidesEveryName(t *testing.T) {
	noTable := map[string]bool{
		"AlterTableStmt.Column": true, "AlterTableStmt.AlterColumn": true, // columns
		"GroupingExpr.Args":     true,
		"CreateSchemaStmt.Name": true, "AlterSchemaStmt.Name": true, // schemas
		"ShowStmt.In":                   true, // a schema or a catalog
		"CallStmt.Name":                 true, // a procedure
		"FuncCall.Name":                 true, // scalar functions, whose bodies read no table
		"StaticMethodCall.Name":         true,
		"FunctionDeclaration.Name":      true,
		"SessionProperty.Name":          true,
		"SetSessionStmt.Name":           true,
		"ResetSessionStmt.Name":         true,
		"TableFunctionCall.Copartition": true, // arguments of the same call
	}
	read := map[string]bool{}
	fset := token.NewFileSet()
	source, err := goparser.ParseFile(fset, "access.go", nil, 0)
	require.NoError(t, err)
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
			if field, ok := n.(*goast.SelectorExpr); ok {
				if v, ok := field.X.(*goast.Ident); ok && v.Name == "n" {
					read[node+"."+field.Sel.Name] = true
				}
			}
			if call, ok := n.(*goast.CallExpr); ok && len(call.Args) == 1 {
				if arg, ok := call.Args[0].(*goast.Ident); ok && arg.Name == "n" {
					read[node+".Name"] = true
				}
			}
			return true
		})
		return true
	})
	files, err := filepath.Glob("../parser/*.go")
	require.NoError(t, err)
	names := 0
	visit := func(n goast.Node) bool {
		spec, ok := n.(*goast.TypeSpec)
		if !ok {
			return true
		}
		node, ok := spec.Type.(*goast.StructType)
		if !ok {
			return false
		}
		for _, field := range node.Fields.List {
			holdsName := false
			goast.Inspect(field.Type, func(n goast.Node) bool {
				ident, ok := n.(*goast.Ident)
				holdsName = holdsName || ok && ident.Name == "QualifiedName"
				return true
			})
			if !holdsName {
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
	}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		source, err := goparser.ParseFile(fset, file, nil, 0)
		require.NoError(t, err)
		goast.Inspect(source, visit)
	}
	require.NotZero(t, names)
}
