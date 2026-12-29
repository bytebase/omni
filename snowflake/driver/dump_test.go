package driver

import (
	"flag"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

var update = flag.Bool("update", false, "write what the tapes answer into the goldens")

// The databases TestDumpRestores creates.
const sourceName, targetName = "OMNI_DUMP", "Omni restored"

// TestDumpRestores creates the corpus in a database, syncs and dumps it, runs
// the dump in a database of another name that holds only the stages, and syncs
// and dumps that. A statement the account refuses, or one that loses something the sync read,
// fails here. testdata holds the first sync and its dump. Both databases are
// the test's own, and it leaves neither on the account.
func TestDumpRestores(t *testing.T) {
	d := openTape(t)
	stages, err := os.ReadFile(filepath.Join("testdata", "dump", "stages.sql"))
	require.NoError(t, err)
	corpus, err := os.ReadFile(filepath.Join("testdata", "dump", "corpus.sql"))
	require.NoError(t, err)

	source := createDatabase(t, d, sourceName, string(stages)+string(corpus))
	synced, dumped := syncAndDump(t, source)
	syncGolden, dumpGolden := filepath.Join("testdata", "sync", sourceName+".json"), filepath.Join("testdata", "dump", sourceName+".sql")
	if *update {
		body, err := protojson.MarshalOptions{Indent: "  "}.Marshal(synced)
		require.NoError(t, err)
		require.NoError(t, os.WriteFile(syncGolden, append(body, '\n'), 0o644))
		require.NoError(t, os.WriteFile(dumpGolden, []byte(dumped), 0o644))
	}
	body, err := os.ReadFile(syncGolden)
	require.NoError(t, err)
	want := &metadatapb.DatabaseSchemaMetadata{}
	require.NoError(t, protojson.Unmarshal(body, want))
	require.Empty(t, cmp.Diff(want, synced, protocmp.Transform()))
	script, err := os.ReadFile(dumpGolden)
	require.NoError(t, err)
	require.Equal(t, string(script), dumped)

	target := createDatabase(t, d, targetName, string(stages)+dumped)
	restored, redumped := syncAndDump(t, target)
	require.Equal(t, dumped, redumped)
	require.Empty(t, cmp.Diff(anyDatabase(t, synced), anyDatabase(t, restored), protocmp.Transform()))
}

// TestDumpOfAnotherRolesDatabase syncs and dumps the database VERIFY.md has the
// account's administrator create, whose secure view the test's role may read
// but not see the definition of. The dump says so in its place.
func TestDumpOfAnotherRolesDatabase(t *testing.T) {
	d := openTape(t)
	_, dumped := syncAndDump(t, &Driver{db: d.db, databaseName: "OMNI_OWNED"})
	require.Equal(t, `create TABLE PUBLIC.T (
	A NUMBER(38,0)
);
-- view "PUBLIC"."SV" is not here: Snowflake does not state its definition to the role that read it
create view PUBLIC.V(
	A
) as SELECT A FROM PUBLIC.T;
`, dumped)
}

// createDatabase creates a database of the test's own, runs script in it, and
// drops it when the test ends. It does not replace a database of that name.
func createDatabase(t *testing.T, d *Driver, name, script string) *Driver {
	t.Helper()
	run := func(script string) error {
		_, err := d.Execute(t.Context(), script, driver.ExecuteOptions{Transaction: driver.AutoCommit})
		return err
	}
	require.NoError(t, run("CREATE DATABASE "+quoteIdent(name)))
	t.Cleanup(func() {
		_, err := d.db.Exec("DROP DATABASE " + quoteIdent(name))
		require.NoError(t, err)
	})
	require.NoError(t, run("USE DATABASE "+quoteIdent(name)+";\n"+script))
	return &Driver{db: d.db, databaseName: name}
}

func syncAndDump(t *testing.T, d *Driver) (*metadatapb.DatabaseSchemaMetadata, string) {
	t.Helper()
	db, err := d.SyncDatabase(t.Context())
	require.NoError(t, err)
	require.Equal(t, d.databaseName, db.Name)
	var out strings.Builder
	require.NoError(t, d.Dump(t.Context(), &out, db))
	return db, out.String()
}

// anyDatabase returns db without its name, the IDs the account gives, and the
// sizes of what it holds.
func anyDatabase(t *testing.T, db *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	t.Helper()
	body, err := protojson.Marshal(db)
	require.NoError(t, err)
	// COLUMN_DEFAULT names the database without quoting it, and ALTER DATABASE
	// names it alone.
	named := strings.NewReplacer(
		`\"`+targetName+`\".`, "", targetName+".", "", sourceName+".", "",
		`alter database \"`+targetName+`\"`, "alter database", "alter database "+sourceName, "alter database",
	)
	out := &metadatapb.DatabaseSchemaMetadata{}
	require.NoError(t, protojson.Unmarshal([]byte(named.Replace(string(body))), out))
	out.Name = ""
	for _, schema := range out.Schemas {
		for _, table := range schema.Tables {
			table.RowCount, table.DataSize = 0, 0
		}
		for _, task := range schema.Tasks {
			task.Id = ""
		}
	}
	return out
}
