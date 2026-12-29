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

// accessOptions resolves in database db: tables T, U, W and sales.T, view V
// over T, view OverGraph over a property graph and T, and view OverFunction
// over a table function.
func accessOptions() resolveOptions {
	table := func(name string) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: name, Columns: []*metadata.ColumnMetadata{{Name: "a"}, {Name: "b"}, {Name: "Arr"}}}
	}
	view := func(name, definition string) *metadata.ViewMetadata {
		return &metadata.ViewMetadata{Name: name, Definition: definition, Columns: []*metadata.ColumnMetadata{{Name: "a"}}}
	}
	opts := spannerResolveOptions()
	opts.DefaultDatabase = "db"
	opts.GetDatabaseMetadata = corpusGetter(&metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{
		{
			Tables: []*metadata.TableMetadata{table("T"), table("U"), table("W")},
			Views: []*metadata.ViewMetadata{
				view("V", "SELECT T.a FROM T"),
				view("OverGraph", "SELECT x.a FROM GRAPH_TABLE(G MATCH (n) COLUMNS(n.a)) AS x JOIN T ON x.a = T.a"),
				view("OverFunction", "SELECT f.a FROM Fn(1) AS f"),
			},
		},
		{Name: "sales", Tables: []*metadata.TableMetadata{table("T")}},
	}})
	return opts
}

// accessNames renders a set of tables as space-separated "[schema.]table".
func accessNames(set analysis.ColumnSet) string {
	var names []string
	for r := range set {
		names = append(names, qualifySpan(r.Schema, r.Table))
	}
	slices.Sort(names)
	return strings.Join(names, " ")
}

// TestAccessNamesEveryTable holds access to naming what a statement names in
// any clause, as the emulator resolves the names, whether or not the statement
// has lineage.
func TestAccessNamesEveryTable(t *testing.T) {
	for _, tc := range []struct {
		statement string
		// tables are the names of the tables and views, and unknown the ones
		// among them whose own reads are not known.
		tables, unknown string
	}{
		{"SELECT * FROM t NATURAL JOIN u", "T U", ""},
		{"SELECT * FROM (SELECT * FROM T UNION ALL SELECT * FROM U) JOIN W USING (a)", "T U W", ""},
		{"SELECT * FROM T, LATERAL (SELECT U.a FROM U WHERE U.a = T.a)", "T U", ""},
		{"SELECT STRUCT(a AS x).* FROM T WHERE b IN (SELECT b FROM U)", "T U", ""},
		{"SELECT (SELECT AS STRUCT a FROM U).* FROM T", "T U", ""},
		{"SELECT a FROM Sales.t", "sales.T", ""},
		{"SELECT a FROM T TABLESAMPLE RESERVOIR (10 ROWS)", "T", ""},
		{"TABLE T", "T", ""},
		{"SELECT e.* FROM T, T.Arr AS e", "T", ""},

		// Every clause that holds a subquery.
		{"@{JOIN_METHOD=HASH_JOIN} SELECT (SELECT MAX(a) FROM U) FROM T@{FORCE_INDEX=I}", "T U", ""},
		{"SELECT * REPLACE ((SELECT MAX(a) FROM U) AS a) FROM T", "T U", ""},
		{"SELECT a FROM T GROUP BY a HAVING a > (SELECT MAX(a) FROM U)", "T U", ""},
		{"SELECT a, SUM(b) OVER (PARTITION BY (SELECT MAX(a) FROM U)) FROM T", "T U", ""},
		{"SELECT a FROM T ORDER BY (SELECT MAX(a) FROM U)", "T U", ""},
		{"SELECT a FROM T LIMIT (SELECT MAX(a) FROM U)", "T U", ""},
		{"SELECT a FROM T JOIN UNNEST(ARRAY(SELECT a FROM U)) AS e ON e = a", "T U", ""},
		{"SELECT CASE WHEN a = 1 THEN (SELECT MAX(a) FROM U) ELSE (SELECT MAX(a) FROM W) END FROM T", "T U W", ""},
		{"SELECT a FROM T@{other.hint=(SELECT MAX(a) FROM U)}", "T U", ""},

		// A CTE hides a table only where it is in scope.
		{"WITH U AS (SELECT a FROM T) SELECT * FROM U", "T", ""},
		{"WITH U AS (SELECT a FROM U) SELECT * FROM U", "U", ""},
		{"WITH c AS (SELECT a FROM W), W AS (SELECT a FROM T) SELECT * FROM c JOIN W ON TRUE", "T W", ""},
		{"WITH RECURSIVE U AS (SELECT a FROM T UNION ALL SELECT a FROM U) SELECT * FROM U", "T", ""},
		{"WITH T AS (SELECT 1 AS a) SELECT * FROM T, sales.T AS s", "sales.T", ""},
		{"SELECT * FROM (WITH U AS (SELECT a FROM T) SELECT a FROM U) JOIN U USING (a)", "T U", ""},

		// A path starting with an earlier FROM item reads its array. An alias
		// hides the item's own name, which is then a schema's.
		{"SELECT * FROM T, T.Arr", "T", ""},
		{"SELECT * FROM sales.T AS x, x.Arr AS y, y.z", "sales.T", ""},
		{"SELECT * FROM sales.T AS x, sales.T", "sales.T", ""},
		{"SELECT * FROM U AS sales, sales.T", "U", ""},
		{"SELECT * FROM T AS sales, (SELECT a FROM sales.T)", "T sales.T", ""},

		// What is named like a table and is none reads tables of its own. The
		// name is never a CTE's.
		{"GRAPH G MATCH (n) RETURN n.a", "G", "G"},
		{"GRAPH G MATCH (n) WHERE n.a IN (SELECT a FROM T) RETURN n.a ORDER BY (SELECT MAX(a) FROM U)", "G T U", "G"},
		{"SELECT x.a FROM GRAPH_TABLE(sales.G MATCH (n)-[e]->(m) COLUMNS(n.a)) AS x, T", "T sales.G", "sales.G"},
		{"WITH G AS (SELECT 1) SELECT * FROM GRAPH_TABLE(G MATCH (n) COLUMNS(n.a))", "G", "G"},
		{"SELECT ARRAY { GRAPH G MATCH (n) RETURN n.a } FROM T", "G T", "G"},
		{"SELECT a FROM T WHERE EXISTS { GRAPH G MATCH (n) RETURN 1 AS x }", "G T", "G"},
		{"SELECT ChangeRecord FROM READ_Stream(start_timestamp => NULL, end_timestamp => NULL, partition_token => NULL, heartbeat_milliseconds => 10000)", "READ_Stream", "READ_Stream"},
		{"SELECT f.a FROM T, sales.Fn(T.a, (SELECT MAX(a) FROM U)) AS f", "T U sales.Fn", "sales.Fn"},
		{"SELECT * FROM T, LATERAL Fn(T.a)", "Fn T", "Fn"},
		{"TABLE Fn((SELECT MAX(a) FROM T))", "Fn T", "Fn"},
		{"SELECT Fn(a) FROM T", "T", ""},
		{"SELECT a FROM T |> CALL ML.PREDICT(MODEL M)", "M T", "M"},

		// Pipe operators.
		{"SELECT a FROM T |> JOIN U USING (a) |> WHERE a IN (SELECT a FROM W) |> SELECT a", "T U W", ""},
		{"SELECT a FROM T |> UNION ALL (SELECT a FROM U), (TABLE W)", "T U W", ""},
		{"|> WHERE a IN (SELECT a FROM T) |> JOIN U USING (a)", "T U", ""},
		{"CALL p((SELECT MAX(a) FROM T)) |> JOIN U USING (a)", "T U", ""},
		{"SELECT a FROM T |> WITH U AS (SELECT a FROM W) |> JOIN U USING (a)", "T W", ""},

		// What is not a query.
		{"INSERT INTO T (a) SELECT a FROM U NATURAL JOIN W", "T U W", ""},
		{"INSERT INTO T (a) VALUES ((SELECT MAX(a) FROM U)) THEN RETURN (SELECT MAX(a) FROM W)", "T U W", ""},
		{"UPDATE T SET a = (SELECT MAX(a) FROM U) WHERE b IN (SELECT b FROM W)", "T U W", ""},
		{"DELETE FROM T WHERE a IN (SELECT a FROM U)", "T U", ""},
		{"EXPORT DATA OPTIONS(uri='gs://b/*.csv', format='CSV') AS SELECT * FROM T JOIN U USING (a)", "T U", ""},
		{"EXPLAIN SELECT * FROM T NATURAL JOIN U", "T U", ""},
		{"CREATE VIEW N SQL SECURITY INVOKER AS SELECT T.a FROM T WHERE T.a IN (SELECT U.a FROM U)", "N T U", "N"},
		{"CREATE PROPERTY GRAPH N NODE TABLES (T) EDGE TABLES (U SOURCE KEY (a) REFERENCES T DESTINATION KEY (b) REFERENCES T)", "T U", ""},
		{"CREATE CHANGE STREAM N FOR T, U(a)", "T U", ""},
		{"CREATE SEARCH INDEX N ON T(a)", "T", ""},
		{"GRANT SELECT ON TABLE T, U TO ROLE r", "T U", ""},
		{"GRANT EXECUTE ON TABLE FUNCTION READ_Stream TO ROLE r", "", ""},
		{"RENAME TABLE T TO N", "T", ""},

		// Views, whose reads are never the statement's.
		{"SELECT a FROM v", "V", ""},
		{"SELECT a FROM OverGraph", "OverGraph", "G"},
		{"SELECT a FROM OverFunction", "OverFunction", "Fn"},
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

// TestAccessSystemTables holds access to typing a read of system tables, and
// to refusing one beside a user table only where the span is refused.
func TestAccessSystemTables(t *testing.T) {
	for _, tc := range []struct {
		statement string
		want      analysis.QueryType // QueryTypeUnknown for one refused
		tables    string
	}{
		{"SELECT * FROM INFORMATION_SCHEMA.TABLES AS t JOIN SPANNER_SYS.TABLE_SIZES_STATS_1HOUR AS s USING (TABLE_NAME)", analysis.SelectInfoSchema, ""},
		{"SELECT * FROM INFORMATION_SCHEMA.TABLES |> WHERE TABLE_NAME = 'T' |> SELECT TABLE_NAME", analysis.SelectInfoSchema, ""},
		{"SELECT * FROM T, INFORMATION_SCHEMA.TABLES", analysis.QueryTypeUnknown, ""},
		{"INSERT INTO T (a) SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES", analysis.QueryTypeUnknown, ""},
		{"EXPORT DATA OPTIONS(uri='gs://b/*.csv', format='CSV') AS SELECT * FROM T, INFORMATION_SCHEMA.TABLES", analysis.DML, "INFORMATION_SCHEMA.TABLES T"},
		// The span is not refused for the two in these, however they are read.
		{"SELECT * FROM (WITH U AS (SELECT a FROM INFORMATION_SCHEMA.TABLES) SELECT a FROM U) JOIN U USING (a)", analysis.Select, "INFORMATION_SCHEMA.TABLES U"},
		{"CREATE VIEW N SQL SECURITY INVOKER AS SELECT T.a FROM T WHERE T.a IN (SELECT i.TABLE_NAME FROM INFORMATION_SCHEMA.TABLES AS i)", analysis.DDL, "INFORMATION_SCHEMA.TABLES N T"},
		{"CREATE VIEW N SQL SECURITY INVOKER AS SELECT T.a FROM T, INFORMATION_SCHEMA.TABLES", analysis.QueryTypeUnknown, ""},
		{"SELECT a FROM T@{other.hint=(SELECT MAX(TABLE_NAME) FROM INFORMATION_SCHEMA.TABLES)}", analysis.Select, "INFORMATION_SCHEMA.TABLES T"},
		{"SELECT T.a FROM T@{other.hint=(SELECT MAX(TABLE_NAME) FROM INFORMATION_SCHEMA.TABLES)}, INFORMATION_SCHEMA.TABLES", analysis.QueryTypeUnknown, ""},
		// Rows from a graph or a function are not a system table's.
		{"GRAPH G MATCH (n) WHERE n.a IN (SELECT TABLE_NAME FROM INFORMATION_SCHEMA.TABLES) RETURN n.a", analysis.Select, "G INFORMATION_SCHEMA.TABLES"},
		{"SELECT * FROM INFORMATION_SCHEMA.TABLES, Fn(1)", analysis.Select, "Fn INFORMATION_SCHEMA.TABLES"},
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
		"SELECT a FROM T LIMIT 10":                                                       false,
		"SELECT a FROM T LIMIT @n":                                                       true,
		"SELECT a FROM T |> LIMIT 10":                                                    false,
		"SELECT a FROM T |> WHERE a = 1":                                                 true,
		"SELECT a FROM T |> JOIN U ON T.a = U.a":                                         true,
		"SELECT a FROM T JOIN U ON TRUE":                                                 false,
		"SELECT a FROM T, T.Arr":                                                         false,
		"SELECT a FROM T EXCEPT DISTINCT SELECT a FROM U":                                true,
		"SELECT f.a FROM Fn(1) AS f":                                                     false,
		"SELECT f.a FROM T, Fn(T.a) AS f":                                                true,
		"SELECT x.a FROM GRAPH_TABLE(G MATCH (n) COLUMNS(n.a)) AS x":                     false,
		"SELECT x.a FROM GRAPH_TABLE(G MATCH (n {a: 1}) COLUMNS(n.a)) AS x":              true,
		"SELECT x.a FROM GRAPH_TABLE(G MATCH (n)-[e]->(m) COLUMNS(n.a)) AS x":            true,
		"GRAPH G MATCH (n) RETURN n.a LIMIT 10":                                          false,
		"GRAPH G MATCH (n:Person) RETURN n.a":                                            true,
		"GRAPH G MATCH (n) FILTER n.a = 1 RETURN n.a":                                    true,
		"SELECT a FROM T WHERE EXISTS { GRAPH G MATCH (n) WHERE n.a = 1 RETURN 1 AS x }": true,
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
