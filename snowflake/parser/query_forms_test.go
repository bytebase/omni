package parser

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/snowflake/ast"
)

// queryForms are queries a Snowflake account parses, each with the source of
// the nodes of the types it is here for. The account's answers were asked for
// with a syntax error after the statement, which it reports only when it could
// read all that stands before.
var queryForms = []struct {
	sql   string
	nodes []string
}{
	// https://docs.snowflake.com/en/sql-reference/operators-query
	{"(SELECT a FROM t) ORDER BY a LIMIT 1", []string{"QueryExpr (SELECT a FROM t) ORDER BY a LIMIT 1"}},
	{"(SELECT a FROM t) UNION DISTINCT (SELECT a FROM u) ORDER BY 1 FETCH FIRST 2 ROWS ONLY", []string{"QueryExpr (SELECT a FROM t) UNION DISTINCT (SELECT a FROM u) ORDER BY 1 FETCH FIRST 2 ROWS ONLY"}},
	{"WITH c AS (SELECT 1) (SELECT * FROM c)", []string{"QueryExpr WITH c AS (SELECT 1) (SELECT * FROM c)"}},
	{"WITH c AS (SELECT 1) SELECT * FROM c UNION (SELECT a FROM t) ORDER BY 1", []string{"QueryExpr WITH c AS (SELECT 1) SELECT * FROM c UNION (SELECT a FROM t) ORDER BY 1", "SetOperationStmt SELECT * FROM c UNION (SELECT a FROM t)"}},
	{"SELECT * FROM ((SELECT a FROM t) LIMIT 1) q", []string{"QueryExpr (SELECT a FROM t) LIMIT 1"}},
	{"CREATE VIEW v AS (SELECT a FROM t) ORDER BY a", []string{"QueryExpr (SELECT a FROM t) ORDER BY a"}},
	// https://docs.snowflake.com/en/sql-reference/constructs/for-update
	{"SELECT * FROM t FOR UPDATE", []string{"QueryExpr SELECT * FROM t FOR UPDATE"}},
	{"BEGIN SELECT * FROM t FOR UPDATE; END", []string{"QueryExpr SELECT * FROM t FOR UPDATE"}},
	{"SELECT * FROM t LIMIT 1 FOR UPDATE WAIT 5", []string{"QueryExpr SELECT * FROM t LIMIT 1 FOR UPDATE WAIT 5"}},
	// https://docs.snowflake.com/en/sql-reference/sql/call-with
	{"WITH p AS PROCEDURE (x INT) RETURNS INT LANGUAGE SQL AS 'BEGIN RETURN x; END' CALL p(1) INTO :r", []string{"CallStmt WITH p AS PROCEDURE (x INT) RETURNS INT LANGUAGE SQL AS 'BEGIN RETURN x; END' CALL p(1) INTO :r"}},
	{"CALL m!retrain(1)", []string{"CallStmt CALL m!retrain(1)"}},
	{"EXECUTE IMMEDIATE 'SELECT ' || :x USING (y)", []string{"ExecuteImmediateStmt EXECUTE IMMEDIATE 'SELECT ' || :x USING (y)"}},

	// Functions: https://docs.snowflake.com/en/sql-reference/functions-window-syntax
	{"SELECT FIRST_VALUE(a) IGNORE NULLS OVER (ORDER BY b) FROM t", []string{"FuncCallExpr FIRST_VALUE(a) IGNORE NULLS OVER (ORDER BY b)"}},
	{"SELECT NTH_VALUE(a, 2) FROM LAST RESPECT NULLS OVER (ORDER BY b) FROM t", []string{"FuncCallExpr NTH_VALUE(a, 2) FROM LAST RESPECT NULLS OVER (ORDER BY b)"}},
	{"SELECT COUNT(ALL a) FROM t", []string{"FuncCallExpr COUNT(ALL a)"}},
	{"SELECT LEFT(a, 1), RIGHT(a, 1), ILIKE(a, 'b') FROM t", []string{"FuncCallExpr LEFT(a, 1)", "FuncCallExpr RIGHT(a, 1)", "FuncCallExpr ILIKE(a, 'b')"}},
	{"SELECT EXTRACT(YEAR FROM a), POSITION('b' IN a) FROM t", []string{"FuncCallExpr EXTRACT(YEAR FROM a)", "FuncCallExpr POSITION('b' IN a)"}},
	{"SELECT m!PREDICT(a => 1):x FROM t", []string{"FuncCallExpr m!PREDICT(a => 1)"}},
	{"SELECT HASH(t.* EXCLUDE (a, b)) FROM t", []string{"StarExpr t.* EXCLUDE (a, b)"}},
	{"SELECT {* ILIKE 'a%'}, {t.*} FROM t", []string{"StarExpr * ILIKE 'a%'", "JsonLiteralExpr {* ILIKE 'a%'}", "StarExpr t.*", "JsonLiteralExpr {t.*}"}},
	// https://docs.snowflake.com/en/user-guide/querying-semistructured
	{"SELECT REDUCE(a, 0, (x INT, y) -> x + y) FROM t", []string{"LambdaExpr (x INT, y) -> x + y"}},

	// Operators: https://docs.snowflake.com/en/sql-reference/operators-subquery
	{"SELECT a > ALL (SELECT b FROM u) FROM t", []string{"QuantifiedExpr ALL (SELECT b FROM u)"}},
	{"SELECT a = SOME (SELECT b FROM u) FROM t", []string{"QuantifiedExpr SOME (SELECT b FROM u)"}},
	{"SELECT (a, b) IN ((1, 2), (3, 4)) FROM t", []string{"RowExpr (a, b)", "RowExpr (1, 2)", "RowExpr (3, 4)"}},
	{"SELECT a LIKE ANY b, a ILIKE ANY 'a' FROM t", []string{"LikeExpr a LIKE ANY b", "LikeExpr a ILIKE ANY 'a'"}},
	{"SELECT a LIKE ALL ('a%', '%b') ESCAPE '!' FROM t", []string{"LikeExpr a LIKE ALL ('a%', '%b') ESCAPE '!'"}},
	{"SELECT d..t.a, d..t.* FROM d..t", []string{"ColumnRef d..t.a", "StarExpr d..t.*"}},
	{"SELECT ?, :x, :1", []string{"BindVariable ?", "BindVariable :x", "BindVariable :1"}},
	{"SELECT CAST(a AS OBJECT(b INT) RENAME FIELDS) FROM t", []string{"CastExpr CAST(a AS OBJECT(b INT) RENAME FIELDS)"}},

	// Clauses: https://docs.snowflake.com/en/sql-reference/constructs/group-by-grouping-sets
	{"SELECT a FROM t GROUP BY a, CUBE (b, c), GROUPING SETS ((a, b), ())", []string{"GroupingExpr CUBE (b, c)", "RowExpr (a, b)", "RowExpr ()", "GroupingExpr GROUPING SETS ((a, b), ())"}},
	{"SELECT a, FROM t,", nil},
	{"SELECT a INTO :x FROM t", nil},
	{"SELECT a FROM t CONNECT BY PRIOR a = b START WITH a = 1", nil},
	{"SELECT a FROM t GROUP BY a HAVING a > 1 QUALIFY 1 = 1 START WITH a = 1 CONNECT BY PRIOR a = b ORDER BY a", nil},

	// FROM: https://docs.snowflake.com/en/user-guide/querying-stage
	{"SELECT $1 FROM @db.s.declare/$$/begin", []string{"StageLocation @db.s.declare/$$/begin"}},
	{"SELECT $1 FROM @db.s.st/dt=2024-01-01//a-b.csv (FILE_FORMAT => 'f', PATTERN => 'x') q", []string{"StageLocation @db.s.st/dt=2024-01-01//a-b.csv"}},
	{"SELECT $1 FROM (@~/a) q", []string{"StageLocation @~/a"}},
	{"SELECT $1 FROM 's3://b/a' (FILE_FORMAT => 'f')", []string{"StageLocation 's3://b/a'"}},
	{"SELECT * FROM TABLE('db.s.t') q", []string{"TableRef TABLE('db.s.t') q"}},
	{"SELECT * FROM TABLE(f(TABLE(t), x => TABLE(SELECT 1)))", []string{"TableRef TABLE(f(TABLE(t), x => TABLE(SELECT 1)))", "TableRef TABLE(t)", "TableRef TABLE(SELECT 1)"}},
	{"SELECT * FROM t, LATERAL f(t.a) q (b, c)", []string{"TableRef t", "TableRef LATERAL f(t.a) q (b, c)"}},
	// https://docs.snowflake.com/en/sql-reference/constructs/semantic_view
	{"SELECT * FROM SEMANTIC_VIEW(v METRICS a, b DIMENSIONS c AS d WHERE c > 1) q", []string{"SemanticViewSource SEMANTIC_VIEW(v METRICS a, b DIMENSIONS c AS d WHERE c > 1)"}},
	// https://docs.snowflake.com/en/sql-reference/constructs/resample
	{"SELECT * FROM t RESAMPLE (USING a INCREMENT BY INTERVAL '1 day' PARTITION BY b METADATA_COLUMNS IS_GENERATED() AS g) q", []string{"ResampleClause RESAMPLE (USING a INCREMENT BY INTERVAL '1 day' PARTITION BY b METADATA_COLUMNS IS_GENERATED() AS g)"}},
	// https://docs.snowflake.com/en/sql-reference/constructs/pivot
	{"SELECT * FROM t q PIVOT (SUM(a) FOR b IN (1)) AS p (x, y)", []string{"TableRef t q PIVOT (SUM(a) FOR b IN (1)) AS p (x, y)", "TableRef t q"}},
	{"SELECT * FROM t ASOF JOIN u MATCH_CONDITION (t.a >= u.a) USING (b)", []string{"JoinExpr t ASOF JOIN u MATCH_CONDITION (t.a >= u.a) USING (b)"}},
}

func TestQueryForms(t *testing.T) {
	for _, tc := range queryForms {
		file, err := Parse(tc.sql)
		if err != nil {
			t.Errorf("%s: %v", tc.sql, err)
			continue
		}
		types := map[string]bool{}
		for _, node := range tc.nodes {
			types[strings.Fields(node)[0]] = true
		}
		var got []string
		ast.Inspect(file.Stmts[0], func(n ast.Node) bool {
			if n == nil {
				return false
			}
			loc := ast.NodeLoc(n)
			if loc.Start < 0 || loc.End < loc.Start || loc.End > len(tc.sql) {
				t.Errorf("%s: %T is at %v", tc.sql, n, loc)
				return true
			}
			if text := tc.sql[loc.Start:loc.End]; text != strings.TrimSpace(text) {
				t.Errorf("%s: %T is %q", tc.sql, n, text)
			} else if name := reflect.TypeOf(n).Elem().Name(); types[name] {
				got = append(got, fmt.Sprintf("%s %s", name, text))
			}
			return true
		})
		want := slices.Clone(tc.nodes)
		slices.Sort(got)
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s:\n got %q\nwant %q", tc.sql, got, want)
		}
	}
}

// TestQueryFormsRejected holds the parser to refusing what the same account
// refuses next to the forms above: with a syntax error, or in any query it
// compiles.
func TestQueryFormsRejected(t *testing.T) {
	for _, sql := range []string{
		"(SELECT a FROM t) WHERE a = 1",
		"(SELECT a FROM t) OFFSET 1",
		"SELECT * FROM (SELECT a FROM t FOR UPDATE)",
		"SELECT * FROM t FOR UPDATE SKIP LOCKED",
		"SELECT a FROM t INTERSECT ALL SELECT a FROM u",
		"SELECT a NOT ILIKE ANY ('a')",
		"SELECT a = ANY (1, 2)",
		"SELECT (x -> x)(1)",
		"SELECT f((x -> x))",
		"SELECT f(* RENAME (a AS b)) FROM t",
		"SELECT a..b FROM a",
		"SELECT a..b.c.d FROM t",
		"SELECT * FROM (t) (a)",
		"SELECT * FROM (t) AT (OFFSET => -1)",
		"SELECT * FROM TABLE(f(1)) AT (OFFSET => -1)",
		"SELECT * FROM VALUES (1), t",
		"SELECT * FROM WHERE a = 1",
		"SELECT * FROM FROM t",
		"SELECT * FROM t JOIN USING r",
		"SELECT * FROM ((SELECT 1) z) w",
		"SELECT * FROM (t JOIN u) x",
		"SELECT a FROM t START WITH a = 1 CONNECT BY a = b START WITH a = 1",
		"SELECT a FROM t CONNECT BY PRIOR a = b GROUP BY a",
		"SELECT a FROM t CONNECT BY PRIOR a = b HAVING a = 1",
		"SELECT a FROM t ORDER BY a UNION SELECT 1",
		"SELECT 1 UNION SELECT 2 LIMIT 1 EXCEPT SELECT 3",
		"SELECT 1 FETCH 1 INTERSECT SELECT 3",
		"TABLE t LIMIT 1 UNION SELECT 1",
		"CALL p() INTO :v.w",
	} {
		if _, err := Parse(sql); err == nil {
			t.Errorf("%s: expected an error", sql)
		}
	}
}
