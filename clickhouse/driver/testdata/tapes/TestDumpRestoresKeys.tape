-- pin: default clickhouse/clickhouse-server:26.8.38.9 sha256:5d30ac138948b43fd928842be7da1dcd2de712d32ba6c42368ff5009ba2072ff 26.8.38.9

== TestDumpRestoresKeys default#1
> exec
| SET allow_deprecated_syntax_for_merge_tree = 1;
< ok 0 -
> exec
|
| CREATE TABLE old (day Date, id UInt32, name String) ENGINE = MergeTree(day, (id, name), 8192);
< ok 0 -
> exec
|
| CREATE TABLE old_sampled (day Date, id UInt32) ENGINE = MergeTree(day, intHash32(id), (id, intHash32(id)), 4096);
< ok 0 -
> exec
|
| CREATE TABLE old_summing (day Date, id UInt32, c UInt64) ENGINE = SummingMergeTree(day, id, 8192, (c));
< ok 0 -
> exec
|
| CREATE TABLE primary_only (id UInt32, name String) ENGINE = MergeTree PRIMARY KEY (id, name);
< ok 0 -
> exec
|
| CREATE TABLE rocks (id UInt32, name String) ENGINE = EmbeddedRocksDB PRIMARY KEY id;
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
| omni_testdumprestoreskeys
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
| old
: string
| day
: uint64 1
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
| old
: string
| id
: uint64 2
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
| old
: string
| name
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
| old_sampled
: string
| day
: uint64 1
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
| old_sampled
: string
| id
: uint64 2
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
| old_summing
: string
| day
: uint64 1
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
| old_summing
: string
| id
: uint64 2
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
| old_summing
: string
| c
: uint64 3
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
| primary_only
: string
| id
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
| primary_only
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
| rocks
: string
| id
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
| rocks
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
| omni_testdumprestoreskeys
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
| omni_testdumprestoreskeys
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
| old
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.old (`day` Date, `id` UInt32, `name` String) ENGINE = MergeTree(day, (id, name), 8192)
: string
|
: string
|
: string
| id, name
: string
| id, name
< row
: string
| old_sampled
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.old_sampled (`day` Date, `id` UInt32) ENGINE = MergeTree(day, intHash32(id), (id, intHash32(id)), 4096)
: string
|
: string
|
: string
| id, intHash32(id)
: string
| id, intHash32(id)
< row
: string
| old_summing
: string
| SummingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.old_summing (`day` Date, `id` UInt32, `c` UInt64) ENGINE = SummingMergeTree(day, id, 8192, (c))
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
| primary_only
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.primary_only (`id` UInt32, `name` String) ENGINE = MergeTree PRIMARY KEY (id, name) ORDER BY (id, name) SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| id, name
: string
| id, name
< row
: string
| rocks
: string
| EmbeddedRocksDB
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.rocks (`id` UInt32, `name` String) ENGINE = EmbeddedRocksDB PRIMARY KEY id
: string
|
: string
|
: string
|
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
| omni_testdumprestoreskeys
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
| omni_testdumprestoreskeys
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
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
| omni_testdumprestoreskeys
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
| old
: string
| day
: uint64 1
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
| old
: string
| id
: uint64 2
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
| old
: string
| name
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
| old_sampled
: string
| day
: uint64 1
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
| old_sampled
: string
| id
: uint64 2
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
| old_summing
: string
| day
: uint64 1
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
| old_summing
: string
| id
: uint64 2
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
| old_summing
: string
| c
: uint64 3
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
| primary_only
: string
| id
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
| primary_only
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
| rocks
: string
| id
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
| rocks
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
| omni_testdumprestoreskeys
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
| omni_testdumprestoreskeys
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
| old
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.old (`day` Date, `id` UInt32, `name` String) ENGINE = MergeTree(day, (id, name), 8192)
: string
|
: string
|
: string
| id, name
: string
| id, name
< row
: string
| old_sampled
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.old_sampled (`day` Date, `id` UInt32) ENGINE = MergeTree(day, intHash32(id), (id, intHash32(id)), 4096)
: string
|
: string
|
: string
| id, intHash32(id)
: string
| id, intHash32(id)
< row
: string
| old_summing
: string
| SummingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.old_summing (`day` Date, `id` UInt32, `c` UInt64) ENGINE = SummingMergeTree(day, id, 8192, (c))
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
| primary_only
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.primary_only (`id` UInt32, `name` String) ENGINE = MergeTree PRIMARY KEY (id, name) ORDER BY (id, name) SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| id, name
: string
| id, name
< row
: string
| rocks
: string
| EmbeddedRocksDB
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.rocks (`id` UInt32, `name` String) ENGINE = EmbeddedRocksDB PRIMARY KEY id
: string
|
: string
|
: string
|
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
| omni_testdumprestoreskeys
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
| omni_testdumprestoreskeys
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
| old
: string
| CREATE TABLE omni_testdumprestoreskeys.old (`day` Date, `id` UInt32, `name` String) ENGINE = MergeTree(day, (id, name), 8192)
< row
: string
| old_sampled
: string
| CREATE TABLE omni_testdumprestoreskeys.old_sampled (`day` Date, `id` UInt32) ENGINE = MergeTree(day, intHash32(id), (id, intHash32(id)), 4096)
< row
: string
| old_summing
: string
| CREATE TABLE omni_testdumprestoreskeys.old_summing (`day` Date, `id` UInt32, `c` UInt64) ENGINE = SummingMergeTree(day, id, 8192, (c))
< row
: string
| primary_only
: string
| CREATE TABLE omni_testdumprestoreskeys.primary_only (`id` UInt32, `name` String) ENGINE = MergeTree PRIMARY KEY (id, name) ORDER BY (id, name) SETTINGS index_granularity = 8192
< row
: string
| rocks
: string
| CREATE TABLE omni_testdumprestoreskeys.rocks (`id` UInt32, `name` String) ENGINE = EmbeddedRocksDB PRIMARY KEY id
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
| omni_testdumprestoreskeys
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
> exec
| DROP DATABASE IF EXISTS `omni_testdumprestoreskeys`
< ok 0 -
> exec
| CREATE DATABASE `omni_testdumprestoreskeys`
< ok 0 -
> begin
< ok
> exec
| --
| -- Table structure for `old`
| --
| CREATE TABLE `omni_testdumprestoreskeys`.`old`
| (
|     `day` Date,
|     `id` UInt32,
|     `name` String
| )
| ENGINE = MergeTree(day, (id, name), 8192);
< ok 0 -
> exec
|
|
| --
| -- Table structure for `old_sampled`
| --
| CREATE TABLE `omni_testdumprestoreskeys`.`old_sampled`
| (
|     `day` Date,
|     `id` UInt32
| )
| ENGINE = MergeTree(day, intHash32(id), (id, intHash32(id)), 4096);
< ok 0 -
> exec
|
|
| --
| -- Table structure for `old_summing`
| --
| CREATE TABLE `omni_testdumprestoreskeys`.`old_summing`
| (
|     `day` Date,
|     `id` UInt32,
|     `c` UInt64
| )
| ENGINE = SummingMergeTree(day, id, 8192, (c));
< ok 0 -
> exec
|
|
| --
| -- Table structure for `primary_only`
| --
| CREATE TABLE `omni_testdumprestoreskeys`.`primary_only`
| (
|     `id` UInt32,
|     `name` String
| )
| ENGINE = MergeTree
| PRIMARY KEY (id, name)
| ORDER BY (id, name)
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `rocks`
| --
| CREATE TABLE `omni_testdumprestoreskeys`.`rocks`
| (
|     `id` UInt32,
|     `name` String
| )
| ENGINE = EmbeddedRocksDB
| PRIMARY KEY id;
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
| old
: string
| CREATE TABLE omni_testdumprestoreskeys.old (`day` Date, `id` UInt32, `name` String) ENGINE = MergeTree(day, (id, name), 8192)
< row
: string
| old_sampled
: string
| CREATE TABLE omni_testdumprestoreskeys.old_sampled (`day` Date, `id` UInt32) ENGINE = MergeTree(day, intHash32(id), (id, intHash32(id)), 4096)
< row
: string
| old_summing
: string
| CREATE TABLE omni_testdumprestoreskeys.old_summing (`day` Date, `id` UInt32, `c` UInt64) ENGINE = SummingMergeTree(day, id, 8192, (c))
< row
: string
| primary_only
: string
| CREATE TABLE omni_testdumprestoreskeys.primary_only (`id` UInt32, `name` String) ENGINE = MergeTree PRIMARY KEY (id, name) ORDER BY (id, name) SETTINGS index_granularity = 8192
< row
: string
| rocks
: string
| CREATE TABLE omni_testdumprestoreskeys.rocks (`id` UInt32, `name` String) ENGINE = EmbeddedRocksDB PRIMARY KEY id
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
| omni_testdumprestoreskeys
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
| old
: string
| day
: uint64 1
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
| old
: string
| id
: uint64 2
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
| old
: string
| name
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
| old_sampled
: string
| day
: uint64 1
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
| old_sampled
: string
| id
: uint64 2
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
| old_summing
: string
| day
: uint64 1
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
| old_summing
: string
| id
: uint64 2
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
| old_summing
: string
| c
: uint64 3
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
| primary_only
: string
| id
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
| primary_only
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
| rocks
: string
| id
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
| rocks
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
| omni_testdumprestoreskeys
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
| omni_testdumprestoreskeys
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
| old
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.old (`day` Date, `id` UInt32, `name` String) ENGINE = MergeTree(day, (id, name), 8192)
: string
|
: string
|
: string
| id, name
: string
| id, name
< row
: string
| old_sampled
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.old_sampled (`day` Date, `id` UInt32) ENGINE = MergeTree(day, intHash32(id), (id, intHash32(id)), 4096)
: string
|
: string
|
: string
| id, intHash32(id)
: string
| id, intHash32(id)
< row
: string
| old_summing
: string
| SummingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.old_summing (`day` Date, `id` UInt32, `c` UInt64) ENGINE = SummingMergeTree(day, id, 8192, (c))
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
| primary_only
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.primary_only (`id` UInt32, `name` String) ENGINE = MergeTree PRIMARY KEY (id, name) ORDER BY (id, name) SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| id, name
: string
| id, name
< row
: string
| rocks
: string
| EmbeddedRocksDB
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestoreskeys.rocks (`id` UInt32, `name` String) ENGINE = EmbeddedRocksDB PRIMARY KEY id
: string
|
: string
|
: string
|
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
| omni_testdumprestoreskeys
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
| omni_testdumprestoreskeys
< result
< column "short_name" "String" "string"
< column "table" "String" "string"
< column "is_restrictive" "UInt8" "uint8"
< column "ifNull(select_filter, '')" "String" "string"
< column "apply_to_all" "UInt8" "uint8"
< column "arraySort(apply_to_list)" "Array(String)" "[]string"
< column "arraySort(apply_to_except)" "Array(String)" "[]string"
