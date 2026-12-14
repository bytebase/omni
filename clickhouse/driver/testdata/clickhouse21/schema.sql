-- The schema TestClickHouse21* hold omni's output to: the forms the sync and
-- deparse round-trip corpora state (clickhouse/driver/testdata/corpus.sql and
-- TestDeparseRoundTrip), trimmed to what ClickHouse 21.3 holds, beside a table
-- of each engine family a definition writes. 21.3 has no table or view
-- COMMENT, no EPHEMERAL column, no Map, Bool, Int128 or Object type without an
-- experimental setting, and no projection, so none is here; the rest is what
-- every release from 21.3 states the same way.
--
-- $database stands for the database the test created, which the Buffer
-- table, the dictionary and a view name.
CREATE TABLE events (
  id UInt64,
  name String COMMENT 'the ''event'' name\\v1',
  at DateTime64(3, 'UTC'),
  amount Nullable(Decimal(12, 2)),
  tags Array(String),
  fixed FixedString(4),
  level Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
  seen Date DEFAULT '2026-01-02',
  ref UUID DEFAULT generateUUIDv4(),
  price Decimal(18, 4) DEFAULT 1.5,
  point Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL),
  matrix Array(Array(Nullable(Decimal(9, 3)))),
  retries UInt32 DEFAULT 3,
  label String ALIAS concat(name, '!'),
  doubled UInt64 MATERIALIZED id * 2,
  INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
)
ENGINE = MergeTree
ORDER BY (id, name)
PRIMARY KEY id;

CREATE TABLE measures (
  id UInt64 CODEC(Delta, ZSTD(3)),
  day Date,
  version UInt32,
  label LowCardinality(String),
  pair Tuple(a Int32, b String),
  nest Nested(k String, v UInt32),
  note String TTL day + INTERVAL 1 DAY,
  INDEX label_set label TYPE set(100) GRANULARITY 2,
  INDEX id_minmax id TYPE minmax GRANULARITY 1
)
ENGINE = ReplacingMergeTree(version)
PARTITION BY toYYYYMM(day)
PRIMARY KEY id
ORDER BY (id, day)
SAMPLE BY id
TTL day + INTERVAL 1 YEAR
SETTINGS index_granularity = 4096;

CREATE TABLE `odd-name space` (
  `select` Int32 DEFAULT 0,
  `note col` Nullable(String)
)
ENGINE = Memory;

CREATE TABLE scratch (
  k Int32
)
ENGINE = ReplacingMergeTree
ORDER BY tuple();

CREATE TABLE logs (at DateTime, msg String) ENGINE = Log;

CREATE TABLE signs (k UInt32, sign Int8) ENGINE = CollapsingMergeTree(sign) ORDER BY k;

CREATE TABLE totals (k UInt32, c UInt64) ENGINE = SummingMergeTree((c)) ORDER BY k;

CREATE TABLE agg (k UInt32, s AggregateFunction(sum, UInt64), u SimpleAggregateFunction(max, UInt64)) ENGINE = AggregatingMergeTree ORDER BY k;

CREATE TABLE merged AS events ENGINE = Merge(currentDatabase(), '^events$');

CREATE TABLE buffered (k UInt32, c UInt64) ENGINE = Buffer('$database', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000);

CREATE MATERIALIZED VIEW a_totals_mv TO totals AS SELECT k, count() AS c FROM signs GROUP BY k;

CREATE VIEW a_reads_mv AS SELECT k FROM a_totals_mv;

CREATE VIEW event_names AS SELECT id, name FROM events WHERE level = 'info';

-- 21.3 rewrites a view's query naming its tables without their database, and
-- loses their aliases as it does (CANNOT_GET_JOIN_KEYS), so the tables are
-- named with it, as the server states every view.
CREATE VIEW joined AS SELECT e.id, t.c FROM $database.events AS e INNER JOIN $database.totals AS t ON e.retries = t.k;

CREATE DICTIONARY names_dict (id UInt64, name String DEFAULT '')
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'events' DB '$database'))
LAYOUT(FLAT())
LIFETIME(MIN 0 MAX 300);

CREATE TABLE a_names (id UInt64, name String) ENGINE = Dictionary('$database.names_dict');
