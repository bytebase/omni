package analysis

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

func viewSchema() *metadatapb.DatabaseSchemaMetadata {
	meta := healthySchema()
	deps := []*metadatapb.DependencyColumn{{Schema: "public", Table: "t", Column: "ssn"}}
	meta.Schemas[0].Views = append(meta.Schemas[0].Views,
		&metadatapb.ViewMetadata{Name: "renamed", Definition: " SELECT t.id,\n    t.ssn AS s2\n   FROM public.t;", Columns: []*metadatapb.ColumnMetadata{column("cid", "int4"), column("s3", "text")}},
		&metadatapb.ViewMetadata{Name: "nested", Definition: "SELECT s3 AS s4 FROM public.renamed", Columns: []*metadatapb.ColumnMetadata{column("s4", "text")}},
		&metadatapb.ViewMetadata{Name: "unioned", Definition: "SELECT email AS x FROM public.t UNION ALL SELECT ssn FROM public.t", Columns: []*metadatapb.ColumnMetadata{column("x", "text")}},
		&metadatapb.ViewMetadata{Name: "ctes", Definition: "WITH c AS (SELECT ssn AS a FROM public.t) SELECT upper(c.a) AS x FROM c", Columns: []*metadatapb.ColumnMetadata{column("x", "text")}},
		&metadatapb.ViewMetadata{Name: "filtered", Definition: "SELECT id FROM public.t WHERE ssn = 'x'", Columns: []*metadatapb.ColumnMetadata{column("id", "int4")}},
		&metadatapb.ViewMetadata{Name: "calls", Definition: "SELECT public.reads_o() AS x", Columns: []*metadatapb.ColumnMetadata{column("x", "text")}},
		&metadatapb.ViewMetadata{Name: "degraded", Definition: "SELECT FROM WHERE", Columns: []*metadatapb.ColumnMetadata{column("a", "text")}, DependencyColumns: deps},
	)
	meta.Schemas[0].MaterializedViews = append(meta.Schemas[0].MaterializedViews,
		&metadatapb.MaterializedViewMetadata{Name: "degradedmv", Definition: "SELECT FROM WHERE", Columns: []*metadatapb.ColumnMetadata{column("a", "text")}, DependencyColumns: deps},
	)
	meta.Schemas[0].Functions = append(meta.Schemas[0].Functions, &metadatapb.FunctionMetadata{
		Name:       "reads_o",
		Signature:  "reads_o()",
		Definition: "CREATE FUNCTION public.reads_o() RETURNS text LANGUAGE sql AS $$ SELECT amt::text FROM public.o WHERE id = 1 $$",
	})
	return meta
}

func querySpansOf(t *testing.T, statement string, meta *metadatapb.DatabaseSchemaMetadata) *analysis.ResolvedSpan {
	t.Helper()
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{
		DefaultDatabase: "db",
		Catalog: analysis.Catalog{GetDatabase: func(context.Context, string) (*analysis.Database, error) {
			return &analysis.Database{Name: "db", Metadata: meta, ObjectCaseSensitive: true}, nil
		}},
	}, []analysis.QuerySpanStatement{{Text: statement}})
	require.NoError(t, err)
	require.Len(t, spans, 1)
	return spans[0]
}

func TestQuerySpansThroughViews(t *testing.T) {
	const ssn = "db.public.t.ssn"
	for _, tc := range []struct {
		statement string
		results   [][]string
	}{
		{"SELECT s3 FROM renamed", [][]string{{"db.public.renamed.s3", ssn}}},
		{"SELECT * FROM renamed", [][]string{{"db.public.renamed.cid", "db.public.t.id"}, {"db.public.renamed.s3", ssn}}},
		{"SELECT r.y FROM renamed r(x, y)", [][]string{{"db.public.renamed.s3", ssn}}},
		{"SELECT s4 FROM nested", [][]string{{"db.public.nested.s4", "db.public.renamed.s3", ssn}}},
		{"SELECT x FROM unioned", [][]string{{"db.public.t.email", ssn, "db.public.unioned.x"}}},
		{"SELECT x FROM ctes", [][]string{{"db.public.ctes.x", ssn}}},
		{"SELECT ssn FROM mv", [][]string{{"db.public.mv.ssn", ssn}}},
		{"SELECT to_jsonb(r) FROM renamed r", [][]string{{"db.public.renamed.cid", "db.public.renamed.s3", "db.public.t.id", ssn}}},
		{"WITH c AS (SELECT s3 FROM renamed) SELECT lower(s3) FROM c", [][]string{{"db.public.renamed.s3", ssn}}},
		{"SELECT id FROM filtered", [][]string{{"db.public.filtered.id", "db.public.t.id"}}},
		// A view omni cannot analyze reads every column it depends on.
		{"SELECT a FROM degraded", [][]string{{"db.public.degraded.a", ssn}}},
		{"SELECT a FROM degradedmv", [][]string{{"db.public.degradedmv.a", ssn}}},
		// Analysis fails on the unknown function, so the fallback resolves this.
		{"SELECT s3, no_such_function(s3) FROM renamed", [][]string{{"db.public.renamed.s3", ssn}, {"db.public.renamed.s3", ssn}}},
		{"SELECT *, no_such_function(1) FROM renamed", [][]string{{"db.public.renamed.cid", "db.public.t.id"}, {"db.public.renamed.s3", ssn}, {}}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			span := querySpansOf(t, tc.statement, viewSchema())
			got := make([][]string, 0, len(span.Results))
			for _, r := range span.Results {
				got = append(got, append([]string{}, columnNames(r.SourceColumns)...))
			}
			require.Equal(t, tc.results, got)
		})
	}
}

// A condition on a view's column tests the columns behind it; the view's own
// conditions and the functions it calls are the view's, and the tables a
// statement accesses are the ones it names.
func TestQuerySpansThroughViewsPredicates(t *testing.T) {
	span := querySpansOf(t, "SELECT cid FROM renamed WHERE s3 = 'x'", viewSchema())
	require.Equal(t, []string{"db.public.renamed.s3", "db.public.t.ssn"}, columnNames(span.PredicateColumns))
	require.Equal(t, []string{"db.public.renamed"}, columnNames(span.SourceColumns))

	span = querySpansOf(t, "SELECT id FROM filtered", viewSchema())
	require.Empty(t, span.PredicateColumns)

	span = querySpansOf(t, "SELECT x FROM calls", viewSchema())
	require.Empty(t, span.PredicateColumns)
	require.Equal(t, []string{"db.public.calls"}, columnNames(span.SourceColumns))
	require.Contains(t, columnNames(span.Results[0].SourceColumns), "db.public.o.amt")
}

// A view's column is plain when its definition, and that of every view it
// reads, selects the column plainly.
func TestQuerySpansThroughViewsPlainFields(t *testing.T) {
	meta := viewSchema()
	meta.Schemas[0].Views = append(meta.Schemas[0].Views,
		&metadatapb.ViewMetadata{Name: "overctes", Definition: "SELECT x AS y FROM public.ctes", Columns: []*metadatapb.ColumnMetadata{column("y", "text")}},
	)
	for _, tc := range []struct {
		statement string
		want      []bool
	}{
		{"SELECT s3 FROM renamed", []bool{true}},
		{"SELECT * FROM renamed", []bool{true, true}},
		{"SELECT s4 FROM nested", []bool{true}},
		{"SELECT x FROM unioned", []bool{true}},
		{"SELECT x FROM ctes", []bool{false}},
		{"SELECT * FROM ctes", []bool{false}},
		{"SELECT y FROM overctes", []bool{false}},
		{"SELECT s.x FROM (SELECT x FROM ctes) s", []bool{false}},
		{"SELECT a FROM degraded", []bool{false}},
	} {
		t.Run(tc.statement, func(t *testing.T) {
			span := querySpansOf(t, tc.statement, meta)
			var got []bool
			for _, r := range span.Results {
				got = append(got, r.IsPlainField)
			}
			require.Equal(t, tc.want, got)
		})
	}
}
