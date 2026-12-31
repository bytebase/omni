package deparse

import (
	"strings"
	"testing"

	metadatapb "github.com/bytebase/omni/metadata"
	"github.com/stretchr/testify/require"
)

func TestDatabaseDefinitionNilAndEmpty(t *testing.T) {
	got, err := DatabaseDefinition(nil)
	require.NoError(t, err)
	require.Equal(t, "", got)

	got, err = DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "analytics"})
	require.NoError(t, err)
	require.Equal(t, "", got)

	got, err = GetTableDefinition("", nil)
	require.NoError(t, err)
	require.Equal(t, "", got)

	got, err = GetViewDefinition("", nil)
	require.NoError(t, err)
	require.Equal(t, "", got)
}

func TestDatabaseDefinitionTablesAndViews(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name: "analytics",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{
				{
					Name:        "events",
					Engine:      "MergeTree",
					Comment:     "raw 'events'\\log",
					SortingKeys: []string{"tenant_id", "created_at"},
					Options:     []string{"index_granularity=8192", "storage_policy='hot'"},
					Clickhouse:  &metadatapb.ClickHouseTableMetadata{},
					Columns: []*metadatapb.ColumnMetadata{
						{Name: "id", Type: "UUID", Default: "generateUUIDv4()", Comment: "event's id"},
						{Name: "tenant_id", Type: "UInt64", Default: "NULL"},
						{Name: "payload", Type: "Nullable(String)", Nullable: true, Default: "NULL"},
						{Name: "status", Type: "String", Default: "'pending'"},
						{Name: "created_at", Type: "DateTime", Default: "now()"},
					},
					Indexes: []*metadatapb.IndexMetadata{
						{Name: "status_bloom", Type: "bloom_filter", Granularity: 4, Expressions: []string{"status"}},
						{Name: "auto_minmax_index_tenant_id", Type: "minmax", Granularity: 1, Expressions: []string{"tenant_id"}},
						{Name: "primary", Primary: true, IsConstraint: true, Expressions: []string{"tenant_id"}},
					},
				},
				{
					Name:       "odd-name `with` space",
					Engine:     "Memory",
					Clickhouse: &metadatapb.ClickHouseTableMetadata{},
					Columns: []*metadatapb.ColumnMetadata{
						{Name: "select", Type: "Int32"},
						{Name: "v", Type: "Nullable(String)", Nullable: true},
					},
				},
			},
			Views: []*metadatapb.ViewMetadata{{
				Name:       "active_events",
				Definition: "  SELECT id, tenant_id FROM events WHERE status = 'active' ; \n",
				Columns:    []*metadatapb.ColumnMetadata{{Name: "id", Type: "UUID"}, {Name: "tenant_id", Type: "UInt64"}},
				Comment:    "only 'active' events",
			}},
		}},
	}

	got, err := DatabaseDefinition(meta)
	require.NoError(t, err)

	want := backquoted(`--
-- Table structure for "events"
--
CREATE TABLE "analytics"."events"
(
    "id" UUID DEFAULT generateUUIDv4() COMMENT 'event\'s id',
    "tenant_id" UInt64,
    "payload" Nullable(String),
    "status" String DEFAULT 'pending',
    "created_at" DateTime DEFAULT now(),
    INDEX "status_bloom" status TYPE bloom_filter GRANULARITY 4
)
ENGINE = MergeTree
PRIMARY KEY tenant_id
ORDER BY (tenant_id, created_at)
SETTINGS index_granularity = 8192, storage_policy = 'hot'
COMMENT 'raw \'events\'\\log';

--
-- Table structure for "odd-name \"with\" space"
--
CREATE TABLE "analytics"."odd-name \"with\" space"
(
    "select" Int32,
    "v" Nullable(String)
)
ENGINE = Memory;

--
-- View structure for "active_events"
--
CREATE VIEW "analytics"."active_events"
(
    "id" UUID,
    "tenant_id" UInt64
)
COMMENT 'only \'active\' events'
AS SELECT id, tenant_id FROM events WHERE status = 'active';
`)
	require.Equal(t, want, got)

	// One object's definition does not know its database.
	table, err := GetTableDefinition("", meta.Schemas[0].Tables[1])
	require.NoError(t, err)
	require.Contains(t, table, backquoted(`CREATE TABLE "odd-name \"with\" space"`))
	view, err := GetViewDefinition("", meta.Schemas[0].Views[0])
	require.NoError(t, err)
	require.Contains(t, view, backquoted(`CREATE VIEW "active_events"`))
}

// backquoted lets a raw string state ClickHouse's quotes.
func backquoted(s string) string { return strings.ReplaceAll(s, `"`, "`") }

func TestDatabaseDefinitionOrdersDependentViews(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name: "analytics",
		Schemas: []*metadatapb.SchemaMetadata{{
			Views: []*metadatapb.ViewMetadata{
				{Name: "a_derived", Definition: "SELECT id FROM analytics.z_base"},
				{Name: "m_independent", Definition: "SELECT 1"},
				{Name: "z_base", Definition: "SELECT id FROM events"},
			},
		}},
	}

	got, err := DatabaseDefinition(meta)
	require.NoError(t, err)

	want := backquoted(`--
-- View structure for "m_independent"
--
CREATE VIEW "analytics"."m_independent"
AS SELECT 1;

--
-- View structure for "z_base"
--
CREATE VIEW "analytics"."z_base"
AS SELECT id FROM events;

--
-- View structure for "a_derived"
--
CREATE VIEW "analytics"."a_derived"
AS SELECT id FROM analytics.z_base;
`)
	require.Equal(t, want, got)
}

func TestDatabaseDefinitionOrdersCommaFromDependentViews(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name: "analytics",
		Schemas: []*metadatapb.SchemaMetadata{{
			Views: []*metadatapb.ViewMetadata{
				{Name: "a_derived", Definition: "SELECT z_base.x FROM t AS t1, z_base"},
				{Name: "z_base", Definition: "SELECT 1 AS x"},
			},
		}},
	}

	got, err := DatabaseDefinition(meta)
	require.NoError(t, err)
	require.Less(t, strings.Index(got, "View structure for `z_base`"), strings.Index(got, "View structure for `a_derived`"))
}

// TestDatabaseDefinitionOrdersObjects writes each object after what its engine,
// its source or its query reads, and leaves out the tables the server keeps for
// one.
func TestDatabaseDefinitionOrdersObjects(t *testing.T) {
	column := func(name, kind string) []*metadatapb.ColumnMetadata {
		return []*metadatapb.ColumnMetadata{{Name: name, Type: kind}}
	}
	view := func(name, target, query string) *metadatapb.TableMetadata {
		return &metadatapb.TableMetadata{Name: name, Engine: "MaterializedView", Columns: column("k", "UInt32"), Clickhouse: &metadatapb.ClickHouseTableMetadata{
			MaterializedView: &metadatapb.ClickHouseMaterializedViewMetadata{Target: target, Query: query},
		}}
	}
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{
				{Name: ".inner_id.00000000-0000-0000-0000-000000000000", Engine: "MergeTree", SkipDump: true, SortingKeys: []string{"k"}, Clickhouse: &metadatapb.ClickHouseTableMetadata{}},
				{Name: "a_names", Engine: "Dictionary", Columns: column("id", "UInt64"), Clickhouse: &metadatapb.ClickHouseTableMetadata{EngineArguments: "'db.names'"}},
				view("a_forward", "db.z_storage", "SELECT k FROM db.signs"),
				{Name: "names", Engine: "Dictionary", Columns: column("id", "UInt64"), Indexes: []*metadatapb.IndexMetadata{{Primary: true, IsConstraint: true, Expressions: []string{"id"}}}, Clickhouse: &metadatapb.ClickHouseTableMetadata{
					Dictionary: &metadatapb.ClickHouseDictionaryMetadata{Source: "CLICKHOUSE(TABLE 'z_source' DB 'db')", Lifetime: "MIN 0 MAX 0", Layout: "FLAT()"},
				}},
				{Name: "signs", Engine: "CollapsingMergeTree", Columns: column("k", "UInt32"), SortingKeys: []string{"k"}, Clickhouse: &metadatapb.ClickHouseTableMetadata{EngineArguments: "sign"}},
				view("z_storage", "db.totals", "SELECT k FROM db.signs"),
			},
			Views: []*metadatapb.ViewMetadata{
				{Name: "a_reads_view", Definition: "SELECT k FROM db.a_forward"},
				{Name: "a_reads_names", Definition: "SELECT id FROM db.a_names"},
				{Name: "z_source", Definition: "SELECT toUInt64(k) AS id FROM db.signs"},
			},
		}},
	}

	got, err := DatabaseDefinition(meta)
	require.NoError(t, err)
	var order []string
	for _, line := range strings.Split(got, "\n") {
		if _, name, ok := strings.Cut(line, " structure for "); ok {
			order = append(order, strings.Trim(name, "`"))
		}
	}
	require.Equal(t, []string{"signs", "z_source", "names", "a_names", "a_reads_names", "z_storage", "a_forward", "a_reads_view"}, order)
	require.Contains(t, got, backquoted(`CREATE DICTIONARY "db"."names"
(
    "id" UInt64
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'z_source' DB 'db'))
LIFETIME(MIN 0 MAX 0)
LAYOUT(FLAT());
`))
	require.Contains(t, got, backquoted(`CREATE MATERIALIZED VIEW "db"."a_forward" TO db.z_storage
(
    "k" UInt32
)
AS SELECT k FROM db.signs;
`))
	require.Contains(t, got, "ENGINE = CollapsingMergeTree(sign)\nORDER BY k;")
}

func TestDatabaseDefinitionRowPolicies(t *testing.T) {
	got, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			RowPolicies: []*metadatapb.RowPolicyMetadata{
				{Name: "everything", UsingExpression: "1", ApplyToAll: true},
				{Name: "nobody", Table: "t"},
				{Name: "odd`one", Table: "t", Restrictive: true, UsingExpression: "id > 0", ApplyToAll: true, ExceptRoles: []string{"a", "b c"}},
				{Name: "readers", Table: "t", UsingExpression: "id = 1", Roles: []string{"ALL", "r"}},
			},
		}},
	})
	require.NoError(t, err)
	require.Equal(t, strings.ReplaceAll(`--
-- Row policy structure for "everything" ON "db".*
--
CREATE ROW POLICY OR REPLACE "everything" ON "db".* FOR SELECT USING 1 TO ALL;

--
-- Row policy structure for "nobody" ON "db"."t"
--
CREATE ROW POLICY OR REPLACE "nobody" ON "db"."t";

--
-- Row policy structure for "odd\"one" ON "db"."t"
--
CREATE ROW POLICY OR REPLACE "odd\"one" ON "db"."t" AS RESTRICTIVE FOR SELECT USING id > 0 TO ALL EXCEPT "a", "b c";

--
-- Row policy structure for "readers" ON "db"."t"
--
CREATE ROW POLICY OR REPLACE "readers" ON "db"."t" FOR SELECT USING id = 1 TO "ALL", "r";
`, `"`, "`"), got)
}

// TestDatabaseDefinitionRefusesWhatIsNotStated holds an object whose clauses a
// sync could not read to an error, not to DDL that makes another. So is one
// synced before the metadata had fields for them, which holds the server's
// whole statement instead.
func TestDatabaseDefinitionRefusesWhatIsNotStated(t *testing.T) {
	for _, schema := range []*metadatapb.SchemaMetadata{
		{Views: []*metadatapb.ViewMetadata{{Name: "v"}}},
		{Views: []*metadatapb.ViewMetadata{{Name: "v", Definition: "CREATE VIEW db.v (`a` UInt8) AS SELECT 1 AS a"}}},
		{Tables: []*metadatapb.TableMetadata{{Name: "t", Engine: "MergeTree"}}},
		{Tables: []*metadatapb.TableMetadata{{Name: "t", Engine: "MergeTree", CreateOptions: "CREATE TABLE db.t (`a` UInt8) ENGINE = MergeTree ORDER BY a TTL b"}}},
		{Tables: []*metadatapb.TableMetadata{{Name: "mv", Engine: "MaterializedView", Clickhouse: &metadatapb.ClickHouseTableMetadata{MaterializedView: &metadatapb.ClickHouseMaterializedViewMetadata{}}}}},
	} {
		_, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadatapb.SchemaMetadata{schema}})
		require.ErrorIs(t, err, errNotStated)
	}
}
