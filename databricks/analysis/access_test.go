package analysis

import (
	"context"
	"errors"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/databricks/databricks-sdk-go"
	"github.com/databricks/databricks-sdk-go/service/sql"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/internal/testcontainer"
	"github.com/bytebase/omni/metadata"
)

// accessFixture creates the two scratch schemas a recording of
// TestAccessesMatchPlans uses, as accessCatalog describes them.
const accessFixture = `BEGIN
DROP SCHEMA IF EXISTS omni_access CASCADE;
DROP SCHEMA IF EXISTS omni_access_two CASCADE;
CREATE SCHEMA omni_access;
CREATE SCHEMA omni_access_two;
CREATE TABLE omni_access.t (a INT, b STRING, arr ARRAY<INT>) TBLPROPERTIES (delta.enableChangeDataFeed = true);
CREATE TABLE omni_access.u (a INT, c STRING);
CREATE TABLE omni_access_two.w (a INT, d STRING);
CREATE VIEW omni_access.v AS SELECT a, b FROM omni_access.t;
CREATE VIEW omni_access.vv AS SELECT v.a, w.d FROM omni_access.v JOIN omni_access_two.w ON v.a = w.a;
CREATE VIEW omni_access.cv AS WITH t AS (SELECT * FROM omni_access.u) SELECT * FROM t;
CREATE FUNCTION omni_access.tf(x INT) RETURNS TABLE (a INT) RETURN SELECT a FROM workspace.omni_access.u WHERE a > x;
CREATE VIEW omni_access.fv AS SELECT * FROM omni_access.tf(1);
END`

const dropAccessFixture = "BEGIN DROP SCHEMA IF EXISTS omni_access CASCADE; DROP SCHEMA IF EXISTS omni_access_two CASCADE; END"

// accessCatalog is what a sync of the fixture holds, and a catalog, other, that
// is not synced.
func accessCatalog() analysis.Catalog {
	database := &metadata.DatabaseSchemaMetadata{Name: "workspace", Schemas: []*metadata.SchemaMetadata{
		{Name: "omni_access",
			Tables: []*metadata.TableMetadata{{Name: "t"}, {Name: "u"}},
			Views: []*metadata.ViewMetadata{
				{Name: "v", Definition: "SELECT a, b FROM `workspace`.`omni_access`.`t`"},
				{Name: "vv", Definition: "SELECT v.a, w.d FROM `workspace`.`omni_access`.`v` JOIN `workspace`.`omni_access_two`.`w` ON v.a = w.a"},
				{Name: "cv", Definition: "WITH t AS (SELECT * FROM `workspace`.`omni_access`.`u`) SELECT * FROM t"},
				{Name: "fv", Definition: "SELECT * FROM `workspace`.`omni_access`.`tf`(1)"},
				{Name: "metric", Definition: "version: 0.1\nsource: workspace.omni_access.t\n"},
			},
			MaterializedViews: []*metadata.MaterializedViewMetadata{{Name: "mv", Definition: "SELECT * FROM v"}},
		},
		{Name: "omni_access_two", Tables: []*metadata.TableMetadata{{Name: "w"}}},
	}}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"workspace", "other"}, nil },
		GetDatabase: func(_ context.Context, name string) (*analysis.Database, error) {
			if name == "workspace" {
				return &analysis.Database{Name: name, Metadata: database}, nil
			}
			return nil, nil
		},
	}
}

func accessOf(t *testing.T, statement string) (*analysis.StatementAccess, error) {
	t.Helper()
	request := analysis.QuerySpanRequest{DefaultDatabase: "workspace", DefaultSchema: "omni_access", Catalog: accessCatalog()}
	accesses, err := Engine.Accesses(context.Background(), request, []analysis.QuerySpanStatement{{Text: statement, Start: analysis.Position{Line: 1, Column: 1}}})
	if err != nil {
		return nil, err
	}
	require.Len(t, accesses, 1)
	return accesses[0], nil
}

// names writes a set of resources as catalog.schema.table, without the
// catalog and schema of the fixture.
func names(set analysis.ColumnSet) string {
	var out []string
	for resource := range set {
		name := strings.Join([]string{resource.Database, resource.Schema, resource.Table}, ".")
		out = append(out, strings.TrimPrefix(name, "workspace.omni_access."))
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

func TestAccesses(t *testing.T) {
	for _, tc := range []struct{ sql, tables, behind, unexpanded string }{
		{"", "", "", ""},
		{"-- a comment\n;", "", "", ""},
		{"SELECT 1", "", "", ""},
		{"SELECT * FROM T, omni_access_two.w, OTHER.S.x", "t workspace.omni_access_two.w other.s.x", "", "other.s.x"},
		{"SELECT * FROM missing", "missing", "", "missing"},
		{"SELECT * FROM vv", "vv", "t v workspace.omni_access_two.w", ""},
		{"SELECT * FROM vv, t", "t vv", "v workspace.omni_access_two.w", ""},
		{"SELECT * FROM fv", "fv", "tf", "tf"},
		{"SELECT * FROM mv", "mv", "t v", ""},
		{"SELECT * FROM metric", "metric", "", "metric"},
		{"SELECT * FROM information_schema.tables, system.access.audit", "system.access.audit workspace.information_schema.tables", "", ""},
		// Names that IDENTIFIER writes.
		{"SELECT * FROM IDENTIFIER('omni_access_two.' 'w'), IDENTIFIER('other.s').x", "other.s.x workspace.omni_access_two.w", "", "other.s.x"},
		{"WITH c AS (SELECT * FROM u) SELECT * FROM IDENTIFIER('c')", "u", "", ""},
		// Files and other systems are in no catalog, a volume is.
		{"SELECT * FROM json.`/Volumes/Other/S/Vol/a.json`", "other.s.vol", "", ""},
		{"SELECT * FROM read_files('dbfs:/Volumes/other/s/vol/')", "other.s.vol", "", ""},
		{"SELECT * FROM read_files(format => 'csv', path => 's3://b/k')", "..s3://b/k", "", ""},
		{"SELECT * FROM read_files('/Volumes/other/s/vol/../../../x')", "../Volumes/other/s/vol/../../../x", "", ""},
		{"SELECT * FROM read_files('/Volumes/other/*/vol/x')", "../Volumes/other/*/vol/x", "", ""},
		{"SELECT * FROM read_files(:p)", "..read_files", "", "..read_files"},
		{"SELECT * FROM delta.`s3://b/k`", "..s3://b/k", "", ""},
		{"SELECT * FROM remote_query('c', query => 'SELECT 1')", "..remote_query", "", "..remote_query"},
		{"SELECT * FROM event_log(TABLE(t))", "t", "", ""},
		{"SELECT * FROM event_log('id')", "..event_log", "", "..event_log"},
		{"LIST '/Volumes/other/s/vol'", "other.s.vol", "", ""},
		{"LIST '/Volumes/other/s/vol' '2/x' LIMIT 3", "other.s.vol2", "", ""},
		// Functions that return rows.
		{"SELECT * FROM table_changes('other.s.x', 0)", "other.s.x", "", "other.s.x"},
		{"SELECT * FROM vector_search(query_text => 'q', index => 'other.s.i')", "other.s.i", "", "other.s.i"},
		{"SELECT * FROM range(3), explode(array(1)), builtin.range(1)", "", "", ""},
		{"SELECT * FROM t LATERAL VIEW explode(arr) x AS y", "t", "", ""},
		{"SELECT * FROM t, LATERAL UNNEST(arr) WITH ORDINALITY u, LATERAL JSON_TABLE(b, '$' COLUMNS (c INT)) j", "t", "", ""},
		{"SELECT * FROM TABLE(other.s.f(1))", "other.s.f", "", "other.s.f"},
		{"SELECT * FROM omni_access.range(3)", "range", "", "range"},
		{"SELECT f(a), other.s.g(a) FROM t", "t", "", ""},
		// Statements on a table.
		{"DESCRIBE TABLE EXTENDED other.s.x", "other.s.x", "", "other.s.x"},
		{"DESCRIBE HISTORY t", "t", "", ""},
		{"DESCRIBE DETAIL '/data/x'", "../data/x", "", ""},
		{"DESCRIBE HISTORY '/data/' \"x\"", "../data/x", "", ""},
		{"SHOW CREATE TABLE omni_access_two.w", "workspace.omni_access_two.w", "", ""},
		{"SHOW COLUMNS IN w IN omni_access_two", "workspace.omni_access_two.w", "", ""},
		{"SHOW TBLPROPERTIES t", "t", "", ""},
		{"EXPLAIN SELECT * FROM v", "v", "t", ""},
		{"EXPLAIN ANALYZE SELECT * FROM v", "v", "t", ""},
		{"INSERT INTO t SELECT * FROM u", "t u", "", ""},
		{"MERGE INTO t USING v ON t.a = v.a WHEN MATCHED THEN DELETE", "t v", "", ""},
		{"CREATE TABLE x CLONE t", "t", "", ""},
		{"CREATE TABLE x LIKE other.s.x", "other.s.x", "", "other.s.x"},
	} {
		access, err := accessOf(t, tc.sql)
		if err != nil {
			t.Errorf("%s: %v", tc.sql, err)
			continue
		}
		sorted := func(want string) string {
			words := strings.Fields(want)
			slices.Sort(words)
			return strings.Join(words, " ")
		}
		if got := names(access.Tables); got != sorted(tc.tables) {
			t.Errorf("%s: tables = %q, want %q", tc.sql, got, tc.tables)
		}
		if got := names(access.TablesBehindViews); got != sorted(tc.behind) {
			t.Errorf("%s: behind views = %q, want %q", tc.sql, got, tc.behind)
		}
		if got := names(access.Unexpanded); got != sorted(tc.unexpanded) {
			t.Errorf("%s: unexpanded = %q, want %q", tc.sql, got, tc.unexpanded)
		}
		if access.ReadsKnown {
			t.Errorf("%s: ReadsKnown is set, which this engine does not tell", tc.sql)
		}
	}
}

func TestAccessesRefuse(t *testing.T) {
	for _, sql := range []string{
		"SELECT * FROM IDENTIFIER(:name)",
		"SELECT * FROM IDENTIFIER('a' || 'b')",
		"SELECT * FROM IDENTIFIER(:schema).t",
		"TABLE IDENTIFIER(:name)",
		"SELECT * FROM STREAM IDENTIFIER(:name)",
		"SELECT * FROM IDENTIFIER(:name)(1)",
		"SELECT * FROM f(TABLE(IDENTIFIER(:name)))",
		"SELECT * FROM table_changes(:name, 0)",
		"SELECT * FROM table_changes('t WHERE', 0)",
		"SELECT * FROM vector_search(index => :name, query_text => 'q')",
		"SHOW COLUMNS IN t IN IDENTIFIER(:schema)",
		"LIST :path",
		"LIST '/Volumes/other/s/vol' :rest",
		"DESCRIBE DETAIL :path",
		"SELECT 1; SELECT 2",
	} {
		access, err := accessOf(t, sql)
		if err == nil {
			t.Errorf("%s: %s, want an error", sql, names(access.Tables))
		}
		if _, ok := errors.AsType[*analysis.SyntaxError](err); ok {
			t.Errorf("%s: %v, want no syntax error", sql, err)
		}
	}
}

func TestAccessesTypes(t *testing.T) {
	for sql, want := range map[string]analysis.QueryType{
		"SELECT * FROM t":                         analysis.Select,
		"FROM t |> WHERE a = 1":                   analysis.Select,
		"USE CATALOG other":                       analysis.Select,
		"SET x = 1":                               analysis.Select,
		"SHOW TABLES":                             analysis.SelectInfoSchema,
		"DESCRIBE t":                              analysis.SelectInfoSchema,
		"EXPLAIN DELETE FROM t":                   analysis.Explain,
		"EXPLAIN ANALYZE SELECT * FROM t":         analysis.Select,
		"DELETE FROM t":                           analysis.DML,
		"CALL p()":                                analysis.DML,
		"EXECUTE IMMEDIATE 'DROP TABLE t'":        analysis.DML,
		"BEGIN SELECT 1; END":                     analysis.DML,
		"BEGIN USE other.s; SELECT * FROM x; END": analysis.QueryTypeUnknown,
		"CREATE TABLE x (a INT)":                  analysis.DDL,
		"GRANT SELECT ON TABLE t TO `someone`":    analysis.DDL,
		"OPTIMIZE t":                              analysis.DDL,
	} {
		access, err := accessOf(t, sql)
		if err != nil {
			t.Errorf("%s: %v", sql, err)
			continue
		}
		if access.Type != want {
			t.Errorf("%s: type %v, want %v", sql, access.Type, want)
		}
		if analyze := strings.HasPrefix(sql, "EXPLAIN ANALYZE"); access.ExplainAnalyze != analyze {
			t.Errorf("%s: ExplainAnalyze = %v", sql, access.ExplainAnalyze)
		}
	}
}

func TestAccessesConditions(t *testing.T) {
	for sql, want := range map[string]bool{
		"SELECT a FROM t":                  false,
		"SELECT a FROM t LIMIT 10":         false,
		"SELECT upper(b), count(*) FROM t": false,
		// The body of a function that is not built in may have conditions.
		"SELECT f(b) FROM t":                                         true,
		"SELECT * FROM s.f(1)":                                       true,
		"SELECT * FROM range(1)":                                     false,
		"SELECT a FROM t WHERE true":                                 false,
		"SELECT a FROM t WHERE 2 * 3 IN (6)":                         false,
		"SELECT a FROM t WHERE 1 IN (*)":                             true,
		"SELECT a FROM t ORDER BY a":                                 false,
		"SELECT a FROM t UNION SELECT a FROM u":                      false,
		"SELECT a FROM t CROSS JOIN u":                               false,
		"SELECT a FROM t WHERE a = 1":                                true,
		"SELECT a FROM (SELECT a FROM t WHERE a = 1)":                true,
		"SELECT a FROM t GROUP BY a HAVING max(b) = 'x'":             true,
		"SELECT a FROM t QUALIFY row_number() OVER (ORDER BY a) = 1": true,
		"SELECT * FROM t JOIN u ON t.a = u.a":                        true,
		"SELECT * FROM t JOIN u USING (a)":                           true,
		"SELECT * FROM t NATURAL JOIN u":                             true,
		"SELECT a FROM t EXCEPT SELECT a FROM u":                     true,
		"FROM t |> SELECT a |> INTERSECT (SELECT a FROM u)":          true,
		"FROM t |> WHERE a = 1":                                      true,
		"SELECT a FROM t LIMIT (SELECT max(a) FROM u)":               true,
		"SELECT * FROM t, LATERAL explode(t.arr)":                    true,
		"SELECT * FROM t LATERAL VIEW explode(arr) x AS y":           true,
		"SELECT * FROM u UNPIVOT (v FOR n IN (a))":                   true,
		"SELECT * FROM u UNPIVOT INCLUDE NULLS (v FOR n IN (a))":     false,
	} {
		access, err := accessOf(t, sql)
		if err != nil {
			t.Errorf("%s: %v", sql, err)
			continue
		}
		if access.HasConditions != want {
			t.Errorf("%s: HasConditions = %v, want %v", sql, access.HasConditions, want)
		}
	}
}

// accessQueries are read by TestAccessesMatchPlans in schema omni_access.
var accessQueries = []string{
	"SELECT * FROM t",
	"SELECT * FROM T AS x",
	"SELECT * FROM omni_access.t",
	"SELECT * FROM `WORKSPACE`.Omni_Access_Two.`W`",
	"SELECT * FROM v",
	"SELECT * FROM vv",
	"SELECT * FROM cv",
	"SELECT * FROM fv",
	"SELECT * FROM vv JOIN t ON vv.a = t.a",
	"SELECT * FROM t, u",
	"SELECT * FROM t LEFT ANTI JOIN omni_access_two.w ON t.a = w.a",
	"SELECT * FROM (t JOIN u ON t.a = u.a)",
	"SELECT * FROM (SELECT * FROM t) t",
	"SELECT * FROM (VALUES (1)) t",
	"SELECT * FROM VALUES (1), (2) AS t(a)",
	"SELECT * FROM t WHERE EXISTS (SELECT 1 FROM u WHERE u.a = t.a)",
	"SELECT * FROM t WHERE a IN (SELECT a FROM v)",
	"SELECT (SELECT max(a) FROM u) FROM t",
	"SELECT CASE WHEN a = (SELECT min(a) FROM u) THEN 1 END FROM t",
	"SELECT a FROM t ORDER BY (SELECT max(a) FROM u)",
	"SELECT a FROM t GROUP BY a HAVING a > (SELECT max(a) FROM u)",
	"SELECT a FROM t UNION ALL SELECT a FROM u",
	"SELECT a FROM t INTERSECT SELECT a FROM omni_access_two.w EXCEPT SELECT a FROM v",
	"(SELECT a FROM t) UNION (SELECT a FROM u)",
	"TABLE t",
	"TABLE omni_access.v",
	"FROM t",
	"FROM t SELECT a",
	"FROM t |> SELECT a |> JOIN u USING (a)",
	"FROM t |> SELECT a |> UNION ALL (SELECT a FROM u)",
	"FROM t |> WHERE a IN (SELECT a FROM u) |> AGGREGATE count(*) AS n",
	"FROM t |> EXTEND (SELECT max(a) FROM u) AS m",
	"SELECT * FROM t JOIN LATERAL (SELECT * FROM u WHERE u.a = t.a) s",
	"SELECT * FROM t PIVOT (max(a) FOR b IN ('x', 'y'))",
	"SELECT * FROM u UNPIVOT (n FOR c2 IN (a))",
	"SELECT * FROM t TABLESAMPLE (10 PERCENT)",
	"SELECT * FROM t VERSION AS OF 0",
	"SELECT * FROM t@v0",
	"SELECT * FROM t LATERAL VIEW explode(arr) x AS e",
	"SELECT * FROM t, LATERAL explode(t.arr)",
	// Common table expressions hide tables of their name, from there on.
	"WITH t AS (SELECT 1 AS z) SELECT * FROM t",
	"WITH t AS (SELECT * FROM t) SELECT * FROM t",
	"WITH x AS (SELECT * FROM t), y AS (SELECT * FROM x, u) SELECT * FROM y",
	"WITH t AS (SELECT 1 AS z) SELECT * FROM omni_access.t",
	"WITH T AS (SELECT 1 AS z) SELECT * FROM `t`",
	"SELECT * FROM (WITH u AS (SELECT 1 AS z) SELECT * FROM u) s, u",
	"WITH x AS (WITH u AS (SELECT * FROM t) SELECT * FROM u) SELECT * FROM x JOIN u",
	"(WITH u AS (SELECT 1 AS a) SELECT a FROM u) UNION ALL SELECT a FROM u",
	"WITH u AS (SELECT 1 AS a) SELECT a FROM u UNION ALL SELECT a FROM u",
	"WITH u AS (SELECT 1 AS a) SELECT * FROM t WHERE a IN (SELECT a FROM u)",
	"WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT * FROM r, t",
	"WITH u AS (SELECT * FROM v) FROM u |> JOIN t USING (a)",
	"WITH x AS (SELECT * FROM t) SELECT * FROM (WITH x AS (SELECT * FROM u) SELECT * FROM x) s",
	// Names that IDENTIFIER writes.
	"SELECT * FROM IDENTIFIER('t')",
	"SELECT * FROM IDENTIFIER('omni_access_two.w')",
	"SELECT * FROM IDENTIFIER('omni_access_two').w",
	"SELECT * FROM IDENTIFIER('workspace.omni_access_two').IDENTIFIER('w')",
	"SELECT * FROM IDENTIFIER('omni_access' '.t')",
	"SELECT * FROM IDENTIFIER('`omni_access`.`t`')",
	"WITH t AS (SELECT 1 AS z) SELECT * FROM IDENTIFIER('t')",
	"TABLE IDENTIFIER('u')",
	// Functions that return rows, and streams.
	"SELECT * FROM tf(1)",
	"SELECT * FROM omni_access.tf(1) JOIN t",
	"SELECT * FROM t JOIN LATERAL tf(t.a)",
	"SELECT * FROM IDENTIFIER('tf')(1)",
	"SELECT * FROM range(3), t",
	"SELECT * FROM builtin.range(3)",
	"SELECT * FROM table_changes('t', 0)",
	"SELECT * FROM table_changes('`omni_access`.t', 0)",
	"SELECT * FROM STREAM t",
	"SELECT * FROM STREAM(t)",
	"SELECT * FROM STREAM(omni_access_two.w) AS s",
	"SELECT * FROM LATERAL(t)",
	"SELECT * FROM LATERAL(tf(1))",
	"SELECT * FROM LATERAL((omni_access_two.w)) AS s",
	// Other catalogs.
	"SELECT * FROM samples.nyctaxi.trips",
	"SELECT * FROM samples.nyctaxi.trips, t",
	"SELECT * FROM samples.information_schema.tables",
}

// TestAccessesMatchPlans holds Accesses to the relations in the plans the
// warehouse makes of the queries, which EXPLAIN states and does not run. A
// recording creates the fixture and drops it:
//
//	OMNI_RECORD=1 go test ./databricks/analysis -run '^TestAccessesMatchPlans$'
func TestAccessesMatchPlans(t *testing.T) {
	server := testcontainer.Open(t)
	runStatement(t, server, "default", accessFixture)
	defer runStatement(t, server, "default", dropAccessFixture)

	for _, query := range accessQueries {
		plan, ok := strings.CutPrefix(runStatement(t, server, "omni_access", "EXPLAIN EXTENDED "+query), "== Analyzed Logical Plan ==")
		if !ok {
			t.Errorf("%s: the warehouse has no plan", query)
			continue
		}
		tables, behind, functions := planReads(plan)
		access, err := accessOf(t, query)
		if err != nil {
			t.Errorf("%s: %v", query, err)
			continue
		}
		if !maps.Equal(access.Tables, tables) {
			t.Errorf("%s: tables = %s, the plan reads %s", query, names(access.Tables), names(tables))
		}
		if !maps.Equal(access.TablesBehindViews, behind) {
			t.Errorf("%s: behind views = %s, the plan reads %s", query, names(access.TablesBehindViews), names(behind))
		}
		for function := range functions {
			if !access.Unexpanded[function] {
				t.Errorf("%s: %s is not unexpanded", query, function.Table)
			}
		}
	}
}

// runStatement returns the one cell a statement answers, if it has one.
func runStatement(t *testing.T, client *databricks.WorkspaceClient, schema, statement string) string {
	t.Helper()
	response, err := client.StatementExecution.ExecuteStatement(context.Background(), sql.ExecuteStatementRequest{
		Statement: statement, WarehouseId: testcontainer.WarehouseID, Catalog: testcontainer.Catalog, Schema: schema, WaitTimeout: "50s",
	})
	if err != nil {
		t.Errorf("%.60s: %v", statement, err)
		return ""
	}
	if response.Status.State != sql.StatementStateSucceeded {
		t.Errorf("%.60s: %s %+v", statement, response.Status.State, response.Status.Error)
		return ""
	}
	if response.Result == nil || len(response.Result.DataArray) != 1 {
		return ""
	}
	return response.Result.DataArray[0][0]
}

var planLine = regexp.MustCompile(`^([ :+-]*)~?(SubqueryAlias |Relation |View \(|SQLFunctionNode )([^\[, \n]+)`)

// planReads returns the relations a plan reads itself and those the views it
// reads do, with the table functions among both. What a function reads is under
// its node, and is left out as Accesses leaves it out.
func planReads(plan string) (tables, behind, functions analysis.ColumnSet) {
	tables, behind, functions = analysis.ColumnSet{}, analysis.ColumnSet{}, analysis.ColumnSet{}
	view, function := -1, -1
	for line := range strings.Lines(plan) {
		m := planLine.FindStringSubmatch(strings.TrimRight(line, "\n"))
		if m == nil {
			continue
		}
		depth := len(m[1])
		if depth <= view {
			view = -1
		}
		if depth <= function {
			function = -1
		}
		if m[2] == "View (" {
			if view < 0 {
				view = depth
			}
			continue
		}
		parts := strings.Split(strings.ToLower(strings.ReplaceAll(m[3], "`", "")), ".")
		if function >= 0 || len(parts) != 3 {
			continue
		}
		resource := analysis.ColumnResource{Database: parts[0], Schema: parts[1], Table: parts[2]}
		if view < 0 {
			tables[resource] = true
		} else {
			behind[resource] = true
		}
		if m[2] == "SQLFunctionNode " {
			functions[resource] = true
			function = depth
		}
	}
	for resource := range behind {
		// An information_schema is made of views over system's, and is a system
		// table itself.
		if tables[resource] || resource.Schema == informationSchema {
			delete(behind, resource)
		}
	}
	return tables, behind, functions
}
