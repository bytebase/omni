package driver

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/spanner/internal/testcontainer"
	"github.com/bytebase/omni/spanner/parser"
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
	// Every statement the server states is in the dump. A foreign key it states
	// before the table it references is moved, which the restore below checks.
	stated, err := source.client.GetDatabaseDdl(ctx, source.databasePath(""))
	a.NoError(err)
	a.Len(synced.Statements, len(stated))
	script := statementTexts(dumped)
	for _, statement := range stated {
		if !strings.Contains(statement, "Forward") {
			a.Contains(script, statement)
		}
	}

	testcontainer.Create(t, "restoretarget", "corpus", nil, nil)
	target := openDriver(t, "restoretarget", "corpus")
	defer target.Close()
	_, err = target.Execute(ctx, dumped, driver.ExecuteOptions{})
	a.NoError(err)
	restored, err := target.SyncDatabase(ctx)
	a.NoError(err)
	a.Empty(cmp.Diff(synced, restored, protocmp.Transform()))
	a.Equal(dumped, dumpOf(t, restored))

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

func statementTexts(script string) []string {
	var texts []string
	for _, segment := range parser.Split(script) {
		if !segment.Empty() {
			texts = append(texts, strings.TrimSpace(segment.Text))
		}
	}
	return texts
}
