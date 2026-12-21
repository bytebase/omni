package analysis

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bytebase/omni/v1review/code"

	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/analysis"
	"github.com/bytebase/omni/metadata"
)

// The versions pg/driver's SyncInstance records for the pinned PostgreSQL 18
// and 17 servers (pg/driver/testdata/sync/instance.json), which Bytebase
// passes as EngineVersion.
const (
	pg18Version = "18.0.7"
	pg17Version = "17.0.12"
)

// pg18Forms are schema objects written in syntax PostgreSQL 18 added, one of
// each family a schema holds, as SDL and as the synced metadata of public.t.
var pg18Forms = []struct {
	name string
	sdl  string
	// columns, checks, indexes, foreignKeys and function are what the synced
	// public.t (a integer) and its schema gain.
	columns     []*metadata.ColumnMetadata
	checks      []*metadata.CheckConstraintMetadata
	indexes     []*metadata.IndexMetadata
	foreignKeys []*metadata.ForeignKeyMetadata
	function    *metadata.FunctionMetadata
	// want is in the migration to the form from public.t (a integer).
	want string
}{
	{
		name:    "virtual generated column",
		sdl:     "CREATE TABLE public.t (a integer, b integer GENERATED ALWAYS AS (a + 1) VIRTUAL);",
		columns: []*metadata.ColumnMetadata{{Name: "b", Type: "integer", Nullable: true, Position: 2, Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_VIRTUAL, Expression: "(a + 1)"}}},
		want:    "ALTER TABLE public.t ADD COLUMN b integer GENERATED ALWAYS AS ((a + 1)) VIRTUAL",
	},
	{
		name:   "NOT ENFORCED check",
		sdl:    "CREATE TABLE public.t (a integer, CONSTRAINT k CHECK (a > 0) NOT ENFORCED);",
		checks: []*metadata.CheckConstraintMetadata{{Name: "k", Expression: "(a > 0) NOT ENFORCED", NotEnforced: true}},
		want:   "ALTER TABLE public.t ADD CONSTRAINT k CHECK ((a > 0)) NOT ENFORCED",
	},
	{
		name: "RETURNING WITH in a SQL-standard body",
		sdl:  "CREATE TABLE public.t (a integer);\nCREATE FUNCTION public.bump() RETURNS SETOF integer LANGUAGE sql BEGIN ATOMIC UPDATE public.t SET a = a + 1 RETURNING WITH (OLD AS o) o.a; END;",
		function: &metadata.FunctionMetadata{Name: "bump", Signature: "bump()",
			Definition: "CREATE OR REPLACE FUNCTION public.bump()\n RETURNS SETOF integer\n LANGUAGE sql\nBEGIN ATOMIC\n UPDATE t SET a = (t.a + 1)\n  RETURNING WITH (OLD AS o) o.a;\nEND\n"},
		want: "RETURNING WITH (OLD AS o) o.a",
	},
	{
		name: "RETURNING WITH in a string body",
		sdl:  "CREATE TABLE public.t (a integer);\nCREATE FUNCTION public.bump() RETURNS SETOF integer LANGUAGE sql AS $$UPDATE public.t SET a = a + 1 RETURNING WITH (OLD AS o) o.a$$;",
		function: &metadata.FunctionMetadata{Name: "bump", Signature: "bump()",
			Definition: "CREATE OR REPLACE FUNCTION public.bump()\n RETURNS SETOF integer\n LANGUAGE sql\nAS $function$UPDATE public.t SET a = a + 1 RETURNING WITH (OLD AS o) o.a$function$\n"},
		want: "RETURNING WITH (OLD AS o) o.a",
	},
	{
		// PL/pgSQL compiles every SQL statement of the body at CREATE
		// FUNCTION, RETURN QUERY's among them.
		name: "RETURNING WITH in a PL/pgSQL body",
		sdl:  "CREATE TABLE public.t (a integer);\nCREATE FUNCTION public.bump() RETURNS SETOF integer LANGUAGE plpgsql AS $$BEGIN RETURN QUERY UPDATE public.t SET a = a + 1 RETURNING WITH (OLD AS o) o.a; END$$;",
		function: &metadata.FunctionMetadata{Name: "bump", Signature: "bump()",
			Definition: "CREATE OR REPLACE FUNCTION public.bump()\n RETURNS SETOF integer\n LANGUAGE plpgsql\nAS $function$BEGIN RETURN QUERY UPDATE public.t SET a = a + 1 RETURNING WITH (OLD AS o) o.a; END$function$\n"},
		want: "RETURNING WITH (OLD AS o) o.a",
	},
	{
		name:    "temporal key",
		sdl:     "CREATE TABLE public.t (a integer, id int4range NOT NULL, valid_at daterange NOT NULL, CONSTRAINT t_pkey PRIMARY KEY (id, valid_at WITHOUT OVERLAPS));",
		columns: temporalColumns,
		indexes: []*metadata.IndexMetadata{temporalKey},
		want:    "PRIMARY KEY (id, valid_at WITHOUT OVERLAPS)",
	},
	{
		// The metadata has no field for PERIOD; the migration infers it from
		// the temporal key the foreign key references.
		name: "foreign key using PERIOD",
		sdl: "CREATE TABLE public.t (a integer, id int4range NOT NULL, valid_at daterange NOT NULL, parent int4range, CONSTRAINT t_pkey PRIMARY KEY (id, valid_at WITHOUT OVERLAPS), " +
			"CONSTRAINT t_parent FOREIGN KEY (parent, PERIOD valid_at) REFERENCES public.t (id, PERIOD valid_at));",
		columns: append(temporalColumns[:2:2], &metadata.ColumnMetadata{Name: "parent", Type: "int4range", Nullable: true, Position: 4}),
		indexes: []*metadata.IndexMetadata{temporalKey},
		foreignKeys: []*metadata.ForeignKeyMetadata{{Name: "t_parent", Columns: []string{"parent", "valid_at"}, ReferencedSchema: "public", ReferencedTable: "t",
			ReferencedColumns: []string{"id", "valid_at"}, OnDelete: "NO ACTION", OnUpdate: "NO ACTION", MatchType: "SIMPLE"}},
		want: "FOREIGN KEY (parent, PERIOD valid_at) REFERENCES public.t (id, PERIOD valid_at)",
	},
}

// temporalColumns and temporalKey are a temporal key's columns and its
// index as pg/driver syncs them from PostgreSQL 18: a unique GiST index.
var (
	temporalColumns = []*metadata.ColumnMetadata{
		{Name: "id", Type: "int4range", Nullable: false, Position: 2},
		{Name: "valid_at", Type: "daterange", Nullable: false, Position: 3},
	}
	temporalKey = &metadata.IndexMetadata{Name: "t_pkey", Type: "gist", Primary: true, Unique: true, IsConstraint: true,
		Expressions: []string{"id", "valid_at"}, Definition: "CREATE UNIQUE INDEX t_pkey ON public.t USING gist (id, valid_at)"}
)

// pg18FormSchema is the synced public.t (a integer) with columns and checks
// added, in a schema with function when it is not nil.
func pg18FormSchema(columns []*metadata.ColumnMetadata, checks []*metadata.CheckConstraintMetadata, function *metadata.FunctionMetadata) *analysis.Database {
	schema := &metadata.SchemaMetadata{Name: "public", Tables: []*metadata.TableMetadata{{
		Name:             "t",
		Columns:          append([]*metadata.ColumnMetadata{{Name: "a", Type: "integer", Nullable: true, Position: 1}}, columns...),
		CheckConstraints: checks,
	}}}
	if function != nil {
		schema.Functions = []*metadata.FunctionMetadata{function}
	}
	return &analysis.Database{Metadata: &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{schema}}}
}

// TestPGSDLMigrationEngineVersion migrates SDL to each PostgreSQL 18 form for
// the version Bytebase records: an 18 server, or one whose version is unknown,
// takes it, and a 17 server refuses the target as PostgreSQL 17's grammar
// does.
func TestPGSDLMigrationEngineVersion(t *testing.T) {
	const source = "CREATE TABLE public.t (a integer);"
	for _, form := range pg18Forms {
		for _, version := range []string{pg18Version, ""} {
			request := analysis.SDLMigrationRequest{Source: source, Target: form.sdl, EngineVersion: version}
			migration, err := Engine.SDLMigration(context.Background(), request)
			if err != nil || !strings.Contains(migration, form.want) {
				t.Errorf("%s at %q: %q, %v; want %q", form.name, version, migration, err, form.want)
			}
			if _, err := Engine.SDLChanges(context.Background(), request); err != nil {
				t.Errorf("%s at %q: SDLChanges: %v", form.name, version, err)
			}
		}
		request := analysis.SDLMigrationRequest{Source: source, Target: form.sdl, EngineVersion: pg17Version}
		migration, err := Engine.SDLMigration(context.Background(), request)
		if err == nil || !strings.Contains(err.Error(), "failed to load target schema") || !strings.Contains(err.Error(), "42601") {
			t.Errorf("%s at %s: %q, %v; want the target refused with 42601", form.name, pg17Version, migration, err)
		}
		if _, err := Engine.SDLChanges(context.Background(), request); err == nil {
			t.Errorf("%s at %s: SDLChanges takes the target", form.name, pg17Version)
		}
	}
}

// TestPGSDLMigrationNamesNotNullAtPG18 holds that the version decides the
// catalogs' semantics, not only their grammar: PostgreSQL 18, which an unknown
// version stands for, keeps a NOT NULL constraint's name, which 17 discards.
func TestPGSDLMigrationNamesNotNullAtPG18(t *testing.T) {
	request := analysis.SDLMigrationRequest{
		Source: "CREATE TABLE public.t (a integer);",
		Target: "CREATE TABLE public.t (a integer CONSTRAINT a_nn NOT NULL);",
	}
	for version, want := range map[string]string{
		pg18Version: "ALTER TABLE public.t ALTER COLUMN a SET NOT NULL;\nALTER TABLE public.t RENAME CONSTRAINT t_a_not_null TO a_nn",
		pg17Version: "ALTER TABLE public.t ALTER COLUMN a SET NOT NULL",
		"":          "ALTER TABLE public.t ALTER COLUMN a SET NOT NULL;\nALTER TABLE public.t RENAME CONSTRAINT t_a_not_null TO a_nn",
	} {
		request.EngineVersion = version
		if got, err := Engine.SDLMigration(context.Background(), request); err != nil || got != want {
			t.Errorf("at %q: %q, %v; want %q", version, got, err, want)
		}
	}
}

// TestPGMetadataMigrationEngineVersion migrates synced metadata to each
// PostgreSQL 18 form. An 18 server takes the migration, and a 17 server
// refuses it, as the 17 server would refuse the statement it writes. An
// unknown version writes it, as before the version reached the migration.
// Either snapshot loads at either release, since its server took it: a form
// on both sides is no change.
func TestPGMetadataMigrationEngineVersion(t *testing.T) {
	from := pg18FormSchema(nil, nil, nil)
	for _, form := range pg18Forms {
		to := pg18FormSchema(form.columns, form.checks, form.function)
		to.Metadata.Schemas[0].Tables[0].Indexes = form.indexes
		to.Metadata.Schemas[0].Tables[0].ForeignKeys = form.foreignKeys
		for _, version := range []string{pg18Version, ""} {
			migration, err := Engine.MetadataMigration(context.Background(), analysis.MetadataMigrationRequest{From: from, To: to, EngineVersion: version})
			if err != nil || !strings.Contains(migration, form.want) {
				t.Errorf("%s at %q: %q, %v; want %q", form.name, version, migration, err, form.want)
			}
		}
		migration, err := Engine.MetadataMigration(context.Background(), analysis.MetadataMigrationRequest{From: from, To: to, EngineVersion: pg17Version})
		if err == nil || !strings.HasPrefix(err.Error(), "PostgreSQL 17 cannot run the migration's statement") || !strings.Contains(err.Error(), "42601") {
			t.Errorf("%s at %s: %q, %v; want the migration refused with 42601", form.name, pg17Version, migration, err)
		}
		for _, version := range []string{pg18Version, pg17Version} {
			migration, err := Engine.MetadataMigration(context.Background(), analysis.MetadataMigrationRequest{From: to, To: to, EngineVersion: version})
			if err != nil || migration != "" {
				t.Errorf("%s at %s, unchanged: %q, %v; want no migration", form.name, version, migration, err)
			}
		}
	}
}

// TestPGWalkThroughEngineVersion runs a change written in PostgreSQL 18's
// syntax on the database's schema: an 18 server's catalog, or an unknown
// one's, takes it and adds the column to the metadata, and a 17 server's
// refuses it as a syntax error.
func TestPGWalkThroughEngineVersion(t *testing.T) {
	const script = "ALTER TABLE t1 ADD COLUMN b integer GENERATED ALWAYS AS (a + 1) VIRTUAL;"
	for _, version := range []string{pg18Version, ""} {
		result := walkThroughPG(t, analysis.WalkThroughRequest{Script: script, EngineVersion: version})
		if result.Finding != nil || result.Database == nil {
			t.Fatalf("at %q: %+v", version, result)
		}
		var generation *metadata.GenerationMetadata
		for _, column := range result.Database.Metadata.GetSchemas()[0].GetTables()[0].GetColumns() {
			if column.GetName() == "b" {
				generation = column.GetGeneration()
			}
		}
		if generation.GetType() != metadata.GenerationMetadata_TYPE_VIRTUAL {
			t.Errorf("at %q: b's generation is %v, want virtual", version, generation)
		}
	}
	result := walkThroughPG(t, analysis.WalkThroughRequest{Script: script, EngineVersion: pg17Version})
	if result.Finding == nil || result.Finding.Code != code.StatementSyntaxError {
		t.Errorf("at %s: %+v, want a syntax error", pg17Version, result.Finding)
	}
}

// TestPGMetadataMigrationCheckNamedLikeNotNull migrates, at PostgreSQL 18, to
// a CHECK that takes the name 18 gives a NOT NULL constraint by default. The
// sync records no NOT NULL constraint's name, and a server whose NOT NULL
// constraint has another name (CONSTRAINT a_nn NOT NULL) takes the CHECK, so
// the name the catalog gives the NOT NULL constraint must not refuse it.
func TestPGMetadataMigrationCheckNamedLikeNotNull(t *testing.T) {
	notNull := []*metadata.ColumnMetadata{{Name: "a", Type: "integer", Position: 1}}
	from := pg18FormSchema(nil, nil, nil)
	from.Metadata.Schemas[0].Tables[0].Columns = notNull
	to := pg18FormSchema(nil, []*metadata.CheckConstraintMetadata{{Name: "t_a_not_null", Expression: "(a > 0)"}}, nil)
	to.Metadata.Schemas[0].Tables[0].Columns = notNull
	for _, version := range []string{pg18Version, pg17Version, ""} {
		migration, err := Engine.MetadataMigration(context.Background(), analysis.MetadataMigrationRequest{From: from, To: to, EngineVersion: version})
		if want := "ALTER TABLE public.t ADD CONSTRAINT t_a_not_null CHECK ((a > 0))"; err != nil || migration != want {
			t.Errorf("at %q: %q, %v; want %q", version, migration, err, want)
		}
	}
}

// TestPGWalkThroughGuessedNotNullName walks, at PostgreSQL 18, a CHECK that
// takes the name 18 gives a NOT NULL constraint by default, on a synced NOT
// NULL column. The sync records no NOT NULL constraint's name, and a server
// whose constraint has another name (CONSTRAINT a_nn NOT NULL) takes the
// CHECK, so the walk-through does not refuse it.
func TestPGWalkThroughGuessedNotNullName(t *testing.T) {
	database := pg18FormSchema(nil, nil, nil)
	database.Metadata.Schemas[0].Tables[0].Columns = []*metadata.ColumnMetadata{{Name: "a", Type: "integer", Position: 1}}
	for _, version := range []string{pg18Version, pg17Version} {
		result := walkThroughPG(t, analysis.WalkThroughRequest{Database: database, Script: "ALTER TABLE public.t ADD CONSTRAINT t_a_not_null CHECK (a > 0);", EngineVersion: version})
		if result.Finding != nil || result.Database == nil || len(result.Database.Metadata.GetSchemas()[0].GetTables()[0].GetCheckConstraints()) != 1 {
			t.Errorf("at %s: %+v", version, result)
		}
	}
}

// TestPGMigrationsNameNotNullConstraints migrates, at PostgreSQL 18, to a NOT
// NULL column b whose default constraint name, t_b_not_null, a CHECK holds,
// through the metadata and the SDL migration. The sync records no NOT NULL
// constraint's name, so the server may hold names the catalog does not know
// (a CONSTRAINT t_b_not_null1 NOT NULL on a). Where the table already holds
// the CHECK, ADD COLUMN writes no name and the server passes over both. Where
// the migration adds the CHECK after the column, the default is free when
// the column is added, so the migration reserves it for the CHECK: ADD COLUMN
// and CREATE TABLE write the catalog's name, and SET NOT NULL renames the
// server's choice. So does a plan that drops the constraint holding the
// default before adding the column, to change it or its ancestor's. Each plan here ran on PostgreSQL 18.7, on a server holding
// the source schema (the first, with a's NOT NULL named t_b_not_null1). A name
// the SDL gives is written.
func TestPGMigrationsNameNotNullConstraints(t *testing.T) {
	column := func(name string, nullable bool, position int32) *metadata.ColumnMetadata {
		return &metadata.ColumnMetadata{Name: name, Type: "integer", Nullable: nullable, Position: position}
	}
	database := func(columns []*metadata.ColumnMetadata, check string) *analysis.Database {
		var checks []*metadata.CheckConstraintMetadata
		if check != "" {
			checks = []*metadata.CheckConstraintMetadata{{Name: "t_b_not_null", Expression: check}}
		}
		d := pg18FormSchema(nil, checks, nil)
		d.Metadata.Schemas[0].Tables[0].Columns = columns
		return d
	}
	a, aNotNull, b, bNotNull := column("a", true, 1), column("a", false, 1), column("b", true, 2), column("b", false, 2)
	const (
		bare   = "ALTER TABLE public.t ADD COLUMN b integer NOT NULL"
		named  = "ALTER TABLE public.t ADD COLUMN b integer CONSTRAINT t_b_not_null1 NOT NULL;\nALTER TABLE public.t ADD CONSTRAINT t_b_not_null CHECK ((b > 0))"
		rename = "ALTER TABLE public.t ALTER COLUMN b SET NOT NULL;\nALTER TABLE public.t RENAME CONSTRAINT t_b_not_null TO t_b_not_null1;\nALTER TABLE public.t ADD CONSTRAINT t_b_not_null CHECK ((b > 0))"
		create = "CREATE TABLE \"public\".\"t\" (\n    \"a\" integer,\n    \"b\" integer CONSTRAINT t_b_not_null1 NOT NULL,\n    CONSTRAINT \"t_b_not_null\" CHECK ((b > 0))\n)"
	)
	for _, tc := range []struct {
		name     string
		from, to *analysis.Database
		want     string
	}{
		{"check held", database([]*metadata.ColumnMetadata{aNotNull}, "(a > 0)"), database([]*metadata.ColumnMetadata{aNotNull, bNotNull}, "(a > 0)"), bare},
		{"check added", database([]*metadata.ColumnMetadata{a}, ""), database([]*metadata.ColumnMetadata{a, bNotNull}, "(b > 0)"), named},
		{"set not null", database([]*metadata.ColumnMetadata{a, b}, ""), database([]*metadata.ColumnMetadata{a, bNotNull}, "(b > 0)"), rename},
		{"create table", nil, database([]*metadata.ColumnMetadata{a, bNotNull}, "(b > 0)"), create},
	} {
		migration, err := Engine.MetadataMigration(context.Background(), analysis.MetadataMigrationRequest{From: tc.from, To: tc.to, EngineVersion: pg18Version})
		if err != nil || migration != tc.want {
			t.Errorf("metadata, %s: %q, %v; want %q", tc.name, migration, err, tc.want)
		}
	}
	for _, tc := range []struct{ name, source, target, want string }{
		{"check held", "CREATE TABLE public.t (a integer NOT NULL, CONSTRAINT t_b_not_null CHECK (a > 0));", "CREATE TABLE public.t (a integer NOT NULL, b integer NOT NULL, CONSTRAINT t_b_not_null CHECK (a > 0));", bare},
		{"check added", "CREATE TABLE public.t (a integer);", "CREATE TABLE public.t (a integer, b integer NOT NULL, CONSTRAINT t_b_not_null CHECK (b > 0));", named},
		{"set not null", "CREATE TABLE public.t (a integer, b integer);", "CREATE TABLE public.t (a integer, b integer NOT NULL, CONSTRAINT t_b_not_null CHECK (b > 0));", rename},
		{"name given", "CREATE TABLE public.t (a integer NOT NULL, CONSTRAINT t_b_not_null CHECK (a > 0));", "CREATE TABLE public.t (a integer NOT NULL, b integer CONSTRAINT b_nn NOT NULL, CONSTRAINT t_b_not_null CHECK (a > 0));", "ALTER TABLE public.t ADD COLUMN b integer CONSTRAINT b_nn NOT NULL"},
		// The CHECK changes, so the plan drops it before adding the column
		// and adds it back after: the default is free when the column is
		// added.
		{"check changed", "CREATE TABLE public.t (a integer, CONSTRAINT t_b_not_null CHECK (a > 0));", "CREATE TABLE public.t (a integer, b integer NOT NULL, CONSTRAINT t_b_not_null CHECK (b > 0));",
			"ALTER TABLE public.t DROP CONSTRAINT t_b_not_null;\nALTER TABLE public.t ADD COLUMN b integer CONSTRAINT t_b_not_null1 NOT NULL;\nALTER TABLE public.t ADD CONSTRAINT t_b_not_null CHECK ((b > 0))"},
		// The target names b's not-null constraint: unnamed, it would take
		// t_b_not_null before the key is built, which PostgreSQL 18 then
		// refuses (42710).
		{"unique changed", "CREATE TABLE public.t (a integer, CONSTRAINT t_b_not_null UNIQUE (a));", "CREATE TABLE public.t (a integer, b integer CONSTRAINT t_b_not_null1 NOT NULL, CONSTRAINT t_b_not_null UNIQUE (b));",
			"ALTER TABLE public.t DROP CONSTRAINT t_b_not_null;\nALTER TABLE public.t ADD COLUMN b integer CONSTRAINT t_b_not_null1 NOT NULL;\nALTER TABLE public.t ADD CONSTRAINT t_b_not_null UNIQUE (b)"},
		// The plan drops the CHECK around a's type change and restores it
		// before adding the column, which then finds the default held.
		{"check restored", "CREATE TABLE public.t (a integer, CONSTRAINT t_b_not_null CHECK (a > 0));", "CREATE TABLE public.t (a bigint, b integer NOT NULL, CONSTRAINT t_b_not_null CHECK (a > 0));",
			"ALTER TABLE public.t DROP CONSTRAINT t_b_not_null;\nALTER TABLE public.t ALTER COLUMN a TYPE bigint;\nALTER TABLE public.t ADD CONSTRAINT t_b_not_null CHECK ((a > 0));\nALTER TABLE public.t ADD COLUMN b integer NOT NULL"},
		// Dropping the parent's CHECK to change it drops the one t inherits.
		{"inherited check changed", "CREATE TABLE public.p (a integer, CONSTRAINT t_b_not_null CHECK (a > 0));\nCREATE TABLE public.t () INHERITS (public.p);", "CREATE TABLE public.p (a integer, CONSTRAINT t_b_not_null CHECK (a > 1));\nCREATE TABLE public.t (b integer NOT NULL) INHERITS (public.p);",
			"ALTER TABLE public.p DROP CONSTRAINT t_b_not_null;\nALTER TABLE public.t ADD COLUMN b integer CONSTRAINT t_b_not_null1 NOT NULL;\nALTER TABLE public.p ADD CONSTRAINT t_b_not_null CHECK ((a > 1))"},
		{"inherited check held", "CREATE TABLE public.p (a integer, CONSTRAINT t_b_not_null CHECK (a > 0));\nCREATE TABLE public.t () INHERITS (public.p);", "CREATE TABLE public.p (a integer, CONSTRAINT t_b_not_null CHECK (a > 0));\nCREATE TABLE public.t (b integer NOT NULL) INHERITS (public.p);",
			"ALTER TABLE public.t ADD COLUMN b integer NOT NULL"},
	} {
		migration, err := Engine.SDLMigration(context.Background(), analysis.SDLMigrationRequest{Source: tc.source, Target: tc.target, EngineVersion: pg18Version})
		if err != nil || migration != tc.want {
			t.Errorf("SDL, %s: %q, %v; want %q", tc.name, migration, err, tc.want)
		}
	}
}

// TestPGWalkThroughWritesNotNullConstraints replays, at PostgreSQL 18,
// statements on a NOT NULL constraint whose name the sync recorded, and reads
// the constraint back from the schema the replay returns: its name, NO
// INHERIT, validity and comment, as PostgreSQL holds them after the script,
// and a partition's NOT NULL constraints, which its entry lists.
func TestPGWalkThroughWritesNotNullConstraints(t *testing.T) {
	database := pg18FormSchema(nil, nil, nil)
	database.Metadata.Schemas[0].Tables[0].Columns = []*metadata.ColumnMetadata{
		{Name: "a", Type: "integer", Position: 1, NotNullConstraintName: "nn", NotNullConstraintComment: "synced"},
		{Name: "b", Type: "integer", Nullable: true, Position: 2},
	}
	for _, tc := range []struct {
		script string
		want   []string
	}{
		{"ALTER TABLE public.t RENAME CONSTRAINT nn TO x; ALTER TABLE public.t ALTER CONSTRAINT x NO INHERIT;", []string{
			`a: nullable=false name="x" no_inherit=true not_valid=false comment="synced"`,
			`b: nullable=true name="" no_inherit=false not_valid=false comment=""`,
		}},
		{"ALTER TABLE public.t ADD CONSTRAINT bn NOT NULL b NOT VALID; COMMENT ON CONSTRAINT bn ON public.t IS 'added';", []string{
			`a: nullable=false name="nn" no_inherit=false not_valid=false comment="synced"`,
			`b: nullable=false name="bn" no_inherit=false not_valid=true comment="added"`,
		}},
		{"ALTER TABLE public.t ALTER COLUMN b SET NOT NULL; ALTER TABLE public.t DROP CONSTRAINT nn;", []string{
			`a: nullable=true name="" no_inherit=false not_valid=false comment=""`,
			`b: nullable=false name="t_b_not_null" no_inherit=false not_valid=false comment=""`,
		}},
		{"COMMENT ON CONSTRAINT nn ON public.t IS NULL;", []string{
			`a: nullable=false name="nn" no_inherit=false not_valid=false comment=""`,
			`b: nullable=true name="" no_inherit=false not_valid=false comment=""`,
		}},
	} {
		result := walkThroughPG(t, analysis.WalkThroughRequest{Database: database, Script: tc.script, EngineVersion: pg18Version})
		if result.Finding != nil || result.Database == nil {
			t.Fatalf("%s: %+v", tc.script, result)
		}
		var got []string
		for _, c := range result.Database.Metadata.GetSchemas()[0].GetTables()[0].GetColumns() {
			got = append(got, fmt.Sprintf("%s: nullable=%t name=%q no_inherit=%t not_valid=%t comment=%q", c.GetName(), c.GetNullable(), c.GetNotNullConstraintName(), c.GetNotNullNoInherit(), c.GetNotNullNotValidated(), c.GetNotNullConstraintComment()))
		}
		if !slices.Equal(got, tc.want) {
			t.Errorf("%s:\ngot  %q\nwant %q", tc.script, got, tc.want)
		}
	}

	// A partition holds its parent's constraint under the parent's name, and
	// constraints of its own.
	parted := pg18FormSchema(nil, nil, nil)
	parted.Metadata.Schemas[0].Tables[0] = &metadata.TableMetadata{
		Name: "pt",
		Columns: []*metadata.ColumnMetadata{
			{Name: "a", Type: "integer", Position: 1, NotNullConstraintName: "pt_a_not_null"},
			{Name: "b", Type: "integer", Nullable: true, Position: 2},
		},
		Partitions: []*metadata.TablePartitionMetadata{{
			Name: "p1", Type: metadata.TablePartitionMetadata_LIST, Expression: "LIST (a)", Value: "FOR VALUES IN (1)",
			NotNullConstraints: []*metadata.NotNullConstraintMetadata{{Column: "a", Name: "pt_a_not_null"}},
		}},
	}
	for _, tc := range []struct {
		script    string
		partition int
		want      []string
	}{
		{"ALTER TABLE public.p1 ADD CONSTRAINT p1_b_own NOT NULL b NO INHERIT; COMMENT ON CONSTRAINT pt_a_not_null ON public.p1 IS 'copy';", 0, []string{
			`a: name="pt_a_not_null" no_inherit=false not_valid=false comment="copy"`,
			`b: name="p1_b_own" no_inherit=true not_valid=false comment=""`,
		}},
		{"ALTER TABLE public.p1 ADD CONSTRAINT p1_b_nv NOT NULL b NOT VALID;", 0, []string{
			`a: name="pt_a_not_null" no_inherit=false not_valid=false comment=""`,
			`b: name="p1_b_nv" no_inherit=false not_valid=true comment=""`,
		}},
		{"CREATE TABLE public.p2 PARTITION OF public.pt (b CONSTRAINT p2_b_own NOT NULL) FOR VALUES IN (2);", 1, []string{
			`a: name="pt_a_not_null" no_inherit=false not_valid=false comment=""`,
			`b: name="p2_b_own" no_inherit=false not_valid=false comment=""`,
		}},
		// A rename of the parent's column renames the partition's, and the
		// list names the constraint by its column.
		{"ALTER TABLE public.pt RENAME COLUMN a TO z;", 0, []string{
			`z: name="pt_a_not_null" no_inherit=false not_valid=false comment=""`,
		}},
		{"ALTER TABLE public.p1 ADD CONSTRAINT p1_b_own NOT NULL b; ALTER TABLE public.pt RENAME COLUMN b TO y;", 0, []string{
			`a: name="pt_a_not_null" no_inherit=false not_valid=false comment=""`,
			`y: name="p1_b_own" no_inherit=false not_valid=false comment=""`,
		}},
	} {
		result := walkThroughPG(t, analysis.WalkThroughRequest{Database: parted, Script: tc.script, EngineVersion: pg18Version})
		checkPartitionNotNulls(t, result, tc.script, tc.partition, tc.want)
	}

	// A dropped column leaves the list of a partition that held a constraint
	// of its own on it, though no constraint left changes.
	held := &analysis.Database{Metadata: proto.CloneOf(parted.Metadata)}
	p1 := held.Metadata.Schemas[0].Tables[0].Partitions[0]
	p1.NotNullConstraints = append(p1.NotNullConstraints, &metadata.NotNullConstraintMetadata{Column: "b", Name: "p1_b_own"})
	script := "ALTER TABLE public.pt DROP COLUMN b;"
	checkPartitionNotNulls(t, walkThroughPG(t, analysis.WalkThroughRequest{Database: held, Script: script, EngineVersion: pg18Version}), script, 0, []string{
		`a: name="pt_a_not_null" no_inherit=false not_valid=false comment=""`,
	})
}

// checkPartitionNotNulls checks the NOT NULL constraints a WALK_THROUGH
// result records for the first table's partition'th partition.
func checkPartitionNotNulls(t *testing.T, result analysis.WalkThroughResult, script string, partition int, want []string) {
	t.Helper()
	if result.Finding != nil || result.Database == nil {
		t.Fatalf("%s: %+v", script, result)
	}
	var got []string
	for _, nn := range result.Database.Metadata.GetSchemas()[0].GetTables()[0].GetPartitions()[partition].GetNotNullConstraints() {
		got = append(got, fmt.Sprintf("%s: name=%q no_inherit=%t not_valid=%t comment=%q", nn.GetColumn(), nn.GetName(), nn.GetNoInherit(), nn.GetNotValidated(), nn.GetComment()))
	}
	if !slices.Equal(got, want) {
		t.Errorf("%s:\ngot  %q\nwant %q", script, got, want)
	}
}
