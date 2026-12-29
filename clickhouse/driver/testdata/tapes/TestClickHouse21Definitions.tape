-- pin: clickhouse21 yandex/clickhouse-server:21.3.2.5 sha256:2be193e482cccbff87c225e97ddbfa191b2b500bc7f72157a0ae3d85161ce9df 21.3.2.5
-- pin: default clickhouse/clickhouse-server:26.8.38.9 sha256:5d30ac138948b43fd928842be7da1dcd2de712d32ba6c42368ff5009ba2072ff 26.8.38.9

== TestClickHouse21Definitions clickhouse21#1
> query
|
| 		SELECT
| 			short_name,
| 			table,
| 			is_restrictive,
| 			ifNull(select_filter, ''),
| 			apply_to_all,
| 			arraySort(apply_to_list),
| 			arraySort(apply_to_except)
| 		FROM system.row_policies
| 		WHERE database = $1
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21definitions`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21definitions`
< ok 0 -
> exec
| -- The schema TestClickHouse21* hold omni's output to: the forms the sync and
| -- deparse round-trip corpora state (clickhouse/driver/testdata/corpus.sql and
| -- TestDeparseRoundTrip), trimmed to what ClickHouse 21.3 holds, beside a table
| -- of each engine family a definition writes. 21.3 has no table or view
| -- COMMENT, no EPHEMERAL column, no Map, Bool, Int128 or Object type without an
| -- experimental setting, and no projection, so none is here; the rest is what
| -- every release from 21.3 states the same way.
| --
| -- omni_testclickhouse21definitions stands for the database the test created, which the Buffer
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
| CREATE TABLE buffered (k UInt32, c UInt64) ENGINE = Buffer('omni_testclickhouse21definitions', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000);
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
| CREATE VIEW joined AS SELECT e.id, t.c FROM omni_testclickhouse21definitions.events AS e INNER JOIN omni_testclickhouse21definitions.totals AS t ON e.retries = t.k;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY names_dict (id UInt64, name String DEFAULT '')
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21definitions'))
| LAYOUT(FLAT())
| LIFETIME(MIN 0 MAX 300);
< ok 0 -
> exec
|
|
| CREATE TABLE a_names (id UInt64, name String) ENGINE = Dictionary('omni_testclickhouse21definitions.names_dict');
< ok 0 -
> query
| SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() AND NOT match(name, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY name
< result
< column "name" "String" "string"
< column "create_table_query" "String" "string"
< row
: string
| a_names
: string
| CREATE TABLE omni_testclickhouse21definitions.a_names (`id` UInt64, `name` String) ENGINE = Dictionary('omni_testclickhouse21definitions.names_dict')
< row
: string
| a_reads_mv
: string
| CREATE VIEW omni_testclickhouse21definitions.a_reads_mv (`k` UInt32) AS SELECT k FROM omni_testclickhouse21definitions.a_totals_mv
< row
: string
| a_totals_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_totals_mv TO omni_testclickhouse21definitions.totals (`k` UInt32, `c` UInt64) AS SELECT k, count() AS c FROM omni_testclickhouse21definitions.signs GROUP BY k
< row
: string
| agg
: string
| CREATE TABLE omni_testclickhouse21definitions.agg (`k` UInt32, `s` AggregateFunction(sum, UInt64), `u` SimpleAggregateFunction(max, UInt64)) ENGINE = AggregatingMergeTree ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| buffered
: string
| CREATE TABLE omni_testclickhouse21definitions.buffered (`k` UInt32, `c` UInt64) ENGINE = Buffer('omni_testclickhouse21definitions', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000)
< row
: string
| event_names
: string
| CREATE VIEW omni_testclickhouse21definitions.event_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.events WHERE level = 'info'
< row
: string
| events
: string
| CREATE TABLE omni_testclickhouse21definitions.events (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 8192
< row
: string
| joined
: string
| CREATE VIEW omni_testclickhouse21definitions.joined (`id` UInt64, `c` UInt64) AS SELECT e.id, t.c FROM omni_testclickhouse21definitions.events AS e INNER JOIN omni_testclickhouse21definitions.totals AS t ON e.retries = t.k
< row
: string
| logs
: string
| CREATE TABLE omni_testclickhouse21definitions.logs (`at` DateTime, `msg` String) ENGINE = Log
< row
: string
| measures
: string
| CREATE TABLE omni_testclickhouse21definitions.measures (`id` UInt64 CODEC(Delta(8), ZSTD(3)), `day` Date, `version` UInt32, `label` LowCardinality(String), `pair` Tuple(a Int32, b String), `nest.k` Array(String), `nest.v` Array(UInt32), `note` String TTL day + toIntervalDay(1), INDEX label_set label TYPE set(100) GRANULARITY 2, INDEX id_minmax id TYPE minmax GRANULARITY 1) ENGINE = ReplacingMergeTree(version) PARTITION BY toYYYYMM(day) PRIMARY KEY id ORDER BY (id, day) SAMPLE BY id TTL day + toIntervalYear(1) SETTINGS index_granularity = 4096
< row
: string
| merged
: string
| CREATE TABLE omni_testclickhouse21definitions.merged (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2) ENGINE = Merge('omni_testclickhouse21definitions', '^events$')
< row
: string
| names_dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.names_dict (`id` UInt64, `name` String DEFAULT '') PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21definitions')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| odd-name space
: string
| CREATE TABLE omni_testclickhouse21definitions.`odd-name space` (`select` Int32 DEFAULT 0, `note col` Nullable(String)) ENGINE = Memory
< row
: string
| scratch
: string
| CREATE TABLE omni_testclickhouse21definitions.scratch (`k` Int32) ENGINE = ReplacingMergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
< row
: string
| signs
: string
| CREATE TABLE omni_testclickhouse21definitions.signs (`k` UInt32, `sign` Int8) ENGINE = CollapsingMergeTree(sign) ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| totals
: string
| CREATE TABLE omni_testclickhouse21definitions.totals (`k` UInt32, `c` UInt64) ENGINE = SummingMergeTree(c) ORDER BY k SETTINGS index_granularity = 8192
> query
| SELECT table, name, type FROM system.columns WHERE database = currentDatabase() AND NOT match(table, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY table, position
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< row
: string
| a_names
: string
| id
: string
| UInt64
< row
: string
| a_names
: string
| name
: string
| String
< row
: string
| a_reads_mv
: string
| k
: string
| UInt32
< row
: string
| a_totals_mv
: string
| k
: string
| UInt32
< row
: string
| a_totals_mv
: string
| c
: string
| UInt64
< row
: string
| agg
: string
| k
: string
| UInt32
< row
: string
| agg
: string
| s
: string
| AggregateFunction(sum, UInt64)
< row
: string
| agg
: string
| u
: string
| SimpleAggregateFunction(max, UInt64)
< row
: string
| buffered
: string
| k
: string
| UInt32
< row
: string
| buffered
: string
| c
: string
| UInt64
< row
: string
| event_names
: string
| id
: string
| UInt64
< row
: string
| event_names
: string
| name
: string
| String
< row
: string
| events
: string
| id
: string
| UInt64
< row
: string
| events
: string
| name
: string
| String
< row
: string
| events
: string
| at
: string
| DateTime64(3, 'UTC')
< row
: string
| events
: string
| amount
: string
| Nullable(Decimal(12, 2))
< row
: string
| events
: string
| tags
: string
| Array(String)
< row
: string
| events
: string
| fixed
: string
| FixedString(4)
< row
: string
| events
: string
| level
: string
| Enum8('info' = 1, 'warn' = 2)
< row
: string
| events
: string
| seen
: string
| Date
< row
: string
| events
: string
| ref
: string
| UUID
< row
: string
| events
: string
| price
: string
| Decimal(18, 4)
< row
: string
| events
: string
| point
: string
| Tuple(x Float64, y Nullable(Float64))
< row
: string
| events
: string
| matrix
: string
| Array(Array(Nullable(Decimal(9, 3))))
< row
: string
| events
: string
| retries
: string
| UInt32
< row
: string
| events
: string
| label
: string
| String
< row
: string
| events
: string
| doubled
: string
| UInt64
< row
: string
| joined
: string
| id
: string
| UInt64
< row
: string
| joined
: string
| c
: string
| UInt64
< row
: string
| logs
: string
| at
: string
| DateTime
< row
: string
| logs
: string
| msg
: string
| String
< row
: string
| measures
: string
| id
: string
| UInt64
< row
: string
| measures
: string
| day
: string
| Date
< row
: string
| measures
: string
| version
: string
| UInt32
< row
: string
| measures
: string
| label
: string
| LowCardinality(String)
< row
: string
| measures
: string
| pair
: string
| Tuple(a Int32, b String)
< row
: string
| measures
: string
| nest.k
: string
| Array(String)
< row
: string
| measures
: string
| nest.v
: string
| Array(UInt32)
< row
: string
| measures
: string
| note
: string
| String
< row
: string
| merged
: string
| id
: string
| UInt64
< row
: string
| merged
: string
| name
: string
| String
< row
: string
| merged
: string
| at
: string
| DateTime64(3, 'UTC')
< row
: string
| merged
: string
| amount
: string
| Nullable(Decimal(12, 2))
< row
: string
| merged
: string
| tags
: string
| Array(String)
< row
: string
| merged
: string
| fixed
: string
| FixedString(4)
< row
: string
| merged
: string
| level
: string
| Enum8('info' = 1, 'warn' = 2)
< row
: string
| merged
: string
| seen
: string
| Date
< row
: string
| merged
: string
| ref
: string
| UUID
< row
: string
| merged
: string
| price
: string
| Decimal(18, 4)
< row
: string
| merged
: string
| point
: string
| Tuple(x Float64, y Nullable(Float64))
< row
: string
| merged
: string
| matrix
: string
| Array(Array(Nullable(Decimal(9, 3))))
< row
: string
| merged
: string
| retries
: string
| UInt32
< row
: string
| merged
: string
| label
: string
| String
< row
: string
| merged
: string
| doubled
: string
| UInt64
< row
: string
| names_dict
: string
| id
: string
| UInt64
< row
: string
| names_dict
: string
| name
: string
| String
< row
: string
| odd-name space
: string
| select
: string
| Int32
< row
: string
| odd-name space
: string
| note col
: string
| Nullable(String)
< row
: string
| scratch
: string
| k
: string
| Int32
< row
: string
| signs
: string
| k
: string
| UInt32
< row
: string
| signs
: string
| sign
: string
| Int8
< row
: string
| totals
: string
| k
: string
| UInt32
< row
: string
| totals
: string
| c
: string
| UInt64
> query
| SELECT short_name, table, ifNull(select_filter, ''), toString(is_restrictive), toString(apply_to_all), arrayStringConcat(apply_to_list, ','), arrayStringConcat(apply_to_except, ',')
| 		FROM system.row_policies WHERE database = currentDatabase() ORDER BY table, short_name
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "ifNull(select_filter, '')" "String" "string"
< column "toString(is_restrictive)" "String" "string"
< column "toString(apply_to_all)" "String" "string"
< column "arrayStringConcat(apply_to_list, ',')" "String" "string"
< column "arrayStringConcat(apply_to_except, ',')" "String" "string"
> query
|
| 		SELECT
| 			short_name,
| 			table,
| 			is_restrictive,
| 			ifNull(select_filter, ''),
| 			apply_to_all,
| 			arraySort(apply_to_list),
| 			arraySort(apply_to_except)
| 		FROM system.row_policies
| 		WHERE database = $1
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21definitions`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21definitions`
< ok 0 -
> exec
| --
| -- Table structure for `agg`
| --
| CREATE TABLE omni_testclickhouse21definitions.agg
| (
|     `k` UInt32,
|     `s` AggregateFunction(sum, UInt64),
|     `u` SimpleAggregateFunction(max, UInt64)
| )
| ENGINE = AggregatingMergeTree
| ORDER BY k
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `buffered`
| --
| CREATE TABLE omni_testclickhouse21definitions.buffered
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = Buffer('omni_testclickhouse21definitions', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000);
< ok 0 -
> exec
|
|
| --
| -- Table structure for `events`
| --
| CREATE TABLE omni_testclickhouse21definitions.events
| (
|     `id` UInt64,
|     `name` String COMMENT 'the \'event\' name\\v1',
|     `at` DateTime64(3, 'UTC'),
|     `amount` Nullable(Decimal(12, 2)),
|     `tags` Array(String),
|     `fixed` FixedString(4),
|     `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
|     `seen` Date DEFAULT '2026-01-02',
|     `ref` UUID DEFAULT generateUUIDv4(),
|     `price` Decimal(18, 4) DEFAULT 1.5,
|     `point` Tuple(
|         x Float64,
|         y Nullable(Float64)) DEFAULT (0, NULL),
|     `matrix` Array(Array(Nullable(Decimal(9, 3)))),
|     `retries` UInt32 DEFAULT 3,
|     `label` String ALIAS concat(name, '!'),
|     `doubled` UInt64 MATERIALIZED id * 2,
|     INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| PRIMARY KEY id
| ORDER BY (id, name)
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `logs`
| --
| CREATE TABLE omni_testclickhouse21definitions.logs
| (
|     `at` DateTime,
|     `msg` String
| )
| ENGINE = Log;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `measures`
| --
| CREATE TABLE omni_testclickhouse21definitions.measures
| (
|     `id` UInt64 CODEC(Delta(8), ZSTD(3)),
|     `day` Date,
|     `version` UInt32,
|     `label` LowCardinality(String),
|     `pair` Tuple(
|         a Int32,
|         b String),
|     `nest.k` Array(String),
|     `nest.v` Array(UInt32),
|     `note` String TTL day + toIntervalDay(1),
|     INDEX label_set label TYPE set(100) GRANULARITY 2,
|     INDEX id_minmax id TYPE minmax GRANULARITY 1
| )
| ENGINE = ReplacingMergeTree(version)
| PARTITION BY toYYYYMM(day)
| PRIMARY KEY id
| ORDER BY (id, day)
| SAMPLE BY id
| TTL day + toIntervalYear(1)
| SETTINGS index_granularity = 4096;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `merged`
| --
| CREATE TABLE omni_testclickhouse21definitions.merged
| (
|     `id` UInt64,
|     `name` String COMMENT 'the \'event\' name\\v1',
|     `at` DateTime64(3, 'UTC'),
|     `amount` Nullable(Decimal(12, 2)),
|     `tags` Array(String),
|     `fixed` FixedString(4),
|     `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
|     `seen` Date DEFAULT '2026-01-02',
|     `ref` UUID DEFAULT generateUUIDv4(),
|     `price` Decimal(18, 4) DEFAULT 1.5,
|     `point` Tuple(
|         x Float64,
|         y Nullable(Float64)) DEFAULT (0, NULL),
|     `matrix` Array(Array(Nullable(Decimal(9, 3)))),
|     `retries` UInt32 DEFAULT 3,
|     `label` String ALIAS concat(name, '!'),
|     `doubled` UInt64 MATERIALIZED id * 2
| )
| ENGINE = Merge('omni_testclickhouse21definitions', '^events$');
< ok 0 -
> exec
|
|
| --
| -- Table structure for `odd-name space`
| --
| CREATE TABLE omni_testclickhouse21definitions.`odd-name space`
| (
|     `select` Int32 DEFAULT 0,
|     `note col` Nullable(String)
| )
| ENGINE = Memory;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `scratch`
| --
| CREATE TABLE omni_testclickhouse21definitions.scratch
| (
|     `k` Int32
| )
| ENGINE = ReplacingMergeTree
| ORDER BY tuple()
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `signs`
| --
| CREATE TABLE omni_testclickhouse21definitions.signs
| (
|     `k` UInt32,
|     `sign` Int8
| )
| ENGINE = CollapsingMergeTree(sign)
| ORDER BY k
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `totals`
| --
| CREATE TABLE omni_testclickhouse21definitions.totals
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = SummingMergeTree((c))
| ORDER BY k
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `names_dict`
| --
| CREATE DICTIONARY omni_testclickhouse21definitions.names_dict
| (
|     `id` UInt64,
|     `name` String DEFAULT ''
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21definitions'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- View structure for `event_names`
| --
| CREATE VIEW omni_testclickhouse21definitions.event_names
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.events
| WHERE level = 'info';
< ok 0 -
> exec
|
|
| --
| -- View structure for `joined`
| --
| CREATE VIEW omni_testclickhouse21definitions.joined
| (
|     `id` UInt64,
|     `c` UInt64
| )
| AS SELECT
|     e.id,
|     t.c
| FROM omni_testclickhouse21definitions.events AS e
| INNER JOIN omni_testclickhouse21definitions.totals AS t ON e.retries = t.k;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `a_names`
| --
| CREATE TABLE omni_testclickhouse21definitions.a_names
| (
|     `id` UInt64,
|     `name` String
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.names_dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_totals_mv`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_totals_mv TO omni_testclickhouse21definitions.totals
| (
|     `k` UInt32,
|     `c` UInt64
| )
| AS SELECT
|     k,
|     count() AS c
| FROM omni_testclickhouse21definitions.signs
| GROUP BY k;
< ok 0 -
> exec
|
|
| --
| -- View structure for `a_reads_mv`
| --
| CREATE VIEW omni_testclickhouse21definitions.a_reads_mv
| (
|     `k` UInt32
| )
| AS SELECT k
| FROM omni_testclickhouse21definitions.a_totals_mv;
< ok 0 -
> query
| SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() AND NOT match(name, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY name
< result
< column "name" "String" "string"
< column "create_table_query" "String" "string"
< row
: string
| a_names
: string
| CREATE TABLE omni_testclickhouse21definitions.a_names (`id` UInt64, `name` String) ENGINE = Dictionary('omni_testclickhouse21definitions.names_dict')
< row
: string
| a_reads_mv
: string
| CREATE VIEW omni_testclickhouse21definitions.a_reads_mv (`k` UInt32) AS SELECT k FROM omni_testclickhouse21definitions.a_totals_mv
< row
: string
| a_totals_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_totals_mv TO omni_testclickhouse21definitions.totals (`k` UInt32, `c` UInt64) AS SELECT k, count() AS c FROM omni_testclickhouse21definitions.signs GROUP BY k
< row
: string
| agg
: string
| CREATE TABLE omni_testclickhouse21definitions.agg (`k` UInt32, `s` AggregateFunction(sum, UInt64), `u` SimpleAggregateFunction(max, UInt64)) ENGINE = AggregatingMergeTree ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| buffered
: string
| CREATE TABLE omni_testclickhouse21definitions.buffered (`k` UInt32, `c` UInt64) ENGINE = Buffer('omni_testclickhouse21definitions', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000)
< row
: string
| event_names
: string
| CREATE VIEW omni_testclickhouse21definitions.event_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.events WHERE level = 'info'
< row
: string
| events
: string
| CREATE TABLE omni_testclickhouse21definitions.events (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 8192
< row
: string
| joined
: string
| CREATE VIEW omni_testclickhouse21definitions.joined (`id` UInt64, `c` UInt64) AS SELECT e.id, t.c FROM omni_testclickhouse21definitions.events AS e INNER JOIN omni_testclickhouse21definitions.totals AS t ON e.retries = t.k
< row
: string
| logs
: string
| CREATE TABLE omni_testclickhouse21definitions.logs (`at` DateTime, `msg` String) ENGINE = Log
< row
: string
| measures
: string
| CREATE TABLE omni_testclickhouse21definitions.measures (`id` UInt64 CODEC(Delta(8), ZSTD(3)), `day` Date, `version` UInt32, `label` LowCardinality(String), `pair` Tuple(a Int32, b String), `nest.k` Array(String), `nest.v` Array(UInt32), `note` String TTL day + toIntervalDay(1), INDEX label_set label TYPE set(100) GRANULARITY 2, INDEX id_minmax id TYPE minmax GRANULARITY 1) ENGINE = ReplacingMergeTree(version) PARTITION BY toYYYYMM(day) PRIMARY KEY id ORDER BY (id, day) SAMPLE BY id TTL day + toIntervalYear(1) SETTINGS index_granularity = 4096
< row
: string
| merged
: string
| CREATE TABLE omni_testclickhouse21definitions.merged (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2) ENGINE = Merge('omni_testclickhouse21definitions', '^events$')
< row
: string
| names_dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.names_dict (`id` UInt64, `name` String DEFAULT '') PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21definitions')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| odd-name space
: string
| CREATE TABLE omni_testclickhouse21definitions.`odd-name space` (`select` Int32 DEFAULT 0, `note col` Nullable(String)) ENGINE = Memory
< row
: string
| scratch
: string
| CREATE TABLE omni_testclickhouse21definitions.scratch (`k` Int32) ENGINE = ReplacingMergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
< row
: string
| signs
: string
| CREATE TABLE omni_testclickhouse21definitions.signs (`k` UInt32, `sign` Int8) ENGINE = CollapsingMergeTree(sign) ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| totals
: string
| CREATE TABLE omni_testclickhouse21definitions.totals (`k` UInt32, `c` UInt64) ENGINE = SummingMergeTree(c) ORDER BY k SETTINGS index_granularity = 8192
> query
| SELECT table, name, type FROM system.columns WHERE database = currentDatabase() AND NOT match(table, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY table, position
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< row
: string
| a_names
: string
| id
: string
| UInt64
< row
: string
| a_names
: string
| name
: string
| String
< row
: string
| a_reads_mv
: string
| k
: string
| UInt32
< row
: string
| a_totals_mv
: string
| k
: string
| UInt32
< row
: string
| a_totals_mv
: string
| c
: string
| UInt64
< row
: string
| agg
: string
| k
: string
| UInt32
< row
: string
| agg
: string
| s
: string
| AggregateFunction(sum, UInt64)
< row
: string
| agg
: string
| u
: string
| SimpleAggregateFunction(max, UInt64)
< row
: string
| buffered
: string
| k
: string
| UInt32
< row
: string
| buffered
: string
| c
: string
| UInt64
< row
: string
| event_names
: string
| id
: string
| UInt64
< row
: string
| event_names
: string
| name
: string
| String
< row
: string
| events
: string
| id
: string
| UInt64
< row
: string
| events
: string
| name
: string
| String
< row
: string
| events
: string
| at
: string
| DateTime64(3, 'UTC')
< row
: string
| events
: string
| amount
: string
| Nullable(Decimal(12, 2))
< row
: string
| events
: string
| tags
: string
| Array(String)
< row
: string
| events
: string
| fixed
: string
| FixedString(4)
< row
: string
| events
: string
| level
: string
| Enum8('info' = 1, 'warn' = 2)
< row
: string
| events
: string
| seen
: string
| Date
< row
: string
| events
: string
| ref
: string
| UUID
< row
: string
| events
: string
| price
: string
| Decimal(18, 4)
< row
: string
| events
: string
| point
: string
| Tuple(x Float64, y Nullable(Float64))
< row
: string
| events
: string
| matrix
: string
| Array(Array(Nullable(Decimal(9, 3))))
< row
: string
| events
: string
| retries
: string
| UInt32
< row
: string
| events
: string
| label
: string
| String
< row
: string
| events
: string
| doubled
: string
| UInt64
< row
: string
| joined
: string
| id
: string
| UInt64
< row
: string
| joined
: string
| c
: string
| UInt64
< row
: string
| logs
: string
| at
: string
| DateTime
< row
: string
| logs
: string
| msg
: string
| String
< row
: string
| measures
: string
| id
: string
| UInt64
< row
: string
| measures
: string
| day
: string
| Date
< row
: string
| measures
: string
| version
: string
| UInt32
< row
: string
| measures
: string
| label
: string
| LowCardinality(String)
< row
: string
| measures
: string
| pair
: string
| Tuple(a Int32, b String)
< row
: string
| measures
: string
| nest.k
: string
| Array(String)
< row
: string
| measures
: string
| nest.v
: string
| Array(UInt32)
< row
: string
| measures
: string
| note
: string
| String
< row
: string
| merged
: string
| id
: string
| UInt64
< row
: string
| merged
: string
| name
: string
| String
< row
: string
| merged
: string
| at
: string
| DateTime64(3, 'UTC')
< row
: string
| merged
: string
| amount
: string
| Nullable(Decimal(12, 2))
< row
: string
| merged
: string
| tags
: string
| Array(String)
< row
: string
| merged
: string
| fixed
: string
| FixedString(4)
< row
: string
| merged
: string
| level
: string
| Enum8('info' = 1, 'warn' = 2)
< row
: string
| merged
: string
| seen
: string
| Date
< row
: string
| merged
: string
| ref
: string
| UUID
< row
: string
| merged
: string
| price
: string
| Decimal(18, 4)
< row
: string
| merged
: string
| point
: string
| Tuple(x Float64, y Nullable(Float64))
< row
: string
| merged
: string
| matrix
: string
| Array(Array(Nullable(Decimal(9, 3))))
< row
: string
| merged
: string
| retries
: string
| UInt32
< row
: string
| merged
: string
| label
: string
| String
< row
: string
| merged
: string
| doubled
: string
| UInt64
< row
: string
| names_dict
: string
| id
: string
| UInt64
< row
: string
| names_dict
: string
| name
: string
| String
< row
: string
| odd-name space
: string
| select
: string
| Int32
< row
: string
| odd-name space
: string
| note col
: string
| Nullable(String)
< row
: string
| scratch
: string
| k
: string
| Int32
< row
: string
| signs
: string
| k
: string
| UInt32
< row
: string
| signs
: string
| sign
: string
| Int8
< row
: string
| totals
: string
| k
: string
| UInt32
< row
: string
| totals
: string
| c
: string
| UInt64
> query
| SELECT short_name, table, ifNull(select_filter, ''), toString(is_restrictive), toString(apply_to_all), arrayStringConcat(apply_to_list, ','), arrayStringConcat(apply_to_except, ',')
| 		FROM system.row_policies WHERE database = currentDatabase() ORDER BY table, short_name
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "ifNull(select_filter, '')" "String" "string"
< column "toString(is_restrictive)" "String" "string"
< column "toString(apply_to_all)" "String" "string"
< column "arrayStringConcat(apply_to_list, ',')" "String" "string"
< column "arrayStringConcat(apply_to_except, ',')" "String" "string"
> query
|
| 		SELECT
| 			short_name,
| 			table,
| 			is_restrictive,
| 			ifNull(select_filter, ''),
| 			apply_to_all,
| 			arraySort(apply_to_list),
| 			arraySort(apply_to_except)
| 		FROM system.row_policies
| 		WHERE database = $1
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21definitions`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21definitions`
< ok 0 -
> exec
|
| --
| -- Table structure for `agg`
| --
| CREATE TABLE omni_testclickhouse21definitions.agg
| (
|     `k` UInt32,
|     `s` AggregateFunction(sum, UInt64),
|     `u` SimpleAggregateFunction(max, UInt64)
| )
| ENGINE = AggregatingMergeTree
| ORDER BY k
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `buffered`
| --
| CREATE TABLE omni_testclickhouse21definitions.buffered
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = Buffer('omni_testclickhouse21definitions', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000);
< ok 0 -
> exec
|
|
| --
| -- Table structure for `events`
| --
| CREATE TABLE omni_testclickhouse21definitions.events
| (
|     `id` UInt64,
|     `name` String COMMENT 'the \'event\' name\\v1',
|     `at` DateTime64(3, 'UTC'),
|     `amount` Nullable(Decimal(12, 2)),
|     `tags` Array(String),
|     `fixed` FixedString(4),
|     `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
|     `seen` Date DEFAULT '2026-01-02',
|     `ref` UUID DEFAULT generateUUIDv4(),
|     `price` Decimal(18, 4) DEFAULT 1.5,
|     `point` Tuple(
|         x Float64,
|         y Nullable(Float64)) DEFAULT (0, NULL),
|     `matrix` Array(Array(Nullable(Decimal(9, 3)))),
|     `retries` UInt32 DEFAULT 3,
|     `label` String ALIAS concat(name, '!'),
|     `doubled` UInt64 MATERIALIZED id * 2,
|     INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| PRIMARY KEY id
| ORDER BY (id, name)
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `logs`
| --
| CREATE TABLE omni_testclickhouse21definitions.logs
| (
|     `at` DateTime,
|     `msg` String
| )
| ENGINE = Log;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `measures`
| --
| CREATE TABLE omni_testclickhouse21definitions.measures
| (
|     `id` UInt64 CODEC(Delta(8), ZSTD(3)),
|     `day` Date,
|     `version` UInt32,
|     `label` LowCardinality(String),
|     `pair` Tuple(
|         a Int32,
|         b String),
|     `nest.k` Array(String),
|     `nest.v` Array(UInt32),
|     `note` String TTL day + toIntervalDay(1),
|     INDEX label_set label TYPE set(100) GRANULARITY 2,
|     INDEX id_minmax id TYPE minmax GRANULARITY 1
| )
| ENGINE = ReplacingMergeTree(version)
| PARTITION BY toYYYYMM(day)
| PRIMARY KEY id
| ORDER BY (id, day)
| SAMPLE BY id
| TTL day + toIntervalYear(1)
| SETTINGS index_granularity = 4096;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `merged`
| --
| CREATE TABLE omni_testclickhouse21definitions.merged
| (
|     `id` UInt64,
|     `name` String COMMENT 'the \'event\' name\\v1',
|     `at` DateTime64(3, 'UTC'),
|     `amount` Nullable(Decimal(12, 2)),
|     `tags` Array(String),
|     `fixed` FixedString(4),
|     `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
|     `seen` Date DEFAULT '2026-01-02',
|     `ref` UUID DEFAULT generateUUIDv4(),
|     `price` Decimal(18, 4) DEFAULT 1.5,
|     `point` Tuple(
|         x Float64,
|         y Nullable(Float64)) DEFAULT (0, NULL),
|     `matrix` Array(Array(Nullable(Decimal(9, 3)))),
|     `retries` UInt32 DEFAULT 3,
|     `label` String ALIAS concat(name, '!'),
|     `doubled` UInt64 MATERIALIZED id * 2
| )
| ENGINE = Merge('omni_testclickhouse21definitions', '^events$');
< ok 0 -
> exec
|
|
| --
| -- Table structure for `odd-name space`
| --
| CREATE TABLE omni_testclickhouse21definitions.`odd-name space`
| (
|     `select` Int32 DEFAULT 0,
|     `note col` Nullable(String)
| )
| ENGINE = Memory;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `scratch`
| --
| CREATE TABLE omni_testclickhouse21definitions.scratch
| (
|     `k` Int32
| )
| ENGINE = ReplacingMergeTree
| ORDER BY tuple()
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `signs`
| --
| CREATE TABLE omni_testclickhouse21definitions.signs
| (
|     `k` UInt32,
|     `sign` Int8
| )
| ENGINE = CollapsingMergeTree(sign)
| ORDER BY k
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `totals`
| --
| CREATE TABLE omni_testclickhouse21definitions.totals
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = SummingMergeTree((c))
| ORDER BY k
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `names_dict`
| --
| CREATE DICTIONARY omni_testclickhouse21definitions.names_dict
| (
|     `id` UInt64,
|     `name` String DEFAULT ''
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21definitions'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- View structure for `event_names`
| --
| CREATE VIEW omni_testclickhouse21definitions.event_names
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.events
| WHERE level = 'info';
< ok 0 -
> exec
|
|
| --
| -- View structure for `joined`
| --
| CREATE VIEW omni_testclickhouse21definitions.joined
| (
|     `id` UInt64,
|     `c` UInt64
| )
| AS SELECT
|     e.id,
|     t.c
| FROM omni_testclickhouse21definitions.events AS e
| INNER JOIN omni_testclickhouse21definitions.totals AS t ON e.retries = t.k;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `a_names`
| --
| CREATE TABLE omni_testclickhouse21definitions.a_names
| (
|     `id` UInt64,
|     `name` String
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.names_dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_totals_mv`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_totals_mv TO omni_testclickhouse21definitions.totals
| (
|     `k` UInt32,
|     `c` UInt64
| )
| AS SELECT
|     k,
|     count() AS c
| FROM omni_testclickhouse21definitions.signs
| GROUP BY k;
< ok 0 -
> exec
|
|
| --
| -- View structure for `a_reads_mv`
| --
| CREATE VIEW omni_testclickhouse21definitions.a_reads_mv
| (
|     `k` UInt32
| )
| AS SELECT k
| FROM omni_testclickhouse21definitions.a_totals_mv;
< ok 0 -
> query
| SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() AND NOT match(name, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY name
< result
< column "name" "String" "string"
< column "create_table_query" "String" "string"
< row
: string
| a_names
: string
| CREATE TABLE omni_testclickhouse21definitions.a_names (`id` UInt64, `name` String) ENGINE = Dictionary('omni_testclickhouse21definitions.names_dict')
< row
: string
| a_reads_mv
: string
| CREATE VIEW omni_testclickhouse21definitions.a_reads_mv (`k` UInt32) AS SELECT k FROM omni_testclickhouse21definitions.a_totals_mv
< row
: string
| a_totals_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_totals_mv TO omni_testclickhouse21definitions.totals (`k` UInt32, `c` UInt64) AS SELECT k, count() AS c FROM omni_testclickhouse21definitions.signs GROUP BY k
< row
: string
| agg
: string
| CREATE TABLE omni_testclickhouse21definitions.agg (`k` UInt32, `s` AggregateFunction(sum, UInt64), `u` SimpleAggregateFunction(max, UInt64)) ENGINE = AggregatingMergeTree ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| buffered
: string
| CREATE TABLE omni_testclickhouse21definitions.buffered (`k` UInt32, `c` UInt64) ENGINE = Buffer('omni_testclickhouse21definitions', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000)
< row
: string
| event_names
: string
| CREATE VIEW omni_testclickhouse21definitions.event_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.events WHERE level = 'info'
< row
: string
| events
: string
| CREATE TABLE omni_testclickhouse21definitions.events (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 8192
< row
: string
| joined
: string
| CREATE VIEW omni_testclickhouse21definitions.joined (`id` UInt64, `c` UInt64) AS SELECT e.id, t.c FROM omni_testclickhouse21definitions.events AS e INNER JOIN omni_testclickhouse21definitions.totals AS t ON e.retries = t.k
< row
: string
| logs
: string
| CREATE TABLE omni_testclickhouse21definitions.logs (`at` DateTime, `msg` String) ENGINE = Log
< row
: string
| measures
: string
| CREATE TABLE omni_testclickhouse21definitions.measures (`id` UInt64 CODEC(Delta(8), ZSTD(3)), `day` Date, `version` UInt32, `label` LowCardinality(String), `pair` Tuple(a Int32, b String), `nest.k` Array(String), `nest.v` Array(UInt32), `note` String TTL day + toIntervalDay(1), INDEX label_set label TYPE set(100) GRANULARITY 2, INDEX id_minmax id TYPE minmax GRANULARITY 1) ENGINE = ReplacingMergeTree(version) PARTITION BY toYYYYMM(day) PRIMARY KEY id ORDER BY (id, day) SAMPLE BY id TTL day + toIntervalYear(1) SETTINGS index_granularity = 4096
< row
: string
| merged
: string
| CREATE TABLE omni_testclickhouse21definitions.merged (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2) ENGINE = Merge('omni_testclickhouse21definitions', '^events$')
< row
: string
| names_dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.names_dict (`id` UInt64, `name` String DEFAULT '') PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21definitions')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| odd-name space
: string
| CREATE TABLE omni_testclickhouse21definitions.`odd-name space` (`select` Int32 DEFAULT 0, `note col` Nullable(String)) ENGINE = Memory
< row
: string
| scratch
: string
| CREATE TABLE omni_testclickhouse21definitions.scratch (`k` Int32) ENGINE = ReplacingMergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
< row
: string
| signs
: string
| CREATE TABLE omni_testclickhouse21definitions.signs (`k` UInt32, `sign` Int8) ENGINE = CollapsingMergeTree(sign) ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| totals
: string
| CREATE TABLE omni_testclickhouse21definitions.totals (`k` UInt32, `c` UInt64) ENGINE = SummingMergeTree(c) ORDER BY k SETTINGS index_granularity = 8192
> query
| SELECT table, name, type FROM system.columns WHERE database = currentDatabase() AND NOT match(table, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY table, position
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< row
: string
| a_names
: string
| id
: string
| UInt64
< row
: string
| a_names
: string
| name
: string
| String
< row
: string
| a_reads_mv
: string
| k
: string
| UInt32
< row
: string
| a_totals_mv
: string
| k
: string
| UInt32
< row
: string
| a_totals_mv
: string
| c
: string
| UInt64
< row
: string
| agg
: string
| k
: string
| UInt32
< row
: string
| agg
: string
| s
: string
| AggregateFunction(sum, UInt64)
< row
: string
| agg
: string
| u
: string
| SimpleAggregateFunction(max, UInt64)
< row
: string
| buffered
: string
| k
: string
| UInt32
< row
: string
| buffered
: string
| c
: string
| UInt64
< row
: string
| event_names
: string
| id
: string
| UInt64
< row
: string
| event_names
: string
| name
: string
| String
< row
: string
| events
: string
| id
: string
| UInt64
< row
: string
| events
: string
| name
: string
| String
< row
: string
| events
: string
| at
: string
| DateTime64(3, 'UTC')
< row
: string
| events
: string
| amount
: string
| Nullable(Decimal(12, 2))
< row
: string
| events
: string
| tags
: string
| Array(String)
< row
: string
| events
: string
| fixed
: string
| FixedString(4)
< row
: string
| events
: string
| level
: string
| Enum8('info' = 1, 'warn' = 2)
< row
: string
| events
: string
| seen
: string
| Date
< row
: string
| events
: string
| ref
: string
| UUID
< row
: string
| events
: string
| price
: string
| Decimal(18, 4)
< row
: string
| events
: string
| point
: string
| Tuple(x Float64, y Nullable(Float64))
< row
: string
| events
: string
| matrix
: string
| Array(Array(Nullable(Decimal(9, 3))))
< row
: string
| events
: string
| retries
: string
| UInt32
< row
: string
| events
: string
| label
: string
| String
< row
: string
| events
: string
| doubled
: string
| UInt64
< row
: string
| joined
: string
| id
: string
| UInt64
< row
: string
| joined
: string
| c
: string
| UInt64
< row
: string
| logs
: string
| at
: string
| DateTime
< row
: string
| logs
: string
| msg
: string
| String
< row
: string
| measures
: string
| id
: string
| UInt64
< row
: string
| measures
: string
| day
: string
| Date
< row
: string
| measures
: string
| version
: string
| UInt32
< row
: string
| measures
: string
| label
: string
| LowCardinality(String)
< row
: string
| measures
: string
| pair
: string
| Tuple(a Int32, b String)
< row
: string
| measures
: string
| nest.k
: string
| Array(String)
< row
: string
| measures
: string
| nest.v
: string
| Array(UInt32)
< row
: string
| measures
: string
| note
: string
| String
< row
: string
| merged
: string
| id
: string
| UInt64
< row
: string
| merged
: string
| name
: string
| String
< row
: string
| merged
: string
| at
: string
| DateTime64(3, 'UTC')
< row
: string
| merged
: string
| amount
: string
| Nullable(Decimal(12, 2))
< row
: string
| merged
: string
| tags
: string
| Array(String)
< row
: string
| merged
: string
| fixed
: string
| FixedString(4)
< row
: string
| merged
: string
| level
: string
| Enum8('info' = 1, 'warn' = 2)
< row
: string
| merged
: string
| seen
: string
| Date
< row
: string
| merged
: string
| ref
: string
| UUID
< row
: string
| merged
: string
| price
: string
| Decimal(18, 4)
< row
: string
| merged
: string
| point
: string
| Tuple(x Float64, y Nullable(Float64))
< row
: string
| merged
: string
| matrix
: string
| Array(Array(Nullable(Decimal(9, 3))))
< row
: string
| merged
: string
| retries
: string
| UInt32
< row
: string
| merged
: string
| label
: string
| String
< row
: string
| merged
: string
| doubled
: string
| UInt64
< row
: string
| names_dict
: string
| id
: string
| UInt64
< row
: string
| names_dict
: string
| name
: string
| String
< row
: string
| odd-name space
: string
| select
: string
| Int32
< row
: string
| odd-name space
: string
| note col
: string
| Nullable(String)
< row
: string
| scratch
: string
| k
: string
| Int32
< row
: string
| signs
: string
| k
: string
| UInt32
< row
: string
| signs
: string
| sign
: string
| Int8
< row
: string
| totals
: string
| k
: string
| UInt32
< row
: string
| totals
: string
| c
: string
| UInt64
> query
| SELECT short_name, table, ifNull(select_filter, ''), toString(is_restrictive), toString(apply_to_all), arrayStringConcat(apply_to_list, ','), arrayStringConcat(apply_to_except, ',')
| 		FROM system.row_policies WHERE database = currentDatabase() ORDER BY table, short_name
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "ifNull(select_filter, '')" "String" "string"
< column "toString(is_restrictive)" "String" "string"
< column "toString(apply_to_all)" "String" "string"
< column "arrayStringConcat(apply_to_list, ',')" "String" "string"
< column "arrayStringConcat(apply_to_except, ',')" "String" "string"
> query
|
| 		SELECT
| 			short_name,
| 			table,
| 			is_restrictive,
| 			ifNull(select_filter, ''),
| 			apply_to_all,
| 			arraySort(apply_to_list),
| 			arraySort(apply_to_except)
| 		FROM system.row_policies
| 		WHERE database = $1
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21definitions`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21definitions`
< ok 0 -
> exec
| --
| -- Table structure for `agg`
| --
| CREATE TABLE `agg` (
|   `k` UInt32,
|   `s` AggregateFunction(sum, UInt64),
|   `u` SimpleAggregateFunction(max, UInt64)
| )
| ENGINE = AggregatingMergeTree
| ORDER BY k
| PRIMARY KEY k;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `buffered`
| --
| CREATE TABLE omni_testclickhouse21definitions.buffered
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = Buffer('omni_testclickhouse21definitions', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000);
< ok 0 -
> exec
|
|
| --
| -- Table structure for `events`
| --
| CREATE TABLE `events` (
|   `id` UInt64,
|   `name` String COMMENT 'the \'event\' name\\v1',
|   `at` DateTime64(3, 'UTC'),
|   `amount` Nullable(Decimal(12, 2)) DEFAULT NULL,
|   `tags` Array(String),
|   `fixed` FixedString(4),
|   `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
|   `seen` Date DEFAULT '2026-01-02',
|   `ref` UUID DEFAULT generateUUIDv4(),
|   `price` Decimal(18, 4) DEFAULT 1.5,
|   `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL),
|   `matrix` Array(Array(Nullable(Decimal(9, 3)))),
|   `retries` UInt32 DEFAULT 3,
|   `label` String DEFAULT concat(name, '!'),
|   `doubled` UInt64 DEFAULT id * 2,
|   INDEX `name_bloom` name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| ORDER BY (id, name)
| PRIMARY KEY id;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `logs`
| --
| CREATE TABLE `logs` (
|   `at` DateTime,
|   `msg` String
| )
| ENGINE = Log;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `measures`
| --
| CREATE TABLE `measures` (
|   `id` UInt64,
|   `day` Date,
|   `version` UInt32,
|   `label` LowCardinality(String),
|   `pair` Tuple(a Int32, b String),
|   `nest.k` Array(String),
|   `nest.v` Array(UInt32),
|   `note` String,
|   INDEX `id_minmax` id TYPE minmax GRANULARITY 1,
|   INDEX `label_set` label TYPE set GRANULARITY 2
| )
| ENGINE = ReplacingMergeTree
| ORDER BY (id, day)
| PRIMARY KEY id;
< error
| {"code":80,"name":"DB::Exception","message":"Set index must have exactly one argument."}
> exec
|
|
| --
| -- Table structure for `merged`
| --
| CREATE TABLE omni_testclickhouse21definitions.merged
| (
|     `id` UInt64,
|     `name` String COMMENT 'the \'event\' name\\v1',
|     `at` DateTime64(3, 'UTC'),
|     `amount` Nullable(Decimal(12, 2)),
|     `tags` Array(String),
|     `fixed` FixedString(4),
|     `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
|     `seen` Date DEFAULT '2026-01-02',
|     `ref` UUID DEFAULT generateUUIDv4(),
|     `price` Decimal(18, 4) DEFAULT 1.5,
|     `point` Tuple(
|         x Float64,
|         y Nullable(Float64)) DEFAULT (0, NULL),
|     `matrix` Array(Array(Nullable(Decimal(9, 3)))),
|     `retries` UInt32 DEFAULT 3,
|     `label` String ALIAS concat(name, '!'),
|     `doubled` UInt64 MATERIALIZED id * 2
| )
| ENGINE = Merge('omni_testclickhouse21definitions', '^events$');
< ok 0 -
> exec
|
|
| --
| -- Table structure for `odd-name space`
| --
| CREATE TABLE `odd-name space` (
|   `select` Int32 DEFAULT 0,
|   `note col` Nullable(String) DEFAULT NULL
| )
| ENGINE = Memory;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `scratch`
| --
| CREATE TABLE `scratch` (
|   `k` Int32
| )
| ENGINE = ReplacingMergeTree
| ORDER BY tuple();
< ok 0 -
> exec
|
|
| --
| -- Table structure for `signs`
| --
| CREATE TABLE omni_testclickhouse21definitions.signs
| (
|     `k` UInt32,
|     `sign` Int8
| )
| ENGINE = CollapsingMergeTree(sign)
| ORDER BY k
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `totals`
| --
| CREATE TABLE `totals` (
|   `k` UInt32,
|   `c` UInt64
| )
| ENGINE = SummingMergeTree
| ORDER BY k
| PRIMARY KEY k;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `names_dict`
| --
| CREATE DICTIONARY omni_testclickhouse21definitions.names_dict
| (
|     `id` UInt64,
|     `name` String DEFAULT ''
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21definitions'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- View structure for `event_names`
| --
| CREATE OR REPLACE VIEW `event_names` AS SELECT id, name FROM events WHERE level = 'info';
< ok 0 -
> exec
|
|
| --
| -- View structure for `joined`
| --
| CREATE OR REPLACE VIEW `joined` AS SELECT e.id, t.c FROM omni_testclickhouse21definitions.events AS e INNER JOIN omni_testclickhouse21definitions.totals AS t ON e.retries = t.k;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `a_names`
| --
| CREATE TABLE omni_testclickhouse21definitions.a_names
| (
|     `id` UInt64,
|     `name` String
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.names_dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_totals_mv`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_totals_mv TO omni_testclickhouse21definitions.totals
| (
|     `k` UInt32,
|     `c` UInt64
| )
| AS SELECT
|     k,
|     count() AS c
| FROM omni_testclickhouse21definitions.signs
| GROUP BY k;
< ok 0 -
> exec
|
|
| --
| -- View structure for `a_reads_mv`
| --
| CREATE OR REPLACE VIEW `a_reads_mv` AS SELECT k FROM a_totals_mv;
< ok 0 -
> query
| SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() AND NOT match(name, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY name
< result
< column "name" "String" "string"
< column "create_table_query" "String" "string"
< row
: string
| a_names
: string
| CREATE TABLE omni_testclickhouse21definitions.a_names (`id` UInt64, `name` String) ENGINE = Dictionary('omni_testclickhouse21definitions.names_dict')
< row
: string
| a_reads_mv
: string
| CREATE VIEW omni_testclickhouse21definitions.a_reads_mv (`k` UInt32) AS SELECT k FROM omni_testclickhouse21definitions.a_totals_mv
< row
: string
| a_totals_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_totals_mv TO omni_testclickhouse21definitions.totals (`k` UInt32, `c` UInt64) AS SELECT k, count() AS c FROM omni_testclickhouse21definitions.signs GROUP BY k
< row
: string
| agg
: string
| CREATE TABLE omni_testclickhouse21definitions.agg (`k` UInt32, `s` AggregateFunction(sum, UInt64), `u` SimpleAggregateFunction(max, UInt64)) ENGINE = AggregatingMergeTree PRIMARY KEY k ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| buffered
: string
| CREATE TABLE omni_testclickhouse21definitions.buffered (`k` UInt32, `c` UInt64) ENGINE = Buffer('omni_testclickhouse21definitions', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000)
< row
: string
| event_names
: string
| CREATE VIEW omni_testclickhouse21definitions.event_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.events WHERE level = 'info'
< row
: string
| events
: string
| CREATE TABLE omni_testclickhouse21definitions.events (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)) DEFAULT NULL, `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String DEFAULT concat(name, '!'), `doubled` UInt64 DEFAULT id * 2, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 8192
< row
: string
| joined
: string
| CREATE VIEW omni_testclickhouse21definitions.joined (`id` UInt64, `c` UInt64) AS SELECT e.id, t.c FROM omni_testclickhouse21definitions.events AS e INNER JOIN omni_testclickhouse21definitions.totals AS t ON e.retries = t.k
< row
: string
| logs
: string
| CREATE TABLE omni_testclickhouse21definitions.logs (`at` DateTime, `msg` String) ENGINE = Log
< row
: string
| merged
: string
| CREATE TABLE omni_testclickhouse21definitions.merged (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2) ENGINE = Merge('omni_testclickhouse21definitions', '^events$')
< row
: string
| names_dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.names_dict (`id` UInt64, `name` String DEFAULT '') PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21definitions')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| odd-name space
: string
| CREATE TABLE omni_testclickhouse21definitions.`odd-name space` (`select` Int32 DEFAULT 0, `note col` Nullable(String) DEFAULT NULL) ENGINE = Memory
< row
: string
| scratch
: string
| CREATE TABLE omni_testclickhouse21definitions.scratch (`k` Int32) ENGINE = ReplacingMergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
< row
: string
| signs
: string
| CREATE TABLE omni_testclickhouse21definitions.signs (`k` UInt32, `sign` Int8) ENGINE = CollapsingMergeTree(sign) ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| totals
: string
| CREATE TABLE omni_testclickhouse21definitions.totals (`k` UInt32, `c` UInt64) ENGINE = SummingMergeTree PRIMARY KEY k ORDER BY k SETTINGS index_granularity = 8192
> query
| SELECT table, name, type FROM system.columns WHERE database = currentDatabase() AND NOT match(table, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY table, position
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< row
: string
| a_names
: string
| id
: string
| UInt64
< row
: string
| a_names
: string
| name
: string
| String
< row
: string
| a_reads_mv
: string
| k
: string
| UInt32
< row
: string
| a_totals_mv
: string
| k
: string
| UInt32
< row
: string
| a_totals_mv
: string
| c
: string
| UInt64
< row
: string
| agg
: string
| k
: string
| UInt32
< row
: string
| agg
: string
| s
: string
| AggregateFunction(sum, UInt64)
< row
: string
| agg
: string
| u
: string
| SimpleAggregateFunction(max, UInt64)
< row
: string
| buffered
: string
| k
: string
| UInt32
< row
: string
| buffered
: string
| c
: string
| UInt64
< row
: string
| event_names
: string
| id
: string
| UInt64
< row
: string
| event_names
: string
| name
: string
| String
< row
: string
| events
: string
| id
: string
| UInt64
< row
: string
| events
: string
| name
: string
| String
< row
: string
| events
: string
| at
: string
| DateTime64(3, 'UTC')
< row
: string
| events
: string
| amount
: string
| Nullable(Decimal(12, 2))
< row
: string
| events
: string
| tags
: string
| Array(String)
< row
: string
| events
: string
| fixed
: string
| FixedString(4)
< row
: string
| events
: string
| level
: string
| Enum8('info' = 1, 'warn' = 2)
< row
: string
| events
: string
| seen
: string
| Date
< row
: string
| events
: string
| ref
: string
| UUID
< row
: string
| events
: string
| price
: string
| Decimal(18, 4)
< row
: string
| events
: string
| point
: string
| Tuple(x Float64, y Nullable(Float64))
< row
: string
| events
: string
| matrix
: string
| Array(Array(Nullable(Decimal(9, 3))))
< row
: string
| events
: string
| retries
: string
| UInt32
< row
: string
| events
: string
| label
: string
| String
< row
: string
| events
: string
| doubled
: string
| UInt64
< row
: string
| joined
: string
| id
: string
| UInt64
< row
: string
| joined
: string
| c
: string
| UInt64
< row
: string
| logs
: string
| at
: string
| DateTime
< row
: string
| logs
: string
| msg
: string
| String
< row
: string
| merged
: string
| id
: string
| UInt64
< row
: string
| merged
: string
| name
: string
| String
< row
: string
| merged
: string
| at
: string
| DateTime64(3, 'UTC')
< row
: string
| merged
: string
| amount
: string
| Nullable(Decimal(12, 2))
< row
: string
| merged
: string
| tags
: string
| Array(String)
< row
: string
| merged
: string
| fixed
: string
| FixedString(4)
< row
: string
| merged
: string
| level
: string
| Enum8('info' = 1, 'warn' = 2)
< row
: string
| merged
: string
| seen
: string
| Date
< row
: string
| merged
: string
| ref
: string
| UUID
< row
: string
| merged
: string
| price
: string
| Decimal(18, 4)
< row
: string
| merged
: string
| point
: string
| Tuple(x Float64, y Nullable(Float64))
< row
: string
| merged
: string
| matrix
: string
| Array(Array(Nullable(Decimal(9, 3))))
< row
: string
| merged
: string
| retries
: string
| UInt32
< row
: string
| merged
: string
| label
: string
| String
< row
: string
| merged
: string
| doubled
: string
| UInt64
< row
: string
| names_dict
: string
| id
: string
| UInt64
< row
: string
| names_dict
: string
| name
: string
| String
< row
: string
| odd-name space
: string
| select
: string
| Int32
< row
: string
| odd-name space
: string
| note col
: string
| Nullable(String)
< row
: string
| scratch
: string
| k
: string
| Int32
< row
: string
| signs
: string
| k
: string
| UInt32
< row
: string
| signs
: string
| sign
: string
| Int8
< row
: string
| totals
: string
| k
: string
| UInt32
< row
: string
| totals
: string
| c
: string
| UInt64
> query
| SELECT short_name, table, ifNull(select_filter, ''), toString(is_restrictive), toString(apply_to_all), arrayStringConcat(apply_to_list, ','), arrayStringConcat(apply_to_except, ',')
| 		FROM system.row_policies WHERE database = currentDatabase() ORDER BY table, short_name
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "ifNull(select_filter, '')" "String" "string"
< column "toString(is_restrictive)" "String" "string"
< column "toString(apply_to_all)" "String" "string"
< column "arrayStringConcat(apply_to_list, ',')" "String" "string"
< column "arrayStringConcat(apply_to_except, ',')" "String" "string"
> query
|
| 		SELECT
| 			short_name,
| 			table,
| 			is_restrictive,
| 			ifNull(select_filter, ''),
| 			apply_to_all,
| 			arraySort(apply_to_list),
| 			arraySort(apply_to_except)
| 		FROM system.row_policies
| 		WHERE database = $1
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21definitions`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21definitions`
< ok 0 -
> exec
| -- The dump corpus (clickhouse/driver/testdata/dump/corpus.sql) trimmed to what
| -- ClickHouse 21.3 holds, which TestClickHouse21* hold omni's output to. 21.3
| -- has no table COMMENT, no row policy on a whole database (ON db.*), no
| -- dictionary without an attribute beside its key, and no dictionary source
| -- QUERY, so the source has no comment, each dictionary has a name attribute,
| -- and the query-sourced dictionary and the table that loads it are left out. A
| -- materialized view's query there resolves no table alias, so z_src_mv reads
| -- src by its name. The materialized view with its own engine is left out too:
| -- its inner table's name is a fresh UUID, which no recording can replay.
| --
| -- omni_testclickhouse21definitions stands for the database the test created, which the dictionary's
| -- source, the materialized view's literal and a row policy name.
| CREATE TABLE src (
|   id UInt64,
|   name String,
|   INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| ORDER BY (id, name)
| PRIMARY KEY id
| SETTINGS index_granularity = 4096;
< ok 0 -
> exec
|
|
| CREATE TABLE target (
|   id UInt64,
|   name String
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| CREATE TABLE `odd-name` (
|   id UInt64
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| CREATE TABLE `.events` (
|   id UInt64
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| -- A name the internal-table pattern must not take for one: its underscores are
| -- what a LIKE pattern would read as wildcards.
| CREATE TABLE `.innerXid.events` (
|   id UInt64
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| CREATE TABLE `line
| break` (
|   id UInt64
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY dict (
|   id UInt64,
|   name String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'src'))
| LAYOUT(FLAT())
| LIFETIME(300);
< ok 0 -
> exec
|
|
| -- A dictionary whose source is a view, and a table that loads it: creating the
| -- table queries the view, so both follow the views.
| CREATE VIEW v_source AS SELECT id, name FROM src;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY view_dict (
|   id UInt64,
|   name String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'v_source'))
| LAYOUT(FLAT())
| LIFETIME(300);
< ok 0 -
> exec
|
|
| CREATE TABLE view_dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.view_dict');
< ok 0 -
> exec
|
|
| CREATE TABLE dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.dict');
< ok 0 -
> exec
|
|
| -- A dictionary whose source is a materialized view, and a table that loads it
| -- under a name that sorts first: creating the table queries the view, so it
| -- follows the view.
| CREATE MATERIALIZED VIEW z_src_mv TO target AS SELECT id, 'm' AS name FROM src;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY mv_dict (
|   id UInt64,
|   name String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'z_src_mv'))
| LAYOUT(FLAT())
| LIFETIME(300);
< ok 0 -
> exec
|
|
| CREATE TABLE a_mv_dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.mv_dict');
< ok 0 -
> exec
|
|
| CREATE VIEW v_names AS SELECT id, name FROM src;
< ok 0 -
> exec
|
|
| -- A view states its columns, which ClickHouse creates without resolving its
| -- query, so this one replays before the view it reads.
| CREATE VIEW a_first AS SELECT id FROM v_names;
< ok 0 -
> exec
|
|
| CREATE MATERIALIZED VIEW mv_base TO target AS SELECT id, 'omni_testclickhouse21definitions.a_top' AS name FROM src;
< ok 0 -
> exec
|
|
|
| -- An ordinary view reads mv_base, and a materialized view reads that view: a
| -- materialized view resolves its source when it is created, through the view, so
| -- the dump has to write mv_base first whatever the names say. The literal above
| -- names a_top and is not a read.
| CREATE VIEW v_bridge AS SELECT id, name FROM mv_base;
< ok 0 -
> exec
|
|
| CREATE MATERIALIZED VIEW a_top TO target AS SELECT id, name FROM v_bridge;
< ok 0 -
> exec
|
|
| -- A materialized view whose name holds a line break, and one that reads it under
| -- a name that sorts first: the reference the dump looks for is the rendering
| -- ClickHouse writes, with the line break escaped.
| CREATE MATERIALIZED VIEW `nl
| mv` TO target AS SELECT id, 'x' AS name FROM src;
< ok 0 -
> exec
|
|
| CREATE MATERIALIZED VIEW a_after TO target AS SELECT id, 'y' AS name FROM `nl
| mv`;
< ok 0 -
> exec
|
|
| -- A materialized view reading a table on the Dictionary engine, under a name that
| -- sorts first: creating it needs the dictionary table, which loads the
| -- dictionary.
| CREATE MATERIALIZED VIEW a_dict TO target AS SELECT id, 'z' AS name FROM dict_table;
< ok 0 -
> exec
|
|
| -- Row policies: one a role reads through, and a restrictive one whose name
| -- needs backquotes and that applies to everyone but that role. A row policy is
| -- an access entity that outlives the database, so the dump states each with OR
| -- REPLACE.
| CREATE ROLE omni_dump_reader;
< ok 0 -
> exec
|
|
| CREATE ROW POLICY tenant ON src FOR SELECT USING name != '' TO omni_dump_reader;
< ok 0 -
> exec
|
|
| CREATE ROW POLICY `odd policy` ON src AS RESTRICTIVE FOR SELECT USING id > 0 TO ALL EXCEPT omni_dump_reader;
< ok 0 -
> query
| SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() AND NOT match(name, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY name
< result
< column "name" "String" "string"
< column "create_table_query" "String" "string"
< row
: string
| .events
: string
| CREATE TABLE omni_testclickhouse21definitions.`.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| .innerXid.events
: string
| CREATE TABLE omni_testclickhouse21definitions.`.innerXid.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| a_after
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_after TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'y' AS name FROM omni_testclickhouse21definitions.`nl\nmv`
< row
: string
| a_dict
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_dict TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'z' AS name FROM omni_testclickhouse21definitions.dict_table
< row
: string
| a_first
: string
| CREATE VIEW omni_testclickhouse21definitions.a_first (`id` UInt64) AS SELECT id FROM omni_testclickhouse21definitions.v_names
< row
: string
| a_mv_dict_table
: string
| CREATE TABLE omni_testclickhouse21definitions.a_mv_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21definitions.mv_dict')
< row
: string
| a_top
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_top TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.v_bridge
< row
: string
| dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| dict_table
: string
| CREATE TABLE omni_testclickhouse21definitions.dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21definitions.dict')
< row
: string
| line
| break
: string
| CREATE TABLE omni_testclickhouse21definitions.`line\nbreak` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| mv_base
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.mv_base TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'omni_testclickhouse21definitions.a_top' AS name FROM omni_testclickhouse21definitions.src
< row
: string
| mv_dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.mv_dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| nl
| mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.`nl\nmv` TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'x' AS name FROM omni_testclickhouse21definitions.src
< row
: string
| odd-name
: string
| CREATE TABLE omni_testclickhouse21definitions.`odd-name` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| src
: string
| CREATE TABLE omni_testclickhouse21definitions.src (`id` UInt64, `name` String, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 4096
< row
: string
| target
: string
| CREATE TABLE omni_testclickhouse21definitions.target (`id` UInt64, `name` String) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| v_bridge
: string
| CREATE VIEW omni_testclickhouse21definitions.v_bridge (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.mv_base
< row
: string
| v_names
: string
| CREATE VIEW omni_testclickhouse21definitions.v_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.src
< row
: string
| v_source
: string
| CREATE VIEW omni_testclickhouse21definitions.v_source (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.src
< row
: string
| view_dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.view_dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'v_source')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| view_dict_table
: string
| CREATE TABLE omni_testclickhouse21definitions.view_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21definitions.view_dict')
< row
: string
| z_src_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.z_src_mv TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'm' AS name FROM omni_testclickhouse21definitions.src
> query
| SELECT table, name, type FROM system.columns WHERE database = currentDatabase() AND NOT match(table, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY table, position
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< row
: string
| .events
: string
| id
: string
| UInt64
< row
: string
| .innerXid.events
: string
| id
: string
| UInt64
< row
: string
| a_after
: string
| id
: string
| UInt64
< row
: string
| a_after
: string
| name
: string
| String
< row
: string
| a_dict
: string
| id
: string
| UInt64
< row
: string
| a_dict
: string
| name
: string
| String
< row
: string
| a_first
: string
| id
: string
| UInt64
< row
: string
| a_mv_dict_table
: string
| id
: string
| UInt64
< row
: string
| a_top
: string
| id
: string
| UInt64
< row
: string
| a_top
: string
| name
: string
| String
< row
: string
| dict
: string
| id
: string
| UInt64
< row
: string
| dict
: string
| name
: string
| String
< row
: string
| dict_table
: string
| id
: string
| UInt64
< row
: string
| line
| break
: string
| id
: string
| UInt64
< row
: string
| mv_base
: string
| id
: string
| UInt64
< row
: string
| mv_base
: string
| name
: string
| String
< row
: string
| mv_dict
: string
| id
: string
| UInt64
< row
: string
| mv_dict
: string
| name
: string
| String
< row
: string
| nl
| mv
: string
| id
: string
| UInt64
< row
: string
| nl
| mv
: string
| name
: string
| String
< row
: string
| odd-name
: string
| id
: string
| UInt64
< row
: string
| src
: string
| id
: string
| UInt64
< row
: string
| src
: string
| name
: string
| String
< row
: string
| target
: string
| id
: string
| UInt64
< row
: string
| target
: string
| name
: string
| String
< row
: string
| v_bridge
: string
| id
: string
| UInt64
< row
: string
| v_bridge
: string
| name
: string
| String
< row
: string
| v_names
: string
| id
: string
| UInt64
< row
: string
| v_names
: string
| name
: string
| String
< row
: string
| v_source
: string
| id
: string
| UInt64
< row
: string
| v_source
: string
| name
: string
| String
< row
: string
| view_dict
: string
| id
: string
| UInt64
< row
: string
| view_dict
: string
| name
: string
| String
< row
: string
| view_dict_table
: string
| id
: string
| UInt64
< row
: string
| z_src_mv
: string
| id
: string
| UInt64
< row
: string
| z_src_mv
: string
| name
: string
| String
> query
| SELECT short_name, table, ifNull(select_filter, ''), toString(is_restrictive), toString(apply_to_all), arrayStringConcat(apply_to_list, ','), arrayStringConcat(apply_to_except, ',')
| 		FROM system.row_policies WHERE database = currentDatabase() ORDER BY table, short_name
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "ifNull(select_filter, '')" "String" "string"
< column "toString(is_restrictive)" "String" "string"
< column "toString(apply_to_all)" "String" "string"
< column "arrayStringConcat(apply_to_list, ',')" "String" "string"
< column "arrayStringConcat(apply_to_except, ',')" "String" "string"
< row
: string
| odd policy
: string
| src
: string
| id > 0
: string
| 1
: string
| 1
: string
|
: string
| omni_dump_reader
< row
: string
| tenant
: string
| src
: string
| name != ''
: string
| 0
: string
| 0
: string
| omni_dump_reader
: string
|
> query
|
| 		SELECT
| 			short_name,
| 			table,
| 			is_restrictive,
| 			ifNull(select_filter, ''),
| 			apply_to_all,
| 			arraySort(apply_to_list),
| 			arraySort(apply_to_except)
| 		FROM system.row_policies
| 		WHERE database = $1
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
< row
: string
| odd policy
: string
| src
: uint8 1
: string
| id > 0
: uint8 1
: go []string
| []
: go []string
| ["omni_dump_reader"]
< row
: string
| tenant
: string
| src
: uint8 0
: string
| name != ''
: uint8 0
: go []string
| ["omni_dump_reader"]
: go []string
| []
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21definitions`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21definitions`
< ok 0 -
> exec
| DROP ROW POLICY `odd policy` ON `omni_testclickhouse21definitions`.`src`
< ok 0 -
> exec
| DROP ROW POLICY `tenant` ON `omni_testclickhouse21definitions`.`src`
< ok 0 -
> exec
| --
| -- Table structure for `.events`
| --
| CREATE TABLE omni_testclickhouse21definitions.`.events`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `.innerXid.events`
| --
| CREATE TABLE omni_testclickhouse21definitions.`.innerXid.events`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `line\nbreak`
| --
| CREATE TABLE omni_testclickhouse21definitions.`line\nbreak`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `odd-name`
| --
| CREATE TABLE omni_testclickhouse21definitions.`odd-name`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `src`
| --
| CREATE TABLE omni_testclickhouse21definitions.src
| (
|     `id` UInt64,
|     `name` String,
|     INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| PRIMARY KEY id
| ORDER BY (id, name)
| SETTINGS index_granularity = 4096;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `target`
| --
| CREATE TABLE omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `dict`
| --
| CREATE DICTIONARY omni_testclickhouse21definitions.dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'src'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_names`
| --
| CREATE VIEW omni_testclickhouse21definitions.v_names
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.src;
< ok 0 -
> exec
|
|
| --
| -- View structure for `a_first`
| --
| CREATE VIEW omni_testclickhouse21definitions.a_first
| (
|     `id` UInt64
| )
| AS SELECT id
| FROM omni_testclickhouse21definitions.v_names;
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_source`
| --
| CREATE VIEW omni_testclickhouse21definitions.v_source
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.src;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `view_dict`
| --
| CREATE DICTIONARY omni_testclickhouse21definitions.view_dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'v_source'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- Table structure for `dict_table`
| --
| CREATE TABLE omni_testclickhouse21definitions.dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_dict`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_dict TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'z' AS name
| FROM omni_testclickhouse21definitions.dict_table;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `mv_base`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.mv_base TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'omni_testclickhouse21definitions.a_top' AS name
| FROM omni_testclickhouse21definitions.src;
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_bridge`
| --
| CREATE VIEW omni_testclickhouse21definitions.v_bridge
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.mv_base;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_top`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_top TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.v_bridge;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `nl\nmv`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.`nl\nmv` TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'x' AS name
| FROM omni_testclickhouse21definitions.src;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_after`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_after TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'y' AS name
| FROM omni_testclickhouse21definitions.`nl\nmv`;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `view_dict_table`
| --
| CREATE TABLE omni_testclickhouse21definitions.view_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.view_dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `z_src_mv`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.z_src_mv TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'm' AS name
| FROM omni_testclickhouse21definitions.src;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `mv_dict`
| --
| CREATE DICTIONARY omni_testclickhouse21definitions.mv_dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'z_src_mv'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- Table structure for `a_mv_dict_table`
| --
| CREATE TABLE omni_testclickhouse21definitions.a_mv_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.mv_dict');
< ok 0 -
> exec
|
|
| --
| -- Row policy structure for `odd policy` ON `omni_testclickhouse21definitions`.`src`
| --
| CREATE ROW POLICY OR REPLACE `odd policy` ON `omni_testclickhouse21definitions`.`src` AS RESTRICTIVE FOR SELECT USING id > 0 TO ALL EXCEPT `omni_dump_reader`;
< ok 0 -
> exec
|
|
| --
| -- Row policy structure for `tenant` ON `omni_testclickhouse21definitions`.`src`
| --
| CREATE ROW POLICY OR REPLACE `tenant` ON `omni_testclickhouse21definitions`.`src` FOR SELECT USING name != '' TO `omni_dump_reader`;
< ok 0 -
> query
| SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() AND NOT match(name, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY name
< result
< column "name" "String" "string"
< column "create_table_query" "String" "string"
< row
: string
| .events
: string
| CREATE TABLE omni_testclickhouse21definitions.`.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| .innerXid.events
: string
| CREATE TABLE omni_testclickhouse21definitions.`.innerXid.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| a_after
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_after TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'y' AS name FROM omni_testclickhouse21definitions.`nl\nmv`
< row
: string
| a_dict
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_dict TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'z' AS name FROM omni_testclickhouse21definitions.dict_table
< row
: string
| a_first
: string
| CREATE VIEW omni_testclickhouse21definitions.a_first (`id` UInt64) AS SELECT id FROM omni_testclickhouse21definitions.v_names
< row
: string
| a_mv_dict_table
: string
| CREATE TABLE omni_testclickhouse21definitions.a_mv_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21definitions.mv_dict')
< row
: string
| a_top
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_top TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.v_bridge
< row
: string
| dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| dict_table
: string
| CREATE TABLE omni_testclickhouse21definitions.dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21definitions.dict')
< row
: string
| line
| break
: string
| CREATE TABLE omni_testclickhouse21definitions.`line\nbreak` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| mv_base
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.mv_base TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'omni_testclickhouse21definitions.a_top' AS name FROM omni_testclickhouse21definitions.src
< row
: string
| mv_dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.mv_dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| nl
| mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.`nl\nmv` TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'x' AS name FROM omni_testclickhouse21definitions.src
< row
: string
| odd-name
: string
| CREATE TABLE omni_testclickhouse21definitions.`odd-name` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| src
: string
| CREATE TABLE omni_testclickhouse21definitions.src (`id` UInt64, `name` String, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 4096
< row
: string
| target
: string
| CREATE TABLE omni_testclickhouse21definitions.target (`id` UInt64, `name` String) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| v_bridge
: string
| CREATE VIEW omni_testclickhouse21definitions.v_bridge (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.mv_base
< row
: string
| v_names
: string
| CREATE VIEW omni_testclickhouse21definitions.v_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.src
< row
: string
| v_source
: string
| CREATE VIEW omni_testclickhouse21definitions.v_source (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.src
< row
: string
| view_dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.view_dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'v_source')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| view_dict_table
: string
| CREATE TABLE omni_testclickhouse21definitions.view_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21definitions.view_dict')
< row
: string
| z_src_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.z_src_mv TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'm' AS name FROM omni_testclickhouse21definitions.src
> query
| SELECT table, name, type FROM system.columns WHERE database = currentDatabase() AND NOT match(table, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY table, position
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< row
: string
| .events
: string
| id
: string
| UInt64
< row
: string
| .innerXid.events
: string
| id
: string
| UInt64
< row
: string
| a_after
: string
| id
: string
| UInt64
< row
: string
| a_after
: string
| name
: string
| String
< row
: string
| a_dict
: string
| id
: string
| UInt64
< row
: string
| a_dict
: string
| name
: string
| String
< row
: string
| a_first
: string
| id
: string
| UInt64
< row
: string
| a_mv_dict_table
: string
| id
: string
| UInt64
< row
: string
| a_top
: string
| id
: string
| UInt64
< row
: string
| a_top
: string
| name
: string
| String
< row
: string
| dict
: string
| id
: string
| UInt64
< row
: string
| dict
: string
| name
: string
| String
< row
: string
| dict_table
: string
| id
: string
| UInt64
< row
: string
| line
| break
: string
| id
: string
| UInt64
< row
: string
| mv_base
: string
| id
: string
| UInt64
< row
: string
| mv_base
: string
| name
: string
| String
< row
: string
| mv_dict
: string
| id
: string
| UInt64
< row
: string
| mv_dict
: string
| name
: string
| String
< row
: string
| nl
| mv
: string
| id
: string
| UInt64
< row
: string
| nl
| mv
: string
| name
: string
| String
< row
: string
| odd-name
: string
| id
: string
| UInt64
< row
: string
| src
: string
| id
: string
| UInt64
< row
: string
| src
: string
| name
: string
| String
< row
: string
| target
: string
| id
: string
| UInt64
< row
: string
| target
: string
| name
: string
| String
< row
: string
| v_bridge
: string
| id
: string
| UInt64
< row
: string
| v_bridge
: string
| name
: string
| String
< row
: string
| v_names
: string
| id
: string
| UInt64
< row
: string
| v_names
: string
| name
: string
| String
< row
: string
| v_source
: string
| id
: string
| UInt64
< row
: string
| v_source
: string
| name
: string
| String
< row
: string
| view_dict
: string
| id
: string
| UInt64
< row
: string
| view_dict
: string
| name
: string
| String
< row
: string
| view_dict_table
: string
| id
: string
| UInt64
< row
: string
| z_src_mv
: string
| id
: string
| UInt64
< row
: string
| z_src_mv
: string
| name
: string
| String
> query
| SELECT short_name, table, ifNull(select_filter, ''), toString(is_restrictive), toString(apply_to_all), arrayStringConcat(apply_to_list, ','), arrayStringConcat(apply_to_except, ',')
| 		FROM system.row_policies WHERE database = currentDatabase() ORDER BY table, short_name
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "ifNull(select_filter, '')" "String" "string"
< column "toString(is_restrictive)" "String" "string"
< column "toString(apply_to_all)" "String" "string"
< column "arrayStringConcat(apply_to_list, ',')" "String" "string"
< column "arrayStringConcat(apply_to_except, ',')" "String" "string"
< row
: string
| odd policy
: string
| src
: string
| id > 0
: string
| 1
: string
| 1
: string
|
: string
| omni_dump_reader
< row
: string
| tenant
: string
| src
: string
| name != ''
: string
| 0
: string
| 0
: string
| omni_dump_reader
: string
|
> query
|
| 		SELECT
| 			short_name,
| 			table,
| 			is_restrictive,
| 			ifNull(select_filter, ''),
| 			apply_to_all,
| 			arraySort(apply_to_list),
| 			arraySort(apply_to_except)
| 		FROM system.row_policies
| 		WHERE database = $1
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
< row
: string
| odd policy
: string
| src
: uint8 1
: string
| id > 0
: uint8 1
: go []string
| []
: go []string
| ["omni_dump_reader"]
< row
: string
| tenant
: string
| src
: uint8 0
: string
| name != ''
: uint8 0
: go []string
| ["omni_dump_reader"]
: go []string
| []
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21definitions`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21definitions`
< ok 0 -
> exec
| DROP ROW POLICY `odd policy` ON `omni_testclickhouse21definitions`.`src`
< ok 0 -
> exec
| DROP ROW POLICY `tenant` ON `omni_testclickhouse21definitions`.`src`
< ok 0 -
> exec
|
| --
| -- Table structure for `.events`
| --
| CREATE TABLE omni_testclickhouse21definitions.`.events`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `.innerXid.events`
| --
| CREATE TABLE omni_testclickhouse21definitions.`.innerXid.events`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `line\nbreak`
| --
| CREATE TABLE omni_testclickhouse21definitions.`line\nbreak`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `odd-name`
| --
| CREATE TABLE omni_testclickhouse21definitions.`odd-name`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `src`
| --
| CREATE TABLE omni_testclickhouse21definitions.src
| (
|     `id` UInt64,
|     `name` String,
|     INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| PRIMARY KEY id
| ORDER BY (id, name)
| SETTINGS index_granularity = 4096;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `target`
| --
| CREATE TABLE omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `dict`
| --
| CREATE DICTIONARY omni_testclickhouse21definitions.dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'src'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_names`
| --
| CREATE VIEW omni_testclickhouse21definitions.v_names
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.src;
< ok 0 -
> exec
|
|
| --
| -- View structure for `a_first`
| --
| CREATE VIEW omni_testclickhouse21definitions.a_first
| (
|     `id` UInt64
| )
| AS SELECT id
| FROM omni_testclickhouse21definitions.v_names;
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_source`
| --
| CREATE VIEW omni_testclickhouse21definitions.v_source
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.src;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `view_dict`
| --
| CREATE DICTIONARY omni_testclickhouse21definitions.view_dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'v_source'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- Table structure for `dict_table`
| --
| CREATE TABLE omni_testclickhouse21definitions.dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_dict`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_dict TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'z' AS name
| FROM omni_testclickhouse21definitions.dict_table;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `mv_base`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.mv_base TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'omni_testclickhouse21definitions.a_top' AS name
| FROM omni_testclickhouse21definitions.src;
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_bridge`
| --
| CREATE VIEW omni_testclickhouse21definitions.v_bridge
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.mv_base;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_top`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_top TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.v_bridge;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `nl\nmv`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.`nl\nmv` TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'x' AS name
| FROM omni_testclickhouse21definitions.src;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_after`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_after TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'y' AS name
| FROM omni_testclickhouse21definitions.`nl\nmv`;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `view_dict_table`
| --
| CREATE TABLE omni_testclickhouse21definitions.view_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.view_dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `z_src_mv`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.z_src_mv TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'm' AS name
| FROM omni_testclickhouse21definitions.src;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `mv_dict`
| --
| CREATE DICTIONARY omni_testclickhouse21definitions.mv_dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'z_src_mv'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- Table structure for `a_mv_dict_table`
| --
| CREATE TABLE omni_testclickhouse21definitions.a_mv_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.mv_dict');
< ok 0 -
> query
| SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() AND NOT match(name, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY name
< result
< column "name" "String" "string"
< column "create_table_query" "String" "string"
< row
: string
| .events
: string
| CREATE TABLE omni_testclickhouse21definitions.`.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| .innerXid.events
: string
| CREATE TABLE omni_testclickhouse21definitions.`.innerXid.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| a_after
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_after TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'y' AS name FROM omni_testclickhouse21definitions.`nl\nmv`
< row
: string
| a_dict
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_dict TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'z' AS name FROM omni_testclickhouse21definitions.dict_table
< row
: string
| a_first
: string
| CREATE VIEW omni_testclickhouse21definitions.a_first (`id` UInt64) AS SELECT id FROM omni_testclickhouse21definitions.v_names
< row
: string
| a_mv_dict_table
: string
| CREATE TABLE omni_testclickhouse21definitions.a_mv_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21definitions.mv_dict')
< row
: string
| a_top
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_top TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.v_bridge
< row
: string
| dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| dict_table
: string
| CREATE TABLE omni_testclickhouse21definitions.dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21definitions.dict')
< row
: string
| line
| break
: string
| CREATE TABLE omni_testclickhouse21definitions.`line\nbreak` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| mv_base
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.mv_base TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'omni_testclickhouse21definitions.a_top' AS name FROM omni_testclickhouse21definitions.src
< row
: string
| mv_dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.mv_dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| nl
| mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.`nl\nmv` TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'x' AS name FROM omni_testclickhouse21definitions.src
< row
: string
| odd-name
: string
| CREATE TABLE omni_testclickhouse21definitions.`odd-name` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| src
: string
| CREATE TABLE omni_testclickhouse21definitions.src (`id` UInt64, `name` String, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 4096
< row
: string
| target
: string
| CREATE TABLE omni_testclickhouse21definitions.target (`id` UInt64, `name` String) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| v_bridge
: string
| CREATE VIEW omni_testclickhouse21definitions.v_bridge (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.mv_base
< row
: string
| v_names
: string
| CREATE VIEW omni_testclickhouse21definitions.v_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.src
< row
: string
| v_source
: string
| CREATE VIEW omni_testclickhouse21definitions.v_source (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21definitions.src
< row
: string
| view_dict
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.view_dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'v_source')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| view_dict_table
: string
| CREATE TABLE omni_testclickhouse21definitions.view_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21definitions.view_dict')
< row
: string
| z_src_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.z_src_mv TO omni_testclickhouse21definitions.target (`id` UInt64, `name` String) AS SELECT id, 'm' AS name FROM omni_testclickhouse21definitions.src
> query
| SELECT table, name, type FROM system.columns WHERE database = currentDatabase() AND NOT match(table, '^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$') ORDER BY table, position
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< row
: string
| .events
: string
| id
: string
| UInt64
< row
: string
| .innerXid.events
: string
| id
: string
| UInt64
< row
: string
| a_after
: string
| id
: string
| UInt64
< row
: string
| a_after
: string
| name
: string
| String
< row
: string
| a_dict
: string
| id
: string
| UInt64
< row
: string
| a_dict
: string
| name
: string
| String
< row
: string
| a_first
: string
| id
: string
| UInt64
< row
: string
| a_mv_dict_table
: string
| id
: string
| UInt64
< row
: string
| a_top
: string
| id
: string
| UInt64
< row
: string
| a_top
: string
| name
: string
| String
< row
: string
| dict
: string
| id
: string
| UInt64
< row
: string
| dict
: string
| name
: string
| String
< row
: string
| dict_table
: string
| id
: string
| UInt64
< row
: string
| line
| break
: string
| id
: string
| UInt64
< row
: string
| mv_base
: string
| id
: string
| UInt64
< row
: string
| mv_base
: string
| name
: string
| String
< row
: string
| mv_dict
: string
| id
: string
| UInt64
< row
: string
| mv_dict
: string
| name
: string
| String
< row
: string
| nl
| mv
: string
| id
: string
| UInt64
< row
: string
| nl
| mv
: string
| name
: string
| String
< row
: string
| odd-name
: string
| id
: string
| UInt64
< row
: string
| src
: string
| id
: string
| UInt64
< row
: string
| src
: string
| name
: string
| String
< row
: string
| target
: string
| id
: string
| UInt64
< row
: string
| target
: string
| name
: string
| String
< row
: string
| v_bridge
: string
| id
: string
| UInt64
< row
: string
| v_bridge
: string
| name
: string
| String
< row
: string
| v_names
: string
| id
: string
| UInt64
< row
: string
| v_names
: string
| name
: string
| String
< row
: string
| v_source
: string
| id
: string
| UInt64
< row
: string
| v_source
: string
| name
: string
| String
< row
: string
| view_dict
: string
| id
: string
| UInt64
< row
: string
| view_dict
: string
| name
: string
| String
< row
: string
| view_dict_table
: string
| id
: string
| UInt64
< row
: string
| z_src_mv
: string
| id
: string
| UInt64
< row
: string
| z_src_mv
: string
| name
: string
| String
> query
| SELECT short_name, table, ifNull(select_filter, ''), toString(is_restrictive), toString(apply_to_all), arrayStringConcat(apply_to_list, ','), arrayStringConcat(apply_to_except, ',')
| 		FROM system.row_policies WHERE database = currentDatabase() ORDER BY table, short_name
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "ifNull(select_filter, '')" "String" "string"
< column "toString(is_restrictive)" "String" "string"
< column "toString(apply_to_all)" "String" "string"
< column "arrayStringConcat(apply_to_list, ',')" "String" "string"
< column "arrayStringConcat(apply_to_except, ',')" "String" "string"

== TestClickHouse21Definitions default#1
> query
|
| 		SELECT
| 			short_name,
| 			table,
| 			is_restrictive,
| 			ifNull(select_filter, ''),
| 			apply_to_all,
| 			arraySort(apply_to_list),
| 			arraySort(apply_to_except)
| 		FROM system.row_policies
| 		WHERE database = $1
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21definitions`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21definitions`
< ok 0 -
> exec
| -- The schema TestClickHouse21* hold omni's output to: the forms the sync and
| -- deparse round-trip corpora state (clickhouse/driver/testdata/corpus.sql and
| -- TestDeparseRoundTrip), trimmed to what ClickHouse 21.3 holds, beside a table
| -- of each engine family a definition writes. 21.3 has no table or view
| -- COMMENT, no EPHEMERAL column, no Map, Bool, Int128 or Object type without an
| -- experimental setting, and no projection, so none is here; the rest is what
| -- every release from 21.3 states the same way.
| --
| -- omni_testclickhouse21definitions stands for the database the test created, which the Buffer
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
| CREATE TABLE buffered (k UInt32, c UInt64) ENGINE = Buffer('omni_testclickhouse21definitions', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000);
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
| CREATE VIEW joined AS SELECT e.id, t.c FROM omni_testclickhouse21definitions.events AS e INNER JOIN omni_testclickhouse21definitions.totals AS t ON e.retries = t.k;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY names_dict (id UInt64, name String DEFAULT '')
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21definitions'))
| LAYOUT(FLAT())
| LIFETIME(MIN 0 MAX 300);
< ok 0 -
> exec
|
|
| CREATE TABLE a_names (id UInt64, name String) ENGINE = Dictionary('omni_testclickhouse21definitions.names_dict');
< ok 0 -
> query
|
| 		SELECT
| 			table_name,
| 			column_name,
| 			ordinal_position,
| 			column_default,
| 			is_nullable,
| 			column_type,
| 			ifNull(character_set_name, ''),
| 			ifNull(collation_name, ''),
| 			column_comment
| 		FROM information_schema.columns
| 		WHERE table_schema = $1
| 		ORDER BY table_name, ordinal_position
: string
| omni_testclickhouse21definitions
< result
< column "table_name" "String" "string"
< column "column_name" "String" "string"
< column "ordinal_position" "UInt64" "uint64"
< column "column_default" "String" "string"
< column "is_nullable" "String" "string"
< column "column_type" "String" "string"
< column "ifNull(character_set_name, '')" "String" "string"
< column "ifNull(collation_name, '')" "String" "string"
< column "column_comment" "String" "string"
< row
: string
| a_names
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| a_names
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| a_reads_mv
: string
| k
: uint64 1
: string
|
: string
| 0
: string
| UInt32
: string
|
: string
|
: string
|
< row
: string
| a_totals_mv
: string
| k
: uint64 1
: string
|
: string
| 0
: string
| UInt32
: string
|
: string
|
: string
|
< row
: string
| a_totals_mv
: string
| c
: uint64 2
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| agg
: string
| k
: uint64 1
: string
|
: string
| 0
: string
| UInt32
: string
|
: string
|
: string
|
< row
: string
| agg
: string
| s
: uint64 2
: string
|
: string
| 0
: string
| AggregateFunction(sum, UInt64)
: string
|
: string
|
: string
|
< row
: string
| agg
: string
| u
: uint64 3
: string
|
: string
| 0
: string
| SimpleAggregateFunction(max, UInt64)
: string
|
: string
|
: string
|
< row
: string
| buffered
: string
| k
: uint64 1
: string
|
: string
| 0
: string
| UInt32
: string
|
: string
|
: string
|
< row
: string
| buffered
: string
| c
: uint64 2
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| event_names
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| event_names
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| events
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| events
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
| the 'event' name\v1
< row
: string
| events
: string
| at
: uint64 3
: string
|
: string
| 0
: string
| DateTime64(3, 'UTC')
: string
|
: string
|
: string
|
< row
: string
| events
: string
| amount
: uint64 4
: string
|
: string
| 1
: string
| Nullable(Decimal(12, 2))
: string
|
: string
|
: string
|
< row
: string
| events
: string
| tags
: uint64 5
: string
|
: string
| 0
: string
| Array(String)
: string
|
: string
|
: string
|
< row
: string
| events
: string
| fixed
: uint64 6
: string
|
: string
| 0
: string
| FixedString(4)
: string
|
: string
|
: string
|
< row
: string
| events
: string
| level
: uint64 7
: string
| 'info'
: string
| 0
: string
| Enum8('info' = 1, 'warn' = 2)
: string
|
: string
|
: string
|
< row
: string
| events
: string
| seen
: uint64 8
: string
| '2026-01-02'
: string
| 0
: string
| Date
: string
|
: string
|
: string
|
< row
: string
| events
: string
| ref
: uint64 9
: string
| generateUUIDv4()
: string
| 0
: string
| UUID
: string
|
: string
|
: string
|
< row
: string
| events
: string
| price
: uint64 10
: string
| 1.5
: string
| 0
: string
| Decimal(18, 4)
: string
|
: string
|
: string
|
< row
: string
| events
: string
| point
: uint64 11
: string
| (0, NULL)
: string
| 0
: string
| Tuple(x Float64, y Nullable(Float64))
: string
|
: string
|
: string
|
< row
: string
| events
: string
| matrix
: uint64 12
: string
|
: string
| 0
: string
| Array(Array(Nullable(Decimal(9, 3))))
: string
|
: string
|
: string
|
< row
: string
| events
: string
| retries
: uint64 13
: string
| 3
: string
| 0
: string
| UInt32
: string
|
: string
|
: string
|
< row
: string
| events
: string
| label
: uint64 14
: string
| concat(name, '!')
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| events
: string
| doubled
: uint64 15
: string
| id * 2
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| joined
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| joined
: string
| c
: uint64 2
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| logs
: string
| at
: uint64 1
: string
|
: string
| 0
: string
| DateTime
: string
|
: string
|
: string
|
< row
: string
| logs
: string
| msg
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| measures
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| measures
: string
| day
: uint64 2
: string
|
: string
| 0
: string
| Date
: string
|
: string
|
: string
|
< row
: string
| measures
: string
| version
: uint64 3
: string
|
: string
| 0
: string
| UInt32
: string
|
: string
|
: string
|
< row
: string
| measures
: string
| label
: uint64 4
: string
|
: string
| 0
: string
| LowCardinality(String)
: string
|
: string
|
: string
|
< row
: string
| measures
: string
| pair
: uint64 5
: string
|
: string
| 0
: string
| Tuple(a Int32, b String)
: string
|
: string
|
: string
|
< row
: string
| measures
: string
| nest.k
: uint64 6
: string
|
: string
| 0
: string
| Array(String)
: string
|
: string
|
: string
|
< row
: string
| measures
: string
| nest.v
: uint64 7
: string
|
: string
| 0
: string
| Array(UInt32)
: string
|
: string
|
: string
|
< row
: string
| measures
: string
| note
: uint64 8
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
| the 'event' name\v1
< row
: string
| merged
: string
| at
: uint64 3
: string
|
: string
| 0
: string
| DateTime64(3, 'UTC')
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| amount
: uint64 4
: string
|
: string
| 1
: string
| Nullable(Decimal(12, 2))
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| tags
: uint64 5
: string
|
: string
| 0
: string
| Array(String)
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| fixed
: uint64 6
: string
|
: string
| 0
: string
| FixedString(4)
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| level
: uint64 7
: string
| 'info'
: string
| 0
: string
| Enum8('info' = 1, 'warn' = 2)
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| seen
: uint64 8
: string
| '2026-01-02'
: string
| 0
: string
| Date
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| ref
: uint64 9
: string
| generateUUIDv4()
: string
| 0
: string
| UUID
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| price
: uint64 10
: string
| 1.5
: string
| 0
: string
| Decimal(18, 4)
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| point
: uint64 11
: string
| (0, NULL)
: string
| 0
: string
| Tuple(x Float64, y Nullable(Float64))
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| matrix
: uint64 12
: string
|
: string
| 0
: string
| Array(Array(Nullable(Decimal(9, 3))))
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| retries
: uint64 13
: string
| 3
: string
| 0
: string
| UInt32
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| label
: uint64 14
: string
| concat(name, '!')
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| merged
: string
| doubled
: uint64 15
: string
| id * 2
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| names_dict
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| names_dict
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| odd-name space
: string
| select
: uint64 1
: string
| 0
: string
| 0
: string
| Int32
: string
|
: string
|
: string
|
< row
: string
| odd-name space
: string
| note col
: uint64 2
: string
|
: string
| 1
: string
| Nullable(String)
: string
|
: string
|
: string
|
< row
: string
| scratch
: string
| k
: uint64 1
: string
|
: string
| 0
: string
| Int32
: string
|
: string
|
: string
|
< row
: string
| signs
: string
| k
: uint64 1
: string
|
: string
| 0
: string
| UInt32
: string
|
: string
|
: string
|
< row
: string
| signs
: string
| sign
: uint64 2
: string
|
: string
| 0
: string
| Int8
: string
|
: string
|
: string
|
< row
: string
| totals
: string
| k
: uint64 1
: string
|
: string
| 0
: string
| UInt32
: string
|
: string
|
: string
|
< row
: string
| totals
: string
| c
: uint64 2
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
> query
|
| 		SELECT table, name, default_kind, default_expression
| 		FROM system.columns
| 		WHERE database = $1 AND default_kind IN ('ALIAS', 'MATERIALIZED')
| 		ORDER BY table, name
: string
| omni_testclickhouse21definitions
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "default_kind" "String" "string"
< column "default_expression" "String" "string"
< row
: string
| events
: string
| doubled
: string
| MATERIALIZED
: string
| id * 2
< row
: string
| events
: string
| label
: string
| ALIAS
: string
| concat(name, '!')
< row
: string
| merged
: string
| doubled
: string
| MATERIALIZED
: string
| id * 2
< row
: string
| merged
: string
| label
: string
| ALIAS
: string
| concat(name, '!')
> query
|
| 		SELECT
| 			name,
| 			engine,
| 			ifNull(total_rows, 0),
| 			ifNull(total_bytes, 0),
| 			ifNull(formatQueryOrNull(create_table_query), create_table_query),
| 			comment,
| 			sorting_key,
| 			primary_key
| 		FROM system.tables
| 		WHERE database = $1
| 		ORDER BY name
: string
| omni_testclickhouse21definitions
< result
< column "name" "String" "string"
< column "engine" "String" "string"
< column "ifNull(total_rows, 0)" "UInt64" "uint64"
< column "ifNull(total_bytes, 0)" "UInt64" "uint64"
< column "ifNull(formatQueryOrNull(create_table_query), create_table_query)" "String" "string"
< column "comment" "String" "string"
< column "sorting_key" "String" "string"
< column "primary_key" "String" "string"
< row
: string
| a_names
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.a_names
| (
|     `id` UInt64,
|     `name` String
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.names_dict')
: string
|
: string
|
: string
|
< row
: string
| a_reads_mv
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testclickhouse21definitions.a_reads_mv
| (
|     `k` UInt32
| )
| AS SELECT k
| FROM omni_testclickhouse21definitions.a_totals_mv
: string
|
: string
|
: string
|
< row
: string
| a_totals_mv
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_totals_mv TO omni_testclickhouse21definitions.totals
| (
|     `k` UInt32,
|     `c` UInt64
| )
| AS SELECT
|     k,
|     count() AS c
| FROM omni_testclickhouse21definitions.signs
| GROUP BY k
: string
|
: string
|
: string
|
< row
: string
| agg
: string
| AggregatingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.agg
| (
|     `k` UInt32,
|     `s` AggregateFunction(sum, UInt64),
|     `u` SimpleAggregateFunction(max, UInt64)
| )
| ENGINE = AggregatingMergeTree
| ORDER BY k
| SETTINGS index_granularity = 8192
: string
|
: string
| k
: string
| k
< row
: string
| buffered
: string
| Buffer
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.buffered
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = Buffer('omni_testclickhouse21definitions', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000)
: string
|
: string
|
: string
|
< row
: string
| event_names
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testclickhouse21definitions.event_names
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.events
| WHERE level = 'info'
: string
|
: string
|
: string
|
< row
: string
| events
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.events
| (
|     `id` UInt64,
|     `name` String COMMENT 'the \'event\' name\\v1',
|     `at` DateTime64(3, 'UTC'),
|     `amount` Nullable(Decimal(12, 2)),
|     `tags` Array(String),
|     `fixed` FixedString(4),
|     `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
|     `seen` Date DEFAULT '2026-01-02',
|     `ref` UUID DEFAULT generateUUIDv4(),
|     `price` Decimal(18, 4) DEFAULT 1.5,
|     `point` Tuple(
|         x Float64,
|         y Nullable(Float64)) DEFAULT (0, NULL),
|     `matrix` Array(Array(Nullable(Decimal(9, 3)))),
|     `retries` UInt32 DEFAULT 3,
|     `label` String ALIAS concat(name, '!'),
|     `doubled` UInt64 MATERIALIZED id * 2,
|     INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| PRIMARY KEY id
| ORDER BY (id, name)
| SETTINGS index_granularity = 8192
: string
|
: string
| id, name
: string
| id
< row
: string
| joined
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testclickhouse21definitions.joined
| (
|     `id` UInt64,
|     `c` UInt64
| )
| AS SELECT
|     e.id,
|     t.c
| FROM omni_testclickhouse21definitions.events AS e
| INNER JOIN omni_testclickhouse21definitions.totals AS t ON e.retries = t.k
: string
|
: string
|
: string
|
< row
: string
| logs
: string
| Log
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.logs
| (
|     `at` DateTime,
|     `msg` String
| )
| ENGINE = Log
: string
|
: string
|
: string
|
< row
: string
| measures
: string
| ReplacingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.measures
| (
|     `id` UInt64 CODEC(Delta(8), ZSTD(3)),
|     `day` Date,
|     `version` UInt32,
|     `label` LowCardinality(String),
|     `pair` Tuple(
|         a Int32,
|         b String),
|     `nest.k` Array(String),
|     `nest.v` Array(UInt32),
|     `note` String TTL day + toIntervalDay(1),
|     INDEX label_set label TYPE set(100) GRANULARITY 2,
|     INDEX id_minmax id TYPE minmax GRANULARITY 1
| )
| ENGINE = ReplacingMergeTree(version)
| PARTITION BY toYYYYMM(day)
| PRIMARY KEY id
| ORDER BY (id, day)
| SAMPLE BY id
| TTL day + toIntervalYear(1)
| SETTINGS index_granularity = 4096
: string
|
: string
| id, day
: string
| id
< row
: string
| merged
: string
| Merge
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.merged
| (
|     `id` UInt64,
|     `name` String COMMENT 'the \'event\' name\\v1',
|     `at` DateTime64(3, 'UTC'),
|     `amount` Nullable(Decimal(12, 2)),
|     `tags` Array(String),
|     `fixed` FixedString(4),
|     `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info',
|     `seen` Date DEFAULT '2026-01-02',
|     `ref` UUID DEFAULT generateUUIDv4(),
|     `price` Decimal(18, 4) DEFAULT 1.5,
|     `point` Tuple(
|         x Float64,
|         y Nullable(Float64)) DEFAULT (0, NULL),
|     `matrix` Array(Array(Nullable(Decimal(9, 3)))),
|     `retries` UInt32 DEFAULT 3,
|     `label` String ALIAS concat(name, '!'),
|     `doubled` UInt64 MATERIALIZED id * 2
| )
| ENGINE = Merge('omni_testclickhouse21definitions', '^events$')
: string
|
: string
|
: string
|
< row
: string
| names_dict
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.names_dict
| (
|     `id` UInt64,
|     `name` String DEFAULT ''
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21definitions'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT())
: string
|
: string
|
: string
|
< row
: string
| odd-name space
: string
| Memory
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.`odd-name space`
| (
|     `select` Int32 DEFAULT 0,
|     `note col` Nullable(String)
| )
| ENGINE = Memory
: string
|
: string
|
: string
|
< row
: string
| scratch
: string
| ReplacingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.scratch
| (
|     `k` Int32
| )
| ENGINE = ReplacingMergeTree
| ORDER BY tuple()
| SETTINGS index_granularity = 8192
: string
|
: string
|
: string
|
< row
: string
| signs
: string
| CollapsingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.signs
| (
|     `k` UInt32,
|     `sign` Int8
| )
| ENGINE = CollapsingMergeTree(sign)
| ORDER BY k
| SETTINGS index_granularity = 8192
: string
|
: string
| k
: string
| k
< row
: string
| totals
: string
| SummingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.totals
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = SummingMergeTree((c))
| ORDER BY k
| SETTINGS index_granularity = 8192
: string
|
: string
| k
: string
| k
> query
|
| 		SELECT
| 			table,
| 			name,
| 			type,
| 			expr,
| 			granularity
| 		FROM system.data_skipping_indices
| 		WHERE database = $1
| 		ORDER BY table, name
: string
| omni_testclickhouse21definitions
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< column "expr" "String" "string"
< column "granularity" "UInt64" "uint64"
< row
: string
| events
: string
| name_bloom
: string
| bloom_filter
: string
| name
: uint64 4
< row
: string
| measures
: string
| id_minmax
: string
| minmax
: string
| id
: uint64 1
< row
: string
| measures
: string
| label_set
: string
| set
: string
| label
: uint64 2
> query
|
| 		SELECT
| 			short_name,
| 			table,
| 			is_restrictive,
| 			ifNull(select_filter, ''),
| 			apply_to_all,
| 			arraySort(apply_to_list),
| 			arraySort(apply_to_except)
| 		FROM system.row_policies
| 		WHERE database = $1
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> query ^
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21definitions`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21definitions`
< ok 0 -
> exec
| -- The dump corpus (clickhouse/driver/testdata/dump/corpus.sql) trimmed to what
| -- ClickHouse 21.3 holds, which TestClickHouse21* hold omni's output to. 21.3
| -- has no table COMMENT, no row policy on a whole database (ON db.*), no
| -- dictionary without an attribute beside its key, and no dictionary source
| -- QUERY, so the source has no comment, each dictionary has a name attribute,
| -- and the query-sourced dictionary and the table that loads it are left out. A
| -- materialized view's query there resolves no table alias, so z_src_mv reads
| -- src by its name. The materialized view with its own engine is left out too:
| -- its inner table's name is a fresh UUID, which no recording can replay.
| --
| -- omni_testclickhouse21definitions stands for the database the test created, which the dictionary's
| -- source, the materialized view's literal and a row policy name.
| CREATE TABLE src (
|   id UInt64,
|   name String,
|   INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| ORDER BY (id, name)
| PRIMARY KEY id
| SETTINGS index_granularity = 4096;
< ok 0 -
> exec
|
|
| CREATE TABLE target (
|   id UInt64,
|   name String
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| CREATE TABLE `odd-name` (
|   id UInt64
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| CREATE TABLE `.events` (
|   id UInt64
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| -- A name the internal-table pattern must not take for one: its underscores are
| -- what a LIKE pattern would read as wildcards.
| CREATE TABLE `.innerXid.events` (
|   id UInt64
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| CREATE TABLE `line
| break` (
|   id UInt64
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY dict (
|   id UInt64,
|   name String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'src'))
| LAYOUT(FLAT())
| LIFETIME(300);
< ok 0 -
> exec
|
|
| -- A dictionary whose source is a view, and a table that loads it: creating the
| -- table queries the view, so both follow the views.
| CREATE VIEW v_source AS SELECT id, name FROM src;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY view_dict (
|   id UInt64,
|   name String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'v_source'))
| LAYOUT(FLAT())
| LIFETIME(300);
< ok 0 -
> exec
|
|
| CREATE TABLE view_dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.view_dict');
< ok 0 -
> exec
|
|
| CREATE TABLE dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.dict');
< ok 0 -
> exec
|
|
| -- A dictionary whose source is a materialized view, and a table that loads it
| -- under a name that sorts first: creating the table queries the view, so it
| -- follows the view.
| CREATE MATERIALIZED VIEW z_src_mv TO target AS SELECT id, 'm' AS name FROM src;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY mv_dict (
|   id UInt64,
|   name String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'z_src_mv'))
| LAYOUT(FLAT())
| LIFETIME(300);
< ok 0 -
> exec
|
|
| CREATE TABLE a_mv_dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.mv_dict');
< ok 0 -
> exec
|
|
| CREATE VIEW v_names AS SELECT id, name FROM src;
< ok 0 -
> exec
|
|
| -- A view states its columns, which ClickHouse creates without resolving its
| -- query, so this one replays before the view it reads.
| CREATE VIEW a_first AS SELECT id FROM v_names;
< ok 0 -
> exec
|
|
| CREATE MATERIALIZED VIEW mv_base TO target AS SELECT id, 'omni_testclickhouse21definitions.a_top' AS name FROM src;
< ok 0 -
> exec
|
|
|
| -- An ordinary view reads mv_base, and a materialized view reads that view: a
| -- materialized view resolves its source when it is created, through the view, so
| -- the dump has to write mv_base first whatever the names say. The literal above
| -- names a_top and is not a read.
| CREATE VIEW v_bridge AS SELECT id, name FROM mv_base;
< ok 0 -
> exec
|
|
| CREATE MATERIALIZED VIEW a_top TO target AS SELECT id, name FROM v_bridge;
< ok 0 -
> exec
|
|
| -- A materialized view whose name holds a line break, and one that reads it under
| -- a name that sorts first: the reference the dump looks for is the rendering
| -- ClickHouse writes, with the line break escaped.
| CREATE MATERIALIZED VIEW `nl
| mv` TO target AS SELECT id, 'x' AS name FROM src;
< ok 0 -
> exec
|
|
| CREATE MATERIALIZED VIEW a_after TO target AS SELECT id, 'y' AS name FROM `nl
| mv`;
< ok 0 -
> exec
|
|
| -- A materialized view reading a table on the Dictionary engine, under a name that
| -- sorts first: creating it needs the dictionary table, which loads the
| -- dictionary.
| CREATE MATERIALIZED VIEW a_dict TO target AS SELECT id, 'z' AS name FROM dict_table;
< ok 0 -
> exec
|
|
| -- Row policies: one a role reads through, and a restrictive one whose name
| -- needs backquotes and that applies to everyone but that role. A row policy is
| -- an access entity that outlives the database, so the dump states each with OR
| -- REPLACE.
| CREATE ROLE omni_dump_reader;
< ok 0 -
> exec
|
|
| CREATE ROW POLICY tenant ON src FOR SELECT USING name != '' TO omni_dump_reader;
< ok 0 -
> exec
|
|
| CREATE ROW POLICY `odd policy` ON src AS RESTRICTIVE FOR SELECT USING id > 0 TO ALL EXCEPT omni_dump_reader;
< ok 0 -
> query
|
| 		SELECT
| 			table_name,
| 			column_name,
| 			ordinal_position,
| 			column_default,
| 			is_nullable,
| 			column_type,
| 			ifNull(character_set_name, ''),
| 			ifNull(collation_name, ''),
| 			column_comment
| 		FROM information_schema.columns
| 		WHERE table_schema = $1
| 		ORDER BY table_name, ordinal_position
: string
| omni_testclickhouse21definitions
< result
< column "table_name" "String" "string"
< column "column_name" "String" "string"
< column "ordinal_position" "UInt64" "uint64"
< column "column_default" "String" "string"
< column "is_nullable" "String" "string"
< column "column_type" "String" "string"
< column "ifNull(character_set_name, '')" "String" "string"
< column "ifNull(collation_name, '')" "String" "string"
< column "column_comment" "String" "string"
< row
: string
| .events
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| .innerXid.events
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| a_after
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| a_after
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| a_dict
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| a_dict
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| a_first
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| a_mv_dict_table
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| a_top
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| a_top
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| dict
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| dict
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| dict_table
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| line
| break
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| mv_base
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| mv_base
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| mv_dict
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| mv_dict
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| nl
| mv
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| nl
| mv
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| odd-name
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| src
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| src
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| target
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| target
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| v_bridge
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| v_bridge
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| v_names
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| v_names
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| v_source
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| v_source
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| view_dict
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| view_dict
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
< row
: string
| view_dict_table
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| z_src_mv
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
|
< row
: string
| z_src_mv
: string
| name
: uint64 2
: string
|
: string
| 0
: string
| String
: string
|
: string
|
: string
|
> query
|
| 		SELECT table, name, default_kind, default_expression
| 		FROM system.columns
| 		WHERE database = $1 AND default_kind IN ('ALIAS', 'MATERIALIZED')
| 		ORDER BY table, name
: string
| omni_testclickhouse21definitions
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "default_kind" "String" "string"
< column "default_expression" "String" "string"
> query
|
| 		SELECT
| 			name,
| 			engine,
| 			ifNull(total_rows, 0),
| 			ifNull(total_bytes, 0),
| 			ifNull(formatQueryOrNull(create_table_query), create_table_query),
| 			comment,
| 			sorting_key,
| 			primary_key
| 		FROM system.tables
| 		WHERE database = $1
| 		ORDER BY name
: string
| omni_testclickhouse21definitions
< result
< column "name" "String" "string"
< column "engine" "String" "string"
< column "ifNull(total_rows, 0)" "UInt64" "uint64"
< column "ifNull(total_bytes, 0)" "UInt64" "uint64"
< column "ifNull(formatQueryOrNull(create_table_query), create_table_query)" "String" "string"
< column "comment" "String" "string"
< column "sorting_key" "String" "string"
< column "primary_key" "String" "string"
< row
: string
| .events
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.`.events`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
: string
|
: string
| id
: string
| id
< row
: string
| .innerXid.events
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.`.innerXid.events`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
: string
|
: string
| id
: string
| id
< row
: string
| a_after
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_after TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'y' AS name
| FROM omni_testclickhouse21definitions.`nl\nmv`
: string
|
: string
|
: string
|
< row
: string
| a_dict
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_dict TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'z' AS name
| FROM omni_testclickhouse21definitions.dict_table
: string
|
: string
|
: string
|
< row
: string
| a_first
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testclickhouse21definitions.a_first
| (
|     `id` UInt64
| )
| AS SELECT id
| FROM omni_testclickhouse21definitions.v_names
: string
|
: string
|
: string
|
< row
: string
| a_mv_dict_table
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.a_mv_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.mv_dict')
: string
|
: string
|
: string
|
< row
: string
| a_top
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.a_top TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.v_bridge
: string
|
: string
|
: string
|
< row
: string
| dict
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'src'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT())
: string
|
: string
|
: string
|
< row
: string
| dict_table
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.dict')
: string
|
: string
|
: string
|
< row
: string
| line
| break
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.`line\nbreak`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
: string
|
: string
| id
: string
| id
< row
: string
| mv_base
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.mv_base TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'omni_testclickhouse21definitions.a_top' AS name
| FROM omni_testclickhouse21definitions.src
: string
|
: string
|
: string
|
< row
: string
| mv_dict
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.mv_dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'z_src_mv'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT())
: string
|
: string
|
: string
|
< row
: string
| nl
| mv
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.`nl\nmv` TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'x' AS name
| FROM omni_testclickhouse21definitions.src
: string
|
: string
|
: string
|
< row
: string
| odd-name
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.`odd-name`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
: string
|
: string
| id
: string
| id
< row
: string
| src
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.src
| (
|     `id` UInt64,
|     `name` String,
|     INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| PRIMARY KEY id
| ORDER BY (id, name)
| SETTINGS index_granularity = 4096
: string
|
: string
| id, name
: string
| id
< row
: string
| target
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
: string
|
: string
| id
: string
| id
< row
: string
| v_bridge
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testclickhouse21definitions.v_bridge
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.mv_base
: string
|
: string
|
: string
|
< row
: string
| v_names
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testclickhouse21definitions.v_names
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.src
: string
|
: string
|
: string
|
< row
: string
| v_source
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testclickhouse21definitions.v_source
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testclickhouse21definitions.src
: string
|
: string
|
: string
|
< row
: string
| view_dict
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testclickhouse21definitions.view_dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'v_source'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT())
: string
|
: string
|
: string
|
< row
: string
| view_dict_table
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testclickhouse21definitions.view_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21definitions.view_dict')
: string
|
: string
|
: string
|
< row
: string
| z_src_mv
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21definitions.z_src_mv TO omni_testclickhouse21definitions.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'm' AS name
| FROM omni_testclickhouse21definitions.src
: string
|
: string
|
: string
|
> query
|
| 		SELECT
| 			table,
| 			name,
| 			type,
| 			expr,
| 			granularity
| 		FROM system.data_skipping_indices
| 		WHERE database = $1
| 		ORDER BY table, name
: string
| omni_testclickhouse21definitions
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< column "expr" "String" "string"
< column "granularity" "UInt64" "uint64"
< row
: string
| src
: string
| name_bloom
: string
| bloom_filter
: string
| name
: uint64 4
> query
|
| 		SELECT
| 			short_name,
| 			table,
| 			is_restrictive,
| 			ifNull(select_filter, ''),
| 			apply_to_all,
| 			arraySort(apply_to_list),
| 			arraySort(apply_to_except)
| 		FROM system.row_policies
| 		WHERE database = $1
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21definitions
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
< row
: string
| odd policy
: string
| src
: uint8 1
: string
| id > 0
: uint8 1
: go []string
| []
: go []string
| ["omni_dump_reader"]
< row
: string
| tenant
: string
| src
: uint8 0
: string
| name != ''
: uint8 0
: go []string
| ["omni_dump_reader"]
: go []string
| []
