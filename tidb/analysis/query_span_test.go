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
	"github.com/bytebase/omni/tidb/analysis"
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
		},
		Views: []*metadata.ViewMetadata{
			{Name: "v", Definition: "SELECT a, b + c AS bc FROM t1"},
			{Name: "cycle1", Definition: "SELECT * FROM cycle2"},
			{Name: "cycle2", Definition: "SELECT * FROM cycle1"},
			{Name: "mixed", Definition: "SELECT * FROM t1, mysql.user"},
			{Name: "stale", Definition: "SELECT `db`.`t1`.`gone` AS `gone` FROM `db`.`t1`"},
		},
	}},
}, {
	Name: "mysql",
	Schemas: []*metadata.SchemaMetadata{{
		Tables: []*metadata.TableMetadata{
			table("user", "host", "user"),
		},
	}},
}}

// testCatalog is testMetadata's catalog; names match exactly.
func testCatalog() omnianalysis.Catalog {
	return omnianalysis.Catalog{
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
		{"SELECT bc FROM v", []string{"bc<-db.t1.b,db.t1.c"}, ""},
		{"WITH x(k) AS (SELECT d FROM t2) SELECT k FROM x", []string{"k<-db.t2.d plain"}, ""},
		{"SELECT a FROM t1 UNION SELECT d FROM t2", []string{"a<-db.t1.a,db.t2.d plain"}, ""},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			span, err := resolve(t, tc.statement)
			require.NoError(t, err)
			require.Equal(t, omnianalysis.Select, span.Type)
			require.Equal(t, tc.results, renderResults(span))
			require.Nil(t, span.NotFoundError)
		})
	}
}

func TestResolveQuerySpanNotFound(t *testing.T) {
	span, err := resolve(t, "SELECT nope FROM t1")
	require.NoError(t, err)
	require.Empty(t, span.Results)
	require.Equal(t, "db.t1.", renderSet(span.SourceColumns))
	require.EqualError(t, span.NotFoundError, "resource not found: database: , table: , column: nope, err: cannot find the column ref")

	span, err = resolve(t, "SELECT * FROM missing")
	require.NoError(t, err)
	require.EqualError(t, span.NotFoundError, "resource not found: database: db, schema: , table: missing")
}

// TestResolveQuerySpanView: a view is the statement's own table, and what the
// view reads is behind it, also when the view outruns the synced metadata and
// the caller re-syncs what it reads.
func TestResolveQuerySpanView(t *testing.T) {
	span, err := resolve(t, "SELECT * FROM v")
	require.NoError(t, err)
	require.Equal(t, "db.v.", renderSet(span.SourceColumns))
	require.Equal(t, "db.t1.", renderSet(span.TablesBehindViews))

	span, err = resolve(t, "SELECT * FROM stale")
	require.NoError(t, err)
	require.NotNil(t, span.NotFoundError)
	require.Equal(t, "db.stale.", renderSet(span.SourceColumns))
	require.Equal(t, "db.t1.", renderSet(span.TablesBehindViews))

	span, err = resolve(t, "SELECT * FROM stale JOIN t1")
	require.NoError(t, err)
	require.NotNil(t, span.NotFoundError)
	require.Equal(t, "db.stale.,db.t1.,db.t1.gone", renderSet(span.SourceColumns), "a table the statement names anchors the access check")
}

func TestResolveQuerySpanErrors(t *testing.T) {
	_, err := resolve(t, "SELECT * FROM t1, mysql.user")
	require.ErrorIs(t, err, analysis.ErrMixUserSystemTables)

	// A system table counts only when the catalog has it, so one the catalog
	// lacks is a missing table instead.
	span, err := resolve(t, "SELECT * FROM t1, mysql.db")
	require.NoError(t, err)
	require.EqualError(t, span.NotFoundError, "resource not found: database: mysql, schema: , table: db")

	// The tables behind a view are among the tables a query reads, so a
	// view over user and system tables mixes them in the query itself.
	_, err = resolve(t, "SELECT * FROM mixed")
	require.ErrorIs(t, err, analysis.ErrMixUserSystemTables)
	require.EqualError(t, err, "cannot access user and system tables at the same time")

	_, err = resolve(t, "SELECT * FROM cycle1")
	require.ErrorContains(t, err, `cyclic view reference detected while resolving "cycle1"`)

	boom := errors.New("boom")
	_, err = querySpan("SELECT * FROM t1", "db", omnianalysis.Catalog{
		GetDatabase: func(context.Context, string) (*omnianalysis.Database, error) { return nil, boom },
	})
	require.ErrorIs(t, err, boom)
	require.EqualError(t, err, `failed to extract table source from FROM clause: failed to get database metadata for "db": boom`)
}

func TestResolveQuerySpanNonQueries(t *testing.T) {
	tests := []struct {
		statement string
		queryType omnianalysis.QueryType
		analyze   bool
		sources   string
	}{
		{"SELECT * FROM mysql.user", omnianalysis.SelectInfoSchema, false, "mysql.user."},
		{"EXPLAIN SELECT * FROM t1", omnianalysis.Explain, false, "db.t1."},
		{"EXPLAIN ANALYZE SELECT * FROM t1", omnianalysis.Select, true, "db.t1."},
		{"SHOW TABLES", omnianalysis.SelectInfoSchema, false, ""},
		{"UPDATE t1 SET a = 1", omnianalysis.DML, false, "db.t1."},
		{"CREATE TABLE t3 (a INT)", omnianalysis.DDL, false, ""},
		{"INSERT INTO t2 VALUES ((SELECT a FROM t1), 1)", omnianalysis.DML, false, "db.t1.,db.t2."},
		{"VALUES ROW((SELECT a FROM t1))", omnianalysis.Select, false, "db.t1."},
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

func TestResolveQuerySpanStaleMetadataAndMissingTable(t *testing.T) {
	staleMetadata := &metadata.DatabaseSchemaMetadata{
		Name: "cif",
		Schemas: []*metadata.SchemaMetadata{{
			Name: "",
			Tables: []*metadata.TableMetadata{{
				Name: "known_tbl",
				Columns: []*metadata.ColumnMetadata{
					{Name: "id"},
					{Name: "existing_col"},
					{Name: "create_time"},
				},
			}},
		}},
	}
	catalog := buildTiDBCatalog([]*metadata.DatabaseSchemaMetadata{staleMetadata})

	// Missing column surfaces NotFoundError on the span and keeps FROM table in SourceColumns.
	span, err := querySpan("SELECT distribute_level FROM known_tbl ORDER BY create_time DESC", "cif", catalog)
	require.NoError(t, err)
	require.NotNil(t, span.NotFoundError)
	require.NotNil(t, span.NotFoundError.Column)
	require.Equal(t, "distribute_level", *span.NotFoundError.Column)
	require.Equal(t, "cif.known_tbl.", renderSet(span.SourceColumns))

	// Missing table alone populates SourceColumns with the missing table's database.
	span, err = querySpan("SELECT name FROM missing_tbl", "cif", catalog)
	require.NoError(t, err)
	require.NotNil(t, span.NotFoundError)
	require.NotNil(t, span.NotFoundError.Table)
	require.Equal(t, "missing_tbl", *span.NotFoundError.Table)
	require.NotEmpty(t, span.SourceColumns)
	require.Contains(t, renderSet(span.SourceColumns), "cif.")

	// Missing table in UNION is unioned with known access tables.
	span, err = querySpan("SELECT id FROM known_tbl UNION SELECT id FROM missing_tbl", "cif", catalog)
	require.NoError(t, err)
	require.NotNil(t, span.NotFoundError)
	require.Equal(t, omnianalysis.ColumnSet{
		{Database: "cif", Table: "known_tbl"}:   true,
		{Database: "cif", Table: "missing_tbl"}: true,
	}, span.SourceColumns)
}

func TestResolveQuerySpanNamesAreCaseInsensitive(t *testing.T) {
	catalog := buildTiDBCatalog([]*metadata.DatabaseSchemaMetadata{{
		Name: "db",
		Schemas: []*metadata.SchemaMetadata{{
			Name: "",
			Tables: []*metadata.TableMetadata{
				{Name: "c", Columns: []*metadata.ColumnMetadata{{Name: "s"}}},
				{Name: "sec", Columns: []*metadata.ColumnMetadata{{Name: "secret"}}},
			},
		}},
	}})
	for _, statement := range []string{
		"WITH C AS (SELECT secret AS s FROM sec) SELECT s FROM c",
		"WITH C AS (SELECT secret AS s FROM sec) SELECT * FROM c",
		"WITH C AS (SELECT secret AS s FROM sec) SELECT c.* FROM c",
		"WITH C AS (SELECT secret AS s FROM sec) SELECT C.s FROM c",
		"WITH RECURSIVE C AS (SELECT secret AS s, 1 AS n FROM sec UNION ALL SELECT s, n + 1 FROM c WHERE n < 2) SELECT s FROM c",
		"SELECT SEC.* FROM sec",
		"SELECT DB.sec.* FROM sec",
		"SELECT DB.SEC.secret FROM sec",
	} {
		t.Run(statement, func(t *testing.T) {
			span, err := querySpan(statement, "db", catalog)
			require.NoError(t, err)
			require.Nil(t, span.NotFoundError)
			require.Len(t, span.Results, 1)
			require.Equal(t, omnianalysis.ColumnSet{
				{Database: "db", Table: "sec", Column: "secret"}: true,
			}, span.Results[0].SourceColumns)
		})
	}
}

func TestResolveQuerySpanResolvesNearestScopeFirst(t *testing.T) {
	catalog := buildTiDBCatalog([]*metadata.DatabaseSchemaMetadata{{
		Name: "db",
		Schemas: []*metadata.SchemaMetadata{{
			Name: "",
			Tables: []*metadata.TableMetadata{
				{Name: "pub", Columns: []*metadata.ColumnMetadata{{Name: "v"}}},
				{Name: "sec", Columns: []*metadata.ColumnMetadata{{Name: "v"}}},
				{Name: "d", Columns: []*metadata.ColumnMetadata{{Name: "k"}}},
			},
		}},
	}})
	tests := []struct {
		statement string
		wantTable string
	}{
		{"SELECT (SELECT v FROM sec LIMIT 1) AS r FROM pub", "sec"},
		{"SELECT (SELECT v FROM sec LIMIT 1) AS r FROM (SELECT 1 AS v) x", "sec"},
		{"SELECT (SELECT x.v FROM sec x LIMIT 1) AS r FROM pub x", "sec"},
		{"SELECT (SELECT t.* FROM sec AS t JOIN d AS x ON TRUE LIMIT 1) AS r FROM pub AS t", "sec"},
		{"SELECT (SELECT t.* FROM sec AS t JOIN d AS x ON TRUE LIMIT 1) AS r FROM pub AS T", "sec"},
		{"SELECT (SELECT pub.v FROM sec LIMIT 1) AS r FROM pub", "pub"},
		{"SELECT (SELECT v FROM d LIMIT 1) AS r FROM pub", "pub"},
	}
	for _, tc := range tests {
		t.Run(tc.statement, func(t *testing.T) {
			span, err := querySpan(tc.statement, "db", catalog)
			require.NoError(t, err)
			require.Nil(t, span.NotFoundError)
			require.Len(t, span.Results, 1)
			require.Equal(t, omnianalysis.ColumnSet{
				{Database: "db", Table: tc.wantTable, Column: "v"}: true,
			}, span.Results[0].SourceColumns)
		})
	}
}
