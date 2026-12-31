package driver

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	omnianalysis "github.com/bytebase/omni/analysis"
	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/bytebase/omni/pg/analysis"
	"github.com/bytebase/omni/pg/catalog"
	"github.com/bytebase/omni/pg/internal/testcontainer"
)

// TestDump renders each server's synced corpus, testdata/sync/<role>.json,
// and holds it to testdata/dump/<role>.sql.
func TestDump(t *testing.T) {
	for _, role := range versions {
		t.Run(role, func(t *testing.T) {
			m := readGolden(t, filepath.Join("testdata", "sync", role+".json"))
			before := proto.Clone(m)
			var b strings.Builder
			if err := (&Driver{}).Dump(context.Background(), &b, m); err != nil {
				t.Fatal(err)
			}
			if !proto.Equal(before, m) {
				t.Errorf("Dump changed the metadata it was given")
			}
			if _, err := sdlDefinition(m); err != nil {
				t.Error(err)
			}
			golden := filepath.Join("testdata", "dump", role+".sql")
			if *update {
				if err := os.WriteFile(golden, []byte(b.String()), 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(string(want), b.String()); diff != "" {
				t.Errorf("Dump of %s differs from %s (-want +got):\n%s", role, golden, diff)
			}
		})
	}
}

// TestDumpRestores restores each server's dump of the corpus into an empty
// database and syncs that database again: a dump the server refuses, or one
// that orders an object before what it depends on, fails on the restore, and
// a dump that drops an attribute the server kept fails on the comparison.
// The restored database answers from a schema a dump built, so it holds none
// of the source's physical sizes or the column-position gaps its dropped
// columns left, and its name is the source's with _restored; the comparison
// ignores those.
func TestDumpRestores(t *testing.T) {
	corpus, err := os.ReadFile(filepath.Join("testdata", "corpus.sql"))
	if err != nil {
		t.Fatal(err)
	}
	for _, role := range versions {
		t.Run(role, func(t *testing.T) {
			source, restored := restoreDump(t, role, testcontainer.Database(t), restorable(string(corpus)))
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
			}
		})
	}
}

// TestDumpRestoresCollationRules checks that an ICU collation's rules restore.
// PostgreSQL 16 states them in collicurules and 17 in collrules, and a restore
// that lost them would still create a collation, one that sorts differently.
func TestDumpRestoresCollationRules(t *testing.T) {
	setup := "CREATE COLLATION public.tailored (provider = icu, locale = 'und', rules = '&V << w <<< W');\n" +
		"CREATE TABLE public.t (v text COLLATE public.tailored);"
	for _, role := range []string{"pg16", testcontainer.Default} {
		t.Run(role, func(t *testing.T) {
			source, restored := restoreDump(t, role, "omni_collation_rules", setup)
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
			}
		})
	}
}

// TestDumpRestoresRangeOverRange checks that the dump orders a type after the
// types it is declared over: a range over a range, a range over another range's
// multirange type, and a composite type whose attribute is a range. The names
// sort the other way round on purpose.
func TestDumpRestoresRangeOverRange(t *testing.T) {
	setup := "CREATE TYPE public.z_range AS RANGE (subtype = integer, multirange_type_name = public.z_multi);\n" +
		"CREATE TYPE public.a_range AS RANGE (subtype = public.z_range);\n" +
		"CREATE TYPE public.b_range AS RANGE (subtype = public.z_multi);\n" +
		"CREATE TYPE public.a_composite AS (v public.z_range);"
	source, restored := restoreDump(t, testcontainer.Default, "omni_range_over_range", setup)
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresTableAttributes checks that what only an ALTER sets on a
// table restores, a partition's own defaults and trigger states among it, and
// so do a type's modifier and a foreign key's columns to set.
func TestDumpRestoresTableAttributes(t *testing.T) {
	want := []string{
		"part_1 ALTER COLUMN v SET DEFAULT 9",
		"part_1 ENABLE ALWAYS TRIGGER part_touch",
		"part_1a ALTER COLUMN v SET DEFAULT 9",
		"part_1a ENABLE ALWAYS TRIGGER part_touch",
		"part_1b ALTER COLUMN v DROP DEFAULT",
		"part_2 REPLICA IDENTITY NOTHING",
		"part_2 DISABLE TRIGGER part_touch",
		"t ALTER COLUMN c SET STORAGE EXTERNAL",
		"t ALTER COLUMN c SET STATISTICS 500",
		"t ALTER COLUMN a SET (n_distinct=-0.5)",
		"t ALTER COLUMN c SET COMPRESSION pglz",
		"t CLUSTER ON t_c",
		"t REPLICA IDENTITY FULL",
		"typed OF public.pair",
		"typed REPLICA IDENTITY USING INDEX typed_x",
	}
	for _, role := range []string{testcontainer.Default, testcontainer.PG18} {
		t.Run(role, func(t *testing.T) {
			source, restored := restoreDump(t, role, "omni_table_attributes", tableAttributesSchema)
			var got []string
			for _, table := range source.Schemas[0].Tables {
				for _, alter := range table.Alters {
					got = append(got, table.Name+" "+alter)
				}
				partitions := table.Partitions
				for len(partitions) > 0 {
					for _, alter := range partitions[0].Alters {
						got = append(got, partitions[0].Name+" "+alter)
					}
					partitions = append(slices.Clone(partitions[0].Subpartitions), partitions[1:]...)
				}
			}
			if diff := cmp.Diff(want, got); diff != "" {
				t.Errorf("the sync reads other attributes (-want +got):\n%s", diff)
			}
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
			}
		})
	}
}

const tableAttributesSchema = `
CREATE FUNCTION public.time_diff(x time, y time) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT EXTRACT(EPOCH FROM (x - y))::float8';
CREATE TYPE public.timerange AS RANGE (subtype = time, subtype_diff = public.time_diff);
CREATE FUNCTION public.time_diff(x public.timerange, y public.timerange) RETURNS float8 LANGUAGE sql IMMUTABLE AS 'SELECT 1::float8';
CREATE DOMAIN public.busy AS public.timemultirange;
CREATE FUNCTION public.a_free(x public.timemultirange) RETURNS public.busy LANGUAGE sql IMMUTABLE AS 'SELECT x::public.busy';
CREATE TYPE public.floatrange AS RANGE (subtype = float8, subtype_diff = float8mi);
CREATE TYPE public.pair AS (x int, y text);
CREATE TABLE public.typed OF public.pair (x NOT NULL);
CREATE UNIQUE INDEX typed_x ON public.typed (x);
ALTER TABLE public.typed REPLICA IDENTITY USING INDEX typed_x;
CREATE TABLE public.a_hours (id int, gone text COMPRESSION pglz, open public.timemultirange, shifts public.timerange[]);
ALTER TABLE public.a_hours ALTER gone SET (n_distinct = 5);
ALTER TABLE public.a_hours DROP gone;
CREATE TABLE public.t (a numeric(20,-2) PRIMARY KEY, b numeric(10,2)[], c text, d varchar(5)[], e timestamptz(2)[], r public.timerange);
CREATE INDEX t_c ON public.t (c);
ALTER TABLE public.t ALTER c SET STORAGE EXTERNAL, ALTER c SET STATISTICS 500, ALTER c SET COMPRESSION pglz, ALTER a SET (n_distinct = -0.5), CLUSTER ON t_c;
ALTER TABLE public.t REPLICA IDENTITY FULL;
CREATE TABLE public.child (a numeric(20,-2), "B b" int,
	CONSTRAINT child_a FOREIGN KEY (a) REFERENCES public.t ON DELETE SET NULL (a));
ALTER TABLE public.child ADD CONSTRAINT child_nv FOREIGN KEY (a) REFERENCES public.t NOT VALID;
CREATE FUNCTION public.touched(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
CREATE FUNCTION public.touch() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN NEW; END';
CREATE TABLE public.part (k int NOT NULL, v int DEFAULT 1) PARTITION BY RANGE (k);
CREATE TRIGGER part_touch AFTER INSERT ON public.part FOR EACH ROW EXECUTE FUNCTION public.touch();
CREATE TABLE public.part_1 PARTITION OF public.part (v DEFAULT 9) FOR VALUES FROM (1) TO (10) PARTITION BY LIST (v);
CREATE TABLE public.part_1a PARTITION OF public.part_1 FOR VALUES IN (1);
CREATE TABLE public.part_1b PARTITION OF public.part_1 FOR VALUES IN (2);
CREATE TABLE public.part_2 PARTITION OF public.part DEFAULT;
ALTER TABLE public.part_1b ALTER v DROP DEFAULT;
ALTER TABLE public.part_2 REPLICA IDENTITY NOTHING;
ALTER TABLE public.part_2 DISABLE TRIGGER part_touch;
ALTER TABLE public.part_1 ENABLE ALWAYS TRIGGER part_touch;
ALTER TABLE public.part_1b ENABLE TRIGGER part_touch;
CREATE FUNCTION public.z_rows(x int) RETURNS SETOF int LANGUAGE sql AS 'SELECT x';
CREATE VIEW public.a_calls AS SELECT z, public.z_rows(1) FROM public.z_rows(2) z;
CREATE FUNCTION public.z_rows(x public.a_calls) RETURNS int LANGUAGE sql AS 'SELECT 1';
CREATE FUNCTION public.z_first(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
CREATE FUNCTION public.a_f(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
CREATE VIEW public.b AS SELECT public.a_f(1) AS x;
CREATE VIEW public.c AS SELECT x FROM public.b;
CREATE FUNCTION public.a_f(x public.c) RETURNS int LANGUAGE sql AS 'SELECT 1';
CREATE FUNCTION public.a_atomic(x int DEFAULT public.z_first(1)) RETURNS boolean LANGUAGE sql BEGIN ATOMIC SELECT NULL::public.timerange IS NULL AND public.z_first(2) = 2; END;
CREATE FUNCTION public.a_return() RETURNS int LANGUAGE sql RETURN public.z_first(3);
CREATE VIEW public.a_test AS SELECT x FROM json_to_record('{}') AS t(x public.timerange);
CREATE TYPE public."A.r (x)" AS RANGE (subtype = time, subtype_diff = public.time_diff);
CREATE FUNCTION public.a_dotted(x public."A.r (x)") RETURNS public."A.r (x)" LANGUAGE sql AS 'SELECT x';
CREATE VIEW public.a_dotted_view AS SELECT NULL::public."A.r (x)"[] AS x, public."A.r (x)"('09:00', '17:00') AS y;
CREATE SCHEMA "s.x";
CREATE TABLE "s.x".z (id int);
CREATE DOMAIN "s.x".d AS "s.x".z;
CREATE FUNCTION "s.x".a(x "s.x".d) RETURNS int LANGUAGE sql AS 'SELECT 1';
CREATE DOMAIN "s.x"._e AS "s.x".z;
CREATE FUNCTION "s.x".f(x "s.x"._e) RETURNS int LANGUAGE sql AS 'SELECT 1';
CREATE TABLE "s.x".a_row (id int DEFAULT "s.x".f(NULL::"s.x"._e));
CREATE DOMAIN "s.x".e AS "s.x".a_row;
CREATE FUNCTION public.b_calls() RETURNS int LANGUAGE sql RETURN abs(1);
CREATE FUNCTION public.abs(x text) RETURNS int LANGUAGE sql RETURN public.b_calls();
CREATE FUNCTION public.c_f(x int) RETURNS int LANGUAGE sql AS 'SELECT x';
CREATE FUNCTION public.c_f(x numeric) RETURNS int LANGUAGE sql RETURN public.c_f(x::int);
CREATE FUNCTION public.c_f(x text) RETURNS int LANGUAGE sql RETURN public.c_f(x::numeric);
CREATE VIEW public.a_typeid AS SELECT 'public.timerange'::regtype AS x;
CREATE FUNCTION public.z_fixed(x int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT x';
CREATE TABLE public.a_uses (x int, CHECK (public.z_fixed(x) > 0), EXCLUDE USING btree (public.z_fixed(x) WITH =));
CREATE INDEX a_uses_x ON public.a_uses (public.z_fixed(x));
CREATE TABLE public.a_parts (id int, x time) PARTITION BY RANGE (id);
CREATE TABLE public.a_parts_1 PARTITION OF public.a_parts (CHECK (x <@ public.timerange('09:00', '17:00')), CHECK (public.z_fixed(id) > 0)) DEFAULT;
CREATE FOREIGN DATA WRAPPER w;
CREATE SERVER s FOREIGN DATA WRAPPER w;
CREATE FOREIGN TABLE public.a_far (x time DEFAULT lower(public.timerange('09:00', '17:00'))) SERVER s;
CREATE VIEW public.a_view AS SELECT NULL::public.timerange AS r, public.timerange('09:00', '17:00') AS s, public.touched(1) AS t;
CREATE MATERIALIZED VIEW public.a_kept AS SELECT public.timerange('09:00', '17:00') AS s, z FROM public.z_rows(public.touched(2)) z;
CREATE TABLE public.a_checked (x time DEFAULT lower(public.timerange('09:00', '17:00')), CHECK (public.timerange('09:00', '17:00') @> x));
CREATE VIEW public.v AS SELECT a, c FROM public.t;
ALTER VIEW public.v ALTER c SET DEFAULT 'x';
`

// TestDumpRestoresChildGenerationExpression checks that a table's own
// expression for a generated column it inherits, which PostgreSQL 17's SET
// EXPRESSION gives it, restores instead of its parent's.
func TestDumpRestoresChildGenerationExpression(t *testing.T) {
	setup := "CREATE TABLE public.p (x integer, y integer GENERATED ALWAYS AS (x * 2) STORED);\n" +
		"CREATE TABLE public.c () INHERITS (public.p);\n" +
		"ALTER TABLE ONLY public.c ALTER COLUMN y SET EXPRESSION AS (x * 3);"
	source, restored := restoreDump(t, testcontainer.Default, "omni_child_generation", setup)
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresGeneratedColumnFunction checks that a STORED generated
// column whose expression calls a user function restores: the dump must
// create the function before the table, though the table's name sorts first.
func TestDumpRestoresGeneratedColumnFunction(t *testing.T) {
	setup := "CREATE FUNCTION public.zz_double(n integer) RETURNS integer LANGUAGE sql IMMUTABLE AS $$ SELECT n * 2 $$;\n" +
		"CREATE TABLE public.aa_gen (base integer, doubled integer GENERATED ALWAYS AS (public.zz_double(base)) STORED);"
	source, restored := restoreDump(t, testcontainer.Default, "omni_gen_fn", setup)
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresOverloadedFunctionDefault checks that a column default
// calling an overloaded function restores even when another overload takes
// the table's own row type: the dump must create the integer overload before
// the table without making the table depend on the row-type overload.
func TestDumpRestoresOverloadedFunctionDefault(t *testing.T) {
	setup := "CREATE FUNCTION public.aa_f(n integer) RETURNS integer LANGUAGE sql IMMUTABLE AS $$ SELECT n $$;\n" +
		"CREATE TABLE public.zz_t (id integer DEFAULT public.aa_f(1));\n" +
		"CREATE FUNCTION public.aa_f(r public.zz_t) RETURNS integer LANGUAGE sql IMMUTABLE AS $$ SELECT 1 $$;"
	source, restored := restoreDump(t, testcontainer.Default, "omni_overload_fn", setup)
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresForeignTableDefaults checks that a foreign table follows the
// sequence and function its column defaults name: those are created through the
// same dependency order as an ordinary table's.
func TestDumpRestoresForeignTableDefaults(t *testing.T) {
	setup := "CREATE EXTENSION postgres_fdw;\n" +
		"CREATE SERVER loopback FOREIGN DATA WRAPPER postgres_fdw OPTIONS (host 'localhost', dbname 'postgres');\n" +
		"CREATE SEQUENCE public.remote_id;\n" +
		"CREATE FUNCTION public.remote_token() RETURNS text LANGUAGE sql AS $$ SELECT 'x'::text $$;\n" +
		"CREATE FOREIGN TABLE public.remote_defaults (\n" +
		"    id bigint OPTIONS (column_name 'remote_id') DEFAULT nextval('public.remote_id'),\n" +
		"    token text DEFAULT public.remote_token(),\n" +
		"    CONSTRAINT remote_positive CHECK (id > 0)\n" +
		") SERVER loopback OPTIONS (schema_name 'public', table_name 'defaults');\n" +
		"CREATE SEQUENCE public.remote_owned_seq OWNED BY public.remote_defaults.id;\n" +
		"COMMENT ON FOREIGN TABLE public.remote_defaults IS 'remote defaults';\n" +
		"COMMENT ON COLUMN public.remote_defaults.token IS 'remote token';\n" +
		"COMMENT ON CONSTRAINT remote_positive ON public.remote_defaults IS 'remote positive';\n" +
		"CREATE FUNCTION public.remote_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;\n" +
		"CREATE TRIGGER remote_defaults_trg BEFORE INSERT ON public.remote_defaults FOR EACH ROW EXECUTE FUNCTION public.remote_audit();\n" +
		"CREATE FUNCTION public.read_remote(r public.remote_defaults) RETURNS integer LANGUAGE sql AS $$ SELECT 1 $$;"
	source, restored := restoreDump(t, testcontainer.Default, "omni_foreign_default", setup)
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresForeignPartition checks that a foreign table that is also a
// partition is created once, as a foreign table, and attached to its parent.
func TestDumpRestoresForeignPartition(t *testing.T) {
	setup := "CREATE EXTENSION postgres_fdw;\n" +
		"CREATE SERVER loopback FOREIGN DATA WRAPPER postgres_fdw OPTIONS (host 'localhost', dbname 'postgres');\n" +
		"CREATE TABLE public.pt (id integer CHECK (id > 0)) PARTITION BY RANGE (id);\n" +
		"CREATE FOREIGN TABLE public.pt_remote PARTITION OF public.pt FOR VALUES FROM (0) TO (10)\n" +
		"    SERVER loopback OPTIONS (schema_name 'public', table_name 'x');\n" +
		"COMMENT ON FOREIGN TABLE public.pt_remote IS 'remote partition';\n" +
		"COMMENT ON CONSTRAINT pt_id_check ON public.pt_remote IS 'remote check';\n" +
		"CREATE FUNCTION public.pt_audit() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;\n" +
		"CREATE TRIGGER pt_trg BEFORE INSERT ON public.pt FOR EACH ROW EXECUTE FUNCTION public.pt_audit();\n" +
		"CREATE SEQUENCE public.pt_remote_seq OWNED BY public.pt_remote.id;"
	source, restored := restoreDump(t, testcontainer.Default, "omni_foreign_partition", setup)
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
	}
}

// TestDumpRestoresForeignDataWrapper checks that a wrapper the database
// declares itself is written before the server that names it, with its handler,
// validator and options.
func TestDumpRestoresForeignDataWrapper(t *testing.T) {
	setup := "CREATE EXTENSION postgres_fdw;\n" +
		"CREATE FOREIGN DATA WRAPPER bare_fdw;\n" +
		"CREATE SERVER bare_server FOREIGN DATA WRAPPER bare_fdw;\n" +
		"CREATE FOREIGN DATA WRAPPER handled_fdw HANDLER postgres_fdw_handler VALIDATOR postgres_fdw_validator;\n" +
		"CREATE SERVER handled_server FOREIGN DATA WRAPPER handled_fdw OPTIONS (host 'localhost', dbname 'postgres');\n" +
		"CREATE SERVER typed_server TYPE 'foo' VERSION '1' FOREIGN DATA WRAPPER bare_fdw;\n" +
		"CREATE SERVER empty_server TYPE '' VERSION '' FOREIGN DATA WRAPPER bare_fdw;\n" +
		"CREATE FOREIGN TABLE public.handled_remote (id integer) SERVER handled_server OPTIONS (schema_name 'public', table_name 'x');"
	source, restored := restoreDump(t, testcontainer.Default, "omni_foreign_wrapper", setup)
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
	}
}

// TestDefinitionsRestoreQuotedNames restores, from its dump, a schema whose
// every name holds a double quote, so each name the dump writes must be
// quoted with the quote doubled. TestSyncedQuotedNamesMigrate holds the SDL
// and the migrations to the same names.
func TestDefinitionsRestoreQuotedNames(t *testing.T) {
	source, restored := restoreDump(t, testcontainer.Default, "omni_quoted_names", quotedNamesSchema+quotedNamesDumpOnly)
	if diff := restoreDiff(source, restored); diff != "" {
		t.Errorf("the restored database differs from the source (-source +restored):\n%s", diff)
	}
}

// quotedNamesDumpOnly holds the objects of quoted names that the dump writes
// and SDL does not.
const quotedNamesDumpOnly = `
CREATE TYPE "q""s"."ra""nge" AS RANGE (subtype = int4);
COMMENT ON TYPE "q""s"."ra""nge" IS 'r"ange';
CREATE COLLATION "q""s"."co""ll" FROM "C";
COMMENT ON COLLATION "q""s"."co""ll" IS 'c"oll';
CREATE TABLE "q""s"."ex""tra" (
    "c""ol" text COLLATE "q""s"."co""ll",
    "r""ng" "q""s"."ra""nge",
    CONSTRAINT "e""x" EXCLUDE USING gist ("r""ng" WITH &&)
);
COMMENT ON COLUMN "q""s"."v""iew"."c""ol" IS 'v"col';
COMMENT ON CONSTRAINT "c""hk" ON "q""s"."ta""ble" IS 'c"hk';
COMMENT ON CONSTRAINT "pk""ey" ON "q""s"."ta""ble" IS 'p"k';
COMMENT ON CONSTRAINT "f""k" ON "q""s"."ch""ild" IS 'f"k';
CREATE FOREIGN DATA WRAPPER "f""dw";
CREATE SERVER "s""rv" FOREIGN DATA WRAPPER "f""dw";
CREATE FOREIGN TABLE "q""s"."f""t" ("c""1" int CONSTRAINT "f""t_chk" CHECK ("c""1" > 0)) SERVER "s""rv";
`

const quotedNamesSchema = `
CREATE SCHEMA "q""s";
COMMENT ON SCHEMA "q""s" IS 'it''s "odd"';
CREATE TYPE "q""s"."mo""od" AS ENUM ('ha"ppy', 'sa''d');
COMMENT ON TYPE "q""s"."mo""od" IS 'e"n''um';
CREATE TYPE "q""s"."pa""ir" AS ("a""x" int, "b""y" text);
COMMENT ON TYPE "q""s"."pa""ir" IS 'c"omp';
COMMENT ON COLUMN "q""s"."pa""ir"."a""x" IS 'a"ttr';
CREATE DOMAIN "q""s"."po""s" AS int CONSTRAINT "po""s_chk" CHECK (VALUE > 0);
COMMENT ON DOMAIN "q""s"."po""s" IS 'd"om';
COMMENT ON CONSTRAINT "po""s_chk" ON DOMAIN "q""s"."po""s" IS 'd"chk';
CREATE SEQUENCE "q""s"."se""q";
COMMENT ON SEQUENCE "q""s"."se""q" IS 's"eq';
CREATE TABLE "q""s"."ta""ble" (
    "i""d" serial CONSTRAINT "pk""ey" PRIMARY KEY,
    "c""ol" text CONSTRAINT "c""hk" CHECK ("c""ol" <> ''),
    "m""ood" "q""s"."mo""od" DEFAULT 'ha"ppy',
    "p""os" "q""s"."po""s",
    "n""ext" bigint DEFAULT nextval('"q""s"."se""q"'),
    "g""en" int GENERATED ALWAYS AS ("i""d" * 2) STORED,
    CONSTRAINT "u""q" UNIQUE ("c""ol")
);
COMMENT ON TABLE "q""s"."ta""ble" IS 't"able';
COMMENT ON COLUMN "q""s"."ta""ble"."c""ol" IS 'c"ol';
CREATE TABLE "q""s"."ch""ild" (
    "i""d" int CONSTRAINT "f""k" REFERENCES "q""s"."ta""ble" ("i""d"),
    "p""air" "q""s"."pa""ir"
);
CREATE INDEX "i""dx" ON "q""s"."ta""ble" ("m""ood");
COMMENT ON INDEX "q""s"."i""dx" IS 'i"dx';
CREATE VIEW "q""s"."v""iew" AS SELECT "i""d", "c""ol" FROM "q""s"."ta""ble";
COMMENT ON VIEW "q""s"."v""iew" IS 'v"iew';
CREATE MATERIALIZED VIEW "q""s"."m""v" AS SELECT "i""d" FROM "q""s"."ta""ble";
CREATE INDEX "m""v_idx" ON "q""s"."m""v" ("i""d");
COMMENT ON MATERIALIZED VIEW "q""s"."m""v" IS 'm"v';
CREATE FUNCTION "q""s"."f""n"("a""rg" int) RETURNS int LANGUAGE sql IMMUTABLE AS 'SELECT 1';
COMMENT ON FUNCTION "q""s"."f""n"(int) IS 'f"n';
CREATE PROCEDURE "q""s"."p""roc"() LANGUAGE sql AS 'SELECT 1';
CREATE FUNCTION "q""s"."t""rg"() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;
CREATE TRIGGER "t""rigger" BEFORE INSERT ON "q""s"."ta""ble" FOR EACH ROW EXECUTE FUNCTION "q""s"."t""rg"();
COMMENT ON TRIGGER "t""rigger" ON "q""s"."ta""ble" IS 't"rg';
ALTER TABLE "q""s"."ta""ble" ENABLE ROW LEVEL SECURITY;
CREATE POLICY "p""ol" ON "q""s"."ta""ble" USING (true);
COMMENT ON POLICY "p""ol" ON "q""s"."ta""ble" IS 'p"ol';
CREATE TABLE "q""s"."pa""rted" ("k""ey" int) PARTITION BY RANGE ("k""ey");
CREATE TABLE "q""s"."pa""rt1" PARTITION OF "q""s"."pa""rted" FOR VALUES FROM (0) TO (10);
CREATE INDEX "pa""rted_idx" ON "q""s"."pa""rted" ("k""ey");
CREATE FUNCTION "q""s"."e""vt"() RETURNS event_trigger LANGUAGE plpgsql AS $$ BEGIN END $$;
CREATE EVENT TRIGGER "e""vt" ON ddl_command_end EXECUTE FUNCTION "q""s"."e""vt"();
ALTER EVENT TRIGGER "e""vt" DISABLE;
COMMENT ON EVENT TRIGGER "e""vt" IS 'e"vt';
`

// restoreDiff compares a source database and its dump's restore, ignoring
// what a restore cannot carry: the database name, a table's physical sizes
// and row estimate, and the column positions the source's dropped columns
// left gaps in.
func restoreDiff(source, restored *metadatapb.DatabaseSchemaMetadata) string {
	return cmp.Diff(source, restored, protocmp.Transform(),
		protocmp.IgnoreFields(&metadatapb.DatabaseSchemaMetadata{}, "name"),
		protocmp.IgnoreFields(&metadatapb.TableMetadata{}, "data_size", "index_size", "row_count"),
		protocmp.IgnoreFields(&metadatapb.ColumnMetadata{}, "position"),
	)
}

// renderer writes a synced snapshot as the text a restore executes.
type renderer func(*metadatapb.DatabaseSchemaMetadata) (string, error)

// dumpDefinition renders the pg_dump-style script pg/driver writes.
func dumpDefinition(m *metadatapb.DatabaseSchemaMetadata) (string, error) {
	var dump strings.Builder
	if err := (&Driver{}).Dump(context.Background(), &dump, m); err != nil {
		return "", err
	}
	return dump.String(), nil
}

// sdlDefinition renders the declarative form of the same snapshot, which the
// SDL check accepts.
func sdlDefinition(m *metadatapb.DatabaseSchemaMetadata) (string, error) {
	sdl, err := catalog.DatabaseDefinition(m, catalog.DefinitionOptions{SDLFormat: true})
	if err != nil {
		return "", err
	}
	if findings := analysis.Engine.CheckSDL([]omnianalysis.SDLFile{{Path: "sdl", Text: sdl}})[0]; len(findings) > 0 {
		return "", fmt.Errorf("the SDL check reports %+v", findings)
	}
	return sdl, nil
}

// restoreDump syncs setup into sourceName on the server of role, dumps it,
// restores the dump into an empty database, and syncs that database, returning
// the source and restored metadata. A restore the server refuses fails t.
func restoreDump(t *testing.T, role, sourceName, setup string) (source, restored *metadatapb.DatabaseSchemaMetadata) {
	t.Helper()
	return restoreDefinition(t, role, sourceName, setup, dumpDefinition)
}

// restoreDefinition is restoreDump with the form of the definition chosen: the
// text it restores is render(source).
func restoreDefinition(t *testing.T, role, sourceName, setup string, render renderer) (source, restored *metadatapb.DatabaseSchemaMetadata) {
	t.Helper()
	m, restoredName, err := renderAndRestore(t, role, sourceName, setup, render)
	if err != nil {
		t.Fatalf("restoring the definition: %v", err)
	}
	// Sync on a connection of its own: the dump's header set the restoring
	// connection's search_path, which a sync reads before its own transaction.
	db := testcontainer.OpenDatabaseNumberingOIDs(t, role, restoredName)
	t.Cleanup(func() { db.Close() })
	restoredDriver := &Driver{db: db, databaseName: restoredName}
	restoredMeta, err := restoredDriver.SyncDatabase(context.Background())
	if err != nil {
		t.Fatalf("syncing the restored database: %v", err)
	}
	return m, restoredMeta
}

// renderAndRestore syncs setup into sourceName, restores render(snapshot) into
// sourceName+"_restored", and returns the source metadata, the restored
// database's name, and the server's restore error.
func renderAndRestore(t *testing.T, role, sourceName, setup string, render renderer) (*metadatapb.DatabaseSchemaMetadata, string, error) {
	t.Helper()
	ctx := context.Background()
	src := &Driver{db: testcontainer.OpenDatabaseNumberingOIDs(t, role, sourceName), databaseName: sourceName}
	t.Cleanup(func() { src.db.Close() })
	mustExec(t, src.db, setup)
	m, err := src.SyncDatabase(ctx)
	if err != nil {
		t.Fatal(err)
	}
	text, err := render(m)
	if err != nil {
		t.Fatal(err)
	}
	restoredName := sourceName + "_restored"
	db := testcontainer.OpenDatabase(t, role, restoredName)
	t.Cleanup(func() { db.Close() })
	_, err = db.ExecContext(ctx, text)
	return m, restoredName, err
}

// TestSDLRestoresPartitions restores a partitioned schema from its SDL instead
// of its dump. SDL is what a schema is written down as, so it must name every
// partition, its bound and its index attachment: a restore that misses one
// loses the partitioning the sync read.
func TestSDLRestoresPartitions(t *testing.T) {
	for _, role := range versions {
		t.Run(role, func(t *testing.T) {
			source, restored := restoreDefinition(t, role, "omni_sdl_partition", partitionedSchema, sdlDefinition)
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the schema the SDL restores differs from the source (-source +restored):\n%s", diff)
			}
		})
	}
}

// partitionedSchema is the schema the SDL restore is held to: a range partition
// sub-partitioned by list with a default partition, a partition whose bounds are
// multi-column with MINVALUE and MAXVALUE, a hash partition, quoted mixed-case
// names, a primary key every partition inherits, partitioned indexes, and a
// table attached after it was created with a CHECK, an index and a primary key
// of its own.
const partitionedSchema = `
CREATE SCHEMA app;
CREATE TABLE app."Measure" (
    "City" integer NOT NULL,
    "Day" date NOT NULL,
    "Region" text NOT NULL,
    CONSTRAINT measure_city_check CHECK ("City" > 0)
) PARTITION BY RANGE ("Day");
CREATE TABLE app."Measure 2025" PARTITION OF app."Measure"
    FOR VALUES FROM ('2025-01-01') TO ('2026-01-01') PARTITION BY LIST ("Region");
CREATE TABLE app."Measure 2025 EU" PARTITION OF app."Measure 2025" FOR VALUES IN ('eu');
CREATE TABLE app."Measure 2025 Other" PARTITION OF app."Measure 2025" DEFAULT;
CREATE TABLE app."Measure 2026" PARTITION OF app."Measure"
    FOR VALUES FROM ('2026-01-01') TO ('2027-01-01');
CREATE INDEX measure_city ON app."Measure" ("City", "Day");
CREATE UNIQUE INDEX measure_key ON app."Measure" ("City", "Day", "Region");
CREATE TABLE app.bounds (a integer NOT NULL, b integer NOT NULL) PARTITION BY RANGE (a, b);
CREATE TABLE app.bounds_low PARTITION OF app.bounds FOR VALUES FROM (MINVALUE, MINVALUE) TO (10, MAXVALUE);
CREATE TABLE app.bounds_high PARTITION OF app.bounds FOR VALUES FROM (10, MAXVALUE) TO (MAXVALUE, MAXVALUE);
CREATE TABLE app.sharded (id integer) PARTITION BY HASH (id);
CREATE TABLE app.sharded_0 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 0);
CREATE TABLE app.sharded_1 PARTITION OF app.sharded FOR VALUES WITH (MODULUS 2, REMAINDER 1);
CREATE TABLE app.pk (id integer NOT NULL, d date NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE (d);
CREATE TABLE app.pk_1 PARTITION OF app.pk FOR VALUES FROM ('2025-01-01') TO ('2026-01-01');
CREATE TABLE app.pk_2 PARTITION OF app.pk DEFAULT;
CREATE TABLE app.late (id integer NOT NULL, v text) PARTITION BY LIST (v);
CREATE TABLE app.late_x (id integer NOT NULL, v text NOT NULL, CONSTRAINT late_x_positive CHECK (id > 0));
ALTER TABLE app.late ATTACH PARTITION app.late_x FOR VALUES IN ('x');
CREATE INDEX late_x_id ON app.late_x (id);
ALTER TABLE app.late_x ADD CONSTRAINT late_x_pkey PRIMARY KEY (id);
CREATE TABLE app.cross_schema (id integer NOT NULL, v text) PARTITION BY LIST (v);
CREATE SCHEMA other;
CREATE TABLE other.cross_schema_a PARTITION OF app.cross_schema FOR VALUES IN ('a');
COMMENT ON TABLE other.cross_schema_a IS 'remote';
`

// TestSDLRestoresForeignKeys restores from its SDL a schema whose tables
// reference tables that sort after them. SDL writes a foreign key inside its
// table and allows no ALTER TABLE that adds one, so a table must come after
// every table it references.
func TestSDLRestoresForeignKeys(t *testing.T) {
	for _, role := range versions {
		t.Run(role, func(t *testing.T) {
			source, restored := restoreDefinition(t, role, "omni_sdl_fk", foreignKeySchema, sdlDefinition)
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the schema the SDL restores differs from the source (-source +restored):\n%s", diff)
			}
		})
	}
}

// foreignKeySchema is the schema the SDL restore of foreign keys is held to:
// a chain whose referencing table sorts first, a table referencing two
// others, a self-reference, a key onto a unique index rather than a
// constraint, a table referencing one in a schema that sorts after its own,
// and a MATCH FULL key.
const foreignKeySchema = `
CREATE TABLE public.zeta (id integer PRIMARY KEY);
CREATE TABLE public.mid (id integer PRIMARY KEY, z integer REFERENCES public.zeta (id));
CREATE TABLE public.alpha (id integer PRIMARY KEY, m integer REFERENCES public.mid (id), z integer REFERENCES public.zeta (id) ON DELETE CASCADE);
CREATE TABLE public.self_ref (id integer PRIMARY KEY, parent integer REFERENCES public.self_ref (id));
CREATE TABLE public.uix (k integer);
CREATE UNIQUE INDEX uix_k ON public.uix (k);
CREATE TABLE public.a_uix (k integer REFERENCES public.uix (k));
CREATE SCHEMA app;
CREATE TABLE app.a_ref (id integer, z integer REFERENCES public.zeta (id));
CREATE TABLE public.b_ref (id integer, a integer REFERENCES public.alpha (id));
CREATE TABLE public.pair (a integer, b integer, CONSTRAINT pair_key UNIQUE (a, b));
CREATE TABLE public.full_ref (a integer, b integer, CONSTRAINT full_ref_fk FOREIGN KEY (a, b) REFERENCES public.pair (a, b) MATCH FULL ON DELETE SET NULL);
`

// TestSDLRestoresInheritance restores from its SDL a schema whose inheriting
// tables sort before the tables they inherit from. CREATE TABLE ... INHERITS
// names parents that exist, and SDL writes no ALTER TABLE ... INHERIT, so a
// table must come after its parents. A partition is written with its
// partitioned table, whatever its name.
func TestSDLRestoresInheritance(t *testing.T) {
	for _, role := range versions {
		t.Run(role, func(t *testing.T) {
			source, restored := restoreDefinition(t, role, "omni_sdl_inherit", inheritanceSchema, sdlDefinition)
			if diff := restoreDiff(source, restored); diff != "" {
				t.Errorf("the schema the SDL restores differs from the source (-source +restored):\n%s", diff)
			}
		})
	}
}

// inheritanceSchema is the schema the SDL restore of inheritance is held to: a
// child whose name sorts before its parent's, a grandchild sorting before
// both, a table inheriting from two parents that sort after it, a child in a
// schema that sorts before its parent's, and partitions whose names sort
// before their partitioned table's, one attached with NOT NULL constraints
// of its own, which PostgreSQL 18 names apart from its parent's.
const inheritanceSchema = `
CREATE TABLE public.z_parent (id integer NOT NULL, note text DEFAULT 'n', CONSTRAINT z_parent_id_check CHECK (id > 0));
CREATE TABLE public.m_child (extra integer) INHERITS (public.z_parent);
CREATE TABLE public.a_grandchild (below integer NOT NULL) INHERITS (public.m_child);
CREATE TABLE public.y_other (tag text NOT NULL);
CREATE TABLE public.b_two (n integer) INHERITS (public.z_parent, public.y_other);
CREATE SCHEMA app;
CREATE TABLE app.child () INHERITS (public.z_parent);
CREATE TABLE public.z_parted (id integer NOT NULL, v text) PARTITION BY LIST (v);
CREATE TABLE public.a_part PARTITION OF public.z_parted FOR VALUES IN ('a');
CREATE TABLE public.a_part2 (id integer CONSTRAINT a_part2_own NOT NULL, v text NOT NULL);
ALTER TABLE public.z_parted ATTACH PARTITION public.a_part2 FOR VALUES IN ('b');
`

// gapMarker ends a corpus line whose objects a dump cannot faithfully
// restore yet, so TestDumpRestores leaves it out; TestDumpGaps holds each
// such gap and why.
const gapMarker = "-- not restorable: TestDumpGaps"

// restorable is the corpus without its gapMarker lines.
func restorable(corpus string) string {
	var kept []string
	for _, line := range strings.Split(corpus, "\n") {
		if !strings.HasSuffix(line, gapMarker) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// TestSDLCheckAcceptsSyncedRelations holds the SDL check to a schema whose
// views read relations other than tables and views, and a CTE of a subquery,
// whose foreign key references an inheriting table's inherited column, and
// whose names hold a parenthesis.
func TestSDLCheckAcceptsSyncedRelations(t *testing.T) {
	db := testcontainer.OpenDatabaseNumberingOIDs(t, "default", "omni_sdl_check")
	t.Cleanup(func() { db.Close() })
	mustExec(t, db, `
CREATE EXTENSION file_fdw;
CREATE SERVER files FOREIGN DATA WRAPPER file_fdw;
CREATE FOREIGN TABLE ft (line text) SERVER files OPTIONS (filename '/dev/null');
CREATE SEQUENCE s;
CREATE TABLE parent (id int, note text DEFAULT E'\'(') PARTITION BY LIST (id);
CREATE TABLE child PARTITION OF parent (CONSTRAINT child_pk PRIMARY KEY (id)) FOR VALUES IN (1);
CREATE TABLE ref (id int, CONSTRAINT ref_fk FOREIGN KEY (id) REFERENCES child (id));
CREATE MATERIALIZED VIEW mv AS SELECT id FROM parent;
CREATE VIEW "v(" AS SELECT m.id, f.line, s.last_value FROM mv m, ft f, s
	WHERE m.id IN (WITH c AS (SELECT id FROM ref) SELECT id FROM c);
`)
	m, err := (&Driver{db: db, databaseName: "omni_sdl_check"}).SyncDatabase(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sdlDefinition(m); err != nil {
		t.Fatal(err)
	}
}
