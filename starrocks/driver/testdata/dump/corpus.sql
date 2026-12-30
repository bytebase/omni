-- The shapes a StarRocks schema dump must carry. Each table states a key model,
-- a distribution, and properties that information_schema does not hold; the
-- views and materialized views state definitions whose order matters.

CREATE TABLE duplicate_keys (
	k INT NOT NULL COMMENT 'key column',
	v VARCHAR(20) NULL COMMENT 'a value',
	d DATETIME NULL,
	w BIGINT AS (k + 1),
	INDEX duplicate_keys_v (v) USING NGRAMBF
) ENGINE=OLAP
DUPLICATE KEY(k)
COMMENT 'duplicate key table'
DISTRIBUTED BY HASH(k) BUCKETS 3
PROPERTIES("replication_num" = "1");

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

-- The server keeps the partition bounds as written, so the dump reads them from
-- SHOW CREATE TABLE rather than from information_schema.
CREATE TABLE range_partitions (
	d DATE NOT NULL,
	v INT NULL
) ENGINE=OLAP
DUPLICATE KEY(d)
PARTITION BY RANGE(d) (
	PARTITION p2025 VALUES [('2025-01-01'), ('2026-01-01')),
	PARTITION p2026 VALUES [('2026-01-01'), ('2027-01-01'))
)
DISTRIBUTED BY HASH(d) BUCKETS 1
PROPERTIES("replication_num" = "1");

CREATE TABLE list_partitions (
	k INT NOT NULL,
	v INT NULL
) ENGINE=OLAP
DUPLICATE KEY(k)
PARTITION BY LIST(k) (PARTITION p1 VALUES IN ('1', '2'), PARTITION p2 VALUES IN ('3'))
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1");

-- Dynamic partitioning is a set of properties, not a partition list: the dump
-- must carry the properties that maintain the window.
CREATE TABLE dynamic_partitions (
	d DATE NOT NULL,
	v INT NULL
) ENGINE=OLAP
UNIQUE KEY(d)
PARTITION BY RANGE(d) ()
DISTRIBUTED BY HASH(d)
PROPERTIES("replication_num" = "1", "dynamic_partition.enable" = "true", "dynamic_partition.time_unit" = "DAY", "dynamic_partition.start" = "-2", "dynamic_partition.end" = "2", "dynamic_partition.prefix" = "p", "dynamic_partition.buckets" = "2");

CREATE TABLE materialized_view_base (
	k INT NOT NULL,
	v INT NULL
) ENGINE=OLAP
DUPLICATE KEY(k)
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1");

-- The names invert the dependency order: a_child_mv reads z_parent_mv, and
-- a_child_view reads z_parent_view, so a dump that wrote them in name order
-- would not restore.
CREATE MATERIALIZED VIEW z_parent_mv
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1")
AS SELECT k, sum(v) AS s FROM materialized_view_base GROUP BY k;

CREATE MATERIALIZED VIEW a_child_mv
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1")
AS SELECT k, sum(s) AS s2 FROM z_parent_mv GROUP BY k;

CREATE VIEW z_parent_view (k, v) AS SELECT k, v FROM materialized_view_base;

CREATE VIEW a_child_view (k) AS SELECT k FROM z_parent_view;

-- A view reads an asynchronous materialized view, and a materialized view reads
-- a view: either kind may follow the other.
CREATE VIEW b_mv_view (k, s) AS SELECT k, s FROM z_parent_mv;

CREATE MATERIALIZED VIEW mv_on_view
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1")
AS SELECT k, sum(v) AS s FROM z_parent_view GROUP BY k;

-- A view body is a query, not a bare SELECT: a set operation, a WITH clause and
-- a scalar subquery each read z_parent_view, and each is alphabetically before
-- it, so the dump must see the reference inside the form to order them.
CREATE VIEW aa_union_view (k) AS (SELECT k FROM z_parent_view) UNION ALL (SELECT k FROM z_parent_view);

CREATE VIEW ab_cte_view (k) AS WITH c AS (SELECT k FROM z_parent_view) SELECT k FROM c;

CREATE VIEW ac_subquery_view (k) AS SELECT (SELECT max(k) FROM z_parent_view) AS k;

-- A CTE that shares a name with a dumped view is not a dependency on it:
-- cyc_parent's WITH clause defines cyc_child, and the view cyc_child reads
-- cyc_parent. Taking the CTE for an object makes the pair a reference cycle,
-- which falls back to name order, cyc_child first, and cannot restore.
CREATE VIEW cyc_parent (k) AS WITH cyc_child AS (SELECT 1 AS k) SELECT k FROM cyc_child;

CREATE VIEW cyc_child (k) AS SELECT k FROM cyc_parent;

-- What only SHOW CREATE VIEW states: a view that reads as its reader, a comment
-- on it and on its columns.
CREATE VIEW invoker_view (a COMMENT 'it''s "a" \\ key', b) COMMENT 'reads as its "reader"' SECURITY INVOKER AS SELECT k, concat(v, 'q''x\\y') FROM duplicate_keys;

CREATE MATERIALIZED VIEW scheduled_mv
COMMENT 'refreshed daily'
DISTRIBUTED BY HASH(k) BUCKETS 1
REFRESH ASYNC START('2030-01-01 00:00:00') EVERY(INTERVAL 1 DAY)
PROPERTIES("replication_num" = "1")
AS SELECT k, max(v) AS m FROM materialized_view_base GROUP BY k;

CREATE TABLE column_shapes (
	k INT NOT NULL,
	quoted_null VARCHAR(50) DEFAULT 'NULL',
	quoted_now VARCHAR(50) DEFAULT 'CURRENT_TIMESTAMP',
	quoted_call VARCHAR(50) DEFAULT 'uuid()',
	call VARCHAR(50) DEFAULT (uuid()),
	now DATETIME DEFAULT CURRENT_TIMESTAMP,
	empty VARCHAR(50) DEFAULT '',
	escaped VARCHAR(20) DEFAULT 'a\'b\\c"d',
	nested STRUCT<a INT, b ARRAY<STRING>>,
	pairs MAP<INT, STRING>,
	amount DECIMAL(38, 9) DEFAULT '1.5',
	large LARGEINT,
	raw VARBINARY,
	flag BOOLEAN DEFAULT 'true',
	`order` INT COMMENT 'a\\b"c
d'
) DUPLICATE KEY(k)
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1");

CREATE TABLE primary_keys (
	a INT NOT NULL,
	b INT NOT NULL,
	c INT,
	doubled BIGINT AS (a * 2) COMMENT 'g',
	label STRING AS (concat('x"y', cast(a as string))),
	INDEX primary_keys_b (b) USING BITMAP COMMENT 'ic"x'
) PRIMARY KEY(a, b)
DISTRIBUTED BY HASH(a) BUCKETS 2
ORDER BY(c, b)
PROPERTIES("replication_num" = "1");

CREATE TABLE aggregate_types (
	k INT NOT NULL,
	h HLL HLL_UNION,
	b BITMAP BITMAP_UNION,
	p PERCENTILE PERCENTILE_UNION,
	r INT REPLACE_IF_NOT_NULL
) AGGREGATE KEY(k)
DISTRIBUTED BY HASH(k) BUCKETS 1
PROPERTIES("replication_num" = "1");

CREATE TABLE random_buckets (k INT)
DUPLICATE KEY(k)
DISTRIBUTED BY RANDOM
PROPERTIES("replication_num" = "1", "storage_medium" = "HDD");

CREATE TABLE expression_partitions (d DATE NOT NULL, k INT)
DUPLICATE KEY(d)
PARTITION BY date_trunc('month', d)
DISTRIBUTED BY HASH(d) BUCKETS 1
PROPERTIES("replication_num" = "1");

CREATE TABLE automatic_lists (r VARCHAR(10) NOT NULL, d DATE NOT NULL)
DUPLICATE KEY(r)
PARTITION BY (r, d)
DISTRIBUTED BY HASH(r) BUCKETS 1
PROPERTIES("replication_num" = "1");

CREATE TABLE column_lists (a INT NOT NULL, r VARCHAR(10) NOT NULL)
DUPLICATE KEY(a)
PARTITION BY LIST(a, r) (PARTITION p1 VALUES IN (('1', 'x'), ('2', 'y"z')))
DISTRIBUTED BY HASH(a) BUCKETS 2
PROPERTIES("replication_num" = "1");

CREATE TABLE open_range (d DATE NOT NULL)
DUPLICATE KEY(d)
PARTITION BY RANGE(d) (
	PARTITION p0 VALUES LESS THAN ('2025-01-01'),
	PARTITION p1 VALUES LESS THAN MAXVALUE
)
DISTRIBUTED BY HASH(d) BUCKETS 2
PROPERTIES("replication_num" = "1");

CREATE TABLE no_ranges (d DATE NOT NULL)
DUPLICATE KEY(d)
PARTITION BY RANGE(d) ()
DISTRIBUTED BY HASH(d) BUCKETS 2
PROPERTIES("replication_num" = "1");

CREATE EXTERNAL TABLE external_mysql (a INT, b VARCHAR(20)) ENGINE=mysql
COMMENT "elsewhere"
PROPERTIES("host" = "h", "port" = "3306", "user" = "u", "password" = "", "database" = "d", "table" = "t");

CREATE MATERIALIZED VIEW partitioned_mv
COMMENT "
REFRESH NOTHING"
PARTITION BY date_trunc('month', d)
DISTRIBUTED BY RANDOM
ORDER BY (d)
REFRESH DEFERRED MANUAL
PROPERTIES("replication_num" = "1")
AS SELECT d FROM open_range;

CREATE MATERIALIZED VIEW indexed_mv (d, w COMMENT 'a word',
  INDEX by_day (d) USING BITMAP COMMENT 'days', INDEX by_word (w) USING NGRAMBF ("gram_num" = "4"))
DISTRIBUTED BY RANDOM
REFRESH DEFERRED MANUAL
PROPERTIES("replication_num" = "1")
AS SELECT d, CAST(d AS VARCHAR(20)) AS w FROM open_range;
