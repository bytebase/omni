package analysis_test

import (
	"errors"
	"fmt"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/enginetest/cputime"
	"github.com/bytebase/omni/snowflake/analysis"
)

// testCatalog resolves "DATABASE.SCHEMA.TABLE" keys to column lists.
type testCatalog map[string][]string

var errTableNotFound = errors.New("table not found")

func (c testCatalog) resolve(database, schema, table string) (*analysis.Table, error) {
	columns, ok := c[database+"."+schema+"."+table]
	if !ok {
		return nil, fmt.Errorf("%s.%s.%s: %w", database, schema, table, errTableNotFound)
	}
	return &analysis.Table{Name: table, Columns: columns}, nil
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
	return analysis.ResolveQuerySpan(sql, analysis.ResolveOptions{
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

func TestResolveQuerySpanResults(t *testing.T) {
	tests := []struct {
		sql  string
		want []string
	}{
		{"SELECT A AS X, T.D FROM T1 T", []string{"X<-DB.PUBLIC.T1.A plain", "D<-DB.PUBLIC.T1.D plain"}},
		{"SELECT A + B AS S FROM T1", []string{"S<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B"}},
		// An unaliased expression is named by its source text from the node's
		// Loc, which for a binary expression starts at the operator.
		{"SELECT A + B FROM T1", []string{"+ B<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B"}},
		{"SELECT UPPER(A) FROM T1", []string{"UPPER(A)<-DB.PUBLIC.T1.A"}},
		{"SELECT * FROM T3", []string{"E<-DB.PUBLIC.T3.E plain", "F<-DB.PUBLIC.T3.F plain"}},
		{"SELECT * FROM OTHER.T1", []string{"Z<-DB.OTHER.T1.Z plain"}},
		{`SELECT "a" FROM "lower"`, []string{"a<-DB.PUBLIC.lower.a plain"}},
		// Star transforms apply in the order ILIKE, EXCLUDE, REPLACE, RENAME.
		{"SELECT * ILIKE '_' EXCLUDE (B) REPLACE (E AS A) RENAME (C AS X) FROM T1, T3", []string{"A<-DB.PUBLIC.T3.E", "X<-DB.PUBLIC.T1.C plain", "D<-DB.PUBLIC.T1.D plain", "E<-DB.PUBLIC.T3.E plain", "F<-DB.PUBLIC.T3.F plain"}},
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
		{"WITH T1 AS (SELECT E FROM T3) SELECT * FROM T1", []string{"E<-DB.PUBLIC.T3.E plain"}},
		{"WITH RECURSIVE R (X, Y) AS (SELECT A, B FROM T1 UNION ALL SELECT Y, X FROM R) SELECT * FROM R", []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B plain", "Y<-DB.PUBLIC.T1.A,DB.PUBLIC.T1.B plain"}},
		// A derived column list renames the relation's columns in order.
		{"SELECT X FROM (SELECT A, B FROM T1) AS D(X, Y)", []string{"X<-DB.PUBLIC.T1.A plain"}},
		{"SELECT * FROM (SELECT A, B FROM T1) AS D(X, Y)", []string{"X<-DB.PUBLIC.T1.A plain", "Y<-DB.PUBLIC.T1.B plain"}},
		{"SELECT D.X, E.Q FROM (SELECT A FROM T1) AS D(X) JOIN (SELECT * FROM T3) AS E(Q, R) ON TRUE", []string{"X<-DB.PUBLIC.T1.A plain", "Q<-DB.PUBLIC.T3.E plain"}},
		{"SELECT * FROM (SELECT A FROM T1) AS D(X) NATURAL JOIN (SELECT E FROM T3) AS E(X)", []string{"X<-DB.PUBLIC.T1.A,DB.PUBLIC.T3.E plain"}},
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

func TestResolveQuerySpanNestedExpressionsLinear(t *testing.T) {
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

func TestResolveQuerySpanSubqueryScope(t *testing.T) {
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

func TestResolveQuerySpanAccessTables(t *testing.T) {
	span, err := resolveSpan(t, "WITH C AS (SELECT A FROM T1) SELECT * FROM C WHERE EXISTS (SELECT 1 FROM OTHER.T1)")
	require.NoError(t, err)
	require.Equal(t, analysis.ColumnSet{
		{Database: "DB", Schema: "PUBLIC", Table: "T1"}: true,
		{Database: "DB", Schema: "PUBLIC", Table: "C"}:  true,
		{Database: "DB", Schema: "OTHER", Table: "T1"}:  true,
	}, span.SourceColumns)
}

func TestResolveQuerySpanNonQuery(t *testing.T) {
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
	// The tables a statement reads are the TableRefs under it, so a DELETE's
	// target is not among them.
	span, err := resolveSpan(t, "DELETE FROM T1 WHERE A IN (SELECT E FROM T3)")
	require.NoError(t, err)
	require.Equal(t, analysis.ColumnSet{
		{Database: "DB", Schema: "PUBLIC", Table: "T3"}: true,
	}, span.SourceColumns)
}

func TestResolveQuerySpanErrors(t *testing.T) {
	// A resolver error comes back inside a ResolveError with the accessed tables.
	_, err := resolveSpan(t, "SELECT A FROM NOPE")
	var resolveErr *analysis.ResolveError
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
		"SELECT $5 FROM T3":                                   "column position $5 is invalid: the FROM clause only returns 2 columns",
		"SELECT A FROM T1 UNION SELECT * FROM T3":             "the number of columns in the left part of the set operation returns 1 fields, but the right part returns 2 fields",
		"SELECT A FROM T1 UNION SELECT NOPE FROM T3":          "failed to extract the right part of the set operation",
		"WITH C (X, Y) AS (SELECT A FROM T1) SELECT * FROM C": `the number of columns in the CTE "C" returns 1 fields, but the column list returns 2 fields`,
		"SELECT * FROM T1 PIVOT (SUM(A) FOR B IN ('x')) AS P": "PIVOT/UNPIVOT table sources are not supported",
		"SELECT * FROM T1 UNPIVOT (V FOR K IN (A))":           "PIVOT/UNPIVOT table sources are not supported",
		"SELECT * FROM T1 MATCH_RECOGNIZE (MEASURES FIRST(A) AS SECRET ONE ROW PER MATCH PATTERN (X) DEFINE X AS TRUE)":                  "MATCH_RECOGNIZE table sources are not supported",
		"SELECT A FROM T1 MATCH_RECOGNIZE (MEASURES FIRST(A) AS SECRET ALL ROWS PER MATCH PATTERN (X) DEFINE X AS TRUE) M":               "MATCH_RECOGNIZE table sources are not supported",
		"SELECT * FROM (SELECT A, B FROM T1) MATCH_RECOGNIZE (PARTITION BY B MEASURES LAST(A) AS SECRET PATTERN (X+) DEFINE X AS A > 0)": "MATCH_RECOGNIZE table sources are not supported",
		"SHOW TABLES ->> SELECT * FROM $1":                                          "result-pipe (->>) statements are not supported",
		"SELECT * FROM T1 ->> SELECT * FROM $1":                                     "result-pipe (->>) statements are not supported",
		"SELECT * FROM (VALUES (1, 2)) AS V(A, B)":                                  "unsupported query node type",
		"WITH R AS (SELECT A FROM T1 UNION ALL SELECT A, B FROM R) SELECT * FROM R": "recursive clause",
	} {
		_, err := resolveSpan(t, sql)
		require.ErrorAsf(t, err, &resolveErr, "%s", sql)
		require.ErrorContainsf(t, err, want, "%s", sql)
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
