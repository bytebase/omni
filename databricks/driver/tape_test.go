package driver

import (
	"context"
	"flag"
	"maps"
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
	"google.golang.org/protobuf/proto"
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
// the sync read, or what the service states of an object, fails here. testdata holds the first sync and its dump. It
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

	statements := serverStatements(t, d, source)
	dropCorpus(t, d)
	// The catalog is there already: the pinned workspace has one.
	restore, ok := strings.CutPrefix(dumped, "CREATE CATALOG `"+d.catalog+"`;\n")
	require.True(t, ok)
	execute(t, d, restore)
	restored := syncCorpus(t, d)
	require.Equal(t, withoutChosen(dumped), withoutChosen(dump(t, d, restored)))
	require.Equal(t, statements, serverStatements(t, d, restored))
	for _, database := range []*metadatapb.DatabaseSchemaMetadata{source, restored} {
		for _, schema := range database.Schemas {
			for _, table := range schema.Tables {
				table.Databricks.ClusterByAuto = false
				table.Layout = layoutWithoutChosen(table.Layout)
			}
			for _, view := range schema.MaterializedViews {
				view.Layout = layoutWithoutChosen(view.Layout)
			}
		}
	}
	require.Empty(t, cmp.Diff(source, restored, protocmp.Transform()))
}

// isChosen reports whether a property is one the service adds to a table it
// creates, which two tables of one statement can differ in. A CHECK constraint is
// not, which the service states as a property too.
func isChosen(name string) bool {
	return strings.HasPrefix(name, "delta.") && !strings.HasPrefix(name, "delta.constraints.")
}

// layoutWithoutChosen drops from a layout what the service chose, and the layout
// when it states nothing else.
func layoutWithoutChosen(layout *metadatapb.TableLayoutMetadata) *metadatapb.TableLayoutMetadata {
	maps.DeleteFunc(layout.GetProperties(), func(name, _ string) bool { return isChosen(name) })
	if layout.GetPartitionBy() == "" && len(layout.GetProperties()) == 0 {
		return nil
	}
	return layout
}

// property matches the line of a statement that holds one.
var property = regexp.MustCompile(`^  '([^']*)' = '.*'`)

// withoutChosen drops from statements what the service chose.
func withoutChosen(statements string) string {
	var kept strings.Builder
	for line := range strings.Lines(statements) {
		match := property.FindStringSubmatch(line)
		switch {
		case match != nil && isChosen(match[1]), strings.HasPrefix(line, "TBLPROPERTIES ("), strings.HasPrefix(line, "CLUSTER BY AUTO"):
		case match != nil:
			// What follows it depends on which comes last.
			kept.WriteString(strings.TrimRight(line, ",);\n") + "\n")
		default:
			kept.WriteString(line)
		}
	}
	return kept.String()
}

// serverStatements returns what the workspace's SHOW CREATE TABLE states of each
// table and view of a synced catalog, by name. The query a view reads is left
// out: a dump writes the names in it whole.
func serverStatements(t *testing.T, d *Driver, database *metadatapb.DatabaseSchemaMetadata) map[string]string {
	t.Helper()
	statements := map[string]string{}
	for _, schema := range database.Schemas {
		if !slices.Contains(corpusSchemas, schema.Name) {
			continue
		}
		var names []string
		for _, table := range schema.Tables {
			// The service has no such statement of a managed Iceberg table, and names
			// the account's storage in a shallow clone's.
			if table.Databricks.GetFormat() != "ICEBERG" && table.Name != "clone" {
				names = append(names, table.Name)
			}
		}
		for _, view := range schema.Views {
			names = append(names, view.Name)
		}
		for _, view := range schema.MaterializedViews {
			names = append(names, view.Name)
		}
		for _, name := range names {
			stmt, err := d.showCreateTable(context.Background(), &catalogapi.TableInfo{CatalogName: d.catalog, SchemaName: schema.Name, Name: name})
			require.NoError(t, err)
			if end := viewQuery.FindStringIndex(stmt); end != nil {
				stmt = stmt[:end[0]]
			}
			statements[schema.Name+"."+name] = strings.TrimSpace(withoutChosen(stmt + "\n"))
		}
	}
	return statements
}

var viewQuery = regexp.MustCompile(`\nAS\s`)

// TestDefinitionsMatchTheServer holds the statement a dump writes of each object,
// whose parts the sync read from a listing, to the one the workspace's SHOW
// CREATE TABLE states of it. It holds what readLayout reads there of a table to
// what the listing states too.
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
			object, err := d.readObject(ctx, info, listed)
			require.NoError(t, err)
			got := definitionOf(t, d.catalog, schema, info, object)
			want, err := d.showCreateTable(ctx, info)
			require.NoError(t, err)
			if table, ok := object.(*metadatapb.TableMetadata); ok {
				stated, err := readLayout(want)
				require.NoError(t, err)
				require.NoError(t, stated.complete(info, convertToColumnMetadata(info.Columns)))
				require.Empty(t, cmp.Diff(table, &metadatapb.TableMetadata{
					Indexes: stated.keys.indexes, ForeignKeys: stated.keys.foreignKeys, SortingKeys: stated.sortingKeys, Layout: stated.layout(), Databricks: stated.table,
				}, protocmp.Transform(), protocmp.IgnoreFields(&metadatapb.TableMetadata{}, "name", "columns", "comment", "row_count", "data_size")))
				for i, column := range stated.columns {
					column.Position, column.Type = table.Columns[i].Position, table.Columns[i].Type
					for _, databricks := range []*metadatapb.DatabricksColumnMetadata{column.Databricks, table.Columns[i].Databricks} {
						databricks.Type = plainName.ReplaceAllString(databricks.Type, "$1")
					}
				}
				require.Empty(t, cmp.Diff(table.Columns, stated.columns, protocmp.Transform()))
			}
			// The server leaves a view's catalog out.
			want = strings.Replace(want, "CREATE VIEW "+schema+".", "CREATE VIEW "+d.catalog+"."+schema+".", 1)
			require.Equal(t, spelling(want), spelling(got))
		})
	}
}

// definitionOf returns the statement a dump writes of one object, with its
// foreign keys where the server states them and its query as the listing does.
func definitionOf(t *testing.T, catalog, schemaName string, info *catalogapi.TableInfo, object proto.Message) string {
	t.Helper()
	schema := &metadatapb.SchemaMetadata{Name: schemaName}
	if view, ok := object.(*metadatapb.ViewMetadata); ok {
		view.Definition = info.ViewDefinition
	}
	appendObjects(schema, []proto.Message{object})
	script, err := deparse.DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: catalog, Schemas: []*metadatapb.SchemaMetadata{schema}})
	require.NoError(t, err)
	_, script, ok := strings.Cut(script, "structure for "+deparse.QualifiedName(catalog, schemaName, info.Name)+"\n--\n")
	require.True(t, ok)
	stmt, foreignKeys, _ := strings.Cut(script, ";\n--\n-- FOREIGN KEYS of ")
	for line := range strings.Lines(foreignKeys) {
		if _, foreignKey, ok := strings.Cut(line, " ADD "); ok {
			stmt = strings.Replace(stmt, ")\nUSING ", ",\n  "+strings.TrimSuffix(foreignKey, ";\n")+")\nUSING ", 1)
		}
	}
	return strings.TrimSuffix(stmt, ";\n")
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
// create, but for the ones every catalog has, and the statistics, which the
// service may not have written yet.
func syncCorpus(t *testing.T, d *Driver) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	database := checkSyncDatabase(t, d)
	keep := append([]string{"default", "information_schema"}, corpusSchemas...)
	database.Schemas = slices.DeleteFunc(database.Schemas, func(schema *metadatapb.SchemaMetadata) bool {
		return !slices.Contains(keep, schema.Name)
	})
	for _, schema := range database.Schemas {
		for _, table := range schema.Tables {
			table.RowCount, table.DataSize = 0, 0
		}
	}
	return database
}

// TestSyncRowCount holds that a sync reads a table's rows and size from its
// listing. The recording creates and drops the schema omni_rows.
func TestSyncRowCount(t *testing.T) {
	d := openTape(t)
	const drop = "DROP SCHEMA IF EXISTS omni_rows CASCADE"
	execute(t, d, drop)
	t.Cleanup(func() { execute(t, d, drop) })
	execute(t, d, `CREATE SCHEMA omni_rows;
		CREATE TABLE omni_rows.t AS SELECT id FROM range(0, 7000, 1, 1);
		ANALYZE TABLE omni_rows.t COMPUTE STATISTICS`)
	database, err := d.SyncDatabase(context.Background())
	require.NoError(t, err)
	i := slices.IndexFunc(database.Schemas, func(schema *metadatapb.SchemaMetadata) bool { return schema.Name == "omni_rows" })
	require.GreaterOrEqual(t, i, 0)
	require.Len(t, database.Schemas[i].Tables, 1)
	table := database.Schemas[i].Tables[0]
	require.EqualValues(t, 7000, table.RowCount)
	require.Positive(t, table.DataSize)
	require.Empty(t, table.GetLayout().GetProperties()["spark.sql.statistics.numRows"])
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
