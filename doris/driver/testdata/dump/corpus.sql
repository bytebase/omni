-- The shapes a Doris schema dump must carry. Each table states a key model,
-- a distribution, and properties that information_schema does not hold; the
-- views and materialized views state definitions whose order matters; and the
-- procedure's body holds semicolons.

CREATE TABLE duplicate_keys (
	k INT NOT NULL COMMENT 'key column',
	v VARCHAR(20) NULL COMMENT 'a value',
	d DATETIME NULL,
	w INT GENERATED ALWAYS AS (k + 1)
) ENGINE=OLAP
DUPLICATE KEY(k)
COMMENT 'duplicate key table'
DISTRIBUTED BY HASH(k) BUCKETS 3
PROPERTIES("replication_num" = "1");

-- A table with an inline index, added after creation so the dump reads it from
-- SHOW CREATE TABLE rather than from the statement that made the table.
CREATE INDEX duplicate_keys_v ON duplicate_keys (v) USING INVERTED;

CREATE TABLE unique_keys (
	k INT NOT NULL,
	v INT NULL,
	g BIGINT NOT NULL AUTO_INCREMENT
) ENGINE=OLAP
UNIQUE KEY(k)
DISTRIBUTED BY HASH(k) BUCKETS 2
PROPERTIES("replication_num" = "1");

CREATE TABLE aggregate_keys (
	k INT NOT NULL,
	s INT SUM NULL,
	m INT MAX NULL,
	r VARCHAR(10) REPLACE NULL
) ENGINE=OLAP
AGGREGATE KEY(k)
DISTRIBUTED BY HASH(k) BUCKETS 2
PROPERTIES("replication_num" = "1");

-- Dynamic partitioning: the server materializes a window of partitions around
-- the current date and states them with the properties that maintain them.
CREATE TABLE dynamic_partitions (
	d DATE NOT NULL,
	v INT NULL
) ENGINE=OLAP
UNIQUE KEY(d)
PARTITION BY RANGE(d) ()
DISTRIBUTED BY HASH(d) BUCKETS AUTO
PROPERTIES("replication_num" = "1", "dynamic_partition.enable" = "true", "dynamic_partition.time_unit" = "DAY", "dynamic_partition.start" = "-2", "dynamic_partition.end" = "2", "dynamic_partition.prefix" = "p", "dynamic_partition.buckets" = "2");

CREATE TABLE list_partitions (
	k INT NOT NULL,
	v INT NULL
) ENGINE=OLAP
DUPLICATE KEY(k)
PARTITION BY LIST(k) (PARTITION p1 VALUES IN ('1', '2'), PARTITION p2 VALUES IN ('3'))
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1");

-- A partition expression the server keeps as written.
CREATE TABLE auto_partitions (
	d DATE NOT NULL,
	v INT NULL
) ENGINE=OLAP
DUPLICATE KEY(d)
AUTO PARTITION BY RANGE (date_trunc(d, 'day')) ()
DISTRIBUTED BY HASH(d) BUCKETS AUTO
PROPERTIES("replication_num" = "1");

CREATE ALIAS FUNCTION alias_abs(INT) WITH PARAMETER(a) AS abs(a);

-- A synchronous materialized view is an index on its table, not a table of its
-- own: no catalogue lists it, and the table gains it asynchronously.
CREATE TABLE sync_mv_base (
	k INT NOT NULL,
	v INT NULL
) ENGINE=OLAP
DUPLICATE KEY(k)
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1");

CREATE MATERIALIZED VIEW `smv_total` AS SELECT k, sum(v) AS s FROM sync_mv_base GROUP BY k;

-- A name that needs quoting, which SHOW CREATE MATERIALIZED VIEW must keep. It
-- is on a table of its own because Doris refuses a second ALTER on a table whose
-- schema change is still running, which a restore would hit for two views on one.
CREATE TABLE select_mv_base (
	k INT NOT NULL,
	v INT NULL
) ENGINE=OLAP
DUPLICATE KEY(k)
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1");

CREATE MATERIALIZED VIEW `select` AS SELECT k, max(v) AS m FROM select_mv_base GROUP BY k;

CREATE TABLE materialized_view_base (
	k INT NOT NULL,
	v INT NULL
) ENGINE=OLAP
DUPLICATE KEY(k)
DISTRIBUTED BY RANDOM BUCKETS 2
PROPERTIES("replication_num" = "1");

-- The names invert the dependency order: a_child_mv reads z_parent_mv, and
-- a_child_view reads z_parent_view, so a dump that wrote them in name order
-- would not restore.
CREATE MATERIALIZED VIEW z_parent_mv
BUILD DEFERRED REFRESH COMPLETE ON MANUAL
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1")
AS SELECT k, sum(v) AS s FROM materialized_view_base GROUP BY k;

CREATE MATERIALIZED VIEW a_child_mv
BUILD DEFERRED REFRESH COMPLETE ON MANUAL
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1")
AS SELECT k, sum(s) AS s2 FROM z_parent_mv GROUP BY k;

CREATE VIEW z_parent_view (k, v) AS SELECT k, v FROM materialized_view_base;

CREATE VIEW a_child_view (k) AS SELECT k FROM z_parent_view;

-- A view reads a materialized view, which Doris allows in this direction only.
CREATE VIEW b_mv_view (k, s) AS SELECT k, s FROM z_parent_mv;

-- A view that calls the function, so the dump must create functions first.
CREATE VIEW af_function_view (k) AS SELECT alias_abs(k) AS k FROM materialized_view_base;

-- A view body is a query, not a bare SELECT: a set operation, a WITH clause and
-- a scalar subquery each read z_parent_view, and each is alphabetically before
-- it, so the dump must see the reference inside the form to order them.
CREATE VIEW aa_union_view (k) AS SELECT k FROM z_parent_view UNION ALL SELECT k FROM z_parent_view;

CREATE VIEW ab_cte_view (k) AS WITH c AS (SELECT k FROM z_parent_view) SELECT k FROM c;

CREATE VIEW ac_subquery_view (k) AS SELECT (SELECT max(k) FROM z_parent_view) AS k;

-- A CTE that shares a name with a dumped view is not a dependency on it:
-- cyc_parent's WITH clause defines cyc_child, and the view cyc_child reads
-- cyc_parent. Taking the CTE for an object makes the pair a reference cycle,
-- which falls back to name order, cyc_child first, and cannot restore.
CREATE VIEW cyc_parent (k) AS WITH cyc_child AS (SELECT 1 AS k) SELECT k FROM cyc_child;

CREATE VIEW cyc_child (k) AS SELECT k FROM cyc_parent;

DELIMITER //
CREATE PROCEDURE proc_with_body(IN a INT) COMMENT 'doris procedure'
BEGIN
	SET @first = a + 1;
	SET @second = @first * 2;
END//
DELIMITER ;

CREATE TABLE column_shapes (
	k INT NOT NULL,
	quoted_null VARCHAR(50) DEFAULT 'NULL',
	quoted_now VARCHAR(50) DEFAULT 'CURRENT_TIMESTAMP',
	quoted_call VARCHAR(50) DEFAULT 'uuid()',
	today DATE DEFAULT CURRENT_DATE,
	empty VARCHAR(50) DEFAULT '',
	escaped VARCHAR(20) DEFAULT 'a\'b\\c"d',
	nested STRUCT<a:INT, b:ARRAY<STRING>>,
	pairs MAP<INT, STRING>,
	amount DECIMAL(38, 9) DEFAULT '1.5',
	large LARGEINT DEFAULT '1',
	flag BOOLEAN DEFAULT 'true',
	body STRING,
	doc VARIANT,
	`order` INT COMMENT 'a\\b"c''
d',
	INDEX body_words (body) USING INVERTED PROPERTIES("parser" = "english", "support_phrase" = "true") COMMENT 'ic"x''y'
) DUPLICATE KEY(k)
COMMENT 'it''s "a" \\ table'
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1", "bloom_filter_columns" = "quoted_null");

CREATE TABLE identities (
	k BIGINT NOT NULL AUTO_INCREMENT(100),
	stamped DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
	updated DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) UNIQUE KEY(k)
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1", "enable_unique_key_merge_on_write" = "true");

CREATE TABLE aggregate_types (
	k INT NOT NULL,
	h HLL HLL_UNION,
	b BITMAP BITMAP_UNION,
	q QUANTILE_STATE QUANTILE_UNION,
	r INT REPLACE_IF_NOT_NULL DEFAULT '1'
) AGGREGATE KEY(k)
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1");

CREATE TABLE automatic_lists (r VARCHAR(10) NOT NULL, v INT)
DUPLICATE KEY(r)
AUTO PARTITION BY LIST (r) ()
DISTRIBUTED BY HASH(r) BUCKETS 1
PROPERTIES("replication_num" = "1");

CREATE TABLE column_lists (a INT NOT NULL, r VARCHAR(10) NOT NULL)
DUPLICATE KEY(a)
PARTITION BY LIST(a, r) (
	PARTITION p1 VALUES IN (('1', 'x'), ('2', 'y z'))
)
DISTRIBUTED BY HASH(a) BUCKETS 2
PROPERTIES("replication_num" = "1");

CREATE TABLE default_lists (a INT NOT NULL)
DUPLICATE KEY(a)
PARTITION BY LIST(a) (PARTITION p1 VALUES IN ('1'), PARTITION other)
DISTRIBUTED BY HASH(a) BUCKETS 2
PROPERTIES("replication_num" = "1");

CREATE TABLE open_range (d DATE NOT NULL, k INT NOT NULL)
DUPLICATE KEY(d, k)
PARTITION BY RANGE(d, k) (
	PARTITION p0 VALUES LESS THAN ('2025-01-01', '5'),
	PARTITION p1 VALUES LESS THAN (MAXVALUE, MAXVALUE)
)
DISTRIBUTED BY HASH(d) BUCKETS 2
PROPERTIES("replication_num" = "1");

CREATE TABLE commented_default (
	k INT NOT NULL,
	v VARCHAR(20) DEFAULT 'q"q' COMMENT 'a "default"',
	w VARCHAR(20) DEFAULT 'plain' COMMENT 'late',
	x VARCHAR(40) DEFAULT 'a" COMMENT "b',
	y VARCHAR(40) DEFAULT "it's \"q\"",
	z VARCHAR(40) DEFAULT 'back\\slash',
	b VARCHAR(40) DEFAULT 'it''s "b"',
	d VARCHAR(40) DEFAULT "it's ""d""",
	n VARCHAR(60) DEFAULT "one
COMMENT 'Ann's table'
two"
)
DUPLICATE KEY(k)
COMMENT "Ann's table"
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1");

CREATE VIEW commented_view (a COMMENT 'it''s "a" \\ key', b) COMMENT 'a "view"' AS SELECT k, concat(v, 'q''x\\y') FROM duplicate_keys;

CREATE MATERIALIZED VIEW partitioned_mv (d COMMENT 'the "day"', v)
BUILD DEFERRED REFRESH AUTO ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00'
DUPLICATE KEY(d)
COMMENT 'REFRESH "nothing"'
PARTITION BY (d)
DISTRIBUTED BY RANDOM BUCKETS 2
PROPERTIES("replication_num" = "1")
AS SELECT d, v FROM dynamic_partitions;
