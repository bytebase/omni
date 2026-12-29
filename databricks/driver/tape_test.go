package driver

import (
	"context"
	"flag"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/databricks/deparse"
	"github.com/bytebase/omni/databricks/internal/testcontainer"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// openTape returns a driver whose client answers from t's tape. It is how the
// recorded tests reach the pinned workspace's answers with no environment and
// no service.
func openTape(t *testing.T) *Driver {
	t.Helper()
	client := testcontainer.Open(t)
	return &Driver{
		client: client,
		// The tape answers for cloud storage too.
		storage: &storage{transport: func(string) (http.RoundTripper, error) {
			return client.Config.HTTPTransport, nil
		}},
		warehouseID: testcontainer.WarehouseID,
		catalog:     testcontainer.Catalog,
	}
}

// The recorded tests. Their names are the tape names: one top-level test per
// file in testdata/tapes.
func TestSyncInstance(t *testing.T) {
	checkSyncInstance(t, openTape(t))
}

// corpusSchemas are the schemas testdata/dump/corpus.sql creates.
var corpusSchemas = []string{"omni_dump", "omni_dump_z"}

var update = flag.Bool("update", false, "write what the tapes answer into the goldens")

// TestDumpRestores writes the corpus, syncs it, dumps it, drops it, applies the
// dump, and syncs again. A dump the service refuses, or one that loses something
// the sync read, fails here. testdata holds the first sync and its dump. It
// leaves nothing in the workspace.
func TestDumpRestores(t *testing.T) {
	d := openTape(t)
	corpus, err := os.ReadFile(filepath.Join("testdata", "dump", "corpus.sql"))
	require.NoError(t, err)
	t.Cleanup(func() { dropCorpus(t, d) })
	dropCorpus(t, d)
	execute(t, d, string(corpus))
	// A view whose names resolve in the schema of the session that wrote it.
	session, err := d.Session(context.Background())
	require.NoError(t, err)
	defer func() { _ = session.Close() }()
	results, err := session.Query(context.Background(), "CREATE VIEW omni_dump.a_session AS SELECT recent.id FROM recent JOIN parent USING (id)", driver.QueryOptions{Schema: "omni_dump_z"})
	require.NoError(t, err)
	require.Len(t, results, 1)
	require.NoError(t, results[0].Err)

	source := syncCorpus(t, d)
	dumped := dump(t, d, source)
	syncGolden, dumpGolden := filepath.Join("testdata", "sync", d.catalog+".json"), filepath.Join("testdata", "dump", d.catalog+".sql")
	if *update {
		body, err := protojson.MarshalOptions{Indent: "  "}.Marshal(source)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(syncGolden, append(body, '\n'), 0o644))
		require.NoError(t, os.WriteFile(dumpGolden, []byte(dumped), 0o644))
	}
	body, err := os.ReadFile(syncGolden)
	require.NoError(t, err)
	want := &metadatapb.DatabaseSchemaMetadata{}
	require.NoError(t, protojson.Unmarshal(body, want))
	require.Empty(t, cmp.Diff(want, source, protocmp.Transform()))
	script, err := os.ReadFile(dumpGolden)
	require.NoError(t, err)
	require.Equal(t, string(script), dumped)

	dropCorpus(t, d)
	// The catalog is there already: the pinned workspace has one.
	restore, ok := strings.CutPrefix(dumped, "CREATE CATALOG `"+d.catalog+"`;\n")
	require.True(t, ok)
	execute(t, d, restore)
	restored := syncCorpus(t, d)
	require.Equal(t, withoutChosen(dumped), withoutChosen(dump(t, d, restored)))
	for _, database := range []*metadatapb.DatabaseSchemaMetadata{source, restored} {
		for _, schema := range database.Schemas {
			for _, table := range schema.Tables {
				table.CreateOptions = withoutChosen(table.CreateOptions)
			}
		}
	}
	require.Empty(t, cmp.Diff(source, restored, protocmp.Transform()))
}

// chosen matches what the service adds to a table it creates, which two tables
// of one statement can differ in.
var chosen = regexp.MustCompile(`(?m)^(CLUSTER BY AUTO|  'delta\.[^']*' = '[^']*'[,)]?;?)\n?`)

// withoutChosen drops from statements what the service chose, and keeps the
// CHECK constraints, which it states as properties too.
func withoutChosen(statements string) string {
	return chosen.ReplaceAllStringFunc(statements, func(line string) string {
		if strings.Contains(line, "'delta.constraints.") {
			return line
		}
		return ""
	})
}

func execute(t *testing.T, d *Driver, script string) {
	t.Helper()
	_, err := d.Execute(context.Background(), script, driver.ExecuteOptions{})
	require.NoError(t, err)
}

func dropCorpus(t *testing.T, d *Driver) {
	t.Helper()
	for _, schema := range corpusSchemas {
		execute(t, d, "DROP SCHEMA IF EXISTS "+deparse.QualifiedName(d.catalog, schema)+" CASCADE")
	}
}

// syncCorpus syncs the catalog and leaves out any schema the corpus did not
// create, but for the ones every catalog has.
func syncCorpus(t *testing.T, d *Driver) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	database := checkSyncDatabase(t, d)
	keep := append([]string{"default", "information_schema"}, corpusSchemas...)
	database.Schemas = slices.DeleteFunc(database.Schemas, func(schema *metadatapb.SchemaMetadata) bool {
		return !slices.Contains(keep, schema.Name)
	})
	return database
}

func dump(t *testing.T, d *Driver, database *metadatapb.DatabaseSchemaMetadata) string {
	t.Helper()
	var out strings.Builder
	require.NoError(t, d.Dump(context.Background(), &out, database))
	return out.String()
}

func TestQuery(t *testing.T) {
	checkQuery(t, openTape(t))
}

func TestExecute(t *testing.T) {
	checkExecute(t, openTape(t), "omni_driver_probe")
}

func TestPing(t *testing.T) {
	checkPing(t, openTape(t))
}
