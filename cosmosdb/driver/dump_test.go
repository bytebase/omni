package driver

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/cosmosdb/internal/testcontainer"
	metadatapb "github.com/bytebase/omni/metadata"
)

var update = flag.Bool("update", false, "rewrite testdata/dump/database.json from this run")

// TestDump holds the dump of the containers testdata/dump/corpus.json creates to
// testdata/dump/database.json, and restores it over the deleted containers, which
// sync as before.
func TestDump(t *testing.T) {
	ctx := context.Background()
	client := OpenTapeEmulator(t)
	d := &Driver{client: client, databaseName: testcontainer.SpareDatabase}
	corpus, err := os.ReadFile(filepath.Join("testdata", "dump", "corpus.json"))
	require.NoError(t, err)
	createContainers(t, client, corpus)
	source, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	var dump bytes.Buffer
	require.NoError(t, d.Dump(ctx, &dump, source))
	golden := filepath.Join("testdata", "dump", "database.json")
	if *update {
		require.NoError(t, os.WriteFile(golden, dump.Bytes(), 0o644))
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(want), dump.String())

	deleteContainers := func() {
		for _, table := range source.Schemas[0].Tables {
			require.NoError(t, client.deleteContainer(testcontainer.SpareDatabase, table.Name))
		}
	}
	deleteContainers()
	createContainers(t, client, dump.Bytes())
	restored, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	if diff := cmp.Diff(source, restored, protocmp.Transform()); diff != "" {
		t.Errorf("the restored containers differ (-source +restored):\n%s", diff)
	}
	deleteContainers()
}

// createContainers sends the request of each container of a dump.
func createContainers(t *testing.T, client *tapeClient, requests []byte) {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(requests))
	for {
		var body json.RawMessage
		err := decoder.Decode(&body)
		if errors.Is(err, io.EOF) {
			return
		}
		require.NoError(t, err)
		var compact bytes.Buffer
		require.NoError(t, json.Compact(&compact, body))
		require.NoError(t, client.createContainer(testcontainer.SpareDatabase, compact.String()))
	}
}

func TestDumpWithoutDefinition(t *testing.T) {
	err := (&Driver{}).Dump(context.Background(), &bytes.Buffer{}, &metadatapb.DatabaseSchemaMetadata{
		Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{{Name: "items"}}}},
	})
	require.ErrorContains(t, err, "items")
}
