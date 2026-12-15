package analysis_test

import (
	"context"
	"errors"
	"sort"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	omnianalysis "github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/oceanbase/analysis"
)

// table is a synced table with the named columns.
func table(name string, columns ...string) *metadata.TableMetadata {
	table := &metadata.TableMetadata{Name: name}
	for _, column := range columns {
		table.Columns = append(table.Columns, &metadata.ColumnMetadata{Name: column})
	}
	return table
}

var testMetadata = []*metadata.DatabaseSchemaMetadata{{
	Name: "db",
	Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{
			table("t1", "a", "b", "c"),
			table("t2", "a", "d"),
			{Name: "i", Columns: []*metadata.ColumnMetadata{{Name: "a"}, {Name: "b", IsInvisible: true}, {Name: "c"}}},
		},
		Views: []*metadata.ViewMetadata{
			{Name: "v", Definition: "SELECT a, b + c AS bc FROM t1"},
			{Name: "cycle1", Definition: "SELECT * FROM cycle2"},
			{Name: "cycle2", Definition: "SELECT * FROM cycle1"},
			{Name: "mixed", Definition: "SELECT * FROM t1, mysql.user"},
		},
	}},
}}

// testCatalog is testMetadata's catalog; names match exactly.
func testCatalog() omnianalysis.Catalog {
	return omnianalysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"db"}, nil },
		GetDatabase: func(_ context.Context, name string) (*omnianalysis.Database, error) {
			for _, database := range testMetadata {
				if database.GetName() == name {
					return &omnianalysis.Database{Name: name, Metadata: database, ObjectCaseSensitive: true}, nil
				}
			}
			return nil, nil
		},
	}
}

// querySpan resolves statement on its own in database.
func querySpan(statement, database string, catalog omnianalysis.Catalog) (*omnianalysis.ResolvedSpan, error) {
	spans, err := analysis.Engine.QuerySpans(context.Background(),
		omnianalysis.QuerySpanRequest{DefaultDatabase: database, Catalog: catalog},
		[]omnianalysis.QuerySpanStatement{{Text: statement, Start: omnianalysis.Position{Line: 1, Column: 1}}})
	if err != nil {
		return nil, err
	}
	return spans[0], nil
}

func resolve(t *testing.T, statement string) (*omnianalysis.ResolvedSpan, error) {
	t.Helper()
	return querySpan(statement, "db", testCatalog())
}

func renderSet(set omnianalysis.ColumnSet) string {
	var out []string
	for c := range set {
		out = append(out, strings.Join([]string{c.Database, c.Table, c.Column}, "."))
	}
	sort.Strings(out)
	return strings.Join(out, ",")
}

func renderResults(span *omnianalysis.ResolvedSpan) []string {
	var out []string
	for _, r := range span.Results {
		s := r.Name + "<-" + renderSet(r.SourceColumns)
		if r.IsPlainField {
			s += " plain"
		}
		out = append(out, s)
	}
	return out
}

func TestResolveQuerySpanLineage(t *testing.T) {
	tests := []struct {
		statement  string
		results    []string
		predicates string
	}{
		{"SELECT * FROM t1", []string{"a<-db.t1.a plain", "b<-db.t1.b plain", "c<-db.t1.c plain"}, ""},
		{"SELECT a + b AS s FROM t1 WHERE c > 0", []string{"s<-db.t1.a,db.t1.b"}, "db.t1.c"},
		{"SELECT * FROM t1 JOIN t2 USING (a)", []string{"a<-db.t1.a,db.t2.a plain", "b<-db.t1.b plain", "c<-db.t1.c plain", "d<-db.t2.d plain"}, "db.t1.a,db.t2.a"},
		// MySQL returns the merged columns first, in the first table's order; RIGHT JOIN's first table is the right one.
		{"SELECT * FROM (SELECT b, a FROM t1) AS x JOIN t2 USING (a)", []string{"a<-db.t1.a,db.t2.a plain", "b<-db.t1.b plain", "d<-db.t2.d plain"}, "db.t1.a,db.t2.a"},
		{"SELECT * FROM (SELECT b, a FROM t1) AS x RIGHT JOIN t2 USING (a)", []string{"a<-db.t1.a,db.t2.a plain", "d<-db.t2.d plain", "b<-db.t1.b plain"}, "db.t1.a,db.t2.a"},
		{"SELECT * FROM (SELECT b, a FROM t1) AS x NATURAL RIGHT JOIN t2", []string{"a<-db.t1.a,db.t2.a plain", "d<-db.t2.d plain", "b<-db.t1.b plain"}, "db.t1.a,db.t2.a"},
		{"SELECT * FROM (SELECT b, a FROM t1) AS x NATURAL LEFT JOIN t2", []string{"a<-db.t1.a,db.t2.a plain", "b<-db.t1.b plain", "d<-db.t2.d plain"}, "db.t1.a,db.t2.a"},
		// FULL JOIN merged keys evaluate COALESCE(left, right) and are not plain fields.
		{"SELECT * FROM t1 FULL JOIN t2 USING (a)", []string{"a<-db.t1.a,db.t2.a", "b<-db.t1.b plain", "c<-db.t1.c plain", "d<-db.t2.d plain"}, "db.t1.a,db.t2.a"},
		{"SELECT * FROM (SELECT b, a FROM t1) AS x NATURAL FULL JOIN t2", []string{"a<-db.t1.a,db.t2.a", "b<-db.t1.b plain", "d<-db.t2.d plain"}, "db.t1.a,db.t2.a"},
		{"SELECT a, t1.a, t2.a FROM t1 FULL JOIN t2 USING (a)", []string{"a<-db.t1.a,db.t2.a", "a<-db.t1.a plain", "a<-db.t2.a plain"}, "db.t1.a,db.t2.a"},
		// A subquery's own tables come before the enclosing query's.
		{"SELECT (SELECT a FROM t2 LIMIT 1) AS x FROM t1", []string{"x<-db.t2.a plain"}, ""},
		{"SELECT (SELECT y.a FROM t2 AS y LIMIT 1) AS x FROM t1 AS y", []string{"x<-db.t2.a plain"}, ""},
		{"SELECT (SELECT d FROM t2 WHERE t2.a = t1.b LIMIT 1) AS x FROM t1", []string{"x<-db.t2.d plain"}, "db.t1.b,db.t2.a"},
		{"SELECT (SELECT b FROM t2 LIMIT 1) AS x FROM t1", []string{"x<-db.t1.b plain"}, ""},
		{"SELECT bc FROM v", []string{"bc<-db.t1.b,db.t1.c"}, ""},
		{"SELECT a, v.bc FROM v", []string{"a<-db.t1.a plain", "bc<-db.t1.b,db.t1.c"}, ""},
		{"SELECT s FROM (SELECT a + b AS s, c FROM t1) AS d", []string{"s<-db.t1.a,db.t1.b"}, ""},
		{"SELECT d.c FROM (SELECT a + b AS s, c FROM t1) AS d", []string{"c<-db.t1.c plain"}, ""},
		{"WITH x AS (SELECT a + b AS s FROM t1) SELECT s FROM x", []string{"s<-db.t1.a,db.t1.b"}, ""},
		{"WITH x(k) AS (SELECT d FROM t2) SELECT k FROM x", []string{"k<-db.t2.d plain"}, ""},
		{"SELECT a FROM t1 UNION SELECT d FROM t2", []string{"a<-db.t1.a,db.t2.d plain"}, ""},
		{"SELECT * FROM i", []string{"a<-db.i.a plain", "c<-db.i.c plain"}, ""},
		{"SELECT b FROM i WHERE b = 1", []string{"b<-db.i.b plain"}, "db.i.b"},
		{"SELECT x.* FROM i AS x JOIN t1 ON x.b = t1.b", []string{"a<-db.i.a plain", "c<-db.i.c plain"}, "db.i.b,db.t1.b"},
		// OceanBase joins on an INVISIBLE column, which the star leaves out.
		{"SELECT * FROM i NATURAL JOIN t1", []string{"a<-db.i.a,db.t1.a plain", "c<-db.i.c,db.t1.c plain"}, "db.i.a,db.i.b,db.i.c,db.t1.a,db.t1.b,db.t1.c"},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			span, err := resolve(t, tc.statement)
			require.NoError(t, err)
			require.Equal(t, omnianalysis.Select, span.Type)
			require.Equal(t, tc.results, renderResults(span))
			require.Equal(t, tc.predicates, renderSet(span.PredicateColumns))
			require.Nil(t, span.NotFoundError)
		})
	}
}

func TestResolveQuerySpanNotFound(t *testing.T) {
	span, err := resolve(t, "SELECT nope FROM t1")
	require.NoError(t, err)
	require.Empty(t, span.Results)
	require.Equal(t, "db.t1.", renderSet(span.SourceColumns))
	require.EqualError(t, span.NotFoundError, "resource not found: database: , table: , column: nope")

	span, err = resolve(t, "SELECT * FROM missing")
	require.NoError(t, err)
	require.EqualError(t, span.NotFoundError, "resource not found: database: db, schema: , table: missing")
}

func TestResolveQuerySpanErrors(t *testing.T) {
	_, err := resolve(t, "SELECT * FROM t1, mysql.user")
	require.ErrorIs(t, err, analysis.ErrMixUserSystemTables)

	_, err = resolve(t, "SELECT * FROM mixed")
	require.ErrorIs(t, err, analysis.ErrMixUserSystemTables)
	require.EqualError(t, err, `failed to get columns for view "mixed": failed to get query span for view: cannot access user and system tables at the same time`)

	_, err = resolve(t, "SELECT * FROM cycle1")
	require.ErrorContains(t, err, `cyclic view reference detected while resolving "cycle1"`)

	boom := errors.New("boom")
	_, err = querySpan("SELECT * FROM t1", "db", omnianalysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return nil, boom },
		GetDatabase:       func(context.Context, string) (*omnianalysis.Database, error) { return nil, nil },
	})
	require.ErrorIs(t, err, boom)
	require.EqualError(t, err, "failed to list databases: boom")
}

func TestResolveQuerySpanNonQueries(t *testing.T) {
	tests := []struct {
		statement string
		queryType omnianalysis.QueryType
		analyze   bool
		sources   string
	}{
		{"SELECT * FROM information_schema.tables", omnianalysis.SelectInfoSchema, false, ""},
		{"EXPLAIN SELECT * FROM t1", omnianalysis.Explain, false, "db.t1."},
		{"SHOW TABLES", omnianalysis.SelectInfoSchema, false, ""},
		{"UPDATE t1 SET a = 1", omnianalysis.DML, false, "db.t1."},
		{"CREATE TABLE t3 (a INT)", omnianalysis.DDL, false, "db.t3."},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			span, err := resolve(t, tc.statement)
			require.NoError(t, err)
			require.Equal(t, tc.queryType, span.Type)
			require.Equal(t, tc.analyze, span.ExplainAnalyze)
			require.Equal(t, tc.sources, renderSet(span.SourceColumns))
		})
	}
}

// TestResolveQuerySpanTableFunctions: the table sources OceanBase's grammar adds
// — UNNEST, RB_ITERATE and a table read from a location — are analyzed rather
// than refused as an unsupported source.
func TestResolveQuerySpanTableFunctions(t *testing.T) {
	for _, statement := range []string{
		"SELECT * FROM UNNEST(t1.a, t1.b) AS u(c, d)",
		"SELECT c FROM UNNEST(t1.a) AS u(c)",
		"SELECT * FROM RB_ITERATE(t1.a) AS x(v)",
		"SELECT * FROM SOURCE(TYPE = 's')",
		"SELECT * FROM 's'(FORMAT(TYPE = 'csv')) AS e",
		// A column of a source whose file schema is unknown resolves rather
		// than reading as a missing column.
		"SELECT a FROM SOURCE(TYPE = 's')",
		"SELECT e.a FROM 's'(FORMAT(TYPE = 'csv')) AS e",
		// A snapshot may read a table too.
		"SELECT * FROM t1 AS OF SNAPSHOT (SELECT max(a) FROM t1)",
		"LOAD DATA FROM SOURCE(TYPE = 's') INTO TABLE t1",
		"LOAD DATA FROM(SELECT a FROM SOURCE(TYPE = 's')) INTO TABLE t1",
		// Without a column alias list the outputs are the arguments.
		"SELECT * FROM t1, UNNEST(t1.a)",
		"SELECT * FROM RB_ITERATE(t1.a)",
		// A format value may read a table.
		"SELECT a FROM 's'(FORMAT(FIELD_DELIMITER = (SELECT a FROM t1)))",
		// Remote DUAL over a database link is a remote relation, not local 0-column DUAL.
		"SELECT r.x FROM `dual`@remote_link AS r",
		"FOR COLUMNS",
	} {
		if _, err := resolve(t, statement); err != nil {
			t.Errorf("ResolveQuerySpan(%q): %v", statement, err)
		}
	}
}

// TestResolveQuerySpanMethodOptClassified pins that a method_opt statement has a
// permission class: Bytebase's SQL service denies a statement left unknown, and
// this one is now parsed.
func TestResolveQuerySpanMethodOptClassified(t *testing.T) {
	span, err := resolve(t, "FOR COLUMNS")
	if err != nil {
		t.Fatalf("ResolveQuerySpan: %v", err)
	}
	if span.Type == omnianalysis.QueryTypeUnknown {
		t.Errorf("FOR COLUMNS is QueryTypeUnknown, want a class")
	}
}

// TestFlashbackAccessResources pins that FLASHBACK's restored table, and the
// name it is restored under, are access resources of the statement.
func TestFlashbackAccessResources(t *testing.T) {
	for _, tc := range []struct {
		statement string
		sources   string
	}{
		{"FLASHBACK TABLE db.t1 TO BEFORE DROP", "db.t1."},
		{"FLASHBACK TABLE db.t1 TO BEFORE DROP RENAME TO db.t2", "db.t1.,db.t2."},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			span, err := resolve(t, tc.statement)
			require.NoError(t, err)
			require.Equal(t, tc.sources, renderSet(span.SourceColumns))
		})
	}
}

// TestRemoteCatalogColumnDoesNotBindLocally pins that a four-part reference to
// another catalog never resolves to a same-named local table that is also in
// FROM.
func TestRemoteCatalogColumnDoesNotBindLocally(t *testing.T) {
	span, err := resolve(t, "SELECT c1.db.t1.a FROM c1.db.t1, db.t1")
	require.NoError(t, err)
	// The remote relation's columns are known only when the query runs, so the
	// reference reads no local column.
	require.Equal(t, []string{"a<-"}, renderResults(span))

	// The local reference, without a catalog, keeps the local table's column.
	span, err = resolve(t, "SELECT t1.a FROM c1.db.t1, db.t1")
	require.NoError(t, err)
	require.Equal(t, []string{"a<-db.t1.a plain"}, renderResults(span))
}

// TestRemoteAliasAndWildcardStayRemote pins that an alias-qualified reference to
// a remote relation resolves (its columns are unknown, not missing), and that a
// catalog-qualified wildcard never reports a same-named local table's columns.
func TestRemoteAliasAndWildcardStayRemote(t *testing.T) {
	span, err := resolve(t, "SELECT x.a FROM c1.db.t1 AS x")
	require.NoError(t, err)
	require.Equal(t, []string{"a<-"}, renderResults(span))

	span, err = resolve(t, "SELECT c1.db.t1.* FROM c1.db.t1, db.t1")
	require.NoError(t, err)
	require.Empty(t, span.Results)
	for resource := range span.SourceColumns {
		if resource.Table == "t1" && resource.Column != "" {
			t.Errorf("remote wildcard reported a local column: %s", renderSet(span.SourceColumns))
		}
	}
}

func TestRemoteUnknownDoesNotSwallowLocalLineage(t *testing.T) {
	// Unqualified and qualified references over catalog tables resolve.
	for _, sql := range []string{
		"SELECT a FROM c1.db.t1",
		"SELECT a FROM c1.db.t1 AS x",
		"SELECT (SELECT a) FROM c1.db.t1",
		"SELECT POSITION('b' IN a), ? FROM db.t1",
	} {
		span, err := resolve(t, sql)
		require.NoError(t, err, sql)
		require.Nil(t, span.NotFoundError, sql)
	}

	// Unknown remote/external relations must not wipe out local column lineage.
	for _, sql := range []string{
		"SELECT a FROM db.t1, other@remote_link",
		"SELECT (SELECT a FROM other@remote_link LIMIT 1) AS a FROM db.t1",
		"SELECT db.t1.a FROM db.t1, db.t1@remote_link",
	} {
		span, err := resolve(t, sql)
		require.NoError(t, err, sql)
		require.Nil(t, span.NotFoundError, sql)
		require.Equal(t, []string{"a<-db.t1.a plain"}, renderResults(span), sql)
	}

	// Qualified alias references (`db.x.a`, `c2.db.x.a`, `c1.db.t1.*` on aliased table) must not bind to the alias.
	for _, sql := range []string{
		"SELECT c2.db.x.a FROM c1.db.t1 AS x",
		"SELECT db.x.a FROM c1.db.t1 AS x",
		"SELECT c1.db.t1.* FROM c1.db.t1 AS x",
	} {
		span, err := resolve(t, sql)
		require.NoError(t, err, sql)
		require.NotNil(t, span.NotFoundError, sql)
	}
}

func TestTableCollectionLambdaAndAliasedCallArgLineage(t *testing.T) {
	span, err := resolve(t, "SELECT ARRAY_FILTER(x -> x > a, a) AS res FROM db.t1")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"res<-db.t1.a"}, renderResults(span))

	span, err = resolve(t, "SELECT STATISTICS(a zzz) AS s FROM db.t1")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"s<-db.t1.a"}, renderResults(span))

	span, err = resolve(t, "SELECT c.a FROM db.t1, TABLE(db.t1.a) AS c")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"a<-db.t1.a"}, renderResults(span))

	span, err = resolve(t, "SELECT c.element FROM db.t1, TABLE(db.t1.a) AS c")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"element<-db.t1.a"}, renderResults(span))

	// Inner unknown-column source shadows both outer known columns and outer lambda parameters.
	span, err = resolve(t, "SELECT (SELECT a FROM TABLE(b) c) AS res FROM db.t1")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"res<-db.t1.b"}, renderResults(span))

	span, err = resolve(t, "SELECT ARRAY_FILTER(x -> (SELECT x FROM TABLE(a) c), b) AS res FROM db.t1")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"res<-db.t1.a,db.t1.b"}, renderResults(span))

	// Outer lambda parameter still shadows outer known and unknown sources when inner query has no match.
	span, err = resolve(t, "SELECT ARRAY_FILTER(a -> (SELECT a + d FROM db.t2 WHERE 1=0), c) AS res FROM db.t1")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"res<-db.t1.c,db.t2.a,db.t2.d"}, renderResults(span))

	span, err = resolve(t, "SELECT ARRAY_FILTER(c -> (SELECT c + d FROM db.t2), b) AS res FROM db.t1")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"res<-db.t1.b,db.t2.d"}, renderResults(span))

	// Expression-backed TABLE(...) exposes runtime-determined column names while
	// retaining any column lineage from its argument expression.
	span, err = resolve(t, "SELECT c.element FROM TABLE(f()) c")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"element<-"}, renderResults(span))

	span, err = resolve(t, "SELECT c.element FROM db.t1, TABLE(f(db.t1.a)) c")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"element<-db.t1.a"}, renderResults(span))

	span, err = resolve(t, "SELECT element FROM db.t1, TABLE(f(db.t1.a)) c")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"element<-db.t1.a"}, renderResults(span))

	span, err = resolve(t, "SELECT a FROM db.t1, TABLE(f(db.t1.b)) c")
	require.NoError(t, err)
	require.Nil(t, span.NotFoundError)
	require.Equal(t, []string{"a<-db.t1.a plain"}, renderResults(span))

	span, err = resolve(t, "SELECT x.element FROM TABLE(f())")
	require.NoError(t, err)
	require.NotNil(t, span.NotFoundError)

	span, err = resolve(t, "SELECT c.element FROM db.t1, TABLE(f(db.t1.missing)) c")
	require.NoError(t, err)
	require.NotNil(t, span.NotFoundError)
}
