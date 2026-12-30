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
	"SELECT ‸ AS x FROM t FULL OUTER JOIN u ON t.a = u.a",
	"SELECT ‸ AS x FROM t RIGHT JOIN u USING (a)",
	"SELECT t.‸ AS x FROM t JOIN u USING (a)",
	"SELECT 1 AS x FROM t JOIN u USING (a) JOIN v ON ‸ IS NOT NULL",
	"SELECT ‸ AS x FROM t AS k JOIN t AS l ON k.a = l.a",
	"SELECT l.‸ AS x FROM t AS k JOIN u AS l ON k.a = l.a",
	"SELECT 1 AS x FROM t JOIN LATERAL (SELECT ‸ AS y FROM u) s",
	"SELECT 1 AS x FROM t, LATERAL (SELECT 1 AS y FROM u WHERE ‸ IS NOT NULL) s",
	"SELECT ‸ AS x FROM t, LATERAL (SELECT c AS y FROM u) s",
	"SELECT ‸ AS x FROM (SELECT a AS k FROM t UNION ALL SELECT a FROM u)",
	"SELECT ‸ AS x FROM (SELECT a AS k FROM t EXCEPT SELECT a FROM u) s",
	"SELECT ‸ AS x FROM (WITH w AS (SELECT a AS k FROM t) SELECT * FROM w)",
	"SELECT ‸ AS x FROM (SELECT DISTINCT a, b AS k FROM t)",
	"SELECT ‸ AS x FROM (FROM t |> EXTEND a + 1 AS e)",
	"SELECT ‸ AS x FROM (TABLE u)",
	"SELECT ‸ AS x FROM (SELECT 1 AS one FROM t) JOIN (SELECT 2 AS two) ON true",
	"SELECT ‸ AS x FROM t WHERE a IN (SELECT a FROM u)",
	"SELECT a AS k, count(*) AS n FROM t GROUP BY GROUPING SETS ((‸), ())",
	"SELECT a AS k, count(*) AS n FROM t GROUP BY ROLLUP (‸)",
	"SELECT a AS k, count(*) AS n FROM t GROUP BY a ORDER BY max(‸)",
	"SELECT a AS k, sum(a) FILTER (WHERE ‸ IS NOT NULL) AS s FROM t GROUP BY a",
	"SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY ‸) AS x FROM t",
	"SELECT 1 AS k, (SELECT ‸) AS x FROM t",
	"SELECT 1 AS k, (SELECT max(1) FROM u WHERE ‸ IS NOT NULL) AS x FROM t",
	"SELECT 1 AS k, 2 AS k2 FROM t ORDER BY k, ‸",
	"SELECT a AS k FROM t WHERE a = 1 ORDER BY abs(‸)",
	"SELECT a AS k FROM t ORDER BY (SELECT max(‸) FROM u)",
	"SELECT 1 AS x FROM t WHERE a BETWEEN 1 AND ‸",
	"SELECT 1 AS x FROM t WHERE a IN (1, ‸)",
	"SELECT named_struct('f', ‸) AS x FROM t",
	"SELECT arr[‸] AS x FROM t",
	"SELECT array(1)[0] + ‸ AS x FROM t",
	"SELECT filter(arr, e -> exists(arr, i -> i = ‸)) AS x FROM t",
	"SELECT 1 AS x FROM t WHERE exists(arr, e -> e = ‸)",
	"SELECT z.‸ AS x FROM t VERSION AS OF 1 AS z JOIN u ON true",
	"SELECT ‸ AS x FROM t LATERAL VIEW posexplode(arr) e AS p, item",
	"SELECT e.‸ AS x FROM t LATERAL VIEW OUTER explode(arr) e AS item",
	"SELECT ‸ AS x FROM t LATERAL VIEW explode(arr) e AS item LATERAL VIEW explode(array(item)) g AS item2",
	"SELECT ‸ AS x FROM u UNPIVOT INCLUDE NULLS (val FOR name IN (a AS first, `order` AS second))",
	"SELECT ‸ AS x FROM u PIVOT (sum(`order`) AS s, max(`order`) AS m FOR a IN (1 AS one, 2 AS two))",
	"SELECT one_s, ‸ AS x FROM u PIVOT (sum(`order`) AS s, max(`order`) AS m FOR a IN (1 AS one, 2 AS two))",
	"SELECT one AS k, ‸ AS x FROM u PIVOT (sum(`order`) AS s FOR a IN (1 AS one, 2 AS two))",
	"SELECT ‸ AS x FROM u PIVOT (sum(a) FOR (c, `order`) IN (('x', 1) AS one))",
	"SELECT inline(array(struct(1, 2))) AS (p, q), 1 AS x FROM t ORDER BY ‸",
	"SELECT ‸ AS x FROM (SELECT inline(array(struct(1, 2))) AS (p, q) FROM t)",
	"SELECT ‸ AS x FROM u AS z PIVOT (sum(`order`) FOR a IN (1 AS one))",
	"SELECT z.‸ AS x FROM u AS z PIVOT (sum(`order`) FOR a IN (1 AS one))",
	"SELECT 1 AS x FROM u AS z PIVOT (sum(‸) FOR a IN (1 AS one))",
	"SELECT ‸ AS x FROM (SELECT a, `order` FROM u) AS z UNPIVOT (val FOR name IN (a, `order`))",
	"SELECT ‸ AS x FROM u UNPIVOT ((val, val2) FOR name IN ((a, `order`)))",
	"SELECT ‸ AS x FROM (SELECT a, `order`, 1 AS k FROM u) UNPIVOT (val FOR name IN (a AS k, `order` k2))",
	"SELECT ‸ AS x FROM (SELECT a, `order`, 1 AS k, 2 AS l FROM u) PIVOT (sum(`order`) AS k FOR a IN (1 AS one, 2 two))",
	"SELECT ‸ AS x FROM (SELECT a, `order`, 1 AS z FROM u) AS z PIVOT (sum(z.`order`) FOR a IN (1 AS one))",
	"FROM t |> SELECT a AS k GROUP BY a |> SELECT ‸ AS x",
	"FROM t |> SELECT max(a) AS k GROUP BY ‸",
	"FROM t |> SELECT 1 AS k, b GROUP BY ‸, b",
	"SELECT ‸ AS x FROM (FROM t |> SELECT b, count(*) AS n GROUP BY b)",
	"SELECT ‸ AS x FROM nested(1)",
	"WITH qualify AS (SELECT 1 AS k) SELECT ‸ AS x FROM qualify AS q",
	"WITH offset AS (SELECT 1 AS k) SELECT ‸ AS x FROM t JOIN offset ON true",
	"SELECT ‸ AS x FROM (SELECT qualify, limit AS l, offset FROM (SELECT 1 AS qualify, 2 AS limit, 3 AS offset)) q",
	"SELECT ‸ AS x FROM t WHERE left(b, 1) = 'x' LIMIT 1 OFFSET 0",
	"SELECT ‸ AS key FROM explode(map('k', 1))",
	"SELECT ‸ AS key FROM (SELECT posexplode(map('k', 1)))",
	"SELECT ‸ AS key FROM (SELECT map(1, 2) AS m) LATERAL VIEW explode(m) e",
	"SELECT ‸ AS key FROM explode(CAST(NULL AS MAP<INT, INT>))",
	"SELECT ‸ AS x FROM nested(1) n, LATERAL explode(n.payload.y)",
	"SELECT ‸ AS x FROM (SELECT * EXCEPT (s.f) FROM (SELECT named_struct('f', 1, 'g', 2) AS s, 3 AS k))",
	"WITH q AS (SELECT 1 AS begin, 2 AS k) SELECT begin FROM q ORDER BY ‸",
	"WITH q AS (SELECT 1 AS k) SELECT k begin FROM q ORDER BY ‸",
	"FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) AS y |> BIN BY (RANGE a TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (c)) |> SELECT ‸ AS x",
	"FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) AS y |> BIN BY (RANGE a TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (c) BIN_START AS k BIN_DISTRIBUTE_RATIO AS r) |> SELECT ‸ AS x",
	"FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) AS y |> BIN BY (RANGE a TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (c)) |> SELECT y.‸ AS x",
	"FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) AS y |> BIN BY (RANGE a TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (c)) AS z |> SELECT z.‸ AS x",
	"FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) AS y |> BIN BY (RANGE a TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (c)) AS z |> SELECT y.‸ AS x",
	"FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) AS y |> BIN BY (RANGE ‸ TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (c)) |> SELECT 1",
	"FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) AS y |> BIN BY (RANGE a TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (‸)) |> SELECT 1",
	"SELECT ‸ AS x FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) BIN BY (RANGE a TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (c) BIN_END AS k)",
	"SELECT y.‸ AS x FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) AS y BIN BY (RANGE a TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (c))",
	"SELECT z.‸ AS x FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) AS y BIN BY (RANGE a TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (c)) AS z",
	"SELECT ‸ AS x FROM (SELECT * FROM (SELECT TIMESTAMP'2024-01-01' AS a, TIMESTAMP'2024-01-02' AS b, 5D AS c, 6D AS d) BIN BY (RANGE a TO b BIN WIDTH INTERVAL '6' HOUR DISTRIBUTE UNIFORM (c))) q",
	"SELECT ‸ AS x FROM (SELECT * EXCEPT (z.a, z.b) FROM t AS z)",
	"CREATE OR REPLACE FUNCTION g1(p INT) RETURNS TABLE (x STRING) RETURN SELECT ‸ AS x",
	"CREATE OR REPLACE FUNCTION g2(p INT) RETURNS TABLE (x STRING) RETURN SELECT ‸ AS x FROM t",
	"CREATE OR REPLACE FUNCTION g3(p INT) RETURNS TABLE (x STRING) RETURN SELECT 'x' AS x FROM t WHERE a IN (SELECT ‸ FROM u)",
	"CREATE OR REPLACE FUNCTION g4(p INT) RETURNS STRING RETURN (SELECT max(‸) FROM t)",
	"(SELECT 1 AS k) ORDER BY ‸",
	"(SELECT a AS k FROM t UNION ALL SELECT a FROM u) ORDER BY ‸",
	"(SELECT a AS k FROM t) UNION ALL SELECT ‸ FROM u",
	"SELECT 1 AS x FROM ((SELECT a AS k FROM t) ORDER BY ‸)",
	"INSERT INTO t AS z REPLACE ON z.‸ <=> s.a (SELECT * FROM t WHERE false) AS s",
	"INSERT INTO t AS z REPLACE ON z.a <=> s.‸ (SELECT * FROM t WHERE false) AS s",
	"INSERT INTO t AS z REPLACE ON t.‸ <=> 1 (SELECT * FROM t WHERE false) AS s",
	"SELECT ‸ AS x FROM (SELECT explode(arr) FROM t)",
	"SELECT ‸ AS x FROM (SELECT t.* FROM t, u)",
	"SELECT ‸ AS x FROM (SELECT count(*), max(a) AS m FROM t)",
	"SELECT ‸ AS x FROM (VALUES (1, 'x') AS w(p, q))",
	"SELECT ‸ AS x FROM explode(array(1)) AS w(item)",
	"SELECT ‸ AS x FROM explode_outer(array(1))",
	"SELECT ‸ AS x FROM inline(array(struct(1, 2)))",
	"SELECT ‸ AS x FROM stack(2, 1, 2, 3, 4)",
	"SELECT ‸ AS x FROM json_tuple('{}', 'a', 'b')",
	"WITH w AS (SELECT 1 AS k), z AS (SELECT * FROM w) SELECT ‸ AS x FROM z JOIN w ON true",
	"WITH w AS (WITH i AS (SELECT 1 AS k) SELECT k AS m FROM i) SELECT ‸ AS x FROM w",
	"FROM t |> EXTEND 1 AS k, ‸ AS l",
	"FROM t |> SELECT a, b |> EXTEND a AS k |> DROP a |> WHERE ‸ IS NOT NULL",
	"FROM t |> SET a = 2 |> SELECT ‸ AS x",
	"FROM t |> AGGREGATE sum(a) AS s, count(*) AS n GROUP BY b |> ORDER BY ‸",
	"FROM t |> AGGREGATE sum(a) AS s |> SELECT ‸ AS x",
	"FROM t AS k |> JOIN u AS l ON k.a = l.a |> SELECT l.‸ AS x",
	"FROM t |> JOIN u ON t.a = u.a |> WHERE u.‸ IS NOT NULL",
	"FROM t |> SELECT a AS k |> AS z |> JOIN u ON z.‸ IS NOT NULL",
	"FROM u |> UNPIVOT (val FOR name IN (a, `order`)) |> SELECT ‸ AS x",
	"FROM t |> SELECT a AS k |> UNION ALL (SELECT 1) |> SELECT ‸ AS x",
	"SELECT a AS k FROM t |> WHERE ‸ IS NOT NULL",
	"UPDATE t SET a = (SELECT max(‸) FROM u) WHERE false",
	"UPDATE t SET b = 'x' WHERE a IN (SELECT ‸ FROM u)",
	"DELETE FROM t AS k WHERE k.‸ IS NOT NULL",
	"INSERT INTO t (a, ‸) SELECT NULL, NULL",
	"INSERT INTO t (a) VALUES (‸)",
	"INSERT INTO t BY NAME SELECT ‸ AS a FROM u",
	"INSERT INTO u REPLACE USING (‸) SELECT * FROM u WHERE false",
	"WITH w AS (SELECT 1 AS k) INSERT INTO t (a) SELECT ‸ FROM w",
	"MERGE INTO t AS k USING u AS s ON k.a = s.a WHEN MATCHED THEN UPDATE SET b = s.‸",
	"MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN UPDATE SET a = 1, ‸ = NULL",
	"MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED BY SOURCE THEN UPDATE SET b = ‸",
	"MERGE INTO t USING (SELECT a AS sa, c FROM u) ON a = sa WHEN NOT MATCHED THEN INSERT (a) VALUES (‸)",
	"COMMENT ON COLUMN t.‸ IS 'x'",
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
	"DESCRIBE EXTENDED ‸",
	"SHOW COLUMNS IN ‸",
	"SHOW TBLPROPERTIES ‸",
	"SHOW CREATE TABLE ‸",
	"TABLE ‸",
	"SELECT 1 AS x FROM t WHERE EXISTS (TABLE ‸)",
	"SELECT 1 AS x FROM t LEFT JOIN (u JOIN ‸ ON true) ON true",
	"SELECT 1 AS x FROM t WHERE a IN (SELECT 1 FROM ‸)",
	"WITH w AS (SELECT 1 AS k) SELECT 1 AS x FROM t JOIN ‸ ON true",
	"WITH w AS (WITH z AS (SELECT 1 AS k) SELECT 1 AS k FROM ‸) SELECT 1 AS x FROM w",
	"WITH w AS (WITH z AS (SELECT 1 AS k) SELECT * FROM z) SELECT 1 AS x FROM ‸",
	"WITH RECURSIVE r AS (SELECT 1 AS n UNION ALL SELECT 1 FROM ‸ WHERE false) SELECT 1 AS x FROM r",
	"SELECT 1 AS x FROM t UNION ALL SELECT 1 FROM ‸",
	"FROM t |> UNION ALL (SELECT * FROM ‸)",
	"UPDATE t SET a = (SELECT max(1) FROM ‸) WHERE false",
	"UPDATE ‸ SET a = 1 WHERE false",
	"INSERT INTO t (a) TABLE ‸",
	"INSERT INTO u TABLE ‸",
}

// callCases hold a caret where completion offers functions, or none, and a call
// to put there.
var callCases = []struct{ sql, call string }{
	{"SELECT 1 AS x FROM t LIMIT ‸", "abs(1)"},
	{"SELECT 1 AS x FROM t LIMIT 1 + ‸", "abs(1)"},
	{"SELECT 1 AS x FROM t LIMIT 1 OFFSET ‸", "abs(1)"},
	{"FROM t |> LIMIT ‸", "abs(1)"},
	{"SELECT 1 AS x FROM t TABLESAMPLE (‸ ROWS)", "abs(1)"},
	{"SELECT 1 AS x FROM t TIMESTAMP AS OF ‸", "current_timestamp()"},
	{"SELECT 1 AS x FROM t VERSION AS OF ‸", "abs(1)"},
	{"CREATE FUNCTION f1(x INT DEFAULT ‸) RETURNS INT RETURN x", "abs(1)"},
	{"CREATE TABLE n1 (a INT DEFAULT ‸) TBLPROPERTIES ('delta.feature.allowColumnDefaults' = 'supported')", "abs(1)"},
	{"CREATE TABLE n2 (a INT, b INT GENERATED ALWAYS AS (‸))", "abs(a)"},
	{"CREATE TABLE n3 (a INT) OPTIONS ('a' = ‸)", "concat('a')"},
	{"CREATE TABLE n4 (a INT) TBLPROPERTIES ('a' = ‸)", "concat('a')"},
	{"CREATE TABLE n5 (a INT) COMMENT ‸", "concat('a')"},
	{"SHOW TABLES LIKE ‸", "concat('a')"},
	{"COMMENT ON TABLE t IS ‸", "concat('a')"},
}

// scopeGaps are the names completion misses, or offers where none is found.
var scopeGaps = map[string]string{
	// Its columns depend on the type of the argument.
	"SELECT ‸ AS x FROM inline(array(struct(1, 2)))": "col1",
	// The type of a struct's field is not read.
	"SELECT ‸ AS x FROM nested(1) n, LATERAL explode(n.payload.y)": "col",
	// A subquery of ORDER BY reads what the query returns, not its tables.
	"SELECT a AS k FROM t ORDER BY (SELECT max(‸) FROM u)": "`Mixed Case`",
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

	for _, c := range callCases {
		name, _, _ := strings.Cut(c.call, "(")
		offered := texts(completeAt(t, fixtureRequest(), c.sql), analysis.CandidateFunction)
		probes = append(probes, probe{c.sql, c.call, slices.Contains(offered, name+"()")})
	}
	statements := make([]string, len(probes))
	for i, p := range probes {
		statements[i] = strings.Replace(p.sql, "‸", p.name, 1)
		if first, _, _ := strings.Cut(p.sql, " "); slices.Contains([]string{"SELECT", "FROM", "WITH", "(SELECT"}, first) && !strings.Contains(p.sql, "INSERT") {
			statements[i] = "CREATE OR REPLACE TEMPORARY VIEW omni_probe AS " + statements[i]
		}
	}
	for i, condition := range ask(t, fixtureSchema, statements) {
		p := probes[i]
		if found := !notFound(condition); found != p.offered && scopeGaps[p.sql] != p.name {
			t.Errorf("%s\n\t%s offered: %t, the warehouse says %q", p.sql, p.name, p.offered, condition)
		} else if found == p.offered && scopeGaps[p.sql] == p.name {
			t.Errorf("%s\n\t%s is no longer a gap", p.sql, p.name)
		}
	}
}

// notFound reports whether an error condition says that a name names nothing
// that can be used there, or that a call does not fit.
func notFound(condition string) bool {
	return strings.HasPrefix(condition, "UNRESOLVED_") || strings.HasPrefix(condition, "TABLE_OR_VIEW_NOT_FOUND") ||
		strings.HasPrefix(condition, "UNSUPPORTED_SUBQUERY_EXPRESSION_CATEGORY") || condition == "DELTA_MERGE_UNRESOLVED_EXPRESSION" || condition == "DELTA_INSERT_REPLACE_ON_UNRESOLVED_COLUMNS_IN_CONDITION" ||
		condition == "PARSE_SYNTAX_ERROR" || condition == "ONLY_SECRET_FUNCTION_SUPPORTED_HERE"
}

// namesOf returns, as SQL, the names to try at the caret of a statement: one or
// two columns of each relation of the fixture, the ones the statement spells and
// the built-in ones, and a name of nothing.
func namesOf(sql string) []string {
	names := map[string]bool{}
	for _, name := range []string{"a", "`Mixed Case`", "`order`", "va", "t", "u", "col1", "col", "pos", "nothing"} {
		names[name] = true
	}
	if strings.Contains(sql, "BIN BY") {
		names["bin_start"], names["bin_end"], names["bin_distribute_ratio"] = true, true, true
	}
	if strings.Contains(sql, "nested(") {
		names["payload"], names["id"], names["y"] = true, true, true
	}
	toks, _ := parser.Tokenize(strings.Replace(sql, "‸", " ", 1))
	for i, tok := range toks {
		if tok.Kind == parser.TokIdent && toks[i+1].Kind != parser.TokLParen && toks[i+1].Kind != parser.TokDot {
			names[tok.Text] = true
		}
	}
	return slices.Sorted(maps.Keys(names))
}
