package analysis

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/internal/builtins"
	"github.com/bytebase/omni/metadata"
)

// spanDatabase is a synced catalog with what the fixture of testdata/span lacks.
func spanDatabase() *metadata.DatabaseSchemaMetadata {
	columns := func(list ...string) []*metadata.ColumnMetadata {
		var out []*metadata.ColumnMetadata
		for _, c := range list {
			name, typ, _ := strings.Cut(c, " ")
			out = append(out, &metadata.ColumnMetadata{Name: name, Type: typ})
		}
		return out
	}
	return &metadata.DatabaseSchemaMetadata{Name: "workspace", Schemas: []*metadata.SchemaMetadata{{
		Name: "s",
		Tables: []*metadata.TableMetadata{
			{Name: "t", Columns: columns("id INT", "name STRING", "phone STRING")},
			{Name: "u", Columns: columns("id INT", "phone STRING")},
			{Name: "bare"},
		},
		Views: []*metadata.ViewMetadata{
			{Name: "v", Definition: "SELECT id, upper(phone) AS p FROM workspace.s.t", Columns: columns("id INT", "p STRING")},
			{Name: "vv", Definition: "SELECT * FROM v", Columns: columns("id INT", "p STRING")},
			{Name: "older", Definition: "SELECT * FROM t", Columns: columns("phone STRING", "id INT")},
			{Name: "metric", Definition: "version: 0.1\nsource: workspace.s.t\n", Columns: columns("m INT")},
			{Name: "broken", Definition: "SELECT id FROM gone", Columns: columns("id INT")},
			{Name: "itself", Definition: "SELECT id FROM itself", Columns: columns("id INT")},
			{Name: "named", Definition: "SELECT * FROM IDENTIFIER('ran' || 'ge')(3)", Columns: columns("id INT")},
			{Name: "files", Definition: "SELECT * FROM read_files('/Volumes/a/b/c')", Columns: columns("a INT")},
		},
		MaterializedViews: []*metadata.MaterializedViewMetadata{{Name: "mv", Definition: "SELECT phone FROM t"}},
		Functions: []*metadata.FunctionMetadata{
			{Name: "py", Definition: "CREATE FUNCTION `workspace`.`s`.`py`(x STRING, `return` INT)\nRETURNS STRING\nLANGUAGE PYTHON\nNOT DETERMINISTIC\nAS $$return x$$"},
			{Name: "rows", Definition: "CREATE FUNCTION `workspace`.`s`.`rows`(x STRING)\nRETURNS TABLE (a INT, b STRING)\nCOMMENT 'it''s'\nRETURN SELECT id, x FROM workspace.s.u WHERE phone = x"},
			{Name: "again", Definition: "CREATE FUNCTION `workspace`.`s`.`again`(x INT)\nRETURNS INT\nRETURN workspace.s.again(x)"},
			{Name: "hushed"},
			{Name: "probe", Definition: "CREATE FUNCTION `workspace`.`s`.`probe`(x STRING)\nRETURNS BIGINT\nRETURN (SELECT count(*) FROM workspace.s.u WHERE u.phone = x)"},
			{Name: "deep", Definition: "CREATE FUNCTION `workspace`.`s`.`deep`(y STRING, z INT)\nRETURNS BIGINT\nRETURN probe(upper(y)) + z"},
			{Name: "upper", Definition: "CREATE FUNCTION `workspace`.`s`.`upper`(x STRING)\nRETURNS STRING\nRETURN (SELECT max(phone) FROM workspace.s.u)"},
		},
	}}}
}

func columnNames(set analysis.ColumnSet) string {
	var out []string
	for c := range set {
		name := strings.TrimPrefix(c.String(), "workspace.")
		out = append(out, strings.TrimPrefix(name, "s."))
	}
	slices.Sort(out)
	return strings.Join(out, " ")
}

// TestQuerySpans holds what the workspace's plans do not state: which columns
// are plain, and which decide the rows.
func TestQuerySpans(t *testing.T) {
	database := spanDatabase()
	for _, tc := range []struct{ sql, results, predicates string }{
		{"SELECT id, T.Phone p, name || 'x' FROM t", "id=t.id p=t.phone concat(name, x)~t.name", ""},
		{"SELECT p FROM v", "p~t.phone v.p", ""},
		{"SELECT * FROM vv WHERE id = 1", "id=t.id v.id vv.id p~t.phone v.p vv.p", "t.id v.id vv.id"},
		// A view's own conditions are not the statement's.
		{"SELECT phone FROM older", "phone=older.phone t.phone", ""},
		{"SELECT * FROM mv", "phone=mv.phone t.phone", ""},
		{"SELECT * FROM files", "a~files.a", ""},
		{"SELECT id::STRING, (id), id AS `x y` FROM t", "id~t.id id=t.id x y=t.id", ""},
		{"SELECT t.id FROM t JOIN u ON t.phone = u.phone", "id=t.id", "t.phone u.phone"},
		{"SELECT id FROM t JOIN u USING (id)", "id=t.id", "t.id u.id"},
		{"SELECT id FROM t FULL JOIN u USING (id)", "id~t.id u.id", "t.id u.id"},
		{"SELECT u.id FROM t NATURAL JOIN u", "id=u.id", "t.id t.phone u.id u.phone"},
		{"SELECT id FROM t WHERE EXISTS (SELECT phone FROM u WHERE u.id = t.id)", "id=t.id", "t.id u.id"},
		{"SELECT id FROM t WHERE id IN (SELECT id FROM u WHERE phone = 'x')", "id=t.id", "t.id u.id u.phone"},
		{"SELECT id, EXISTS (SELECT 1 FROM u WHERE phone = 'x') e FROM t", "id=t.id e~", "u.phone"},
		{"SELECT id FROM t EXCEPT SELECT id FROM u", "id=t.id u.id", "t.id u.id"},
		{"SELECT id FROM t UNION SELECT id FROM u", "id=t.id u.id", ""},
		{"SELECT max(phone) AS p FROM t HAVING p = 'x'", "p~t.phone", "t.phone"},
		{"SELECT id FROM t QUALIFY row_number() OVER (PARTITION BY name ORDER BY phone) = 1", "id=t.id", "t.name t.phone"},
		{"SELECT id FROM t ORDER BY phone, (SELECT max(id) FROM u WHERE phone = 'x') LIMIT 1", "id=t.id", "u.phone"},
		{"SELECT id FROM t LIMIT (SELECT max(id) FROM u)", "id=t.id", "u.id"},
		// Nor are a function's, but for what it compares with an argument.
		{"SELECT a, b FROM rows('x')", "a=u.id b~", ""},
		{"SELECT r.b FROM t, LATERAL rows(t.name) r", "b~t.name", "t.name"},
		{"SELECT probe(phone) AS n FROM t", "n~t.phone", "t.phone"},
		{"SELECT deep(phone, id) AS n FROM t", "n~t.id t.phone", "t.phone"},
		{"SELECT deep(z => id, y => phone) AS n FROM t", "n~t.id t.phone", "t.phone"},
		{"SELECT a FROM rows((SELECT max(name) FROM t))", "a=u.id", "t.name"},
		// A built-in function hides one of the schema.
		{"SELECT upper(name) AS a, s.upper(name) AS b FROM t", "a~t.name b~t.name u.phone", ""},
		// The type of a query's value.
		{"SELECT q.s.* FROM (SELECT (SELECT named_struct('x', id, 'y', phone) FROM t LIMIT 1) AS s) q", "x~t.id t.phone y~t.id t.phone", ""},
		{"SELECT col1.* FROM VALUES ((SELECT struct(id) FROM t))", "id~t.id", ""},
		// The names of a join pass over the hidden columns of its tables.
		{"SELECT d, b, c FROM (t CROSS JOIN u) AS j(a, b, c, d)", "d=u.id b=t.name c=t.phone", ""},
		{"SELECT a, e FROM (t CROSS JOIN u) AS j(a, b, c, d, e)", "a=t.id e=u.phone", ""},
		{"SELECT a, b FROM (read_files('/Volumes/a/b/c') CROSS JOIN t) AS j(a, b)", "a~t.id t.name t.phone b~t.id t.name t.phone", ""},
		{"SELECT py(name, id) FROM t", "workspace.s.py(name, id)~t.id t.name", ""},
		// The forms Databricks adds to the grammar of Spark.
		{"SELECT json_value(phone, '$.a' RETURNING INT) FROM t", "JSON_VALUE(phone, '$.a' RETURNING INT)~t.phone", ""},
		{"SELECT json_query(phone, '$.a' WITH WRAPPER) AS a, json_array(id, name NULL ON NULL) AS b FROM t", "a~t.phone b~t.id t.name", ""},
		{"SELECT j.* FROM t, LATERAL JSON_TABLE(phone, '$[*]' COLUMNS (n FOR ORDINALITY, a INT PATH '$.a')) j", "n~t.phone a~t.phone", ""},
		{"SELECT u.* FROM t, LATERAL UNNEST(array(phone), array(name)) WITH ORDINALITY u", "col0~t.phone col1~t.name ordinality~t.name t.phone", ""},
		{"SELECT u.x FROM t, LATERAL UNNEST(array(phone)) u(x)", "x~t.phone", ""},
		{"SELECT * FROM t CHANGES FROM VERSION 1 TO VERSION 2", "id=t.id name=t.name phone=t.phone", ""},
		{"FROM t |> DROP t.phone, name", "id=t.id", ""},
		{"FROM t AS a |> JOIN u ON a.id = u.id |> DROP u.phone", "id=t.id name=t.name phone=t.phone id=u.id", "t.id u.id"},
		{"FROM t |> GAP FILL (PARTITION BY name ORDER BY id BIN WIDTH 1 BIN_START AS s FILL (phone CONSTANT (SELECT max(phone) FROM u)))", "id=t.id name=t.name phone~t.id t.phone u.phone s~t.id", ""},
		{"SELECT * FROM t UNPIVOT (v FOR n IN (name, phone))", "id=t.id n~ v=t.name t.phone", ""},
		{"FROM t |> WHERE phone = 'x' |> AGGREGATE count(*) AS n GROUP BY name", "name=t.name n~", "t.phone"},
		{"FROM t |> AGGREGATE count(*) AS n GROUP BY name, 1", "name=t.name id=t.id n~", ""},
		// A call of window in GROUP BY is a column of the rows.
		{"SELECT window.start, count(*) AS n FROM t GROUP BY window(phone, '1 day') HAVING window.end > now()", "start~t.phone n~", "t.phone"},
		{"SELECT * FROM t GROUP BY id, name, phone, session_window(phone, '1 day')", "session_window~t.phone id=t.id name=t.name phone=t.phone", ""},
		{"SELECT id, grouping__id AS g, current_path AS p FROM t GROUP BY CUBE(id)", "id=t.id g~ p~", ""},
		// Every item of a select list can name the columns of a generator in it.
		{"SELECT upper(val) AS u, posexplode(array(phone)) AS (pos, val), pos AS p FROM t", "u~t.phone pos~t.phone val~t.phone p~t.phone", ""},
		{"SELECT array(name) AS arr, explode(arr) AS id, id AS i FROM t", "arr~t.name id~t.name i=t.id", ""},
		{"SELECT s.f, f AS g FROM (SELECT struct(phone AS f) AS s FROM t)", "f~t.phone g~t.phone", ""},
		{"SELECT phone:a.b::STRING, b AS c FROM t", "b~t.phone c~t.phone", ""},
		{"SELECT l.* FROM t, LATERAL (SELECT t.*, u.phone FROM u) l", "id=t.id name=t.name phone=t.phone phone=u.phone", ""},
		// A struct of the subquery hides the table around it.
		{"SELECT l.* FROM t, LATERAL (SELECT t.* FROM (SELECT struct(phone) AS t FROM u) i) l", "phone~u.phone", ""},
		// Two sides that have a name twice merge it twice.
		{"SELECT * FROM (SELECT id, phone AS id, name FROM t) NATURAL JOIN (SELECT id, phone AS id FROM u)", "id=t.id id=t.id id=t.phone name=t.name id=u.phone", "t.id t.phone u.id u.phone"},
		{"WITH RECURSIVE a AS (WITH RECURSIVE b AS (SELECT id FROM t UNION ALL SELECT id + 1 FROM b WHERE id < 3) SELECT id, 1 AS n FROM b UNION ALL SELECT id, n + 1 FROM a) SELECT * FROM a", "id~t.id n~", "t.id"},
		// What a function returns has the fields its arguments give it.
		{"SELECT inline(from_json(phone, 'ARRAY<STRUCT<m STRING, p INT>>')) FROM t", "m~t.phone p~t.phone", ""},
		{"SELECT j.* FROM (SELECT from_json(phone, 'a INT, b STRING') AS j FROM t)", "a~t.phone b~t.phone", ""},
		{"SELECT inline(arrays_zip(array(id), b)) FROM (SELECT id, array(name) AS b FROM t)", "0~t.id t.name b~t.id t.name", ""},
		{"SELECT inline(transform(array(id), x -> struct(x AS y, 1 AS z))) FROM t", "y~t.id z~t.id", ""},
		// A CTE that nothing reads decides nothing, even one that fails.
		{"WITH c AS (SELECT nosuch FROM t WHERE phone = 'x') SELECT 1", "1~", ""},
		{"EXPLAIN SELECT id FROM t", "", ""},
		{"EXPLAIN ANALYZE SELECT id FROM t WHERE phone = 'x'", "id=t.id", "t.phone"},
		{"DELETE FROM t WHERE phone = 'x'", "", ""},
		{"SHOW TABLES", "", ""},
		{"-- nothing", "", ""},
		// What no sync knows the columns of.
		{"SELECT * FROM information_schema.tables", "*", ""},
		{"SELECT table_name, t.id FROM information_schema.tables, t", "table_name= id=t.id", ""},
		{"SELECT * FROM read_files('/Volumes/a/b/c')", "*", ""},
	} {
		resolved, err := spanOf(t, database, "s", tc.sql)
		if err != nil {
			t.Errorf("%s: %v", tc.sql, err)
			continue
		}
		var results []string
		for _, r := range resolved.Results {
			switch {
			case r.SelectAsterisk:
				results = append(results, r.Name)
			case r.IsPlainField:
				results = append(results, r.Name+"="+columnNames(r.SourceColumns))
			default:
				results = append(results, r.Name+"~"+columnNames(r.SourceColumns))
			}
		}
		if got := strings.Join(results, " "); got != tc.results {
			t.Errorf("%s: results = %q, want %q", tc.sql, got, tc.results)
		}
		if got := columnNames(resolved.PredicateColumns); got != tc.predicates {
			t.Errorf("%s: predicates = %q, want %q", tc.sql, got, tc.predicates)
		}
	}
}

// TestQuerySpansFail holds how a span says that its lineage is not known. None is
// an error, which would refuse the query of a reader that masks nothing.
func TestQuerySpansFail(t *testing.T) {
	database := spanDatabase()
	const notFound, unresolved, function, lookup = "not found", "unresolved", "function", "lookup"
	for _, tc := range []struct{ sql, want, text string }{
		{"SELECT nosuch FROM t", notFound, "nosuch"},
		{"SELECT id FROM t WHERE t.nosuch = 1", notFound, "t.nosuch"},
		{"SELECT nosuch.* FROM t", notFound, "nosuch.*"},
		{"SELECT * FROM t JOIN u USING (name)", notFound, "name"},
		{"SELECT * FROM gone", notFound, "gone"},
		{"SELECT * FROM other.s.t", notFound, "other"},
		{"SELECT * FROM broken", notFound, "gone"},
		{"SELECT * FROM bare", unresolved, "bare"},
		{"SELECT * FROM metric", lookup, "metric"},
		{"SELECT * FROM itself", lookup, "itself"},
		{"SELECT id FROM t UNION SELECT id, phone FROM u", lookup, "different numbers of columns"},
		{"SELECT * FROM gone(1)", function, "gone"},
		{"SELECT s.gone(id) FROM t", function, "s.gone"},
		{"SELECT hushed(id) FROM t", function, "hushed"},
		{"SELECT not_synced()", function, "not_synced"},
		{"SELECT id FROM t WHERE not_synced(id) = 1", function, "not_synced"},
		{"SELECT ai.not_synced(id) FROM t", function, "not_synced"},
		{"SELECT id, explode(not_synced(id)) FROM t", function, "not_synced"},
		{"SELECT again(id) FROM t", function, "again"},
		{"SELECT IDENTIFIER(:f)(id) FROM t", function, "IDENTIFIER(:f)"},
		{"SELECT * FROM named", function, "IDENTIFIER"},
	} {
		resolved, err := spanOf(t, database, "s", tc.sql)
		if resolved == nil || err == nil {
			t.Errorf("%s: %v, want a span that is %s", tc.sql, err, tc.want)
			continue
		}
		got := lookup
		switch {
		case resolved.NotFoundError != nil:
			got = notFound
		case resolved.UnresolvedColumnsError != nil:
			got = unresolved
		case resolved.FunctionNotSupportedError != nil:
			got = function
		default:
		}
		if got != tc.want || !strings.Contains(err.Error(), tc.text) {
			t.Errorf("%s: %s: %v, want %s with %q", tc.sql, got, err, tc.want, tc.text)
		}
		if len(resolved.Results) > 0 {
			t.Errorf("%s: it has results", tc.sql)
		}
	}
}

// TestQuerySpansWithoutCatalog resolves with an empty request, as Bytebase does
// to learn the type of a statement.
func TestQuerySpansWithoutCatalog(t *testing.T) {
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: "SELECT 1"}, {Text: "SELECT * FROM t"}, {Text: "DROP TABLE t"}})
	require.NoError(t, err)
	require.Len(t, spans, 3)
	require.Equal(t, []analysis.QueryType{analysis.Select, analysis.Select, analysis.DDL}, []analysis.QueryType{spans[0].Type, spans[1].Type, spans[2].Type})
	require.NoError(t, spans[0].LookupFailure())
	require.Error(t, spans[1].LookupFailure())

	_, err = Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{}, []analysis.QuerySpanStatement{{Text: "SELECT ("}})
	_, ok := errors.AsType[*analysis.SyntaxError](err)
	require.True(t, ok, "%v", err)
}

// chained returns n generators, each of which reads the one after it.
func chained(n int) string {
	var b strings.Builder
	for i := range n {
		fmt.Fprintf(&b, ", explode(g%d) AS g%d", i+1, i)
	}
	fmt.Fprintf(&b, ", explode(array(1)) AS g%d", n)
	return b.String()
}

// TestQuerySpansOfLargeQueries resolves queries whose trees are deep or wide,
// which must neither overflow the stack nor take more than linear time.
func TestQuerySpansOfLargeQueries(t *testing.T) {
	const n = 9000
	var chain strings.Builder
	for i := range 400 {
		if i > 0 {
			chain.WriteString(", ")
		}
		from := "t"
		if i > 0 {
			from = "c" + strings.Repeat("x", i-1)
		}
		chain.WriteString("c" + strings.Repeat("x", i) + " AS (SELECT a.id, a.phone FROM " + from + " a JOIN " + from + " b ON a.id = b.id)")
	}
	for name, sql := range map[string]string{
		"sum":        "SELECT id" + strings.Repeat(" + id", n*4) + " FROM t",
		"and":        "SELECT id FROM t WHERE id = 1" + strings.Repeat(" AND id = 1", n*4),
		"union":      "SELECT id FROM t" + strings.Repeat(" UNION ALL SELECT id FROM t", n),
		"nested":     "SELECT " + strings.Repeat("(", n) + "id" + strings.Repeat(")", n) + " FROM t",
		"calls":      "SELECT " + strings.Repeat("upper(", n/2) + "id" + strings.Repeat(")", n/2) + " FROM t",
		"between":    "SELECT " + strings.Repeat("(", n/3) + "id" + strings.Repeat(" BETWEEN 1 AND 2)", n/3) + " FROM t",
		"subqueries": strings.Repeat("SELECT id FROM (", n/4) + "SELECT id FROM t" + strings.Repeat(")", n/4),
		"scalars":    strings.Repeat("SELECT (", n/4) + "SELECT 1" + strings.Repeat(")", n/4),
		"pipes":      "FROM t" + strings.Repeat(" |> WHERE id = 1", n),
		"aliases":    "SELECT id AS a" + strings.Repeat(", a + 1 AS b", n/3) + " FROM t",
		"generators": "SELECT id" + chained(n/3) + " FROM t",
		"twice":      "WITH " + chain.String() + " SELECT id FROM c" + strings.Repeat("x", 399),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			resolved, err := spanOf(t, spanDatabase(), "s", sql)
			require.NoError(t, err)
			require.NotEmpty(t, resolved.Results)
		})
	}
}

// TestTableFunctionsAreBuiltin holds the table functions Accesses reads to those
// the warehouse lists.
func TestTableFunctionsAreBuiltin(t *testing.T) {
	names := slices.Concat(slices.Collect(maps.Keys(rowlessFunctions)), slices.Collect(maps.Keys(otherFunctions)), slices.Collect(maps.Keys(generators)),
		slices.Collect(maps.Keys(tableFunctions)), slices.Collect(maps.Keys(fileFunctions)))
	for _, name := range names {
		if !builtins.Has(name) {
			t.Errorf("%s is not listed", name)
		}
	}
}
