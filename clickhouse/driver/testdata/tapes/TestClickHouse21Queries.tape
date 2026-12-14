-- pin: clickhouse21 yandex/clickhouse-server:21.3.2.5 sha256:2be193e482cccbff87c225e97ddbfa191b2b500bc7f72157a0ae3d85161ce9df 21.3.2.5

== TestClickHouse21Queries clickhouse21#1
> exec
| -- The schema TestClickHouse21* hold omni's output to: the forms the sync and
| -- deparse round-trip corpora state (clickhouse/driver/testdata/corpus.sql and
| -- TestDeparseRoundTrip), trimmed to what ClickHouse 21.3 holds, beside a table
| -- of each engine family a definition writes. 21.3 has no table or view
| -- COMMENT, no EPHEMERAL column, no Map, Bool, Int128 or Object type without an
| -- experimental setting, and no projection, so none is here; the rest is what
| -- every release from 21.3 states the same way.
| --
| -- omni_testclickhouse21queries stands for the database the test created, which the Buffer
| -- table, the dictionary and a view name.
| CREATE TABLE events (
|   id UInt64,
|   name String COMMENT 'the ''event'' name\\v1',
|   at DateTime64(3, 'UTC'),
|   amount Nullable(Decimal(12, 2)),
|   tags Array(String),
|   fixed FixedString(4),
|   level Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
|   seen Date DEFAULT '2026-01-02',
|   ref UUID DEFAULT generateUUIDv4(),
|   price Decimal(18, 4) DEFAULT 1.5,
|   point Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL),
|   matrix Array(Array(Nullable(Decimal(9, 3)))),
|   retries UInt32 DEFAULT 3,
|   label String ALIAS concat(name, '!'),
|   doubled UInt64 MATERIALIZED id * 2,
|   INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| ORDER BY (id, name)
| PRIMARY KEY id;
< ok 0 -
> exec
|
|
| CREATE TABLE measures (
|   id UInt64 CODEC(Delta, ZSTD(3)),
|   day Date,
|   version UInt32,
|   label LowCardinality(String),
|   pair Tuple(a Int32, b String),
|   nest Nested(k String, v UInt32),
|   note String TTL day + INTERVAL 1 DAY,
|   INDEX label_set label TYPE set(100) GRANULARITY 2,
|   INDEX id_minmax id TYPE minmax GRANULARITY 1
| )
| ENGINE = ReplacingMergeTree(version)
| PARTITION BY toYYYYMM(day)
| PRIMARY KEY id
| ORDER BY (id, day)
| SAMPLE BY id
| TTL day + INTERVAL 1 YEAR
| SETTINGS index_granularity = 4096;
< ok 0 -
> exec
|
|
| CREATE TABLE `odd-name space` (
|   `select` Int32 DEFAULT 0,
|   `note col` Nullable(String)
| )
| ENGINE = Memory;
< ok 0 -
> exec
|
|
| CREATE TABLE scratch (
|   k Int32
| )
| ENGINE = ReplacingMergeTree
| ORDER BY tuple();
< ok 0 -
> exec
|
|
| CREATE TABLE logs (at DateTime, msg String) ENGINE = Log;
< ok 0 -
> exec
|
|
| CREATE TABLE signs (k UInt32, sign Int8) ENGINE = CollapsingMergeTree(sign) ORDER BY k;
< ok 0 -
> exec
|
|
| CREATE TABLE totals (k UInt32, c UInt64) ENGINE = SummingMergeTree((c)) ORDER BY k;
< ok 0 -
> exec
|
|
| CREATE TABLE agg (k UInt32, s AggregateFunction(sum, UInt64), u SimpleAggregateFunction(max, UInt64)) ENGINE = AggregatingMergeTree ORDER BY k;
< ok 0 -
> exec
|
|
| CREATE TABLE merged AS events ENGINE = Merge(currentDatabase(), '^events$');
< ok 0 -
> exec
|
|
| CREATE TABLE buffered (k UInt32, c UInt64) ENGINE = Buffer('omni_testclickhouse21queries', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000);
< ok 0 -
> exec
|
|
| CREATE MATERIALIZED VIEW a_totals_mv TO totals AS SELECT k, count() AS c FROM signs GROUP BY k;
< ok 0 -
> exec
|
|
| CREATE VIEW a_reads_mv AS SELECT k FROM a_totals_mv;
< ok 0 -
> exec
|
|
| CREATE VIEW event_names AS SELECT id, name FROM events WHERE level = 'info';
< ok 0 -
> exec
|
|
| -- 21.3 rewrites a view's query naming its tables without their database, and
| -- loses their aliases as it does (CANNOT_GET_JOIN_KEYS), so the tables are
| -- named with it, as the server states every view.
| CREATE VIEW joined AS SELECT e.id, t.c FROM omni_testclickhouse21queries.events AS e INNER JOIN omni_testclickhouse21queries.totals AS t ON e.retries = t.k;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY names_dict (id UInt64, name String DEFAULT '')
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21queries'))
| LAYOUT(FLAT())
| LIFETIME(MIN 0 MAX 300);
< ok 0 -
> exec
|
|
| CREATE TABLE a_names (id UInt64, name String) ENGINE = Dictionary('omni_testclickhouse21queries.names_dict');
< ok 0 -
> exec
|
|
| INSERT INTO events (id, name, at, amount, tags, fixed, level, seen, ref, price, point, matrix, retries) VALUES
|   (1, 'a', '2026-01-02 03:04:05.678', 1.25, ['x', 'y'], 'abcd', 'warn', '2026-01-02', '0f9a2d7e-5b1c-4e3a-9d8f-7a6b5c4d3e2f', 2.5, (1, NULL), [[1.5, NULL]], 3),
|   (2, 'b', '2026-02-03 00:00:00', NULL, [], 'efgh', 'info', '2026-02-03', '00000000-0000-0000-0000-000000000001', 1.5, (0, 2), [], 0);
< ok 0 -
> exec
|
| INSERT INTO measures (id, day, version, label, pair, `nest.k`, `nest.v`, note) VALUES (1, '2026-01-02', 1, 'l', (1, 'p'), ['k'], [7], 'n');
< ok 0 -
> exec
|
| INSERT INTO signs VALUES (3, 1), (3, 1);
< ok 0 -
> query
| SELECT * FROM events ORDER BY id
< result
< column "id" "UInt64" "uint64"
< column "name" "String" "string"
< column "at" "DateTime64(3, 'UTC')" "time.Time" precision 3 scale 0
< column "amount" "Nullable(Decimal(12, 2))" "*decimal.Decimal" precision 12 scale 2
< column "tags" "Array(String)" "[]string"
< column "fixed" "FixedString(4)" "string"
< column "level" "Enum8('info' = 1, 'warn' = 2)" "string"
< column "seen" "Date" "time.Time"
< column "ref" "UUID" "uuid.UUID"
< column "price" "Decimal(18, 4)" "decimal.Decimal" precision 18 scale 4
< column "point" "Tuple(x Float64, y Nullable(Float64))" "map[string]interface {}"
< column "matrix" "Array(Array(Nullable(Decimal(9, 3))))" "[][]*decimal.Decimal"
< column "retries" "UInt32" "uint32"
< row
: uint64 1
: string
| a
: time 2026-01-02T03:04:05.678Z
: string
| 1.25
: go []string
| ["x", "y"]
: string
| abcd
: string
| warn
: time 2026-01-02T00:00:00Z
: string
| 0f9a2d7e-5b1c-4e3a-9d8f-7a6b5c4d3e2f
: string
| 2.5
: go map[string]interface {}
| {"x": float64(1), "y": *float64(nil)}
: go [][]*decimal.Decimal
| [[&"1500e-3", nil]]
: uint32 3
< row
: uint64 2
: string
| b
: time 2026-02-03T00:00:00Z
: null
: go []string
| []
: string
| efgh
: string
| info
: time 2026-02-03T00:00:00Z
: string
| 00000000-0000-0000-0000-000000000001
: string
| 1.5
: go map[string]interface {}
| {"x": float64(0), "y": *float64(&2)}
: go [][]*decimal.Decimal
| []
: uint32 0
> query
| EXPLAIN SELECT * FROM events ORDER BY id
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   FinishSorting
< row
: string
|     Expression (Before ORDER BY)
< row
: string
|       SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|         ReadFromStorage (MergeTree with order)
> query
| EXPLAIN json = 1, indexes = 1 SELECT * FROM events ORDER BY id
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT * FROM events ORDER BY id) SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< column "name" "String" "string"
< column "at" "DateTime64(3, 'UTC')" "time.Time" precision 3 scale 0
< column "amount" "Nullable(Decimal(12, 2))" "*decimal.Decimal" precision 12 scale 2
< column "tags" "Array(String)" "[]string"
< column "fixed" "FixedString(4)" "string"
< column "level" "Enum8('info' = 1, 'warn' = 2)" "string"
< column "seen" "Date" "time.Time"
< column "ref" "UUID" "uuid.UUID"
< column "price" "Decimal(18, 4)" "decimal.Decimal" precision 18 scale 4
< column "point" "Tuple(x Float64, y Nullable(Float64))" "map[string]interface {}"
< column "matrix" "Array(Array(Nullable(Decimal(9, 3))))" "[][]*decimal.Decimal"
< column "retries" "UInt32" "uint32"
< row
: uint64 1
: string
| a
: time 2026-01-02T03:04:05.678Z
: string
| 1.25
: go []string
| ["x", "y"]
: string
| abcd
: string
| warn
: time 2026-01-02T00:00:00Z
: string
| 0f9a2d7e-5b1c-4e3a-9d8f-7a6b5c4d3e2f
: string
| 2.5
: go map[string]interface {}
| {"x": float64(1), "y": *float64(nil)}
: go [][]*decimal.Decimal
| [[&"1500e-3", nil]]
: uint32 3
< row
: uint64 2
: string
| b
: time 2026-02-03T00:00:00Z
: null
: go []string
| []
: string
| efgh
: string
| info
: time 2026-02-03T00:00:00Z
: string
| 00000000-0000-0000-0000-000000000001
: string
| 1.5
: go map[string]interface {}
| {"x": float64(0), "y": *float64(&2)}
: go [][]*decimal.Decimal
| []
: uint32 0
> query
| SELECT id, name FROM events WHERE id = 1
< result
< column "id" "UInt64" "uint64"
< column "name" "String" "string"
< row
: uint64 1
: string
| a
> query
| EXPLAIN SELECT id, name FROM events WHERE id = 1
< result
< column "explain" "String" "string"
< row
: string
| Expression ((Projection + Before ORDER BY))
< row
: string
|   Filter (WHERE)
< row
: string
|     SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|       ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 SELECT id, name FROM events WHERE id = 1
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT id, name FROM events WHERE id = 1) SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< column "name" "String" "string"
< row
: uint64 1
: string
| a
> query
| SELECT level, count() AS n FROM events GROUP BY level ORDER BY n DESC, level
< result
< column "level" "Enum8('info' = 1, 'warn' = 2)" "string"
< column "n" "UInt64" "uint64"
< row
: string
| info
: uint64 1
< row
: string
| warn
: uint64 1
> query
| EXPLAIN SELECT level, count() AS n FROM events GROUP BY level ORDER BY n DESC, level
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   MergingSorted (Merge sorted streams for ORDER BY)
< row
: string
|     MergeSorting (Merge sorted blocks for ORDER BY)
< row
: string
|       PartialSorting (Sort each block for ORDER BY)
< row
: string
|         Expression (Before ORDER BY)
< row
: string
|           Aggregating
< row
: string
|             Expression (Before GROUP BY)
< row
: string
|               SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|                 ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 SELECT level, count() AS n FROM events GROUP BY level ORDER BY n DESC, level
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT level, count() AS n FROM events GROUP BY level ORDER BY n DESC, level) SELECT * FROM result LIMIT 100;
< result
< column "level" "Enum8('info' = 1, 'warn' = 2)" "string"
< column "n" "UInt64" "uint64"
< row
: string
| info
: uint64 1
< row
: string
| warn
: uint64 1
> query
| SELECT e.id, t.c FROM events AS e INNER JOIN totals AS t ON e.retries = t.k
< result
< column "id" "UInt64" "uint64"
< column "c" "UInt64" "uint64"
< row
: uint64 1
: uint64 2
> query
| EXPLAIN SELECT e.id, t.c FROM events AS e INNER JOIN totals AS t ON e.retries = t.k
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   CreatingSets (Create sets before main query execution)
< row
: string
|     Expression (Before ORDER BY)
< row
: string
|       Join (JOIN)
< row
: string
|         Expression (Before JOIN)
< row
: string
|           SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|             ReadFromStorage (MergeTree)
< row
: string
|     CreatingSet (Create set for JOIN)
< row
: string
|       Expression ((Projection + Before ORDER BY))
< row
: string
|         SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|           ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 SELECT e.id, t.c FROM events AS e INNER JOIN totals AS t ON e.retries = t.k
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT e.id, t.c FROM events AS e INNER JOIN totals AS t ON e.retries = t.k) SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< column "c" "UInt64" "uint64"
< row
: uint64 1
: uint64 2
> query
| SELECT id FROM events WHERE name IN (SELECT name FROM event_names) ORDER BY id
< result
< column "id" "UInt64" "uint64"
< row
: uint64 2
> query
| EXPLAIN SELECT id FROM events WHERE name IN (SELECT name FROM event_names) ORDER BY id
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   FinishSorting
< row
: string
|     Expression (Before ORDER BY)
< row
: string
|       SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|         ReadFromStorage (MergeTree with order)
> query
| EXPLAIN json = 1, indexes = 1 SELECT id FROM events WHERE name IN (SELECT name FROM event_names) ORDER BY id
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT id FROM events WHERE name IN (SELECT name FROM event_names) ORDER BY id) SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< row
: uint64 2
> query
| SELECT id, label FROM measures FINAL WHERE day >= '2026-01-01'
< result
< column "id" "UInt64" "uint64"
< column "label" "LowCardinality(String)" "string"
< row
: uint64 1
: string
| l
> query
| EXPLAIN SELECT id, label FROM measures FINAL WHERE day >= '2026-01-01'
< result
< column "explain" "String" "string"
< row
: string
| Expression ((Projection + Before ORDER BY))
< row
: string
|   Filter (WHERE)
< row
: string
|     SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|       Expression (Remove unused columns after reading from storage)
< row
: string
|         MergingFinal (Merge rows for FINAL)
< row
: string
|           Expression (Calculate sorting key expression)
< row
: string
|             ReadFromStorage (MergeTree with final)
> query
| EXPLAIN json = 1, indexes = 1 SELECT id, label FROM measures FINAL WHERE day >= '2026-01-01'
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT id, label FROM measures FINAL WHERE day >= '2026-01-01') SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< column "label" "LowCardinality(String)" "string"
< row
: uint64 1
: string
| l
> query
| SELECT id FROM measures SAMPLE 1 / 2
< result
< column "id" "UInt64" "uint64"
< row
: uint64 1
> query
| EXPLAIN SELECT id FROM measures SAMPLE 1 / 2
< result
< column "explain" "String" "string"
< row
: string
| Expression ((Projection + Before ORDER BY))
< row
: string
|   SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|     Filter (Sampling)
< row
: string
|       ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 SELECT id FROM measures SAMPLE 1 / 2
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT id FROM measures SAMPLE 1 / 2) SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< row
: uint64 1
> query
| SELECT id FROM events PREWHERE name = 'a' WHERE retries > 0
< result
< column "id" "UInt64" "uint64"
< row
: uint64 1
> query
| EXPLAIN SELECT id FROM events PREWHERE name = 'a' WHERE retries > 0
< result
< column "explain" "String" "string"
< row
: string
| Expression ((Projection + Before ORDER BY))
< row
: string
|   Filter (WHERE)
< row
: string
|     SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|       ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 SELECT id FROM events PREWHERE name = 'a' WHERE retries > 0
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT id FROM events PREWHERE name = 'a' WHERE retries > 0) SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< row
: uint64 1
> query
| SELECT id, tag FROM events ARRAY JOIN tags AS tag ORDER BY id, tag
< result
< column "id" "UInt64" "uint64"
< column "tag" "String" "string"
< row
: uint64 1
: string
| x
< row
: uint64 1
: string
| y
> query
| EXPLAIN SELECT id, tag FROM events ARRAY JOIN tags AS tag ORDER BY id, tag
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   FinishSorting
< row
: string
|     Expression (Before ORDER BY)
< row
: string
|       ArrayJoin (ARRAY JOIN)
< row
: string
|         Expression (Before ARRAY JOIN)
< row
: string
|           SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|             ReadFromStorage (MergeTree with order)
> query
| EXPLAIN json = 1, indexes = 1 SELECT id, tag FROM events ARRAY JOIN tags AS tag ORDER BY id, tag
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT id, tag FROM events ARRAY JOIN tags AS tag ORDER BY id, tag) SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< column "tag" "String" "string"
< row
: uint64 1
: string
| x
< row
: uint64 1
: string
| y
> query
| SELECT k FROM (SELECT k FROM signs UNION ALL SELECT k FROM totals) ORDER BY k
< result
< column "k" "UInt32" "uint32"
< row
: uint32 3
< row
: uint32 3
> query
| EXPLAIN SELECT k FROM (SELECT k FROM signs UNION ALL SELECT k FROM totals) ORDER BY k
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   MergingSorted (Merge sorted streams for ORDER BY)
< row
: string
|     MergeSorting (Merge sorted blocks for ORDER BY)
< row
: string
|       PartialSorting (Sort each block for ORDER BY)
< row
: string
|         Expression (Before ORDER BY)
< row
: string
|           Union
< row
: string
|             Expression ((Projection + Before ORDER BY))
< row
: string
|               SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|                 ReadFromStorage (MergeTree)
< row
: string
|             Expression ((Projection + Before ORDER BY))
< row
: string
|               SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|                 ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 SELECT k FROM (SELECT k FROM signs UNION ALL SELECT k FROM totals) ORDER BY k
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT k FROM (SELECT k FROM signs UNION ALL SELECT k FROM totals) ORDER BY k) SELECT * FROM result LIMIT 100;
< result
< column "k" "UInt32" "uint32"
< row
: uint32 3
< row
: uint32 3
> query
| WITH 2 AS two SELECT id * two AS twice FROM events ORDER BY twice
< result
< column "twice" "UInt64" "uint64"
< row
: uint64 2
< row
: uint64 4
> query
| EXPLAIN WITH 2 AS two SELECT id * two AS twice FROM events ORDER BY twice
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   MergingSorted (Merge sorted streams for ORDER BY)
< row
: string
|     MergeSorting (Merge sorted blocks for ORDER BY)
< row
: string
|       PartialSorting (Sort each block for ORDER BY)
< row
: string
|         Expression (Before ORDER BY)
< row
: string
|           SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|             ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 WITH 2 AS two SELECT id * two AS twice FROM events ORDER BY twice
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (WITH 2 AS two SELECT id * two AS twice FROM events ORDER BY twice) SELECT * FROM result LIMIT 100;
< result
< column "twice" "UInt64" "uint64"
< row
: uint64 2
< row
: uint64 4
> query
| WITH ids AS (SELECT id FROM events) SELECT count() AS n FROM ids
< result
< column "n" "UInt64" "uint64"
< row
: uint64 2
> query
| EXPLAIN WITH ids AS (SELECT id FROM events) SELECT count() AS n FROM ids
< result
< column "explain" "String" "string"
< row
: string
| Expression ((Projection + Before ORDER BY))
< row
: string
|   Aggregating
< row
: string
|     Expression ((Before GROUP BY + (Projection + Before ORDER BY)))
< row
: string
|       SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|         ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 WITH ids AS (SELECT id FROM events) SELECT count() AS n FROM ids
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (WITH ids AS (SELECT id FROM events) SELECT count() AS n FROM ids) SELECT * FROM result LIMIT 100;
< result
< column "n" "UInt64" "uint64"
< row
: uint64 2
> query
| SELECT id FROM events ORDER BY id LIMIT 1 SETTINGS max_threads = 1
< result
< column "id" "UInt64" "uint64"
< row
: uint64 1
> query
| EXPLAIN SELECT id FROM events ORDER BY id LIMIT 1 SETTINGS max_threads = 1
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   Limit (preliminary LIMIT)
< row
: string
|     FinishSorting
< row
: string
|       Expression (Before ORDER BY)
< row
: string
|         SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|           ReadFromStorage (MergeTree with order)
> query
| EXPLAIN json = 1, indexes = 1 SELECT id FROM events ORDER BY id LIMIT 1 SETTINGS max_threads = 1
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT id FROM events ORDER BY id LIMIT 1 SETTINGS max_threads = 1) SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< row
: uint64 1
> query
| SELECT * FROM a_reads_mv ORDER BY k
< result
< column "k" "UInt32" "uint32"
< row
: uint32 3
> query
| EXPLAIN SELECT * FROM a_reads_mv ORDER BY k
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   MergingSorted (Merge sorted streams for ORDER BY)
< row
: string
|     MergeSorting (Merge sorted blocks for ORDER BY)
< row
: string
|       PartialSorting (Sort each block for ORDER BY)
< row
: string
|         Expression (Before ORDER BY)
< row
: string
|           SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|             Expression ((Convert VIEW subquery result to VIEW table structure + (Materialize constants after VIEW subquery + (Projection + Before ORDER BY))))
< row
: string
|               SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|                 SettingQuotaAndLimits (Lock destination table for MaterializedView)
< row
: string
|                   ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 SELECT * FROM a_reads_mv ORDER BY k
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT * FROM a_reads_mv ORDER BY k) SELECT * FROM result LIMIT 100;
< result
< column "k" "UInt32" "uint32"
< row
: uint32 3
> query
| SELECT name FROM events WHERE has(tags, 'x')
< result
< column "name" "String" "string"
< row
: string
| a
> query
| EXPLAIN SELECT name FROM events WHERE has(tags, 'x')
< result
< column "explain" "String" "string"
< row
: string
| Expression ((Projection + Before ORDER BY))
< row
: string
|   SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|     ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 SELECT name FROM events WHERE has(tags, 'x')
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT name FROM events WHERE has(tags, 'x')) SELECT * FROM result LIMIT 100;
< result
< column "name" "String" "string"
< row
: string
| a
> query
| SELECT k, sumMerge(s) AS total FROM agg GROUP BY k ORDER BY k
< result
< column "k" "UInt32" "uint32"
< column "total" "UInt64" "uint64"
> query
| EXPLAIN SELECT k, sumMerge(s) AS total FROM agg GROUP BY k ORDER BY k
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   MergingSorted (Merge sorted streams for ORDER BY)
< row
: string
|     MergeSorting (Merge sorted blocks for ORDER BY)
< row
: string
|       PartialSorting (Sort each block for ORDER BY)
< row
: string
|         Expression (Before ORDER BY)
< row
: string
|           Aggregating
< row
: string
|             Expression (Before GROUP BY)
< row
: string
|               SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|                 ReadFromPreparedSource (Read from NullSource)
> query
| EXPLAIN json = 1, indexes = 1 SELECT k, sumMerge(s) AS total FROM agg GROUP BY k ORDER BY k
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT k, sumMerge(s) AS total FROM agg GROUP BY k ORDER BY k) SELECT * FROM result LIMIT 100;
< result
< column "k" "UInt32" "uint32"
< column "total" "UInt64" "uint64"
> query
| SELECT number FROM numbers(3)
< result
< column "number" "UInt64" "uint64"
< row
: uint64 0
< row
: uint64 1
< row
: uint64 2
> query
| EXPLAIN SELECT number FROM numbers(3)
< result
< column "explain" "String" "string"
< row
: string
| Expression ((Projection + Before ORDER BY))
< row
: string
|   SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|     ReadFromStorage (SystemNumbers)
> query
| EXPLAIN json = 1, indexes = 1 SELECT number FROM numbers(3)
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT number FROM numbers(3)) SELECT * FROM result LIMIT 100;
< result
< column "number" "UInt64" "uint64"
< row
: uint64 0
< row
: uint64 1
< row
: uint64 2
> query
| SELECT id, `nest.k`, pair FROM measures
< result
< column "id" "UInt64" "uint64"
< column "nest.k" "Array(String)" "[]string"
< column "pair" "Tuple(a Int32, b String)" "map[string]interface {}"
< row
: uint64 1
: go []string
| ["k"]
: go map[string]interface {}
| {"a": int32(1), "b": string("p")}
> query
| EXPLAIN SELECT id, `nest.k`, pair FROM measures
< result
< column "explain" "String" "string"
< row
: string
| Expression ((Projection + Before ORDER BY))
< row
: string
|   SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|     ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 SELECT id, `nest.k`, pair FROM measures
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT id, `nest.k`, pair FROM measures) SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< column "nest.k" "Array(String)" "[]string"
< column "pair" "Tuple(a Int32, b String)" "map[string]interface {}"
< row
: uint64 1
: go []string
| ["k"]
: go map[string]interface {}
| {"a": int32(1), "b": string("p")}
> query
| SELECT * FROM joined
< result
< column "id" "UInt64" "uint64"
< column "c" "UInt64" "uint64"
< row
: uint64 1
: uint64 2
> query
| EXPLAIN SELECT * FROM joined
< result
< column "explain" "String" "string"
< row
: string
| Expression ((Projection + Before ORDER BY))
< row
: string
|   SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|     Expression ((Convert VIEW subquery result to VIEW table structure + (Materialize constants after VIEW subquery + Projection)))
< row
: string
|       CreatingSets (Create sets before main query execution)
< row
: string
|         Expression (Before ORDER BY)
< row
: string
|           Join (JOIN)
< row
: string
|             Expression (Before JOIN)
< row
: string
|               SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|                 ReadFromStorage (MergeTree)
< row
: string
|         CreatingSet (Create set for JOIN)
< row
: string
|           Expression ((Projection + Before ORDER BY))
< row
: string
|             SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|               ReadFromStorage (MergeTree)
> query
| EXPLAIN json = 1, indexes = 1 SELECT * FROM joined
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT * FROM joined) SELECT * FROM result LIMIT 100;
< result
< column "id" "UInt64" "uint64"
< column "c" "UInt64" "uint64"
< row
: uint64 1
: uint64 2
> query
| SELECT count() AS n FROM merged
< result
< column "n" "UInt64" "uint64"
< row
: uint64 2
> query
| EXPLAIN SELECT count() AS n FROM merged
< result
< column "explain" "String" "string"
< row
: string
| Expression ((Projection + Before ORDER BY))
< row
: string
|   Aggregating
< row
: string
|     Expression (Before GROUP BY)
< row
: string
|       SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|         ReadFromStorage (Merge)
> query
| EXPLAIN json = 1, indexes = 1 SELECT count() AS n FROM merged
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT count() AS n FROM merged) SELECT * FROM result LIMIT 100;
< result
< column "n" "UInt64" "uint64"
< row
: uint64 2
> query
| SELECT k, c FROM buffered ORDER BY k
< result
< column "k" "UInt32" "uint32"
< column "c" "UInt64" "uint64"
< row
: uint32 3
: uint64 2
> query
| EXPLAIN SELECT k, c FROM buffered ORDER BY k
< result
< column "explain" "String" "string"
< row
: string
| Expression (Projection)
< row
: string
|   FinishSorting
< row
: string
|     Expression (Before ORDER BY)
< row
: string
|       SettingQuotaAndLimits (Set limits and quota after reading from storage)
< row
: string
|         Union (Unite sources from Buffer table)
< row
: string
|           SettingQuotaAndLimits (Lock destination table for Buffer)
< row
: string
|             ReadFromStorage (MergeTree with order)
< row
: string
|           ReadFromPreparedSource (Read from buffers of Buffer table)
> query
| EXPLAIN json = 1, indexes = 1 SELECT k, c FROM buffered ORDER BY k
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting \"json\" for EXPLAIN PLAN query. Supported settings: optimize, actions, description, header"}
> query
| WITH result AS (SELECT k, c FROM buffered ORDER BY k) SELECT * FROM result LIMIT 100;
< result
< column "k" "UInt32" "uint32"
< column "c" "UInt64" "uint64"
< row
: uint32 3
: uint64 2
