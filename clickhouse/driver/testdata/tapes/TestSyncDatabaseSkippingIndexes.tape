-- pin: default clickhouse/clickhouse-server:26.8.38.9 sha256:5d30ac138948b43fd928842be7da1dcd2de712d32ba6c42368ff5009ba2072ff 26.8.38.9

== TestSyncDatabaseSkippingIndexes default#1
> exec
| CREATE TABLE a_many (
|   id UInt64,
|   url String,
|   body String,
|   INDEX z_url url TYPE bloom_filter GRANULARITY 4,
|   INDEX shared (id, lower(body)) TYPE minmax GRANULARITY 1,
|   INDEX b_body body TYPE set(100) GRANULARITY 2
| ) ENGINE = MergeTree ORDER BY id;
< ok 0 -
> exec
|
| CREATE TABLE b_none (id UInt64) ENGINE = MergeTree ORDER BY id;
< ok 0 -
> exec
|
| CREATE TABLE c_one (id UInt64, INDEX shared id TYPE minmax GRANULARITY 3) ENGINE = MergeTree ORDER BY (id, id % 8);
< ok 0 -
> exec
|
| CREATE TABLE d_no_key (id UInt64, INDEX only_index id TYPE minmax GRANULARITY 1) ENGINE = MergeTree ORDER BY tuple();
< ok 0 -
> exec
|
| CREATE VIEW e_view AS SELECT id FROM a_many;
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
| omni_testsyncdatabaseskippingindexes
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
| a_many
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
| a_many
: string
| url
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
| a_many
: string
| body
: uint64 3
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
| b_none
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
| c_one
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
| d_no_key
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
| e_view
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
> query
|
| 		SELECT table, name, default_kind, default_expression
| 		FROM system.columns
| 		WHERE database = $1 AND default_kind IN ('ALIAS', 'MATERIALIZED')
| 		ORDER BY table, name
: string
| omni_testsyncdatabaseskippingindexes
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
| omni_testsyncdatabaseskippingindexes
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
| a_many
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testsyncdatabaseskippingindexes.a_many (`id` UInt64, `url` String, `body` String, INDEX z_url url TYPE bloom_filter GRANULARITY 4, INDEX shared (id, lower(body)) TYPE minmax GRANULARITY 1, INDEX b_body body TYPE set(100) GRANULARITY 2) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| id
: string
| id
< row
: string
| b_none
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testsyncdatabaseskippingindexes.b_none (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| id
: string
| id
< row
: string
| c_one
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testsyncdatabaseskippingindexes.c_one (`id` UInt64, INDEX shared id TYPE minmax GRANULARITY 3) ENGINE = MergeTree ORDER BY (id, id % 8) SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| id, id % 8
: string
| id, id % 8
< row
: string
| d_no_key
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testsyncdatabaseskippingindexes.d_no_key (`id` UInt64, INDEX only_index id TYPE minmax GRANULARITY 1) ENGINE = MergeTree ORDER BY tuple() SETTINGS index_granularity = 8192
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
| e_view
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testsyncdatabaseskippingindexes.e_view (`id` UInt64) AS SELECT id FROM omni_testsyncdatabaseskippingindexes.a_many
: string
| SELECT id
| FROM omni_testsyncdatabaseskippingindexes.a_many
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
| omni_testsyncdatabaseskippingindexes
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< column "expr" "String" "string"
< column "granularity" "UInt64" "uint64"
< row
: string
| a_many
: string
| b_body
: string
| set
: string
| body
: uint64 2
< row
: string
| a_many
: string
| shared
: string
| minmax
: string
| id, lower(body)
: uint64 1
< row
: string
| a_many
: string
| z_url
: string
| bloom_filter
: string
| url
: uint64 4
< row
: string
| c_one
: string
| shared
: string
| minmax
: string
| id
: uint64 3
< row
: string
| d_no_key
: string
| only_index
: string
| minmax
: string
| id
: uint64 1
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
| omni_testsyncdatabaseskippingindexes
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
