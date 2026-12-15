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
	"github.com/bytebase/omni/mysql/analysis"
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
		// MySQL does not join on an INVISIBLE column.
		{"SELECT * FROM i NATURAL JOIN t1", []string{"a<-db.i.a,db.t1.a plain", "c<-db.i.c,db.t1.c plain", "b<-db.t1.b plain"}, "db.i.a,db.i.c,db.t1.a,db.t1.c"},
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
		{"EXPLAIN ANALYZE SELECT * FROM t1", omnianalysis.Select, true, "db.t1."},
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
