package analysis

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// sourcesCatalog has tables S.T, S."t" and PUBLIC.P, views over them and streams on
// them, one view that reads itself and one whose definition is not visible.
func sourcesCatalog() analysis.Catalog {
	columns := func(names ...string) []*metadata.ColumnMetadata {
		var out []*metadata.ColumnMetadata
		for _, name := range names {
			out = append(out, &metadata.ColumnMetadata{Name: name})
		}
		return out
	}
	database := &metadata.DatabaseSchemaMetadata{Name: "DB", Schemas: []*metadata.SchemaMetadata{
		{
			Name:           "S",
			Tables:         []*metadata.TableMetadata{{Name: "T", Columns: columns("ID", "NAME")}},
			ExternalTables: []*metadata.ExternalTableMetadata{{Name: "X", Columns: columns("VALUE")}},
			Views: []*metadata.ViewMetadata{
				{Name: "V", Columns: columns("N"), Definition: "CREATE VIEW V (N) AS SELECT NAME FROM T WHERE ID > 0"},
				{Name: "VV", Columns: columns("NN"), Definition: "create or replace secure view DB.S.VV as select N || 'x' as NN from V;"},
				{Name: "LOOP", Columns: columns("N"), Definition: "CREATE VIEW LOOP AS SELECT N FROM LOOP"},
				{Name: "HIDDEN", Columns: columns("N")},
				{Name: "BYPATH", Columns: columns("K"), Definition: "CREATE VIEW BYPATH AS SELECT K FROM P"},
			},
			MaterializedViews: []*metadata.MaterializedViewMetadata{
				{Name: "MV", Columns: columns("N"), Definition: "CREATE MATERIALIZED VIEW MV AS SELECT NAME AS N FROM T"},
			},
			Streams: []*metadata.StreamMetadata{
				{Name: "ST", TableName: "DB.S.T"},
				{Name: "SV", TableName: "DB.S.V"},
			},
		},
		{Name: "PUBLIC", Tables: []*metadata.TableMetadata{{Name: "P", Columns: columns("K")}}},
	}}
	return analysis.Catalog{
		ListDatabaseNames: func(context.Context) ([]string, error) { return []string{"DB"}, nil },
		GetDatabase: func(context.Context, string) (*analysis.Database, error) {
			return &analysis.Database{Name: "DB", Metadata: database, ObjectCaseSensitive: true}, nil
		},
	}
}

func sourcesSpan(sql string) (*analysis.ResolvedSpan, error) {
	spans, err := Engine.QuerySpans(context.Background(), analysis.QuerySpanRequest{DefaultDatabase: "DB", DefaultSchema: "S", Catalog: sourcesCatalog()}, []analysis.QuerySpanStatement{{Text: sql}})
	if err != nil {
		return nil, err
	}
	return spans[0], nil
}

// TestQuerySpanSources holds the span to naming what stands behind each kind of
// relation. The change columns and their order are an account's answers.
func TestQuerySpanSources(t *testing.T) {
	for _, tc := range []struct {
		sql  string
		want []string
	}{
		// A view's column is named beside every column it reads.
		{"SELECT * FROM V", []string{"N<-DB.S.T.NAME,DB.S.V.N plain"}},
		{"SELECT NN FROM VV", []string{"NN<-DB.S.T.NAME,DB.S.V.N,DB.S.VV.NN"}},
		{"SELECT N FROM MV", []string{"N<-DB.S.MV.N,DB.S.T.NAME plain"}},
		{"SELECT VALUE FROM X", []string{"VALUE<-DB.S.X.VALUE plain"}},
		// A name that is not in the current schema is looked for in PUBLIC.
		{"SELECT K FROM P", []string{"K<-DB.PUBLIC.P.K plain"}},
		// A stream has the columns of what it is on, and those of a change.
		{"SELECT * FROM ST", []string{"ID<-DB.S.T.ID plain", "NAME<-DB.S.T.NAME plain", "METADATA$ACTION<-", "METADATA$ISUPDATE<-", "METADATA$ROW_ID<-"}},
		{"SELECT * FROM SV", []string{"N<-DB.S.T.NAME,DB.S.V.N plain", "METADATA$ROW_ID<-", "METADATA$ACTION<-", "METADATA$ISUPDATE<-"}},
		{"SELECT ST.NAME FROM ST", []string{"NAME<-DB.S.T.NAME plain"}},
		{"SELECT * FROM T CHANGES (INFORMATION => DEFAULT) AT (OFFSET => -1)", []string{"ID<-DB.S.T.ID plain", "NAME<-DB.S.T.NAME plain", "METADATA$ACTION<-", "METADATA$ISUPDATE<-", "METADATA$ROW_ID<-"}},
	} {
		span, err := sourcesSpan(tc.sql)
		require.NoError(t, err, tc.sql)
		require.NoError(t, span.LookupFailure(), tc.sql)
		require.Equal(t, tc.want, render(span), tc.sql)
	}

	for sql, want := range map[string]string{
		"SELECT N FROM LOOP":   "reads itself",
		"SELECT N FROM HIDDEN": "the catalog has no definition of it",
		// A view finds its names in its own schema alone.
		"SELECT K FROM BYPATH": "schema: S, table: P",
	} {
		span, err := sourcesSpan(sql)
		if err == nil {
			err = span.LookupFailure()
		}
		require.ErrorContains(t, err, want, sql)
	}
}
