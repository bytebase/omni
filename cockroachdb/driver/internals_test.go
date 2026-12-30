package driver

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/cockroachdb/internal/testcontainer"
	metadatapb "github.com/bytebase/omni/metadata"
)

// quotedTrigger is what each release's sync reads of the trigger "Log Change",
// whose name SHOW CREATE TRIGGER does not find: 25.4 allows the descriptor that
// holds it, 26.1 has no other place that states it, and 26.4 has
// pg_get_triggerdef, which writes its condition in another form.
var quotedTrigger = map[string]string{
	testcontainer.V254: `CREATE TRIGGER "Log Change" BEFORE INSERT OR UPDATE ON app.guarded FOR EACH ROW WHEN ((new).n > 1) EXECUTE FUNCTION app."Log It"('one', 'two')`,
	testcontainer.V261: "",
	testcontainer.V264: `CREATE TRIGGER "Log Change" BEFORE INSERT OR UPDATE ON app.guarded FOR EACH ROW WHEN (new).n > 1:::INT8 EXECUTE FUNCTION app."Log It"('one', 'two')`,
}

// takeTrigger removes the trigger of that name from m and returns its body.
func takeTrigger(m *metadatapb.DatabaseSchemaMetadata, name string) string {
	var body string
	for _, schema := range m.Schemas {
		for _, table := range schema.Tables {
			table.Triggers = slices.DeleteFunc(table.Triggers, func(trigger *metadatapb.TriggerMetadata) bool {
				if trigger.Name != name {
					return false
				}
				body = trigger.Body
				return true
			})
		}
	}
	return body
}

// TestSyncWithoutInternals syncs TestDump's schema on the releases that began
// to state an identity's sequence apart and to refuse crdb_internal, and on the
// newest. It holds each result to what crdb_internal answers there once
// allow_unsafe_internals is on, and its dump must restore the schema.
func TestSyncWithoutInternals(t *testing.T) {
	ctx := context.Background()
	for _, role := range []string{testcontainer.V254, testcontainer.V261, testcontainer.V264} {
		t.Run(role, func(t *testing.T) {
			// The recorded version is from before an upgrade: the sync asks the server.
			open := func() *Driver {
				db := testcontainer.OpenRole(t, role)
				t.Cleanup(func() { _ = db.Close() })
				return &Driver{db: db, databaseName: testcontainer.Database(t), engineVersion: testcontainer.ServerVersion(t, testcontainer.Default)}
			}
			sync := func(d *Driver) *metadatapb.DatabaseSchemaMetadata {
				t.Helper()
				m, err := d.SyncDatabase(ctx)
				if err != nil {
					t.Fatal(err)
				}
				return m
			}
			d := open()
			for _, name := range []string{"corpus.sql", "partitions.sql", "guards.sql"} {
				corpus, err := os.ReadFile(filepath.Join("testdata", "dump", name))
				if err != nil {
					t.Fatal(err)
				}
				execScript(t, d.db, string(corpus))
			}
			before := sync(d)

			// The reads of a release that allows crdb_internal, on the one
			// connection that sets it: root takes no default of a database.
			internal := open()
			internal.db.SetMaxOpenConns(1)
			mustExec(t, internal.db, "SET allow_unsafe_internals = on")
			want, err := internal.syncDatabase(ctx, testcontainer.ServerVersion(t, testcontainer.V254))
			if err != nil {
				t.Fatal(err)
			}
			got := proto.Clone(before).(*metadatapb.DatabaseSchemaMetadata)
			if takeTrigger(want, "Log Change") == "" {
				t.Error("the compared sync did not read crdb_internal, which states the quoted trigger")
			}
			if body := strings.ReplaceAll(takeTrigger(got, "Log Change"), d.databaseName+".", ""); body != quotedTrigger[role] {
				t.Errorf("the quoted trigger reads\n%s\nwant\n%s", body, quotedTrigger[role])
			}
			if diff := cmp.Diff(want, got, protocmp.Transform()); diff != "" {
				t.Errorf("the sync differs from crdb_internal (-internal +sync):\n%s", diff)
			}

			var out bytes.Buffer
			if err := d.Dump(ctx, &out, before); err != nil {
				t.Fatal(err)
			}
			mustExec(t, d.db, "DROP SCHEMA app CASCADE")
			execScript(t, d.db, out.String())
			if diff := cmp.Diff(before, sync(d), protocmp.Transform()); diff != "" {
				t.Errorf("the dump did not restore the schema (-before +after):\n%s", diff)
			}
		})
	}
}
