--
-- Table structure for `.events`
--
CREATE TABLE `omni_testdump`.`.events`
(
    `id` UInt64
)
ENGINE = MergeTree
ORDER BY id
SETTINGS index_granularity = 8192;

--
-- Table structure for `.innerXid.events`
--
CREATE TABLE `omni_testdump`.`.innerXid.events`
(
    `id` UInt64
)
ENGINE = MergeTree
ORDER BY id
SETTINGS index_granularity = 8192;

--
-- Table structure for `descending`
--
CREATE TABLE `omni_testdump`.`descending`
(
    `a` UInt32,
    `b` UInt32
)
ENGINE = MergeTree
ORDER BY tuple(a DESC, b)
SETTINGS allow_experimental_reverse_key = 1, index_granularity = 8192;

--
-- Table structure for `every_clause`
--
CREATE TABLE `omni_testdump`.`every_clause`
(
    `id` UInt64 CODEC(Delta(8), ZSTD(3)),
    `day` Date COMMENT 'it\'s',
    `TTL` UInt32,
    `name` String DEFAULT 'x' COMMENT 'a \\ name' CODEC(NONE) TTL day + toIntervalDay(1) SETTINGS (max_compress_block_size = 2048, min_compress_block_size = 1024),
    `unstored` String EPHEMERAL,
    `unstored_default` String EPHEMERAL 'q' COMMENT 'with a default',
    `next` UInt64 ALIAS TTL + 1 COMMENT 'an alias',
    `doubled` UInt64 MATERIALIZED id * 2,
    `maybe` Nullable(String),
    `sketched` UInt32 STATISTICS(tdigest, uniq),
    `nest.k` Array(String),
    `nest.v` Array(UInt32),
    INDEX `z_set` name TYPE set(100) GRANULARITY 2,
    INDEX `a_pair` (id, lower(name)) TYPE minmax GRANULARITY 1,
    CONSTRAINT `positive` CHECK id > 0,
    CONSTRAINT `small` ASSUME id < 1000,
    PROJECTION `by_name` (SELECT name, count() GROUP BY name),
    PROJECTION `sorted` (SELECT * ORDER BY name) WITH SETTINGS (index_granularity = 512)
)
ENGINE = ReplacingMergeTree(id)
PARTITION BY (toYYYYMM(day), id % 2)
PRIMARY KEY id
ORDER BY (id, day)
SAMPLE BY id
TTL day + toIntervalYear(1) WHERE id = 3, day + toIntervalYear(2) RECOMPRESS CODEC(ZSTD(5))
SETTINGS deduplicate_merge_projection_mode = 'drop', index_granularity = 4096, storage_policy = 'default'
COMMENT 'every clause';

--
-- Table structure for `in_memory`
--
CREATE TABLE `omni_testdump`.`in_memory`
(
    `id` UInt64
)
ENGINE = Memory
SETTINGS max_rows_to_keep = 1000, min_rows_to_keep = 100;

--
-- Table structure for `line\nbreak`
--
CREATE TABLE `omni_testdump`.`line\nbreak`
(
    `id` UInt64
)
ENGINE = MergeTree
ORDER BY id
SETTINGS index_granularity = 8192;

--
-- Table structure for `nowhere`
--
CREATE TABLE `omni_testdump`.`nowhere`
(
    `id` UInt64
)
ENGINE = Null
COMMENT 'keeps nothing';

--
-- Table structure for `odd-name`
--
CREATE TABLE `omni_testdump`.`odd-name`
(
    `id` UInt64
)
ENGINE = MergeTree
ORDER BY id
SETTINGS index_granularity = 8192;

--
-- Table structure for `parenthesized`
--
CREATE TABLE `omni_testdump`.`parenthesized`
(
    `a` UInt32,
    `b` UInt32
)
ENGINE = MergeTree
ORDER BY (a)
SETTINGS index_granularity = 8192;

--
-- Table structure for `remote`
--
CREATE TABLE `omni_testdump`.`remote`
(
    `id` UInt64
)
ENGINE = MySQL('mysql.example.com:3306', 'db', 't', 'reader', '[HIDDEN]');

--
-- Table structure for `src`
--
CREATE TABLE `omni_testdump`.`src`
(
    `id` UInt64,
    `name` String,
    INDEX `name_bloom` name TYPE bloom_filter GRANULARITY 4
)
ENGINE = MergeTree
PRIMARY KEY id
ORDER BY (id, name)
SETTINGS index_granularity = 4096
COMMENT 'the source';

--
-- Table structure for `target`
--
CREATE TABLE `omni_testdump`.`target`
(
    `id` UInt64,
    `name` String
)
ENGINE = MergeTree
ORDER BY id
SETTINGS index_granularity = 8192;

--
-- Table structure for `ten`
--
CREATE TABLE `omni_testdump`.`ten`
(
    `number` UInt64
)
AS numbers(10);

--
-- Dictionary structure for `dict`
--
CREATE DICTIONARY `omni_testdump`.`dict`
(
    `id` UInt64,
    `name` String
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'src'))
LIFETIME(MIN 0 MAX 300)
LAYOUT(FLAT());

--
-- Table structure for `a_default`
--
CREATE TABLE `omni_testdump`.`a_default`
(
    `id` UInt64,
    `name` String DEFAULT dictGet('omni_testdump.dict', 'name', id)
)
ENGINE = MergeTree
ORDER BY id
SETTINGS index_granularity = 8192;

--
-- Dictionary structure for `every_attribute`
--
CREATE DICTIONARY `omni_testdump`.`every_attribute`
(
    `id` UInt64,
    `parent` UInt64 DEFAULT 0 HIERARCHICAL,
    `name` String DEFAULT 'a' INJECTIVE,
    `upper_name` String EXPRESSION upper(name)
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'src' DB 'omni_testdump' USER 'default' PASSWORD '[HIDDEN]'))
LIFETIME(MIN 1 MAX 300)
LAYOUT(HASHED(SHARDS 2))
SETTINGS(max_threads = 2)
COMMENT 'every attribute option';

--
-- Dictionary structure for `ranged`
--
CREATE DICTIONARY `omni_testdump`.`ranged`
(
    `id` UInt64,
    `since` Date,
    `until` Date,
    `name` String
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'src'))
LIFETIME(MIN 0 MAX 0)
LAYOUT(RANGE_HASHED())
RANGE(MIN since MAX until);

--
-- View structure for `as_invoker`
--
CREATE VIEW `omni_testdump`.`as_invoker`
(
    `TTL` UInt64
)
SQL SECURITY INVOKER
COMMENT 'runs as its reader'
AS SELECT id AS TTL
FROM omni_testdump.src;

--
-- View structure for `parameterized`
--
CREATE VIEW `omni_testdump`.`parameterized`
AS SELECT id
FROM omni_testdump.src
WHERE id = {wanted:UInt64};

--
-- View structure for `v_names`
--
CREATE VIEW `omni_testdump`.`v_names`
(
    `id` UInt64,
    `name` String
)
AS SELECT
    id,
    name
FROM omni_testdump.src;

--
-- View structure for `a_first`
--
CREATE VIEW `omni_testdump`.`a_first`
(
    `id` UInt64
)
AS SELECT id
FROM omni_testdump.v_names;

--
-- View structure for `v_source`
--
CREATE VIEW `omni_testdump`.`v_source`
(
    `id` UInt64
)
AS SELECT id
FROM omni_testdump.src;

--
-- Dictionary structure for `view_dict`
--
CREATE DICTIONARY `omni_testdump`.`view_dict`
(
    `id` UInt64
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'v_source'))
LIFETIME(MIN 0 MAX 300)
LAYOUT(FLAT());

--
-- Materialized view structure for `as_definer`
--
CREATE MATERIALIZED VIEW `omni_testdump`.`as_definer` TO omni_testdump.target
(
    `id` UInt64,
    `name` String
)
DEFINER = omni_dump_definer
SQL SECURITY DEFINER
COMMENT 'runs as its definer'
AS SELECT
    id,
    name
FROM omni_testdump.src;

--
-- Table structure for `dict_table`
--
CREATE TABLE `omni_testdump`.`dict_table`
(
    `id` UInt64
)
ENGINE = Dictionary('omni_testdump.dict');

--
-- Materialized view structure for `a_dict`
--
CREATE MATERIALIZED VIEW `omni_testdump`.`a_dict` TO omni_testdump.target
(
    `id` UInt64,
    `name` String
)
AS SELECT
    id,
    'z' AS name
FROM omni_testdump.dict_table;

--
-- Materialized view structure for `mv_base`
--
CREATE MATERIALIZED VIEW `omni_testdump`.`mv_base` TO omni_testdump.target
(
    `id` UInt64,
    `name` String
)
AS SELECT
    id,
    'omni_testdump.a_top' AS name
FROM omni_testdump.src;

--
-- View structure for `v_bridge`
--
CREATE VIEW `omni_testdump`.`v_bridge`
(
    `id` UInt64,
    `name` String
)
AS SELECT
    id,
    name
FROM omni_testdump.mv_base;

--
-- Materialized view structure for `a_top`
--
CREATE MATERIALIZED VIEW `omni_testdump`.`a_top` TO omni_testdump.target
(
    `id` UInt64,
    `name` String
)
AS SELECT
    id,
    name
FROM omni_testdump.v_bridge;

--
-- Materialized view structure for `mv_own`
--
CREATE MATERIALIZED VIEW `omni_testdump`.`mv_own`
(
    `id` UInt64
)
ENGINE = MergeTree
ORDER BY id
SETTINGS index_granularity = 8192
AS SELECT id
FROM omni_testdump.src;

--
-- Materialized view structure for `nl\nmv`
--
CREATE MATERIALIZED VIEW `omni_testdump`.`nl\nmv` TO omni_testdump.target
(
    `id` UInt64,
    `name` String
)
AS SELECT
    id,
    'x' AS name
FROM omni_testdump.src;

--
-- Materialized view structure for `a_after`
--
CREATE MATERIALIZED VIEW `omni_testdump`.`a_after` TO omni_testdump.target
(
    `id` UInt64,
    `name` String
)
AS SELECT
    id,
    'y' AS name
FROM omni_testdump.`nl\nmv`;

--
-- Materialized view structure for `refreshed`
--
CREATE MATERIALIZED VIEW `omni_testdump`.`refreshed`
REFRESH EVERY 100 YEAR OFFSET 1 YEAR RANDOMIZE FOR 1 MINUTE SETTINGS refresh_retries = 3 APPEND TO omni_testdump.target
(
    `id` UInt64,
    `name` String
)
DEFINER = default
SQL SECURITY DEFINER
AS SELECT
    id,
    name
FROM omni_testdump.src;

--
-- Table structure for `view_dict_table`
--
CREATE TABLE `omni_testdump`.`view_dict_table`
(
    `id` UInt64
)
ENGINE = Dictionary('omni_testdump.view_dict');

--
-- Materialized view structure for `z_src_mv`
--
CREATE MATERIALIZED VIEW `omni_testdump`.`z_src_mv` TO omni_testdump.target
(
    `id` UInt64,
    `name` String
)
AS SELECT
    ` omni_testdump.a_mv_dict_table `.id,
    'm' AS name
FROM omni_testdump.src AS ` omni_testdump.a_mv_dict_table `;

--
-- Dictionary structure for `mv_dict`
--
CREATE DICTIONARY `omni_testdump`.`mv_dict`
(
    `id` UInt64
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(TABLE 'z_src_mv'))
LIFETIME(MIN 0 MAX 300)
LAYOUT(FLAT());

--
-- Dictionary structure for `query_dict`
--
CREATE DICTIONARY `omni_testdump`.`query_dict`
(
    `id` UInt64
)
PRIMARY KEY id
SOURCE(CLICKHOUSE(QUERY 'SELECT id FROM omni_testdump.z_src_mv'))
LIFETIME(MIN 0 MAX 300)
LAYOUT(FLAT());

--
-- Materialized view structure for `a_in`
--
CREATE MATERIALIZED VIEW `omni_testdump`.`a_in` TO omni_testdump.target
(
    `id` UInt64,
    `name` String
)
AS SELECT
    id,
    name
FROM omni_testdump.src
WHERE id IN (omni_testdump.z_src_mv);

--
-- Table structure for `a_mv_dict_table`
--
CREATE TABLE `omni_testdump`.`a_mv_dict_table`
(
    `id` UInt64
)
ENGINE = Dictionary('omni_testdump.mv_dict');

--
-- Table structure for `a_query_dict_table`
--
CREATE TABLE `omni_testdump`.`a_query_dict_table`
(
    `id` UInt64
)
ENGINE = Dictionary('omni_testdump.query_dict');

--
-- Row policy structure for `everything` ON `omni_testdump`.*
--
CREATE ROW POLICY OR REPLACE `everything` ON `omni_testdump`.* FOR SELECT USING 1 TO `omni_dump_reader`;

--
-- Row policy structure for `absent` ON `omni_testdump`.`not_there`
--
CREATE ROW POLICY OR REPLACE `absent` ON `omni_testdump`.`not_there` FOR SELECT USING id IN (SELECT id FROM src) TO ALL;

--
-- Row policy structure for `nobody` ON `omni_testdump`.`src`
--
CREATE ROW POLICY OR REPLACE `nobody` ON `omni_testdump`.`src`;

--
-- Row policy structure for `odd policy` ON `omni_testdump`.`src`
--
CREATE ROW POLICY OR REPLACE `odd policy` ON `omni_testdump`.`src` AS RESTRICTIVE FOR SELECT USING id > 0 TO ALL EXCEPT `omni_dump_reader`;

--
-- Row policy structure for `tenant` ON `omni_testdump`.`src`
--
CREATE ROW POLICY OR REPLACE `tenant` ON `omni_testdump`.`src` FOR SELECT USING name != '' TO `omni_dump_reader`;
