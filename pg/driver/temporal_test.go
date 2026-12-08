package driver

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// temporalSchema holds PostgreSQL 18's temporal keys, PRIMARY KEY and UNIQUE
// ... WITHOUT OVERLAPS, with INCLUDE, NULLS NOT DISTINCT and DEFERRABLE, and
// foreign keys that use PERIOD, one NOT ENFORCED and one onto its own table.
const temporalSchema = `
CREATE TABLE public.base (
    id int4range, valid_at daterange, x int4range, y int4range, z integer,
    PRIMARY KEY (id, valid_at WITHOUT OVERLAPS),
    CONSTRAINT base_k UNIQUE NULLS NOT DISTINCT (x, valid_at WITHOUT OVERLAPS) INCLUDE (z),
    CONSTRAINT base_d UNIQUE (y, x WITHOUT OVERLAPS) DEFERRABLE INITIALLY DEFERRED
);
CREATE TABLE public.r (
    id int4range, valid_at daterange, x int4range,
    CONSTRAINT r_fk FOREIGN KEY (id, PERIOD valid_at) REFERENCES public.base (id, PERIOD valid_at),
    CONSTRAINT r_fk2 FOREIGN KEY (x, PERIOD valid_at) REFERENCES public.base (x, PERIOD valid_at) NOT ENFORCED
);
CREATE TABLE public.s (
    id int4range, valid_at daterange, parent int4range,
    PRIMARY KEY (id, valid_at WITHOUT OVERLAPS),
    CONSTRAINT s_parent FOREIGN KEY (parent, PERIOD valid_at) REFERENCES public.s (id, PERIOD valid_at)
);
`

// plainTemporalSchema is temporalSchema's tables with B-tree keys and foreign
// keys without PERIOD, and without s.
const plainTemporalSchema = `
CREATE TABLE public.base (
    id int4range, valid_at daterange, x int4range, y int4range, z integer,
    PRIMARY KEY (id, valid_at),
    CONSTRAINT base_k UNIQUE NULLS NOT DISTINCT (x, valid_at) INCLUDE (z),
    CONSTRAINT base_d UNIQUE (y, x) DEFERRABLE INITIALLY DEFERRED
);
CREATE TABLE public.r (
    id int4range, valid_at daterange, x int4range,
    CONSTRAINT r_fk FOREIGN KEY (id, valid_at) REFERENCES public.base (id, valid_at),
    CONSTRAINT r_fk2 FOREIGN KEY (x, valid_at) REFERENCES public.base (x, valid_at) NOT ENFORCED
);
`

// TestSyncTemporalConstraints syncs a temporal key as the unique GiST index
// it is, the only kind of unique index GiST builds, and restores the keys
// and the foreign keys that use PERIOD from the dump and from the SDL
// definition. The metadata has no field for PERIOD: the definitions write it
// where the referenced key is a temporal one. The referenced table's name
// sorts first, as the SDL definition writes foreign keys in their tables.
func TestSyncTemporalConstraints(t *testing.T) {
	for _, r := range []struct {
		name   string
		render renderer
	}{{"dump", dumpDefinition}, {"sdl", sdlDefinition}} {
		t.Run(r.name, func(t *testing.T) {
			source, restored := restoreDefinition(t, testcontainer.PG18, "omni_temporal_"+r.name, temporalSchema, r.render)
			var got []string
			for _, idx := range findTable(t, source, "public", "base").GetIndexes() {
				got = append(got, fmt.Sprintf("%s: type=%s unique=%t primary=%t constraint=%t keys=%v deferrable=%t", idx.GetName(), idx.GetType(), idx.GetUnique(), idx.GetPrimary(), idx.GetIsConstraint(), idx.GetExpressions(), idx.GetDeferrable()))
			}
			if diff := cmp.Diff([]string{
				"base_d: type=gist unique=true primary=false constraint=true keys=[y x] deferrable=true",
				"base_k: type=gist unique=true primary=false constraint=true keys=[x valid_at] deferrable=false",
				"base_pkey: type=gist unique=true primary=true constraint=true keys=[id valid_at] deferrable=false",
			}, got); diff != "" {
				t.Errorf("base's keys (-want +got):\n%s", diff)
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
			}
		})
	}
}

// TestSyncedTemporalConstraintsMigrate runs on PostgreSQL 18 the metadata
// migration and the SDL migration between B-tree keys and temporal ones, both
// ways, as Bytebase asks pg/analysis's Engine for them with the server's
// version, and syncs the target again; a second migration finds nothing to
// do.
func TestSyncedTemporalConstraintsMigrate(t *testing.T) {
	ctx := context.Background()
	version := testcontainer.ServerVersion(t, testcontainer.PG18)
	for _, dir := range []struct{ name, from, to string }{
		{"to_temporal", plainTemporalSchema, temporalSchema},
		{"from_temporal", temporalSchema, plainTemporalSchema},
	} {
		target := syncSetup(t, testcontainer.PG18, "omni_temporal_"+dir.name+"_target", dir.to)
		migrations := engineMigrations(ctx, target.meta, version)
		for _, kind := range []string{"metadata", "sdl"} {
			t.Run(dir.name+"_"+kind, func(t *testing.T) {
				source := syncSetup(t, testcontainer.PG18, "omni_temporal_"+dir.name+"_"+kind, dir.from)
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
				if diff := restoreDiff(target.meta, migrated); diff != "" {
					t.Errorf("the migrated database differs from its target (-target +migrated):\n%s\n%s", diff, migration)
				}
				if again, err := migrations[kind](migrated); err != nil || again != "" {
					t.Errorf("a second migration is not empty (%v):\n%s", err, again)
				}
			})
		}
	}
}
