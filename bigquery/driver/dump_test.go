package driver

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"cloud.google.com/go/bigquery"
	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/googleapi"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// dumpDataset is the dataset TestDump makes and deletes. Its corpus names it.
const dumpDataset = "omni_dump"

// TestDump dumps a dataset of every object a dump writes, and restores the dump:
// the restored dataset syncs as the first did.
func TestDump(t *testing.T) {
	ctx := context.Background()
	d := openTapeDataset(t, dumpDataset)
	create := func(script string) *metadatapb.DatabaseSchemaMetadata {
		_, err := d.Execute(ctx, "DROP SCHEMA IF EXISTS omni_dump CASCADE; CREATE SCHEMA omni_dump", driver.ExecuteOptions{})
		require.NoError(t, err)
		_, err = d.Execute(ctx, script, driver.ExecuteOptions{})
		require.NoError(t, err)
		database, err := d.SyncDatabase(ctx)
		require.NoError(t, err)
		return database
	}
	t.Cleanup(func() {
		_, _ = d.Execute(context.Background(), "DROP SCHEMA IF EXISTS omni_dump CASCADE", driver.ExecuteOptions{})
	})

	corpus, err := os.ReadFile(filepath.Join("testdata", "dump", "corpus.sql"))
	require.NoError(t, err)
	database := create(string(corpus))
	var out bytes.Buffer
	require.NoError(t, d.Dump(ctx, &out, database))
	golden := filepath.Join("testdata", "dump", "dump.sql")
	if os.Getenv("OMNI_RECORD") == "1" {
		require.NoError(t, os.WriteFile(golden, out.Bytes(), 0o644))
	}
	want, err := os.ReadFile(golden)
	require.NoError(t, err)
	require.Equal(t, string(want), out.String())

	require.Empty(t, cmp.Diff(database, create(out.String()), protocmp.Transform()))
}

// TestDumpOfStatedDefinitions holds definitions the corpus of TestDump cannot
// record: they need another project or a connection, or state a time.
func TestDumpOfStatedDefinitions(t *testing.T) {
	for _, tc := range []struct {
		name string
		def  definition
		want string
	}{
		{
			name: "a key of another dataset, and of another project",
			def: definition{"BASE TABLE", "CREATE TABLE `p.d.t`\n(\n  a INT64,\n  FOREIGN KEY (a) REFERENCES `p.other.r`(id) NOT ENFORCED,\n" +
				"  FOREIGN KEY (a) REFERENCES `q.d.r`(id) NOT ENFORCED\n);"},
			want: "CREATE TABLE t (\n  a INT64\n);\n\n" +
				"ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES `other`.r (id) NOT ENFORCED;\n\n" +
				"ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES `q.d`.r (id) NOT ENFORCED;\n\n",
		},
		{
			name: "a connection and partition columns",
			def: definition{"EXTERNAL", "CREATE EXTERNAL TABLE `p.d.t`\n(\n  a INT64\n)\nWITH PARTITION COLUMNS\n(\n  day DATE\n)\nWITH CONNECTION `p.us.c`\n" +
				"OPTIONS(\n  format=\"PARQUET\",\n  uris=[\"gs://b/*\"]\n);"},
			want: "CREATE EXTERNAL TABLE t (\n  a INT64\n)\nWITH PARTITION COLUMNS\n(\n  day DATE\n)\nWITH CONNECTION `p.us.c`\n" +
				"OPTIONS (format=\"PARQUET\", uris=[\"gs://b/*\"]);\n\n",
		},
		{
			name: "a default that BigQuery states and refuses",
			def:  definition{"EXTERNAL", "CREATE EXTERNAL TABLE `p.d.t`\nOPTIONS(\n  compression=\"NONE\",\n  format=\"CSV\"\n);"},
			want: "CREATE EXTERNAL TABLE t\nOPTIONS (format=\"CSV\");\n\n",
		},
		{
			name: "a query that ends in a semicolon and a comment",
			def:  definition{"MATERIALIZED VIEW", "CREATE MATERIALIZED VIEW `p.d.t`\nAS SELECT 1 AS a; -- c;"},
			want: "CREATE MATERIALIZED VIEW t\nAS SELECT 1 AS a;\n\n",
		},
		{
			name: "a replica, whose options BigQuery takes before its source alone",
			def:  definition{"MATERIALIZED VIEW", "CREATE MATERIALIZED VIEW `p.d.t`\nOPTIONS(\n  replication_interval_seconds=600\n)\nAS REPLICA OF `p.other.src`;"},
			want: "CREATE MATERIALIZED VIEW t\nOPTIONS (replication_interval_seconds=600)\nAS REPLICA OF `p.other.src`;\n\n",
		},
		{
			name: "a name that BigQuery does not quote",
			def:  definition{"BASE TABLE", "CREATE TABLE `p.d.t`\n(\n  `a b` INT64,\n  PRIMARY KEY (a b) NOT ENFORCED\n);"},
			want: "-- TABLE t is left out\n\n",
		},
		{
			name: "a snapshot",
			def:  definition{"SNAPSHOT", "CREATE SNAPSHOT TABLE `p.d.t`\nCLONE `p.d.s`\nFOR SYSTEM_TIME AS OF TIMESTAMP \"2027-01-01T16:28:20.858Z\";"},
			want: "-- TABLE t is left out\n\n",
		},
		{
			name: "a statement omni does not read",
			def:  definition{"BASE TABLE", "CREATE NEW KIND OF TABLE `p.d.t`;"},
			want: "-- TABLE t is left out\n\n",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			table := &metadatapb.TableMetadata{Name: "t", Columns: []*metadatapb.ColumnMetadata{{Name: "a", Nullable: true, Default: "NULL"}}}
			setTable(table, tc.def)
			var out bytes.Buffer
			require.NoError(t, (&Driver{}).Dump(context.Background(), &out, &metadatapb.DatabaseSchemaMetadata{
				Name: "d", Schemas: []*metadatapb.SchemaMetadata{{Tables: []*metadatapb.TableMetadata{table}}},
			}))
			require.Equal(t, tc.want, out.String())
		})
	}
}

func TestSearchIndexOfAllColumns(t *testing.T) {
	index := searchIndex("CREATE SEARCH INDEX `i` ON `p.d.t`(ALL COLUMNS WITH COLUMN OPTIONS(`a` OPTIONS(index_granularity = 'COLUMN'))) OPTIONS (data_types = ['STRING'])")
	require.Equal(t, []string{"ALL COLUMNS WITH COLUMN OPTIONS (`a` OPTIONS(index_granularity = 'COLUMN'))"}, index.Expressions)
}

// deniedClient is an account that may not list routines.
type deniedClient struct {
	client
	err error
}

func (c deniedClient) Read(context.Context, string, string) (rowIterator, error) {
	return nil, c.err
}

func TestSyncWithoutRoutines(t *testing.T) {
	for _, denied := range []error{&googleapi.Error{Code: http.StatusForbidden}, &bigquery.Error{Reason: "accessDenied"}} {
		d := &Driver{client: deniedClient{err: denied}, databaseName: "d"}
		require.NoError(t, d.addRoutinesAndIndexes(context.Background(), &metadatapb.SchemaMetadata{}))
		_, err := d.definitions(context.Background())
		require.ErrorIs(t, err, denied)
	}
	d := &Driver{client: deniedClient{err: &bigquery.Error{Reason: "backendError"}}, databaseName: "d"}
	require.Error(t, d.addRoutinesAndIndexes(context.Background(), &metadatapb.SchemaMetadata{}))
}

// viewsClient is an account that may read tables and not routines: it may read
// VIEWS and not TABLES.
type viewsClient struct{ client }

func (viewsClient) Read(_ context.Context, _, statement string) (rowIterator, error) {
	if strings.Contains(statement, "INFORMATION_SCHEMA.VIEWS") {
		return &oneView{}, nil
	}
	return nil, &googleapi.Error{Code: http.StatusForbidden}
}

type oneView struct {
	rowIterator
	read bool
}

func (v *oneView) Next() ([]bigquery.Value, error) {
	if v.read {
		return nil, io.EOF
	}
	v.read = true
	return []bigquery.Value{"v", "VIEW", "CREATE VIEW v AS SELECT 1 AS x"}, nil
}

func TestDefinitionsWithoutRoutines(t *testing.T) {
	definitions, err := (&Driver{client: viewsClient{}, databaseName: "d"}).definitions(context.Background())
	require.NoError(t, err)
	view := &metadatapb.ViewMetadata{}
	setView(view, definitions["v"])
	require.Equal(t, "SELECT 1 AS x", view.Definition)
}
