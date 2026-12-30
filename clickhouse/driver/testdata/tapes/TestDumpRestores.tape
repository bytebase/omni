-- pin: default clickhouse/clickhouse-server:26.8.38.9 sha256:5d30ac138948b43fd928842be7da1dcd2de712d32ba6c42368ff5009ba2072ff 26.8.38.9

== TestDumpRestores default#1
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
| -- omni_testdumprestores stands for the database the test created, which the dictionary's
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
| ENGINE = Dictionary('omni_testdumprestores.view_dict');
< ok 0 -
> exec
|
|
| CREATE TABLE dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testdumprestores.dict');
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
| CREATE MATERIALIZED VIEW z_src_mv TO target AS SELECT ` omni_testdumprestores.a_mv_dict_table `.id, 'm' AS name FROM src AS ` omni_testdumprestores.a_mv_dict_table `;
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
| ENGINE = Dictionary('omni_testdumprestores.mv_dict');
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
| SOURCE(CLICKHOUSE(QUERY 'SELECT id FROM omni_testdumprestores.z_src_mv'))
| LAYOUT(FLAT())
| LIFETIME(300);
< ok 0 -
> exec
|
|
| CREATE TABLE a_query_dict_table (
|   id UInt64
| )
| ENGINE = Dictionary('omni_testdumprestores.query_dict');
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
| CREATE MATERIALIZED VIEW mv_base TO target AS SELECT id, 'omni_testdumprestores.a_top' AS name FROM src;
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
|   name String DEFAULT dictGet('omni_testdumprestores.dict', 'name', id)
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
| CREATE ROW POLICY everything ON omni_testdumprestores.* USING 1 TO omni_dump_reader;
< ok 0 -
> exec
|
|
| -- A table that states every clause a table, a column, an index, a constraint
| -- and a projection can. TTL is a column's name too, which the server states
| -- without quotes: a clause starts only where an expression has ended.
| CREATE TABLE every_clause (
|   id UInt64 CODEC(Delta, ZSTD(3)),
|   day Date COMMENT 'it''s',
|   `TTL` UInt32,
|   name String DEFAULT 'x' COMMENT 'a \\ name' CODEC(NONE) TTL day + INTERVAL 1 DAY SETTINGS (max_compress_block_size = 2048, min_compress_block_size = 1024),
|   unstored String EPHEMERAL,
|   unstored_default String EPHEMERAL 'q' COMMENT 'with a default',
|   next UInt64 ALIAS `TTL` + 1 COMMENT 'an alias',
|   doubled UInt64 MATERIALIZED id * 2,
|   maybe Nullable(String),
|   sketched UInt32 STATISTICS(tdigest, uniq),
|   nest Nested(k String, v UInt32),
|   INDEX z_set name TYPE set(100) GRANULARITY 2,
|   INDEX a_pair (id, lower(name)) TYPE minmax GRANULARITY 1,
|   CONSTRAINT positive CHECK id > 0,
|   CONSTRAINT small ASSUME id < 1000,
|   PROJECTION by_name (SELECT name, count() GROUP BY name),
|   PROJECTION sorted (SELECT * ORDER BY name) WITH SETTINGS (index_granularity = 512)
| )
| ENGINE = ReplacingMergeTree(id)
| PARTITION BY (toYYYYMM(day), id % 2)
| PRIMARY KEY id
| ORDER BY (id, day)
| SAMPLE BY id
| TTL day + INTERVAL 1 YEAR DELETE WHERE id = 3, day + INTERVAL 2 YEAR RECOMPRESS CODEC(ZSTD(5))
| SETTINGS deduplicate_merge_projection_mode = 'drop', index_granularity = 4096, storage_policy = 'default'
| COMMENT 'every clause';
< ok 0 -
> exec
|
|
| -- A sorting key with a direction, and keys the server states in parentheses.
| CREATE TABLE descending (a UInt32, b UInt32) ENGINE = MergeTree ORDER BY (a DESC, b) SETTINGS allow_experimental_reverse_key = 1;
< ok 0 -
> exec
|
|
| CREATE TABLE parenthesized (a UInt32, b UInt32) ENGINE = MergeTree ORDER BY (a);
< ok 0 -
> exec
|
|
| -- Tables whose engine is a keyword, takes settings but no key, and is stated by
| -- a table function.
| CREATE TABLE nowhere (id UInt64) ENGINE = Null COMMENT 'keeps nothing';
< ok 0 -
> exec
|
|
| CREATE TABLE in_memory (id UInt64) ENGINE = Memory SETTINGS max_rows_to_keep = 1000, min_rows_to_keep = 100;
< ok 0 -
> exec
|
|
| CREATE TABLE ten AS numbers(10);
< ok 0 -
> exec
|
|
| -- Dictionaries with every attribute option, a layout's own settings, a password
| -- the server hides, settings, a comment and a range.
| CREATE DICTIONARY every_attribute (
|   id UInt64,
|   parent UInt64 DEFAULT 0 HIERARCHICAL,
|   name String DEFAULT 'a' INJECTIVE,
|   upper_name String EXPRESSION upper(name)
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'src' DB 'omni_testdumprestores' USER 'default' PASSWORD 'password'))
| LIFETIME(MIN 1 MAX 300)
| LAYOUT(HASHED(SHARDS 2))
| SETTINGS(max_threads = 2)
| COMMENT 'every attribute option';
< ok 0 -
> exec
|
|
| CREATE DICTIONARY ranged (id UInt64, since Date, until Date, name String)
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'src'))
| LAYOUT(RANGE_HASHED())
| RANGE(MIN since MAX until)
| LIFETIME(0);
< ok 0 -
> exec
|
|
| -- Views that state who they run as, a comment, a parameter, which leaves a view
| -- without columns, and a materialized view that is refreshed. The refreshed one
| -- waits a century, so no refresh runs while a test reads it.
| CREATE USER omni_dump_definer IDENTIFIED WITH no_password;
< ok 0 -
> exec
|
|
| CREATE VIEW as_invoker SQL SECURITY INVOKER AS SELECT id AS `TTL` FROM src COMMENT 'runs as its reader';
< ok 0 -
> exec
|
|
| CREATE VIEW parameterized AS SELECT id FROM src WHERE id = {wanted:UInt64};
< ok 0 -
> exec
|
|
| CREATE MATERIALIZED VIEW as_definer TO target DEFINER = omni_dump_definer SQL SECURITY DEFINER AS SELECT id, name FROM src COMMENT 'runs as its definer';
< ok 0 -
> exec
|
|
| CREATE MATERIALIZED VIEW refreshed REFRESH EVERY 100 YEAR OFFSET 1 YEAR RANDOMIZE FOR 1 MINUTE SETTINGS refresh_retries = 3 APPEND TO target EMPTY AS SELECT id, name FROM src;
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
| omni_testdumprestores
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
| dictGet('omni_testdumprestores.dict', 'name', id)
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
| as_definer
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
| as_definer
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
| as_invoker
: string
| TTL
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
| descending
: string
| a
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
| descending
: string
| b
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
| every_attribute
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
| every_attribute
: string
| parent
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
| every_attribute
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
| every_attribute
: string
| upper_name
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
| every_clause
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
| every_clause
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
| it's
< row
: string
| every_clause
: string
| TTL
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
| every_clause
: string
| name
: uint64 4
: string
| 'x'
: string
| 0
: string
| String
: string
|
: string
|
: string
| a \ name
< row
: string
| every_clause
: string
| unstored
: uint64 5
: string
| defaultValueOfTypeName('String')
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
| every_clause
: string
| unstored_default
: uint64 6
: string
| 'q'
: string
| 0
: string
| String
: string
|
: string
|
: string
| with a default
< row
: string
| every_clause
: string
| next
: uint64 7
: string
| TTL + 1
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
| an alias
< row
: string
| every_clause
: string
| doubled
: uint64 8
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
| every_clause
: string
| maybe
: uint64 9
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
| every_clause
: string
| sketched
: uint64 10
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
| every_clause
: string
| nest.k
: uint64 11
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
| every_clause
: string
| nest.v
: uint64 12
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
| in_memory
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
| nowhere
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
| parenthesized
: string
| a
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
| parenthesized
: string
| b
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
| ranged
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
| ranged
: string
| since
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
| ranged
: string
| until
: uint64 3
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
| ranged
: string
| name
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
| refreshed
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
| refreshed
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
| ten
: string
| number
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
| omni_testdumprestores
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "default_kind" "String" "string"
< column "default_expression" "String" "string"
< row
: string
| every_clause
: string
| doubled
: string
| MATERIALIZED
: string
| id * 2
< row
: string
| every_clause
: string
| next
: string
| ALIAS
: string
| TTL + 1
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
| omni_testdumprestores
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
| .events
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.`.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| .innerXid.events
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.`.innerXid.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| a_after
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_after TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'y' AS name FROM omni_testdumprestores.`nl\nmv`
: string
| SELECT
|     id,
|     'y' AS name
| FROM omni_testdumprestores.`nl\nmv`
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
| CREATE TABLE omni_testdumprestores.a_default (`id` UInt64, `name` String DEFAULT dictGet('omni_testdumprestores.dict', 'name', id)) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| a_dict
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_dict TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'z' AS name FROM omni_testdumprestores.dict_table
: string
| SELECT
|     id,
|     'z' AS name
| FROM omni_testdumprestores.dict_table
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
| CREATE VIEW omni_testdumprestores.a_first (`id` UInt64) AS SELECT id FROM omni_testdumprestores.v_names
: string
| SELECT id
| FROM omni_testdumprestores.v_names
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
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_in TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.src WHERE id IN (omni_testdumprestores.z_src_mv)
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.src
| WHERE id IN (omni_testdumprestores.z_src_mv)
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
| CREATE TABLE omni_testdumprestores.a_mv_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.mv_dict')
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
| a_query_dict_table
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.a_query_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.query_dict')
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
| a_top
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_top TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.v_bridge
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.v_bridge
: string
|
: string
|
: string
|
< row
: string
| as_definer
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.as_definer TO omni_testdumprestores.target (`id` UInt64, `name` String) DEFINER = omni_dump_definer SQL SECURITY DEFINER COMMENT 'runs as its definer' AS SELECT id, name FROM omni_testdumprestores.src
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.src
: string
| runs as its definer
: string
|
: string
|
< row
: string
| as_invoker
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testdumprestores.as_invoker (`TTL` UInt64) SQL SECURITY INVOKER COMMENT 'runs as its reader' AS SELECT id AS TTL FROM omni_testdumprestores.src
: string
| SELECT id AS TTL
| FROM omni_testdumprestores.src
: string
| runs as its reader
: string
|
: string
|
< row
: string
| descending
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.descending (`a` UInt32, `b` UInt32) ENGINE = MergeTree ORDER BY tuple(a DESC, b) SETTINGS allow_experimental_reverse_key = 1, index_granularity = 8192
: string
|
: string
|
: string
| a, b
: string
| a, b
< row
: string
| dict
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testdumprestores.dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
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
| dict_table
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.dict')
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
| every_attribute
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testdumprestores.every_attribute (`id` UInt64, `parent` UInt64 DEFAULT 0 HIERARCHICAL, `name` String DEFAULT 'a' INJECTIVE, `upper_name` String EXPRESSION upper(name)) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src' DB 'omni_testdumprestores' USER 'default' PASSWORD '[HIDDEN]')) LIFETIME(MIN 1 MAX 300) LAYOUT(HASHED(SHARDS 2)) SETTINGS(max_threads = 2) COMMENT 'every attribute option'
: string
|
: string
| every attribute option
: string
|
: string
|
< row
: string
| every_clause
: string
| ReplacingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.every_clause (`id` UInt64 CODEC(Delta(8), ZSTD(3)), `day` Date COMMENT 'it\'s', `TTL` UInt32, `name` String DEFAULT 'x' COMMENT 'a \\ name' CODEC(NONE) TTL day + toIntervalDay(1) SETTINGS (max_compress_block_size = 2048, min_compress_block_size = 1024), `unstored` String EPHEMERAL, `unstored_default` String EPHEMERAL 'q' COMMENT 'with a default', `next` UInt64 ALIAS TTL + 1 COMMENT 'an alias', `doubled` UInt64 MATERIALIZED id * 2, `maybe` Nullable(String), `sketched` UInt32 STATISTICS(tdigest, uniq), `nest.k` Array(String), `nest.v` Array(UInt32), INDEX z_set name TYPE set(100) GRANULARITY 2, INDEX a_pair (id, lower(name)) TYPE minmax GRANULARITY 1, CONSTRAINT positive CHECK id > 0, CONSTRAINT small ASSUME id < 1000, PROJECTION by_name (SELECT name, count() GROUP BY name), PROJECTION sorted (SELECT * ORDER BY name) WITH SETTINGS (index_granularity = 512)) ENGINE = ReplacingMergeTree(id) PARTITION BY (toYYYYMM(day), id % 2) PRIMARY KEY id ORDER BY (id, day) SAMPLE BY id TTL day + toIntervalYear(1) WHERE id = 3, day + toIntervalYear(2) RECOMPRESS CODEC(ZSTD(5)) SETTINGS deduplicate_merge_projection_mode = 'drop', index_granularity = 4096, storage_policy = 'default' COMMENT 'every clause'
: string
|
: string
| every clause
: string
| id, day
: string
| id
< row
: string
| in_memory
: string
| Memory
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.in_memory (`id` UInt64) ENGINE = Memory SETTINGS max_rows_to_keep = 1000, min_rows_to_keep = 100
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
| line
| break
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.`line\nbreak` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| mv_base
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.mv_base TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'omni_testdumprestores.a_top' AS name FROM omni_testdumprestores.src
: string
| SELECT
|     id,
|     'omni_testdumprestores.a_top' AS name
| FROM omni_testdumprestores.src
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
| CREATE DICTIONARY omni_testdumprestores.mv_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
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
| nl
| mv
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.`nl\nmv` TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'x' AS name FROM omni_testdumprestores.src
: string
| SELECT
|     id,
|     'x' AS name
| FROM omni_testdumprestores.src
: string
|
: string
|
: string
|
< row
: string
| nowhere
: string
| Null
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.nowhere (`id` UInt64) ENGINE = `Null` COMMENT 'keeps nothing'
: string
|
: string
| keeps nothing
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
| CREATE TABLE omni_testdumprestores.`odd-name` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| parameterized
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testdumprestores.parameterized AS SELECT id FROM omni_testdumprestores.src WHERE id = {wanted:UInt64}
: string
| SELECT id
| FROM omni_testdumprestores.src
| WHERE id = {wanted:UInt64}
: string
|
: string
|
: string
|
< row
: string
| parenthesized
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.parenthesized (`a` UInt32, `b` UInt32) ENGINE = MergeTree ORDER BY (a) SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| (a)
: string
| (a)
< row
: string
| query_dict
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testdumprestores.query_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(QUERY 'SELECT id FROM omni_testdumprestores.z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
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
| ranged
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testdumprestores.ranged (`id` UInt64, `since` Date, `until` Date, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 0) LAYOUT(RANGE_HASHED()) RANGE(MIN since MAX until)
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
| refreshed
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.refreshed REFRESH EVERY 100 YEAR OFFSET 1 YEAR RANDOMIZE FOR 1 MINUTE SETTINGS refresh_retries = 3 APPEND TO omni_testdumprestores.target (`id` UInt64, `name` String) DEFINER = default SQL SECURITY DEFINER AS SELECT id, name FROM omni_testdumprestores.src
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.src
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
| CREATE TABLE omni_testdumprestores.remote (`id` UInt64) ENGINE = MySQL('mysql.example.com:3306', 'db', 't', 'reader', '[HIDDEN]')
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
| src
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.src (`id` UInt64, `name` String, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 4096 COMMENT 'the source'
: string
|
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
| CREATE TABLE omni_testdumprestores.target (`id` UInt64, `name` String) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| ten
: string
| SystemNumbers
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.ten (`number` UInt64) AS numbers(10)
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
| v_bridge
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testdumprestores.v_bridge (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.mv_base
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.mv_base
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
| CREATE VIEW omni_testdumprestores.v_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.src
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.src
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
| CREATE VIEW omni_testdumprestores.v_source (`id` UInt64) AS SELECT id FROM omni_testdumprestores.src
: string
| SELECT id
| FROM omni_testdumprestores.src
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
| CREATE DICTIONARY omni_testdumprestores.view_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'v_source')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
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
| view_dict_table
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.view_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.view_dict')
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
| z_src_mv
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.z_src_mv TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT ` omni_testdumprestores.a_mv_dict_table `.id, 'm' AS name FROM omni_testdumprestores.src AS ` omni_testdumprestores.a_mv_dict_table `
: string
| SELECT
|     ` omni_testdumprestores.a_mv_dict_table `.id,
|     'm' AS name
| FROM omni_testdumprestores.src AS ` omni_testdumprestores.a_mv_dict_table `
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
| omni_testdumprestores
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< column "expr" "String" "string"
< column "granularity" "UInt64" "uint64"
< row
: string
| every_clause
: string
| a_pair
: string
| minmax
: string
| id, lower(name)
: uint64 1
< row
: string
| every_clause
: string
| z_set
: string
| set
: string
| name
: uint64 2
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
| omni_testdumprestores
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
> query
| SELECT name, create_table_query FROM system.tables WHERE database = currentDatabase() ORDER BY name
< result
< column "name" "String" "string"
< column "create_table_query" "String" "string"
< row
: string
| .events
: string
| CREATE TABLE omni_testdumprestores.`.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| .innerXid.events
: string
| CREATE TABLE omni_testdumprestores.`.innerXid.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| a_after
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_after TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'y' AS name FROM omni_testdumprestores.`nl\nmv`
< row
: string
| a_default
: string
| CREATE TABLE omni_testdumprestores.a_default (`id` UInt64, `name` String DEFAULT dictGet('omni_testdumprestores.dict', 'name', id)) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| a_dict
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_dict TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'z' AS name FROM omni_testdumprestores.dict_table
< row
: string
| a_first
: string
| CREATE VIEW omni_testdumprestores.a_first (`id` UInt64) AS SELECT id FROM omni_testdumprestores.v_names
< row
: string
| a_in
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_in TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.src WHERE id IN (omni_testdumprestores.z_src_mv)
< row
: string
| a_mv_dict_table
: string
| CREATE TABLE omni_testdumprestores.a_mv_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.mv_dict')
< row
: string
| a_query_dict_table
: string
| CREATE TABLE omni_testdumprestores.a_query_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.query_dict')
< row
: string
| a_top
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_top TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.v_bridge
< row
: string
| as_definer
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.as_definer TO omni_testdumprestores.target (`id` UInt64, `name` String) DEFINER = omni_dump_definer SQL SECURITY DEFINER COMMENT 'runs as its definer' AS SELECT id, name FROM omni_testdumprestores.src
< row
: string
| as_invoker
: string
| CREATE VIEW omni_testdumprestores.as_invoker (`TTL` UInt64) SQL SECURITY INVOKER COMMENT 'runs as its reader' AS SELECT id AS TTL FROM omni_testdumprestores.src
< row
: string
| descending
: string
| CREATE TABLE omni_testdumprestores.descending (`a` UInt32, `b` UInt32) ENGINE = MergeTree ORDER BY tuple(a DESC, b) SETTINGS allow_experimental_reverse_key = 1, index_granularity = 8192
< row
: string
| dict
: string
| CREATE DICTIONARY omni_testdumprestores.dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| dict_table
: string
| CREATE TABLE omni_testdumprestores.dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.dict')
< row
: string
| every_attribute
: string
| CREATE DICTIONARY omni_testdumprestores.every_attribute (`id` UInt64, `parent` UInt64 DEFAULT 0 HIERARCHICAL, `name` String DEFAULT 'a' INJECTIVE, `upper_name` String EXPRESSION upper(name)) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src' DB 'omni_testdumprestores' USER 'default' PASSWORD '[HIDDEN]')) LIFETIME(MIN 1 MAX 300) LAYOUT(HASHED(SHARDS 2)) SETTINGS(max_threads = 2) COMMENT 'every attribute option'
< row
: string
| every_clause
: string
| CREATE TABLE omni_testdumprestores.every_clause (`id` UInt64 CODEC(Delta(8), ZSTD(3)), `day` Date COMMENT 'it\'s', `TTL` UInt32, `name` String DEFAULT 'x' COMMENT 'a \\ name' CODEC(NONE) TTL day + toIntervalDay(1) SETTINGS (max_compress_block_size = 2048, min_compress_block_size = 1024), `unstored` String EPHEMERAL, `unstored_default` String EPHEMERAL 'q' COMMENT 'with a default', `next` UInt64 ALIAS TTL + 1 COMMENT 'an alias', `doubled` UInt64 MATERIALIZED id * 2, `maybe` Nullable(String), `sketched` UInt32 STATISTICS(tdigest, uniq), `nest.k` Array(String), `nest.v` Array(UInt32), INDEX z_set name TYPE set(100) GRANULARITY 2, INDEX a_pair (id, lower(name)) TYPE minmax GRANULARITY 1, CONSTRAINT positive CHECK id > 0, CONSTRAINT small ASSUME id < 1000, PROJECTION by_name (SELECT name, count() GROUP BY name), PROJECTION sorted (SELECT * ORDER BY name) WITH SETTINGS (index_granularity = 512)) ENGINE = ReplacingMergeTree(id) PARTITION BY (toYYYYMM(day), id % 2) PRIMARY KEY id ORDER BY (id, day) SAMPLE BY id TTL day + toIntervalYear(1) WHERE id = 3, day + toIntervalYear(2) RECOMPRESS CODEC(ZSTD(5)) SETTINGS deduplicate_merge_projection_mode = 'drop', index_granularity = 4096, storage_policy = 'default' COMMENT 'every clause'
< row
: string
| in_memory
: string
| CREATE TABLE omni_testdumprestores.in_memory (`id` UInt64) ENGINE = Memory SETTINGS max_rows_to_keep = 1000, min_rows_to_keep = 100
< row
: string
| line
| break
: string
| CREATE TABLE omni_testdumprestores.`line\nbreak` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| mv_base
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.mv_base TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'omni_testdumprestores.a_top' AS name FROM omni_testdumprestores.src
< row
: string
| mv_dict
: string
| CREATE DICTIONARY omni_testdumprestores.mv_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| nl
| mv
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.`nl\nmv` TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'x' AS name FROM omni_testdumprestores.src
< row
: string
| nowhere
: string
| CREATE TABLE omni_testdumprestores.nowhere (`id` UInt64) ENGINE = `Null` COMMENT 'keeps nothing'
< row
: string
| odd-name
: string
| CREATE TABLE omni_testdumprestores.`odd-name` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| parameterized
: string
| CREATE VIEW omni_testdumprestores.parameterized AS SELECT id FROM omni_testdumprestores.src WHERE id = {wanted:UInt64}
< row
: string
| parenthesized
: string
| CREATE TABLE omni_testdumprestores.parenthesized (`a` UInt32, `b` UInt32) ENGINE = MergeTree ORDER BY (a) SETTINGS index_granularity = 8192
< row
: string
| query_dict
: string
| CREATE DICTIONARY omni_testdumprestores.query_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(QUERY 'SELECT id FROM omni_testdumprestores.z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| ranged
: string
| CREATE DICTIONARY omni_testdumprestores.ranged (`id` UInt64, `since` Date, `until` Date, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 0) LAYOUT(RANGE_HASHED()) RANGE(MIN since MAX until)
< row
: string
| refreshed
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.refreshed REFRESH EVERY 100 YEAR OFFSET 1 YEAR RANDOMIZE FOR 1 MINUTE SETTINGS refresh_retries = 3 APPEND TO omni_testdumprestores.target (`id` UInt64, `name` String) DEFINER = default SQL SECURITY DEFINER AS SELECT id, name FROM omni_testdumprestores.src
< row
: string
| remote
: string
| CREATE TABLE omni_testdumprestores.remote (`id` UInt64) ENGINE = MySQL('mysql.example.com:3306', 'db', 't', 'reader', '[HIDDEN]')
< row
: string
| src
: string
| CREATE TABLE omni_testdumprestores.src (`id` UInt64, `name` String, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 4096 COMMENT 'the source'
< row
: string
| target
: string
| CREATE TABLE omni_testdumprestores.target (`id` UInt64, `name` String) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| ten
: string
| CREATE TABLE omni_testdumprestores.ten (`number` UInt64) AS numbers(10)
< row
: string
| v_bridge
: string
| CREATE VIEW omni_testdumprestores.v_bridge (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.mv_base
< row
: string
| v_names
: string
| CREATE VIEW omni_testdumprestores.v_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.src
< row
: string
| v_source
: string
| CREATE VIEW omni_testdumprestores.v_source (`id` UInt64) AS SELECT id FROM omni_testdumprestores.src
< row
: string
| view_dict
: string
| CREATE DICTIONARY omni_testdumprestores.view_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'v_source')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| view_dict_table
: string
| CREATE TABLE omni_testdumprestores.view_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.view_dict')
< row
: string
| z_src_mv
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.z_src_mv TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT ` omni_testdumprestores.a_mv_dict_table `.id, 'm' AS name FROM omni_testdumprestores.src AS ` omni_testdumprestores.a_mv_dict_table `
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
| omni_testdumprestores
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
> exec
| DROP DATABASE IF EXISTS `omni_testdumprestores`
< ok 0 -
> exec
| CREATE DATABASE `omni_testdumprestores`
< ok 0 -
> exec
| DROP ROW POLICY `everything` ON `omni_testdumprestores`.*
< ok 0 -
> exec
| DROP ROW POLICY `absent` ON `omni_testdumprestores`.`not_there`
< ok 0 -
> exec
| DROP ROW POLICY `nobody` ON `omni_testdumprestores`.`src`
< ok 0 -
> exec
| DROP ROW POLICY `odd policy` ON `omni_testdumprestores`.`src`
< ok 0 -
> exec
| DROP ROW POLICY `tenant` ON `omni_testdumprestores`.`src`
< ok 0 -
> begin
< ok
> exec
| --
| -- Table structure for `.events`
| --
| CREATE TABLE `omni_testdumprestores`.`.events`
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
| CREATE TABLE `omni_testdumprestores`.`.innerXid.events`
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
| -- Table structure for `descending`
| --
| CREATE TABLE `omni_testdumprestores`.`descending`
| (
|     `a` UInt32,
|     `b` UInt32
| )
| ENGINE = MergeTree
| ORDER BY tuple(a DESC, b)
| SETTINGS allow_experimental_reverse_key = 1, index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `every_clause`
| --
| CREATE TABLE `omni_testdumprestores`.`every_clause`
| (
|     `id` UInt64 CODEC(Delta(8), ZSTD(3)),
|     `day` Date COMMENT 'it\'s',
|     `TTL` UInt32,
|     `name` String DEFAULT 'x' COMMENT 'a \\ name' CODEC(NONE) TTL day + toIntervalDay(1) SETTINGS (max_compress_block_size = 2048, min_compress_block_size = 1024),
|     `unstored` String EPHEMERAL,
|     `unstored_default` String EPHEMERAL 'q' COMMENT 'with a default',
|     `next` UInt64 ALIAS TTL + 1 COMMENT 'an alias',
|     `doubled` UInt64 MATERIALIZED id * 2,
|     `maybe` Nullable(String),
|     `sketched` UInt32 STATISTICS(tdigest, uniq),
|     `nest.k` Array(String),
|     `nest.v` Array(UInt32),
|     INDEX `z_set` name TYPE set(100) GRANULARITY 2,
|     INDEX `a_pair` (id, lower(name)) TYPE minmax GRANULARITY 1,
|     CONSTRAINT `positive` CHECK id > 0,
|     CONSTRAINT `small` ASSUME id < 1000,
|     PROJECTION `by_name` (SELECT name, count() GROUP BY name),
|     PROJECTION `sorted` (SELECT * ORDER BY name) WITH SETTINGS (index_granularity = 512)
| )
| ENGINE = ReplacingMergeTree(id)
| PARTITION BY (toYYYYMM(day), id % 2)
| PRIMARY KEY id
| ORDER BY (id, day)
| SAMPLE BY id
| TTL day + toIntervalYear(1) WHERE id = 3, day + toIntervalYear(2) RECOMPRESS CODEC(ZSTD(5))
| SETTINGS deduplicate_merge_projection_mode = 'drop', index_granularity = 4096, storage_policy = 'default'
| COMMENT 'every clause';
< ok 0 -
> exec
|
|
| --
| -- Table structure for `in_memory`
| --
| CREATE TABLE `omni_testdumprestores`.`in_memory`
| (
|     `id` UInt64
| )
| ENGINE = Memory
| SETTINGS max_rows_to_keep = 1000, min_rows_to_keep = 100;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `line\nbreak`
| --
| CREATE TABLE `omni_testdumprestores`.`line\nbreak`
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
| -- Table structure for `nowhere`
| --
| CREATE TABLE `omni_testdumprestores`.`nowhere`
| (
|     `id` UInt64
| )
| ENGINE = Null
| COMMENT 'keeps nothing';
< ok 0 -
> exec
|
|
| --
| -- Table structure for `odd-name`
| --
| CREATE TABLE `omni_testdumprestores`.`odd-name`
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
| -- Table structure for `parenthesized`
| --
| CREATE TABLE `omni_testdumprestores`.`parenthesized`
| (
|     `a` UInt32,
|     `b` UInt32
| )
| ENGINE = MergeTree
| ORDER BY (a)
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `remote`
| --
| CREATE TABLE `omni_testdumprestores`.`remote`
| (
|     `id` UInt64
| )
| ENGINE = MySQL('mysql.example.com:3306', 'db', 't', 'reader', '[HIDDEN]');
< ok 0 -
> exec
|
|
| --
| -- Table structure for `src`
| --
| CREATE TABLE `omni_testdumprestores`.`src`
| (
|     `id` UInt64,
|     `name` String,
|     INDEX `name_bloom` name TYPE bloom_filter GRANULARITY 4
| )
| ENGINE = MergeTree
| PRIMARY KEY id
| ORDER BY (id, name)
| SETTINGS index_granularity = 4096
| COMMENT 'the source';
< ok 0 -
> exec
|
|
| --
| -- Table structure for `target`
| --
| CREATE TABLE `omni_testdumprestores`.`target`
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
| -- Table structure for `ten`
| --
| CREATE TABLE `omni_testdumprestores`.`ten`
| (
|     `number` UInt64
| )
| AS numbers(10);
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `dict`
| --
| CREATE DICTIONARY `omni_testdumprestores`.`dict`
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
| -- Table structure for `a_default`
| --
| CREATE TABLE `omni_testdumprestores`.`a_default`
| (
|     `id` UInt64,
|     `name` String DEFAULT dictGet('omni_testdumprestores.dict', 'name', id)
| )
| ENGINE = MergeTree
| ORDER BY id
| SETTINGS index_granularity = 8192;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `every_attribute`
| --
| CREATE DICTIONARY `omni_testdumprestores`.`every_attribute`
| (
|     `id` UInt64,
|     `parent` UInt64 DEFAULT 0 HIERARCHICAL,
|     `name` String DEFAULT 'a' INJECTIVE,
|     `upper_name` String EXPRESSION upper(name)
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'src' DB 'omni_testdumprestores' USER 'default' PASSWORD '[HIDDEN]'))
| LIFETIME(MIN 1 MAX 300)
| LAYOUT(HASHED(SHARDS 2))
| SETTINGS(max_threads = 2)
| COMMENT 'every attribute option';
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `ranged`
| --
| CREATE DICTIONARY `omni_testdumprestores`.`ranged`
| (
|     `id` UInt64,
|     `since` Date,
|     `until` Date,
|     `name` String
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(TABLE 'src'))
| LIFETIME(MIN 0 MAX 0)
| LAYOUT(RANGE_HASHED())
| RANGE(MIN since MAX until);
< ok 0 -
> exec
|
|
| --
| -- View structure for `as_invoker`
| --
| CREATE VIEW `omni_testdumprestores`.`as_invoker`
| (
|     `TTL` UInt64
| )
| SQL SECURITY INVOKER
| COMMENT 'runs as its reader'
| AS SELECT id AS TTL
| FROM omni_testdumprestores.src;
< ok 0 -
> exec
|
|
| --
| -- View structure for `parameterized`
| --
| CREATE VIEW `omni_testdumprestores`.`parameterized`
| AS SELECT id
| FROM omni_testdumprestores.src
| WHERE id = {wanted:UInt64};
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_names`
| --
| CREATE VIEW `omni_testdumprestores`.`v_names`
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testdumprestores.src;
< ok 0 -
> exec
|
|
| --
| -- View structure for `a_first`
| --
| CREATE VIEW `omni_testdumprestores`.`a_first`
| (
|     `id` UInt64
| )
| AS SELECT id
| FROM omni_testdumprestores.v_names;
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_source`
| --
| CREATE VIEW `omni_testdumprestores`.`v_source`
| (
|     `id` UInt64
| )
| AS SELECT id
| FROM omni_testdumprestores.src;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `view_dict`
| --
| CREATE DICTIONARY `omni_testdumprestores`.`view_dict`
| (
|     `id` UInt64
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
| -- Materialized view structure for `as_definer`
| --
| CREATE MATERIALIZED VIEW `omni_testdumprestores`.`as_definer` TO omni_testdumprestores.target
| (
|     `id` UInt64,
|     `name` String
| )
| DEFINER = omni_dump_definer
| SQL SECURITY DEFINER
| COMMENT 'runs as its definer'
| AS SELECT
|     id,
|     name
| FROM omni_testdumprestores.src;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `dict_table`
| --
| CREATE TABLE `omni_testdumprestores`.`dict_table`
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testdumprestores.dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_dict`
| --
| CREATE MATERIALIZED VIEW `omni_testdumprestores`.`a_dict` TO omni_testdumprestores.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'z' AS name
| FROM omni_testdumprestores.dict_table;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `mv_base`
| --
| CREATE MATERIALIZED VIEW `omni_testdumprestores`.`mv_base` TO omni_testdumprestores.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'omni_testdumprestores.a_top' AS name
| FROM omni_testdumprestores.src;
< ok 0 -
> exec
|
|
| --
| -- View structure for `v_bridge`
| --
| CREATE VIEW `omni_testdumprestores`.`v_bridge`
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testdumprestores.mv_base;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_top`
| --
| CREATE MATERIALIZED VIEW `omni_testdumprestores`.`a_top` TO omni_testdumprestores.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testdumprestores.v_bridge;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `nl\nmv`
| --
| CREATE MATERIALIZED VIEW `omni_testdumprestores`.`nl\nmv` TO omni_testdumprestores.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'x' AS name
| FROM omni_testdumprestores.src;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_after`
| --
| CREATE MATERIALIZED VIEW `omni_testdumprestores`.`a_after` TO omni_testdumprestores.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     'y' AS name
| FROM omni_testdumprestores.`nl\nmv`;
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `refreshed`
| --
| CREATE MATERIALIZED VIEW `omni_testdumprestores`.`refreshed`
| REFRESH EVERY 100 YEAR OFFSET 1 YEAR RANDOMIZE FOR 1 MINUTE SETTINGS refresh_retries = 3 APPEND TO omni_testdumprestores.target
| (
|     `id` UInt64,
|     `name` String
| )
| DEFINER = default
| SQL SECURITY DEFINER
| AS SELECT
|     id,
|     name
| FROM omni_testdumprestores.src;
< ok 0 -
> exec
|
|
| --
| -- Table structure for `view_dict_table`
| --
| CREATE TABLE `omni_testdumprestores`.`view_dict_table`
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testdumprestores.view_dict');
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `z_src_mv`
| --
| CREATE MATERIALIZED VIEW `omni_testdumprestores`.`z_src_mv` TO omni_testdumprestores.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     ` omni_testdumprestores.a_mv_dict_table `.id,
|     'm' AS name
| FROM omni_testdumprestores.src AS ` omni_testdumprestores.a_mv_dict_table `;
< ok 0 -
> exec
|
|
| --
| -- Dictionary structure for `mv_dict`
| --
| CREATE DICTIONARY `omni_testdumprestores`.`mv_dict`
| (
|     `id` UInt64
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
| -- Dictionary structure for `query_dict`
| --
| CREATE DICTIONARY `omni_testdumprestores`.`query_dict`
| (
|     `id` UInt64
| )
| PRIMARY KEY id
| SOURCE(CLICKHOUSE(QUERY 'SELECT id FROM omni_testdumprestores.z_src_mv'))
| LIFETIME(MIN 0 MAX 300)
| LAYOUT(FLAT());
< ok 0 -
> exec
|
|
| --
| -- Materialized view structure for `a_in`
| --
| CREATE MATERIALIZED VIEW `omni_testdumprestores`.`a_in` TO omni_testdumprestores.target
| (
|     `id` UInt64,
|     `name` String
| )
| AS SELECT
|     id,
|     name
| FROM omni_testdumprestores.src
| WHERE id IN (omni_testdumprestores.z_src_mv);
< ok 0 -
> exec
|
|
| --
| -- Table structure for `a_mv_dict_table`
| --
| CREATE TABLE `omni_testdumprestores`.`a_mv_dict_table`
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testdumprestores.mv_dict');
< ok 0 -
> exec
|
|
| --
| -- Table structure for `a_query_dict_table`
| --
| CREATE TABLE `omni_testdumprestores`.`a_query_dict_table`
| (
|     `id` UInt64
| )
| ENGINE = Dictionary('omni_testdumprestores.query_dict');
< ok 0 -
> exec
|
|
| --
| -- Row policy structure for `everything` ON `omni_testdumprestores`.*
| --
| CREATE ROW POLICY OR REPLACE `everything` ON `omni_testdumprestores`.* FOR SELECT USING 1 TO `omni_dump_reader`;
< ok 0 -
> exec
|
|
| --
| -- Row policy structure for `absent` ON `omni_testdumprestores`.`not_there`
| --
| CREATE ROW POLICY OR REPLACE `absent` ON `omni_testdumprestores`.`not_there` FOR SELECT USING id IN (SELECT id FROM src) TO ALL;
< ok 0 -
> exec
|
|
| --
| -- Row policy structure for `nobody` ON `omni_testdumprestores`.`src`
| --
| CREATE ROW POLICY OR REPLACE `nobody` ON `omni_testdumprestores`.`src`;
< ok 0 -
> exec
|
|
| --
| -- Row policy structure for `odd policy` ON `omni_testdumprestores`.`src`
| --
| CREATE ROW POLICY OR REPLACE `odd policy` ON `omni_testdumprestores`.`src` AS RESTRICTIVE FOR SELECT USING id > 0 TO ALL EXCEPT `omni_dump_reader`;
< ok 0 -
> exec
|
|
| --
| -- Row policy structure for `tenant` ON `omni_testdumprestores`.`src`
| --
| CREATE ROW POLICY OR REPLACE `tenant` ON `omni_testdumprestores`.`src` FOR SELECT USING name != '' TO `omni_dump_reader`;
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
| .events
: string
| CREATE TABLE omni_testdumprestores.`.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| .innerXid.events
: string
| CREATE TABLE omni_testdumprestores.`.innerXid.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| a_after
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_after TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'y' AS name FROM omni_testdumprestores.`nl\nmv`
< row
: string
| a_default
: string
| CREATE TABLE omni_testdumprestores.a_default (`id` UInt64, `name` String DEFAULT dictGet('omni_testdumprestores.dict', 'name', id)) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| a_dict
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_dict TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'z' AS name FROM omni_testdumprestores.dict_table
< row
: string
| a_first
: string
| CREATE VIEW omni_testdumprestores.a_first (`id` UInt64) AS SELECT id FROM omni_testdumprestores.v_names
< row
: string
| a_in
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_in TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.src WHERE id IN (omni_testdumprestores.z_src_mv)
< row
: string
| a_mv_dict_table
: string
| CREATE TABLE omni_testdumprestores.a_mv_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.mv_dict')
< row
: string
| a_query_dict_table
: string
| CREATE TABLE omni_testdumprestores.a_query_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.query_dict')
< row
: string
| a_top
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_top TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.v_bridge
< row
: string
| as_definer
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.as_definer TO omni_testdumprestores.target (`id` UInt64, `name` String) DEFINER = omni_dump_definer SQL SECURITY DEFINER COMMENT 'runs as its definer' AS SELECT id, name FROM omni_testdumprestores.src
< row
: string
| as_invoker
: string
| CREATE VIEW omni_testdumprestores.as_invoker (`TTL` UInt64) SQL SECURITY INVOKER COMMENT 'runs as its reader' AS SELECT id AS TTL FROM omni_testdumprestores.src
< row
: string
| descending
: string
| CREATE TABLE omni_testdumprestores.descending (`a` UInt32, `b` UInt32) ENGINE = MergeTree ORDER BY tuple(a DESC, b) SETTINGS allow_experimental_reverse_key = 1, index_granularity = 8192
< row
: string
| dict
: string
| CREATE DICTIONARY omni_testdumprestores.dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| dict_table
: string
| CREATE TABLE omni_testdumprestores.dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.dict')
< row
: string
| every_attribute
: string
| CREATE DICTIONARY omni_testdumprestores.every_attribute (`id` UInt64, `parent` UInt64 DEFAULT 0 HIERARCHICAL, `name` String DEFAULT 'a' INJECTIVE, `upper_name` String EXPRESSION upper(name)) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src' DB 'omni_testdumprestores' USER 'default' PASSWORD '[HIDDEN]')) LIFETIME(MIN 1 MAX 300) LAYOUT(HASHED(SHARDS 2)) SETTINGS(max_threads = 2) COMMENT 'every attribute option'
< row
: string
| every_clause
: string
| CREATE TABLE omni_testdumprestores.every_clause (`id` UInt64 CODEC(Delta(8), ZSTD(3)), `day` Date COMMENT 'it\'s', `TTL` UInt32, `name` String DEFAULT 'x' COMMENT 'a \\ name' CODEC(NONE) TTL day + toIntervalDay(1) SETTINGS (max_compress_block_size = 2048, min_compress_block_size = 1024), `unstored` String EPHEMERAL, `unstored_default` String EPHEMERAL 'q' COMMENT 'with a default', `next` UInt64 ALIAS TTL + 1 COMMENT 'an alias', `doubled` UInt64 MATERIALIZED id * 2, `maybe` Nullable(String), `sketched` UInt32 STATISTICS(tdigest, uniq), `nest.k` Array(String), `nest.v` Array(UInt32), INDEX z_set name TYPE set(100) GRANULARITY 2, INDEX a_pair (id, lower(name)) TYPE minmax GRANULARITY 1, CONSTRAINT positive CHECK id > 0, CONSTRAINT small ASSUME id < 1000, PROJECTION by_name (SELECT name, count() GROUP BY name), PROJECTION sorted (SELECT * ORDER BY name) WITH SETTINGS (index_granularity = 512)) ENGINE = ReplacingMergeTree(id) PARTITION BY (toYYYYMM(day), id % 2) PRIMARY KEY id ORDER BY (id, day) SAMPLE BY id TTL day + toIntervalYear(1) WHERE id = 3, day + toIntervalYear(2) RECOMPRESS CODEC(ZSTD(5)) SETTINGS deduplicate_merge_projection_mode = 'drop', index_granularity = 4096, storage_policy = 'default' COMMENT 'every clause'
< row
: string
| in_memory
: string
| CREATE TABLE omni_testdumprestores.in_memory (`id` UInt64) ENGINE = Memory SETTINGS max_rows_to_keep = 1000, min_rows_to_keep = 100
< row
: string
| line
| break
: string
| CREATE TABLE omni_testdumprestores.`line\nbreak` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| mv_base
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.mv_base TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'omni_testdumprestores.a_top' AS name FROM omni_testdumprestores.src
< row
: string
| mv_dict
: string
| CREATE DICTIONARY omni_testdumprestores.mv_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| nl
| mv
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.`nl\nmv` TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'x' AS name FROM omni_testdumprestores.src
< row
: string
| nowhere
: string
| CREATE TABLE omni_testdumprestores.nowhere (`id` UInt64) ENGINE = `Null` COMMENT 'keeps nothing'
< row
: string
| odd-name
: string
| CREATE TABLE omni_testdumprestores.`odd-name` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| parameterized
: string
| CREATE VIEW omni_testdumprestores.parameterized AS SELECT id FROM omni_testdumprestores.src WHERE id = {wanted:UInt64}
< row
: string
| parenthesized
: string
| CREATE TABLE omni_testdumprestores.parenthesized (`a` UInt32, `b` UInt32) ENGINE = MergeTree ORDER BY (a) SETTINGS index_granularity = 8192
< row
: string
| query_dict
: string
| CREATE DICTIONARY omni_testdumprestores.query_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(QUERY 'SELECT id FROM omni_testdumprestores.z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| ranged
: string
| CREATE DICTIONARY omni_testdumprestores.ranged (`id` UInt64, `since` Date, `until` Date, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 0) LAYOUT(RANGE_HASHED()) RANGE(MIN since MAX until)
< row
: string
| refreshed
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.refreshed REFRESH EVERY 100 YEAR OFFSET 1 YEAR RANDOMIZE FOR 1 MINUTE SETTINGS refresh_retries = 3 APPEND TO omni_testdumprestores.target (`id` UInt64, `name` String) DEFINER = default SQL SECURITY DEFINER AS SELECT id, name FROM omni_testdumprestores.src
< row
: string
| remote
: string
| CREATE TABLE omni_testdumprestores.remote (`id` UInt64) ENGINE = MySQL('mysql.example.com:3306', 'db', 't', 'reader', '[HIDDEN]')
< row
: string
| src
: string
| CREATE TABLE omni_testdumprestores.src (`id` UInt64, `name` String, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 4096 COMMENT 'the source'
< row
: string
| target
: string
| CREATE TABLE omni_testdumprestores.target (`id` UInt64, `name` String) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
< row
: string
| ten
: string
| CREATE TABLE omni_testdumprestores.ten (`number` UInt64) AS numbers(10)
< row
: string
| v_bridge
: string
| CREATE VIEW omni_testdumprestores.v_bridge (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.mv_base
< row
: string
| v_names
: string
| CREATE VIEW omni_testdumprestores.v_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.src
< row
: string
| v_source
: string
| CREATE VIEW omni_testdumprestores.v_source (`id` UInt64) AS SELECT id FROM omni_testdumprestores.src
< row
: string
| view_dict
: string
| CREATE DICTIONARY omni_testdumprestores.view_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'v_source')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
< row
: string
| view_dict_table
: string
| CREATE TABLE omni_testdumprestores.view_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.view_dict')
< row
: string
| z_src_mv
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.z_src_mv TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT ` omni_testdumprestores.a_mv_dict_table `.id, 'm' AS name FROM omni_testdumprestores.src AS ` omni_testdumprestores.a_mv_dict_table `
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
| omni_testdumprestores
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
| dictGet('omni_testdumprestores.dict', 'name', id)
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
| as_definer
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
| as_definer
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
| as_invoker
: string
| TTL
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
| descending
: string
| a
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
| descending
: string
| b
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
| every_attribute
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
| every_attribute
: string
| parent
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
| every_attribute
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
| every_attribute
: string
| upper_name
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
| every_clause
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
| every_clause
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
| it's
< row
: string
| every_clause
: string
| TTL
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
| every_clause
: string
| name
: uint64 4
: string
| 'x'
: string
| 0
: string
| String
: string
|
: string
|
: string
| a \ name
< row
: string
| every_clause
: string
| unstored
: uint64 5
: string
| defaultValueOfTypeName('String')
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
| every_clause
: string
| unstored_default
: uint64 6
: string
| 'q'
: string
| 0
: string
| String
: string
|
: string
|
: string
| with a default
< row
: string
| every_clause
: string
| next
: uint64 7
: string
| TTL + 1
: string
| 0
: string
| UInt64
: string
|
: string
|
: string
| an alias
< row
: string
| every_clause
: string
| doubled
: uint64 8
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
| every_clause
: string
| maybe
: uint64 9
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
| every_clause
: string
| sketched
: uint64 10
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
| every_clause
: string
| nest.k
: uint64 11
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
| every_clause
: string
| nest.v
: uint64 12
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
| in_memory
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
| nowhere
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
| parenthesized
: string
| a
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
| parenthesized
: string
| b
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
| ranged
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
| ranged
: string
| since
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
| ranged
: string
| until
: uint64 3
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
| ranged
: string
| name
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
| refreshed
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
| refreshed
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
| ten
: string
| number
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
| omni_testdumprestores
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "default_kind" "String" "string"
< column "default_expression" "String" "string"
< row
: string
| every_clause
: string
| doubled
: string
| MATERIALIZED
: string
| id * 2
< row
: string
| every_clause
: string
| next
: string
| ALIAS
: string
| TTL + 1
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
| omni_testdumprestores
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
| .events
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.`.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| .innerXid.events
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.`.innerXid.events` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| a_after
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_after TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'y' AS name FROM omni_testdumprestores.`nl\nmv`
: string
| SELECT
|     id,
|     'y' AS name
| FROM omni_testdumprestores.`nl\nmv`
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
| CREATE TABLE omni_testdumprestores.a_default (`id` UInt64, `name` String DEFAULT dictGet('omni_testdumprestores.dict', 'name', id)) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| a_dict
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_dict TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'z' AS name FROM omni_testdumprestores.dict_table
: string
| SELECT
|     id,
|     'z' AS name
| FROM omni_testdumprestores.dict_table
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
| CREATE VIEW omni_testdumprestores.a_first (`id` UInt64) AS SELECT id FROM omni_testdumprestores.v_names
: string
| SELECT id
| FROM omni_testdumprestores.v_names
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
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_in TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.src WHERE id IN (omni_testdumprestores.z_src_mv)
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.src
| WHERE id IN (omni_testdumprestores.z_src_mv)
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
| CREATE TABLE omni_testdumprestores.a_mv_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.mv_dict')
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
| a_query_dict_table
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.a_query_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.query_dict')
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
| a_top
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.a_top TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.v_bridge
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.v_bridge
: string
|
: string
|
: string
|
< row
: string
| as_definer
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.as_definer TO omni_testdumprestores.target (`id` UInt64, `name` String) DEFINER = omni_dump_definer SQL SECURITY DEFINER COMMENT 'runs as its definer' AS SELECT id, name FROM omni_testdumprestores.src
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.src
: string
| runs as its definer
: string
|
: string
|
< row
: string
| as_invoker
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testdumprestores.as_invoker (`TTL` UInt64) SQL SECURITY INVOKER COMMENT 'runs as its reader' AS SELECT id AS TTL FROM omni_testdumprestores.src
: string
| SELECT id AS TTL
| FROM omni_testdumprestores.src
: string
| runs as its reader
: string
|
: string
|
< row
: string
| descending
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.descending (`a` UInt32, `b` UInt32) ENGINE = MergeTree ORDER BY tuple(a DESC, b) SETTINGS allow_experimental_reverse_key = 1, index_granularity = 8192
: string
|
: string
|
: string
| a, b
: string
| a, b
< row
: string
| dict
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testdumprestores.dict (`id` UInt64, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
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
| dict_table
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.dict')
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
| every_attribute
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testdumprestores.every_attribute (`id` UInt64, `parent` UInt64 DEFAULT 0 HIERARCHICAL, `name` String DEFAULT 'a' INJECTIVE, `upper_name` String EXPRESSION upper(name)) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src' DB 'omni_testdumprestores' USER 'default' PASSWORD '[HIDDEN]')) LIFETIME(MIN 1 MAX 300) LAYOUT(HASHED(SHARDS 2)) SETTINGS(max_threads = 2) COMMENT 'every attribute option'
: string
|
: string
| every attribute option
: string
|
: string
|
< row
: string
| every_clause
: string
| ReplacingMergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.every_clause (`id` UInt64 CODEC(Delta(8), ZSTD(3)), `day` Date COMMENT 'it\'s', `TTL` UInt32, `name` String DEFAULT 'x' COMMENT 'a \\ name' CODEC(NONE) TTL day + toIntervalDay(1) SETTINGS (max_compress_block_size = 2048, min_compress_block_size = 1024), `unstored` String EPHEMERAL, `unstored_default` String EPHEMERAL 'q' COMMENT 'with a default', `next` UInt64 ALIAS TTL + 1 COMMENT 'an alias', `doubled` UInt64 MATERIALIZED id * 2, `maybe` Nullable(String), `sketched` UInt32 STATISTICS(tdigest, uniq), `nest.k` Array(String), `nest.v` Array(UInt32), INDEX z_set name TYPE set(100) GRANULARITY 2, INDEX a_pair (id, lower(name)) TYPE minmax GRANULARITY 1, CONSTRAINT positive CHECK id > 0, CONSTRAINT small ASSUME id < 1000, PROJECTION by_name (SELECT name, count() GROUP BY name), PROJECTION sorted (SELECT * ORDER BY name) WITH SETTINGS (index_granularity = 512)) ENGINE = ReplacingMergeTree(id) PARTITION BY (toYYYYMM(day), id % 2) PRIMARY KEY id ORDER BY (id, day) SAMPLE BY id TTL day + toIntervalYear(1) WHERE id = 3, day + toIntervalYear(2) RECOMPRESS CODEC(ZSTD(5)) SETTINGS deduplicate_merge_projection_mode = 'drop', index_granularity = 4096, storage_policy = 'default' COMMENT 'every clause'
: string
|
: string
| every clause
: string
| id, day
: string
| id
< row
: string
| in_memory
: string
| Memory
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.in_memory (`id` UInt64) ENGINE = Memory SETTINGS max_rows_to_keep = 1000, min_rows_to_keep = 100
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
| line
| break
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.`line\nbreak` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| mv_base
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.mv_base TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'omni_testdumprestores.a_top' AS name FROM omni_testdumprestores.src
: string
| SELECT
|     id,
|     'omni_testdumprestores.a_top' AS name
| FROM omni_testdumprestores.src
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
| CREATE DICTIONARY omni_testdumprestores.mv_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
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
| nl
| mv
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.`nl\nmv` TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT id, 'x' AS name FROM omni_testdumprestores.src
: string
| SELECT
|     id,
|     'x' AS name
| FROM omni_testdumprestores.src
: string
|
: string
|
: string
|
< row
: string
| nowhere
: string
| Null
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.nowhere (`id` UInt64) ENGINE = `Null` COMMENT 'keeps nothing'
: string
|
: string
| keeps nothing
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
| CREATE TABLE omni_testdumprestores.`odd-name` (`id` UInt64) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| parameterized
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testdumprestores.parameterized AS SELECT id FROM omni_testdumprestores.src WHERE id = {wanted:UInt64}
: string
| SELECT id
| FROM omni_testdumprestores.src
| WHERE id = {wanted:UInt64}
: string
|
: string
|
: string
|
< row
: string
| parenthesized
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.parenthesized (`a` UInt32, `b` UInt32) ENGINE = MergeTree ORDER BY (a) SETTINGS index_granularity = 8192
: string
|
: string
|
: string
| (a)
: string
| (a)
< row
: string
| query_dict
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testdumprestores.query_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(QUERY 'SELECT id FROM omni_testdumprestores.z_src_mv')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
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
| ranged
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE DICTIONARY omni_testdumprestores.ranged (`id` UInt64, `since` Date, `until` Date, `name` String) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'src')) LIFETIME(MIN 0 MAX 0) LAYOUT(RANGE_HASHED()) RANGE(MIN since MAX until)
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
| refreshed
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.refreshed REFRESH EVERY 100 YEAR OFFSET 1 YEAR RANDOMIZE FOR 1 MINUTE SETTINGS refresh_retries = 3 APPEND TO omni_testdumprestores.target (`id` UInt64, `name` String) DEFINER = default SQL SECURITY DEFINER AS SELECT id, name FROM omni_testdumprestores.src
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.src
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
| CREATE TABLE omni_testdumprestores.remote (`id` UInt64) ENGINE = MySQL('mysql.example.com:3306', 'db', 't', 'reader', '[HIDDEN]')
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
| src
: string
| MergeTree
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.src (`id` UInt64, `name` String, INDEX name_bloom name TYPE bloom_filter GRANULARITY 4) ENGINE = MergeTree PRIMARY KEY id ORDER BY (id, name) SETTINGS index_granularity = 4096 COMMENT 'the source'
: string
|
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
| CREATE TABLE omni_testdumprestores.target (`id` UInt64, `name` String) ENGINE = MergeTree ORDER BY id SETTINGS index_granularity = 8192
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
| ten
: string
| SystemNumbers
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.ten (`number` UInt64) AS numbers(10)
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
| v_bridge
: string
| View
: uint64 0
: uint64 0
: string
| CREATE VIEW omni_testdumprestores.v_bridge (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.mv_base
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.mv_base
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
| CREATE VIEW omni_testdumprestores.v_names (`id` UInt64, `name` String) AS SELECT id, name FROM omni_testdumprestores.src
: string
| SELECT
|     id,
|     name
| FROM omni_testdumprestores.src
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
| CREATE VIEW omni_testdumprestores.v_source (`id` UInt64) AS SELECT id FROM omni_testdumprestores.src
: string
| SELECT id
| FROM omni_testdumprestores.src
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
| CREATE DICTIONARY omni_testdumprestores.view_dict (`id` UInt64) PRIMARY KEY id SOURCE(CLICKHOUSE(TABLE 'v_source')) LIFETIME(MIN 0 MAX 300) LAYOUT(FLAT())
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
| view_dict_table
: string
| Dictionary
: uint64 0
: uint64 0
: string
| CREATE TABLE omni_testdumprestores.view_dict_table (`id` UInt64) ENGINE = Dictionary('omni_testdumprestores.view_dict')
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
| z_src_mv
: string
| MaterializedView
: uint64 0
: uint64 0
: string
| CREATE MATERIALIZED VIEW omni_testdumprestores.z_src_mv TO omni_testdumprestores.target (`id` UInt64, `name` String) AS SELECT ` omni_testdumprestores.a_mv_dict_table `.id, 'm' AS name FROM omni_testdumprestores.src AS ` omni_testdumprestores.a_mv_dict_table `
: string
| SELECT
|     ` omni_testdumprestores.a_mv_dict_table `.id,
|     'm' AS name
| FROM omni_testdumprestores.src AS ` omni_testdumprestores.a_mv_dict_table `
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
| omni_testdumprestores
< result
< column "table" "String" "string"
< column "name" "String" "string"
< column "type" "String" "string"
< column "expr" "String" "string"
< column "granularity" "UInt64" "uint64"
< row
: string
| every_clause
: string
| a_pair
: string
| minmax
: string
| id, lower(name)
: uint64 1
< row
: string
| every_clause
: string
| z_set
: string
| set
: string
| name
: uint64 2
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
| omni_testdumprestores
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
