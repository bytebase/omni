package driver

import (
	"context"
	"slices"
	"strings"
	"testing"

	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// virtualGeneratedSchema holds PostgreSQL 18's virtual generated columns, with
// the kind written and left out, beside a STORED one.
const virtualGeneratedSchema = "CREATE TABLE public.t (a integer, b integer GENERATED ALWAYS AS (a + 1), " +
	"c integer GENERATED ALWAYS AS (a * 2) VIRTUAL NOT NULL, d integer GENERATED ALWAYS AS (a - 1) STORED);"

// TestSyncVirtualGeneratedColumns syncs a virtual generated column as
// GenerationMetadata_TYPE_VIRTUAL, and restores it as one from the dump and
// from the SDL definition.
func TestSyncVirtualGeneratedColumns(t *testing.T) {
	for _, r := range []struct {
		name   string
		render renderer
	}{{"dump", dumpDefinition}, {"sdl", sdlDefinition}} {
		t.Run(r.name, func(t *testing.T) {
			source, restored := restoreDefinition(t, testcontainer.PG18, "omni_virtual_"+r.name, virtualGeneratedSchema, r.render)
			got := map[string]string{}
			for _, col := range findTable(t, source, "public", "t").GetColumns() {
				if gen := col.GetGeneration(); gen != nil {
					got[col.GetName()] = gen.GetType().String() + " " + gen.GetExpression()
				}
			}
			for name, want := range map[string]string{"b": "TYPE_VIRTUAL (a + 1)", "c": "TYPE_VIRTUAL (a * 2)", "d": "TYPE_STORED (a - 1)"} {
				if got[name] != want {
					t.Errorf("column %s syncs as %q, want %q", name, got[name], want)
				}
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
			}
		})
	}
}

// TestSyncedVirtualGeneratedColumnsMigrate runs on PostgreSQL 18 the metadata
// migration and the SDL migration to a schema with virtual generated columns,
// from an empty one and from one whose columns are STORED or plain, as
// Bytebase asks pg/analysis's Engine for them with the server's version, and
// syncs the target again. PostgreSQL alters no column into a virtual one, so
// the migration drops such a column and adds it again, last: the columns are
// compared by name.
func TestSyncedVirtualGeneratedColumnsMigrate(t *testing.T) {
	ctx := context.Background()
	target := syncSetup(t, testcontainer.PG18, "omni_virtual_migrate_target", virtualGeneratedSchema)
	migrations := engineMigrations(ctx, target.meta, testcontainer.ServerVersion(t, testcontainer.PG18))
	for _, from := range []struct{ name, setup string }{
		{"empty", ""},
		{"stored_and_plain", "CREATE TABLE public.t (a integer, b integer GENERATED ALWAYS AS (a + 1) STORED, c integer NOT NULL, d integer GENERATED ALWAYS AS (a - 1) STORED);"},
		{"expressions", "CREATE TABLE public.t (a integer, b integer GENERATED ALWAYS AS (a + 2), c integer GENERATED ALWAYS AS (a * 3) NOT NULL, d integer GENERATED ALWAYS AS (a - 1) STORED);"},
	} {
		for _, kind := range []string{"metadata", "sdl"} {
			t.Run(from.name+"_"+kind, func(t *testing.T) {
				source := syncSetup(t, testcontainer.PG18, "omni_virtual_migrate_"+from.name+"_"+kind, from.setup)
				migration, err := migrations[kind](source.meta)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := source.db.ExecContext(ctx, migration); err != nil {
					t.Fatalf("migration failed: %v\n%s", err, migration)
				}
				migrated, err := source.SyncDatabase(ctx)
				if err != nil {
					t.Fatal(err)
				}
				if diff := restoreDiff(columnsByName(target.meta), columnsByName(migrated)); diff != "" {
					t.Errorf("the migrated database differs from its target (-target +migrated):\n%s\n%s", diff, migration)
				}
			})
		}
	}
}

// columnsByName is m with each table's columns in name order.
func columnsByName(m *metadata.DatabaseSchemaMetadata) *metadata.DatabaseSchemaMetadata {
	m = proto.Clone(m).(*metadata.DatabaseSchemaMetadata)
	for _, s := range m.GetSchemas() {
		for _, tb := range s.GetTables() {
			slices.SortFunc(tb.Columns, func(a, b *metadata.ColumnMetadata) int { return strings.Compare(a.GetName(), b.GetName()) })
		}
	}
	return m
}
