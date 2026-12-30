-- pin: default clickhouse/clickhouse-server:26.8.38.9 sha256:5d30ac138948b43fd928842be7da1dcd2de712d32ba6c42368ff5009ba2072ff 26.8.38.9

== TestDumpGaps/a_materialized_view's_inner_table default#1
> exec
| DROP DATABASE IF EXISTS `omni_gap_mv`
< ok 0 -
> exec
| CREATE DATABASE `omni_gap_mv`
< ok 0 -
> exec
| CREATE TABLE `omni_gap_mv`.src (id UInt64) ENGINE = MergeTree ORDER BY id
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW `omni_gap_mv`.mv ENGINE = MergeTree ORDER BY id AS SELECT id FROM `omni_gap_mv`.src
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
| omni_gap_mv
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
| .inner_id.1b845cdb-796c-40f7-ab0b-462ece9a21dd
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
> query
|
| 		SELECT table, name, default_kind, default_expression
| 		FROM system.columns
| 		WHERE database = $1 AND default_kind IN ('ALIAS', 'MATERIALIZED')
| 		ORDER BY table, name
: string
| omni_gap_mv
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
| omni_gap_mv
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
| .inner_id.1b845cdb-796c-40f7-ab0b-462ece9a21dd
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_gap_mv.`.inner_id.1b845cdb-796c-40f7-ab0b-462ece9a21dd` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| mv
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_gap_mv.mv (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192 AS SELECT id FROM omni_gap_mv.src
: string
| SELECT id
| FROM omni_gap_mv.src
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
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_gap_mv.src (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| id
: string
| id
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
| omni_gap_mv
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
| omni_gap_mv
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
| omni_gap_mv
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_gap_mv`
< ok 0 -
> exec
| CREATE DATABASE `omni_gap_mv`
< ok 0 -
> begin
< ok
> exec
| --
| -- Table structure for `src`
| --
| CREATE TABLE `omni_gap_mv`.`src`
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
| -- Materialized view structure for `mv`
| --
| CREATE MATERIALIZED VIEW `omni_gap_mv`.`mv`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
| AS SELECT id
| FROM omni_gap_mv.src;
< ok 0 -
> commit
< ok
> query
| SELECT count() FROM system.tables WHERE database = ? AND name NOT LIKE '.%'
: string
| omni_gap_mv
< result
< column "count()" "UInt64" "uint64"
< row
: uint64 2
> query
| SELECT count() FROM system.tables WHERE database = ? AND name LIKE '.%'
: string
| omni_gap_mv
< result
< column "count()" "UInt64" "uint64"
< row
: uint64 1

== TestDumpGaps/the_database_itself default#1
> exec
| DROP DATABASE IF EXISTS `omni_gap_database`
< ok 0 -
> exec
| CREATE DATABASE `omni_gap_database` ENGINE = Atomic COMMENT 'a comment the dump leaves out'
< ok 0 -
> exec
| CREATE TABLE `omni_gap_database`.t (id UInt64) ENGINE = MergeTree ORDER BY id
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
| omni_gap_database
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
| t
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
| omni_gap_database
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
| omni_gap_database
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
| t
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_gap_database.t (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| id
: string
| id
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
| omni_gap_database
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
| omni_gap_database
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
| omni_gap_database
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_gap_database`
< ok 0 -
> exec
| CREATE DATABASE `omni_gap_database`
< ok 0 -
> begin
< ok
> exec
| --
| -- Table structure for `t`
| --
| CREATE TABLE `omni_gap_database`.`t`
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> commit
< ok
> query
| SELECT comment FROM system.databases WHERE name = ?
: string
| omni_gap_database
< result
< column "comment" "String" "string"
< row
: string
|
