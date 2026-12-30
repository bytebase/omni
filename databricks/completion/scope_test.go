package completion

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/databricks/parser"
)

// columnCases hold a caret where a column can come. The statement is a whole one
// once a name is put there.
var columnCases = []string{
	"SELECT ‸ AS x FROM t",
	"SELECT t.‸ AS x FROM t",
	"SELECT x.‸ AS x FROM t x",
	"SELECT t.‸ AS x FROM t x",
	"SELECT omni_completion.t.‸ AS x FROM t",
	"SELECT workspace.omni_completion.t.‸ AS x FROM t",
	"SELECT omni_completion.x.‸ AS x FROM t AS x",
	"SELECT u.‸ AS x FROM t, u",
	"SELECT 1 AS k, k + 1 AS l, ‸ AS x FROM t",
	"SELECT ‸ AS x, 1 AS later FROM t",
	"SELECT 1 AS k FROM t WHERE ‸ IS NOT NULL",
	"SELECT a AS k, count(*) AS n FROM t GROUP BY ‸",
	"SELECT a AS k, count(*) AS n FROM t GROUP BY a HAVING max(‸) IS NOT NULL",
	"SELECT a AS k FROM t QUALIFY row_number() OVER (ORDER BY a) = 1 AND ‸ IS NOT NULL",
	"SELECT a AS k FROM t ORDER BY ‸",
	"SELECT a AS k FROM t SORT BY ‸",
	"SELECT a AS k FROM t DISTRIBUTE BY ‸",
	"SELECT a AS k FROM t CLUSTER BY ‸",
	"SELECT sum(a) OVER (PARTITION BY ‸) AS x FROM t",
	"SELECT 1 AS x FROM t JOIN u ON ‸ IS NOT NULL",
	"SELECT 1 AS x FROM t JOIN u ON t.a = u.a JOIN v ON ‸ IS NOT NULL",
	"SELECT 1 AS x FROM t JOIN u ON ‸ IS NOT NULL JOIN v ON true",
	"SELECT 1 AS x FROM t LEFT SEMI JOIN u ON ‸ IS NOT NULL",
	"SELECT ‸ AS x FROM t LEFT SEMI JOIN u ON t.a = u.a",
	"SELECT ‸ AS x FROM t LEFT ANTI JOIN u ON t.a = u.a",
	"SELECT ‸ AS x FROM t NATURAL JOIN u",
	"SELECT 1 AS x FROM t JOIN u USING (‸)",
	"SELECT * EXCEPT (‸) FROM v",
	"SELECT * EXCEPT (‸) FROM (SELECT 1 AS p, 2 AS q)",
	"SELECT ‸ AS x FROM (SELECT a AS k, c FROM u)",
	"SELECT s.‸ AS x FROM (SELECT a AS k, c FROM u) s",
	"SELECT s.‸ AS x FROM (SELECT * FROM u) AS s(p, q, r)",
	"SELECT s.‸ AS x FROM (SELECT *, 1 AS one FROM v) s",
	"SELECT ‸ AS x FROM (SELECT u.* EXCEPT (c), t.b FROM t, u)",
	"SELECT 1 AS x FROM t, (SELECT ‸ AS y FROM u) s",
	"SELECT 1 AS x FROM t, LATERAL (SELECT ‸ AS y FROM u) s",
	"SELECT (SELECT max(‸) FROM u) AS x FROM t",
	"SELECT 1 AS x FROM t WHERE EXISTS (SELECT 1 FROM u WHERE ‸ IS NOT NULL)",
	"SELECT 1 AS x FROM t WHERE a IN (SELECT ‸ FROM v)",
	"SELECT 1 AS x FROM t WHERE EXISTS (SELECT 1 FROM (SELECT ‸ AS y FROM u))",
	"SELECT 1 AS x FROM t WHERE EXISTS (SELECT 1 FROM u WHERE EXISTS (SELECT 1 FROM v WHERE ‸ IS NOT NULL))",
	"SELECT 1 AS x FROM t WHERE EXISTS (WITH w AS (SELECT ‸ AS y) SELECT 1 FROM w)",
	"WITH w AS (SELECT a AS k, b FROM t) SELECT ‸ AS x FROM w",
	"WITH w(p, q) AS (SELECT a, b FROM t) SELECT w.‸ AS x FROM w",
	"WITH w AS (SELECT a AS k FROM t), z AS (SELECT ‸ AS y FROM w) SELECT 1 AS x FROM z",
	"WITH t AS (SELECT 1 AS own) SELECT ‸ AS x FROM t",
	"WITH w AS (SELECT 1 AS k) SELECT (WITH w AS (SELECT 2 AS inner_k) SELECT ‸ FROM w) AS x",
	"WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT ‸ + 1 FROM r WHERE n < 3) SELECT 1 AS x FROM r",
	"WITH RECURSIVE r AS (SELECT 1 AS n UNION ALL SELECT n + 1 FROM r WHERE n < 3) SELECT ‸ AS x FROM r",
	"SELECT a AS k FROM t UNION ALL SELECT ‸ FROM u",
	"SELECT a AS k FROM t UNION ALL SELECT a FROM u ORDER BY ‸",
	"(SELECT a AS k FROM t) ORDER BY ‸",
	"SELECT ‸ AS x FROM VALUES (1, 2), (3, 4)",
	"SELECT ‸ AS x FROM VALUES (1, 2), (3, 4) AS w(p, q)",
	"SELECT w.‸ AS x FROM (VALUES 1, 2) AS w(p)",
	"SELECT ‸ AS x FROM t LATERAL VIEW explode(arr) e AS item",
	"SELECT ‸ AS x FROM t LATERAL VIEW explode(arr) e",
	"SELECT 1 AS x FROM t LATERAL VIEW explode(array(‸)) e AS item",
	"SELECT ‸ AS x FROM t, LATERAL explode(arr) AS e(item)",
	"SELECT 1 AS x FROM t, LATERAL explode(array(‸))",
	"SELECT ‸ AS x FROM range(3)",
	"SELECT ‸ AS x FROM posexplode(array(1))",
	"SELECT ‸ AS x FROM variant_explode(parse_json('[1]'))",
	"SELECT ‸ AS x FROM sql_keywords()",
	"SELECT ‸ AS x FROM tf(1)",
	"SELECT z.‸ AS x FROM tf(1) z",
	"SELECT ‸ AS x FROM t TABLESAMPLE (10 PERCENT)",
	"SELECT x.‸ AS y FROM t VERSION AS OF 0 AS x",
	"SELECT ‸ AS x FROM u PIVOT (sum(`order`) FOR a IN (1 AS one, 2 AS two))",
	"SELECT ‸ AS x FROM u UNPIVOT (val FOR col IN (a, `order`))",
	"SELECT ‸ AS x FROM (t JOIN u ON t.a = u.a)",
	"SELECT transform(arr, e -> e + ‸) AS x FROM t",
	"SELECT aggregate(arr, 0, (acc, e) -> acc + ‸) AS x FROM t",
	"SELECT transform(arr, e -> e), ‸ AS x FROM t",
	"SELECT s.‸ AS x FROM t JOIN (SELECT a AS k FROM u) s ON true",
	"SELECT CASE WHEN a = 1 THEN ‸ ELSE NULL END AS x FROM t",
	"SELECT extract(DAY FROM ‸) AS x FROM t",
	"SELECT cast(‸ AS STRING) AS x FROM t",
	"SELECT sum(1) OVER w AS x FROM t WINDOW w AS (PARTITION BY ‸)",
	"FROM t SELECT ‸ AS x",
	"FROM t |> SELECT ‸ AS x",
	"FROM t |> SELECT a AS k |> WHERE ‸ IS NOT NULL",
	"FROM t |> SELECT t.a AS k |> SELECT t.‸ AS x",
	"FROM t |> WHERE a = 1 |> SELECT t.‸ AS x",
	"FROM t |> EXTEND a + 1 AS e |> SELECT ‸ AS x",
	"FROM t |> EXTEND ‸ AS e",
	"FROM t |> SET a = ‸ |> SELECT 1 AS x",
	"FROM t |> SET ‸ = NULL |> SELECT 1 AS x",
	"FROM t |> DROP ‸ |> SELECT 1 AS x",
	"FROM t |> DROP a |> SELECT ‸ AS x",
	"FROM t |> AS z |> SELECT z.‸ AS x",
	"FROM t |> AS z |> SELECT t.‸ AS x",
	"FROM t |> AGGREGATE count(‸) AS n",
	"FROM t |> AGGREGATE count(*) AS n GROUP BY ‸",
	"FROM t |> AGGREGATE count(*) AS n GROUP BY a AS g |> SELECT ‸ AS x",
	"FROM t |> JOIN u ON ‸ IS NOT NULL |> SELECT 1 AS x",
	"FROM t |> JOIN u USING (‸) |> SELECT 1 AS x",
	"FROM t |> JOIN u ON true |> SELECT ‸ AS x",
	"FROM t |> LEFT SEMI JOIN u ON true |> SELECT ‸ AS x",
	"FROM t |> ORDER BY ‸ |> SELECT 1 AS x",
	"FROM u |> PIVOT (sum(`order`) FOR a IN (1 AS one, 2 AS two)) |> SELECT ‸ AS x",
	"FROM t |> SELECT a |> UNION ALL (SELECT ‸ FROM u)",
	"UPDATE t SET ‸ = NULL",
	"UPDATE t SET a = 1, ‸ = NULL",
	"UPDATE t SET b = ‸",
	"UPDATE t SET b = 'x' WHERE ‸ IS NOT NULL",
	"UPDATE t AS k SET b = 'x' WHERE k.‸ IS NOT NULL",
	"DELETE FROM t WHERE ‸ IS NOT NULL",
	"DELETE FROM t WHERE EXISTS (SELECT 1 FROM u WHERE ‸ IS NOT NULL)",
	"INSERT INTO t (‸) SELECT NULL",
	"INSERT INTO t (b) SELECT ‸ FROM u",
	"INSERT INTO u REPLACE WHERE ‸ IS NOT NULL SELECT * FROM u",
	"MERGE INTO t USING u ON ‸ IS NOT NULL WHEN MATCHED THEN DELETE",
	"MERGE INTO t AS k USING (SELECT a AS sa FROM u) AS s ON k.a = s.‸ WHEN MATCHED THEN DELETE",
	"MERGE INTO t USING u ON t.a = u.a WHEN MATCHED AND ‸ IS NOT NULL THEN DELETE",
	"MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN UPDATE SET ‸ = NULL",
	"MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN UPDATE SET b = ‸",
	"MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT (‸) VALUES (NULL)",
	"MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT (b) VALUES (‸)",
	"MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED AND ‸ IS NOT NULL THEN INSERT (a) VALUES (1)",
	"MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED BY SOURCE AND ‸ IS NOT NULL THEN DELETE",
}

// relationCases hold a caret where a table can come.
var relationCases = []string{
	"SELECT 1 AS x FROM ‸",
	"SELECT 1 AS x FROM t, ‸",
	"SELECT 1 AS x FROM t CROSS JOIN ‸",
	"SELECT 1 AS x FROM omni_completion.‸",
	"SELECT 1 AS x FROM workspace.omni_completion.‸",
	"SELECT 1 AS x FROM (SELECT * FROM ‸)",
	"WITH w AS (SELECT 1 AS k) SELECT 1 AS x FROM ‸",
	"WITH w AS (SELECT 1 AS k FROM ‸), z AS (SELECT 1 AS k) SELECT 1 AS x FROM w",
	"WITH w AS (SELECT 1 AS k), z AS (SELECT 1 AS k FROM ‸) SELECT 1 AS x FROM z",
	"WITH w AS (SELECT 1 AS k) SELECT (SELECT max(1) FROM ‸) AS x",
	"SELECT (WITH w AS (SELECT 1 AS k) SELECT max(k) FROM w) AS x FROM ‸",
	"FROM ‸ |> SELECT 1 AS x",
	"FROM t |> CROSS JOIN ‸ |> SELECT 1 AS x",
	"DELETE FROM ‸ WHERE false",
	"INSERT INTO ‸ SELECT * FROM t WHERE false",
	"MERGE INTO t USING ‸ ON false WHEN MATCHED THEN DELETE",
	"WITH w AS (SELECT 1 AS k) INSERT INTO t (a) SELECT 1 FROM ‸",
	"DESCRIBE TABLE ‸",
}

// TestScopeMatchesTheServer holds the columns and relations offered at a caret to
// the ones the warehouse resolves there: it puts each name of the fixture and of
// the statement at the caret and asks whether the name is found.
func TestScopeMatchesTheServer(t *testing.T) {
	s := openServer(t, "default")
	exec := func(statement string) {
		_, err := s.run(statement)
		require.NoError(t, err, statement)
	}
	exec("DROP SCHEMA IF EXISTS " + fixtureSchema + " CASCADE")
	exec("CREATE SCHEMA " + fixtureSchema)
	t.Cleanup(func() { exec("DROP SCHEMA " + fixtureSchema + " CASCADE") })
	s.schema = fixtureSchema
	for _, ddl := range fixtureDDL {
		exec(ddl)
	}

	type probe struct {
		sql, name string
		offered   bool
	}
	var probes []probe
	add := func(cases []string, types ...analysis.CandidateType) {
		for _, sql := range cases {
			offered := texts(completeAt(t, fixtureRequest(), sql), types...)
			for _, name := range namesOf(sql) {
				probes = append(probes, probe{sql, name, slices.Contains(offered, name)})
			}
		}
	}
	add(columnCases, analysis.CandidateColumn)
	add(relationCases, analysis.CandidateTable, analysis.CandidateView, analysis.CandidateMaterializedView)

	statements := make([]string, len(probes))
	for i, p := range probes {
		statements[i] = strings.Replace(p.sql, "‸", p.name, 1)
		if first, _, _ := strings.Cut(p.sql, " "); slices.Contains([]string{"SELECT", "FROM", "WITH", "(SELECT"}, first) && !strings.Contains(p.sql, "INSERT") {
			statements[i] = "CREATE OR REPLACE TEMPORARY VIEW omni_probe AS " + statements[i]
		}
	}
	for i, condition := range ask(t, fixtureSchema, statements) {
		p := probes[i]
		if found := !notFound(condition); found != p.offered {
			t.Errorf("%s\n\t%s offered: %t, the warehouse says %q", p.sql, p.name, p.offered, condition)
		}
	}
}

// notFound reports whether an error condition says that a name names nothing.
func notFound(condition string) bool {
	return strings.HasPrefix(condition, "UNRESOLVED_") || strings.HasPrefix(condition, "TABLE_OR_VIEW_NOT_FOUND") || condition == "DELTA_MERGE_UNRESOLVED_EXPRESSION"
}

// namesOf returns, as SQL, the names to try at the caret of a statement: one or
// two columns of each relation of the fixture, the ones the statement spells and
// the built-in ones, and a name of nothing.
func namesOf(sql string) []string {
	names := map[string]bool{}
	for _, name := range []string{"a", "`Mixed Case`", "`order`", "va", "t", "u", "col1", "col", "pos", "nothing"} {
		names[name] = true
	}
	toks, _ := parser.Tokenize(strings.Replace(sql, "‸", " ", 1))
	for i, tok := range toks {
		if tok.Kind == parser.TokIdent && toks[i+1].Kind != parser.TokLParen && toks[i+1].Kind != parser.TokDot {
			names[tok.Text] = true
		}
	}
	return slices.Sorted(maps.Keys(names))
}
