-- pin: default clickhouse/clickhouse-server:26.8.38.9 sha256:5d30ac138948b43fd928842be7da1dcd2de712d32ba6c42368ff5009ba2072ff 26.8.38.9

== TestDump default#1
> exec
| -- The schema the dump tests read: a MergeTree table with an index, a primary
| -- key, a setting and a comment; a table the materialized views write to; a name
| -- that needs backquotes; a user table whose name starts with the dot ClickHouse
| -- uses for a materialized view's storage; a name that holds a line break; a
| -- dictionary, and a table that reads it; a view, and a view over it under a name
| -- that sorts first; two materialized views, the first holding the other's name
| -- in a literal; row policies, one of them on the whole database; and a
| -- materialized view with its own engine, whose inner table only the server
| -- names.
| --
| -- omni_testdump stands for the database the test created, which the dictionary's
| -- source, the materialized view's literal and a row policy name.
| CREATE TABLE src (
|   id UInt64,
|   name String,
|   INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| ORDER BY (id, name)
| PRIMARY KEY id
| SETTINGS index_granularity = 4096
| COMMENT 'the source';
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
| CREATE VIEW v_source AS SELECT id FROM src;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY view_dict (
|   id UInt64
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
| ENGINE = Dictionary('omni_testdump.view_dict');
< ok 0 -
> exec
|
|
| CREATE TABLE dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testdump.dict');
< ok 0 -
> exec
|
|
| -- A dictionary whose source is a materialized view, and a table that loads it
| -- under a name that sorts first: creating the table queries the view, so it
| -- follows the view.
| -- Its table alias is a reference with the spaces around it, in backquotes: a name
| -- inside backquotes is part of that name, not a reference to a_mv_dict_table,
| -- which loads the dictionary this view sources.
| CREATE MATERIALIZED VIEW z_src_mv TO target AS SELECT ` omni_testdump.a_mv_dict_table `.id, 'm' AS name FROM src AS ` omni_testdump.a_mv_dict_table `;
< ok 0 -
> exec
|
|
| CREATE DICTIONARY mv_dict (
|   id UInt64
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
| ENGINE = Dictionary('omni_testdump.mv_dict');
< ok 0 -
> exec
|
|
| -- A dictionary whose source is a query, and a table that loads it under a name
| -- that sorts first: the query reads z_src_mv, which the server parses like any
| -- other statement.
| CREATE DICTIONARY query_dict (
|   id UInt64
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(QUERY 'SELECT id FROM omni_testdump.z_src_mv'))
| LAYOUT(FLAT())
| LIFETIME(300);
< ok 0 -
> exec
|
|
| CREATE TABLE a_query_dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testdump.query_dict');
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
| CREATE MATERIALIZED VIEW mv_base TO target AS SELECT id, 'omni_testdump.a_top' AS name FROM src;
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
| -- A table under a name that sorts first whose column defaults to a dictionary's
| -- attribute: creating it needs the dictionary.
| CREATE TABLE a_default (
|   id UInt64,
|   name String DEFAULT dictGet('omni_testdump.dict', 'name', id)
| )
| ENGINE = MergeTree
| ORDER BY id;
< ok 0 -
> exec
|
|
| -- A materialized view that reads another only through IN.
| CREATE MATERIALIZED VIEW a_in TO target AS SELECT id, name FROM src WHERE id IN z_src_mv;
< ok 0 -
> exec
|
|
| -- A table whose engine holds a password, which the server states as [HIDDEN]
| -- and so does the dump.
| CREATE TABLE remote (id UInt64) ENGINE = MySQL('mysql.example.com:3306', 'db', 't', 'reader', 'password');
< ok 0 -
> exec
|
|
| -- Row policies: one a role reads through, a restrictive one whose name needs
| -- backquotes and that applies to everyone but that role, one on a table the
| -- database does not have, one that states no condition and applies to nobody,
| -- and one on every table of the database. A row policy is an access entity that outlives the database,
| -- so the dump states each with OR REPLACE.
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
> exec
|
|
| CREATE ROW POLICY absent ON not_there FOR SELECT USING id IN (SELECT id FROM src) TO ALL;
< ok 0 -
> exec
|
|
| CREATE ROW POLICY nobody ON src;
< ok 0 -
> exec
|
|
| CREATE ROW POLICY everything ON omni_testdump.* USING 1 TO omni_dump_reader;
< ok 0 -
> exec
|
|
| CREATE MATERIALIZED VIEW mv_own ENGINE = MergeTree ORDER BY id AS SELECT id FROM src; -- not restorable: TestDumpGaps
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
| omni_testdump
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
| .inner_id.f83e233d-6083-4c06-95c1-d0f768187ced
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
| a_default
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
| a_default
: string
| name
: uint64 2
: string
| dictGet('omni_testdump.dict', 'name', id)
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
| a_in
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
| a_in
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
| a_query_dict_table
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
| mv_own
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
| query_dict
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
| remote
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
| omni_testdump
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
| omni_testdump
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
| CREATE TABLE omni_testdump.`.events`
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
| CREATE TABLE omni_testdump.`.innerXid.events`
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
| .inner_id.f83e233d-6083-4c06-95c1-d0f768187ced
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdump.`.inner_id.f83e233d-6083-4c06-95c1-d0f768187ced`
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
| CREATE MATERIALIZED VIEW omni_testdump.a_after TO omni_testdump.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'y' AS name
| FROM omni_testdump.`nl\nmv`
: string
|
: string
|
: string
|
< row
: string
| a_default
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdump.a_default
| (
|     `id` UInt64,
|     `name` String DEFAULT dictGet('omni_testdump.dict', 'name', id)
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
| a_dict
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdump.a_dict TO omni_testdump.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'z' AS name
| FROM omni_testdump.dict_table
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
| CREATE VIEW omni_testdump.a_first
| (
|     `id` UInt64
| )
| AS SELECT id
| FROM omni_testdump.v_names
: string
|
: string
|
: string
|
< row
: string
| a_in
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdump.a_in TO omni_testdump.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testdump.src
| WHERE id IN (omni_testdump.z_src_mv)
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
| CREATE TABLE omni_testdump.a_mv_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testdump.mv_dict')
: string
|
: string
|
: string
|
< row
: string
| a_query_dict_table
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdump.a_query_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testdump.query_dict')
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
| CREATE MATERIALIZED VIEW omni_testdump.a_top TO omni_testdump.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testdump.v_bridge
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
| CREATE DICTIONARY omni_testdump.dict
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
| CREATE TABLE omni_testdump.dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testdump.dict')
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
| CREATE TABLE omni_testdump.`line\nbreak`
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
| CREATE MATERIALIZED VIEW omni_testdump.mv_base TO omni_testdump.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'omni_testdump.a_top' AS name
| FROM omni_testdump.src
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
| CREATE DICTIONARY omni_testdump.mv_dict
| (
|     `id` UInt64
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
| mv_own
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdump.mv_own
| (
|     `id` UInt64
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192
| AS SELECT id
| FROM omni_testdump.src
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
| CREATE MATERIALIZED VIEW omni_testdump.`nl\nmv` TO omni_testdump.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'x' AS name
| FROM omni_testdump.src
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
| CREATE TABLE omni_testdump.`odd-name`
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
| query_dict
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testdump.query_dict
| (
|     `id` UInt64
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(QUERY 'SELECT id FROM omni_testdump.z_src_mv'))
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
| remote
: string
| MySQL
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdump.remote
| (
|     `id` UInt64
| )
| ENGINE = MySQL('mysql.example.com:3306', 'db', 't', 'reader', '[HIDDEN]')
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
| CREATE TABLE omni_testdump.src
| (
|     `id` UInt64,
|     `name` String,
|     INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| PRIMARY KEY id
| ORDER BY (id, name)
| SETTINGS index_granularity = 4096
| COMMENT 'the source'
: string
| the source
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
| CREATE TABLE omni_testdump.target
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
| CREATE VIEW omni_testdump.v_bridge
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testdump.mv_base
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
| CREATE VIEW omni_testdump.v_names
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testdump.src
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
| CREATE VIEW omni_testdump.v_source
| (
|     `id` UInt64
| )
| AS SELECT id
| FROM omni_testdump.src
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
| CREATE DICTIONARY omni_testdump.view_dict
| (
|     `id` UInt64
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
| CREATE TABLE omni_testdump.view_dict_table
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testdump.view_dict')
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
| CREATE MATERIALIZED VIEW omni_testdump.z_src_mv TO omni_testdump.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     ` omni_testdump.a_mv_dict_table `.id,
|     'm' AS name
| FROM omni_testdump.src AS ` omni_testdump.a_mv_dict_table `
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
| omni_testdump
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
| omni_testdump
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
| everything
: string
|
: uint8 0
: string
| 1
: uint8 0
: go []string
| ["omni_dump_reader"]
: go []string
| []
< row
: string
| absent
: string
| not_there
: uint8 0
: string
| id IN (SELECT id FROM src)
: uint8 1
: go []string
| []
: go []string
| []
< row
: string
| nobody
: string
| src
: uint8 0
: string
|
: uint8 0
: go []string
| []
: go []string
| []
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
