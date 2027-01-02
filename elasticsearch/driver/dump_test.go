package driver

import (
	"bytes"
	"context"
	"path/filepath"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// TestDump holds the dump of testdata/dump.http to testdata/dump/database.http,
// and restores it over the deleted indices, which sync as before.
func TestDump(t *testing.T) {
	ctx := context.Background()
	d := openDriver(t)
	executeCorpus(t, d, mustRead(t, filepath.Join("testdata", "dump.http")))
	source, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	var dump bytes.Buffer
	require.NoError(t, d.Dump(ctx, &dump, source))
	writeOrCompareBytes(t, filepath.Join("testdata", "dump", "database.http"), dump.Bytes())

	for _, table := range source.Schemas[0].Tables {
		if !table.SkipDump {
			_, err := d.Execute(ctx, "DELETE /"+table.Name, driver.ExecuteOptions{})
			require.NoError(t, err)
		}
	}
	_, err = d.Execute(ctx, dump.String(), driver.ExecuteOptions{})
	require.NoError(t, err)
	restored, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	if diff := cmp.Diff(source, restored, protocmp.Transform(), protocmp.IgnoreFields(&metadatapb.TableMetadata{}, "data_size")); diff != "" {
		t.Errorf("the restored cluster differs (-source +restored):\n%s", diff)
	}
}

func TestDumpWithoutDefinition(t *testing.T) {
	err := (&Driver{}).Dump(context.Background(), &bytes.Buffer{}, &metadatapb.DatabaseSchemaMetadata{
		Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{{Name: "alpha"}}}},
	})
	require.ErrorContains(t, err, "alpha")
}
