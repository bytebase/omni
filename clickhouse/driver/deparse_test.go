package driver

import (
	"context"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/testing/protocmp"

	"github.com/bytebase/omni/clickhouse/deparse"
	"github.com/bytebase/omni/clickhouse/internal/testcontainer"
	"github.com/bytebase/omni/driver"
	metadatapb "github.com/bytebase/omni/metadata"
)

// TestDeparseRoundTrip creates ClickHouse tables and views on the pinned server,
// syncs them via SyncDatabase, renders the snapshot with clickhouse/deparse,
// drops and recreates the database, executes the deparsed DDL, and requires
// SyncDatabase on the restored database to match the source snapshot.
func TestDeparseRoundTrip(t *testing.T) {
	ctx := context.Background()
	d := openTestDriver(t)
	database := testcontainer.Database(t)
	execCorpus(t, d.db, `
CREATE TABLE events (
  id UInt64,
  name String COMMENT 'the ''event'' name\\v1',
  at DateTime64(3, 'UTC'),
  amount Nullable(Decimal(12, 2)),
  tags Array(String),
  attrs Map(String, String),
  level Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
  seen Date DEFAULT '2026-01-02',
  retries UInt32 DEFAULT 3,
  INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
)
ENGINE = MergeTree
ORDER BY (id, name)
PRIMARY KEY id
COMMENT 'events ''table''';

CREATE TABLE `+"`odd-name space`"+` (
  `+"`select`"+` Int32 DEFAULT 0,
  `+"`note col`"+` Nullable(String)
)
ENGINE = Memory
COMMENT 'line1\nline2';

CREATE TABLE scratch (
  k Int32
)
ENGINE = ReplacingMergeTree
ORDER BY tuple();

CREATE VIEW event_names AS SELECT id, name FROM events COMMENT 'active ''view''';

CREATE TABLE measures (
  id UInt64 CODEC(Delta, ZSTD(3)),
  day Date,
  version UInt32,
  label LowCardinality(String),
  big Int128,
  pair Tuple(a Int32, b String),
  nest Nested(k String, v UInt32),
  doubled UInt64 MATERIALIZED id * 2,
  shown String ALIAS concat(label, '!'),
  raw String EPHEMERAL '',
  note String TTL day + INTERVAL 1 DAY,
  INDEX label_set label TYPE set(100) GRANULARITY 2
)
ENGINE = ReplacingMergeTree(version)
PARTITION BY toYYYYMM(day)
PRIMARY KEY id
ORDER BY (id, day)
SAMPLE BY id
TTL day + INTERVAL 1 YEAR
SETTINGS index_granularity = 4096;

CREATE TABLE signs (k UInt32, sign Int8) ENGINE = CollapsingMergeTree(sign) ORDER BY k;

CREATE TABLE totals (k UInt32, c UInt64) ENGINE = SummingMergeTree((c)) ORDER BY k;

CREATE MATERIALIZED VIEW a_totals_mv TO totals AS SELECT k, count() AS c FROM signs GROUP BY k;

CREATE MATERIALIZED VIEW a_own_mv ENGINE = MergeTree ORDER BY k AS SELECT k FROM signs;

CREATE VIEW a_reads_mv AS SELECT k FROM a_totals_mv;

CREATE DICTIONARY names_dict (id UInt64, name String DEFAULT '')
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'events' DB '`+database+`'))
LAYOUT(FLAT())
LIFETIME(MIN 0 MAX 300);

CREATE TABLE a_names (id UInt64, name String) ENGINE = Dictionary(`+database+`.names_dict);
`)

	source, err := d.SyncDatabase(ctx)
	require.NoError(t, err)

	ddl, err := deparse.DatabaseDefinition(source)
	require.NoError(t, err)

	recreateDatabase(t, d, database)
	_, err = d.Execute(ctx, ddl, driver.ExecuteOptions{})
	require.NoError(t, err, "executing deparsed DDL:\n%s", ddl)

	restored, err := d.SyncDatabase(ctx)
	require.NoError(t, err)

	// A materialized view with its own engine gets a new storage table, which
	// the server names.
	if diff := cmp.Diff(withoutStorageTables(source), withoutStorageTables(restored), protocmp.Transform()); diff != "" {
		t.Errorf("restored snapshot differs from source (-source +restored):\n%s\nDDL:\n%s", diff, ddl)
	}
}

func withoutStorageTables(metadata *metadatapb.DatabaseSchemaMetadata) *metadatapb.DatabaseSchemaMetadata {
	metadata = proto.CloneOf(metadata)
	for _, schema := range metadata.Schemas {
		schema.Tables = slices.DeleteFunc(schema.Tables, func(table *metadatapb.TableMetadata) bool { return table.SkipDump })
	}
	return metadata
}
