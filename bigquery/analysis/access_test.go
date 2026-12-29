package analysis

import (
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/span"
	"github.com/bytebase/omni/metadata"
)

// checkedSpan is getQuerySpan, holding resolveAccess to the span it returns.
func checkedSpan(t testing.TB, statement string, opts resolveOptions) (*analysis.ResolvedSpan, error) {
	t.Helper()
	resolved, err := newQuerySpanResolver(opts).getQuerySpan(statement)
	if err == nil {
		access, err := newQuerySpanResolver(opts).resolveAccess(statement)
		span.CheckAccess(t, statement, resolved, access, err)
	}
	return resolved, err
}

// accessOptions resolves in dataset ds: tables t, u, w, ev_1 and ev_2, the last
// two with different columns, view v over t, view overGraph over a property graph
// and t, view overFunction over a table function, and view overOther over another
// server. Dataset other has table t and view v, which reads its own t.
func accessOptions() resolveOptions {
	table := func(name string, columns ...string) *metadata.TableMetadata {
		out := &metadata.TableMetadata{Name: name}
		for _, c := range append([]string{"a", "b", "arr"}, columns...) {
			out.Columns = append(out.Columns, &metadata.ColumnMetadata{Name: c})
		}
		return out
	}
	view := func(name, definition string) *metadata.ViewMetadata {
		return &metadata.ViewMetadata{Name: name, Definition: definition, Columns: []*metadata.ColumnMetadata{{Name: "a"}}}
	}
	datasets := map[string]*metadata.SchemaMetadata{
		"ds": {
			Tables: []*metadata.TableMetadata{table("t"), table("u"), table("w"), table("ev_1"), table("ev_2", "c")},
			Views: []*metadata.ViewMetadata{
				view("v", "SELECT t.a FROM t"),
				view("overGraph", "SELECT x.a FROM GRAPH_TABLE(g MATCH (n) COLUMNS(n.a)) AS x JOIN t ON x.a = t.a"),
				view("overFunction", "SELECT f.a FROM fn(1) AS f"),
				view("overOther", "SELECT x.a FROM EXTERNAL_QUERY('c', 'SELECT 1 AS a') AS x JOIN t ON x.a = t.a"),
				view("mixed", "SELECT t.a FROM t, INFORMATION_SCHEMA.TABLES"),
			},
		},
		"other": {
			Tables: []*metadata.TableMetadata{table("t")},
			Views:  []*metadata.ViewMetadata{view("v", "SELECT t.a FROM t JOIN f(1) ON TRUE")},
		},
	}
	opts := bigqueryResolveOptions()
	opts.DefaultDatabase = "ds"
	opts.GetDatabaseMetadata = func(name string) (*metadata.DatabaseSchemaMetadata, error) {
		if schema := datasets[name]; schema != nil {
			return &metadata.DatabaseSchemaMetadata{Name: name, Schemas: []*metadata.SchemaMetadata{schema}}, nil
		}
		return nil, &analysis.ResourceNotFoundError{Database: &name}
	}
	return opts
}

// accessNames renders a set of tables as space-separated names, without the
// dataset of one in ds.
func accessNames(set analysis.ColumnSet) string {
	var names []string
	for r := range set {
		names = append(names, strings.TrimPrefix(qualifySpan(r), "ds."))
	}
	slices.Sort(names)
	return strings.Join(names, " ")
}

// TestAccessNamesEveryTable holds access to naming what a statement names in
// any clause, whether or not the statement has lineage.
func TestAccessNamesEveryTable(t *testing.T) {
	for _, tc := range []struct {
		statement string
		// tables are the names of the tables and views, and unknown the ones
		// among them whose own reads are not known.
		tables, unknown string
	}{
		{"SELECT * FROM t NATURAL JOIN u", "t u", ""},
		{"SELECT * FROM (SELECT * FROM t UNION ALL SELECT * FROM u) JOIN w USING (a)", "t u w", ""},
		{"SELECT * FROM t, LATERAL (SELECT u.a FROM u WHERE u.a = t.a)", "t u", ""},
		{"SELECT STRUCT(a AS x).* FROM t WHERE b IN (SELECT b FROM u)", "t u", ""},
		{"SELECT * FROM t MATCH_RECOGNIZE (ORDER BY a MEASURES FIRST(a) AS f PATTERN (x) DEFINE x AS a IN (SELECT a FROM u))", "t u", ""},
		{"SELECT * FROM t PIVOT(SUM(a) FOR b IN ('x' || 'y'))", "t", ""},
		{"SELECT a FROM other.t FOR SYSTEM_TIME AS OF TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 1 HOUR)", "other.t", ""},
		{"SELECT a FROM t FOR SYSTEM_TIME AS OF (SELECT MAX(a) FROM u)", "t u", ""},
		{"SELECT a FROM t TABLESAMPLE SYSTEM (10 PERCENT)", "t", ""},
		{"TABLE t", "t", ""},
		{"SELECT e.* FROM t, t.arr AS e", "t", ""},

		// A table's name, with its quoted parts split at the dots, and the
		// tables a wildcard matches, which are never listed.
		{"SELECT a FROM `other.t`", "other.t", ""},
		{"SELECT a FROM `my-project.other.t`", "other.t", ""},
		{"SELECT a FROM my-project.other.t", "other.t", ""},
		{"SELECT a FROM `my-project`.other.`t`", "other.t", ""},
		{"SELECT a FROM `ev_*` WHERE _TABLE_SUFFIX = '1'", "ev_*", ""},
		{"SELECT a FROM `none_*`", "none_*", "none_*"},

		// Every clause that holds a subquery.
		{"SELECT * REPLACE ((SELECT MAX(a) FROM u) AS a) FROM t", "t u", ""},
		{"SELECT a FROM t GROUP BY a HAVING a > (SELECT MAX(a) FROM u)", "t u", ""},
		{"SELECT a FROM t QUALIFY ROW_NUMBER() OVER (ORDER BY (SELECT MAX(a) FROM u)) = 1", "t u", ""},
		{"SELECT a FROM t ORDER BY (SELECT MAX(a) FROM u)", "t u", ""},
		{"SELECT a FROM t JOIN UNNEST(ARRAY(SELECT a FROM u)) AS e ON e = a", "t u", ""},
		{"SELECT CASE WHEN a = 1 THEN (SELECT MAX(a) FROM u) ELSE (SELECT MAX(a) FROM w) END FROM t", "t u w", ""},
		{"SELECT WITH DIFFERENTIAL_PRIVACY OPTIONS (epsilon=(SELECT MAX(a) FROM u), delta=0.1) COUNT(*) FROM t", "t u", ""},

		// A CTE hides a table only where it is in scope.
		{"WITH u AS (SELECT a FROM t) SELECT * FROM u", "t", ""},
		{"WITH u AS (SELECT a FROM u) SELECT * FROM u", "u", ""},
		{"WITH RECURSIVE u AS (SELECT a FROM t UNION ALL SELECT a FROM u) SELECT * FROM u", "t", ""},
		{"WITH t AS (SELECT 1 AS a) SELECT * FROM t, ds.t AS s", "t", ""},
		{"SELECT * FROM (WITH u AS (SELECT a FROM t) SELECT a FROM u) JOIN u USING (a)", "t u", ""},

		// A path starting with an earlier FROM item reads its array. An alias
		// hides the item's own name, which is then a dataset's.
		{"SELECT * FROM t, t.arr", "t", ""},
		{"SELECT * FROM `ds.t`, t.arr", "t", ""},
		{"SELECT * FROM t AS x, x.arr AS y, y.z", "t", ""},
		{"SELECT * FROM t AS other, other.t", "t", ""},
		{"SELECT * FROM t AS other, `other.t`", "other.t t", ""},
		{"SELECT * FROM t AS other, (SELECT a FROM other.t)", "other.t t", ""},
		{"SELECT * FROM (FROM t AS other), other.t", "t", ""},
		{"SELECT * FROM (FROM t AS other) AS x, other.t", "other.t t", ""},
		{"FROM t AS other |> CROSS JOIN other.t", "t", ""},
		{"SELECT a FROM t AS other |> CROSS JOIN other.t", "other.t t", ""},
		{"FROM t |> WHERE a = 1 |> AS other |> CROSS JOIN other.t", "t", ""},
		{"FROM t AS other |> SELECT a |> CROSS JOIN other.t", "other.t t", ""},
		{"SELECT * FROM t MATCH_RECOGNIZE (ORDER BY a MEASURES FIRST(a) AS f PATTERN (x) DEFINE x AS TRUE) AS other, other.t", "t", ""},
		{"SELECT * FROM t AS other MATCH_RECOGNIZE (ORDER BY a MEASURES FIRST(a) AS f PATTERN (x) DEFINE x AS TRUE), other.t", "other.t t", ""},

		// What is named like a table and is none reads tables of its own.
		{"GRAPH g MATCH (n) WHERE n.a IN (SELECT a FROM t) RETURN n.a ORDER BY (SELECT MAX(a) FROM u)", "g t u", "g"},
		{"SELECT x.a FROM GRAPH_TABLE(other.g MATCH (n)-[e]->(m) COLUMNS(n.a)) AS x, t", "other.g t", "other.g"},
		{"SELECT ARRAY { GRAPH g MATCH (n) RETURN n.a } FROM t", "g t", "g"},
		{"SELECT f.a FROM t, other.fn(t.a, (SELECT MAX(a) FROM u)) AS f", "other.fn t u", "other.fn"},
		{"SELECT * FROM t, LATERAL fn(t.a)", "fn t", "fn"},
		{"TABLE fn((SELECT MAX(a) FROM t))", "fn t", "fn"},
		{"SELECT fn(a) FROM t", "t", ""},

		// BigQuery's own table functions are none, and the tables given to them
		// are the statement's.
		{"SELECT * FROM VECTOR_SEARCH((SELECT * FROM t WHERE a = 1), 'arr', (SELECT arr FROM other.t), top_k => 10)", "other.t t", ""},
		{"SELECT * FROM AI.FORECAST((SELECT a, b FROM t), data_col => 'a', timestamp_col => 'b')", "t", ""},
		{"SELECT * FROM ml.train((SELECT a FROM t))", "ml.train t", "ml.train"},
		{"FROM t |> CALL VECTOR_SEARCH('arr', TABLE other.t)", "other.t t", ""},
		{"FROM t |> CALL ML.PREDICT(MODEL m, STRUCT(0.5 AS threshold))", "m t", "m"},

		// Pipe operators.
		{"FROM t |> JOIN u USING (a) |> WHERE a IN (SELECT a FROM w) |> SELECT a", "t u w", ""},
		{"FROM t |> UNION ALL (SELECT a FROM u), (TABLE w)", "t u w", ""},
		{"FROM t |> EXTEND (SELECT MAX(a) FROM u) AS m |> AGGREGATE SUM(m) GROUP BY (SELECT MAX(a) FROM w)", "t u w", ""},
		{"FROM t |> SELECT AS STRUCT (SELECT MAX(a) FROM u) AS m", "t u", ""},
		{"FROM t |> NATURAL JOIN u |> LOG (|> JOIN w USING (a))", "t u w", ""},
		{"FROM t |> MATCH_RECOGNIZE (ORDER BY a MEASURES FIRST(a) AS f PATTERN (x) DEFINE x AS a IN (SELECT a FROM u))", "t u", ""},
		{"FROM t |> PIVOT (SUM(a) FOR b IN ('x' || 'y')) |> SET a = (SELECT MAX(a) FROM u)", "t u", ""},
		{"|> WHERE a IN (SELECT a FROM t) |> JOIN u USING (a)", "t u", ""},
		{"CALL p((SELECT MAX(a) FROM t)) |> JOIN u USING (a)", "t u", ""},
		{"FROM t |> WITH u AS (SELECT a FROM w) |> JOIN u USING (a)", "t w", ""},

		// What is not a query.
		{"DECLARE x INT64 DEFAULT (SELECT MAX(a) FROM t)", "t", ""},
		{"INSERT INTO t (a) SELECT a FROM u NATURAL JOIN w", "t u w", ""},
		{"INSERT INTO t SELECT a FROM my-project.missing.x", "missing.x t", "missing.x"},
		{"UPDATE t SET a = (SELECT MAX(a) FROM u) FROM w WHERE t.a = w.a", "t u w", ""},
		{"DELETE FROM t WHERE a IN (SELECT a FROM u)", "t u", ""},
		{"MERGE t USING (SELECT a FROM u) AS s ON t.a = s.a WHEN NOT MATCHED THEN INSERT (a) VALUES ((SELECT MAX(a) FROM w))", "t u w", ""},
		{"TRUNCATE TABLE t", "t", ""},
		{"EXPORT DATA OPTIONS(uri='gs://b/*.csv', format='CSV') AS SELECT * FROM t JOIN u USING (a)", "t u", ""},
		{"EXPLAIN SELECT * FROM t NATURAL JOIN u", "t u", ""},
		{"BEGIN DECLARE n INT64; IF EXISTS (SELECT 1 FROM t) THEN SELECT a FROM u; END IF; END", "t u", ""},
		{"FOR r IN (SELECT a FROM t) DO INSERT INTO u (a) VALUES (r.a); END FOR", "t u", ""},
		{"WHILE EXISTS (SELECT 1 FROM t) DO DELETE FROM u WHERE TRUE; END WHILE", "t u", ""},
		{"CREATE VIEW n AS SELECT a FROM t WHERE a IN (SELECT a FROM u)", "n t u", "n"},
		{"CREATE MATERIALIZED VIEW n AS SELECT a, COUNT(*) AS c FROM t GROUP BY a", "n t", "n"},
		{"CREATE MATERIALIZED VIEW n AS REPLICA OF other.v", "n other.v", "n other.f"},
		{"CREATE TABLE FUNCTION n(x INT64) AS SELECT a FROM t WHERE a = x", "t", ""},
		{"CREATE FUNCTION n() AS ((SELECT MAX(a) FROM t))", "t", ""},
		{"CREATE SNAPSHOT TABLE n CLONE t", "n t", "n"},
		{"CREATE SNAPSHOT SCHEMA n CLONE other", "", ""},
		{"CREATE ROW ACCESS POLICY p ON t GRANT TO ('allUsers') FILTER USING (a IN (SELECT a FROM u))", "t u", ""},
		{"DROP ALL ROW ACCESS POLICIES ON t", "t", ""},
		{"DROP MATERIALIZED VIEW t", "t", ""},
		{"DROP SEARCH INDEX i ON t", "t", ""},
		{"DROP FUNCTION t", "", ""},
		{"ALTER MATERIALIZED VIEW t SET OPTIONS (enable_refresh = TRUE)", "t", ""},
		{"GRANT `roles/bigquery.dataViewer` ON TABLE t TO 'user:a@example.com'", "t", ""},
		{"GRANT `roles/bigquery.dataViewer` ON SCHEMA other TO 'user:a@example.com'", "", ""},

		// Views, whose reads are never the statement's. A view reads the tables
		// of its own dataset.
		{"SELECT a FROM v", "v", ""},
		{"SELECT a FROM other.v", "other.v", "other.f"},
		{"SELECT a FROM overGraph", "overGraph", "g"},
		{"SELECT a FROM overFunction", "overFunction", "fn"},
		{"SELECT a FROM overOther", "overOther", "overOther"},
	} {
		access, err := newQuerySpanResolver(accessOptions()).resolveAccess(tc.statement)
		if err != nil {
			t.Errorf("%s: %v", tc.statement, err)
			continue
		}
		if tables, unknown := accessNames(access.Tables), accessNames(access.Unexpanded); tables != tc.tables || unknown != tc.unknown {
			t.Errorf("%s\n got %q, unknown %q\nwant %q, unknown %q", tc.statement, tables, unknown, tc.tables, tc.unknown)
		}
		// Whether it has a span is not the point here.
		_, _ = checkedSpan(t, tc.statement, accessOptions())
	}
}

// TestAccessBehindViews holds access to naming what a view reads in the view's
// own dataset.
func TestAccessBehindViews(t *testing.T) {
	for statement, want := range map[string]string{
		"SELECT a FROM v":               "t",
		"SELECT a FROM other.v":         "other.t",
		"SELECT v.a FROM v, t":          "",
		"SELECT v.a FROM other.v, t":    "other.t",
		"SELECT a FROM overOther":       "t",
		"SELECT a FROM mixed":           "INFORMATION_SCHEMA.TABLES t",
		"INSERT INTO u SELECT a FROM v": "t",
	} {
		access, err := newQuerySpanResolver(accessOptions()).resolveAccess(statement)
		if err != nil {
			t.Errorf("%s: %v", statement, err)
			continue
		}
		if got := accessNames(access.TablesBehindViews); got != want {
			t.Errorf("%s: %q behind views, want %q", statement, got, want)
		}
	}
}

// TestAccessRefuses holds access to refusing a statement that reads tables no
// grant here covers when, and only when, it has no span.
func TestAccessRefuses(t *testing.T) {
	const external, project = "EXTERNAL_QUERY", "of project"
	for _, tc := range []struct {
		statement string
		want      string // "" for none
		noSpan    bool   // for a statement that has no span and is not refused
	}{
		{"SELECT * FROM EXTERNAL_QUERY('c', 'SELECT 1')", external, false},
		{"SELECT * FROM t JOIN external_query('c', 'SELECT 1 AS a') AS x ON x.a = t.a", external, false},
		{"SELECT x.a FROM t NATURAL JOIN u, EXTERNAL_QUERY('c', 'SELECT 1 AS a') AS x", external, false},
		{"SELECT x.a FROM missing, EXTERNAL_QUERY('c', 'SELECT 1 AS a') AS x", external, false},
		{"INSERT INTO t SELECT * FROM EXTERNAL_QUERY('c', 'SELECT 1 AS a')", external, false},
		{"CREATE TABLE n AS SELECT * FROM EXTERNAL_QUERY('c', 'SELECT 1 AS a')", external, false},
		{"SELECT x.a FROM EXTERNAL_QUERY('c', 'SELECT 1') AS x", "", false},
		{"SELECT t.a FROM t JOIN external_query('c', 'SELECT 1 AS a') AS x ON x.a = t.a", "", false},
		{"SELECT a FROM t WHERE a IN (SELECT x.a FROM EXTERNAL_QUERY('c', 'SELECT 1 AS a') AS x)", "", false},
		{"WITH c AS (SELECT x.a FROM EXTERNAL_QUERY('c', 'SELECT 1 AS a') AS x) SELECT t.a FROM t", "", false},
		{"SET v = (SELECT MAX(x.a) FROM EXTERNAL_QUERY('c', 'SELECT 1 AS a') AS x)", "", false},
		{"SELECT x.a FROM INFORMATION_SCHEMA.TABLES AS i, EXTERNAL_QUERY('c', 'SELECT 1 AS a') AS x", "", false},
		{"INSERT INTO t (a) SELECT x.a FROM EXTERNAL_QUERY('c', 'SELECT 1 AS a') AS x", "", false},
		{"SELECT a FROM overOther", "", false},

		{"SELECT a FROM my-project.other.missing", project, false},
		{"SELECT a FROM `my-project.missing.t`", project, false},
		{"SELECT a FROM `my-project.other.none_*`", project, false},
		{"SELECT t.a FROM t WHERE a IN (SELECT a FROM my-project.missing.t)", project, false},
		{"INSERT INTO t SELECT * FROM u NATURAL JOIN my-project.missing.t", project, false},
		{"INSERT INTO t (a) SELECT a FROM my-project.missing.t", "", false},
		{"SELECT a FROM my-project.other.t", "", false},
		{"SELECT * FROM t NATURAL JOIN my-project.other.t", "", true},
		{"SELECT a FROM `my-project.ds.ev_*`", "", true},
		{"SELECT table_name FROM my-project.missing.INFORMATION_SCHEMA.TABLES", "", false},
	} {
		_, err := newQuerySpanResolver(accessOptions()).resolveAccess(tc.statement)
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("%s: refused: %v", tc.statement, err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("%s: the error is %v, want one with %q", tc.statement, err, tc.want)
		}
		span, spanErr := newQuerySpanResolver(accessOptions()).getQuerySpan(tc.statement)
		if resolved := spanErr == nil && span.NotFoundError == nil; resolved != (tc.want == "" && !tc.noSpan) {
			t.Errorf("%s: whether it has a span is %t: %v", tc.statement, resolved, spanErr)
		}
	}
}

// TestAccessSystemTables holds access to typing a read of system tables, and
// to refusing one beside a user table only where the span is refused.
func TestAccessSystemTables(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      analysis.QueryType // QueryTypeUnknown for one refused
		tables    string
	}{
		{"SELECT * FROM INFORMATION_SCHEMA.TABLES", analysis.SelectInfoSchema, "INFORMATION_SCHEMA.TABLES"},
		{"SELECT * FROM other.INFORMATION_SCHEMA.TABLES |> WHERE table_name = 't' |> SELECT table_name", analysis.SelectInfoSchema, "other.INFORMATION_SCHEMA.TABLES"},
		{"SELECT * FROM `region-us`.INFORMATION_SCHEMA.JOBS", analysis.SelectInfoSchema, "region-us.INFORMATION_SCHEMA.JOBS"},
		{"SELECT * FROM `my-project.region-us.INFORMATION_SCHEMA.JOBS`", analysis.SelectInfoSchema, "region-us.INFORMATION_SCHEMA.JOBS"},
		{"SELECT * FROM t, INFORMATION_SCHEMA.TABLES", analysis.QueryTypeUnknown, ""},
		{"INSERT INTO t (a) SELECT table_name FROM INFORMATION_SCHEMA.TABLES", analysis.QueryTypeUnknown, ""},
		{"SELECT a FROM mixed", analysis.Select, "mixed"},
		{"EXPORT DATA OPTIONS(uri='gs://b/*.csv', format='CSV') AS SELECT * FROM t, INFORMATION_SCHEMA.TABLES", analysis.DML, "INFORMATION_SCHEMA.TABLES t"},
		{"BEGIN SELECT a FROM t; SELECT table_name FROM INFORMATION_SCHEMA.TABLES; END", analysis.DML, "INFORMATION_SCHEMA.TABLES t"},
		// The span is not refused for the two in these, however they are read.
		{"SELECT * FROM (WITH u AS (SELECT a FROM INFORMATION_SCHEMA.TABLES) SELECT a FROM u) JOIN u USING (a)", analysis.Select, "INFORMATION_SCHEMA.TABLES u"},
		{"CREATE VIEW n AS SELECT a FROM t WHERE a IN (SELECT table_name FROM INFORMATION_SCHEMA.TABLES)", analysis.DDL, "INFORMATION_SCHEMA.TABLES n t"},
		{"CREATE VIEW n AS SELECT a FROM t, INFORMATION_SCHEMA.TABLES", analysis.QueryTypeUnknown, ""},
		{"SELECT WITH DIFFERENTIAL_PRIVACY OPTIONS (epsilon=(SELECT COUNT(*) FROM INFORMATION_SCHEMA.TABLES)) COUNT(*) FROM t", analysis.Select, "INFORMATION_SCHEMA.TABLES t"},
		// Rows from a graph or a function are not a system table's.
		{"SELECT * FROM INFORMATION_SCHEMA.TABLES, other.fn(1)", analysis.Select, "INFORMATION_SCHEMA.TABLES other.fn"},
	} {
		access, err := newQuerySpanResolver(accessOptions()).resolveAccess(tc.statement)
		if err != nil {
			if tc.want != analysis.QueryTypeUnknown || err != errMixUserSystemTables {
				t.Errorf("%s: %v", tc.statement, err)
			}
			continue
		}
		if got := accessNames(access.Tables); access.Type != tc.want || got != tc.tables {
			t.Errorf("%s: %s of %q, want %s of %q", tc.statement, access.Type, got, tc.want, tc.tables)
		}
	}
}

// TestAccessHasConditions holds HasConditions to the clauses of GoogleSQL that
// decide which rows a query returns.
func TestAccessHasConditions(t *testing.T) {
	for statement, want := range map[string]bool{
		"SELECT a FROM t LIMIT 10":                             false,
		"SELECT a FROM t LIMIT @n":                             true,
		"FROM t |> LIMIT 10":                                   false,
		"FROM t |> WHERE a = 1":                                true,
		"FROM t |> JOIN u ON t.a = u.a":                        true,
		"SELECT a FROM t JOIN u ON TRUE":                       false,
		"SELECT a FROM t, t.arr":                               false,
		"SELECT a FROM t EXCEPT DISTINCT SELECT a FROM u":      true,
		"SELECT a FROM t QUALIFY RANK() OVER (ORDER BY a) = 1": true,
		"SELECT a FROM `ev_*` WHERE _TABLE_SUFFIX = '1'":       true,
		"SELECT f.a FROM other.fn(1) AS f":                     false,
		"SELECT f.a FROM t, other.fn(t.a) AS f":                true,
		"SELECT * FROM t MATCH_RECOGNIZE (ORDER BY a MEASURES FIRST(a) AS f PATTERN (x) DEFINE x AS TRUE)": true,
		"SELECT x.a FROM GRAPH_TABLE(g MATCH (n) COLUMNS(n.a)) AS x":                                       false,
		"SELECT x.a FROM GRAPH_TABLE(g MATCH (n)-[e]->(m) COLUMNS(n.a)) AS x":                              true,
	} {
		access, err := newQuerySpanResolver(accessOptions()).resolveAccess(statement)
		if err != nil {
			t.Errorf("%s: %v", statement, err)
			continue
		}
		if access.HasConditions != want {
			t.Errorf("%s: HasConditions is %t", statement, access.HasConditions)
		}
	}
}
