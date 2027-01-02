package driver

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/cassandra/internal/testcontainer"
	"github.com/bytebase/omni/driver"
)

// TestDump holds the dump of testdata/dump/corpus.cql to testdata/dump/keyspace.cql,
// and restores it into an empty keyspace, which then syncs as the first did.
func TestDump(t *testing.T) {
	ctx := context.Background()
	d := openDriver(t)
	executeCorpus(t, d, mustRead(t, filepath.Join("testdata", "dump", "corpus.cql")))
	source, err := d.SyncDatabase(ctx)
	require.NoError(t, err)

	var dump strings.Builder
	require.NoError(t, d.Dump(ctx, &dump, source))
	writeOrCompareBytes(t, filepath.Join("testdata", "dump", "keyspace.cql"), []byte(dump.String()))

	testcontainer.Reset(t, createTestKeyspace)
	_, err = d.Execute(ctx, dump.String(), driver.ExecuteOptions{})
	require.NoError(t, err)
	restored, err := d.SyncDatabase(ctx)
	require.NoError(t, err)
	require.Empty(t, cmp.Diff(source, restored, protocmp.Transform()))
}
