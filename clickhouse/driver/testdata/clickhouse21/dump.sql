-- The dump corpus (clickhouse/driver/testdata/dump/corpus.sql) trimmed to what
-- ClickHouse 21.3 holds, which TestClickHouse21* hold omni's output to. 21.3
-- has no table COMMENT, no row policy on a whole database (ON db.*), no
-- dictionary without an attribute beside its key, and no dictionary source
-- QUERY, so the source has no comment, each dictionary has a name attribute,
-- and the query-sourced dictionary and the table that loads it are left out. A
-- materialized view's query there resolves no table alias, so z_src_mv reads
-- src by its name. The materialized view with its own engine is left out too:
-- its inner table's name is a fresh UUID, which no recording can replay.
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
SETTINGS index_granularity = 4096;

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
CREATE VIEW v_source AS SELECT id, name FROM src;

CREATE DICTIONARY view_dict (
  id UInt64,
  name String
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
CREATE MATERIALIZED VIEW z_src_mv TO target AS SELECT id, 'm' AS name FROM src;

CREATE DICTIONARY mv_dict (
  id UInt64,
  name String
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'z_src_mv'))
LAYOUT(FLAT())
LIFETIME(300);

CREATE TABLE a_mv_dict_table (
  id UInt64
)
ENGINE = Dictionary('$database.mv_dict');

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

-- Row policies: one a role reads through, and a restrictive one whose name
-- needs backquotes and that applies to everyone but that role. A row policy is
-- an access entity that outlives the database, so the dump states each with OR
-- REPLACE.
CREATE ROLE omni_dump_reader;

CREATE ROW POLICY tenant ON src FOR SELECT USING name != '' TO omni_dump_reader;

CREATE ROW POLICY `odd policy` ON src AS RESTRICTIVE FOR SELECT USING id > 0 TO ALL EXCEPT omni_dump_reader;
