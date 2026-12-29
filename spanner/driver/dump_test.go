package driver

import (
	"context"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	spanneranalysis "github.com/bytebase/omni/spanner/analysis"
	"github.com/bytebase/omni/spanner/internal/testcontainer"
)

// TestDump syncs the fixture database and holds its dump to
// testdata/dump/fixture.sql.
func TestDump(t *testing.T) {
	d := openFixture(t, "dump")
	defer d.Close()
	dumpGolden(t, dump(t, d), filepath.Join("testdata", "dump", "fixture.sql"))
}

// TestDumpRestores creates testdata/dump/corpus.sql, syncs it, applies its dump
// to an empty database of the same name, and syncs that one. A dump the server
// refuses, or one that loses something the server states, fails here. testdata
// holds the first sync and its dump.
func TestDumpRestores(t *testing.T) {
	a := require.New(t)
	ctx := context.Background()
	corpus, err := os.ReadFile(filepath.Join("testdata", "dump", "corpus.sql"))
	a.NoError(err)
	testcontainer.Create(t, "restoresource", "corpus", nil, nil)
	source := openDriver(t, "restoresource", "corpus")
	defer source.Close()
	_, err = source.Execute(ctx, string(corpus), driver.ExecuteOptions{})
	a.NoError(err)

	synced, err := source.SyncDatabase(ctx)
	a.NoError(err)
	syncGolden(t, synced, filepath.Join("testdata", "sync", "corpus.json"))
	dumped := dumpOf(t, synced)
	dumpGolden(t, dumped, filepath.Join("testdata", "dump", "restored.sql"))
	testcontainer.Create(t, "restoretarget", "corpus", nil, nil)
	target := openDriver(t, "restoretarget", "corpus")
	defer target.Close()
	_, err = target.Execute(ctx, dumped, driver.ExecuteOptions{})
	a.NoError(err)
	restored, err := target.SyncDatabase(ctx)
	a.NoError(err)
	a.Empty(cmp.Diff(synced, restored, protocmp.Transform()))
	a.Equal(dumped, dumpOf(t, restored))
	// The server states the same DDL for both, so the sync reads all of it. The
	// names it gave the constraints without one are written out.
	statements := stated(t, target)
	for i, statement := range statements {
		statements[i] = generatedName.ReplaceAllString(statement, "")
	}
	a.ElementsMatch(stated(t, source), statements)

	// A dump of less than the server holds leaves out only that.
	for _, schema := range restored.Schemas {
		schema.Views = nil
	}
	restored.Schemas = slices.DeleteFunc(restored.Schemas, func(schema *metadatapb.SchemaMetadata) bool {
		return schema.Name == "sales"
	})
	narrowed := dumpOf(t, restored)
	a.NotContains(narrowed, "CREATE VIEW")
	a.NotContains(narrowed, "CREATE SCHEMA sales")
	a.NotContains(narrowed, "CREATE SEQUENCE sales.")
	a.Contains(narrowed, "CREATE SEQUENCE")
}

// TestDefinitions writes each object of the corpus's sync by itself. The dump
// TestDumpRestores restores holds the same statements.
func TestDefinitions(t *testing.T) {
	restored, err := os.ReadFile(filepath.Join("testdata", "dump", "restored.sql"))
	require.NoError(t, err)
	var got strings.Builder
	write := func(text string, err error) {
		require.NoError(t, err)
		got.WriteString(text)
	}
	corpus := readGolden(t, filepath.Join("testdata", "sync", "corpus.json"))
	definitions := spanneranalysis.Engine.Definitions()
	for _, schema := range corpus.Schemas {
		for _, sequence := range schema.Sequences {
			write(definitions.Sequence(schema.Name, sequence))
		}
		for _, table := range schema.Tables {
			write(definitions.Table(schema.Name, table, nil))
		}
		for _, view := range schema.Views {
			write(definitions.View(schema.Name, view))
		}
	}
	var want []string
	for _, statement := range strings.SplitAfter(string(restored), ";\n") {
		for _, kind := range []string{"CREATE SEQUENCE", "CREATE TABLE", "CREATE INDEX", "CREATE UNIQUE", "CREATE SEARCH", "CREATE VECTOR", "CREATE VIEW", "ALTER TABLE"} {
			if strings.HasPrefix(statement, kind) {
				want = append(want, statement)
			}
		}
	}
	require.ElementsMatch(t, append(want, ""), strings.SplitAfter(got.String(), ";\n"))

	dumped, err := definitions.Database(corpus, analysis.DefinitionOptions{})
	require.NoError(t, err)
	require.Equal(t, string(restored), dumped)
	sales, err := definitions.Schema(corpus.Schemas[1])
	require.NoError(t, err)
	require.True(t, strings.HasPrefix(sales, "CREATE SCHEMA sales;\nCREATE SEQUENCE sales.Ids "), sales)
}

// dump syncs d and returns its dump.
func dump(t *testing.T, d *Driver) string {
	t.Helper()
	metadata, err := d.SyncDatabase(context.Background())
	require.NoError(t, err)
	return dumpOf(t, metadata)
}

// dumpOf returns the dump of metadata, which needs no connection.
func dumpOf(t *testing.T, metadata *metadatapb.DatabaseSchemaMetadata) string {
	t.Helper()
	var b strings.Builder
	require.NoError(t, (&Driver{}).Dump(context.Background(), &b, metadata))
	return b.String()
}

// dumpGolden holds a dump to a golden file, or writes it with -update.
func dumpGolden(t *testing.T, got, golden string) {
	t.Helper()
	if *update {
		require.NoError(t, os.WriteFile(golden, []byte(got), 0o644))
		return
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(want), got)
}

// generatedName is the name the server gives a constraint without one.
var generatedName = regexp.MustCompile(`CONSTRAINT (FK|CK)_Unnamed_\w+ `)

// stated returns the DDL the server states for d's database.
func stated(t *testing.T, d *Driver) []string {
	t.Helper()
	statements, err := d.client.(*tapeClient).GetDatabaseDdl(context.Background(), d.databasePath(""))
	require.NoError(t, err)
	return statements
}
