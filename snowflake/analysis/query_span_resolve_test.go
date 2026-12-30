package analysis

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/enginetest/cputime"
)

// testCatalog resolves "DATABASE.SCHEMA.TABLE" keys to column lists.
type testCatalog map[string][]string

var errTableNotFound = errors.New("table not found")

func (c testCatalog) resolve(database, schema, table string) (*Table, error) {
	columns, ok := c[database+"."+schema+"."+table]
	if !ok {
		return nil, fmt.Errorf("%s.%s.%s: %w", database, schema, table, errTableNotFound)
	}
	return &Table{Name: table, Columns: columns}, nil
}

var catalog = testCatalog{
	"DB.PUBLIC.T1":    {"A", "B", "C", "D"},
	"DB.PUBLIC.T2":    {"A", "E", "C", "D"},
	"DB.PUBLIC.T3":    {"E", "F"},
	"DB.OTHER.T1":     {"Z"},
	"DB.PUBLIC.lower": {"a", "A"},
}

func resolveSpan(t *testing.T, sql string) (*analysis.ResolvedSpan, error) {
	t.Helper()
	return checkedSpan(t, sql, resolveOptions{
		DefaultDatabase: "DB",
		ResolveTable:    catalog.resolve,
	})
}

// render prints each result as NAME<-sources, with "plain" for a plain field.
func render(span *analysis.ResolvedSpan) []string {
	var out []string
	for _, r := range span.Results {
		var sources []string
		for c := range r.SourceColumns {
			sources = append(sources, strings.Join([]string{c.Database, c.Schema, c.Table, c.Column}, "."))
		}
		sort.Strings(sources)
		s := r.Name + "<-" + strings.Join(sources, ",")
		if r.IsPlainField {
			s += " plain"
		}
		out = append(out, s)
	}
	return out
}

func TestQuerySpanResults(t *testing.T) {
	tests := []struct {
		sql  string
		want []string
	}{
		{"SELECT A AS X, T.D FROM T1 T", []string{"X<-DB.PUBLIC.T1.A plain", "D<-DB.PUBLIC.T1.D plain"}},
		{"SELECT A + B AS S FROM T1", []string{"S<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B"}},
		// An unaliased expression is named by its source text.
		{"SELECT A + B FROM T1", []string{"A + B<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B"}},
		{"SELECT UPPER(A) FROM T1", []string{"UPPER(A)<-DB.PUBLIC.T1.A"}},
		{"SELECT * FROM T3", []string{"E<-DB.PUBLIC.T3.E plain", "F<-DB.PUBLIC.T3.F plain"}},
		{"SELECT * FROM OTHER.T1", []string{"Z<-DB.OTHER.T1.Z plain"}},
		{`SELECT "a" FROM "lower"`, []string{"a<-DB.PUBLIC.lower.a plain"}},
		// Star transforms apply in the order ILIKE or EXCLUDE, REPLACE, RENAME.
		{"SELECT * EXCLUDE (B) REPLACE (E AS A) RENAME (C AS X) FROM T1, T3", []string{"A<-DB.PUBLIC.T3.E", "X<-DB.PUBLIC.T1.C plain", "D<-DB.PUBLIC.T1.D plain", "E<-DB.PUBLIC.T3.E plain", "F<-DB.PUBLIC.T3.F plain"}},
		// CASE branches and window clauses contribute lineage.
		{"SELECT CASE WHEN A > 0 THEN B END AS X FROM T1", []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B"}},
		{"SELECT ROW_NUMBER() OVER (PARTITION BY A ORDER BY B) AS N FROM T1", []string{"N<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B"}},
		{"SELECT (SELECT MAX(E) FROM T3) AS M FROM T1", []string{"M<-DB.PUBLIC.T3.E"}},
		// Positional references.
		{"SELECT $2 FROM T3", []string{"F<-DB.PUBLIC.T3.F plain"}},
		{"SELECT T.$1 FROM T1, T3 T", []string{"E<-DB.PUBLIC.T3.E plain"}},
		// NATURAL and USING joins emit each shared column once with both sides' lineage.
		{"SELECT * FROM T1 NATURAL JOIN T2", []string{"A<-DB.PUBLIC.T1.A,DB.PUBLIC.T2.A plain", "B<-DB.PUBLIC.T1.B plain", "C<-DB.PUBLIC.T1.C,DB.PUBLIC.T2.C plain", "D<-DB.PUBLIC.T1.D,DB.PUBLIC.T2.D plain", "E<-DB.PUBLIC.T2.E plain"}},
		{"SELECT * FROM T1 JOIN T3 USING (E)", []string{"E<-DB.PUBLIC.T3.E plain", "A<-DB.PUBLIC.T1.A plain", "B<-DB.PUBLIC.T1.B plain", "C<-DB.PUBLIC.T1.C plain", "D<-DB.PUBLIC.T1.D plain", "F<-DB.PUBLIC.T3.F plain"}},
		{"SELECT T3.F FROM T1 JOIN T3 ON TRUE", []string{"F<-DB.PUBLIC.T3.F plain"}},
		// Set operations keep the left names; BY NAME matches names.
		{"SELECT A FROM T1 UNION SELECT E FROM T3", []string{"A<-DB.PUBLIC.T1.A,DB.PUBLIC.T3.E plain"}},
		{"SELECT A, B FROM T1 UNION ALL BY NAME SELECT E AS B, F FROM T3", []string{"A<-DB.PUBLIC.T1.A plain", "B<-DB.PUBLIC.T1.B,DB.PUBLIC.T3.E plain", "F<-DB.PUBLIC.T3.F plain"}},
		// BY NAME folds unquoted names and keeps quoted ones case-sensitive.
		{`SELECT A AS "a" FROM T1 UNION ALL BY NAME SELECT E AS "A" FROM T3`, []string{"a<-DB.PUBLIC.T1.A plain", "A<-DB.PUBLIC.T3.E plain"}},
		{`SELECT A AS "B" FROM T1 UNION ALL BY NAME SELECT E AS b FROM T3`, []string{"B<-DB.PUBLIC.T1.A,DB.PUBLIC.T3.E plain"}},
		{`SELECT "a" FROM "lower" UNION BY NAME SELECT "A" FROM "lower"`, []string{"a<-DB.PUBLIC.lower.a plain", "A<-DB.PUBLIC.lower.A plain"}},
		// CTEs, column lists, shadowing and recursion.
		{"WITH C (X) AS (SELECT A FROM T1) SELECT * FROM C", []string{"X<-DB.PUBLIC.T1.A plain"}},
		{"WITH T1 AS (SELECT E FROM T3) TABLE T1", []string{"E<-DB.PUBLIC.T3.E plain"}},
		{"WITH T1 AS (SELECT E FROM T3) SELECT * FROM T1", []string{"E<-DB.PUBLIC.T3.E plain"}},
		{"WITH RECURSIVE R (X, Y) AS (SELECT A, B FROM T1 UNION ALL SELECT Y, X FROM R) SELECT * FROM R", []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B plain", "Y<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B plain"}},
		// A derived column list renames the relation's columns in order.
		{"SELECT X FROM (SELECT A, B FROM T1) AS D(X, Y)", []string{"X<-DB.PUBLIC.T1.A plain"}},
		{"SELECT * FROM (SELECT A, B FROM T1) AS D(X, Y)", []string{"X<-DB.PUBLIC.T1.A plain", "Y<-DB.PUBLIC.T1.B plain"}},
		{"SELECT D.X, E.Q FROM (SELECT A FROM T1) AS D(X) JOIN (SELECT * FROM T3) AS E(Q, R) ON TRUE", []string{"X<-DB.PUBLIC.T1.A plain", "Q<-DB.PUBLIC.T3.E plain"}},
		{"SELECT * FROM (SELECT A FROM T1) AS D(X) NATURAL JOIN (SELECT E FROM T3) AS E(X)", []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T3.E plain"}},
		// A WITH clause in a parenthesized operand ends with it, so the T3 after
		// it is the table.
		{"(WITH T3 AS (SELECT A AS E FROM T1) SELECT E FROM T3) UNION SELECT E FROM T3", []string{"E<-DB.PUBLIC.T1.A,DB.PUBLIC.T3.E plain"}},
		{"(WITH T3 AS (SELECT A AS E FROM T1) SELECT E FROM T3) UNION SELECT F FROM T3", []string{"E<-DB.PUBLIC.T1.A,DB.PUBLIC.T3.F plain"}},
		{"((WITH T3 AS (SELECT A AS E FROM T1) SELECT E FROM T3)) UNION ALL SELECT E FROM T3 UNION ALL SELECT F FROM T3", []string{"E<-DB.PUBLIC.T1.A,DB.PUBLIC.T3.E,DB.PUBLIC.T3.F plain"}},
		{"(WITH T3 AS (SELECT A AS E FROM T1) SELECT E FROM T3 UNION SELECT E FROM T3) UNION ALL SELECT F FROM T3", []string{"E<-DB.PUBLIC.T1.A,DB.PUBLIC.T3.F plain"}},
		{"WITH T3 AS (SELECT A AS E FROM T1) SELECT E FROM T3 UNION SELECT E FROM T3 UNION (SELECT E FROM T3)", []string{"E<-DB.PUBLIC.T1.A plain"}},
		// A WITH, an ORDER BY and a limit outside a parenthesis.
		{"WITH C AS (SELECT A FROM T1) (SELECT * FROM C) UNION (SELECT E FROM T3)", []string{"A<-DB.PUBLIC.T1.A,DB.PUBLIC.T3.E plain"}},
		{"WITH C AS (SELECT A FROM T1) (SELECT * FROM C) ORDER BY A LIMIT 1", []string{"A<-DB.PUBLIC.T1.A plain"}},
		{"WITH R AS ((SELECT A, B FROM T1) UNION ALL (SELECT B, A FROM R) ORDER BY 1) SELECT * FROM R", []string{"A<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B plain", "B<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B plain"}},
		{"SELECT A FROM T1 FOR UPDATE", []string{"A<-DB.PUBLIC.T1.A plain"}},
		// A star in an expression reads its columns, but for COUNT(*).
		{"SELECT HASH(*) AS H, COUNT(*) AS N FROM T3", []string{"H<-DB.PUBLIC.T3.E,DB.PUBLIC.T3.F", "N<-"}},
		{"SELECT {*} AS O, {T.* EXCLUDE F} AS X, {* ILIKE 'f'} AS Y FROM T3 T", []string{"O<-DB.PUBLIC.T3.E,DB.PUBLIC.T3.F", "X<-DB.PUBLIC.T3.E", "Y<-DB.PUBLIC.T3.F"}},
		{"SELECT HASH(T3.* EXCLUDE (E)) AS H FROM T1, T3", []string{"H<-DB.PUBLIC.T3.F"}},
		// Every operand of a comparison.
		{"SELECT A > ALL (SELECT E FROM T3) AS X FROM T1", []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T3.E"}},
		{"SELECT (A, B) IN ((C, 1)) AS X FROM T1", []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B,DB.PUBLIC.T1.C"}},
		{"SELECT A LIKE ANY (B, 'x') AS X FROM T1", []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B"}},
		{"SELECT A FROM TABLE('DB.PUBLIC.T1')", []string{"A<-DB.PUBLIC.T1.A plain"}},
		{"SELECT T1.A, X.E FROM IDENTIFIER('t1'), TABLE('T3') X", []string{"A<-DB.PUBLIC.T1.A plain", "E<-DB.PUBLIC.T3.E plain"}},
		{"WITH R (X, Y) AS (SELECT A, B FROM T1 UNION ALL SELECT Y, X FROM TABLE('r')) SELECT * FROM R", []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B plain", "Y<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B plain"}},
		{"WITH T1 AS (SELECT E FROM T3) SELECT * FROM TABLE('T1')", []string{"E<-DB.PUBLIC.T3.E plain"}},
		{"SELECT A FROM DB..T1", []string{"A<-DB.PUBLIC.T1.A plain"}},
		// IDENTIFIER of a string is the column named in it.
		{"SELECT IDENTIFIER('a') FROM T1", []string{"A<-DB.PUBLIC.T1.A plain"}},
		{"SELECT IDENTIFIER('a')::INT FROM T1", []string{"A<-DB.PUBLIC.T1.A"}},
		{"SELECT A FROM (SELECT IDENTIFIER('a') FROM T1)", []string{"A<-DB.PUBLIC.T1.A plain"}},
		{"SELECT IDENTIFIER('t.a') AS X FROM T1 T", []string{"X<-DB.PUBLIC.T1.A plain"}},
		{`SELECT IDENTIFIER('"a"'), IDENTIFIER('a') AS X FROM "lower"`, []string{"a<-DB.PUBLIC.lower.a plain", "X<-DB.PUBLIC.lower.A plain"}},
		{"SELECT identifier($$db.other.t1.z$$) AS X FROM OTHER.T1", []string{"X<-DB.OTHER.T1.Z plain"}},
		{"SELECT UPPER(IDENTIFIER('A')) || B AS X FROM T1", []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B"}},
		{"SELECT IDENTIFIER('A'):x.y AS X FROM T1", []string{"X<-DB.PUBLIC.T1.A"}},
		{"SELECT * REPLACE (IDENTIFIER('E') AS F) FROM T3", []string{"E<-DB.PUBLIC.T3.E plain", "F<-DB.PUBLIC.T3.E"}},
		{"SELECT X FROM (SELECT IDENTIFIER('A') AS X FROM T1)", []string{"X<-DB.PUBLIC.T1.A plain"}},
		// A quoted name is an ordinary function's.
		{`SELECT "IDENTIFIER"(A) AS X FROM T1`, []string{"X<-DB.PUBLIC.T1.A"}},
		// A table function exposes no columns.
		{"SELECT 1 AS ONE FROM TABLE(FLATTEN(input => PARSE_JSON('[1]')))", []string{"ONE<-"}},
	}
	for _, tc := range tests {
		span, err := resolveSpan(t, tc.sql)
		if !assert.NoErrorf(t, err, "%s", tc.sql) {
			continue
		}
		assert.Equalf(t, analysis.Select, span.Type, "%s", tc.sql)
		assert.Equalf(t, tc.want, render(span), "%s", tc.sql)
	}
}

// TestQuerySpanIdentifierColumns holds the span to failing where the text of
// the statement does not say which column an IDENTIFIER(...) names, and access,
// which needs no columns, to answering still.
func TestQuerySpanIdentifierColumns(t *testing.T) {
	request := analysis.QuerySpanRequest{DefaultDatabase: "DB", Catalog: accessCatalog()}
	for _, tc := range []struct {
		sql, column string
		conditions  bool
	}{
		{sql: "SELECT IDENTIFIER($C) FROM T1", column: "IDENTIFIER($C)"},
		{sql: "SELECT (IDENTIFIER($C)) AS X FROM T1", column: "IDENTIFIER($C)"},
		{sql: "SELECT UPPER(IDENTIFIER($C)) FROM T1", column: "IDENTIFIER($C)"},
		{sql: "SELECT IDENTIFIER($C):x FROM T1", column: "IDENTIFIER($C)"},
		{sql: "SELECT IDENTIFIER('A' || '') FROM T1", column: "IDENTIFIER('A' || '')"},
		{sql: "SELECT IDENTIFIER(A) FROM T1", column: "IDENTIFIER(A)"},
		{sql: "SELECT IDENTIFIER() FROM T1", column: "IDENTIFIER()"},
		{sql: "SELECT ROW_NUMBER() OVER (ORDER BY IDENTIFIER($C)) FROM T1", column: "IDENTIFIER($C)"},
		{sql: "SELECT * REPLACE (IDENTIFIER($C) AS A) FROM T1", column: "IDENTIFIER($C)"},
		// The string is a name and nothing else.
		{sql: "SELECT IDENTIFIER('') FROM T1", column: "IDENTIFIER('')"},
		{sql: "SELECT IDENTIFIER('A, B') FROM T1", column: "IDENTIFIER('A, B')"},
		{sql: "SELECT IDENTIFIER('A + B') FROM T1", column: "IDENTIFIER('A + B')"},
		{sql: "SELECT IDENTIFIER('A -- B') FROM T1", column: "IDENTIFIER('A -- B')"},
		{sql: "SELECT IDENTIFIER('*') FROM T1", column: "IDENTIFIER('*')"},
		{sql: "SELECT IDENTIFIER('$1') FROM T1", column: "IDENTIFIER('$1')"},
		{sql: "SELECT IDENTIFIER('V.W.X.Y.Z') FROM T1", column: "IDENTIFIER('V.W.X.Y.Z')"},
		// The documentation gives no meaning to a part of a dotted name.
		{sql: "SELECT IDENTIFIER('T1').A FROM T1", column: "IDENTIFIER('T1').A"},
		{sql: "SELECT T1.IDENTIFIER('A') FROM T1", column: "T1.IDENTIFIER('A')"},
		// In a query the statement reads.
		{sql: "SELECT X FROM (SELECT IDENTIFIER($C) AS X FROM T1)", column: "IDENTIFIER($C)"},
		{sql: "WITH R AS (SELECT IDENTIFIER($C) AS X FROM T1) SELECT X FROM R", column: "IDENTIFIER($C)"},
		{sql: "SELECT A FROM T1 UNION SELECT IDENTIFIER($C) FROM T3", column: "IDENTIFIER($C)"},
		{sql: "SELECT (SELECT IDENTIFIER($C) FROM T3) FROM T1", column: "IDENTIFIER($C)"},
		// In a condition.
		{sql: "SELECT A FROM T1 WHERE IDENTIFIER($C) = 1", column: "IDENTIFIER($C)", conditions: true},
		{sql: "SELECT A FROM T1 WHERE IDENTIFIER('NOPE') = 1", column: "IDENTIFIER('NOPE')", conditions: true},
		{sql: "SELECT A FROM T1 HAVING MAX(IDENTIFIER($C)) = 1", column: "IDENTIFIER($C)", conditions: true},
		{sql: "SELECT A FROM T1 QUALIFY ROW_NUMBER() OVER (ORDER BY IDENTIFIER($C)) = 1", column: "IDENTIFIER($C)", conditions: true},
		{sql: "SELECT A FROM T1 START WITH IDENTIFIER($C) = 1 CONNECT BY PRIOR A = B", column: "IDENTIFIER($C)", conditions: true},
		{sql: "SELECT T1.A FROM T1 JOIN T3 ON IDENTIFIER($C) = T3.E", column: "IDENTIFIER($C)", conditions: true},
		{sql: "SELECT T1.A FROM T1, LATERAL FLATTEN(INPUT => IDENTIFIER($C))", column: "IDENTIFIER($C)", conditions: true},
		{sql: "SELECT A FROM T1 WHERE ARRAY_SIZE(FILTER(B, X -> IDENTIFIER('X') > 1)) > 0", column: "IDENTIFIER('X')", conditions: true},
		{sql: "SELECT A FROM T1 WHERE A IN (SELECT E FROM T3 WHERE IDENTIFIER($C) = 1)", column: "IDENTIFIER($C)", conditions: true},
		// The nested query fails for another reason first.
		{sql: "SELECT A FROM T1 WHERE A IN (SELECT NOPE FROM T3 WHERE IDENTIFIER($C) = 1)", column: "IDENTIFIER($C)", conditions: true},
	} {
		_, err := resolveSpan(t, tc.sql)
		var resolveErr *resolveError
		if assert.ErrorAsf(t, err, &resolveErr, "%s", tc.sql) {
			assert.ErrorContainsf(t, err, "the text of the statement does not say which column "+tc.column+" names", "%s", tc.sql)
		}

		got, err := Engine.Accesses(context.Background(), request, []analysis.QuerySpanStatement{{Text: tc.sql}})
		if assert.NoErrorf(t, err, "%s", tc.sql) {
			assert.Equalf(t, tc.conditions, got[0].HasConditions, "%s", tc.sql)
		}
	}

	_, err := Engine.QuerySpans(context.Background(), request, []analysis.QuerySpanStatement{{Text: "SELECT IDENTIFIER($c) FROM t"}})
	require.EqualError(t, err, "the text of the statement does not say which column IDENTIFIER($c) names")
}

func TestQuerySpanNestedExpressionsLinear(t *testing.T) {
	const depth = 60
	nest := func(open, leaf, closing string) string {
		return strings.Repeat(open, depth) + leaf + strings.Repeat(closing, depth)
	}
	for _, tc := range []struct {
		name string
		expr string
	}{
		{"CASE WHEN", nest("CASE WHEN A > 0 THEN ", "B", " END")},
		{"CASE condition", nest("CASE WHEN ", "B", " > 0 THEN A END > 0")},
		{"window ORDER BY", nest("SUM(A) OVER (ORDER BY ", "B", ")")},
		{"WITHIN GROUP", nest("LISTAGG(A) WITHIN GROUP (ORDER BY ", "B", ")")},
	} {
		sql := "SELECT " + tc.expr + " AS X FROM T1"
		var span *analysis.ResolvedSpan
		var err error
		cputime.Within(t, 2*time.Second, fmt.Sprintf("%s nested %d deep", tc.name, depth), func() {
			span, err = resolveSpan(t, sql)
		})
		require.NoErrorf(t, err, "%s", tc.name)
		require.Equalf(t, []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B"}, render(span), "%s", tc.name)
	}
}

func TestQuerySpanSubqueryScope(t *testing.T) {
	tests := []struct {
		sql  string
		want []string
	}{
		// T1 and T2 both have A: the subquery's own FROM answers first.
		{"SELECT (SELECT A FROM T2) AS X FROM T1", []string{"X<-DB.PUBLIC.T2.A"}},
		{"SELECT (SELECT * FROM OTHER.T1) AS X FROM T1", []string{"X<-DB.OTHER.T1.Z"}},
		{"SELECT (SELECT $1 FROM T3) AS X FROM T1", []string{"X<-DB.PUBLIC.T3.E"}},
		{"SELECT (SELECT T.A FROM T2 T) AS X FROM T1 T", []string{"X<-DB.PUBLIC.T2.A"}},
		{"SELECT (SELECT T.A FROM T3 JOIN T2 T ON TRUE) AS X FROM T1 T", []string{"X<-DB.PUBLIC.T2.A"}},
		// A name the subquery's FROM lacks is a correlated reference.
		{"SELECT (SELECT B FROM T3) AS X FROM T1", []string{"X<-DB.PUBLIC.T1.B"}},
		{"SELECT (SELECT T.B + E FROM T3) AS X FROM T1 T", []string{"X<-DB.PUBLIC.T1.B,DB.PUBLIC.T3.E"}},
		{"SELECT (SELECT U.B FROM T3 JOIN T2 ON TRUE) AS X FROM T1 U", []string{"X<-DB.PUBLIC.T1.B"}},
		// A LATERAL item on a JOIN's right side names the left side.
		{"SELECT S.X FROM T1 T JOIN LATERAL (SELECT T.A AS X) S ON TRUE", []string{"X<-DB.PUBLIC.T1.A plain"}},
		{"SELECT S.X FROM T1 T JOIN LATERAL (SELECT T.A AS X FROM T2 T) S ON TRUE", []string{"X<-DB.PUBLIC.T2.A plain"}},
	}
	for _, tc := range tests {
		span, err := resolveSpan(t, tc.sql)
		if !assert.NoErrorf(t, err, "%s", tc.sql) {
			continue
		}
		assert.Equalf(t, tc.want, render(span), "%s", tc.sql)
	}
}

func TestQuerySpanAccessTables(t *testing.T) {
	span, err := resolveSpan(t, "WITH C AS (SELECT A FROM T1) SELECT * FROM C WHERE EXISTS (SELECT 1 FROM OTHER.T1)")
	require.NoError(t, err)
	require.Equal(t, analysis.ColumnSet{
		{Database: "DB", Schema: "PUBLIC", Table: "T1"}: true,
		{Database: "DB", Schema: "OTHER", Table: "T1"}:  true,
	}, span.SourceColumns)
}

func TestQuerySpanNonQuery(t *testing.T) {
	tests := []struct {
		sql  string
		want analysis.QueryType
	}{
		{"DELETE FROM T1 WHERE A IN (SELECT E FROM T3)", analysis.DML},
		{"CREATE TABLE X (A INT)", analysis.DDL},
		{"SHOW TABLES", analysis.SelectInfoSchema},
		{"EXPLAIN SELECT * FROM NOPE", analysis.Explain},
		{"TRUNCATE TABLE T1", analysis.DML},
		{"LIST @S", analysis.SelectInfoSchema},
		// USE, SET and UNSET are Select with no results. A USE of a schema
		// other than PUBLIC is Unknown when none is selected: see useTarget.
		{"USE DATABASE OTHER", analysis.Select},
		{"USE SCHEMA OTHER", analysis.QueryTypeUnknown},
		{"SET X = 1", analysis.Select},
		{"UNSET X", analysis.Select},
	}
	for _, tc := range tests {
		span, err := resolveSpan(t, tc.sql)
		require.NoErrorf(t, err, "%s", tc.sql)
		require.Equalf(t, tc.want, span.Type, "%s", tc.sql)
		require.Emptyf(t, span.Results, "%s", tc.sql)
		require.NotNilf(t, span.Results, "%s", tc.sql)
	}
	// A write names its target beside the tables it reads.
	span, err := resolveSpan(t, "DELETE FROM T1 WHERE A IN (SELECT E FROM T3)")
	require.NoError(t, err)
	require.Equal(t, analysis.ColumnSet{
		{Database: "DB", Schema: "PUBLIC", Table: "T1"}: true,
		{Database: "DB", Schema: "PUBLIC", Table: "T3"}: true,
	}, span.SourceColumns)
}

func TestQuerySpanErrors(t *testing.T) {
	// A resolver error comes back inside a resolveError with the accessed tables.
	_, err := resolveSpan(t, "SELECT A FROM NOPE")
	var resolveErr *resolveError
	require.ErrorAs(t, err, &resolveErr)
	require.ErrorIs(t, err, errTableNotFound)
	require.Equal(t, analysis.ColumnSet{{Database: "DB", Schema: "PUBLIC", Table: "NOPE"}: true}, resolveErr.SourceColumns)
	require.Equal(t, analysis.Select, resolveErr.Type)
	require.Equal(t, "DB.PUBLIC.NOPE: table not found", err.Error())

	// The result-pipe, PIVOT/UNPIVOT and MATCH_RECOGNIZE rows are documented
	// limitations, pinned here rather than fixed: a result pipe's $1 has no
	// resolvable schema, and the two table-source clauses project columns the
	// resolver cannot enumerate offline. Failing the span is the fail-closed
	// answer; guessing a projection would under-attribute for masking. A VALUES
	// derived table reaches the generic unsupported-query arm, which also fails
	// closed.
	for sql, want := range map[string]string{
		"SELECT NOPE FROM T1":                                 `failed to check whether the column "NOPE" is sensitive: no matching column`,
		"SELECT IDENTIFIER('nope') FROM T1":                   `failed to check whether the column "NOPE" is sensitive: no matching column`,
		"SELECT $5 FROM T3":                                   "column position $5 is invalid: the FROM clause only returns 2 columns",
		"SELECT A FROM T1 UNION SELECT * FROM T3":             "the number of columns in the left part of the set operation returns 1 fields, but the right part returns 2 fields",
		"SELECT A FROM T1 UNION SELECT NOPE FROM T3":          "failed to extract the right part of the set operation",
		"WITH C (X, Y) AS (SELECT A FROM T1) SELECT * FROM C": `the number of columns in the CTE "C" returns 1 fields, but the column list returns 2 fields`,
		"SELECT * FROM T1 PIVOT (SUM(A) FOR B IN ('x')) AS P": "PIVOT/UNPIVOT table sources are not supported",
		"SELECT * FROM T1 UNPIVOT (V FOR K IN (A))":           "PIVOT/UNPIVOT table sources are not supported",
		"SELECT * FROM T1 MATCH_RECOGNIZE (MEASURES FIRST(A) AS SECRET ONE ROW PER MATCH PATTERN (X) DEFINE X AS TRUE)":                  "MATCH_RECOGNIZE table sources are not supported",
		"SELECT A FROM T1 MATCH_RECOGNIZE (MEASURES FIRST(A) AS SECRET ALL ROWS PER MATCH PATTERN (X) DEFINE X AS TRUE) M":               "MATCH_RECOGNIZE table sources are not supported",
		"SELECT * FROM (SELECT A, B FROM T1) MATCH_RECOGNIZE (PARTITION BY B MEASURES LAST(A) AS SECRET PATTERN (X+) DEFINE X AS A > 0)": "MATCH_RECOGNIZE table sources are not supported",
		"SELECT A FROM T1 WHERE A IN (SELECT $1 FROM @S)":                                                                                "stages, semantic views, RESAMPLE",
		"SELECT M FROM SEMANTIC_VIEW(V METRICS M)":                                                                                       "stages, semantic views, RESAMPLE",
		"SELECT * FROM T1 RESAMPLE (USING A INCREMENT BY 1)":                                                                             "stages, semantic views, RESAMPLE",
		"SHOW TABLES ->> SELECT * FROM $1":                                                                                               "result-pipe (->>) statements are not supported",
		"SELECT * FROM T1 ->> SELECT * FROM $1":                                                                                          "result-pipe (->>) statements are not supported",
		"SELECT * FROM (VALUES (1, 2)) AS V(A, B)":                                                                                       "unsupported query node type",
		"WITH R AS (SELECT A FROM T1 UNION ALL SELECT A, B FROM R) SELECT * FROM R":                                                      "recursive clause",
	} {
		_, err := resolveSpan(t, sql)
		require.ErrorAsf(t, err, &resolveErr, "%s", sql)
		require.ErrorContainsf(t, err, want, "%s", sql)
	}

	// Access refuses a stage, and names a function that the span does not.
	for _, sql := range []string{
		"SELECT $1 FROM @S",
		"SELECT * FROM TABLE(F(TABLE(T1)))",
		"SELECT * FROM TABLE(F(X => TABLE(SELECT A FROM T1)))",
	} {
		_, _, err := resolveQuerySpan(sql, resolveOptions{DefaultDatabase: "DB", ResolveTable: catalog.resolve})
		require.ErrorContainsf(t, err, "not supported for query span extraction yet", "%s", sql)
	}

	_, err = resolveSpan(t, "SELECT 1; SELECT 2")
	require.EqualError(t, err, "expected exactly 1 statement, got 2")
	_, err = resolveSpan(t, "SELEC 1")
	require.Error(t, err)
	require.NotErrorAs(t, err, &resolveErr)

	span, err := resolveSpan(t, "-- nothing")
	require.NoError(t, err)
	require.Nil(t, span)
}
