package analysis

import (
	"slices"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

// predicateFixture is the schema APP the predicate cases read: the tables of
// mysql/analysis's predicate corpus, and a view with a condition of its own.
func predicateFixture() []*metadatapb.DatabaseSchemaMetadata {
	table := func(name string, columns ...string) *metadatapb.TableMetadata {
		t := &metadatapb.TableMetadata{Name: name}
		for _, column := range columns {
			t.Columns = append(t.Columns, &metadatapb.ColumnMetadata{Name: column})
		}
		return t
	}
	return []*metadatapb.DatabaseSchemaMetadata{{
		Name: "APP",
		Schemas: []*metadatapb.SchemaMetadata{{
			Name: "",
			Tables: []*metadatapb.TableMetadata{
				table("T", "A", "B", "C"),
				table("T1", "A", "B", "C"),
				table("U", "B", "C"),
				table("J", "ID", "DOC"),
			},
			Views: []*metadatapb.ViewMetadata{{Name: "V", Definition: "SELECT a, b AS vb FROM t WHERE c > 0"}},
		}},
	}}
}

func predicateSpan(t *testing.T, statement string) *analysis.ResolvedSpan {
	t.Helper()
	span, err := ResolveQuerySpan(statement, ResolveOptions{
		Instance:        corpusInstanceIDA,
		DefaultDatabase: "APP",
		Catalog:         corpusCatalog(predicateFixture()),
	})
	require.NoError(t, err)
	require.NotNil(t, span)
	return span
}

// predicateColumnNames returns the TABLE.COLUMN names in columns, sorted,
// skipping table-level entries.
func predicateColumnNames(columns analysis.ColumnSet) []string {
	names := []string{}
	for column := range columns {
		if column.Column != "" {
			names = append(names, column.Table+"."+column.Column)
		}
	}
	slices.Sort(names)
	return names
}

func TestQuerySpanPredicateColumns(t *testing.T) {
	cases := []struct {
		name      string
		statement string
		want      []string
	}{
		// WHERE.
		{"where column", "SELECT a FROM t WHERE b = 1", []string{"T.B"}},
		{"where function", "SELECT a FROM t WHERE ascii(substr(c, 1, 1)) > 70", []string{"T.C"}},
		{"where row comparison", "SELECT a FROM t WHERE (b, c) IN ((1, 2))", []string{"T.B", "T.C"}},
		{"where between in like", "SELECT a FROM t WHERE b BETWEEN 1 AND c AND a IN (1, 2) AND c LIKE '1%'", []string{"T.A", "T.B", "T.C"}},
		{"where case cast", "SELECT 1 FROM t WHERE CASE WHEN b > 1 THEN CAST(c AS VARCHAR2(10)) ELSE 'x' END = '1'", []string{"T.B", "T.C"}},
		{"where decode nvl", "SELECT a FROM t WHERE DECODE(b, 1, 'x', NVL(c, 'y')) = 'x'", []string{"T.B", "T.C"}},
		{"where is null", "SELECT * FROM t WHERE b IS NULL", []string{"T.B"}},
		{"where not", "SELECT a FROM t WHERE NOT (b = 1)", []string{"T.B"}},
		{"where bind variable", "SELECT a FROM t WHERE b = :guess", []string{"T.B"}},
		{"where schema-qualified column", "SELECT t.a FROM app.t WHERE app.t.b = 1", []string{"T.B"}},
		{"where quoted identifiers", `SELECT "A" FROM "T" WHERE "B" = 1`, []string{"T.B"}},
		{"count with where", "SELECT count(*) FROM t WHERE c = 0", []string{"T.C"}},
		{"distinct", "SELECT DISTINCT a FROM t WHERE b = 1", []string{"T.B"}},
		{"select list only", "SELECT b, c FROM t", []string{}},
		{"condition in select list", "SELECT CASE WHEN b = 1 THEN 1 END AS x FROM t", []string{}},
		{"fetch first and offset", "SELECT a FROM t OFFSET 2 ROWS FETCH FIRST 1 ROWS ONLY", []string{}},
		{"fetch first subquery", "SELECT a FROM t FETCH FIRST (SELECT count(*) FROM t1 WHERE c = 0) ROWS ONLY", []string{"T1.C"}},
		{"fetch first after where", "SELECT a FROM t WHERE a > 0 FETCH FIRST 1 ROWS ONLY", []string{"T.A"}},
		{"rownum reads no column", "SELECT a FROM t WHERE ROWNUM <= 5", []string{}},
		{"rownum beside a column", "SELECT a FROM t WHERE ROWNUM <= 5 AND b = 1", []string{"T.B"}},
		{"flashback query", "SELECT a FROM t AS OF TIMESTAMP SYSTIMESTAMP WHERE b = 1", []string{"T.B"}},
		{"sample", "SELECT a FROM t SAMPLE (10) WHERE b = 1", []string{"T.B"}},

		// Joins.
		{"join on", "SELECT t.a FROM t JOIN t1 ON t.b = t1.b", []string{"T.B", "T1.B"}},
		{"left join on", "SELECT t.a FROM t LEFT JOIN t1 ON t1.a = t.a AND t1.c = 0", []string{"T.A", "T1.A", "T1.C"}},
		{"join using", "SELECT t.a FROM t JOIN t1 USING (b)", []string{"T.B", "T1.B"}},
		{"natural join", "SELECT 1 FROM t NATURAL JOIN u", []string{"T.B", "T.C", "U.B", "U.C"}},
		{"right join using column", "SELECT b FROM t RIGHT JOIN t1 USING (b) WHERE b = 99", []string{"T.B", "T1.B"}},
		{"nested join", "SELECT 1 FROM t JOIN (t1 JOIN u ON t1.b = u.b) ON t.a = t1.a", []string{"T.A", "T1.A", "T1.B", "U.B"}},
		{"comma join", "SELECT 1 FROM t, t1 WHERE t.a = t1.a", []string{"T.A", "T1.A"}},
		{"outer join operator", "SELECT t.a FROM t, t1 WHERE t.a = t1.a(+) AND t1.c(+) = 0", []string{"T.A", "T1.A", "T1.C"}},
		{"alias named like another table", "SELECT x.a FROM t x JOIN t1 t ON x.a = t.a WHERE t.b = 1", []string{"T.A", "T1.A", "T1.B"}},
		{"correlated subquery in on", "SELECT 1 FROM t JOIN t1 ON t1.a = (SELECT max(c) FROM u WHERE u.b = t.b)", []string{"T.B", "T1.A", "U.B", "U.C"}},
		{"cross join", "SELECT t.a FROM t CROSS JOIN t1", []string{}},

		// Nested queries.
		{"in subquery", "SELECT a FROM t WHERE a IN (SELECT a FROM t1 WHERE b > 0)", []string{"T.A", "T1.A", "T1.B"}},
		{"in subquery qualified", "SELECT x.a FROM t x WHERE x.a IN (SELECT y.b FROM t1 y)", []string{"T.A", "T1.B"}},
		{"correlated exists", "SELECT a FROM t WHERE EXISTS (SELECT 1 FROM t1 WHERE t1.a = t.a AND t1.c = 0)", []string{"T.A", "T1.A", "T1.C"}},
		{"exists star is not read", "SELECT a FROM t WHERE EXISTS (SELECT * FROM t1 WHERE t1.a = t.a)", []string{"T.A", "T1.A"}},
		{"exists output decides nothing", "SELECT a FROM t WHERE EXISTS (SELECT b FROM t1 WHERE t1.a = t.a)", []string{"T.A", "T1.A"}},
		{"exists beside a condition", "SELECT a FROM t WHERE b = 1 AND EXISTS (SELECT c FROM u)", []string{"T.B"}},
		{"exists without condition", "SELECT a FROM t WHERE EXISTS (SELECT b FROM t1)", []string{}},
		{"exists inside a compared subquery", "SELECT a FROM t WHERE a IN (SELECT a FROM t1 WHERE EXISTS (SELECT c FROM u))", []string{"T.A", "T1.A"}},
		{"exists in a compared subquery's select list", "SELECT a FROM t WHERE a IN (SELECT CASE WHEN EXISTS (SELECT c FROM u) THEN 1 END FROM t1)", []string{"T.A"}},
		{"scalar subquery", "SELECT a FROM t WHERE b = (SELECT max(b) FROM t1)", []string{"T.B", "T1.B"}},
		{"any subquery", "SELECT a FROM t WHERE b > ANY (SELECT b FROM t1 WHERE t1.c = 0)", []string{"T.B", "T1.B", "T1.C"}},
		{"all subquery", "SELECT a FROM t WHERE b = ALL (SELECT c FROM u)", []string{"T.B", "U.C"}},
		{"any list", "SELECT a FROM t WHERE b = ANY (1, 2)", []string{"T.B"}},
		{"subquery name resolves inside first", "SELECT a FROM t WHERE EXISTS (SELECT 1 FROM t1 WHERE b = 10)", []string{"T1.B"}},
		{"correlated name reaches no other table", "SELECT a FROM t WHERE EXISTS (SELECT 1 FROM u WHERE u.b = a) AND b IN (SELECT b FROM t1)", []string{"T.A", "T.B", "T1.B", "U.B"}},
		{"subquery name resolves outside", "SELECT a FROM t WHERE EXISTS (SELECT 1 FROM u WHERE u.b = a)", []string{"T.A", "U.B"}},
		{"inner table shadows outer", "SELECT a FROM t WHERE a IN (SELECT a FROM t1 WHERE c > 1)", []string{"T.A", "T1.A", "T1.C"}},
		{"two levels out", "SELECT a FROM t WHERE EXISTS (SELECT 1 FROM t1 WHERE EXISTS (SELECT 1 FROM u WHERE u.b = t.b AND u.c = t1.c))", []string{"T.B", "T1.C", "U.B", "U.C"}},
		{"innermost of two levels first", "SELECT a FROM t WHERE EXISTS (SELECT 1 FROM t1 WHERE EXISTS (SELECT 1 FROM u WHERE b = 1))", []string{"U.B"}},
		{"condition of select list subquery", "SELECT (SELECT count(*) FROM t1 WHERE t1.c = 0) AS k FROM t", []string{"T1.C"}},
		{"correlated select list subquery", "SELECT a, (SELECT max(c) FROM t1 WHERE t1.a = t.a) FROM t", []string{"T.A", "T1.A"}},
		{"select list subquery output", "SELECT (SELECT b FROM t1 FETCH FIRST 1 ROWS ONLY) AS x FROM t", []string{}},
		{"derived table", "SELECT d.a FROM (SELECT a, c FROM t WHERE b = 1) d WHERE d.c = 0", []string{"T.B", "T.C"}},
		{"derived table alias", "SELECT d.a FROM (SELECT a, c AS e FROM t) d WHERE d.e = 0", []string{"T.C"}},
		{"derived table join", "SELECT x.a FROM (SELECT a, b FROM t) x JOIN u ON x.b = u.c", []string{"T.B", "U.C"}},
		{"lateral", "SELECT l.k FROM t, LATERAL (SELECT count(*) AS k FROM t1 WHERE t1.a = t.a) l", []string{"T.A", "T1.A"}},
		{"cross apply", "SELECT l.k FROM t CROSS APPLY (SELECT count(*) AS k FROM t1 WHERE t1.a = t.a) l", []string{"T.A", "T1.A"}},
		{"outer apply unqualified outer name", "SELECT l.k FROM t OUTER APPLY (SELECT count(*) AS k FROM u WHERE u.c = a) l", []string{"T.A", "U.C"}},
		{"window in nested condition", "SELECT a FROM t WHERE a IN (SELECT a FROM (SELECT a, ROW_NUMBER() OVER (ORDER BY b) AS r FROM t1) x WHERE r = 1)", []string{"T.A", "T1.A", "T1.B"}},
		{"not exists and not in", "SELECT a FROM t WHERE NOT EXISTS (SELECT 1 FROM t1 WHERE t1.c = t.c) AND a NOT IN (SELECT b FROM u)", []string{"T.A", "T.C", "T1.C", "U.B"}},
		{"row in subquery", "SELECT 1 FROM t WHERE (a, b) IN (SELECT a, b FROM t1)", []string{"T.A", "T.B", "T1.A", "T1.B"}},
		{"union in subquery", "SELECT a FROM t WHERE a IN (SELECT a FROM t1 UNION SELECT b FROM u WHERE c = 0)", []string{"T.A", "T1.A", "U.B", "U.C"}},
		{"intersect in derived table", "SELECT x FROM (SELECT a AS x FROM t INTERSECT SELECT b FROM t1) d", []string{"T.A", "T1.B"}},
		{"derived table in a subquery sees the outer query", "SELECT a FROM t WHERE EXISTS (SELECT 1 FROM (SELECT b FROM t1 WHERE t1.a = t.a) d)", []string{"T.A", "T1.A"}},

		// WITH.
		{"cte", "WITH c AS (SELECT a, b FROM t WHERE c = 0) SELECT a FROM c WHERE b = 1", []string{"T.B", "T.C"}},
		{"unread cte", "WITH c AS (SELECT a FROM t WHERE b = 1) SELECT a FROM t1", []string{}},
		{"cte read in subquery", "WITH c AS (SELECT a FROM t WHERE b = 1) SELECT 1 FROM t1 WHERE t1.a IN (SELECT a FROM c)", []string{"T.A", "T.B", "T1.A"}},
		{"cte read by cte", "WITH c1 AS (SELECT a FROM t WHERE b = 1), c2 AS (SELECT a FROM c1) SELECT a FROM c2", []string{"T.B"}},
		{"cte unread by the other", "WITH c1 AS (SELECT a FROM t WHERE b = 1), c2 AS (SELECT a FROM t1 WHERE c = 0) SELECT a FROM c2", []string{"T1.C"}},
		{"recursive cte", "WITH r (n) AS (SELECT 1 FROM dual UNION ALL SELECT n + 1 FROM r WHERE n < (SELECT max(a) FROM t)) SELECT n FROM r", []string{"T.A"}},
		{"cte shadows a table", "WITH t AS (SELECT a FROM t1 WHERE c = 0) SELECT a FROM t WHERE a > 1", []string{"T1.A", "T1.C"}},
		{"cte column list", "WITH c (x, y) AS (SELECT a, b FROM t) SELECT x FROM c WHERE y = 1", []string{"T.B"}},
		{"cte column list intersect", "WITH c (x) AS (SELECT a FROM t INTERSECT SELECT b FROM t1) SELECT x FROM c", []string{"T.A", "T1.B"}},
		{"cte column list minus", "WITH c (x) AS (SELECT a FROM t MINUS SELECT b FROM t1) SELECT x FROM c", []string{"T.A", "T1.B"}},
		{"cte column list except", "WITH c (x) AS (SELECT a FROM t EXCEPT SELECT b FROM t1) SELECT x FROM c", []string{"T.A", "T1.B"}},
		{"cte column list union then intersect", "WITH c (x) AS (SELECT a FROM t UNION SELECT b FROM t1 INTERSECT SELECT c FROM u) SELECT x FROM c", []string{"T.A", "T1.B", "U.C"}},
		{"cte column list union", "WITH c (x) AS (SELECT a FROM t UNION SELECT b FROM t1) SELECT x FROM c", []string{}},
		{"unread cte column list intersect", "WITH c (x) AS (SELECT a FROM t INTERSECT SELECT b FROM t1) SELECT a FROM u", []string{}},
		{"cte intersect", "WITH c AS (SELECT a FROM t INTERSECT SELECT b FROM t1) SELECT a FROM c", []string{"T.A", "T1.B"}},
		{"parenthesized intersect in derived table", "SELECT x FROM ((SELECT a AS x FROM t INTERSECT SELECT b FROM t1)) d", []string{"T.A", "T1.B"}},
		{"cte read twice", "WITH c AS (SELECT a FROM t WHERE b = 1) SELECT c1.a FROM c c1 JOIN c c2 ON c1.a = c2.a", []string{"T.A", "T.B"}},

		// Set operations.
		{"union arm condition", "SELECT a FROM t WHERE b = 1 UNION SELECT a FROM t1", []string{"T.B"}},
		{"union filters nothing", "SELECT a FROM t UNION ALL SELECT b FROM t1", []string{}},
		{"intersect", "SELECT a FROM t INTERSECT SELECT b FROM t1", []string{"T.A", "T1.B"}},
		{"minus", "SELECT a FROM t MINUS SELECT b FROM t1", []string{"T.A", "T1.B"}},
		{"except", "SELECT a FROM t EXCEPT SELECT b FROM t1", []string{"T.A", "T1.B"}},
		{"union then intersect compares every branch", "SELECT a FROM t UNION SELECT b FROM t1 INTERSECT SELECT c FROM u", []string{"T.A", "T1.B", "U.C"}},
		{"parenthesized union then intersect", "(SELECT a FROM t UNION SELECT b FROM t1) INTERSECT SELECT c FROM u", []string{"T.A", "T1.B", "U.C"}},
		{"parenthesized intersect then union", "(SELECT a FROM t INTERSECT SELECT b FROM t1) UNION SELECT c FROM u", []string{"T.A", "T1.B"}},
		// omni cannot tell this chain from a parenthesized right branch, so
		// the trailing UNION branch counts too.
		{"intersect then union over-includes the last branch", "SELECT a FROM t INTERSECT SELECT b FROM t1 UNION SELECT c FROM u", []string{"T.A", "T1.B", "U.C"}},
		{"set operation fetch first", "SELECT a FROM t UNION ALL SELECT a FROM t1 FETCH FIRST 1 ROWS ONLY", []string{}},
		{"parenthesized query", "(SELECT a FROM t WHERE b = 1) ORDER BY a FETCH FIRST 1 ROWS ONLY", []string{"T.B"}},
		{"parenthesized query order by subquery", "(SELECT a FROM t) ORDER BY (SELECT max(b) FROM t1 WHERE t1.c = 0)", []string{"T1.C"}},

		// HAVING.
		{"having aggregate argument", "SELECT a, count(*) FROM t GROUP BY a HAVING max(b) > 1", []string{"T.B"}},
		{"having group by column", "SELECT a FROM t GROUP BY a HAVING a = 1", []string{"T.A"}},
		{"having count distinct", "SELECT a FROM t GROUP BY a HAVING count(DISTINCT b) > 1", []string{"T.B"}},
		{"having subquery condition", "SELECT a FROM t GROUP BY a HAVING a > (SELECT count(*) FROM t1 WHERE t1.c = 0)", []string{"T.A", "T1.C"}},
		{"having alias", "SELECT c AS x FROM t GROUP BY c HAVING x > 1", []string{"T.C"}},
		{"having alias of an aggregate", "SELECT a, max(b) AS m FROM t GROUP BY a HAVING m > 1", []string{"T.B"}},
		{"having alias of count", "SELECT a, count(*) AS n FROM t GROUP BY a HAVING n > 1", []string{}},
		// A name that is both an alias and a FROM column counts as both.
		{"having alias named like a column", "SELECT c AS b FROM t GROUP BY b, c HAVING b > 1", []string{"T.B", "T.C"}},
		{"having subquery names an alias", "SELECT c AS x FROM t GROUP BY c HAVING EXISTS (SELECT 1 FROM u WHERE u.b = x)", []string{"T.C", "U.B"}},
		{"qualify alias", "SELECT a, ROW_NUMBER() OVER (ORDER BY b) AS rn FROM t QUALIFY rn = 1", []string{"T.B"}},
		{"qualify window", "SELECT a FROM t QUALIFY ROW_NUMBER() OVER (PARTITION BY c ORDER BY b) = 1", []string{"T.B", "T.C"}},
		{"where cannot name an alias", "SELECT c AS b FROM t WHERE b = 1", []string{"T.B"}},
		{"alias ends with its query", "SELECT c AS b FROM t GROUP BY c HAVING count(*) > 0 UNION SELECT a FROM t1 WHERE b = 1", []string{"T1.B"}},
		{"having keep", "SELECT a FROM t GROUP BY a HAVING max(b) KEEP (DENSE_RANK FIRST ORDER BY c) > 1", []string{"T.B", "T.C"}},

		// Keys that only group or order rows.
		{"group by key", "SELECT count(*) FROM t GROUP BY b", []string{}},
		{"group by rollup", "SELECT b, c, count(*) FROM t GROUP BY ROLLUP (b, c)", []string{}},
		{"order by key", "SELECT a FROM t ORDER BY c", []string{}},
		{"order by subquery condition", "SELECT a FROM t ORDER BY (SELECT max(b) FROM t1 WHERE t1.c = 0)", []string{"T1.C"}},
		{"order by subquery names an alias", "SELECT c AS x FROM t ORDER BY (SELECT max(b) FROM u WHERE u.c = x)", []string{"T.C", "U.C"}},
		{"parenthesized query order by subquery names an output", "(SELECT c AS x FROM t) ORDER BY (SELECT max(b) FROM u WHERE u.c = x)", []string{"T.C", "U.C"}},
		{"group by subquery names an alias", "SELECT c AS x, count(*) FROM t GROUP BY c, (SELECT max(b) FROM u WHERE u.c = x)", []string{"T.C", "U.C"}},
		{"group by subquery condition", "SELECT count(*) FROM t GROUP BY (SELECT max(b) FROM t1 WHERE t1.c = t.c)", []string{"T.C", "T1.C"}},
		{"window keys", "SELECT a, ROW_NUMBER() OVER (PARTITION BY b ORDER BY c) AS r FROM t", []string{}},

		// Hierarchical queries.
		{"start with and connect by", "SELECT a FROM t START WITH b = 1 CONNECT BY PRIOR a = c", []string{"T.A", "T.B", "T.C"}},
		{"connect by nocycle", "SELECT a FROM t CONNECT BY NOCYCLE PRIOR a = b", []string{"T.A", "T.B"}},
		{"connect by level", "SELECT LEVEL FROM dual CONNECT BY LEVEL <= 3", []string{}},
		{"order siblings by", "SELECT a FROM t CONNECT BY PRIOR a = b ORDER SIBLINGS BY c", []string{"T.A", "T.B"}},
		{"connect by in subquery", "SELECT a FROM t WHERE a IN (SELECT a FROM t1 START WITH c = 0 CONNECT BY PRIOR a = b)", []string{"T.A", "T1.A", "T1.B", "T1.C"}},

		// Transforms in FROM.
		{"pivot", "SELECT * FROM (SELECT b, c FROM t) PIVOT (sum(c) FOR b IN (1 AS one, 2 AS two))", []string{}},
		{"pivot source condition", "SELECT * FROM (SELECT b, c FROM t WHERE a = 1) PIVOT (sum(c) FOR b IN (1 AS one))", []string{"T.A"}},
		{"unpivot excludes nulls", "SELECT * FROM t UNPIVOT (v FOR k IN (b, c))", []string{"T.B", "T.C"}},
		{"unpivot include nulls", "SELECT * FROM t UNPIVOT INCLUDE NULLS (v FOR k IN (b, c))", []string{}},
		{"match_recognize define", "SELECT * FROM t MATCH_RECOGNIZE (PARTITION BY a ORDER BY b MEASURES FIRST(c) AS fc ONE ROW PER MATCH PATTERN (up+) DEFINE up AS up.c > PREV(up.c))", []string{"T.C"}},
		{"model", "SELECT a, s FROM t MODEL DIMENSION BY (a) MEASURES (b s) RULES (s[1] = 0)", []string{}},
		{"model return updated rows", "SELECT a, s FROM t MODEL RETURN UPDATED ROWS DIMENSION BY (a) MEASURES (b s) RULES (s[1] = 0)", []string{"T.A"}},
		{"model with where", "SELECT a, s FROM t WHERE c = 0 MODEL DIMENSION BY (a) MEASURES (b s) RULES (s[1] = 0)", []string{"T.C"}},
		{"json_table rows", "SELECT jt.v FROM j, JSON_TABLE(j.doc, '$[*]' COLUMNS (v NUMBER PATH '$')) jt", []string{"J.DOC"}},
		{"json_table condition", "SELECT jt.v FROM j, JSON_TABLE(j.doc, '$[*]' COLUMNS (v NUMBER PATH '$')) jt WHERE jt.v > 3", []string{"J.DOC"}},

		// A view's own conditions are not the caller's; its columns trace to
		// the table.
		{"view column", "SELECT a FROM v WHERE vb = 1", []string{"T.B"}},
		{"view without condition", "SELECT a FROM v", []string{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			span := predicateSpan(t, tc.statement)
			require.Nil(t, span.NotFoundError)
			require.Equal(t, tc.want, predicateColumnNames(span.PredicateColumns))
		})
	}
}

func TestQuerySpanPredicateColumnsFallBackByName(t *testing.T) {
	cases := []struct {
		name      string
		statement string
		want      []string
	}{
		{"unknown column", "SELECT a FROM t WHERE b = 1 AND missing = 2", []string{"T.B"}},
		{"unknown column named like a table column", "SELECT a FROM t WHERE EXISTS (SELECT 1 FROM TABLE(sys.odcinumberlist(1, 2)) x WHERE x.column_value = c)", []string{"T.C"}},
		{"unknown table in an exists", "SELECT a FROM t WHERE EXISTS (SELECT 1 FROM missing WHERE missing.b = t.b)", []string{"T.B"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			span := predicateSpan(t, tc.statement)
			require.Equal(t, tc.want, predicateColumnNames(span.PredicateColumns))
		})
	}
}

func TestQuerySpanPredicateColumnsOnlyForSelect(t *testing.T) {
	for _, statement := range []string{
		"UPDATE t SET a = 1 WHERE b = 2",
		"EXPLAIN PLAN FOR SELECT a FROM t WHERE b = 1",
	} {
		span := predicateSpan(t, statement)
		require.Empty(t, span.PredicateColumns, statement)
	}
}
