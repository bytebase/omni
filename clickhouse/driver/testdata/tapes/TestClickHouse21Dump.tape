-- pin: clickhouse21 yandex/clickhouse-server:21.3.2.5 sha256:2be193e482cccbff87c225e97ddbfa191b2b500bc7f72157a0ae3d85161ce9df 21.3.2.5

== TestClickHouse21Dump clickhouse21#1
> query
|
| 		SELECT
| 			short_name,
| 			table
| 		FROM system.row_policies
| 		WHERE database = ?
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21dump
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21dump`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21dump`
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
| -- omni_testclickhouse21dump stands for the database the test created, which the Buffer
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
| CREATE TABLE buffered (k UInt32, c UInt64) ENGINE = Buffer('omni_testclickhouse21dump', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000);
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
| CREATE VIEW joined AS SELECT e.id, t.c FROM omni_testclickhouse21dump.events AS e INNER JOIN omni_testclickhouse21dump.totals AS t ON e.retries = t.k;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY names_dict (id UInt64, name String DEFAULT '')
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21dump'))
| LAYOUT(FLAT())
| LIFETIME(MIN 0 MAX 300);
< ok 0 -
> exec
|
|
| CREATE TABLE a_names (id UInt64, name String) ENGINE = Dictionary('omni_testclickhouse21dump.names_dict');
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
| CREATE TABLE omni_testclickhouse21dump.a_names (`id` UInt64, `name` String) ENGINE = Dictionary('omni_testclickhouse21dump.names_dict')
< row
: string
| a_reads_mv
: string
| CREATE VIEW omni_testclickhouse21dump.a_reads_mv (`k` UInt32) AS SELECT k FROM omni_testclickhouse21dump.a_totals_mv
< row
: string
| a_totals_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_totals_mv TO omni_testclickhouse21dump.totals (`k` UInt32, `c` UInt64) AS SELECT k, count() AS c FROM omni_testclickhouse21dump.signs GROUP BY k
< row
: string
| agg
: string
| CREATE TABLE omni_testclickhouse21dump.agg (`k` UInt32, `s` AggregateFunction(sum, UInt64), `u` SimpleAggregateFunction(max, UInt64)) ENGINE = AggregatingMergeTree ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| buffered
: string
| CREATE TABLE omni_testclickhouse21dump.buffered (`k` UInt32, `c` UInt64) ENGINE = Buffer('omni_testclickhouse21dump', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000)
< row
: string
| event_names
: string
| CREATE VIEW omni_testclickhouse21dump.event_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21dump.events WHERE level = 'info'
< row
: string
| events
: string
| CREATE TABLE omni_testclickhouse21dump.events (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 8192
< row
: string
| joined
: string
| CREATE VIEW omni_testclickhouse21dump.joined (`id` UInt64, `c` UInt64) AS SELECT e.id, t.c FROM omni_testclickhouse21dump.events AS e INNER JOIN omni_testclickhouse21dump.totals AS t ON e.retries = t.k
< row
: string
| logs
: string
| CREATE TABLE omni_testclickhouse21dump.logs (`at` DateTime, `msg` String) ENGINE = Log
< row
: string
| measures
: string
| CREATE TABLE omni_testclickhouse21dump.measures (`id` UInt64 CODEC(Delta(8), ZSTD(3)), `day` Date, `version` UInt32, `label` LowCardinality(String), `pair` Tuple(a Int32, b String), `nest.k` Array(String), `nest.v` Array(UInt32), `note` String TTL day + toIntervalDay(1), INDEX label_set label TYPE set(100) GRANULARITY 2, INDEX id_minmax id TYPE minmax GRANULARITY 1) ENGINE = ReplacingMergeTree(version) PARTITION BY toYYYYMM(day) PRIMARY KEY id ORDER BY (id, day) SAMPLE BY id TTL day + toIntervalYear(1) SETTINGS index_granularity = 4096
< row
: string
| merged
: string
| CREATE TABLE omni_testclickhouse21dump.merged (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2) ENGINE = Merge('omni_testclickhouse21dump', '^events$')
< row
: string
| names_dict
: string
| CREATE DICTIONARY omni_testclickhouse21dump.names_dict (`id` UInt64, `name` String DEFAULT '') PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21dump')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| odd-name space
: string
| CREATE TABLE omni_testclickhouse21dump.`odd-name space` (`select` Int32 DEFAULT 0, `note col` Nullable(String)) ENGINE = Memory
< row
: string
| scratch
: string
| CREATE TABLE omni_testclickhouse21dump.scratch (`k` Int32) ENGINE = ReplacingMergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
< row
: string
| signs
: string
| CREATE TABLE omni_testclickhouse21dump.signs (`k` UInt32, `sign` Int8) ENGINE = CollapsingMergeTree(sign) ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| totals
: string
| CREATE TABLE omni_testclickhouse21dump.totals (`k` UInt32, `c` UInt64) ENGINE = SummingMergeTree(c) ORDER BY k SETTINGS index_granularity = 8192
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
> exec
| SET format_display_secrets_in_show_and_select = 1
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting format_display_secrets_in_show_and_select"}
> query
|
| 		SELECT
| 			name
| 		FROM system.tables
| 		WHERE database = ? AND NOT match(name, ?)
| 		ORDER BY name
: string
| omni_testclickhouse21dump
: string
| ^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
< result
< column "name" "String" "string"
< row
: string
| a_names
< row
: string
| a_reads_mv
< row
: string
| a_totals_mv
< row
: string
| agg
< row
: string
| buffered
< row
: string
| event_names
< row
: string
| events
< row
: string
| joined
< row
: string
| logs
< row
: string
| measures
< row
: string
| merged
< row
: string
| names_dict
< row
: string
| odd-name space
< row
: string
| scratch
< row
: string
| signs
< row
: string
| totals
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`a_names`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.a_names
| (
|     `id` UInt64,
|     `name` String
| )
| ENGINE = Dictionary('omni_testclickhouse21dump.names_dict')
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`a_reads_mv`
< result
< column "statement" "String" "string"
< row
: string
| CREATE VIEW omni_testclickhouse21dump.a_reads_mv
| (
|     `k` UInt32
| ) AS
| SELECT k
| FROM omni_testclickhouse21dump.a_totals_mv
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`a_totals_mv`
< result
< column "statement" "String" "string"
< row
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_totals_mv TO omni_testclickhouse21dump.totals
| (
|     `k` UInt32,
|     `c` UInt64
| ) AS
| SELECT
|     k,
|     count() AS c
| FROM omni_testclickhouse21dump.signs
| GROUP BY k
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`agg`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.agg
| (
|     `k` UInt32,
|     `s` AggregateFunction(sum, UInt64),
|     `u` SimpleAggregateFunction(max, UInt64)
| )
| ENGINE = AggregatingMergeTree
| ORDER BY k
| SETTINGS index_granularity = 8192
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`buffered`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.buffered
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = Buffer('omni_testclickhouse21dump', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000)
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`event_names`
< result
< column "statement" "String" "string"
< row
: string
| CREATE VIEW omni_testclickhouse21dump.event_names
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.events
| WHERE level = 'info'
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`events`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.events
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
|     `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL),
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
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`joined`
< result
< column "statement" "String" "string"
< row
: string
| CREATE VIEW omni_testclickhouse21dump.joined
| (
|     `id` UInt64,
|     `c` UInt64
| ) AS
| SELECT
|     e.id,
|     t.c
| FROM omni_testclickhouse21dump.events AS e
| INNER JOIN omni_testclickhouse21dump.totals AS t ON e.retries = t.k
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`logs`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.logs
| (
|     `at` DateTime,
|     `msg` String
| )
| ENGINE = Log
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`measures`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.measures
| (
|     `id` UInt64 CODEC(Delta(8), ZSTD(3)),
|     `day` Date,
|     `version` UInt32,
|     `label` LowCardinality(String),
|     `pair` Tuple(a Int32, b String),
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
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`merged`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.merged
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
|     `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL),
|     `matrix` Array(Array(Nullable(Decimal(9, 3)))),
|     `retries` UInt32 DEFAULT 3,
|     `label` String ALIAS concat(name, '!'),
|     `doubled` UInt64 MATERIALIZED id * 2
| )
| ENGINE = Merge('omni_testclickhouse21dump', '^events$')
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`names_dict`
< result
< column "statement" "String" "string"
< row
: string
| CREATE DICTIONARY omni_testclickhouse21dump.names_dict
| (
|     `id` UInt64,
|     `name` String DEFAULT ''
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21dump'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT())
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`odd-name space`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.`odd-name space`
| (
|     `select` Int32 DEFAULT 0,
|     `note col` Nullable(String)
| )
| ENGINE = Memory
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`scratch`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.scratch
| (
|     `k` Int32
| )
| ENGINE = ReplacingMergeTree
| ORDER BY tuple()
| SETTINGS index_granularity = 8192
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`signs`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.signs
| (
|     `k` UInt32,
|     `sign` Int8
| )
| ENGINE = CollapsingMergeTree(sign)
| ORDER BY k
| SETTINGS index_granularity = 8192
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`totals`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.totals
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = SummingMergeTree(c)
| ORDER BY k
| SETTINGS index_granularity = 8192
> query
| EXPLAIN AST CREATE VIEW omni_testclickhouse21dump.a_reads_mv
| (
|     `k` UInt32
| ) AS
| SELECT k
| FROM omni_testclickhouse21dump.a_totals_mv
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump a_reads_mv (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    ColumnDeclaration k (children 1)
< row
: string
|     Function UInt32
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 1)
< row
: string
|      Identifier k
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.a_totals_mv
> query
| EXPLAIN AST CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_totals_mv TO omni_testclickhouse21dump.totals
| (
|     `k` UInt32,
|     `c` UInt64
| ) AS
| SELECT
|     k,
|     count() AS c
| FROM omni_testclickhouse21dump.signs
| GROUP BY k
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump a_totals_mv (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration k (children 1)
< row
: string
|     Function UInt32
< row
: string
|    ColumnDeclaration c (children 1)
< row
: string
|     Function UInt64
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 3)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier k
< row
: string
|      Function count (alias c) (children 1)
< row
: string
|       ExpressionList
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.signs
< row
: string
|     ExpressionList (children 1)
< row
: string
|      Identifier k
> query
| EXPLAIN AST CREATE VIEW omni_testclickhouse21dump.event_names
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.events
| WHERE level = 'info'
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump event_names (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration name (children 1)
< row
: string
|     Function String
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 3)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier id
< row
: string
|      Identifier name
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.events
< row
: string
|     Function equals (children 1)
< row
: string
|      ExpressionList (children 2)
< row
: string
|       Identifier level
< row
: string
|       Literal 'info'
> query
| EXPLAIN AST CREATE VIEW omni_testclickhouse21dump.joined
| (
|     `id` UInt64,
|     `c` UInt64
| ) AS
| SELECT
|     e.id,
|     t.c
| FROM omni_testclickhouse21dump.events AS e
| INNER JOIN omni_testclickhouse21dump.totals AS t ON e.retries = t.k
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump joined (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration c (children 1)
< row
: string
|     Function UInt64
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier e.id
< row
: string
|      Identifier t.c
< row
: string
|     TablesInSelectQuery (children 2)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.events (alias e)
< row
: string
|      TablesInSelectQueryElement (children 2)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.totals (alias t)
< row
: string
|       TableJoin (children 1)
< row
: string
|        Function equals (children 1)
< row
: string
|         ExpressionList (children 2)
< row
: string
|          Identifier e.retries
< row
: string
|          Identifier t.k
> query
|
| 		SELECT
| 			short_name,
| 			table
| 		FROM system.row_policies
| 		WHERE database = ?
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21dump
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
> query ^
: string
| omni_testclickhouse21dump
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21dump`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21dump`
< ok 0 -
> exec
| --
| -- Table structure for `agg`
| --
| CREATE TABLE omni_testclickhouse21dump.agg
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
| CREATE TABLE omni_testclickhouse21dump.buffered
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = Buffer('omni_testclickhouse21dump', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000);
< ok 0 -
> exec
|
|
| --
| -- Table structure for `events`
| --
| CREATE TABLE omni_testclickhouse21dump.events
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
|     `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL),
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
| CREATE TABLE omni_testclickhouse21dump.logs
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
| CREATE TABLE omni_testclickhouse21dump.measures
| (
|     `id` UInt64 CODEC(Delta(8), ZSTD(3)),
|     `day` Date,
|     `version` UInt32,
|     `label` LowCardinality(String),
|     `pair` Tuple(a Int32, b String),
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
| CREATE TABLE omni_testclickhouse21dump.merged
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
|     `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL),
|     `matrix` Array(Array(Nullable(Decimal(9, 3)))),
|     `retries` UInt32 DEFAULT 3,
|     `label` String ALIAS concat(name, '!'),
|     `doubled` UInt64 MATERIALIZED id * 2
| )
| ENGINE = Merge('omni_testclickhouse21dump', '^events$');
< ok 0 -
> exec
|
|
| --
| -- Table structure for `odd-name space`
| --
| CREATE TABLE omni_testclickhouse21dump.`odd-name space`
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
| CREATE TABLE omni_testclickhouse21dump.scratch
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
| CREATE TABLE omni_testclickhouse21dump.signs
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
| CREATE TABLE omni_testclickhouse21dump.totals
| (
|     `k` UInt32,
|     `c` UInt64
| )
| ENGINE = SummingMergeTree(c)
| ORDER BY k
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `names_dict`
| --
| CREATE DICTIONARY omni_testclickhouse21dump.names_dict
| (
|     `id` UInt64,
|     `name` String DEFAULT ''
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21dump'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- View structure for `a_reads_mv`
| --
| CREATE VIEW omni_testclickhouse21dump.a_reads_mv
| (
|     `k` UInt32
| ) AS
| SELECT k
| FROM omni_testclickhouse21dump.a_totals_mv;
< ok 0 -
> exec
|
|
| --
| -- View structure for `event_names`
| --
| CREATE VIEW omni_testclickhouse21dump.event_names
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.events
| WHERE level = 'info';
< ok 0 -
> exec
|
|
| --
| -- View structure for `joined`
| --
| CREATE VIEW omni_testclickhouse21dump.joined
| (
|     `id` UInt64,
|     `c` UInt64
| ) AS
| SELECT
|     e.id,
|     t.c
| FROM omni_testclickhouse21dump.events AS e
| INNER JOIN omni_testclickhouse21dump.totals AS t ON e.retries = t.k;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `a_names`
| --
| CREATE TABLE omni_testclickhouse21dump.a_names
| (
|     `id` UInt64,
|     `name` String
| )
| ENGINE = Dictionary('omni_testclickhouse21dump.names_dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_totals_mv`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_totals_mv TO omni_testclickhouse21dump.totals
| (
|     `k` UInt32,
|     `c` UInt64
| ) AS
| SELECT
|     k,
|     count() AS c
| FROM omni_testclickhouse21dump.signs
| GROUP BY k;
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
| CREATE TABLE omni_testclickhouse21dump.a_names (`id` UInt64, `name` String) ENGINE = Dictionary('omni_testclickhouse21dump.names_dict')
< row
: string
| a_reads_mv
: string
| CREATE VIEW omni_testclickhouse21dump.a_reads_mv (`k` UInt32) AS SELECT k FROM omni_testclickhouse21dump.a_totals_mv
< row
: string
| a_totals_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_totals_mv TO omni_testclickhouse21dump.totals (`k` UInt32, `c` UInt64) AS SELECT k, count() AS c FROM omni_testclickhouse21dump.signs GROUP BY k
< row
: string
| agg
: string
| CREATE TABLE omni_testclickhouse21dump.agg (`k` UInt32, `s` AggregateFunction(sum, UInt64), `u` SimpleAggregateFunction(max, UInt64)) ENGINE = AggregatingMergeTree ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| buffered
: string
| CREATE TABLE omni_testclickhouse21dump.buffered (`k` UInt32, `c` UInt64) ENGINE = Buffer('omni_testclickhouse21dump', 'totals', 1, 10, 100, 10000, 1000000, 10000000, 100000000)
< row
: string
| event_names
: string
| CREATE VIEW omni_testclickhouse21dump.event_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21dump.events WHERE level = 'info'
< row
: string
| events
: string
| CREATE TABLE omni_testclickhouse21dump.events (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 8192
< row
: string
| joined
: string
| CREATE VIEW omni_testclickhouse21dump.joined (`id` UInt64, `c` UInt64) AS SELECT e.id, t.c FROM omni_testclickhouse21dump.events AS e INNER JOIN omni_testclickhouse21dump.totals AS t ON e.retries = t.k
< row
: string
| logs
: string
| CREATE TABLE omni_testclickhouse21dump.logs (`at` DateTime, `msg` String) ENGINE = Log
< row
: string
| measures
: string
| CREATE TABLE omni_testclickhouse21dump.measures (`id` UInt64 CODEC(Delta(8), ZSTD(3)), `day` Date, `version` UInt32, `label` LowCardinality(String), `pair` Tuple(a Int32, b String), `nest.k` Array(String), `nest.v` Array(UInt32), `note` String TTL day + toIntervalDay(1), INDEX label_set label TYPE set(100) GRANULARITY 2, INDEX id_minmax id TYPE minmax GRANULARITY 1) ENGINE = ReplacingMergeTree(version) PARTITION BY toYYYYMM(day) PRIMARY KEY id ORDER BY (id, day) SAMPLE BY id TTL day + toIntervalYear(1) SETTINGS index_granularity = 4096
< row
: string
| merged
: string
| CREATE TABLE omni_testclickhouse21dump.merged (`id` UInt64, `name` String COMMENT 'the \'event\' name\\v1', `at` DateTime64(3, 'UTC'), `amount` Nullable(Decimal(12, 2)), `tags` Array(String), `fixed` FixedString(4), `level` Enum8('info' = 1, 'warn' = 2) DEFAULT 'info', `seen` Date DEFAULT '2026-01-02', `ref` UUID DEFAULT generateUUIDv4(), `price` Decimal(18, 4) DEFAULT 1.5, `point` Tuple(x Float64, y Nullable(Float64)) DEFAULT (0, NULL), `matrix` Array(Array(Nullable(Decimal(9, 3)))), `retries` UInt32 DEFAULT 3, `label` String ALIAS concat(name, '!'), `doubled` UInt64 MATERIALIZED id * 2) ENGINE = Merge('omni_testclickhouse21dump', '^events$')
< row
: string
| names_dict
: string
| CREATE DICTIONARY omni_testclickhouse21dump.names_dict (`id` UInt64, `name` String DEFAULT '') PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'events' DB 'omni_testclickhouse21dump')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| odd-name space
: string
| CREATE TABLE omni_testclickhouse21dump.`odd-name space` (`select` Int32 DEFAULT 0, `note col` Nullable(String)) ENGINE = Memory
< row
: string
| scratch
: string
| CREATE TABLE omni_testclickhouse21dump.scratch (`k` Int32) ENGINE = ReplacingMergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
< row
: string
| signs
: string
| CREATE TABLE omni_testclickhouse21dump.signs (`k` UInt32, `sign` Int8) ENGINE = CollapsingMergeTree(sign) ORDER BY k SETTINGS index_granularity = 8192
< row
: string
| totals
: string
| CREATE TABLE omni_testclickhouse21dump.totals (`k` UInt32, `c` UInt64) ENGINE = SummingMergeTree(c) ORDER BY k SETTINGS index_granularity = 8192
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
| 			table
| 		FROM system.row_policies
| 		WHERE database = ?
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21dump
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21dump`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21dump`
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
| -- omni_testclickhouse21dump stands for the database the test created, which the dictionary's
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
| ENGINE = Dictionary('omni_testclickhouse21dump.view_dict');
< ok 0 -
> exec
|
|
| CREATE TABLE dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21dump.dict');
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
| ENGINE = Dictionary('omni_testclickhouse21dump.mv_dict');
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
| CREATE MATERIALIZED VIEW mv_base TO target AS SELECT id, 'omni_testclickhouse21dump.a_top' AS name FROM src;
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
| CREATE TABLE omni_testclickhouse21dump.`.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| .innerXid.events
: string
| CREATE TABLE omni_testclickhouse21dump.`.innerXid.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| a_after
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_after TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, 'y' AS name FROM omni_testclickhouse21dump.`nl\nmv`
< row
: string
| a_dict
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_dict TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, 'z' AS name FROM omni_testclickhouse21dump.dict_table
< row
: string
| a_first
: string
| CREATE VIEW omni_testclickhouse21dump.a_first (`id` UInt64) AS SELECT id FROM omni_testclickhouse21dump.v_names
< row
: string
| a_mv_dict_table
: string
| CREATE TABLE omni_testclickhouse21dump.a_mv_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21dump.mv_dict')
< row
: string
| a_top
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_top TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21dump.v_bridge
< row
: string
| dict
: string
| CREATE DICTIONARY omni_testclickhouse21dump.dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| dict_table
: string
| CREATE TABLE omni_testclickhouse21dump.dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21dump.dict')
< row
: string
| line
| break
: string
| CREATE TABLE omni_testclickhouse21dump.`line\nbreak` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| mv_base
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.mv_base TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, 'omni_testclickhouse21dump.a_top' AS name FROM omni_testclickhouse21dump.src
< row
: string
| mv_dict
: string
| CREATE DICTIONARY omni_testclickhouse21dump.mv_dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| nl
| mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.`nl\nmv` TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, 'x' AS name FROM omni_testclickhouse21dump.src
< row
: string
| odd-name
: string
| CREATE TABLE omni_testclickhouse21dump.`odd-name` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| src
: string
| CREATE TABLE omni_testclickhouse21dump.src (`id` UInt64, `name` String, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 4096
< row
: string
| target
: string
| CREATE TABLE omni_testclickhouse21dump.target (`id` UInt64, `name` String) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| v_bridge
: string
| CREATE VIEW omni_testclickhouse21dump.v_bridge (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21dump.mv_base
< row
: string
| v_names
: string
| CREATE VIEW omni_testclickhouse21dump.v_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21dump.src
< row
: string
| v_source
: string
| CREATE VIEW omni_testclickhouse21dump.v_source (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21dump.src
< row
: string
| view_dict
: string
| CREATE DICTIONARY omni_testclickhouse21dump.view_dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'v_source')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| view_dict_table
: string
| CREATE TABLE omni_testclickhouse21dump.view_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21dump.view_dict')
< row
: string
| z_src_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.z_src_mv TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, 'm' AS name FROM omni_testclickhouse21dump.src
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
> exec
| SET format_display_secrets_in_show_and_select = 1
< error
| {"code":115,"name":"DB::Exception","message":"Unknown setting format_display_secrets_in_show_and_select"}
> query
|
| 		SELECT
| 			name
| 		FROM system.tables
| 		WHERE database = ? AND NOT match(name, ?)
| 		ORDER BY name
: string
| omni_testclickhouse21dump
: string
| ^[.]inner_id[.]([a-z_]+[.])?[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$
< result
< column "name" "String" "string"
< row
: string
| .events
< row
: string
| .innerXid.events
< row
: string
| a_after
< row
: string
| a_dict
< row
: string
| a_first
< row
: string
| a_mv_dict_table
< row
: string
| a_top
< row
: string
| dict
< row
: string
| dict_table
< row
: string
| line
| break
< row
: string
| mv_base
< row
: string
| mv_dict
< row
: string
| nl
| mv
< row
: string
| odd-name
< row
: string
| src
< row
: string
| target
< row
: string
| v_bridge
< row
: string
| v_names
< row
: string
| v_source
< row
: string
| view_dict
< row
: string
| view_dict_table
< row
: string
| z_src_mv
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`.events`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.`.events`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`.innerXid.events`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.`.innerXid.events`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`a_after`
< result
< column "statement" "String" "string"
< row
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_after TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'y' AS name
| FROM omni_testclickhouse21dump.`nl\nmv`
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`a_dict`
< result
< column "statement" "String" "string"
< row
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_dict TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'z' AS name
| FROM omni_testclickhouse21dump.dict_table
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`a_first`
< result
< column "statement" "String" "string"
< row
: string
| CREATE VIEW omni_testclickhouse21dump.a_first
| (
|     `id` UInt64
| ) AS
| SELECT id
| FROM omni_testclickhouse21dump.v_names
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`a_mv_dict_table`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.a_mv_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21dump.mv_dict')
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`a_top`
< result
< column "statement" "String" "string"
< row
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_top TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.v_bridge
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`dict`
< result
< column "statement" "String" "string"
< row
: string
| CREATE DICTIONARY omni_testclickhouse21dump.dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'src'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT())
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`dict_table`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21dump.dict')
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`line\nbreak`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.`line\nbreak`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`mv_base`
< result
< column "statement" "String" "string"
< row
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.mv_base TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'omni_testclickhouse21dump.a_top' AS name
| FROM omni_testclickhouse21dump.src
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`mv_dict`
< result
< column "statement" "String" "string"
< row
: string
| CREATE DICTIONARY omni_testclickhouse21dump.mv_dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'z_src_mv'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT())
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`nl\nmv`
< result
< column "statement" "String" "string"
< row
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.`nl\nmv` TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'x' AS name
| FROM omni_testclickhouse21dump.src
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`odd-name`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.`odd-name`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`src`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.src
| (
|     `id` UInt64,
|     `name` String,
|     INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| PRIMARY KEY id
| ORDER BY (id, name)
| SETTINGS index_granularity = 4096
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`target`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`v_bridge`
< result
< column "statement" "String" "string"
< row
: string
| CREATE VIEW omni_testclickhouse21dump.v_bridge
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.mv_base
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`v_names`
< result
< column "statement" "String" "string"
< row
: string
| CREATE VIEW omni_testclickhouse21dump.v_names
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.src
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`v_source`
< result
< column "statement" "String" "string"
< row
: string
| CREATE VIEW omni_testclickhouse21dump.v_source
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.src
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`view_dict`
< result
< column "statement" "String" "string"
< row
: string
| CREATE DICTIONARY omni_testclickhouse21dump.view_dict
| (
|     `id` UInt64,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'v_source'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT())
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`view_dict_table`
< result
< column "statement" "String" "string"
< row
: string
| CREATE TABLE omni_testclickhouse21dump.view_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21dump.view_dict')
> query
| SHOW CREATE TABLE `omni_testclickhouse21dump`.`z_src_mv`
< result
< column "statement" "String" "string"
< row
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.z_src_mv TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'm' AS name
| FROM omni_testclickhouse21dump.src
> query
| EXPLAIN AST CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_after TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'y' AS name
| FROM omni_testclickhouse21dump.`nl\nmv`
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump a_after (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration name (children 1)
< row
: string
|     Function String
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier id
< row
: string
|      Literal 'y' (alias name)
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.nl
< row
: string
| mv
> query
| EXPLAIN AST CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_dict TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'z' AS name
| FROM omni_testclickhouse21dump.dict_table
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump a_dict (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration name (children 1)
< row
: string
|     Function String
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier id
< row
: string
|      Literal 'z' (alias name)
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.dict_table
> query
| EXPLAIN AST CREATE VIEW omni_testclickhouse21dump.a_first
| (
|     `id` UInt64
| ) AS
| SELECT id
| FROM omni_testclickhouse21dump.v_names
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump a_first (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 1)
< row
: string
|      Identifier id
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.v_names
> query
| EXPLAIN AST CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_top TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.v_bridge
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump a_top (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration name (children 1)
< row
: string
|     Function String
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier id
< row
: string
|      Identifier name
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.v_bridge
> query
| EXPLAIN AST CREATE MATERIALIZED VIEW omni_testclickhouse21dump.mv_base TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'omni_testclickhouse21dump.a_top' AS name
| FROM omni_testclickhouse21dump.src
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump mv_base (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration name (children 1)
< row
: string
|     Function String
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier id
< row
: string
|      Literal 'omni_testclickhouse21dump.a_top' (alias name)
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.src
> query
| EXPLAIN AST CREATE MATERIALIZED VIEW omni_testclickhouse21dump.`nl\nmv` TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'x' AS name
| FROM omni_testclickhouse21dump.src
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump nl
< row
: string
| mv (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration name (children 1)
< row
: string
|     Function String
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier id
< row
: string
|      Literal 'x' (alias name)
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.src
> query
| EXPLAIN AST CREATE VIEW omni_testclickhouse21dump.v_bridge
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.mv_base
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump v_bridge (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration name (children 1)
< row
: string
|     Function String
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier id
< row
: string
|      Identifier name
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.mv_base
> query
| EXPLAIN AST CREATE VIEW omni_testclickhouse21dump.v_names
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.src
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump v_names (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration name (children 1)
< row
: string
|     Function String
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier id
< row
: string
|      Identifier name
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.src
> query
| EXPLAIN AST CREATE VIEW omni_testclickhouse21dump.v_source
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.src
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump v_source (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration name (children 1)
< row
: string
|     Function String
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier id
< row
: string
|      Identifier name
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.src
> query
| EXPLAIN AST CREATE MATERIALIZED VIEW omni_testclickhouse21dump.z_src_mv TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'm' AS name
| FROM omni_testclickhouse21dump.src
< result
< column "explain" "String" "string"
< row
: string
| CreateQuery omni_testclickhouse21dump z_src_mv (children 2)
< row
: string
|  Columns definition (children 1)
< row
: string
|   ExpressionList (children 2)
< row
: string
|    ColumnDeclaration id (children 1)
< row
: string
|     Function UInt64
< row
: string
|    ColumnDeclaration name (children 1)
< row
: string
|     Function String
< row
: string
|  SelectWithUnionQuery (children 1)
< row
: string
|   ExpressionList (children 1)
< row
: string
|    SelectQuery (children 2)
< row
: string
|     ExpressionList (children 2)
< row
: string
|      Identifier id
< row
: string
|      Literal 'm' (alias name)
< row
: string
|     TablesInSelectQuery (children 1)
< row
: string
|      TablesInSelectQueryElement (children 1)
< row
: string
|       TableExpression (children 1)
< row
: string
|        Identifier omni_testclickhouse21dump.src
> query
|
| 		SELECT
| 			short_name,
| 			table
| 		FROM system.row_policies
| 		WHERE database = ?
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21dump
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< row
: string
| odd policy
: string
| src
< row
: string
| tenant
: string
| src
> query
| SHOW CREATE ROW POLICY `odd policy` ON `omni_testclickhouse21dump`.`src`
< result
< column "CREATE ROW POLICY `odd policy` ON omni_testclickhouse21dump.src" "String" "string"
< row
: string
| CREATE ROW POLICY `odd policy` ON omni_testclickhouse21dump.src AS restrictive FOR SELECT USING id > 0 TO ALL EXCEPT omni_dump_reader
> query
| SHOW CREATE ROW POLICY `tenant` ON `omni_testclickhouse21dump`.`src`
< result
< column "CREATE ROW POLICY tenant ON omni_testclickhouse21dump.src" "String" "string"
< row
: string
| CREATE ROW POLICY tenant ON omni_testclickhouse21dump.src FOR SELECT USING name != '' TO omni_dump_reader
> query
|
| 		SELECT
| 			short_name,
| 			table
| 		FROM system.row_policies
| 		WHERE database = ?
| 		ORDER BY table, short_name
: string
| omni_testclickhouse21dump
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< row
: string
| odd policy
: string
| src
< row
: string
| tenant
: string
| src
> query
| SHOW CREATE ROW POLICY `odd policy` ON `omni_testclickhouse21dump`.`src`
< result
< column "CREATE ROW POLICY `odd policy` ON omni_testclickhouse21dump.src" "String" "string"
< row
: string
| CREATE ROW POLICY `odd policy` ON omni_testclickhouse21dump.src AS restrictive FOR SELECT USING id > 0 TO ALL EXCEPT omni_dump_reader
> query
| SHOW CREATE ROW POLICY `tenant` ON `omni_testclickhouse21dump`.`src`
< result
< column "CREATE ROW POLICY tenant ON omni_testclickhouse21dump.src" "String" "string"
< row
: string
| CREATE ROW POLICY tenant ON omni_testclickhouse21dump.src FOR SELECT USING name != '' TO omni_dump_reader
> exec
| DROP DATABASE IF EXISTS `omni_testclickhouse21dump`
< ok 0 -
> exec
| CREATE DATABASE `omni_testclickhouse21dump`
< ok 0 -
> exec
| DROP ROW POLICY `odd policy` ON `omni_testclickhouse21dump`.`src`
< ok 0 -
> exec
| DROP ROW POLICY `tenant` ON `omni_testclickhouse21dump`.`src`
< ok 0 -
> exec
| --
| -- Table structure for `.events`
| --
| CREATE TABLE omni_testclickhouse21dump.`.events`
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
| CREATE TABLE omni_testclickhouse21dump.`.innerXid.events`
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
| CREATE TABLE omni_testclickhouse21dump.`line\nbreak`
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
| CREATE TABLE omni_testclickhouse21dump.`odd-name`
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
| CREATE TABLE omni_testclickhouse21dump.src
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
| CREATE TABLE omni_testclickhouse21dump.target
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
| CREATE DICTIONARY omni_testclickhouse21dump.dict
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
| -- Dictionary structure for `mv_dict`
| --
| CREATE DICTIONARY omni_testclickhouse21dump.mv_dict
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
| -- Dictionary structure for `view_dict`
| --
| CREATE DICTIONARY omni_testclickhouse21dump.view_dict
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
| -- View structure for `a_first`
| --
| CREATE VIEW omni_testclickhouse21dump.a_first
| (
|     `id` UInt64
| ) AS
| SELECT id
| FROM omni_testclickhouse21dump.v_names;
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_bridge`
| --
| CREATE VIEW omni_testclickhouse21dump.v_bridge
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.mv_base;
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_names`
| --
| CREATE VIEW omni_testclickhouse21dump.v_names
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.src;
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_source`
| --
| CREATE VIEW omni_testclickhouse21dump.v_source
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.src;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_after`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_after TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'y' AS name
| FROM omni_testclickhouse21dump.`nl\nmv`;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_dict`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_dict TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'z' AS name
| FROM omni_testclickhouse21dump.dict_table;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_top`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_top TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     name
| FROM omni_testclickhouse21dump.v_bridge;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `dict_table`
| --
| CREATE TABLE omni_testclickhouse21dump.dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21dump.dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `mv_base`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.mv_base TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'omni_testclickhouse21dump.a_top' AS name
| FROM omni_testclickhouse21dump.src;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `nl\nmv`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.`nl\nmv` TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'x' AS name
| FROM omni_testclickhouse21dump.src;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `view_dict_table`
| --
| CREATE TABLE omni_testclickhouse21dump.view_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21dump.view_dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `z_src_mv`
| --
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.z_src_mv TO omni_testclickhouse21dump.target
| (
|     `id` UInt64,
|     `name` String
| ) AS
| SELECT
|     id,
|     'm' AS name
| FROM omni_testclickhouse21dump.src;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `a_mv_dict_table`
| --
| CREATE TABLE omni_testclickhouse21dump.a_mv_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testclickhouse21dump.mv_dict');
< ok 0 -
> exec
|
|
| --
| -- Row policy structure for `odd policy` ON `omni_testclickhouse21dump`.`src`
| --
| CREATE ROW POLICY OR REPLACE `odd policy` ON omni_testclickhouse21dump.src AS restrictive FOR SELECT USING id > 0 TO ALL EXCEPT omni_dump_reader;
< ok 0 -
> exec
|
|
| --
| -- Row policy structure for `tenant` ON `omni_testclickhouse21dump`.`src`
| --
| CREATE ROW POLICY OR REPLACE tenant ON omni_testclickhouse21dump.src FOR SELECT USING name != '' TO omni_dump_reader;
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
| CREATE TABLE omni_testclickhouse21dump.`.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| .innerXid.events
: string
| CREATE TABLE omni_testclickhouse21dump.`.innerXid.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| a_after
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_after TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, 'y' AS name FROM omni_testclickhouse21dump.`nl\nmv`
< row
: string
| a_dict
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_dict TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, 'z' AS name FROM omni_testclickhouse21dump.dict_table
< row
: string
| a_first
: string
| CREATE VIEW omni_testclickhouse21dump.a_first (`id` UInt64) AS SELECT id FROM omni_testclickhouse21dump.v_names
< row
: string
| a_mv_dict_table
: string
| CREATE TABLE omni_testclickhouse21dump.a_mv_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21dump.mv_dict')
< row
: string
| a_top
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.a_top TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21dump.v_bridge
< row
: string
| dict
: string
| CREATE DICTIONARY omni_testclickhouse21dump.dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| dict_table
: string
| CREATE TABLE omni_testclickhouse21dump.dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21dump.dict')
< row
: string
| line
| break
: string
| CREATE TABLE omni_testclickhouse21dump.`line\nbreak` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| mv_base
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.mv_base TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, 'omni_testclickhouse21dump.a_top' AS name FROM omni_testclickhouse21dump.src
< row
: string
| mv_dict
: string
| CREATE DICTIONARY omni_testclickhouse21dump.mv_dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| nl
| mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.`nl\nmv` TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, 'x' AS name FROM omni_testclickhouse21dump.src
< row
: string
| odd-name
: string
| CREATE TABLE omni_testclickhouse21dump.`odd-name` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| src
: string
| CREATE TABLE omni_testclickhouse21dump.src (`id` UInt64, `name` String, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 4096
< row
: string
| target
: string
| CREATE TABLE omni_testclickhouse21dump.target (`id` UInt64, `name` String) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| v_bridge
: string
| CREATE VIEW omni_testclickhouse21dump.v_bridge (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21dump.mv_base
< row
: string
| v_names
: string
| CREATE VIEW omni_testclickhouse21dump.v_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21dump.src
< row
: string
| v_source
: string
| CREATE VIEW omni_testclickhouse21dump.v_source (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testclickhouse21dump.src
< row
: string
| view_dict
: string
| CREATE DICTIONARY omni_testclickhouse21dump.view_dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'v_source')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| view_dict_table
: string
| CREATE TABLE omni_testclickhouse21dump.view_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testclickhouse21dump.view_dict')
< row
: string
| z_src_mv
: string
| CREATE MATERIALIZED VIEW omni_testclickhouse21dump.z_src_mv TO omni_testclickhouse21dump.target (`id` UInt64, `name` String) AS SELECT id, 'm' AS name FROM omni_testclickhouse21dump.src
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
