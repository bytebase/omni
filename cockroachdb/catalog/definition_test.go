package catalog_test

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	"github.com/bytebase/omni/cockroachdb/catalog"
	"github.com/bytebase/omni/metadata"
)

// snapshotOf is a synced snapshot of database name, as CockroachDB states it:
// every relation a view, index or routine body names carries the database.
func snapshotOf(name string) *metadata.DatabaseSchemaMetadata {
	return &metadata.DatabaseSchemaMetadata{
		Name: name,
		Schemas: []*metadata.SchemaMetadata{{
			Name: "app",
			Tables: []*metadata.TableMetadata{
				{
					Name: "items",
					Columns: []*metadata.ColumnMetadata{
						{Name: "id", Type: "bigint"},
						{Name: "qty", Type: "integer", Nullable: true},
					},
					Indexes: []*metadata.IndexMetadata{
						{Name: "items_pkey", Primary: true, Unique: true, Expressions: []string{"id"}, Definition: "CREATE UNIQUE INDEX items_pkey ON " + name + ".app.items USING btree (id ASC)"},
						{Name: "items_qty_idx", Expressions: []string{"qty"}, Definition: "CREATE INDEX items_qty_idx ON " + name + ".app.items USING btree (qty ASC) WHERE (qty > 0)"},
					},
				},
				{
					Name: "events",
					Columns: []*metadata.ColumnMetadata{
						{Name: "note", Type: "text", Nullable: true},
						{Name: "rowid", Type: "bigint", Default: "unique_rowid()", IsInvisible: true},
					},
					Indexes: []*metadata.IndexMetadata{
						{Name: "events_pkey", Primary: true, Unique: true, Expressions: []string{"rowid"}, Definition: "CREATE UNIQUE INDEX events_pkey ON " + name + ".app.events USING btree (rowid ASC)"},
					},
				},
			},
			Views: []*metadata.ViewMetadata{{
				Name:              "stocked",
				Definition:        "SELECT id FROM " + name + ".app.items WHERE qty > 0",
				DependencyColumns: []*metadata.DependencyColumn{{Schema: "app", Table: "items", Column: "id"}},
			}},
			Functions: []*metadata.FunctionMetadata{{
				Name:       "total",
				Signature:  "total()",
				Definition: "CREATE FUNCTION app.total()\n\tRETURNS INT8\n\tLANGUAGE SQL\n\tAS $$\n\tSELECT sum(qty) FROM " + name + ".app.items;\n$$",
			}},
		}},
	}
}

func TestDefinitionDropsDatabaseName(t *testing.T) {
	def, err := catalog.DatabaseDefinition(snapshotOf("db_one"), catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.NotContains(t, def, "db_one")
	require.Contains(t, def, "CREATE INDEX items_qty_idx ON app.items (qty ASC) WHERE (qty > 0);")
	require.Contains(t, def, "SELECT id FROM app.items WHERE qty > 0;")
	require.Contains(t, def, "SELECT sum(qty) FROM app.items;")
	// INT4 is stated as "integer", which CockroachDB reads as INT8.
	require.Contains(t, def, `"qty" INT4`)
	// The hidden rowid key is CockroachDB's own.
	require.Contains(t, def, "CREATE TABLE \"app\".\"events\" (\n    \"note\" text\n);")

	sdl, err := catalog.DatabaseDefinition(snapshotOf("db_one"), catalog.DefinitionOptions{SDLFormat: true})
	require.NoError(t, err)
	require.NotContains(t, sdl, "db_one")

	// One object rendered alone has no database to drop.
	view, err := catalog.ViewDefinition("app", snapshotOf("db_one").Schemas[0].Views[0])
	require.NoError(t, err)
	require.Equal(t, "CREATE VIEW \"app\".\"stocked\" AS \nSELECT id FROM db_one.app.items WHERE qty > 0;\n\n", view)
}

func TestMetadataMigrationAcrossDatabases(t *testing.T) {
	migration, err := catalog.MetadataMigration(snapshotOf("db_one"), snapshotOf("db_two"), catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Empty(t, migration)
}

func TestMetadataMigrationSkipsSchemas(t *testing.T) {
	target := snapshotOf("db")
	target.Schemas = append(target.Schemas, &metadata.SchemaMetadata{Name: "bbdataarchive", Tables: []*metadata.TableMetadata{{Name: "t"}}})
	migration, err := catalog.MetadataMigration(snapshotOf("db"), target, catalog.MetadataMigrationOptions{SkipSchemas: []string{"bbdataarchive"}})
	require.NoError(t, err)
	require.Empty(t, migration)

	migration, err = catalog.MetadataMigration(snapshotOf("db"), target, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Equal(t, "CREATE SCHEMA \"bbdataarchive\";\nCREATE TABLE \"bbdataarchive\".\"t\" (\n)", migration)
}

func TestMetadataMigrationRefuses(t *testing.T) {
	for name, mutate := range map[string]func(*metadata.SchemaMetadata){
		"enum-reorder": func(s *metadata.SchemaMetadata) { s.EnumTypes[0].Values = []string{"b", "a"} },
		"drop-primary-key": func(s *metadata.SchemaMetadata) {
			s.Tables[0].Indexes = s.Tables[0].Indexes[1:]
		},
		"move-to-another-family": func(s *metadata.SchemaMetadata) {
			s.Tables[0].ColumnFamilies = []*metadata.ColumnFamilyMetadata{{Name: "primary", Columns: []string{"id"}}, {Name: "f", Columns: []string{"qty"}}}
		},
		"reorder-families": func(s *metadata.SchemaMetadata) {
			s.Tables[0].ColumnFamilies = []*metadata.ColumnFamilyMetadata{{Name: "g", Columns: []string{"qty"}}, {Name: "f", Columns: []string{"id"}}}
		},
		"rename-family": func(s *metadata.SchemaMetadata) {
			s.Tables[0].ColumnFamilies = []*metadata.ColumnFamilyMetadata{{Name: "f", Columns: []string{"id", "qty"}}}
		},
		// v25.2.3 answers 0A000 on a table holding rows.
		"add-identity": func(s *metadata.SchemaMetadata) {
			s.Tables[0].Columns = append(s.Tables[0].Columns, &metadata.ColumnMetadata{Name: "n", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT})
		},
	} {
		t.Run(name, func(t *testing.T) {
			source := snapshotOf("db")
			source.Schemas[0].EnumTypes = []*metadata.EnumTypeMetadata{{Name: "e", Values: []string{"a", "b"}}}
			target := snapshotOf("db")
			target.Schemas[0].EnumTypes = []*metadata.EnumTypeMetadata{{Name: "e", Values: []string{"a", "b"}}}
			mutate(target.Schemas[0])
			_, err := catalog.MetadataMigration(source, target, catalog.MetadataMigrationOptions{})
			require.Error(t, err)
		})
	}
}

func TestMultiFileDefinition(t *testing.T) {
	files, err := catalog.MultiFileDefinition(snapshotOf("db"))
	require.NoError(t, err)
	var names []string
	for _, file := range files {
		names = append(names, file.Name)
		require.NotContains(t, file.Content, "db.app")
	}
	require.Equal(t, []string{
		"schemas/app/schema.sql",
		"schemas/app/tables/items.sql",
		"schemas/app/tables/events.sql",
		"schemas/app/views/stocked.sql",
		"schemas/app/functions/total.sql",
	}, names)
	require.True(t, strings.HasPrefix(files[1].Content, "CREATE TABLE \"app\".\"items\" (\n    \"id\" bigint NOT NULL,\n    \"qty\" INT4,\n    CONSTRAINT \"items_pkey\" PRIMARY KEY (id ASC)\n);"))

	overloaded := snapshotOf("db")
	overloaded.Schemas[0].Functions = append(overloaded.Schemas[0].Functions, &metadata.FunctionMetadata{
		Name: "total", Signature: "total(int8)", Definition: "CREATE FUNCTION app.total(n INT8) RETURNS INT8 LANGUAGE SQL AS $$ SELECT n $$",
	})
	files, err = catalog.MultiFileDefinition(overloaded)
	require.NoError(t, err)
	last := files[len(files)-1]
	require.Equal(t, "schemas/app/functions/total.sql", last.Name)
	require.Contains(t, last.Content, "app.total()")
	require.Contains(t, last.Content, "app.total(n INT8)")

	files, err = catalog.MultiFileDefinition(&metadata.DatabaseSchemaMetadata{})
	require.NoError(t, err)
	require.NotNil(t, files)
	require.Empty(t, files)
}

// TestMetadataMigrationDropsTypesDependentsFirst drops a composite type before
// the enum its attribute uses. CockroachDB refuses such a composite today, so
// no recording holds this order.
func TestMetadataMigrationDropsTypesDependentsFirst(t *testing.T) {
	source := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:           "app",
		EnumTypes:      []*metadata.EnumTypeMetadata{{Name: "e", Values: []string{"x"}}},
		CompositeTypes: []*metadata.CompositeTypeMetadata{{Name: "c", Attributes: []*metadata.CompositeTypeAttribute{{Name: "v", Type: "app.e"}}}},
	}}}
	target := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "app"}}}
	migration, err := catalog.MetadataMigration(source, target, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Equal(t, "DROP TYPE \"app\".\"c\";\nDROP TYPE \"app\".\"e\"", migration)
}

// TestMetadataMigrationSequenceCycle writes a change of CYCLE, which
// CockroachDB v25.2 refuses, so no recording holds it.
func TestMetadataMigrationSequenceCycle(t *testing.T) {
	sequence := func(cycle bool) *metadata.DatabaseSchemaMetadata {
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name:      "app",
			Sequences: []*metadata.SequenceMetadata{{Name: "s", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9", Cycle: cycle}},
		}}}
	}
	migration, err := catalog.MetadataMigration(sequence(false), sequence(true), catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Equal(t, `ALTER SEQUENCE "app"."s" CYCLE`, migration)
	migration, err = catalog.MetadataMigration(sequence(true), sequence(false), catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Equal(t, `ALTER SEQUENCE "app"."s" NO CYCLE`, migration)
}

func TestSchemaDefinitionOwnedSequence(t *testing.T) {
	schema := &metadata.SchemaMetadata{
		Name:      "app",
		Tables:    []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "n", Type: "bigint", Nullable: true}}}},
		Sequences: []*metadata.SequenceMetadata{{Name: "s", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9", OwnerTable: "t", OwnerColumn: "n"}},
	}
	def, err := catalog.SchemaDefinition(schema)
	require.NoError(t, err)
	require.Contains(t, def, `ALTER SEQUENCE "app"."s" OWNED BY "app"."t"."n";`)
	require.Less(t, strings.Index(def, `CREATE TABLE "app"."t"`), strings.Index(def, "OWNED BY"))
}

// TestMetadataMigrationRefusesCompositeInUse refuses to change a composite
// type a kept column uses: CockroachDB alters no composite type in place,
// and dropping it would take the column with it.
func TestMetadataMigrationRefusesCompositeInUse(t *testing.T) {
	snapshot := func(attributes ...string) *metadata.DatabaseSchemaMetadata {
		composite := &metadata.CompositeTypeMetadata{Name: "c"}
		for _, name := range attributes {
			composite.Attributes = append(composite.Attributes, &metadata.CompositeTypeAttribute{Name: name, Type: "bigint"})
		}
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name:           "app",
			CompositeTypes: []*metadata.CompositeTypeMetadata{composite},
			Tables:         []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "payload", Type: "app.c", Nullable: true}}}},
		}}}
	}
	_, err := catalog.MetadataMigration(snapshot("v"), snapshot("v", "w"), catalog.MetadataMigrationOptions{})
	require.ErrorContains(t, err, "app.t.payload")
}

func TestTableDefinitionQuotesUserTypes(t *testing.T) {
	def, err := catalog.TableDefinition("Fid Mixed", &metadata.TableMetadata{
		Name:    "Children",
		Columns: []*metadata.ColumnMetadata{{Name: "kind", Type: "Fid Mixed.Kind", Nullable: true}, {Name: "mood", Type: "app.mood", Nullable: true}, {Name: "sel", Type: "select.kind", Nullable: true}},
	}, nil)
	require.NoError(t, err)
	require.Contains(t, def, `"kind" "Fid Mixed"."Kind"`)
	require.Contains(t, def, `"mood" app.mood`)
	require.Contains(t, def, `"sel" "select".kind`)
}

func TestMetadataMigrationRefusesCompositeUnderComposite(t *testing.T) {
	snapshot := func(attributes ...string) *metadata.DatabaseSchemaMetadata {
		inner := &metadata.CompositeTypeMetadata{Name: "inner_t"}
		for _, name := range attributes {
			inner.Attributes = append(inner.Attributes, &metadata.CompositeTypeAttribute{Name: name, Type: "bigint"})
		}
		outer := &metadata.CompositeTypeMetadata{Name: "outer_t", Attributes: []*metadata.CompositeTypeAttribute{{Name: "payload", Type: "app.inner_t"}}}
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "app", CompositeTypes: []*metadata.CompositeTypeMetadata{inner, outer}}}}
	}
	_, err := catalog.MetadataMigration(snapshot("v"), snapshot("v", "label"), catalog.MetadataMigrationOptions{})
	require.ErrorContains(t, err, "app.outer_t.payload")
}

// TestRoutineAndRelationIDsStayApart renders a function f() and a table
// quoted "f()" in one schema; both must appear.
func TestRoutineAndRelationIDsStayApart(t *testing.T) {
	def, err := catalog.DatabaseDefinition(&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:      "app",
		Tables:    []*metadata.TableMetadata{{Name: "f()", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}}}},
		Functions: []*metadata.FunctionMetadata{{Name: "f", Signature: "f()", Definition: "CREATE FUNCTION app.f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$"}},
	}}}, catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, `CREATE TABLE "app"."f()"`)
	require.Contains(t, def, "CREATE FUNCTION app.f()")

	source := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:      "app",
		Tables:    []*metadata.TableMetadata{{Name: "f()", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}}}},
		Functions: []*metadata.FunctionMetadata{{Name: "f", Signature: "f()", Definition: "CREATE FUNCTION app.f() RETURNS INT8 LANGUAGE SQL AS $$ SELECT 1 $$"}},
	}}}
	migration, err := catalog.MetadataMigration(source, &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "app"}}}, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `DROP TABLE "app"."f()"`)
	require.Contains(t, migration, `DROP FUNCTION "app"."f"()`)
}

// TestDefinitionOrdersIdentityOwners creates an identity column's table before
// a default that calls its sequence, in a definition and in a migration, since
// the table creates the sequence, and renames a sequence renamed since.
func TestDefinitionOrdersIdentityOwners(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "public",
		Tables: []*metadata.TableMetadata{
			{Name: "a", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", Default: "nextval((('public.z_id_seq'::STRING)::REGCLASS))"}, {Name: "n", Type: "bigint", Default: "nextval('public.numbers'::REGCLASS)"}}},
			{Name: "z", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}, {Name: "n", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_ALWAYS}}},
		},
		Sequences: []*metadata.SequenceMetadata{
			{Name: "numbers", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "z", OwnerColumn: "n"},
			{Name: "z_id_seq", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "z", OwnerColumn: "id"},
		},
	}}}
	def, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.NotContains(t, def, "CREATE SEQUENCE")
	require.Less(t, strings.Index(def, `CREATE TABLE "public"."z"`), strings.Index(def, `CREATE TABLE "public"."a"`), def)
	require.Contains(t, def, `ALTER SEQUENCE "public"."z_n_seq" RENAME TO "public"."numbers";`)
	require.NotContains(t, def, `"z_id_seq" RENAME`)

	migration, err := catalog.MetadataMigration(&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public"}}}, meta, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(migration, `CREATE TABLE "public"."z"`), strings.Index(migration, `CREATE TABLE "public"."a"`), migration)

	// A kept table's default waits for the new table that creates its sequence.
	kept := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public", Tables: []*metadata.TableMetadata{
		{Name: "a", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}}},
	}}}}
	meta.Schemas[0].Tables[0].Columns = meta.Schemas[0].Tables[0].Columns[:1]
	migration, err = catalog.MetadataMigration(kept, meta, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(migration, `CREATE TABLE "public"."z"`), strings.Index(migration, `SET DEFAULT nextval`), migration)
}

// TestDefinitionRenamesIdentitySequencesInOrder names each identity's
// sequence from the sequences that exist when its table is created: a's
// identity takes a_id_seq although z's sequence holds that name in the end.
func TestDefinitionRenamesIdentitySequencesInOrder(t *testing.T) {
	sequence := func(name, table string) *metadata.SequenceMetadata {
		return &metadata.SequenceMetadata{Name: name, DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: table, OwnerColumn: "id"}
	}
	identity := []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:      "public",
		Tables:    []*metadata.TableMetadata{{Name: "a", Columns: identity}, {Name: "z", Columns: identity}},
		Sequences: []*metadata.SequenceMetadata{sequence("custom", "a"), sequence("a_id_seq", "z")},
	}}}
	def, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, `ALTER SEQUENCE "public"."a_id_seq" RENAME TO "public"."custom";`)
	require.Contains(t, def, `ALTER SEQUENCE "public"."z_id_seq" RENAME TO "public"."a_id_seq";`)
}

// TestDefinitionDefersCyclicIdentityDefaults sets, once every table exists, a
// default calling an identity sequence not created yet: one side of two tables
// that each call the other's, and one calling its own table's.
func TestDefinitionDefersCyclicIdentityDefaults(t *testing.T) {
	table := func(name, other string) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: name, Columns: []*metadata.ColumnMetadata{
			{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT},
			{Name: "v", Type: "bigint", Nullable: true, Default: "nextval('public." + other + "_id_seq'::REGCLASS)"},
		}}
	}
	sequence := func(table string) *metadata.SequenceMetadata {
		return &metadata.SequenceMetadata{Name: table + "_id_seq", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: table, OwnerColumn: "id"}
	}
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:      "public",
		Tables:    []*metadata.TableMetadata{table("a", "b"), table("b", "a"), table("c", "c")},
		Sequences: []*metadata.SequenceMetadata{sequence("a"), sequence("b"), sequence("c")},
	}}}
	def, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{})
	require.NoError(t, err)
	// b follows a, whose sequence its default calls.
	require.Contains(t, def, `"v" bigint DEFAULT nextval('public.a_id_seq'::REGCLASS)`)
	for _, name := range []string{"a", "c"} {
		require.Contains(t, def, `ALTER TABLE "public"."`+name+`" ALTER COLUMN "v" SET DEFAULT nextval(`)
		require.Less(t, strings.Index(def, `CREATE TABLE "public"."`+name+`"`), strings.Index(def, `ALTER TABLE "public"."`+name+`" ALTER COLUMN "v" SET DEFAULT`))
	}
	migration, err := catalog.MetadataMigration(&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public"}}}, meta, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ALTER TABLE "public"."a" ALTER COLUMN "v" SET DEFAULT`)
}

// TestMetadataMigrationKeepsFirstFamily refills the first family, which
// outlives its last column, where a later family would go with it.
func TestMetadataMigrationKeepsFirstFamily(t *testing.T) {
	families := func(first string) []*metadata.ColumnFamilyMetadata {
		return []*metadata.ColumnFamilyMetadata{{Name: "f1", Columns: []string{first}}, {Name: "f2", Columns: []string{"id"}}}
	}
	source, target := snapshotOf("db"), snapshotOf("db")
	source.Schemas[0].Tables[0].ColumnFamilies = families("qty")
	target.Schemas[0].Tables[0].Columns[1].Name = "amount"
	target.Schemas[0].Tables[0].Indexes = target.Schemas[0].Tables[0].Indexes[:1]
	target.Schemas[0].Tables[0].ColumnFamilies = families("amount")
	source.Schemas[0].Tables[0].Indexes = source.Schemas[0].Tables[0].Indexes[:1]
	migration, err := catalog.MetadataMigration(source, target, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ADD COLUMN "amount" INT4`)
	require.NotContains(t, migration, "FAMILY")
}

// TestMetadataMigrationFreesDroppedIdentityNames names a new table's identity
// sequence past only the sequences that outlive the drops: z's sequence,
// renamed t_id_seq, goes with z before t is created.
func TestMetadataMigrationFreesDroppedIdentityNames(t *testing.T) {
	identityTable := func(name, sequence string) *metadata.SchemaMetadata {
		return &metadata.SchemaMetadata{Name: "public",
			Tables:    []*metadata.TableMetadata{{Name: name, Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}}},
			Sequences: []*metadata.SequenceMetadata{{Name: sequence, DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: name, OwnerColumn: "id"}},
		}
	}
	migration, err := catalog.MetadataMigration(
		&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{identityTable("z", "t_id_seq")}},
		&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{identityTable("t", "numbers")}},
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ALTER SEQUENCE "public"."t_id_seq" RENAME TO "public"."numbers"`)
}

// TestMetadataMigrationKeepsHiddenKey compares a keyless table on the same
// terms on both sides when its hidden key comes to hold the first family
// alone: only the dropped column changes.
func TestMetadataMigrationKeepsHiddenKey(t *testing.T) {
	keyless := func(columns ...string) *metadata.DatabaseSchemaMetadata {
		table := &metadata.TableMetadata{Name: "t", Indexes: []*metadata.IndexMetadata{{Name: "t_pkey", Primary: true, Unique: true, Expressions: []string{"rowid"}, Definition: "CREATE UNIQUE INDEX t_pkey ON db.public.t USING btree (rowid ASC)"}}}
		for _, column := range columns {
			table.Columns = append(table.Columns, &metadata.ColumnMetadata{Name: column, Type: "bigint", Nullable: true})
		}
		table.Columns = append(table.Columns, &metadata.ColumnMetadata{Name: "rowid", Type: "bigint", Default: "unique_rowid()", IsInvisible: true})
		table.ColumnFamilies = []*metadata.ColumnFamilyMetadata{{Name: "f0", Columns: append(columns[:len(columns)-1:len(columns)-1], "rowid")}, {Name: "f1", Columns: []string{"b"}}}
		return &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Name: "public", Tables: []*metadata.TableMetadata{table}}}}
	}
	migration, err := catalog.MetadataMigration(keyless("a", "b"), keyless("b"), catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Equal(t, `ALTER TABLE "public"."t" DROP COLUMN "a"`, migration)
}

// TestMetadataMigrationFreesDroppedSequenceNames names a new table's identity
// sequence past the sequences that outlive the drops: the standalone
// t_id_seq the target removes is gone before t is created.
func TestMetadataMigrationFreesDroppedSequenceNames(t *testing.T) {
	sequence := func(name, owner string) *metadata.SequenceMetadata {
		s := &metadata.SequenceMetadata{Name: name, DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807"}
		if owner != "" {
			s.OwnerTable, s.OwnerColumn = owner, "id"
		}
		return s
	}
	migration, err := catalog.MetadataMigration(
		&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public", Sequences: []*metadata.SequenceMetadata{sequence("t_id_seq", "")}}}},
		&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
			Tables:    []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}}},
			Sequences: []*metadata.SequenceMetadata{sequence("numbers", "t")},
		}}},
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ALTER SEQUENCE "public"."t_id_seq" RENAME TO "public"."numbers"`)
}

// TestDefinitionOrdersIdentityRenames frees a name before renaming to it, and
// moves one of a swap aside, since CREATE TABLE creates all of a table's
// identity sequences at once.
func TestDefinitionOrdersIdentityRenames(t *testing.T) {
	sequence := func(name, column string) *metadata.SequenceMetadata {
		return &metadata.SequenceMetadata{Name: name, DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "t", OwnerColumn: column}
	}
	columns := []*metadata.ColumnMetadata{
		{Name: "a", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT},
		{Name: "b", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT},
		{Name: "c", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT},
	}
	for _, tc := range []struct {
		a, b, c string
		want    []string
	}{
		{"t_b_seq", "custom", "t_c_seq", []string{`"t_b_seq" RENAME TO "public"."custom"`, `"t_a_seq" RENAME TO "public"."t_b_seq"`}},
		{"t_b_seq", "t_a_seq", "t_c_seq", []string{`"t_a_seq" RENAME TO "public"."t_a_seq_renaming"`, `"t_b_seq" RENAME TO "public"."t_a_seq"`, `"t_a_seq_renaming" RENAME TO "public"."t_b_seq"`}},
		// The aside name passes over a name the batch renames to.
		{"t_b_seq", "t_a_seq", "t_a_seq_renaming", []string{`"t_a_seq" RENAME TO "public"."t_a_seq_renaming1"`, `"t_a_seq_renaming1" RENAME TO "public"."t_b_seq"`}},
	} {
		meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
			Name: "public", Tables: []*metadata.TableMetadata{{Name: "t", Columns: columns}},
			Sequences: []*metadata.SequenceMetadata{sequence(tc.a, "a"), sequence(tc.b, "b"), sequence(tc.c, "c")},
		}}}
		def, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{})
		require.NoError(t, err)
		at := -1
		for _, rename := range tc.want {
			i := strings.Index(def, rename)
			require.Greater(t, i, at, def)
			at = i
		}
	}
}

// TestMetadataMigrationDropsIdentityAfterConsumers drops an identity once the
// table whose default calls its sequence is gone.
func TestMetadataMigrationDropsIdentityAfterConsumers(t *testing.T) {
	source := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables: []*metadata.TableMetadata{
			{Name: "a", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}},
			{Name: "z", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", Nullable: true, Default: "nextval('public.a_id_seq'::REGCLASS)"}}},
		},
		Sequences: []*metadata.SequenceMetadata{{Name: "a_id_seq", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "a", OwnerColumn: "id"}},
	}}}
	target := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables: []*metadata.TableMetadata{{Name: "a", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}}}},
	}}}
	migration, err := catalog.MetadataMigration(source, target, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(migration, `DROP TABLE "public"."z"`), strings.Index(migration, "DROP IDENTITY"), migration)
}

// TestMetadataMigrationOrdersKeptIdentityRenames frees a name before a kept
// identity's sequence takes it.
func TestMetadataMigrationOrdersKeptIdentityRenames(t *testing.T) {
	snapshot := func(a, b string) *metadata.DatabaseSchemaMetadata {
		sequence := func(name, column string) *metadata.SequenceMetadata {
			return &metadata.SequenceMetadata{Name: name, DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "t", OwnerColumn: column}
		}
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
			Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{
				{Name: "a", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT},
				{Name: "b", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT},
			}}},
			Sequences: []*metadata.SequenceMetadata{sequence(a, "a"), sequence(b, "b")},
		}}}
	}
	migration, err := catalog.MetadataMigration(snapshot("t_a_seq", "t_b_seq"), snapshot("t_b_seq", "custom"), catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Equal(t, `ALTER SEQUENCE "public"."t_b_seq" RENAME TO "public"."custom";
ALTER SEQUENCE "public"."t_a_seq" RENAME TO "public"."t_b_seq"`, migration)

	// A swap moves one aside to a name no relation holds.
	from, to := snapshot("t_a_seq", "t_b_seq"), snapshot("t_b_seq", "t_a_seq")
	for _, meta := range []*metadata.DatabaseSchemaMetadata{from, to} {
		meta.Schemas[0].Views = []*metadata.ViewMetadata{{Name: "t_a_seq_renaming", Definition: "SELECT 1 AS n"}}
	}
	migration, err = catalog.MetadataMigration(from, to, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `"t_a_seq" RENAME TO "public"."t_a_seq_renaming1"`)

	// The first family outlives its last column.
	source, target := snapshotOf("db"), snapshotOf("db")
	source.Schemas[0].Tables[0].ColumnFamilies = []*metadata.ColumnFamilyMetadata{{Name: "f0", Columns: []string{"qty"}}, {Name: "f1", Columns: []string{"id"}}}
	source.Schemas[0].Tables[0].Indexes = source.Schemas[0].Tables[0].Indexes[:1]
	target.Schemas[0].Tables[0].Columns = target.Schemas[0].Tables[0].Columns[:1]
	target.Schemas[0].Tables[0].Indexes = target.Schemas[0].Tables[0].Indexes[:1]
	target.Schemas[0].Tables[0].ColumnFamilies = []*metadata.ColumnFamilyMetadata{{Name: "f0"}, {Name: "f1", Columns: []string{"id"}}}
	migration, err = catalog.MetadataMigration(source, target, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ALTER TABLE "app"."items" DROP COLUMN "qty"`)
	same, err := catalog.MetadataMigration(target, target, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Empty(t, same)
}

// TestMetadataMigrationIdentitySequenceNames covers what shares a name with
// an identity's sequence across a migration: a kept view the new sequence
// numbers past, a standalone sequence that replaces a dropped identity's under
// its name, and one that takes the name a kept identity's sequence frees.
func TestMetadataMigrationIdentitySequenceNames(t *testing.T) {
	sequence := func(name, owner string) *metadata.SequenceMetadata {
		s := &metadata.SequenceMetadata{Name: name, DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807"}
		if owner != "" {
			s.OwnerTable, s.OwnerColumn = owner, "id"
		}
		return s
	}
	identity := func(name string, columns ...*metadata.ColumnMetadata) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: name, Columns: append([]*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}, columns...)}
	}
	plain := func(name, def string) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: name, Columns: []*metadata.ColumnMetadata{{Name: "v", Type: "bigint", Nullable: true, Default: def}}}
	}
	db := func(schema *metadata.SchemaMetadata) *metadata.DatabaseSchemaMetadata {
		schema.Name = "public"
		return &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{schema}}
	}
	view := []*metadata.ViewMetadata{{Name: "t_id_seq", Definition: "SELECT 1 AS n"}}
	migration, err := catalog.MetadataMigration(
		db(&metadata.SchemaMetadata{Views: view}),
		db(&metadata.SchemaMetadata{Views: view, Tables: []*metadata.TableMetadata{identity("t")}, Sequences: []*metadata.SequenceMetadata{sequence("numbers", "t")}}),
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ALTER SEQUENCE "public"."t_id_seq1" RENAME TO "public"."numbers"`)

	const calls = "nextval('public.a_id_seq'::REGCLASS)"
	migration, err = catalog.MetadataMigration(
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{identity("a"), plain("b", calls)}, Sequences: []*metadata.SequenceMetadata{sequence("a_id_seq", "a")}}),
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{plain("b", calls)}, Sequences: []*metadata.SequenceMetadata{sequence("a_id_seq", "")}}),
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	order := []string{`"b" DROP DEFAULT`, `DROP TABLE "public"."a"`, `CREATE SEQUENCE "public"."a_id_seq"`, `"b" ALTER COLUMN "v" SET DEFAULT`}
	for i := 1; i < len(order); i++ {
		require.Less(t, strings.Index(migration, order[i-1]), strings.Index(migration, order[i]), migration)
	}

	migration, err = catalog.MetadataMigration(
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{identity("t")}, Sequences: []*metadata.SequenceMetadata{sequence("t_id_seq", "t")}}),
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{identity("t")}, Sequences: []*metadata.SequenceMetadata{sequence("numbers", "t"), sequence("t_id_seq", "")}}),
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(migration, `RENAME TO "public"."numbers"`), strings.Index(migration, `CREATE SEQUENCE "public"."t_id_seq"`), migration)

	// A kept identity's sequence takes t_id_seq before t's new identity is
	// added, which then makes t_id_seq1.
	migration, err = catalog.MetadataMigration(
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{identity("a"), {Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}}}}, Sequences: []*metadata.SequenceMetadata{sequence("a_id_seq", "a")}}),
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{identity("a"), identity("t")}, Sequences: []*metadata.SequenceMetadata{sequence("t_id_seq", "a"), sequence("numbers", "t")}}),
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ALTER SEQUENCE "public"."t_id_seq1" RENAME TO "public"."numbers"`)

	// Each identity added to a kept table takes its name before the next one
	// is added.
	notNull := func(name string) *metadata.ColumnMetadata {
		return &metadata.ColumnMetadata{Name: name, Type: "bigint"}
	}
	identityOn := func(name string) *metadata.ColumnMetadata {
		return &metadata.ColumnMetadata{Name: name, Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}
	}
	owned := func(name, column string) *metadata.SequenceMetadata {
		s := sequence(name, "t")
		s.OwnerColumn = column
		return s
	}
	migration, err = catalog.MetadataMigration(
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{notNull("a"), notNull("b")}}}}),
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{identityOn("a"), identityOn("b")}}}, Sequences: []*metadata.SequenceMetadata{owned("t_b_seq", "a"), owned("custom", "b")}}),
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ALTER SEQUENCE "public"."t_a_seq" RENAME TO "public"."t_b_seq"`)
	require.Contains(t, migration, `ALTER SEQUENCE "public"."t_b_seq1" RENAME TO "public"."custom"`)

	// A view the migration drops and creates again, calling an identity's
	// sequence a standalone one replaces, goes before the identity's table.
	viewOn := []*metadata.ViewMetadata{{Name: "v", Definition: "SELECT nextval('public.a_id_seq'::REGCLASS) AS n"}}
	migration, err = catalog.MetadataMigration(
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{identity("a")}, Views: viewOn, Sequences: []*metadata.SequenceMetadata{sequence("a_id_seq", "a")}}),
		db(&metadata.SchemaMetadata{Views: viewOn, Sequences: []*metadata.SequenceMetadata{sequence("a_id_seq", "")}}),
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	order = []string{`DROP VIEW "public"."v"`, `DROP TABLE "public"."a"`, `CREATE SEQUENCE "public"."a_id_seq"`, `CREATE VIEW "public"."v"`}
	for i := 1; i < len(order); i++ {
		require.Less(t, strings.Index(migration, order[i-1]), strings.Index(migration, order[i]), migration)
	}

	// So does a routine calling it, recreated around the replacement.
	routine := []*metadata.FunctionMetadata{{Name: "f", Signature: "f()", Definition: "CREATE FUNCTION public.f()\n\tRETURNS INT8\n\tLANGUAGE SQL\n\tAS $$\n\tSELECT nextval('public.a_id_seq'::REGCLASS);\n$$"}}
	migration, err = catalog.MetadataMigration(
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{identity("a")}, Functions: routine, Sequences: []*metadata.SequenceMetadata{sequence("a_id_seq", "a")}}),
		db(&metadata.SchemaMetadata{Functions: routine, Sequences: []*metadata.SequenceMetadata{sequence("a_id_seq", "")}}),
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(migration, `DROP FUNCTION "public".`), strings.Index(migration, `DROP TABLE "public"."a"`), migration)

	// A table the migration drops frees its name first.
	migration, err = catalog.MetadataMigration(
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{notNull("id")}}, {Name: "t_id_seq", Columns: []*metadata.ColumnMetadata{notNull("x")}}}}),
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{identity("t")}, Sequences: []*metadata.SequenceMetadata{sequence("numbers", "t")}}),
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ALTER SEQUENCE "public"."t_id_seq" RENAME TO "public"."numbers"`)

	// Another identity's sequence taking the name does not keep a's alive.
	migration, err = catalog.MetadataMigration(
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{identity("a"), plain("b", calls)}, Sequences: []*metadata.SequenceMetadata{sequence("a_id_seq", "a")}}),
		db(&metadata.SchemaMetadata{Tables: []*metadata.TableMetadata{plain("b", calls), identity("z")}, Sequences: []*metadata.SequenceMetadata{sequence("a_id_seq", "z")}}),
		catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(migration, `"b" DROP DEFAULT`), strings.Index(migration, `DROP TABLE "public"."a"`), migration)
}

// TestDefinitionOrdersSequenceViews creates a view calling an identity's
// sequence after the table that creates the sequence.
func TestDefinitionOrdersSequenceViews(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables:            []*metadata.TableMetadata{{Name: "z", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}}},
		Views:             []*metadata.ViewMetadata{{Name: "a", Definition: "SELECT setval((('public.z_id_seq'::STRING)::REGCLASS), 1) AS n"}},
		MaterializedViews: []*metadata.MaterializedViewMetadata{{Name: "b", Definition: "SELECT nextval('public.z_id_seq'::REGCLASS) AS n"}},
		Sequences:         []*metadata.SequenceMetadata{{Name: "z_id_seq", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "z", OwnerColumn: "id"}},
	}}}
	def, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(def, `CREATE TABLE "public"."z"`), strings.Index(def, `CREATE VIEW "public"."a"`), def)
	require.Less(t, strings.Index(def, `CREATE TABLE "public"."z"`), strings.Index(def, `CREATE MATERIALIZED VIEW "public"."b"`), def)
}

// TestSDLRenamesIdentitySequencesPastTables names an identity's sequence in
// SDL past a table written before it, and the SDL loads back.
func TestSDLRenamesIdentitySequencesPastTables(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables: []*metadata.TableMetadata{
			{Name: "t_id_seq", Columns: []*metadata.ColumnMetadata{{Name: "x", Type: "bigint", Nullable: true}}},
			{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}},
		},
		Sequences: []*metadata.SequenceMetadata{{Name: "numbers", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "t", OwnerColumn: "id"}},
	}}}
	sdl, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{SDLFormat: true})
	require.NoError(t, err)
	require.Contains(t, sdl, `ALTER SEQUENCE "public"."t_id_seq1" RENAME TO "public"."numbers";`)
	_, err = catalog.LoadSDL(sdl)
	require.NoError(t, err)
}

// TestMetadataMigrationFamilyOfLateKeyColumn adds a column to the family a
// replaced key's column still holds, since that column goes after the new key.
func TestMetadataMigrationFamilyOfLateKeyColumn(t *testing.T) {
	table := func(other string, key string) *metadata.DatabaseSchemaMetadata {
		return &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Name: "public", Tables: []*metadata.TableMetadata{{
			Name:           "t",
			Columns:        []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}, {Name: other, Type: "bigint"}},
			Indexes:        []*metadata.IndexMetadata{{Name: "t_pkey", Primary: true, Unique: true, Expressions: []string{key}, Definition: "CREATE UNIQUE INDEX t_pkey ON db.public.t USING btree (" + key + " ASC)"}},
			ColumnFamilies: []*metadata.ColumnFamilyMetadata{{Name: "f1", Columns: []string{"id"}}, {Name: "f2", Columns: []string{other}}},
		}}}}}
	}
	migration, err := catalog.MetadataMigration(table("a", "a"), table("b", "id"), catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ADD COLUMN "b" bigint NOT NULL FAMILY "f2"`)
}

// TestDefinitionRenamesIdentitySequencesPastViews names an identity's sequence
// past a view written before its table.
func TestDefinitionRenamesIdentitySequencesPastViews(t *testing.T) {
	sequence := func(name, table string) *metadata.SequenceMetadata {
		return &metadata.SequenceMetadata{Name: name, DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: table, OwnerColumn: "id"}
	}
	identity := func(name string, columns ...*metadata.ColumnMetadata) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: name, Columns: append([]*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}, columns...)}
	}
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables:    []*metadata.TableMetadata{identity("z"), identity("t", &metadata.ColumnMetadata{Name: "v", Type: "bigint", Nullable: true, Default: "nextval('public.z_id_seq'::REGCLASS)"})},
		Views:     []*metadata.ViewMetadata{{Name: "t_id_seq", Definition: "SELECT 1 AS n"}},
		Sequences: []*metadata.SequenceMetadata{sequence("z_id_seq", "z"), sequence("numbers", "t")},
	}}}
	def, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(def, `CREATE VIEW "public"."t_id_seq"`), strings.Index(def, `CREATE TABLE "public"."t"`), def)
	require.Contains(t, def, `ALTER SEQUENCE "public"."t_id_seq1" RENAME TO "public"."numbers";`)
}

// TestFamiliesLeaveOutVirtualColumns writes a virtual computed column in no
// family, which CockroachDB refuses, and migrates it without a FAMILY clause.
func TestFamiliesLeaveOutVirtualColumns(t *testing.T) {
	table := func(columns ...*metadata.ColumnMetadata) *metadata.DatabaseSchemaMetadata {
		return &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Name: "public", Tables: []*metadata.TableMetadata{{
			Name:           "t",
			Columns:        append([]*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}, {Name: "a", Type: "bigint", Nullable: true}}, columns...),
			Indexes:        []*metadata.IndexMetadata{{Name: "t_pkey", Primary: true, Unique: true, Expressions: []string{"id"}, Definition: "CREATE UNIQUE INDEX t_pkey ON db.public.t USING btree (id ASC)"}},
			ColumnFamilies: []*metadata.ColumnFamilyMetadata{{Name: "f0", Columns: []string{"id"}}, {Name: "f1", Columns: []string{"a"}}},
		}}}}}
	}
	virtual := &metadata.ColumnMetadata{Name: "v", Type: "bigint", Nullable: true, Generation: &metadata.GenerationMetadata{Type: metadata.GenerationMetadata_TYPE_VIRTUAL, Expression: "a + 1"}}
	def, err := catalog.DatabaseDefinition(table(virtual), catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, `FAMILY "f0" ("id"),`)
	migration, err := catalog.MetadataMigration(table(), table(virtual), catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Contains(t, migration, `ADD COLUMN "v" bigint AS (a + 1) VIRTUAL`)
	require.NotContains(t, migration, "FAMILY")
	loaded, err := catalog.LoadSDL("CREATE TABLE t (id INT8 PRIMARY KEY, a INT8, v INT8 AS (a + 1) VIRTUAL, FAMILY f0 (id), FAMILY f1 (a))")
	require.NoError(t, err)
	require.Equal(t, []string{"id"}, loaded.Schemas[0].Tables[0].ColumnFamilies[0].Columns)
}

// TestMetadataMigrationDropsLateKeyIdentityFirst drops the identity of a key
// column dropped after the key replacement before a kept identity's sequence
// takes its name.
func TestMetadataMigrationDropsLateKeyIdentityFirst(t *testing.T) {
	sequence := func(name, column string) *metadata.SequenceMetadata {
		return &metadata.SequenceMetadata{Name: name, DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "t", OwnerColumn: column}
	}
	identity := func(name string) *metadata.ColumnMetadata {
		return &metadata.ColumnMetadata{Name: name, Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}
	}
	key := func(column string) []*metadata.IndexMetadata {
		return []*metadata.IndexMetadata{{Name: "t_pkey", Primary: true, Unique: true, Expressions: []string{column}, Definition: "CREATE UNIQUE INDEX t_pkey ON db.public.t USING btree (" + column + " ASC)"}}
	}
	source := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables:    []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{identity("a"), identity("b")}, Indexes: key("a")}},
		Sequences: []*metadata.SequenceMetadata{sequence("t_a_seq", "a"), sequence("t_b_seq", "b")},
	}}}
	target := &metadata.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables:    []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{identity("b")}, Indexes: key("b")}},
		Sequences: []*metadata.SequenceMetadata{sequence("t_a_seq", "b")},
	}}}
	migration, err := catalog.MetadataMigration(source, target, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(migration, `"a" DROP IDENTITY`), strings.Index(migration, `"t_b_seq" RENAME TO "public"."t_a_seq"`), migration)
}

// TestDefinitionBreaksRoutineIdentityCycles creates a table whose default
// calls a routine that calls the table's identity sequence, then the routine,
// then sets the default; and orders an ON UPDATE calling another table's
// identity sequence after that table.
func TestDefinitionBreaksRoutineIdentityCycles(t *testing.T) {
	sequence := func(table string) *metadata.SequenceMetadata {
		return &metadata.SequenceMetadata{Name: table + "_id_seq", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: table, OwnerColumn: "id"}
	}
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "x.y",
		Tables: []*metadata.TableMetadata{
			{Name: "a", Columns: []*metadata.ColumnMetadata{{Name: "n", Type: "bigint", Nullable: true, OnUpdate: "nextval('\"x.y\".z_id_seq'::REGCLASS)"}}},
			{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}, {Name: "v", Type: "bigint", Nullable: true, Default: "\"x.y\".f()"}}},
			{Name: "z", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}},
		},
		Functions: []*metadata.FunctionMetadata{{Name: "f", Signature: "f()", Definition: "CREATE FUNCTION \"x.y\".f()\n\tRETURNS INT8\n\tLANGUAGE SQL\n\tAS $$\n\tSELECT nextval('\"x.y\".t_id_seq'::REGCLASS);\n$$"}},
		Sequences: []*metadata.SequenceMetadata{sequence("t"), sequence("z")},
	}}}
	def, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{})
	require.NoError(t, err)
	order := []string{`CREATE TABLE "x.y"."t"`, `CREATE FUNCTION "x.y".f()`, `ALTER TABLE "x.y"."t" ALTER COLUMN "v" SET DEFAULT "x.y".f()`}
	for i := 1; i < len(order); i++ {
		require.Less(t, strings.Index(def, order[i-1]), strings.Index(def, order[i]), def)
	}
	require.Less(t, strings.Index(def, `CREATE TABLE "x.y"."z"`), strings.Index(def, `CREATE TABLE "x.y"."a"`), def)
}

// TestMetadataMigrationDefersOnUpdateOnNewIdentity sets a kept or added
// column's ON UPDATE calling a new table's identity sequence once the table
// exists.
func TestMetadataMigrationDefersOnUpdateOnNewIdentity(t *testing.T) {
	const calls = "nextval('public.z_id_seq'::REGCLASS)"
	a := func(columns ...*metadata.ColumnMetadata) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: "a", Columns: append([]*metadata.ColumnMetadata{{Name: "n", Type: "bigint", Nullable: true}}, columns...)}
	}
	source := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public", Tables: []*metadata.TableMetadata{a()}}}}
	target := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables: []*metadata.TableMetadata{
			a(&metadata.ColumnMetadata{Name: "m", Type: "bigint", Nullable: true, OnUpdate: calls}),
			{Name: "z", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}},
		},
		Sequences: []*metadata.SequenceMetadata{{Name: "z_id_seq", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "z", OwnerColumn: "id"}},
	}}}
	target.Schemas[0].Tables[0].Columns[0].OnUpdate = calls
	migration, err := catalog.MetadataMigration(source, target, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	create := strings.Index(migration, `CREATE TABLE "public"."z"`)
	require.Less(t, create, strings.Index(migration, `ALTER COLUMN "n" SET ON UPDATE`), migration)
	require.Less(t, create, strings.Index(migration, `ALTER COLUMN "m" SET ON UPDATE`), migration)
	require.Contains(t, migration, `ADD COLUMN "m" bigint;`)
}

// TestMetadataMigrationDetachesOnUpdateOfDroppedIdentity drops a kept
// column's ON UPDATE calling a sequence whose identity table goes, before the
// table.
func TestMetadataMigrationDetachesOnUpdateOfDroppedIdentity(t *testing.T) {
	a := &metadata.TableMetadata{Name: "a", Columns: []*metadata.ColumnMetadata{{Name: "n", Type: "bigint", Nullable: true, OnUpdate: "nextval('public.z_id_seq'::REGCLASS)"}}}
	source := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables:    []*metadata.TableMetadata{a, {Name: "z", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}}},
		Sequences: []*metadata.SequenceMetadata{{Name: "z_id_seq", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "z", OwnerColumn: "id"}},
	}}}
	target := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables: []*metadata.TableMetadata{{Name: "a", Columns: []*metadata.ColumnMetadata{{Name: "n", Type: "bigint", Nullable: true}}}},
	}}}
	migration, err := catalog.MetadataMigration(source, target, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(migration, `"n" DROP ON UPDATE`), strings.Index(migration, `DROP TABLE "public"."z"`), migration)
	require.Equal(t, 1, strings.Count(migration, "DROP ON UPDATE"), migration)
}

// TestDefinitionClampsWidenedIdentityBounds writes an INT4 identity that ALTER
// TABLE gave an INT8 sequence with a bound past INT4's at INT4's limit, which
// CREATE TABLE takes.
func TestDefinitionClampsWidenedIdentityBounds(t *testing.T) {
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables:    []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "n", Type: "integer", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}}},
		Sequences: []*metadata.SequenceMetadata{{Name: "t_n_seq", DataType: "INT8", Start: "3000000000", Increment: "1", MinValue: "1", MaxValue: "5000000000", OwnerTable: "t", OwnerColumn: "n"}},
	}}}
	def, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, `"n" INT4 GENERATED BY DEFAULT AS IDENTITY (START WITH 2147483647) NOT NULL`)
	sdl, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{SDLFormat: true})
	require.NoError(t, err)
	_, err = catalog.LoadSDL(sdl)
	require.NoError(t, err)
}

// TestMultiFileDefinitionNamesIdentityPastOwnedSequences writes a table's
// owned sequences before the table, so its identity's sequence is named past
// them, and the file loads.
func TestMultiFileDefinitionNamesIdentityPastOwnedSequences(t *testing.T) {
	sequence := func(name, column string) *metadata.SequenceMetadata {
		return &metadata.SequenceMetadata{Name: name, DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: "t", OwnerColumn: column}
	}
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables:    []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}, {Name: "n", Type: "bigint", Nullable: true}}}},
		Sequences: []*metadata.SequenceMetadata{sequence("numbers", "id"), sequence("t_id_seq", "n")},
	}}}
	files, err := catalog.MultiFileDefinition(meta)
	require.NoError(t, err)
	for _, file := range files {
		if file.Name != "schemas/public/tables/t.sql" {
			continue
		}
		require.Contains(t, file.Content, `ALTER SEQUENCE "public"."t_id_seq1" RENAME TO "public"."numbers";`)
		_, err := catalog.LoadSDL(file.Content)
		require.NoError(t, err)
		return
	}
	t.Fatal("no file for table t")
}

// TestCreatedIdentityRangesStayConsistent clamps a widened identity's range
// wholly past INT4's into it, and names an identity's sequence past an
// unowned sequence the multi-file SDL writes before the table.
func TestCreatedIdentityRangesStayConsistent(t *testing.T) {
	sequence := func(name, owner, minimum, maximum, start string) *metadata.SequenceMetadata {
		s := &metadata.SequenceMetadata{Name: name, DataType: "INT8", Start: start, Increment: "1", MinValue: minimum, MaxValue: maximum}
		if owner != "" {
			s.OwnerTable, s.OwnerColumn = owner, "n"
		}
		return s
	}
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables:    []*metadata.TableMetadata{{Name: "t", Columns: []*metadata.ColumnMetadata{{Name: "n", Type: "integer", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}}},
		Sequences: []*metadata.SequenceMetadata{sequence("numbers", "t", "3000000000", "5000000000", "3000000000"), sequence("t_n_seq", "", "1", "9223372036854775807", "1")},
	}}}
	sdl, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{SDLFormat: true})
	require.NoError(t, err)
	_, err = catalog.LoadSDL(sdl)
	require.NoError(t, err)
	files, err := catalog.MultiFileDefinition(meta)
	require.NoError(t, err)
	var all strings.Builder
	for _, file := range files {
		all.WriteString(file.Content)
	}
	require.Contains(t, all.String(), `ALTER SEQUENCE "public"."t_n_seq1" RENAME TO "public"."numbers";`)
	_, err = catalog.LoadSDL(all.String())
	require.NoError(t, err)
}

// TestMultiFileDefinitionNamesIdentityBeforeLaterOwnedSequences names a
// table's identity sequence from the sequences written before its file, not
// a sequence a later table's file creates.
func TestMultiFileDefinitionNamesIdentityBeforeLaterOwnedSequences(t *testing.T) {
	sequence := func(name, table, column string) *metadata.SequenceMetadata {
		return &metadata.SequenceMetadata{Name: name, DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: table, OwnerColumn: column}
	}
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{Name: "public",
		Tables: []*metadata.TableMetadata{
			{Name: "a", Columns: []*metadata.ColumnMetadata{{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT}}},
			{Name: "z", Columns: []*metadata.ColumnMetadata{{Name: "n", Type: "bigint", Nullable: true}}},
		},
		Sequences: []*metadata.SequenceMetadata{sequence("numbers", "a", "id"), sequence("a_id_seq", "z", "n")},
	}}}
	files, err := catalog.MultiFileDefinition(meta)
	require.NoError(t, err)
	var all strings.Builder
	for _, file := range files {
		all.WriteString(file.Content)
	}
	require.Contains(t, all.String(), `ALTER SEQUENCE "public"."a_id_seq" RENAME TO "public"."numbers";`)
	_, err = catalog.LoadSDL(all.String())
	require.NoError(t, err)
}

// TestDefinitionLeavesOutEmptyFamily renders the first family a sync keeps
// once it has lost its columns as no clause: v25.2.3 refuses FAMILY f0 ()
// (42601).
func TestDefinitionLeavesOutEmptyFamily(t *testing.T) {
	meta := snapshotOf("db")
	meta.Schemas[0].Tables[0].ColumnFamilies = []*metadata.ColumnFamilyMetadata{{Name: "f0"}, {Name: "f1", Columns: []string{"id", "qty"}}}
	for _, sdl := range []bool{false, true} {
		def, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{SDLFormat: sdl})
		require.NoError(t, err)
		require.NotContains(t, def, `"f0"`)
		require.Contains(t, def, `FAMILY "f1" ("id", "qty")`)
		_, err = catalog.LoadSDL(def)
		require.NoError(t, err)
	}
}

// TestDefinitionOrdersViewsPastDefaultCycles keeps a view after the one it
// reads where two tables' defaults call each other's identity sequence.
func TestDefinitionOrdersViewsPastDefaultCycles(t *testing.T) {
	table := func(name, other string) *metadata.TableMetadata {
		return &metadata.TableMetadata{Name: name, Columns: []*metadata.ColumnMetadata{
			{Name: "id", Type: "bigint", IdentityGeneration: metadata.ColumnMetadata_BY_DEFAULT},
			{Name: "v", Type: "bigint", Nullable: true, Default: "nextval('public." + other + "_id_seq'::REGCLASS)"},
		}}
	}
	sequence := func(table string) *metadata.SequenceMetadata {
		return &metadata.SequenceMetadata{Name: table + "_id_seq", DataType: "INT8", Start: "1", Increment: "1", MinValue: "1", MaxValue: "9223372036854775807", OwnerTable: table, OwnerColumn: "id"}
	}
	def, err := catalog.DatabaseDefinition(&metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name:      "public",
		Tables:    []*metadata.TableMetadata{table("a", "b"), table("b", "a")},
		Sequences: []*metadata.SequenceMetadata{sequence("a"), sequence("b")},
		Views: []*metadata.ViewMetadata{
			{Name: "first", Definition: "SELECT id FROM public.second"},
			{Name: "second", Definition: "SELECT id FROM public.a"},
		},
	}}}, catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.Less(t, strings.Index(def, `CREATE VIEW "public"."second"`), strings.Index(def, `CREATE VIEW "public"."first"`))
}

// TestDefinitionStatesWhatSDLLeavesOut renders a table's partitions, a check
// and a foreign key not validated, and its schema lock, which 24.1 requires
// last. SDL declares neither partitions nor NOT VALID, so a migration changes
// neither.
func TestDefinitionStatesWhatSDLLeavesOut(t *testing.T) {
	const partitions = " PARTITION BY LIST (id) (PARTITION one VALUES IN (1))"
	meta := &metadata.DatabaseSchemaMetadata{Schemas: []*metadata.SchemaMetadata{{
		Name: "public",
		Tables: []*metadata.TableMetadata{{
			Name:              "t",
			StorageParameters: []string{"exclude_data_from_backup=true", "schema_locked=true"},
			Columns:           []*metadata.ColumnMetadata{{Name: "id", Type: "bigint"}, {Name: "p", Type: "bigint", Nullable: true}},
			Indexes: []*metadata.IndexMetadata{
				{Name: "t_pkey", Primary: true, Unique: true, Expressions: []string{"id"}, Definition: "CREATE UNIQUE INDEX t_pkey ON public.t (id ASC)" + partitions},
				{Name: "t_p_idx", Expressions: []string{"p"}, Definition: "CREATE INDEX t_p_idx ON public.t (p ASC) PARTITION BY LIST (p) (PARTITION two VALUES IN (2))"},
			},
			CheckConstraints: []*metadata.CheckConstraintMetadata{{Name: "positive", Expression: "((p > 0))", NotValidated: true}},
			ForeignKeys: []*metadata.ForeignKeyMetadata{{
				Name: "fk", Columns: []string{"p"}, ReferencedSchema: "public", ReferencedTable: "t", ReferencedColumns: []string{"id"}, NotValidated: true,
			}},
		}},
	}}}
	def, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{})
	require.NoError(t, err)
	require.Contains(t, def, "\n)"+partitions+" WITH (exclude_data_from_backup=true);")
	require.Contains(t, def, "(p ASC) PARTITION BY LIST (p)")
	require.Contains(t, def, `ALTER TABLE "public"."t" ADD CONSTRAINT "positive" CHECK ((p > 0)) NOT VALID;`)
	require.Contains(t, def, "REFERENCES \"public\".\"t\" (\"id\")\n    NOT VALID;")
	require.True(t, strings.HasSuffix(strings.TrimSpace(def), `ALTER TABLE "public"."t" SET (schema_locked = true);`), def)

	sdl, err := catalog.DatabaseDefinition(meta, catalog.DefinitionOptions{SDLFormat: true})
	require.NoError(t, err)
	require.NotContains(t, sdl, "PARTITION")
	require.NotContains(t, sdl, "NOT VALID")
	_, err = catalog.LoadSDL(sdl)
	require.NoError(t, err)

	plain := proto.CloneOf(meta)
	table := plain.Schemas[0].Tables[0]
	for _, index := range table.Indexes {
		index.Definition, _, _ = strings.Cut(index.Definition, " PARTITION BY")
	}
	table.CheckConstraints[0].NotValidated = false
	table.ForeignKeys[0].NotValidated = false
	migration, err := catalog.MetadataMigration(meta, plain, catalog.MetadataMigrationOptions{})
	require.NoError(t, err)
	require.Empty(t, migration)
}
