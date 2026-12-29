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
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "",
				Tables: []*metadatapb.TableMetadata{
					{
						Name:        "events",
						Engine:      "MergeTree",
						SortingKeys: []string{"tenant_id", "created_at"},
						Comment:     "raw 'events'\\log",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "id", Type: "UUID", Default: "generateUUIDv4()", Comment: "event's id"},
							{Name: "tenant_id", Type: "UInt64", Default: "NULL"},
							{Name: "payload", Type: "Nullable(String)", Nullable: true, Default: "NULL"},
							{Name: "status", Type: "String", Default: "'pending'"},
							{Name: "seen", Type: "Date", Default: "'2026-01-02'"},
							{Name: "created_at", Type: "DateTime", Default: "now()"},
						},
						Indexes: []*metadatapb.IndexMetadata{
							{Name: "status_bloom", Primary: false, Type: "bloom_filter", Granularity: 4, Expressions: []string{"status"}},
							{Name: "primary", Primary: true, Expressions: []string{"tenant_id"}},
						},
					},
					{
						Name:   "scratch",
						Engine: "ReplacingMergeTree",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "k", Type: "Int32"},
						},
					},
					{
						Name:   "odd-name `with` space",
						Engine: "Memory",
						Columns: []*metadatapb.ColumnMetadata{
							{Name: "select", Type: "Int32"},
							{Name: "v", Type: "Nullable(String)", Nullable: true},
						},
					},
				},
				Views: []*metadatapb.ViewMetadata{
					{
						Name:       "active_events",
						Definition: "  SELECT id, tenant_id FROM events WHERE status = 'active' ; \n",
						Comment:    "only 'active' events",
					},
					{
						Name:       "synced_view",
						Definition: "CREATE VIEW analytics.synced_view (`id` UUID, `tenant_id` UInt64) AS SELECT id, tenant_id FROM analytics.events",
					},
				},
			},
		},
	}

	got, err := DatabaseDefinition(meta)
	require.NoError(t, err)

	want := `--
-- Table structure for ` + "`events`" + `
--
CREATE TABLE ` + "`events`" + ` (
  ` + "`id`" + ` UUID DEFAULT generateUUIDv4() COMMENT 'event\'s id',
  ` + "`tenant_id`" + ` UInt64,
  ` + "`payload`" + ` Nullable(String) DEFAULT NULL,
  ` + "`status`" + ` String DEFAULT 'pending',
  ` + "`seen`" + ` Date DEFAULT '2026-01-02',
  ` + "`created_at`" + ` DateTime DEFAULT now(),
  INDEX ` + "`status_bloom`" + ` status TYPE bloom_filter GRANULARITY 4
)
ENGINE = MergeTree
ORDER BY (tenant_id, created_at)
PRIMARY KEY tenant_id
COMMENT 'raw \'events\'\\log';

--
-- Table structure for ` + "`scratch`" + `
--
CREATE TABLE ` + "`scratch`" + ` (
  ` + "`k`" + ` Int32
)
ENGINE = ReplacingMergeTree
ORDER BY tuple();

--
-- Table structure for ` + "`odd-name \\`with\\` space`" + `
--
CREATE TABLE ` + "`odd-name \\`with\\` space`" + ` (
  ` + "`select`" + ` Int32,
  ` + "`v`" + ` Nullable(String)
)
ENGINE = Memory;

--
-- View structure for ` + "`active_events`" + `
--
CREATE OR REPLACE VIEW ` + "`active_events`" + ` AS SELECT id, tenant_id FROM events WHERE status = 'active' COMMENT 'only \'active\' events';

--
-- View structure for ` + "`synced_view`" + `
--
CREATE VIEW analytics.synced_view (` + "`id`" + ` UUID, ` + "`tenant_id`" + ` UInt64) AS SELECT id, tenant_id FROM analytics.events;
`
	require.Equal(t, want, got)
}

func TestGetTableAndViewDefinition(t *testing.T) {
	tbl := &metadatapb.TableMetadata{
		Name:   "metrics",
		Engine: "MergeTree",
		Columns: []*metadatapb.ColumnMetadata{
			{Name: "ts", Type: "DateTime", Default: "now()"},
			{Name: "day", Type: "Date", Default: "today()"},
			{Name: "tag", Type: "String", Default: "'default_tag'"},
		},
	}

	gotTable, err := GetTableDefinition("ignored_schema", tbl)
	require.NoError(t, err)
	wantTable := `
--
-- Table structure for ` + "`metrics`" + `
--
CREATE TABLE ` + "`metrics`" + ` (
  ` + "`ts`" + ` DateTime DEFAULT now(),
  ` + "`day`" + ` Date DEFAULT today(),
  ` + "`tag`" + ` String DEFAULT 'default_tag'
)
ENGINE = MergeTree
ORDER BY tuple();
`
	require.Equal(t, wantTable, gotTable)

	view := &metadatapb.ViewMetadata{
		Name:       "recent_metrics",
		Definition: "\n  SELECT ts, tag FROM metrics;  ",
		Comment:    "recent\nmetrics",
	}

	gotView, err := GetViewDefinition("ignored_schema", view)
	require.NoError(t, err)
	wantView := `
--
-- View structure for ` + "`recent_metrics`" + `
--
CREATE OR REPLACE VIEW ` + "`recent_metrics`" + ` AS SELECT ts, tag FROM metrics COMMENT 'recent\nmetrics';
`
	require.Equal(t, wantView, gotView)
}

func TestDatabaseDefinitionPreservesSchemaAndObjectOrder(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{
			{
				Name: "s1",
				Tables: []*metadatapb.TableMetadata{
					{Name: "z_tbl", Columns: []*metadatapb.ColumnMetadata{{Name: "a", Type: "Int32"}}},
					{Name: "a_tbl", Columns: []*metadatapb.ColumnMetadata{{Name: "b", Type: "Int32"}}},
				},
				Views: []*metadatapb.ViewMetadata{
					{Name: "v1", Definition: "SELECT 1"},
				},
			},
			{
				Name: "s2",
				Tables: []*metadatapb.TableMetadata{
					{Name: "m_tbl", Columns: []*metadatapb.ColumnMetadata{{Name: "c", Type: "Int32"}}},
				},
				Views: []*metadatapb.ViewMetadata{
					{Name: "v2", Definition: "SELECT 2"},
				},
			},
		},
	}

	got, err := DatabaseDefinition(meta)
	require.NoError(t, err)

	want := `--
-- Table structure for ` + "`z_tbl`" + `
--
CREATE TABLE ` + "`z_tbl`" + ` (
  ` + "`a`" + ` Int32
);

--
-- Table structure for ` + "`a_tbl`" + `
--
CREATE TABLE ` + "`a_tbl`" + ` (
  ` + "`b`" + ` Int32
);

--
-- Table structure for ` + "`m_tbl`" + `
--
CREATE TABLE ` + "`m_tbl`" + ` (
  ` + "`c`" + ` Int32
);

--
-- View structure for ` + "`v1`" + `
--
CREATE OR REPLACE VIEW ` + "`v1`" + ` AS SELECT 1;

--
-- View structure for ` + "`v2`" + `
--
CREATE OR REPLACE VIEW ` + "`v2`" + ` AS SELECT 2;
`
	require.Equal(t, want, got)
}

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

	want := `--
-- View structure for ` + "`m_independent`" + `
--
CREATE OR REPLACE VIEW ` + "`m_independent`" + ` AS SELECT 1;

--
-- View structure for ` + "`z_base`" + `
--
CREATE OR REPLACE VIEW ` + "`z_base`" + ` AS SELECT id FROM events;

--
-- View structure for ` + "`a_derived`" + `
--
CREATE OR REPLACE VIEW ` + "`a_derived`" + ` AS SELECT id FROM analytics.z_base;
`
	require.Equal(t, want, got)
}

func TestGetTableDefinitionEngineArguments(t *testing.T) {
	_, err := GetTableDefinition("", &metadatapb.TableMetadata{
		Name:   "collapsing",
		Engine: "CollapsingMergeTree",
		Columns: []*metadatapb.ColumnMetadata{
			{Name: "id", Type: "UInt64"},
			{Name: "sign", Type: "Int8"},
		},
		SortingKeys: []string{"id"},
	})
	require.Error(t, err)
	require.Contains(t, err.Error(), "CollapsingMergeTree")

	got, err := GetTableDefinition("", &metadatapb.TableMetadata{
		Name:   "collapsing",
		Engine: "CollapsingMergeTree(sign)",
		Columns: []*metadatapb.ColumnMetadata{
			{Name: "id", Type: "UInt64"},
			{Name: "sign", Type: "Int8"},
		},
	})
	require.NoError(t, err)
	require.Contains(t, got, "ENGINE = CollapsingMergeTree(sign)\nORDER BY tuple();")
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

func TestDatabaseDefinitionWritesSyncedStatements(t *testing.T) {
	meta := &metadatapb.DatabaseSchemaMetadata{
		Name: "db",
		Schemas: []*metadatapb.SchemaMetadata{{
			Tables: []*metadatapb.TableMetadata{
				{Name: ".inner_id.00000000-0000-0000-0000-000000000000", Engine: "MergeTree", SkipDump: true, CreateOptions: "CREATE TABLE db.`.inner_id.00000000-0000-0000-0000-000000000000` (`k` UInt32) ENGINE = MergeTree ORDER BY k"},
				{Name: "a_names", Engine: "Dictionary", CreateOptions: "CREATE TABLE db.a_names (`id` UInt64) ENGINE = Dictionary('db.names')"},
				{Name: "a_forward", Engine: "MaterializedView", CreateOptions: "CREATE MATERIALIZED VIEW db.a_forward TO db.z_storage (`k` UInt32) AS SELECT k FROM db.signs"},
				{Name: "names", Engine: "Dictionary", CreateOptions: "CREATE DICTIONARY db.names (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_source' DB 'db')) LIFETIME(MIN 0 MAX 0) LAYOUT(FLAT())"},
				{Name: "signs", Engine: "CollapsingMergeTree", SortingKeys: []string{"k"}, CreateOptions: "CREATE TABLE db.signs (`k` UInt32 CODEC(Delta(4), ZSTD(1)), `sign` Int8) ENGINE = CollapsingMergeTree(sign) PARTITION BY k % 4 ORDER BY k TTL now() + toIntervalDay(1) SETTINGS index_granularity = 8192"},
				{Name: "z_storage", Engine: "MaterializedView", CreateOptions: "CREATE MATERIALIZED VIEW db.z_storage TO db.totals (`k` UInt32) AS SELECT k FROM db.signs"},
			},
			Views: []*metadatapb.ViewMetadata{
				{Name: "a_reads_view", Definition: "CREATE VIEW db.a_reads_view (`k` UInt32) AS SELECT k FROM db.a_forward"},
				{Name: "a_reads_names", Definition: "CREATE VIEW db.a_reads_names (`id` UInt64) AS SELECT id FROM db.a_names"},
				{Name: "z_source", Definition: "CREATE VIEW db.z_source (`id` UInt64) AS SELECT toUInt64(k) AS id FROM db.signs"},
			},
		}},
	}

	got, err := DatabaseDefinition(meta)
	require.NoError(t, err)

	want := `--
-- Table structure for ` + "`signs`" + `
--
CREATE TABLE db.signs (` + "`k`" + ` UInt32 CODEC(Delta(4), ZSTD(1)), ` + "`sign`" + ` Int8) ENGINE = CollapsingMergeTree(sign) PARTITION BY k % 4 ORDER BY k TTL now() + toIntervalDay(1) SETTINGS index_granularity = 8192;

--
-- View structure for ` + "`z_source`" + `
--
CREATE VIEW db.z_source (` + "`id`" + ` UInt64) AS SELECT toUInt64(k) AS id FROM db.signs;

--
-- Dictionary structure for ` + "`names`" + `
--
CREATE DICTIONARY db.names (` + "`id`" + ` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_source' DB 'db')) LIFETIME(MIN 0 MAX 0) LAYOUT(FLAT());

--
-- Table structure for ` + "`a_names`" + `
--
CREATE TABLE db.a_names (` + "`id`" + ` UInt64) ENGINE = Dictionary('db.names');

--
-- View structure for ` + "`a_reads_names`" + `
--
CREATE VIEW db.a_reads_names (` + "`id`" + ` UInt64) AS SELECT id FROM db.a_names;

--
-- Materialized view structure for ` + "`z_storage`" + `
--
CREATE MATERIALIZED VIEW db.z_storage TO db.totals (` + "`k`" + ` UInt32) AS SELECT k FROM db.signs;

--
-- Materialized view structure for ` + "`a_forward`" + `
--
CREATE MATERIALIZED VIEW db.a_forward TO db.z_storage (` + "`k`" + ` UInt32) AS SELECT k FROM db.signs;

--
-- View structure for ` + "`a_reads_view`" + `
--
CREATE VIEW db.a_reads_view (` + "`k`" + ` UInt32) AS SELECT k FROM db.a_forward;
`
	require.Equal(t, want, got)

	got, err = GetTableDefinition("a_forward", meta.Schemas[0].Tables[2])
	require.NoError(t, err)
	require.Contains(t, got, "CREATE MATERIALIZED VIEW db.a_forward TO db.z_storage")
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

// TestDatabaseDefinitionRefusesMissingStatements holds an object whose
// statement a sync could not read to an error, not to DDL that makes another.
func TestDatabaseDefinitionRefusesMissingStatements(t *testing.T) {
	for _, schema := range []*metadatapb.SchemaMetadata{
		{Views: []*metadatapb.ViewMetadata{{Name: "v"}}},
		{Tables: []*metadatapb.TableMetadata{{Name: "mv", Engine: "MaterializedView"}}},
		{Tables: []*metadatapb.TableMetadata{{Name: "d", Engine: "Dictionary"}}},
	} {
		_, err := DatabaseDefinition(&metadatapb.DatabaseSchemaMetadata{Name: "db", Schemas: []*metadatapb.SchemaMetadata{schema}})
		require.Error(t, err)
	}
}
