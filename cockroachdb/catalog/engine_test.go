package catalog

import (
	"context"
	"slices"
	"testing"

	"github.com/bytebase/omni/v1review/code"

	"github.com/stretchr/testify/require"

	omnianalysis "github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
)

func TestCockroachDBEngineMetadataMigration(t *testing.T) {
	ctx := context.Background()
	table := func(schema string) *metadatapb.SchemaMetadata {
		return &metadatapb.SchemaMetadata{Name: schema, Tables: []*metadatapb.TableMetadata{{
			Name:    "t",
			Columns: []*metadatapb.ColumnMetadata{{Name: "id", Type: "INT8", Position: 1}},
		}}}
	}
	to := &omnianalysis.Database{Metadata: &metadatapb.DatabaseSchemaMetadata{Schemas: []*metadatapb.SchemaMetadata{table("public"), table("archive")}}}

	migration, err := Engine.MetadataMigration(ctx, omnianalysis.MetadataMigrationRequest{To: to})
	require.NoError(t, err)
	want, err := MetadataMigration(nil, to.Metadata, MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Equal(t, want, migration)
	require.Contains(t, migration, "archive")

	migration, err = Engine.MetadataMigration(ctx, omnianalysis.MetadataMigrationRequest{To: to, SkipSchemas: []string{"archive"}})
	require.NoError(t, err)
	require.NotContains(t, migration, "archive")

	migration, err = Engine.MetadataMigration(ctx, omnianalysis.MetadataMigrationRequest{From: to, To: to})
	require.NoError(t, err)
	require.Empty(t, migration)
}

func TestCockroachSDLChangesReportOneReplacementPerRoutine(t *testing.T) {
	source := `CREATE TABLE public.t (id INT8 PRIMARY KEY, note STRING);
CREATE TABLE public.legacy (id INT8 PRIMARY KEY);
CREATE FUNCTION public.calc() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$;
`
	target := `CREATE TABLE public.t (id INT8 PRIMARY KEY);
CREATE FUNCTION public.calc() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 2 $$;
`
	findings, err := Engine.SDLChanges(context.Background(), omnianalysis.SDLMigrationRequest{Source: source, Target: target})
	if err != nil {
		t.Fatal(err)
	}
	var drops, replaces []string
	for _, finding := range findings {
		switch finding.Code {
		case code.SDLDropOperation:
			drops = append(drops, finding.Content)
		case code.SDLReplaceOperation:
			replaces = append(replaces, finding.Content)
		default:
			t.Fatalf("unexpected finding %+v", finding)
		}
	}
	slices.Sort(drops)
	if want := []string{"Dropping column from table 'public.t' will result in data loss.", "Dropping table 'public.legacy' will result in data loss."}; !slices.Equal(drops, want) {
		t.Fatalf("drops = %q", drops)
	}
	if want := []string{"Function 'public.calc' definition will be replaced."}; !slices.Equal(replaces, want) {
		t.Fatalf("replaces = %q", replaces)
	}

	sql, err := Engine.SDLMigration(context.Background(), omnianalysis.SDLMigrationRequest{Source: source, Target: source})
	if err != nil || sql != "" {
		t.Fatalf("unchanged schema: %q, %v", sql, err)
	}
}

func TestCockroachSDLChangesReportDroppedIndexes(t *testing.T) {
	source := `CREATE TABLE public.t (id INT8 PRIMARY KEY, name STRING, note STRING);
CREATE TABLE public.u (id INT8 PRIMARY KEY, name STRING);
CREATE UNIQUE INDEX t_name_key ON public.t (name);
CREATE INDEX t_note_idx ON public.t (note);
CREATE INDEX idx ON public.t (name, note);
`
	target := `CREATE TABLE public.t (id INT8 PRIMARY KEY, name STRING, note STRING);
CREATE TABLE public.u (id INT8 PRIMARY KEY, name STRING);
CREATE INDEX t_note_idx ON public.t (note DESC);
CREATE INDEX idx ON public.u (name);
`
	findings, err := Engine.SDLChanges(context.Background(), omnianalysis.SDLMigrationRequest{Source: source, Target: target})
	if err != nil {
		t.Fatal(err)
	}
	var contents []string
	for _, finding := range findings {
		contents = append(contents, finding.Content)
	}
	slices.Sort(contents)
	if want := []string{"Dropping index 'public.t@idx'.", "Dropping index 'public.t@t_name_key'."}; !slices.Equal(contents, want) {
		t.Fatalf("findings = %q", contents)
	}
}
