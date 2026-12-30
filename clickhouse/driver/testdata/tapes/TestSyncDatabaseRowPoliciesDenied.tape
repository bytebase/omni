-- pin: default clickhouse/clickhouse-server:26.8.38.9 sha256:5d30ac138948b43fd928842be7da1dcd2de712d32ba6c42368ff5009ba2072ff 26.8.38.9

== TestSyncDatabaseRowPoliciesDenied default#1
> exec
| CREATE TABLE t (id UInt64) ENGINE = MergeTree ORDER BY id;
< ok 0 -
> exec
|
| CREATE ROW POLICY hidden ON t USING id > 0 TO ALL;
< ok 0 -
> exec
|
| CREATE USER omni_no_policies IDENTIFIED WITH no_password;
< ok 0 -
> exec
|
| GRANT SELECT, SHOW ON `omni_testsyncdatabaserowpoliciesdenied`.* TO omni_no_policies;
< ok 0 -
> exec
|
| GRANT SELECT ON information_schema.* TO omni_no_policies;
< ok 0 -
> exec
|
| GRANT SELECT ON system.tables TO omni_no_policies;
< ok 0 -
> exec
|
| GRANT SELECT ON system.columns TO omni_no_policies;
< ok 0 -
> exec
|
| GRANT SELECT ON system.data_skipping_indices TO omni_no_policies;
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
| omni_testsyncdatabaserowpoliciesdenied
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
| omni_testsyncdatabaserowpoliciesdenied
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
| omni_testsyncdatabaserowpoliciesdenied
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
| CREATE TABLE omni_testsyncdatabaserowpoliciesdenied.t (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| omni_testsyncdatabaserowpoliciesdenied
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
| omni_testsyncdatabaserowpoliciesdenied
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
| hidden
: string
| t
: uint8 0
: string
| id > 0
: uint8 1
: go []string
| []
: go []string
| []
> exec
| EXECUTE AS omni_no_policies
< ok 0 -
> query
| SELECT currentUser()
< result
< column "currentUser()" "String" "string"
< row
: string
| omni_no_policies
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
| omni_testsyncdatabaserowpoliciesdenied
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
| omni_testsyncdatabaserowpoliciesdenied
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
| omni_testsyncdatabaserowpoliciesdenied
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
| CREATE TABLE omni_testsyncdatabaserowpoliciesdenied.t (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| omni_testsyncdatabaserowpoliciesdenied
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
| omni_testsyncdatabaserowpoliciesdenied
< error
| {"code":497,"name":"DB::Exception","message":"omni_no_policies: Not enough privileges. To execute this query, it's necessary to have the grant SELECT ON system.row_policies"}
