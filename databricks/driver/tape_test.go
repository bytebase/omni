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

	catalogapi "github.com/databricks/databricks-sdk-go/service/catalog"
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
	// A view and a function whose names resolve in the schema of the session that wrote it.
	session, err := d.Session(context.Background())
	require.NoError(t, err)
	defer func() { _ = session.Close() }()
	results, err := session.Query(context.Background(), "CREATE VIEW omni_dump.a_session AS SELECT recent.id FROM recent JOIN parent USING (id);"+
		"CREATE FUNCTION omni_dump.f_session(a INT DEFAULT abs(-1)) RETURNS STRING RETURN (SELECT max(region) FROM parent WHERE id > a) || z_mask('x')", driver.QueryOptions{Schema: "omni_dump_z"})
	require.NoError(t, err)
	require.Len(t, results, 2)
	for _, result := range results {
		require.NoError(t, result.Err)
	}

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

// TestDefinitionsMatchTheServer holds each statement the sync writes from a
// listing to the one the workspace's SHOW CREATE TABLE states of the same object.
func TestDefinitionsMatchTheServer(t *testing.T) {
	d := openTape(t)
	corpus, err := os.ReadFile(filepath.Join("testdata", "definitions", "corpus.sql"))
	require.NoError(t, err)
	const schema = "omni_definitions"
	drop := func() {
		execute(t, d, "DROP SCHEMA IF EXISTS "+deparse.QualifiedName(d.catalog, schema)+" CASCADE")
	}
	t.Cleanup(drop)
	drop()
	execute(t, d, string(corpus))

	ctx := context.Background()
	listing := d.client.Tables.List(ctx, catalogapi.ListTablesRequest{CatalogName: d.catalog, SchemaName: schema})
	var tables []catalogapi.TableInfo
	for listing.HasNext(ctx) {
		table, err := listing.Next(ctx)
		require.NoError(t, err)
		tables = append(tables, table)
	}
	require.Len(t, tables, strings.Count(string(corpus), "\nCREATE TABLE ")+strings.Count(string(corpus), "\nCREATE VIEW "))
	listed, err := d.readConstraints(ctx, tables)
	require.NoError(t, err)
	for i := range tables {
		info := &tables[i]
		t.Run(info.Name, func(t *testing.T) {
			constraints, err := listed.constraintsOf(info)
			require.NoError(t, err)
			got, err := definition(info, constraints, info.ViewDefinition)
			require.NoError(t, err)
			want, err := d.showCreateTable(ctx, info)
			require.NoError(t, err)
			// The server leaves a view's catalog out.
			want = strings.Replace(want, "CREATE VIEW "+schema+".", "CREATE VIEW "+d.catalog+"."+schema+".", 1)
			require.Equal(t, spelling(want), spelling(got))
		})
	}
}

// plainName matches a quoted name the server writes without its quotes.
var plainName = regexp.MustCompile("`([A-Za-z_][A-Za-z0-9_]*)`")

// spelling writes a statement one way where the server's choice says nothing:
// its quotes, its spaces after a comma, and the lines around a metric view.
func spelling(statement string) string {
	statement = plainName.ReplaceAllString(statement, "$1")
	statement = regexp.MustCompile(` ?, ?`).ReplaceAllString(statement, ",")
	for from, to := range map[string]string{
		"\nUSING delta\n": "\nUSING DELTA\n", "USING COLUMNS (": "USING COLUMNS(", "\nAS\n$$\n": "\nAS $$", "\n\n$$": "\n$$",
	} {
		statement = strings.ReplaceAll(statement, from, to)
	}
	return strings.TrimSpace(statement)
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

// TestExecuteInOneSession holds that a script's statement sees the schema and the
// variable the ones before it set, and the script after it does not.
func TestExecuteInOneSession(t *testing.T) {
	d := openTape(t)
	schema := deparse.QualifiedName(d.catalog, "omni_session")
	drop := func() { execute(t, d, "DROP SCHEMA IF EXISTS "+schema+" CASCADE") }
	t.Cleanup(drop)
	drop()
	ctx := context.Background()
	affected, err := d.Execute(ctx, "CREATE SCHEMA "+schema+"; USE SCHEMA omni_session; DECLARE v INT DEFAULT 7;"+
		"CREATE TABLE t (a INT); CREATE TEMPORARY VIEW w AS SELECT v AS a; INSERT INTO t SELECT a FROM w", driver.ExecuteOptions{})
	require.NoError(t, err)
	require.EqualValues(t, 1, affected)
	result, err := d.queryStatement(ctx, "SELECT a FROM "+schema+".t")
	require.NoError(t, err)
	require.Equal(t, [][]driver.Value{{{Kind: driver.Int32, Int64: 7}}}, result.Rows)
	_, err = d.Execute(ctx, "INSERT INTO t VALUES (1)", driver.ExecuteOptions{})
	require.ErrorContains(t, err, "TABLE_OR_VIEW_NOT_FOUND")
}

func TestPing(t *testing.T) {
	checkPing(t, openTape(t))
}
