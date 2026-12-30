-- pin: default clickhouse/clickhouse-server:26.8.38.9 sha256:5d30ac138948b43fd928842be7da1dcd2de712d32ba6c42368ff5009ba2072ff 26.8.38.9

== TestDumpRestoresExperimental default#1
> exec
| SET allow_experimental_time_series_table = 1;
< ok 0 -
> exec
|
| SET allow_experimental_window_view = 1;
< ok 0 -
> exec
|
| SET allow_experimental_analyzer = 0;
< ok 0 -
> exec
|
| CREATE TABLE metrics ENGINE = TimeSeries;
< ok 0 -
> exec
|
| CREATE TABLE events (ts DateTime, id UInt64) ENGINE = MergeTree ORDER BY ts;
< ok 0 -
> exec
|
| CREATE TABLE counts (c UInt64, w DateTime) ENGINE = MergeTree ORDER BY w;
< ok 0 -
> exec
|
| CREATE WINDOW VIEW own ENGINE = Memory WATERMARK = STRICTLY_ASCENDING ALLOWED_LATENESS = INTERVAL '2' SECOND AS SELECT count() AS c, tumbleStart(w_id) AS w FROM events GROUP BY tumble(ts, INTERVAL '10' SECOND) AS w_id;
< ok 0 -
> exec
|
| CREATE WINDOW VIEW forward TO counts INNER ENGINE = MergeTree ORDER BY tuple() AS SELECT count() AS c, tumbleStart(w_id) AS w FROM events GROUP BY tumble(ts, INTERVAL '10' SECOND) AS w_id;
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
| omni_testdumprestoresexperimental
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
| .inner.65944a44-cb4a-4f0b-aa83-2ea140f89235
: string
| windowID(ts, toIntervalSecond('10'))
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
| .inner.65944a44-cb4a-4f0b-aa83-2ea140f89235
: string
| count()
: uint64 2
: string
|
: string
| 0
: string
| AggregateFunction(count)
: string
|
: string
|
: string
|
< row
: string
| .inner.90641046-14ed-480d-908d-0e598fb74aba
: string
| windowID(ts, toIntervalSecond('10'))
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
| .inner.90641046-14ed-480d-908d-0e598fb74aba
: string
| count()
: uint64 2
: string
|
: string
| 0
: string
| AggregateFunction(count)
: string
|
: string
|
: string
|
< row
: string
| .inner.target.90641046-14ed-480d-908d-0e598fb74aba
: string
| c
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
| .inner.target.90641046-14ed-480d-908d-0e598fb74aba
: string
| w
: uint64 2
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
| .inner_id.metrics.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| metric_family_name
: uint64 1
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
| .inner_id.metrics.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| type
: uint64 2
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
| .inner_id.metrics.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| unit
: uint64 3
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
| .inner_id.metrics.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| help
: uint64 4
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
| .inner_id.recentsamples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| Tuple(UInt64, UUID)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.recentsamples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| timestamp
: uint64 2
: string
|
: string
| 0
: string
| DateTime64(3)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.recentsamples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| value
: uint64 3
: string
|
: string
| 0
: string
| Float64
: string
|
: string
|
: string
|
< row
: string
| .inner_id.samples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| Tuple(UInt64, UUID)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.samples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| timestamp
: uint64 2
: string
|
: string
| 0
: string
| DateTime64(3)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.samples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| value
: uint64 3
: string
|
: string
| 0
: string
| Float64
: string
|
: string
|
: string
|
< row
: string
| .inner_id.tags.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| id
: uint64 1
: string
| tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags)))
: string
| 0
: string
| Tuple(UInt64, UUID)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.tags.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| metric_name
: uint64 2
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
| .inner_id.tags.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| tags
: uint64 3
: string
|
: string
| 0
: string
| Map(LowCardinality(String), String)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.tags.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| min_time
: uint64 4
: string
|
: string
| 0
: string
| SimpleAggregateFunction(min, Nullable(DateTime64(3)))
: string
|
: string
|
: string
|
< row
: string
| .inner_id.tags.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| max_time
: uint64 5
: string
|
: string
| 0
: string
| SimpleAggregateFunction(max, Nullable(DateTime64(3)))
: string
|
: string
|
: string
|
< row
: string
| counts
: string
| c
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
| counts
: string
| w
: uint64 2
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
| events
: string
| ts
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
| events
: string
| id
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
| forward
: string
| c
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
| forward
: string
| w
: uint64 2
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
| metrics
: string
| metric_name
: uint64 1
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
| metrics
: string
| tags
: uint64 2
: string
|
: string
| 0
: string
| Map(String, String)
: string
|
: string
|
: string
|
< row
: string
| metrics
: string
| time_series
: uint64 3
: string
|
: string
| 0
: string
| Array(Tuple(DateTime64(3), Float64))
: string
|
: string
|
: string
|
< row
: string
| metrics
: string
| metric_family
: uint64 4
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
| metrics
: string
| type
: uint64 5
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
| metrics
: string
| unit
: uint64 6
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
| metrics
: string
| help
: uint64 7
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
| own
: string
| c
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
| own
: string
| w
: uint64 2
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
> query
|
| 		SELECT table, name, default_kind, default_expression
| 		FROM system.columns
| 		WHERE database = $1 AND default_kind IN ('ALIAS', 'MATERIALIZED')
| 		ORDER BY table, name
: string
| omni_testdumprestoresexperimental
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
| 			create_table_query,
| 			if(as_select = '', '', ifNull(formatQueryOrNull(as_select), as_select)),
| 			comment,
| 			sorting_key,
| 			primary_key
| 		FROM system.tables
| 		WHERE database = $1
| 		ORDER BY name
: string
| omni_testdumprestoresexperimental
< result
< column "name" "String" "string"
< column "engine" "String" "string"
< column "ifNull(total_rows, 0)" "UInt64" "uint64"
< column "ifNull(total_bytes, 0)" "UInt64" "uint64"
< column "create_table_query" "String" "string"
< column "if(equals(as_select, ''), '', ifNull(formatQueryOrNull(as_select), as_select))" "String" "string"
< column "comment" "String" "string"
< column "sorting_key" "String" "string"
< column "primary_key" "String" "string"
< row
: string
| .inner.65944a44-cb4a-4f0b-aa83-2ea140f89235
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.65944a44-cb4a-4f0b-aa83-2ea140f89235` (`windowID(ts, toIntervalSecond('10'))` UInt32, `count()` AggregateFunction(count)) ENGINE = MergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
: string
|
: string
|
: string
|
: string
|
< row
: string
| .inner.90641046-14ed-480d-908d-0e598fb74aba
: string
| AggregatingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.90641046-14ed-480d-908d-0e598fb74aba` (`windowID(ts, toIntervalSecond('10'))` UInt32, `count()` AggregateFunction(count)) ENGINE = AggregatingMergeTree ORDER BY `windowID(ts, toIntervalSecond('10'))` SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| `windowID(ts, toIntervalSecond('10'))`
: string
| `windowID(ts, toIntervalSecond('10'))`
< row
: string
| .inner.target.90641046-14ed-480d-908d-0e598fb74aba
: string
| Memory
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.target.90641046-14ed-480d-908d-0e598fb74aba` (`c` UInt64, `w` DateTime) ENGINE = Memory
: string
|
: string
|
: string
|
: string
|
< row
: string
| .inner_id.metrics.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| ReplacingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.metrics.9c6cff13-d9f4-4263-8c05-284d1ddb8c41` (`metric_family_name` String, `type` LowCardinality(String), `unit` LowCardinality(String), `help` String) ENGINE = ReplacingMergeTree ORDER BY metric_family_name SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| metric_family_name
: string
| metric_family_name
< row
: string
| .inner_id.recentsamples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.recentsamples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41` (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) ENGINE = MergeTree PARTITION BY toStartOfInterval(toDateTime(timestamp), toIntervalHour(5)) ORDER BY (id, timestamp) TTL toDateTime(timestamp) + toIntervalSecond(345600) SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1
: string
|
: string
|
: string
| id, timestamp
: string
| id, timestamp
< row
: string
| .inner_id.samples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.samples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41` (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) ENGINE = MergeTree ORDER BY (id, timestamp) SETTINGS index_granularity = 32768
: string
|
: string
|
: string
| id, timestamp
: string
| id, timestamp
< row
: string
| .inner_id.tags.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| AggregatingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.tags.9c6cff13-d9f4-4263-8c05-284d1ddb8c41` (`id` Tuple(UInt64, UUID) DEFAULT tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags))), `metric_name` LowCardinality(String), `tags` Map(LowCardinality(String), String), `min_time` SimpleAggregateFunction(min, Nullable(DateTime64(3))), `max_time` SimpleAggregateFunction(max, Nullable(DateTime64(3)))) ENGINE = AggregatingMergeTree PRIMARY KEY metric_name ORDER BY tuple(metric_name, id) SETTINGS index_granularity = 8192, allow_dimensions_outside_sorting_key = 1
: string
|
: string
|
: string
| metric_name, id
: string
| metric_name
< row
: string
| counts
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.counts (`c` UInt64, `w` DateTime) ENGINE = MergeTree ORDER BY w SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| w
: string
| w
< row
: string
| events
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.events (`ts` DateTime, `id` UInt64) ENGINE = MergeTree ORDER BY ts SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| ts
: string
| ts
< row
: string
| forward
: string
| WindowView
: uint64 0
: uint64 0
: string
| CREATE WINDOW VIEW omni_testdumprestoresexperimental.forward TO omni_testdumprestoresexperimental.counts (`c` UInt64, `w` DateTime) INNER ENGINE = MergeTree ORDER BY tuple() AS SELECT count() AS c, tumbleStart(w_id) AS w FROM omni_testdumprestoresexperimental.events GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
: string
| SELECT
|     count() AS c,
|     tumbleStart(w_id) AS w
| FROM omni_testdumprestoresexperimental.events
| GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
: string
|
: string
|
: string
|
< row
: string
| metrics
: string
| TimeSeries
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.metrics (`metric_name` String, `tags` Map(String, String), `time_series` Array(Tuple(DateTime64(3), Float64)), `metric_family` String, `type` String, `unit` String, `help` String) ENGINE = TimeSeries SETTINGS recent_samples_ttl_seconds = 345600 SAMPLES INNER COLUMNS (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) SAMPLES INNER ENGINE = MergeTree ORDER BY (id, timestamp) SETTINGS index_granularity = 32768 TAGS INNER COLUMNS (`id` Tuple(UInt64, UUID) DEFAULT tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags))), `metric_name` LowCardinality(String), `tags` Map(LowCardinality(String), String), `min_time` SimpleAggregateFunction(min, Nullable(DateTime64(3))), `max_time` SimpleAggregateFunction(max, Nullable(DateTime64(3)))) TAGS INNER ENGINE = AggregatingMergeTree PRIMARY KEY metric_name ORDER BY tuple(metric_name, id) SETTINGS index_granularity = 8192, allow_dimensions_outside_sorting_key = 1 METRICS INNER COLUMNS (`metric_family_name` String, `type` LowCardinality(String), `unit` LowCardinality(String), `help` String) METRICS INNER ENGINE = ReplacingMergeTree ORDER BY metric_family_name RECENT SAMPLES INNER COLUMNS (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) RECENT SAMPLES INNER ENGINE = MergeTree PARTITION BY toStartOfInterval(toDateTime(timestamp), toIntervalHour(5)) ORDER BY (id, timestamp) TTL toDateTime(timestamp) + toIntervalSecond(345600) SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1
: string
|
: string
|
: string
|
: string
|
< row
: string
| own
: string
| WindowView
: uint64 0
: uint64 0
: string
| CREATE WINDOW VIEW omni_testdumprestoresexperimental.own (`c` UInt64, `w` DateTime) ENGINE = Memory WATERMARK STRICTLY_ASCENDING ALLOWED_LATENESS toIntervalSecond('2') AS SELECT count() AS c, tumbleStart(w_id) AS w FROM omni_testdumprestoresexperimental.events GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
: string
| SELECT
|     count() AS c,
|     tumbleStart(w_id) AS w
| FROM omni_testdumprestoresexperimental.events
| GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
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
| omni_testdumprestoresexperimental
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< column "expr" "String" "string"
< column "granularity" "UInt64" "uint64"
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
| omni_testdumprestoresexperimental
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> query
| SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() ORDER BY name
< result
< column "name" "String" "string"
< column "create_table_query" "String" "string"
< row
: string
| .inner.65944a44-cb4a-4f0b-aa83-2ea140f89235
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.65944a44-cb4a-4f0b-aa83-2ea140f89235` (`windowID(ts, toIntervalSecond('10'))` UInt32, `count()` AggregateFunction(count)) ENGINE = MergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
< row
: string
| .inner.90641046-14ed-480d-908d-0e598fb74aba
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.90641046-14ed-480d-908d-0e598fb74aba` (`windowID(ts, toIntervalSecond('10'))` UInt32, `count()` AggregateFunction(count)) ENGINE = AggregatingMergeTree ORDER BY `windowID(ts, toIntervalSecond('10'))` SETTINGS index_granularity = 8192
< row
: string
| .inner.target.90641046-14ed-480d-908d-0e598fb74aba
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.target.90641046-14ed-480d-908d-0e598fb74aba` (`c` UInt64, `w` DateTime) ENGINE = Memory
< row
: string
| .inner_id.metrics.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.metrics.9c6cff13-d9f4-4263-8c05-284d1ddb8c41` (`metric_family_name` String, `type` LowCardinality(String), `unit` LowCardinality(String), `help` String) ENGINE = ReplacingMergeTree ORDER BY metric_family_name SETTINGS index_granularity = 8192
< row
: string
| .inner_id.recentsamples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.recentsamples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41` (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) ENGINE = MergeTree PARTITION BY toStartOfInterval(toDateTime(timestamp), toIntervalHour(5)) ORDER BY (id, timestamp) TTL toDateTime(timestamp) + toIntervalSecond(345600) SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1
< row
: string
| .inner_id.samples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.samples.9c6cff13-d9f4-4263-8c05-284d1ddb8c41` (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) ENGINE = MergeTree ORDER BY (id, timestamp) SETTINGS index_granularity = 32768
< row
: string
| .inner_id.tags.9c6cff13-d9f4-4263-8c05-284d1ddb8c41
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.tags.9c6cff13-d9f4-4263-8c05-284d1ddb8c41` (`id` Tuple(UInt64, UUID) DEFAULT tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags))), `metric_name` LowCardinality(String), `tags` Map(LowCardinality(String), String), `min_time` SimpleAggregateFunction(min, Nullable(DateTime64(3))), `max_time` SimpleAggregateFunction(max, Nullable(DateTime64(3)))) ENGINE = AggregatingMergeTree PRIMARY KEY metric_name ORDER BY tuple(metric_name, id) SETTINGS index_granularity = 8192, allow_dimensions_outside_sorting_key = 1
< row
: string
| counts
: string
| CREATE TABLE omni_testdumprestoresexperimental.counts (`c` UInt64, `w` DateTime) ENGINE = MergeTree ORDER BY w SETTINGS index_granularity = 8192
< row
: string
| events
: string
| CREATE TABLE omni_testdumprestoresexperimental.events (`ts` DateTime, `id` UInt64) ENGINE = MergeTree ORDER BY ts SETTINGS index_granularity = 8192
< row
: string
| forward
: string
| CREATE WINDOW VIEW omni_testdumprestoresexperimental.forward TO omni_testdumprestoresexperimental.counts (`c` UInt64, `w` DateTime) INNER ENGINE = MergeTree ORDER BY tuple() AS SELECT count() AS c, tumbleStart(w_id) AS w FROM omni_testdumprestoresexperimental.events GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
< row
: string
| metrics
: string
| CREATE TABLE omni_testdumprestoresexperimental.metrics (`metric_name` String, `tags` Map(String, String), `time_series` Array(Tuple(DateTime64(3), Float64)), `metric_family` String, `type` String, `unit` String, `help` String) ENGINE = TimeSeries SETTINGS recent_samples_ttl_seconds = 345600 SAMPLES INNER COLUMNS (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) SAMPLES INNER ENGINE = MergeTree ORDER BY (id, timestamp) SETTINGS index_granularity = 32768 TAGS INNER COLUMNS (`id` Tuple(UInt64, UUID) DEFAULT tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags))), `metric_name` LowCardinality(String), `tags` Map(LowCardinality(String), String), `min_time` SimpleAggregateFunction(min, Nullable(DateTime64(3))), `max_time` SimpleAggregateFunction(max, Nullable(DateTime64(3)))) TAGS INNER ENGINE = AggregatingMergeTree PRIMARY KEY metric_name ORDER BY tuple(metric_name, id) SETTINGS index_granularity = 8192, allow_dimensions_outside_sorting_key = 1 METRICS INNER COLUMNS (`metric_family_name` String, `type` LowCardinality(String), `unit` LowCardinality(String), `help` String) METRICS INNER ENGINE = ReplacingMergeTree ORDER BY metric_family_name RECENT SAMPLES INNER COLUMNS (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) RECENT SAMPLES INNER ENGINE = MergeTree PARTITION BY toStartOfInterval(toDateTime(timestamp), toIntervalHour(5)) ORDER BY (id, timestamp) TTL toDateTime(timestamp) + toIntervalSecond(345600) SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1
< row
: string
| own
: string
| CREATE WINDOW VIEW omni_testdumprestoresexperimental.own (`c` UInt64, `w` DateTime) ENGINE = Memory WATERMARK STRICTLY_ASCENDING ALLOWED_LATENESS toIntervalSecond('2') AS SELECT count() AS c, tumbleStart(w_id) AS w FROM omni_testdumprestoresexperimental.events GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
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
| omni_testdumprestoresexperimental
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_testdumprestoresexperimental`
< ok 0 -
> exec
| CREATE DATABASE `omni_testdumprestoresexperimental`
< ok 0 -
> begin
< ok
> exec
| --
| -- Table structure for `counts`
| --
| CREATE TABLE `omni_testdumprestoresexperimental`.`counts`
| (
|     `c` UInt64,
|     `w` DateTime
| )
| ENGINE = MergeTree
| ORDER BY w
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `events`
| --
| CREATE TABLE `omni_testdumprestoresexperimental`.`events`
| (
|     `ts` DateTime,
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY ts
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `metrics`
| --
| CREATE TABLE `omni_testdumprestoresexperimental`.`metrics`
| (
|     `metric_name` String,
|     `tags` Map(String, String),
|     `time_series` Array(Tuple(DateTime64(3), Float64)),
|     `metric_family` String,
|     `type` String,
|     `unit` String,
|     `help` String
| )
| ENGINE = TimeSeries
| SETTINGS recent_samples_ttl_seconds = 345600
| SAMPLES INNER COLUMNS (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) SAMPLES INNER ENGINE = MergeTree ORDER BY (id, timestamp) SETTINGS index_granularity = 32768 TAGS INNER COLUMNS (`id` Tuple(UInt64, UUID) DEFAULT tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags))), `metric_name` LowCardinality(String), `tags` Map(LowCardinality(String), String), `min_time` SimpleAggregateFunction(min, Nullable(DateTime64(3))), `max_time` SimpleAggregateFunction(max, Nullable(DateTime64(3)))) TAGS INNER ENGINE = AggregatingMergeTree PRIMARY KEY metric_name ORDER BY tuple(metric_name, id) SETTINGS index_granularity = 8192, allow_dimensions_outside_sorting_key = 1 METRICS INNER COLUMNS (`metric_family_name` String, `type` LowCardinality(String), `unit` LowCardinality(String), `help` String) METRICS INNER ENGINE = ReplacingMergeTree ORDER BY metric_family_name RECENT SAMPLES INNER COLUMNS (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) RECENT SAMPLES INNER ENGINE = MergeTree PARTITION BY toStartOfInterval(toDateTime(timestamp), toIntervalHour(5)) ORDER BY (id, timestamp) TTL toDateTime(timestamp) + toIntervalSecond(345600) SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `forward`
| --
| CREATE WINDOW VIEW `omni_testdumprestoresexperimental`.`forward` TO omni_testdumprestoresexperimental.counts
| (
|     `c` UInt64,
|     `w` DateTime
| )
| INNER ENGINE = MergeTree ORDER BY tuple()
| AS SELECT
|     count() AS c,
|     tumbleStart(w_id) AS w
| FROM omni_testdumprestoresexperimental.events
| GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `own`
| --
| CREATE WINDOW VIEW `omni_testdumprestoresexperimental`.`own`
| (
|     `c` UInt64,
|     `w` DateTime
| )
| ENGINE = Memory
| WATERMARK = STRICTLY_ASCENDING
| ALLOWED_LATENESS = toIntervalSecond('2')
| AS SELECT
|     count() AS c,
|     tumbleStart(w_id) AS w
| FROM omni_testdumprestoresexperimental.events
| GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id;
< ok 0 -
> commit
< ok
> query
| SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() ORDER BY name
< result
< column "name" "String" "string"
< column "create_table_query" "String" "string"
< row
: string
| .inner.50b28222-b4ec-4644-83fd-ca45c4aa8991
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.50b28222-b4ec-4644-83fd-ca45c4aa8991` (`windowID(ts, toIntervalSecond('10'))` UInt32, `count()` AggregateFunction(count)) ENGINE = AggregatingMergeTree ORDER BY `windowID(ts, toIntervalSecond('10'))` SETTINGS index_granularity = 8192
< row
: string
| .inner.b07dd16a-6eb7-4264-aa42-677d3d70598f
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.b07dd16a-6eb7-4264-aa42-677d3d70598f` (`windowID(ts, toIntervalSecond('10'))` UInt32, `count()` AggregateFunction(count)) ENGINE = MergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
< row
: string
| .inner.target.50b28222-b4ec-4644-83fd-ca45c4aa8991
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.target.50b28222-b4ec-4644-83fd-ca45c4aa8991` (`c` UInt64, `w` DateTime) ENGINE = Memory
< row
: string
| .inner_id.metrics.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.metrics.20c13c22-8aaa-4aff-93b7-2de4c6a36a95` (`metric_family_name` String, `type` LowCardinality(String), `unit` LowCardinality(String), `help` String) ENGINE = ReplacingMergeTree ORDER BY metric_family_name SETTINGS index_granularity = 8192
< row
: string
| .inner_id.recentsamples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.recentsamples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95` (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) ENGINE = MergeTree PARTITION BY toStartOfInterval(toDateTime(timestamp), toIntervalHour(5)) ORDER BY (id, timestamp) TTL toDateTime(timestamp) + toIntervalSecond(345600) SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1
< row
: string
| .inner_id.samples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.samples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95` (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) ENGINE = MergeTree ORDER BY (id, timestamp) SETTINGS index_granularity = 32768
< row
: string
| .inner_id.tags.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.tags.20c13c22-8aaa-4aff-93b7-2de4c6a36a95` (`id` Tuple(UInt64, UUID) DEFAULT tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags))), `metric_name` LowCardinality(String), `tags` Map(LowCardinality(String), String), `min_time` SimpleAggregateFunction(min, Nullable(DateTime64(3))), `max_time` SimpleAggregateFunction(max, Nullable(DateTime64(3)))) ENGINE = AggregatingMergeTree PRIMARY KEY metric_name ORDER BY tuple(metric_name, id) SETTINGS index_granularity = 8192, allow_dimensions_outside_sorting_key = 1
< row
: string
| counts
: string
| CREATE TABLE omni_testdumprestoresexperimental.counts (`c` UInt64, `w` DateTime) ENGINE = MergeTree ORDER BY w SETTINGS index_granularity = 8192
< row
: string
| events
: string
| CREATE TABLE omni_testdumprestoresexperimental.events (`ts` DateTime, `id` UInt64) ENGINE = MergeTree ORDER BY ts SETTINGS index_granularity = 8192
< row
: string
| forward
: string
| CREATE WINDOW VIEW omni_testdumprestoresexperimental.forward TO omni_testdumprestoresexperimental.counts (`c` UInt64, `w` DateTime) INNER ENGINE = MergeTree ORDER BY tuple() AS SELECT count() AS c, tumbleStart(w_id) AS w FROM omni_testdumprestoresexperimental.events GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
< row
: string
| metrics
: string
| CREATE TABLE omni_testdumprestoresexperimental.metrics (`metric_name` String, `tags` Map(String, String), `time_series` Array(Tuple(DateTime64(3), Float64)), `metric_family` String, `type` String, `unit` String, `help` String) ENGINE = TimeSeries SETTINGS recent_samples_ttl_seconds = 345600 SAMPLES INNER COLUMNS (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) SAMPLES INNER ENGINE = MergeTree ORDER BY (id, timestamp) SETTINGS index_granularity = 32768 TAGS INNER COLUMNS (`id` Tuple(UInt64, UUID) DEFAULT tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags))), `metric_name` LowCardinality(String), `tags` Map(LowCardinality(String), String), `min_time` SimpleAggregateFunction(min, Nullable(DateTime64(3))), `max_time` SimpleAggregateFunction(max, Nullable(DateTime64(3)))) TAGS INNER ENGINE = AggregatingMergeTree PRIMARY KEY metric_name ORDER BY tuple(metric_name, id) SETTINGS index_granularity = 8192, allow_dimensions_outside_sorting_key = 1 METRICS INNER COLUMNS (`metric_family_name` String, `type` LowCardinality(String), `unit` LowCardinality(String), `help` String) METRICS INNER ENGINE = ReplacingMergeTree ORDER BY metric_family_name RECENT SAMPLES INNER COLUMNS (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) RECENT SAMPLES INNER ENGINE = MergeTree PARTITION BY toStartOfInterval(toDateTime(timestamp), toIntervalHour(5)) ORDER BY (id, timestamp) TTL toDateTime(timestamp) + toIntervalSecond(345600) SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1
< row
: string
| own
: string
| CREATE WINDOW VIEW omni_testdumprestoresexperimental.own (`c` UInt64, `w` DateTime) ENGINE = Memory WATERMARK STRICTLY_ASCENDING ALLOWED_LATENESS toIntervalSecond('2') AS SELECT count() AS c, tumbleStart(w_id) AS w FROM omni_testdumprestoresexperimental.events GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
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
| omni_testdumprestoresexperimental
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
| .inner.50b28222-b4ec-4644-83fd-ca45c4aa8991
: string
| windowID(ts, toIntervalSecond('10'))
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
| .inner.50b28222-b4ec-4644-83fd-ca45c4aa8991
: string
| count()
: uint64 2
: string
|
: string
| 0
: string
| AggregateFunction(count)
: string
|
: string
|
: string
|
< row
: string
| .inner.b07dd16a-6eb7-4264-aa42-677d3d70598f
: string
| windowID(ts, toIntervalSecond('10'))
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
| .inner.b07dd16a-6eb7-4264-aa42-677d3d70598f
: string
| count()
: uint64 2
: string
|
: string
| 0
: string
| AggregateFunction(count)
: string
|
: string
|
: string
|
< row
: string
| .inner.target.50b28222-b4ec-4644-83fd-ca45c4aa8991
: string
| c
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
| .inner.target.50b28222-b4ec-4644-83fd-ca45c4aa8991
: string
| w
: uint64 2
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
| .inner_id.metrics.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| metric_family_name
: uint64 1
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
| .inner_id.metrics.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| type
: uint64 2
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
| .inner_id.metrics.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| unit
: uint64 3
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
| .inner_id.metrics.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| help
: uint64 4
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
| .inner_id.recentsamples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| Tuple(UInt64, UUID)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.recentsamples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| timestamp
: uint64 2
: string
|
: string
| 0
: string
| DateTime64(3)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.recentsamples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| value
: uint64 3
: string
|
: string
| 0
: string
| Float64
: string
|
: string
|
: string
|
< row
: string
| .inner_id.samples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| id
: uint64 1
: string
|
: string
| 0
: string
| Tuple(UInt64, UUID)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.samples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| timestamp
: uint64 2
: string
|
: string
| 0
: string
| DateTime64(3)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.samples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| value
: uint64 3
: string
|
: string
| 0
: string
| Float64
: string
|
: string
|
: string
|
< row
: string
| .inner_id.tags.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| id
: uint64 1
: string
| tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags)))
: string
| 0
: string
| Tuple(UInt64, UUID)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.tags.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| metric_name
: uint64 2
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
| .inner_id.tags.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| tags
: uint64 3
: string
|
: string
| 0
: string
| Map(LowCardinality(String), String)
: string
|
: string
|
: string
|
< row
: string
| .inner_id.tags.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| min_time
: uint64 4
: string
|
: string
| 0
: string
| SimpleAggregateFunction(min, Nullable(DateTime64(3)))
: string
|
: string
|
: string
|
< row
: string
| .inner_id.tags.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| max_time
: uint64 5
: string
|
: string
| 0
: string
| SimpleAggregateFunction(max, Nullable(DateTime64(3)))
: string
|
: string
|
: string
|
< row
: string
| counts
: string
| c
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
| counts
: string
| w
: uint64 2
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
| events
: string
| ts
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
| events
: string
| id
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
| forward
: string
| c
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
| forward
: string
| w
: uint64 2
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
| metrics
: string
| metric_name
: uint64 1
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
| metrics
: string
| tags
: uint64 2
: string
|
: string
| 0
: string
| Map(String, String)
: string
|
: string
|
: string
|
< row
: string
| metrics
: string
| time_series
: uint64 3
: string
|
: string
| 0
: string
| Array(Tuple(DateTime64(3), Float64))
: string
|
: string
|
: string
|
< row
: string
| metrics
: string
| metric_family
: uint64 4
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
| metrics
: string
| type
: uint64 5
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
| metrics
: string
| unit
: uint64 6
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
| metrics
: string
| help
: uint64 7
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
| own
: string
| c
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
| own
: string
| w
: uint64 2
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
> query
|
| 		SELECT table, name, default_kind, default_expression
| 		FROM system.columns
| 		WHERE database = $1 AND default_kind IN ('ALIAS', 'MATERIALIZED')
| 		ORDER BY table, name
: string
| omni_testdumprestoresexperimental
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
| 			create_table_query,
| 			if(as_select = '', '', ifNull(formatQueryOrNull(as_select), as_select)),
| 			comment,
| 			sorting_key,
| 			primary_key
| 		FROM system.tables
| 		WHERE database = $1
| 		ORDER BY name
: string
| omni_testdumprestoresexperimental
< result
< column "name" "String" "string"
< column "engine" "String" "string"
< column "ifNull(total_rows, 0)" "UInt64" "uint64"
< column "ifNull(total_bytes, 0)" "UInt64" "uint64"
< column "create_table_query" "String" "string"
< column "if(equals(as_select, ''), '', ifNull(formatQueryOrNull(as_select), as_select))" "String" "string"
< column "comment" "String" "string"
< column "sorting_key" "String" "string"
< column "primary_key" "String" "string"
< row
: string
| .inner.50b28222-b4ec-4644-83fd-ca45c4aa8991
: string
| AggregatingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.50b28222-b4ec-4644-83fd-ca45c4aa8991` (`windowID(ts, toIntervalSecond('10'))` UInt32, `count()` AggregateFunction(count)) ENGINE = AggregatingMergeTree ORDER BY `windowID(ts, toIntervalSecond('10'))` SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| `windowID(ts, toIntervalSecond('10'))`
: string
| `windowID(ts, toIntervalSecond('10'))`
< row
: string
| .inner.b07dd16a-6eb7-4264-aa42-677d3d70598f
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.b07dd16a-6eb7-4264-aa42-677d3d70598f` (`windowID(ts, toIntervalSecond('10'))` UInt32, `count()` AggregateFunction(count)) ENGINE = MergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
: string
|
: string
|
: string
|
: string
|
< row
: string
| .inner.target.50b28222-b4ec-4644-83fd-ca45c4aa8991
: string
| Memory
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner.target.50b28222-b4ec-4644-83fd-ca45c4aa8991` (`c` UInt64, `w` DateTime) ENGINE = Memory
: string
|
: string
|
: string
|
: string
|
< row
: string
| .inner_id.metrics.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| ReplacingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.metrics.20c13c22-8aaa-4aff-93b7-2de4c6a36a95` (`metric_family_name` String, `type` LowCardinality(String), `unit` LowCardinality(String), `help` String) ENGINE = ReplacingMergeTree ORDER BY metric_family_name SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| metric_family_name
: string
| metric_family_name
< row
: string
| .inner_id.recentsamples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.recentsamples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95` (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) ENGINE = MergeTree PARTITION BY toStartOfInterval(toDateTime(timestamp), toIntervalHour(5)) ORDER BY (id, timestamp) TTL toDateTime(timestamp) + toIntervalSecond(345600) SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1
: string
|
: string
|
: string
| id, timestamp
: string
| id, timestamp
< row
: string
| .inner_id.samples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.samples.20c13c22-8aaa-4aff-93b7-2de4c6a36a95` (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) ENGINE = MergeTree ORDER BY (id, timestamp) SETTINGS index_granularity = 32768
: string
|
: string
|
: string
| id, timestamp
: string
| id, timestamp
< row
: string
| .inner_id.tags.20c13c22-8aaa-4aff-93b7-2de4c6a36a95
: string
| AggregatingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.`.inner_id.tags.20c13c22-8aaa-4aff-93b7-2de4c6a36a95` (`id` Tuple(UInt64, UUID) DEFAULT tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags))), `metric_name` LowCardinality(String), `tags` Map(LowCardinality(String), String), `min_time` SimpleAggregateFunction(min, Nullable(DateTime64(3))), `max_time` SimpleAggregateFunction(max, Nullable(DateTime64(3)))) ENGINE = AggregatingMergeTree PRIMARY KEY metric_name ORDER BY tuple(metric_name, id) SETTINGS index_granularity = 8192, allow_dimensions_outside_sorting_key = 1
: string
|
: string
|
: string
| metric_name, id
: string
| metric_name
< row
: string
| counts
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.counts (`c` UInt64, `w` DateTime) ENGINE = MergeTree ORDER BY w SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| w
: string
| w
< row
: string
| events
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.events (`ts` DateTime, `id` UInt64) ENGINE = MergeTree ORDER BY ts SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| ts
: string
| ts
< row
: string
| forward
: string
| WindowView
: uint64 0
: uint64 0
: string
| CREATE WINDOW VIEW omni_testdumprestoresexperimental.forward TO omni_testdumprestoresexperimental.counts (`c` UInt64, `w` DateTime) INNER ENGINE = MergeTree ORDER BY tuple() AS SELECT count() AS c, tumbleStart(w_id) AS w FROM omni_testdumprestoresexperimental.events GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
: string
| SELECT
|     count() AS c,
|     tumbleStart(w_id) AS w
| FROM omni_testdumprestoresexperimental.events
| GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
: string
|
: string
|
: string
|
< row
: string
| metrics
: string
| TimeSeries
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoresexperimental.metrics (`metric_name` String, `tags` Map(String, String), `time_series` Array(Tuple(DateTime64(3), Float64)), `metric_family` String, `type` String, `unit` String, `help` String) ENGINE = TimeSeries SETTINGS recent_samples_ttl_seconds = 345600 SAMPLES INNER COLUMNS (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) SAMPLES INNER ENGINE = MergeTree ORDER BY (id, timestamp) SETTINGS index_granularity = 32768 TAGS INNER COLUMNS (`id` Tuple(UInt64, UUID) DEFAULT tuple(sipHash64(metric_name), reinterpretAsUUID(sipHash128(tags))), `metric_name` LowCardinality(String), `tags` Map(LowCardinality(String), String), `min_time` SimpleAggregateFunction(min, Nullable(DateTime64(3))), `max_time` SimpleAggregateFunction(max, Nullable(DateTime64(3)))) TAGS INNER ENGINE = AggregatingMergeTree PRIMARY KEY metric_name ORDER BY tuple(metric_name, id) SETTINGS index_granularity = 8192, allow_dimensions_outside_sorting_key = 1 METRICS INNER COLUMNS (`metric_family_name` String, `type` LowCardinality(String), `unit` LowCardinality(String), `help` String) METRICS INNER ENGINE = ReplacingMergeTree ORDER BY metric_family_name RECENT SAMPLES INNER COLUMNS (`id` Tuple(UInt64, UUID), `timestamp` DateTime64(3) CODEC(DoubleDelta, ZSTD(1)), `value` Float64 CODEC(ZSTD(3))) RECENT SAMPLES INNER ENGINE = MergeTree PARTITION BY toStartOfInterval(toDateTime(timestamp), toIntervalHour(5)) ORDER BY (id, timestamp) TTL toDateTime(timestamp) + toIntervalSecond(345600) SETTINGS index_granularity = 8192, ttl_only_drop_parts = 1
: string
|
: string
|
: string
|
: string
|
< row
: string
| own
: string
| WindowView
: uint64 0
: uint64 0
: string
| CREATE WINDOW VIEW omni_testdumprestoresexperimental.own (`c` UInt64, `w` DateTime) ENGINE = Memory WATERMARK STRICTLY_ASCENDING ALLOWED_LATENESS toIntervalSecond('2') AS SELECT count() AS c, tumbleStart(w_id) AS w FROM omni_testdumprestoresexperimental.events GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
: string
| SELECT
|     count() AS c,
|     tumbleStart(w_id) AS w
| FROM omni_testdumprestoresexperimental.events
| GROUP BY tumble(ts, toIntervalSecond('10')) AS w_id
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
| omni_testdumprestoresexperimental
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< column "expr" "String" "string"
< column "granularity" "UInt64" "uint64"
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
| omni_testdumprestoresexperimental
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
