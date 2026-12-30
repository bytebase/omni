-- The schema the dump tests read: a MergeTree table with an index, a primary
-- key, a setting and a comment; a table the materialized views write to; a name
-- that needs backquotes; a user table whose name starts with the dot ClickHouse
-- uses for a materialized view's storage; a name that holds a line break; a
-- dictionary, and a table that reads it; a view, and a view over it under a name
-- that sorts first; two materialized views, the first holding the other's name
-- in a literal; row policies, one of them on the whole database; and a
-- materialized view with its own engine, whose inner table only the server
-- names.
--
-- $database stands for the database the test created, which the dictionary's
-- source, the materialized view's literal and a row policy name.
CREATE TABLE src (
  id UInt64,
  name String,
  INDEX name_bloom name TYPE bloom_filter GRANULARITY 4
)
ENGINE = MergeTree
ORDER BY (id, name)
PRIMARY KEY id
SETTINGS index_granularity = 4096
COMMENT 'the source';

CREATE TABLE target (
  id UInt64,
  name String
)
ENGINE = MergeTree
ORDER BY id;

CREATE TABLE `odd-name` (
  id UInt64
)
ENGINE = MergeTree
ORDER BY id;

CREATE TABLE `.events` (
  id UInt64
)
ENGINE = MergeTree
ORDER BY id;

-- A name the internal-table pattern must not take for one: its underscores are
-- what a LIKE pattern would read as wildcards.
CREATE TABLE `.innerXid.events` (
  id UInt64
)
ENGINE = MergeTree
ORDER BY id;

CREATE TABLE `line
break` (
  id UInt64
)
ENGINE = MergeTree
ORDER BY id;

CREATE DICTIONARY dict (
  id UInt64,
  name String
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'src'))
LAYOUT(FLAT())
LIFETIME(300);

-- A dictionary whose source is a view, and a table that loads it: creating the
-- table queries the view, so both follow the views.
CREATE VIEW v_source AS SELECT id FROM src;

CREATE DICTIONARY view_dict (
  id UInt64
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'v_source'))
LAYOUT(FLAT())
LIFETIME(300);

CREATE TABLE view_dict_table (
  id UInt64
)
ENGINE = Dictionary('$database.view_dict');

CREATE TABLE dict_table (
  id UInt64
)
ENGINE = Dictionary('$database.dict');

-- A dictionary whose source is a materialized view, and a table that loads it
-- under a name that sorts first: creating the table queries the view, so it
-- follows the view.
-- Its table alias is a reference with the spaces around it, in backquotes: a name
-- inside backquotes is part of that name, not a reference to a_mv_dict_table,
-- which loads the dictionary this view sources.
CREATE MATERIALIZED VIEW z_src_mv TO target AS SELECT ` $database.a_mv_dict_table `.id, 'm' AS name FROM src AS ` $database.a_mv_dict_table `;

CREATE DICTIONARY mv_dict (
  id UInt64
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'z_src_mv'))
LAYOUT(FLAT())
LIFETIME(300);

CREATE TABLE a_mv_dict_table (
  id UInt64
)
ENGINE = Dictionary('$database.mv_dict');

-- A dictionary whose source is a query, and a table that loads it under a name
-- that sorts first: the query reads z_src_mv, which the server parses like any
-- other statement.
CREATE DICTIONARY query_dict (
  id UInt64
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(QUERY 'SELECT id FROM $database.z_src_mv'))
LAYOUT(FLAT())
LIFETIME(300);

CREATE TABLE a_query_dict_table (
  id UInt64
)
ENGINE = Dictionary('$database.query_dict');

CREATE VIEW v_names AS SELECT id, name FROM src;

-- A view states its columns, which ClickHouse creates without resolving its
-- query, so this one replays before the view it reads.
CREATE VIEW a_first AS SELECT id FROM v_names;

CREATE MATERIALIZED VIEW mv_base TO target AS SELECT id, '$database.a_top' AS name FROM src;


-- An ordinary view reads mv_base, and a materialized view reads that view: a
-- materialized view resolves its source when it is created, through the view, so
-- the dump has to write mv_base first whatever the names say. The literal above
-- names a_top and is not a read.
CREATE VIEW v_bridge AS SELECT id, name FROM mv_base;

CREATE MATERIALIZED VIEW a_top TO target AS SELECT id, name FROM v_bridge;

-- A materialized view whose name holds a line break, and one that reads it under
-- a name that sorts first: the reference the dump looks for is the rendering
-- ClickHouse writes, with the line break escaped.
CREATE MATERIALIZED VIEW `nl
mv` TO target AS SELECT id, 'x' AS name FROM src;

CREATE MATERIALIZED VIEW a_after TO target AS SELECT id, 'y' AS name FROM `nl
mv`;

-- A materialized view reading a table on the Dictionary engine, under a name that
-- sorts first: creating it needs the dictionary table, which loads the
-- dictionary.
CREATE MATERIALIZED VIEW a_dict TO target AS SELECT id, 'z' AS name FROM dict_table;

-- A table under a name that sorts first whose column defaults to a dictionary's
-- attribute: creating it needs the dictionary.
CREATE TABLE a_default (
  id UInt64,
  name String DEFAULT dictGet('$database.dict', 'name', id)
)
ENGINE = MergeTree
ORDER BY id;

-- A materialized view that reads another only through IN.
CREATE MATERIALIZED VIEW a_in TO target AS SELECT id, name FROM src WHERE id IN z_src_mv;

-- A table whose engine holds a password, which the server states as [HIDDEN]
-- and so does the dump.
CREATE TABLE remote (id UInt64) ENGINE = MySQL('mysql.example.com:3306', 'db', 't', 'reader', 'password');

-- Row policies: one a role reads through, a restrictive one whose name needs
-- backquotes and that applies to everyone but that role, one on a table the
-- database does not have, one that states no condition and applies to nobody,
-- and one on every table of the database. A row policy is an access entity that outlives the database,
-- so the dump states each with OR REPLACE.
CREATE ROLE omni_dump_reader;

CREATE ROW POLICY tenant ON src FOR SELECT USING name != '' TO omni_dump_reader;

CREATE ROW POLICY `odd policy` ON src AS RESTRICTIVE FOR SELECT USING id > 0 TO ALL EXCEPT omni_dump_reader;

CREATE ROW POLICY absent ON not_there FOR SELECT USING id IN (SELECT id FROM src) TO ALL;

CREATE ROW POLICY nobody ON src;

CREATE ROW POLICY everything ON $database.* USING 1 TO omni_dump_reader;

-- A table that states every clause a table, a column, an index, a constraint
-- and a projection can. TTL is a column's name too, which the server states
-- without quotes: a clause starts only where an expression has ended.
CREATE TABLE every_clause (
  id UInt64 CODEC(Delta, ZSTD(3)),
  day Date COMMENT 'it''s',
  `TTL` UInt32,
  name String DEFAULT 'x' COMMENT 'a \\ name' CODEC(NONE) TTL day + INTERVAL 1 DAY SETTINGS (max_compress_block_size = 2048, min_compress_block_size = 1024),
  unstored String EPHEMERAL,
  unstored_default String EPHEMERAL 'q' COMMENT 'with a default',
  next UInt64 ALIAS `TTL` + 1 COMMENT 'an alias',
  doubled UInt64 MATERIALIZED id * 2,
  maybe Nullable(String),
  sketched UInt32 STATISTICS(tdigest, uniq),
  nest Nested(k String, v UInt32),
  INDEX z_set name TYPE set(100) GRANULARITY 2,
  INDEX a_pair (id, lower(name)) TYPE minmax GRANULARITY 1,
  CONSTRAINT positive CHECK id > 0,
  CONSTRAINT small ASSUME id < 1000,
  PROJECTION by_name (SELECT name, count() GROUP BY name),
  PROJECTION sorted (SELECT * ORDER BY name) WITH SETTINGS (index_granularity = 512)
)
ENGINE = ReplacingMergeTree(id)
PARTITION BY (toYYYYMM(day), id % 2)
PRIMARY KEY id
ORDER BY (id, day)
SAMPLE BY id
TTL day + INTERVAL 1 YEAR DELETE WHERE id = 3, day + INTERVAL 2 YEAR RECOMPRESS CODEC(ZSTD(5))
SETTINGS deduplicate_merge_projection_mode = 'drop', index_granularity = 4096, storage_policy = 'default'
COMMENT 'every clause';

-- A sorting key with a direction, and keys the server states in parentheses.
CREATE TABLE descending (a UInt32, b UInt32) ENGINE = MergeTree ORDER BY (a DESC, b) SETTINGS allow_experimental_reverse_key = 1;

CREATE TABLE parenthesized (a UInt32, b UInt32) ENGINE = MergeTree ORDER BY (a);

-- Tables whose engine is a keyword, takes settings but no key, and is stated by
-- a table function.
CREATE TABLE nowhere (id UInt64) ENGINE = Null COMMENT 'keeps nothing';

CREATE TABLE in_memory (id UInt64) ENGINE = Memory SETTINGS max_rows_to_keep = 1000, min_rows_to_keep = 100;

CREATE TABLE ten AS numbers(10);

-- Dictionaries with every attribute option, a layout's own settings, a password
-- the server hides, settings, a comment and a range.
CREATE DICTIONARY every_attribute (
  id UInt64,
  parent UInt64 DEFAULT 0 HIERARCHICAL,
  name String DEFAULT 'a' INJECTIVE,
  upper_name String EXPRESSION upper(name)
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'src' DB '$database' USER 'default' PASSWORD 'password'))
LIFETIME(MIN 1 MAX 300)
LAYOUT(HASHED(SHARDS 2))
SETTINGS(max_threads = 2)
COMMENT 'every attribute option';

CREATE DICTIONARY ranged (id UInt64, since Date, until Date, name String)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'src'))
LAYOUT(RANGE_HASHED())
RANGE(MIN since MAX until)
LIFETIME(0);

-- Views that state who they run as, a comment, a parameter, which leaves a view
-- without columns, and a materialized view that is refreshed. The refreshed one
-- waits a century, so no refresh runs while a test reads it.
CREATE USER omni_dump_definer IDENTIFIED WITH no_password;

CREATE VIEW as_invoker SQL SECURITY INVOKER AS SELECT id AS `TTL` FROM src COMMENT 'runs as its reader';

CREATE VIEW parameterized AS SELECT id FROM src WHERE id = {wanted:UInt64};

CREATE MATERIALIZED VIEW as_definer TO target DEFINER = omni_dump_definer SQL SECURITY DEFINER AS SELECT id, name FROM src COMMENT 'runs as its definer';

CREATE MATERIALIZED VIEW refreshed REFRESH EVERY 100 YEAR OFFSET 1 YEAR RANDOMIZE FOR 1 MINUTE SETTINGS refresh_retries = 3 APPEND TO target EMPTY AS SELECT id, name FROM src;

CREATE MATERIALIZED VIEW mv_own ENGINE = MergeTree ORDER BY id AS SELECT id FROM src; -- not restorable: TestDumpGaps
