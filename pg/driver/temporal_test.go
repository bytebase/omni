package driver

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

	omnianalysis "github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
	pganalysis "github.com/bytebase/omni/pg/analysis"
	"github.com/bytebase/omni/pg/catalog"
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
// definition.
func TestSyncTemporalConstraints(t *testing.T) {
	for _, r := range []struct {
		name   string
		render renderer
	}{{"dump", dumpDefinition}, {"sdl", sdlDefinition}} {
		t.Run(r.name, func(t *testing.T) {
			source, restored := restoreDefinition(t, testcontainer.PG18, "omni_temporal_"+r.name, temporalSchema, r.render)
			var got []string
			for _, idx := range findTable(t, source, "public", "base").GetIndexes() {
				got = append(got, fmt.Sprintf("%s: type=%s unique=%t primary=%t constraint=%t keys=%v deferrable=%t without_overlaps=%t", idx.GetName(), idx.GetType(), idx.GetUnique(), idx.GetPrimary(), idx.GetIsConstraint(), idx.GetExpressions(), idx.GetDeferrable(), idx.GetWithoutOverlaps()))
			}
			if diff := cmp.Diff([]string{
				"base_d: type=gist unique=true primary=false constraint=true keys=[y x] deferrable=true without_overlaps=true",
				"base_k: type=gist unique=true primary=false constraint=true keys=[x valid_at] deferrable=false without_overlaps=true",
				"base_pkey: type=gist unique=true primary=true constraint=true keys=[id valid_at] deferrable=false without_overlaps=true",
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

// periodSchema holds the foreign keys whose PERIOD the referenced table alone
// does not settle. twin has a plain unique key and a temporal one on the same
// columns, the plain one created first, which a foreign key without PERIOD
// takes (transformFkeyCheckAttrs takes the first unique index in OID order),
// so a foreign key onto those columns may use PERIOD or not. r_k is a plain
// foreign key onto a table whose primary key is temporal.
const periodSchema = `
CREATE TABLE public.base (
    id int4range, valid_at daterange, k integer UNIQUE,
    PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)
);
CREATE TABLE public.twin (id int4range, valid_at daterange);
ALTER TABLE public.twin ADD CONSTRAINT twin_a UNIQUE (id, valid_at);
ALTER TABLE public.twin ADD CONSTRAINT twin_b UNIQUE (id, valid_at WITHOUT OVERLAPS);
CREATE TABLE public.r (
    id int4range, valid_at daterange, k integer,
    CONSTRAINT r_base FOREIGN KEY (id, PERIOD valid_at) REFERENCES public.base (id, PERIOD valid_at),
    CONSTRAINT r_k FOREIGN KEY (k) REFERENCES public.base (k),
    CONSTRAINT r_twin_1 FOREIGN KEY (id, PERIOD valid_at) REFERENCES public.twin (id, PERIOD valid_at),
    CONSTRAINT r_twin_2 FOREIGN KEY (id, valid_at) REFERENCES public.twin (id, valid_at)
);
`

// flippedPeriodSchema is periodSchema with PERIOD moved from r_twin_1 to
// r_twin_2, which only the foreign keys' own metadata tells apart.
const flippedPeriodSchema = `
CREATE TABLE public.base (
    id int4range, valid_at daterange, k integer UNIQUE,
    PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)
);
CREATE TABLE public.twin (id int4range, valid_at daterange);
ALTER TABLE public.twin ADD CONSTRAINT twin_a UNIQUE (id, valid_at);
ALTER TABLE public.twin ADD CONSTRAINT twin_b UNIQUE (id, valid_at WITHOUT OVERLAPS);
CREATE TABLE public.r (
    id int4range, valid_at daterange, k integer,
    CONSTRAINT r_base FOREIGN KEY (id, PERIOD valid_at) REFERENCES public.base (id, PERIOD valid_at),
    CONSTRAINT r_k FOREIGN KEY (k) REFERENCES public.base (k),
    CONSTRAINT r_twin_1 FOREIGN KEY (id, valid_at) REFERENCES public.twin (id, valid_at),
    CONSTRAINT r_twin_2 FOREIGN KEY (id, PERIOD valid_at) REFERENCES public.twin (id, PERIOD valid_at)
);
`

// temporalFacts lists, for each table of the public schema, each key's
// without_overlaps and each foreign key's period, as the metadata holds them,
// sorted.
func temporalFacts(m *metadatapb.DatabaseSchemaMetadata) []string {
	var facts []string
	for _, schema := range m.GetSchemas() {
		if schema.GetName() != "public" {
			continue
		}
		for _, table := range schema.GetTables() {
			for _, idx := range table.GetIndexes() {
				if idx.GetIsConstraint() {
					facts = append(facts, fmt.Sprintf("%s.%s without_overlaps=%t", table.GetName(), idx.GetName(), idx.GetWithoutOverlaps()))
				}
			}
			for _, fk := range table.GetForeignKeys() {
				facts = append(facts, fmt.Sprintf("%s.%s period=%t", table.GetName(), fk.GetName(), fk.GetPeriod()))
			}
		}
	}
	slices.Sort(facts)
	return facts
}

// tableDefinitions renders each table of the public schema on its own, as
// catalog.TableDefinition does for a schema editor or a describe, the tables
// without foreign keys first so a restore finds the tables the others
// reference.
func tableDefinitions(m *metadatapb.DatabaseSchemaMetadata) (string, error) {
	var first, last strings.Builder
	for _, schema := range m.GetSchemas() {
		if schema.GetName() != "public" {
			continue
		}
		for _, table := range schema.GetTables() {
			text, err := catalog.TableDefinition(schema.GetName(), table, nil)
			if err != nil {
				return "", err
			}
			out := &first
			if len(table.GetForeignKeys()) > 0 {
				out = &last
			}
			out.WriteString(text)
			out.WriteString("\n")
		}
	}
	return first.String() + last.String(), nil
}

// TestSyncTemporalForeignKeys syncs, on PostgreSQL 18, whether each foreign
// key uses PERIOD and whether each key is temporal, and restores them from the
// dump, from the SDL definition, and from each table's own definition, which
// writes PERIOD for a key onto another table only from the metadata's field.
// The restored database syncs the same.
func TestSyncTemporalForeignKeys(t *testing.T) {
	for _, r := range []struct {
		name   string
		render renderer
	}{{"dump", dumpDefinition}, {"sdl", sdlDefinition}, {"table", tableDefinitions}} {
		t.Run(r.name, func(t *testing.T) {
			source, restored := restoreDefinition(t, testcontainer.PG18, "omni_period_"+r.name, periodSchema, r.render)
			if diff := cmp.Diff([]string{
				"base.base_k_key without_overlaps=false",
				"base.base_pkey without_overlaps=true",
				"r.r_base period=true",
				"r.r_k period=false",
				"r.r_twin_1 period=true",
				"r.r_twin_2 period=false",
				"twin.twin_a without_overlaps=false",
				"twin.twin_b without_overlaps=true",
			}, temporalFacts(source)); diff != "" {
				t.Errorf("the synced keys (-want +got):\n%s", diff)
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
			}
		})
	}
}

// TestSyncedTemporalForeignKeysMigrate runs on PostgreSQL 18 the metadata and
// SDL migrations that move PERIOD from one foreign key onto twin to the other,
// both ways, and syncs the target again; a second migration finds nothing to
// do. The referenced keys take either form, so only the foreign keys' own
// metadata tells the two schemas apart.
func TestSyncedTemporalForeignKeysMigrate(t *testing.T) {
	ctx := context.Background()
	version := testcontainer.ServerVersion(t, testcontainer.PG18)
	for _, dir := range []struct{ name, from, to string }{
		{"flip", periodSchema, flippedPeriodSchema},
		{"unflip", flippedPeriodSchema, periodSchema},
	} {
		target := syncSetup(t, testcontainer.PG18, "omni_period_"+dir.name+"_target", dir.to)
		migrations := engineMigrations(ctx, target.meta, version)
		for _, kind := range []string{"metadata", "sdl"} {
			t.Run(dir.name+"_"+kind, func(t *testing.T) {
				source := syncSetup(t, testcontainer.PG18, "omni_period_"+dir.name+"_"+kind, dir.from)
				migration, err := migrations[kind](source.meta)
				if err != nil {
					t.Fatal(err)
				}
				if migration == "" {
					t.Fatal("the migration is empty")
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

// TestWalkThroughTemporalForeignKeys walks periodSchema's DDL through
// pg/analysis's Engine on PostgreSQL 18, from a database holding none of it,
// and holds the metadata the catalog writes back to the one the server syncs
// after running the same DDL.
func TestWalkThroughTemporalForeignKeys(t *testing.T) {
	ctx := context.Background()
	d := syncSetup(t, testcontainer.PG18, "omni_period_walk", "")
	result := pganalysis.Engine.WalkThrough(ctx, omnianalysis.WalkThroughRequest{
		Database:      &omnianalysis.Database{Metadata: d.meta},
		Script:        periodSchema,
		EngineVersion: testcontainer.ServerVersion(t, testcontainer.PG18),
	}, nil)
	if result.Finding != nil || result.Database == nil {
		t.Fatalf("the walk-through failed: %+v", result.Finding)
	}
	mustExec(t, d.db, periodSchema)
	synced, err := d.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(temporalFacts(synced), temporalFacts(result.Database.Metadata)); diff != "" {
		t.Errorf("the walked metadata differs from the server's (-server +walked):\n%s", diff)
	}
}
