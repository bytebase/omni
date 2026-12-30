-- pin: default starrocks/allin1-ubuntu:3.4.10 sha256:8bc803ea7a5bb490c77117a456b32b792ccae698b1f0e47dfcafdac41542566d 3.4.10

== TestDumpRestores default#1
> exec
| -- The shapes a StarRocks schema dump must carry. Each table states a key model,
| -- a distribution, and properties that information_schema does not hold; the
| -- views and materialized views state definitions whose order matters.
|
| CREATE TABLE duplicate_keys (
| 	k INT NOT NULL COMMENT 'key column',
| 	v VARCHAR(20) NULL COMMENT 'a value',
| 	d DATETIME NULL,
| 	w BIGINT AS (k + 1),
| 	INDEX duplicate_keys_v (v) USING NGRAMBF
| ) ENGINE=OLAP
| DUPLICATE KEY(k)
| COMMENT 'duplicate key table'
| DISTRIBUTED BY HASH(k) BUCKETS 3
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE TABLE unique_keys (
| 	k INT NOT NULL,
| 	v INT NULL,
| 	g BIGINT NOT NULL AUTO_INCREMENT
| ) ENGINE=OLAP
| UNIQUE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 2
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE TABLE aggregate_keys (
| 	k INT NOT NULL,
| 	s INT SUM NULL,
| 	m INT MAX NULL,
| 	r VARCHAR(10) REPLACE NULL
| ) ENGINE=OLAP
| AGGREGATE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 2
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| -- The server keeps the partition bounds as written, so the dump reads them from
| -- SHOW CREATE TABLE rather than from information_schema.
| CREATE TABLE range_partitions (
| 	d DATE NOT NULL,
| 	v INT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(d)
| PARTITION BY RANGE(d) (
| 	PARTITION p2025 VALUES [('2025-01-01'), ('2026-01-01')),
| 	PARTITION p2026 VALUES [('2026-01-01'), ('2027-01-01'))
| )
| DISTRIBUTED BY HASH(d) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE TABLE list_partitions (
| 	k INT NOT NULL,
| 	v INT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(k)
| PARTITION BY LIST(k) (PARTITION p1 VALUES IN ('1', '2'), PARTITION p2 VALUES IN ('3'))
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| -- Dynamic partitioning is a set of properties, not a partition list: the dump
| -- must carry the properties that maintain the window.
| CREATE TABLE dynamic_partitions (
| 	d DATE NOT NULL,
| 	v INT NULL
| ) ENGINE=OLAP
| UNIQUE KEY(d)
| PARTITION BY RANGE(d) ()
| DISTRIBUTED BY HASH(d)
| PROPERTIES("replication_num" = "1", "dynamic_partition.enable" = "true", "dynamic_partition.time_unit" = "DAY", "dynamic_partition.start" = "-2", "dynamic_partition.end" = "2", "dynamic_partition.prefix" = "p", "dynamic_partition.buckets" = "2");
< ok 0 0
> exec
|
|
| CREATE TABLE materialized_view_base (
| 	k INT NOT NULL,
| 	v INT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| -- The names invert the dependency order: a_child_mv reads z_parent_mv, and
| -- a_child_view reads z_parent_view, so a dump that wrote them in name order
| -- would not restore.
| CREATE MATERIALIZED VIEW z_parent_mv
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1")
| AS SELECT k, sum(v) AS s FROM materialized_view_base GROUP BY k;
< ok 0 0
> exec
|
|
| CREATE MATERIALIZED VIEW a_child_mv
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1")
| AS SELECT k, sum(s) AS s2 FROM z_parent_mv GROUP BY k;
< ok 0 0
> exec
|
|
| CREATE VIEW z_parent_view (k, v) AS SELECT k, v FROM materialized_view_base;
< ok 0 0
> exec
|
|
| CREATE VIEW a_child_view (k) AS SELECT k FROM z_parent_view;
< ok 0 0
> exec
|
|
| -- A view reads an asynchronous materialized view, and a materialized view reads
| -- a view: either kind may follow the other.
| CREATE VIEW b_mv_view (k, s) AS SELECT k, s FROM z_parent_mv;
< ok 0 0
> exec
|
|
| CREATE MATERIALIZED VIEW mv_on_view
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1")
| AS SELECT k, sum(v) AS s FROM z_parent_view GROUP BY k;
< ok 0 0
> exec
|
|
| -- A view body is a query, not a bare SELECT: a set operation, a WITH clause and
| -- a scalar subquery each read z_parent_view, and each is alphabetically before
| -- it, so the dump must see the reference inside the form to order them.
| CREATE VIEW aa_union_view (k) AS (SELECT k FROM z_parent_view) UNION ALL (SELECT k FROM z_parent_view);
< ok 0 0
> exec
|
|
| CREATE VIEW ab_cte_view (k) AS WITH c AS (SELECT k FROM z_parent_view) SELECT k FROM c;
< ok 0 0
> exec
|
|
| CREATE VIEW ac_subquery_view (k) AS SELECT (SELECT max(k) FROM z_parent_view) AS k;
< ok 0 0
> exec
|
|
| -- A CTE that shares a name with a dumped view is not a dependency on it:
| -- cyc_parent's WITH clause defines cyc_child, and the view cyc_child reads
| -- cyc_parent. Taking the CTE for an object makes the pair a reference cycle,
| -- which falls back to name order, cyc_child first, and cannot restore.
| CREATE VIEW cyc_parent (k) AS WITH cyc_child AS (SELECT 1 AS k) SELECT k FROM cyc_child;
< ok 0 0
> exec
|
|
| CREATE VIEW cyc_child (k) AS SELECT k FROM cyc_parent;
< ok 0 0
> exec
|
|
| -- What only SHOW CREATE VIEW states: a view that reads as its reader, a comment
| -- on it and on its columns.
| CREATE VIEW invoker_view (a COMMENT 'it''s "a" \\ key', b) COMMENT 'reads as its "reader"' SECURITY INVOKER AS SELECT k, concat(v, 'q''x\\y') FROM duplicate_keys;
< ok 0 0
> exec
|
|
| CREATE MATERIALIZED VIEW scheduled_mv
| COMMENT 'refreshed daily'
| DISTRIBUTED BY HASH(k) BUCKETS 1
| REFRESH ASYNC START('2030-01-01 00:00:00') EVERY(INTERVAL 1 DAY)
| PROPERTIES("replication_num" = "1")
| AS SELECT k, max(v) AS m FROM materialized_view_base GROUP BY k;
< ok 0 0
> exec
|
|
| CREATE TABLE column_shapes (
| 	k INT NOT NULL,
| 	quoted_null VARCHAR(50) DEFAULT 'NULL',
| 	quoted_now VARCHAR(50) DEFAULT 'CURRENT_TIMESTAMP',
| 	quoted_call VARCHAR(50) DEFAULT 'uuid()',
| 	call VARCHAR(50) DEFAULT (uuid()),
| 	now DATETIME DEFAULT CURRENT_TIMESTAMP,
| 	empty VARCHAR(50) DEFAULT '',
| 	escaped VARCHAR(20) DEFAULT 'a\'b\\c"d',
| 	nested STRUCT<a INT, b ARRAY<STRING>>,
| 	pairs MAP<INT, STRING>,
| 	amount DECIMAL(38, 9) DEFAULT '1.5',
| 	large LARGEINT,
| 	raw VARBINARY,
| 	flag BOOLEAN DEFAULT 'true',
| 	`order` INT COMMENT 'a\\b"c
| d'
| ) DUPLICATE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE TABLE primary_keys (
| 	a INT NOT NULL,
| 	b INT NOT NULL,
| 	c INT,
| 	doubled BIGINT AS (a * 2) COMMENT 'g',
| 	label STRING AS (concat('x"y', cast(a as string))),
| 	INDEX primary_keys_b (b) USING BITMAP COMMENT 'ic"x'
| ) PRIMARY KEY(a, b)
| DISTRIBUTED BY HASH(a) BUCKETS 2
| ORDER BY(c, b)
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE TABLE aggregate_types (
| 	k INT NOT NULL,
| 	h HLL HLL_UNION,
| 	b BITMAP BITMAP_UNION,
| 	p PERCENTILE PERCENTILE_UNION,
| 	r INT REPLACE_IF_NOT_NULL
| ) AGGREGATE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE TABLE random_buckets (k INT)
| DUPLICATE KEY(k)
| DISTRIBUTED BY RANDOM
| PROPERTIES("replication_num" = "1", "storage_medium" = "HDD");
< ok 0 0
> exec
|
|
| CREATE TABLE expression_partitions (d DATE NOT NULL, k INT)
| DUPLICATE KEY(d)
| PARTITION BY date_trunc('month', d)
| DISTRIBUTED BY HASH(d) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE TABLE automatic_lists (r VARCHAR(10) NOT NULL, d DATE NOT NULL)
| DUPLICATE KEY(r)
| PARTITION BY (r, d)
| DISTRIBUTED BY HASH(r) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE TABLE column_lists (a INT NOT NULL, r VARCHAR(10) NOT NULL)
| DUPLICATE KEY(a)
| PARTITION BY LIST(a, r) (PARTITION p1 VALUES IN (('1', 'x'), ('2', 'y"z')))
| DISTRIBUTED BY HASH(a) BUCKETS 2
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE TABLE open_range (d DATE NOT NULL)
| DUPLICATE KEY(d)
| PARTITION BY RANGE(d) (
| 	PARTITION p0 VALUES LESS THAN ('2025-01-01'),
| 	PARTITION p1 VALUES LESS THAN MAXVALUE
| )
| DISTRIBUTED BY HASH(d) BUCKETS 2
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE TABLE no_ranges (d DATE NOT NULL)
| DUPLICATE KEY(d)
| PARTITION BY RANGE(d) ()
| DISTRIBUTED BY HASH(d) BUCKETS 2
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
|
| CREATE EXTERNAL TABLE external_mysql (a INT, b VARCHAR(20)) ENGINE=mysql
| COMMENT "elsewhere"
| PROPERTIES("host" = "h", "port" = "3306", "user" = "u", "password" = "", "database" = "d", "table" = "t");
< ok 0 0
> exec
|
|
| CREATE MATERIALIZED VIEW partitioned_mv
| COMMENT "
| REFRESH NOTHING"
| PARTITION BY date_trunc('month', d)
| DISTRIBUTED BY RANDOM
| ORDER BY (d)
| REFRESH DEFERRED MANUAL
| PROPERTIES("replication_num" = "1")
| AS SELECT d FROM open_range;
< ok 0 0
> exec
|
|
| CREATE MATERIALIZED VIEW indexed_mv (d, w COMMENT 'a word',
|   INDEX by_day (d) USING BITMAP COMMENT 'days', INDEX by_word (w) USING NGRAMBF ("gram_num" = "4"))
| DISTRIBUTED BY RANDOM
| REFRESH DEFERRED MANUAL
| PROPERTIES("replication_num" = "1")
| AS SELECT d, CAST(d AS VARCHAR(20)) AS w FROM open_range;
< ok 0 0
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
< result
< column "SCHEMA_NAME" "VARCHAR"
< row
: bytes
| omni_dump_roundtrip
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			COLUMN_DEFAULT,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			COLUMN_COMMENT,
| 			EXTRA
| 		FROM information_schema.columns
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
< result
< column "TABLE_NAME" "VARCHAR"
< column "ifnull(COLUMN_NAME, '')" "VARCHAR"
< column "ORDINAL_POSITION" "BIGINT"
< column "COLUMN_DEFAULT" "VARCHAR"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "VARCHAR"
< column "ifnull(CHARACTER_SET_NAME, '')" "VARCHAR"
< column "ifnull(COLLATION_NAME, '')" "VARCHAR"
< column "COLUMN_COMMENT" "VARCHAR"
< column "EXTRA" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| a_child_mv
: bytes
| s2
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| a_child_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aa_union_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| m
: int64 3
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| r
: int64 4
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| h
: int64 2
: bytes
|q "\x00"
: bytes
| YES
: bytes
| hll
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| b
: int64 3
: bytes
|q "\x00"
: bytes
| YES
: bytes
| bitmap
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| p
: int64 4
: null
: bytes
| YES
: bytes
| percentile
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| r
: int64 5
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| r
: int64 1
: null
: bytes
| NO
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| d
: int64 2
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_lists
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_lists
: bytes
| r
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_null
: int64 2
: bytes
| NULL
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_now
: int64 3
: bytes
| CURRENT_TIMESTAMP
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_call
: int64 4
: bytes
| uuid()
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| call
: int64 5
: bytes
| uuid()
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| now
: int64 6
: bytes
| CURRENT_TIMESTAMP
: bytes
| YES
: bytes
| datetime
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| empty
: int64 7
: bytes
|
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| escaped
: int64 8
: bytes
| a'b\c"d
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| nested
: int64 9
: null
: bytes
| YES
: bytes
| struct<a int(11), b array<varchar(65533)>>
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| pairs
: int64 10
: null
: bytes
| YES
: bytes
| map<int(11),varchar(65533)>
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| amount
: int64 11
: bytes
| 1.5
: bytes
| YES
: bytes
| decimal(38, 9)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| large
: int64 12
: null
: bytes
| YES
: bytes
| bigint(20) unsigned
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| raw
: int64 13
: null
: bytes
| YES
: bytes
| varbinary
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| flag
: int64 14
: bytes
| true
: bytes
| YES
: bytes
| tinyint(1)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| order
: int64 15
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| a\b"c
| d
: bytes
|
< row
: bytes
| cyc_child
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| tinyint(4)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| cyc_parent
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| tinyint(4)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| key column
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a value
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| d
: int64 3
: null
: bytes
| YES
: bytes
| datetime
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| w
: int64 4
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| dynamic_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| dynamic_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| k
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| external_mysql
: bytes
| a
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| external_mysql
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| w
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a word
: bytes
|
< row
: bytes
| invoker_view
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| it's "a" \ key
: bytes
|
< row
: bytes
| invoker_view
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| list_partitions
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| list_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| no_ranges
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| open_range
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| partitioned_mv
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| b
: int64 2
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| c
: int64 3
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| doubled
: int64 4
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
| g
: bytes
|
< row
: bytes
| primary_keys
: bytes
| label
: int64 5
: null
: bytes
| YES
: bytes
| varchar(65533)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| random_buckets
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| range_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| range_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| m
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| g
: int64 3
: null
: bytes
| NO
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			TABLE_TYPE,
| 			IFNULL(ENGINE, ''),
| 			IFNULL(TABLE_COLLATION, ''),
| 			IFNULL(TABLE_ROWS, 0),
| 			IFNULL(DATA_LENGTH, 0),
| 			IFNULL(INDEX_LENGTH, 0),
| 			IFNULL(DATA_FREE, 0),
| 			IFNULL(TABLE_COMMENT, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< column "ifnull(ENGINE, '')" "VARCHAR"
< column "ifnull(TABLE_COLLATION, '')" "VARCHAR"
< column "ifnull(TABLE_ROWS, 0)" "BIGINT"
< column "ifnull(DATA_LENGTH, 0)" "BIGINT"
< column "ifnull(INDEX_LENGTH, 0)" "BIGINT"
< column "ifnull(DATA_FREE, 0)" "BIGINT"
< column "ifnull(TABLE_COMMENT, '')" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| a_child_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aa_union_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| column_lists
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| column_shapes
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| cyc_child
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| cyc_parent
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| duplicate key table
< row
: bytes
| dynamic_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| external_mysql
: bytes
| BASE TABLE
: bytes
| MySQL
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| elsewhere
< row
: bytes
| indexed_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| invoker_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| reads as its "reader"
< row
: bytes
| list_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| no_ranges
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| open_range
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| partitioned_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
| REFRESH NOTHING
< row
: bytes
| primary_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| random_buckets
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| range_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| refreshed daily
< row
: bytes
| unique_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(TABLE_ENGINE, ''),
| 			IFNULL(TABLE_MODEL, ''),
| 			IFNULL(DISTRIBUTE_TYPE, ''),
| 			IFNULL(DISTRIBUTE_KEY, ''),
| 			IFNULL(DISTRIBUTE_BUCKET, 0),
| 			IFNULL(PROPERTIES, '')
| 		FROM information_schema.tables_config
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME
< result
< column "TABLE_NAME" "VARCHAR"
< column "ifnull(TABLE_ENGINE, '')" "VARCHAR"
< column "ifnull(TABLE_MODEL, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_TYPE, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_KEY, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_BUCKET, 0)" "INT"
< column "ifnull(PROPERTIES, '')" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| a_child_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| aa_union_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| OLAP
: bytes
| AGG_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| aggregate_types
: bytes
| OLAP
: bytes
| AGG_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| automatic_lists
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `r`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| b_mv_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| column_lists
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `a`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| column_shapes
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| cyc_child
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| cyc_parent
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 3
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| dynamic_partitions
: bytes
| OLAP
: bytes
| UNIQUE_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 0
: bytes
| {"compression":"LZ4","dynamic_partition.buckets":"2","dynamic_partition.enable":"true","dynamic_partition.end":"2","dynamic_partition.history_partition_num":"0","dynamic_partition.prefix":"p","dynamic_partition.start":"-2","dynamic_partition.time_unit":"DAY","dynamic_partition.time_zone":"Etc/UTC","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| expression_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| external_mysql
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| invoker_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| list_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| materialized_view_base
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| mv_on_view
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| no_ranges
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| open_range
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| partitioned_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| primary_keys
: bytes
| OLAP
: bytes
| PRIMARY_KEYS
: bytes
| HASH
: bytes
| `a`
: int64 2
: bytes
| {"compression":"LZ4","enable_persistent_index":"true","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| random_buckets
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"bucket_size":"4294967296","compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1","storage_medium":"HDD"}
< row
: bytes
| range_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| scheduled_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| unique_keys
: bytes
| OLAP
: bytes
| UNIQUE_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| z_parent_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| z_parent_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_types`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`automatic_lists`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_lists`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_shapes`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`duplicate_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`dynamic_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`expression_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`external_mysql`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`list_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`materialized_view_base`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`no_ranges`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`open_range`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`primary_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`random_buckets`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`range_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`unique_keys`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`a_child_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`aa_union_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ab_cte_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ac_subquery_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`b_mv_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_child`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_parent`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`invoker_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`z_parent_view`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`a_child_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`indexed_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`mv_on_view`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`partitioned_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`scheduled_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`z_parent_mv`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `s` int(11) SUM NULL COMMENT "",
|   `m` int(11) MAX NULL COMMENT "",
|   `r` varchar(10) REPLACE NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int(11) NOT NULL COMMENT "",
|   `h` hll HLL_UNION NULL COMMENT "",
|   `b` bitmap BITMAP_UNION NULL COMMENT "",
|   `p` percentile PERCENTILE_UNION NULL COMMENT "",
|   `r` int(11) REPLACE_IF_NOT_NULL NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL COMMENT "",
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`r`)
| PARTITION BY (`r`,`d`)
| DISTRIBUTED BY HASH(`r`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int(11) NOT NULL COMMENT "",
|   `r` varchar(10) NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`a`)
| PARTITION BY LIST(`a`,`r`)(
|   PARTITION p1 VALUES IN (('1', 'x'), ('2', 'y"z'))
| )
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int(11) NOT NULL COMMENT "",
|   `quoted_null` varchar(50) NULL DEFAULT "NULL" COMMENT "",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP" COMMENT "",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()" COMMENT "",
|   `call` varchar(50) NULL DEFAULT (uuid()) COMMENT "",
|   `now` datetime NULL DEFAULT CURRENT_TIMESTAMP COMMENT "",
|   `empty` varchar(50) NULL DEFAULT "" COMMENT "",
|   `escaped` varchar(20) NULL DEFAULT "a'b\\c\"d" COMMENT "",
|   `nested` struct<a int(11), b array<varchar(65533)>> NULL COMMENT "",
|   `pairs` map<int(11),varchar(65533)> NULL COMMENT "",
|   `amount` decimal(38, 9) NULL DEFAULT "1.5" COMMENT "",
|   `large` largeint(40) NULL COMMENT "",
|   `raw` varbinary NULL COMMENT "",
|   `flag` boolean NULL DEFAULT "true" COMMENT "",
|   `order` int(11) NULL COMMENT "a\\b\"c
| d"
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int(11) NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL COMMENT "",
|   `w` bigint(20) NULL AS `k` + 1 COMMENT "",
|   INDEX duplicate_keys_v (`v`) USING NGRAMBF("bloom_filter_fpp" = "0.05", "case_sensitive" = "true", "gram_num" = "2") COMMENT ''
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| COMMENT "duplicate key table"
| DISTRIBUTED BY HASH(`k`) BUCKETS 3 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261230 VALUES [("2026-12-30"), ("2026-12-31")),
| PARTITION p20261231 VALUES [("2026-12-31"), ("2027-01-01")),
| PARTITION p20270101 VALUES [("2027-01-01"), ("2027-01-02")))
| DISTRIBUTED BY HASH(`d`)
| PROPERTIES (
| "compression" = "LZ4",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.end" = "2",
| "dynamic_partition.history_partition_num" = "0",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| expression_partitions
: bytes
| CREATE TABLE `expression_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY date_trunc('month', d)
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| external_mysql
: bytes
| CREATE EXTERNAL TABLE `external_mysql` (
|   `a` int(11) NULL COMMENT "",
|   `b` varchar(20) NULL COMMENT ""
| ) ENGINE=MYSQL 
| COMMENT "elsewhere"
| PROPERTIES (
| "host" = "h",
| "port" = "3306",
| "user" = "u",
| "password" = "",
| "database" = "d",
| "table" = "t"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| PARTITION BY LIST(`k`)(
|   PARTITION p1 VALUES IN ('1', '2'),
|   PARTITION p2 VALUES IN ('3')
| )
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| no_ranges
: bytes
| CREATE TABLE `no_ranges` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p0 VALUES [("0000-01-01"), ("2025-01-01")),
| PARTITION p1 VALUES [("2025-01-01"), (MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| primary_keys
: bytes
| CREATE TABLE `primary_keys` (
|   `a` int(11) NOT NULL COMMENT "",
|   `b` int(11) NOT NULL COMMENT "",
|   `c` int(11) NULL COMMENT "",
|   `doubled` bigint(20) NULL AS a * 2 COMMENT "g",
|   `label` varchar(65533) NULL AS concat('x"y', CAST(a AS VARCHAR(65533))) COMMENT "",
|   INDEX primary_keys_b (`b`) USING BITMAP COMMENT 'ic"x'
| ) ENGINE=OLAP 
| PRIMARY KEY(`a`, `b`)
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| ORDER BY(`c`, `b`)
| PROPERTIES (
| "compression" = "LZ4",
| "enable_persistent_index" = "true",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_buckets
: bytes
| CREATE TABLE `random_buckets` (
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM
| PROPERTIES (
| "bucket_size" = "4294967296",
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| range_partitions
: bytes
| CREATE TABLE `range_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p2025 VALUES [("2025-01-01"), ("2026-01-01")),
| PARTITION p2026 VALUES [("2026-01-01"), ("2027-01-01")))
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT "",
|   `g` bigint(20) NOT NULL AUTO_INCREMENT COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view` (`k`) SECURITY NONE AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) UNION ALL (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`);
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view` (`k`) SECURITY NONE AS WITH `c` (`k`) AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k`
| FROM `c`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view` (`k`) SECURITY NONE AS SELECT (SELECT max(`omni_dump_roundtrip`.`z_parent_view`.`k`) AS `max(k)`
| FROM `omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view` (`k`, `s`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_mv`.`k`, `omni_dump_roundtrip`.`z_parent_mv`.`s`
| FROM `omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`cyc_parent`.`k`
| FROM `omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent` (`k`) SECURITY NONE AS WITH `cyc_child` (`k`) AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k`
| FROM `cyc_child`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| invoker_view
: bytes
| CREATE VIEW `invoker_view` (`a` COMMENT "it's \"a\" \\ key", `b`)
| COMMENT "reads as its \"reader\"" SECURITY INVOKER AS SELECT `omni_dump_roundtrip`.`duplicate_keys`.`k`, concat(`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q\'x\\y') AS `concat(v, 'q\'x\\y')`
| FROM `omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view` (`k`, `v`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`materialized_view_base`.`k`, `omni_dump_roundtrip`.`materialized_view_base`.`v`
| FROM `omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW `a_child_mv` (`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_mv`.`k`, sum(`z_parent_mv`.`s`) AS `s2`
| FROM `omni_dump_roundtrip`.`z_parent_mv`
| GROUP BY `z_parent_mv`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| indexed_mv
: bytes
| CREATE MATERIALIZED VIEW `indexed_mv` (`d`, `w` COMMENT "a word",
|   INDEX by_day (`d`) USING BITMAP COMMENT 'days',
|   INDEX by_word (`w`) USING NGRAMBF COMMENT '')
| DISTRIBUTED BY RANDOM
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`, CAST(`open_range`.`d` AS VARCHAR(20)) AS `w`
| FROM `omni_dump_roundtrip`.`open_range`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| mv_on_view
: bytes
| CREATE MATERIALIZED VIEW `mv_on_view` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_view`.`k`, sum(`z_parent_view`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`z_parent_view`
| GROUP BY `z_parent_view`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW `partitioned_mv` (`d`)
| COMMENT "
| REFRESH NOTHING"
| PARTITION BY (date_trunc('month', `d`))
| DISTRIBUTED BY RANDOM
| ORDER BY (d)
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`
| FROM `omni_dump_roundtrip`.`open_range`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| scheduled_mv
: bytes
| CREATE MATERIALIZED VIEW `scheduled_mv` (`k`, `m`)
| COMMENT "refreshed daily"
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH ASYNC START("2030-01-01 00:00:00") EVERY(INTERVAL 1 DAY)
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, max(`materialized_view_base`.`v`) AS `m`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW `z_parent_mv` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, sum(`materialized_view_base`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
< result
< column "SCHEMA_NAME" "VARCHAR"
< row
: bytes
| omni_dump_roundtrip
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			COLUMN_DEFAULT,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			COLUMN_COMMENT,
| 			EXTRA
| 		FROM information_schema.columns
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
< result
< column "TABLE_NAME" "VARCHAR"
< column "ifnull(COLUMN_NAME, '')" "VARCHAR"
< column "ORDINAL_POSITION" "BIGINT"
< column "COLUMN_DEFAULT" "VARCHAR"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "VARCHAR"
< column "ifnull(CHARACTER_SET_NAME, '')" "VARCHAR"
< column "ifnull(COLLATION_NAME, '')" "VARCHAR"
< column "COLUMN_COMMENT" "VARCHAR"
< column "EXTRA" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| a_child_mv
: bytes
| s2
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| a_child_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aa_union_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| m
: int64 3
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| r
: int64 4
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| h
: int64 2
: bytes
|q "\x00"
: bytes
| YES
: bytes
| hll
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| b
: int64 3
: bytes
|q "\x00"
: bytes
| YES
: bytes
| bitmap
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| p
: int64 4
: null
: bytes
| YES
: bytes
| percentile
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| r
: int64 5
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| r
: int64 1
: null
: bytes
| NO
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| d
: int64 2
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_lists
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_lists
: bytes
| r
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_null
: int64 2
: bytes
| NULL
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_now
: int64 3
: bytes
| CURRENT_TIMESTAMP
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_call
: int64 4
: bytes
| uuid()
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| call
: int64 5
: bytes
| uuid()
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| now
: int64 6
: bytes
| CURRENT_TIMESTAMP
: bytes
| YES
: bytes
| datetime
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| empty
: int64 7
: bytes
|
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| escaped
: int64 8
: bytes
| a'b\c"d
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| nested
: int64 9
: null
: bytes
| YES
: bytes
| struct<a int(11), b array<varchar(65533)>>
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| pairs
: int64 10
: null
: bytes
| YES
: bytes
| map<int(11),varchar(65533)>
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| amount
: int64 11
: bytes
| 1.5
: bytes
| YES
: bytes
| decimal(38, 9)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| large
: int64 12
: null
: bytes
| YES
: bytes
| bigint(20) unsigned
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| raw
: int64 13
: null
: bytes
| YES
: bytes
| varbinary
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| flag
: int64 14
: bytes
| true
: bytes
| YES
: bytes
| tinyint(1)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| order
: int64 15
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| a\b"c
| d
: bytes
|
< row
: bytes
| cyc_child
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| tinyint(4)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| cyc_parent
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| tinyint(4)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| key column
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a value
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| d
: int64 3
: null
: bytes
| YES
: bytes
| datetime
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| w
: int64 4
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| dynamic_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| dynamic_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| k
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| external_mysql
: bytes
| a
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| external_mysql
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| w
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a word
: bytes
|
< row
: bytes
| invoker_view
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| it's "a" \ key
: bytes
|
< row
: bytes
| invoker_view
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| list_partitions
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| list_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| no_ranges
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| open_range
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| partitioned_mv
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| b
: int64 2
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| c
: int64 3
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| doubled
: int64 4
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
| g
: bytes
|
< row
: bytes
| primary_keys
: bytes
| label
: int64 5
: null
: bytes
| YES
: bytes
| varchar(65533)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| random_buckets
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| range_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| range_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| m
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| g
: int64 3
: null
: bytes
| NO
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			TABLE_TYPE,
| 			IFNULL(ENGINE, ''),
| 			IFNULL(TABLE_COLLATION, ''),
| 			IFNULL(TABLE_ROWS, 0),
| 			IFNULL(DATA_LENGTH, 0),
| 			IFNULL(INDEX_LENGTH, 0),
| 			IFNULL(DATA_FREE, 0),
| 			IFNULL(TABLE_COMMENT, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< column "ifnull(ENGINE, '')" "VARCHAR"
< column "ifnull(TABLE_COLLATION, '')" "VARCHAR"
< column "ifnull(TABLE_ROWS, 0)" "BIGINT"
< column "ifnull(DATA_LENGTH, 0)" "BIGINT"
< column "ifnull(INDEX_LENGTH, 0)" "BIGINT"
< column "ifnull(DATA_FREE, 0)" "BIGINT"
< column "ifnull(TABLE_COMMENT, '')" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| a_child_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aa_union_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| column_lists
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| column_shapes
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| cyc_child
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| cyc_parent
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| duplicate key table
< row
: bytes
| dynamic_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| external_mysql
: bytes
| BASE TABLE
: bytes
| MySQL
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| elsewhere
< row
: bytes
| indexed_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| invoker_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| reads as its "reader"
< row
: bytes
| list_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| no_ranges
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| open_range
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| partitioned_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
| REFRESH NOTHING
< row
: bytes
| primary_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| random_buckets
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| range_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| refreshed daily
< row
: bytes
| unique_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(TABLE_ENGINE, ''),
| 			IFNULL(TABLE_MODEL, ''),
| 			IFNULL(DISTRIBUTE_TYPE, ''),
| 			IFNULL(DISTRIBUTE_KEY, ''),
| 			IFNULL(DISTRIBUTE_BUCKET, 0),
| 			IFNULL(PROPERTIES, '')
| 		FROM information_schema.tables_config
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME
< result
< column "TABLE_NAME" "VARCHAR"
< column "ifnull(TABLE_ENGINE, '')" "VARCHAR"
< column "ifnull(TABLE_MODEL, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_TYPE, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_KEY, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_BUCKET, 0)" "INT"
< column "ifnull(PROPERTIES, '')" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| a_child_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| aa_union_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| OLAP
: bytes
| AGG_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| aggregate_types
: bytes
| OLAP
: bytes
| AGG_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| automatic_lists
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `r`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| b_mv_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| column_lists
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `a`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| column_shapes
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| cyc_child
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| cyc_parent
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 3
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| dynamic_partitions
: bytes
| OLAP
: bytes
| UNIQUE_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 0
: bytes
| {"compression":"LZ4","dynamic_partition.buckets":"2","dynamic_partition.enable":"true","dynamic_partition.end":"2","dynamic_partition.history_partition_num":"0","dynamic_partition.prefix":"p","dynamic_partition.start":"-2","dynamic_partition.time_unit":"DAY","dynamic_partition.time_zone":"Etc/UTC","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| expression_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| external_mysql
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| invoker_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| list_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| materialized_view_base
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| mv_on_view
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| no_ranges
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| open_range
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| partitioned_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| primary_keys
: bytes
| OLAP
: bytes
| PRIMARY_KEYS
: bytes
| HASH
: bytes
| `a`
: int64 2
: bytes
| {"compression":"LZ4","enable_persistent_index":"true","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| random_buckets
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"bucket_size":"4294967296","compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1","storage_medium":"HDD"}
< row
: bytes
| range_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| scheduled_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| unique_keys
: bytes
| OLAP
: bytes
| UNIQUE_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| z_parent_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| z_parent_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_types`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`automatic_lists`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_lists`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_shapes`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`duplicate_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`dynamic_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`expression_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`external_mysql`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`list_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`materialized_view_base`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`no_ranges`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`open_range`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`primary_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`random_buckets`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`range_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`unique_keys`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`a_child_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`aa_union_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ab_cte_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ac_subquery_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`b_mv_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_child`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_parent`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`invoker_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`z_parent_view`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`a_child_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`indexed_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`mv_on_view`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`partitioned_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`scheduled_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`z_parent_mv`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `s` int(11) SUM NULL COMMENT "",
|   `m` int(11) MAX NULL COMMENT "",
|   `r` varchar(10) REPLACE NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int(11) NOT NULL COMMENT "",
|   `h` hll HLL_UNION NULL COMMENT "",
|   `b` bitmap BITMAP_UNION NULL COMMENT "",
|   `p` percentile PERCENTILE_UNION NULL COMMENT "",
|   `r` int(11) REPLACE_IF_NOT_NULL NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL COMMENT "",
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`r`)
| PARTITION BY (`r`,`d`)
| DISTRIBUTED BY HASH(`r`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int(11) NOT NULL COMMENT "",
|   `r` varchar(10) NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`a`)
| PARTITION BY LIST(`a`,`r`)(
|   PARTITION p1 VALUES IN (('1', 'x'), ('2', 'y"z'))
| )
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int(11) NOT NULL COMMENT "",
|   `quoted_null` varchar(50) NULL DEFAULT "NULL" COMMENT "",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP" COMMENT "",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()" COMMENT "",
|   `call` varchar(50) NULL DEFAULT (uuid()) COMMENT "",
|   `now` datetime NULL DEFAULT CURRENT_TIMESTAMP COMMENT "",
|   `empty` varchar(50) NULL DEFAULT "" COMMENT "",
|   `escaped` varchar(20) NULL DEFAULT "a'b\\c\"d" COMMENT "",
|   `nested` struct<a int(11), b array<varchar(65533)>> NULL COMMENT "",
|   `pairs` map<int(11),varchar(65533)> NULL COMMENT "",
|   `amount` decimal(38, 9) NULL DEFAULT "1.5" COMMENT "",
|   `large` largeint(40) NULL COMMENT "",
|   `raw` varbinary NULL COMMENT "",
|   `flag` boolean NULL DEFAULT "true" COMMENT "",
|   `order` int(11) NULL COMMENT "a\\b\"c
| d"
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int(11) NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL COMMENT "",
|   `w` bigint(20) NULL AS `k` + 1 COMMENT "",
|   INDEX duplicate_keys_v (`v`) USING NGRAMBF("bloom_filter_fpp" = "0.05", "case_sensitive" = "true", "gram_num" = "2") COMMENT ''
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| COMMENT "duplicate key table"
| DISTRIBUTED BY HASH(`k`) BUCKETS 3 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261230 VALUES [("2026-12-30"), ("2026-12-31")),
| PARTITION p20261231 VALUES [("2026-12-31"), ("2027-01-01")),
| PARTITION p20270101 VALUES [("2027-01-01"), ("2027-01-02")))
| DISTRIBUTED BY HASH(`d`)
| PROPERTIES (
| "compression" = "LZ4",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.end" = "2",
| "dynamic_partition.history_partition_num" = "0",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| expression_partitions
: bytes
| CREATE TABLE `expression_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY date_trunc('month', d)
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| external_mysql
: bytes
| CREATE EXTERNAL TABLE `external_mysql` (
|   `a` int(11) NULL COMMENT "",
|   `b` varchar(20) NULL COMMENT ""
| ) ENGINE=MYSQL 
| COMMENT "elsewhere"
| PROPERTIES (
| "host" = "h",
| "port" = "3306",
| "user" = "u",
| "password" = "",
| "database" = "d",
| "table" = "t"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| PARTITION BY LIST(`k`)(
|   PARTITION p1 VALUES IN ('1', '2'),
|   PARTITION p2 VALUES IN ('3')
| )
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| no_ranges
: bytes
| CREATE TABLE `no_ranges` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p0 VALUES [("0000-01-01"), ("2025-01-01")),
| PARTITION p1 VALUES [("2025-01-01"), (MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| primary_keys
: bytes
| CREATE TABLE `primary_keys` (
|   `a` int(11) NOT NULL COMMENT "",
|   `b` int(11) NOT NULL COMMENT "",
|   `c` int(11) NULL COMMENT "",
|   `doubled` bigint(20) NULL AS a * 2 COMMENT "g",
|   `label` varchar(65533) NULL AS concat('x"y', CAST(a AS VARCHAR(65533))) COMMENT "",
|   INDEX primary_keys_b (`b`) USING BITMAP COMMENT 'ic"x'
| ) ENGINE=OLAP 
| PRIMARY KEY(`a`, `b`)
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| ORDER BY(`c`, `b`)
| PROPERTIES (
| "compression" = "LZ4",
| "enable_persistent_index" = "true",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_buckets
: bytes
| CREATE TABLE `random_buckets` (
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM
| PROPERTIES (
| "bucket_size" = "4294967296",
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| range_partitions
: bytes
| CREATE TABLE `range_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p2025 VALUES [("2025-01-01"), ("2026-01-01")),
| PARTITION p2026 VALUES [("2026-01-01"), ("2027-01-01")))
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT "",
|   `g` bigint(20) NOT NULL AUTO_INCREMENT COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view` (`k`) SECURITY NONE AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) UNION ALL (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`);
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view` (`k`) SECURITY NONE AS WITH `c` (`k`) AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k`
| FROM `c`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view` (`k`) SECURITY NONE AS SELECT (SELECT max(`omni_dump_roundtrip`.`z_parent_view`.`k`) AS `max(k)`
| FROM `omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view` (`k`, `s`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_mv`.`k`, `omni_dump_roundtrip`.`z_parent_mv`.`s`
| FROM `omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`cyc_parent`.`k`
| FROM `omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent` (`k`) SECURITY NONE AS WITH `cyc_child` (`k`) AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k`
| FROM `cyc_child`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| invoker_view
: bytes
| CREATE VIEW `invoker_view` (`a` COMMENT "it's \"a\" \\ key", `b`)
| COMMENT "reads as its \"reader\"" SECURITY INVOKER AS SELECT `omni_dump_roundtrip`.`duplicate_keys`.`k`, concat(`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q\'x\\y') AS `concat(v, 'q\'x\\y')`
| FROM `omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view` (`k`, `v`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`materialized_view_base`.`k`, `omni_dump_roundtrip`.`materialized_view_base`.`v`
| FROM `omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW `a_child_mv` (`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_mv`.`k`, sum(`z_parent_mv`.`s`) AS `s2`
| FROM `omni_dump_roundtrip`.`z_parent_mv`
| GROUP BY `z_parent_mv`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| indexed_mv
: bytes
| CREATE MATERIALIZED VIEW `indexed_mv` (`d`, `w` COMMENT "a word",
|   INDEX by_day (`d`) USING BITMAP COMMENT 'days',
|   INDEX by_word (`w`) USING NGRAMBF COMMENT '')
| DISTRIBUTED BY RANDOM
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`, CAST(`open_range`.`d` AS VARCHAR(20)) AS `w`
| FROM `omni_dump_roundtrip`.`open_range`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| mv_on_view
: bytes
| CREATE MATERIALIZED VIEW `mv_on_view` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_view`.`k`, sum(`z_parent_view`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`z_parent_view`
| GROUP BY `z_parent_view`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW `partitioned_mv` (`d`)
| COMMENT "
| REFRESH NOTHING"
| PARTITION BY (date_trunc('month', `d`))
| DISTRIBUTED BY RANDOM
| ORDER BY (d)
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`
| FROM `omni_dump_roundtrip`.`open_range`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| scheduled_mv
: bytes
| CREATE MATERIALIZED VIEW `scheduled_mv` (`k`, `m`)
| COMMENT "refreshed daily"
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH ASYNC START("2030-01-01 00:00:00") EVERY(INTERVAL 1 DAY)
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, max(`materialized_view_base`.`v`) AS `m`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW `z_parent_mv` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, sum(`materialized_view_base`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
> query
| SHOW CREATE TABLE `aggregate_keys`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `s` int(11) SUM NULL COMMENT "",
|   `m` int(11) MAX NULL COMMENT "",
|   `r` varchar(10) REPLACE NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `aggregate_types`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int(11) NOT NULL COMMENT "",
|   `h` hll HLL_UNION NULL COMMENT "",
|   `b` bitmap BITMAP_UNION NULL COMMENT "",
|   `p` percentile PERCENTILE_UNION NULL COMMENT "",
|   `r` int(11) REPLACE_IF_NOT_NULL NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `automatic_lists`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL COMMENT "",
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`r`)
| PARTITION BY (`r`,`d`)
| DISTRIBUTED BY HASH(`r`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `column_lists`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int(11) NOT NULL COMMENT "",
|   `r` varchar(10) NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`a`)
| PARTITION BY LIST(`a`,`r`)(
|   PARTITION p1 VALUES IN (('1', 'x'), ('2', 'y"z'))
| )
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `column_shapes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int(11) NOT NULL COMMENT "",
|   `quoted_null` varchar(50) NULL DEFAULT "NULL" COMMENT "",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP" COMMENT "",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()" COMMENT "",
|   `call` varchar(50) NULL DEFAULT (uuid()) COMMENT "",
|   `now` datetime NULL DEFAULT CURRENT_TIMESTAMP COMMENT "",
|   `empty` varchar(50) NULL DEFAULT "" COMMENT "",
|   `escaped` varchar(20) NULL DEFAULT "a'b\\c\"d" COMMENT "",
|   `nested` struct<a int(11), b array<varchar(65533)>> NULL COMMENT "",
|   `pairs` map<int(11),varchar(65533)> NULL COMMENT "",
|   `amount` decimal(38, 9) NULL DEFAULT "1.5" COMMENT "",
|   `large` largeint(40) NULL COMMENT "",
|   `raw` varbinary NULL COMMENT "",
|   `flag` boolean NULL DEFAULT "true" COMMENT "",
|   `order` int(11) NULL COMMENT "a\\b\"c
| d"
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `duplicate_keys`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int(11) NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL COMMENT "",
|   `w` bigint(20) NULL AS `k` + 1 COMMENT "",
|   INDEX duplicate_keys_v (`v`) USING NGRAMBF("bloom_filter_fpp" = "0.05", "case_sensitive" = "true", "gram_num" = "2") COMMENT ''
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| COMMENT "duplicate key table"
| DISTRIBUTED BY HASH(`k`) BUCKETS 3 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `dynamic_partitions`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261230 VALUES [("2026-12-30"), ("2026-12-31")),
| PARTITION p20261231 VALUES [("2026-12-31"), ("2027-01-01")),
| PARTITION p20270101 VALUES [("2027-01-01"), ("2027-01-02")))
| DISTRIBUTED BY HASH(`d`)
| PROPERTIES (
| "compression" = "LZ4",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.end" = "2",
| "dynamic_partition.history_partition_num" = "0",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `expression_partitions`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| expression_partitions
: bytes
| CREATE TABLE `expression_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY date_trunc('month', d)
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `external_mysql`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| external_mysql
: bytes
| CREATE EXTERNAL TABLE `external_mysql` (
|   `a` int(11) NULL COMMENT "",
|   `b` varchar(20) NULL COMMENT ""
| ) ENGINE=MYSQL 
| COMMENT "elsewhere"
| PROPERTIES (
| "host" = "h",
| "port" = "3306",
| "user" = "u",
| "password" = "",
| "database" = "d",
| "table" = "t"
| );
> query
| SHOW CREATE TABLE `list_partitions`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| PARTITION BY LIST(`k`)(
|   PARTITION p1 VALUES IN ('1', '2'),
|   PARTITION p2 VALUES IN ('3')
| )
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `materialized_view_base`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `no_ranges`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| no_ranges
: bytes
| CREATE TABLE `no_ranges` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `open_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p0 VALUES [("0000-01-01"), ("2025-01-01")),
| PARTITION p1 VALUES [("2025-01-01"), (MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `primary_keys`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| primary_keys
: bytes
| CREATE TABLE `primary_keys` (
|   `a` int(11) NOT NULL COMMENT "",
|   `b` int(11) NOT NULL COMMENT "",
|   `c` int(11) NULL COMMENT "",
|   `doubled` bigint(20) NULL AS a * 2 COMMENT "g",
|   `label` varchar(65533) NULL AS concat('x"y', CAST(a AS VARCHAR(65533))) COMMENT "",
|   INDEX primary_keys_b (`b`) USING BITMAP COMMENT 'ic"x'
| ) ENGINE=OLAP 
| PRIMARY KEY(`a`, `b`)
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| ORDER BY(`c`, `b`)
| PROPERTIES (
| "compression" = "LZ4",
| "enable_persistent_index" = "true",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `random_buckets`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_buckets
: bytes
| CREATE TABLE `random_buckets` (
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM
| PROPERTIES (
| "bucket_size" = "4294967296",
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| );
> query
| SHOW CREATE TABLE `range_partitions`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| range_partitions
: bytes
| CREATE TABLE `range_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p2025 VALUES [("2025-01-01"), ("2026-01-01")),
| PARTITION p2026 VALUES [("2026-01-01"), ("2027-01-01")))
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `unique_keys`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT "",
|   `g` bigint(20) NOT NULL AUTO_INCREMENT COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE VIEW `a_child_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `aa_union_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view` (`k`) SECURITY NONE AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) UNION ALL (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`);
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `ab_cte_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view` (`k`) SECURITY NONE AS WITH `c` (`k`) AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k`
| FROM `c`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `ac_subquery_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view` (`k`) SECURITY NONE AS SELECT (SELECT max(`omni_dump_roundtrip`.`z_parent_view`.`k`) AS `max(k)`
| FROM `omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `b_mv_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view` (`k`, `s`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_mv`.`k`, `omni_dump_roundtrip`.`z_parent_mv`.`s`
| FROM `omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `cyc_child`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`cyc_parent`.`k`
| FROM `omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `cyc_parent`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent` (`k`) SECURITY NONE AS WITH `cyc_child` (`k`) AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k`
| FROM `cyc_child`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `invoker_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| invoker_view
: bytes
| CREATE VIEW `invoker_view` (`a` COMMENT "it's \"a\" \\ key", `b`)
| COMMENT "reads as its \"reader\"" SECURITY INVOKER AS SELECT `omni_dump_roundtrip`.`duplicate_keys`.`k`, concat(`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q\'x\\y') AS `concat(v, 'q\'x\\y')`
| FROM `omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `z_parent_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view` (`k`, `v`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`materialized_view_base`.`k`, `omni_dump_roundtrip`.`materialized_view_base`.`v`
| FROM `omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE MATERIALIZED VIEW `a_child_mv`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW `a_child_mv` (`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_mv`.`k`, sum(`z_parent_mv`.`s`) AS `s2`
| FROM `omni_dump_roundtrip`.`z_parent_mv`
| GROUP BY `z_parent_mv`.`k`;
> query
| SHOW CREATE MATERIALIZED VIEW `indexed_mv`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| indexed_mv
: bytes
| CREATE MATERIALIZED VIEW `indexed_mv` (`d`, `w` COMMENT "a word",
|   INDEX by_day (`d`) USING BITMAP COMMENT 'days',
|   INDEX by_word (`w`) USING NGRAMBF COMMENT '')
| DISTRIBUTED BY RANDOM
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`, CAST(`open_range`.`d` AS VARCHAR(20)) AS `w`
| FROM `omni_dump_roundtrip`.`open_range`;
> query
| SHOW CREATE MATERIALIZED VIEW `mv_on_view`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| mv_on_view
: bytes
| CREATE MATERIALIZED VIEW `mv_on_view` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_view`.`k`, sum(`z_parent_view`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`z_parent_view`
| GROUP BY `z_parent_view`.`k`;
> query
| SHOW CREATE MATERIALIZED VIEW `partitioned_mv`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW `partitioned_mv` (`d`)
| COMMENT "
| REFRESH NOTHING"
| PARTITION BY (date_trunc('month', `d`))
| DISTRIBUTED BY RANDOM
| ORDER BY (d)
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`
| FROM `omni_dump_roundtrip`.`open_range`;
> query
| SHOW CREATE MATERIALIZED VIEW `scheduled_mv`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| scheduled_mv
: bytes
| CREATE MATERIALIZED VIEW `scheduled_mv` (`k`, `m`)
| COMMENT "refreshed daily"
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH ASYNC START("2030-01-01 00:00:00") EVERY(INTERVAL 1 DAY)
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, max(`materialized_view_base`.`v`) AS `m`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
> query
| SHOW CREATE MATERIALIZED VIEW `z_parent_mv`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW `z_parent_mv` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, sum(`materialized_view_base`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
> exec
| DROP DATABASE `omni_dump_roundtrip`
< ok 0 0
> exec
| CREATE DATABASE `omni_dump_roundtrip`
< ok 0 0
> exec
| USE `omni_dump_roundtrip`
< ok 0 0
> exec
| --
| -- Table structure for `aggregate_keys`
| --
| CREATE TABLE `aggregate_keys` (
|   `k` int(11) NOT NULL,
|   `s` int(11) SUM NULL,
|   `m` int(11) MAX NULL,
|   `r` varchar(10) REPLACE NULL
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `aggregate_types`
| --
| CREATE TABLE `aggregate_types` (
|   `k` int(11) NOT NULL,
|   `h` hll HLL_UNION NULL,
|   `b` bitmap BITMAP_UNION NULL,
|   `p` percentile PERCENTILE_UNION NULL,
|   `r` int(11) REPLACE_IF_NOT_NULL NULL
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `automatic_lists`
| --
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`r`)
| PARTITION BY (`r`,`d`)
| DISTRIBUTED BY HASH(`r`) BUCKETS 1
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `column_lists`
| --
| CREATE TABLE `column_lists` (
|   `a` int(11) NOT NULL,
|   `r` varchar(10) NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST(`a`,`r`) (
|   PARTITION `p1` VALUES IN (('1', 'x'), ('2', 'y"z'))
| )
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `column_shapes`
| --
| CREATE TABLE `column_shapes` (
|   `k` int(11) NOT NULL,
|   `quoted_null` varchar(50) NULL DEFAULT "NULL",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()",
|   `call` varchar(50) NULL DEFAULT (uuid()),
|   `now` datetime NULL DEFAULT CURRENT_TIMESTAMP,
|   `empty` varchar(50) NULL DEFAULT "",
|   `escaped` varchar(20) NULL DEFAULT "a'b\\c\"d",
|   `nested` struct<a int(11), b array<varchar(65533)>> NULL,
|   `pairs` map<int(11),varchar(65533)> NULL,
|   `amount` decimal(38, 9) NULL DEFAULT "1.5",
|   `large` largeint(40) NULL,
|   `raw` varbinary NULL,
|   `flag` boolean NULL DEFAULT "true",
|   `order` int(11) NULL COMMENT "a\\b\"c
| d"
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `duplicate_keys`
| --
| CREATE TABLE `duplicate_keys` (
|   `k` int(11) NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL,
|   `w` bigint(20) NULL AS `k` + 1,
|   INDEX `duplicate_keys_v` (`v`) USING NGRAMBF("bloom_filter_fpp" = "0.05", "case_sensitive" = "true", "gram_num" = "2")
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT "duplicate key table"
| DISTRIBUTED BY HASH(`k`) BUCKETS 3
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `dynamic_partitions`
| --
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL,
|   `v` int(11) NULL
| ) ENGINE=OLAP
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`) (
|   PARTITION `p20261230` VALUES [("2026-12-30"), ("2026-12-31")),
|   PARTITION `p20261231` VALUES [("2026-12-31"), ("2027-01-01")),
|   PARTITION `p20270101` VALUES [("2027-01-01"), ("2027-01-02"))
| )
| DISTRIBUTED BY HASH(`d`)
| PROPERTIES (
|   "compression" = "LZ4",
|   "dynamic_partition.buckets" = "2",
|   "dynamic_partition.enable" = "true",
|   "dynamic_partition.end" = "2",
|   "dynamic_partition.history_partition_num" = "0",
|   "dynamic_partition.prefix" = "p",
|   "dynamic_partition.start" = "-2",
|   "dynamic_partition.time_unit" = "DAY",
|   "dynamic_partition.time_zone" = "Etc/UTC",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `expression_partitions`
| --
| CREATE TABLE `expression_partitions` (
|   `d` date NOT NULL,
|   `k` int(11) NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| PARTITION BY date_trunc('month', d)
| DISTRIBUTED BY HASH(`d`) BUCKETS 1
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `external_mysql`
| --
| CREATE EXTERNAL TABLE `external_mysql` (
|   `a` int(11) NULL,
|   `b` varchar(20) NULL
| ) ENGINE=MYSQL
| COMMENT "elsewhere"
| PROPERTIES (
|   "database" = "d",
|   "host" = "h",
|   "password" = "",
|   "port" = "3306",
|   "table" = "t",
|   "user" = "u"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `list_partitions`
| --
| CREATE TABLE `list_partitions` (
|   `k` int(11) NOT NULL,
|   `v` int(11) NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| PARTITION BY LIST(`k`) (
|   PARTITION `p1` VALUES IN ('1', '2'),
|   PARTITION `p2` VALUES IN ('3')
| )
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `materialized_view_base`
| --
| CREATE TABLE `materialized_view_base` (
|   `k` int(11) NOT NULL,
|   `v` int(11) NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `no_ranges`
| --
| CREATE TABLE `no_ranges` (
|   `d` date NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`) ()
| DISTRIBUTED BY HASH(`d`) BUCKETS 2
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `open_range`
| --
| CREATE TABLE `open_range` (
|   `d` date NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`) (
|   PARTITION `p0` VALUES [("0000-01-01"), ("2025-01-01")),
|   PARTITION `p1` VALUES [("2025-01-01"), (MAXVALUE))
| )
| DISTRIBUTED BY HASH(`d`) BUCKETS 2
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `primary_keys`
| --
| CREATE TABLE `primary_keys` (
|   `a` int(11) NOT NULL,
|   `b` int(11) NOT NULL,
|   `c` int(11) NULL,
|   `doubled` bigint(20) NULL AS a * 2 COMMENT "g",
|   `label` varchar(65533) NULL AS concat('x"y', CAST(a AS VARCHAR(65533))),
|   INDEX `primary_keys_b` (`b`) USING BITMAP COMMENT "ic\"x"
| ) ENGINE=OLAP
| PRIMARY KEY(`a`, `b`)
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| ORDER BY(`c`, `b`)
| PROPERTIES (
|   "compression" = "LZ4",
|   "enable_persistent_index" = "true",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `random_buckets`
| --
| CREATE TABLE `random_buckets` (
|   `k` int(11) NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM
| PROPERTIES (
|   "bucket_size" = "4294967296",
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1",
|   "storage_medium" = "HDD"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `range_partitions`
| --
| CREATE TABLE `range_partitions` (
|   `d` date NOT NULL,
|   `v` int(11) NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`) (
|   PARTITION `p2025` VALUES [("2025-01-01"), ("2026-01-01")),
|   PARTITION `p2026` VALUES [("2026-01-01"), ("2027-01-01"))
| )
| DISTRIBUTED BY HASH(`d`) BUCKETS 1
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- Table structure for `unique_keys`
| --
| CREATE TABLE `unique_keys` (
|   `k` int(11) NOT NULL,
|   `v` int(11) NULL,
|   `g` bigint(20) NOT NULL AUTO_INCREMENT
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
|   "compression" = "LZ4",
|   "fast_schema_evolution" = "true",
|   "replicated_storage" = "true",
|   "replication_num" = "1"
| );
< ok 0 0
> exec
|
|
| --
| -- View structure for `cyc_parent`
| --
| CREATE VIEW `cyc_parent` (`k`) SECURITY NONE AS WITH `cyc_child` (`k`) AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k`
| FROM `cyc_child`;
< ok 0 0
> exec
|
|
| --
| -- Materialized view structure for `indexed_mv`
| --
| CREATE MATERIALIZED VIEW `indexed_mv` (`d`, `w` COMMENT "a word", INDEX `by_day` (`d`) USING BITMAP COMMENT "days", INDEX `by_word` (`w`) USING NGRAMBF)
| DISTRIBUTED BY RANDOM
| REFRESH DEFERRED MANUAL
| PROPERTIES (
|   "replicated_storage" = "true",
|   "replication_num" = "1",
|   "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`, CAST(`open_range`.`d` AS VARCHAR(20)) AS `w`
| FROM `omni_dump_roundtrip`.`open_range`;
< ok 0 0
> exec
|
|
| --
| -- View structure for `invoker_view`
| --
| CREATE VIEW `invoker_view` (`a` COMMENT "it's \"a\" \\ key", `b`)
| COMMENT "reads as its \"reader\"" SECURITY INVOKER AS SELECT `omni_dump_roundtrip`.`duplicate_keys`.`k`, concat(`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q\'x\\y') AS `concat(v, 'q\'x\\y')`
| FROM `omni_dump_roundtrip`.`duplicate_keys`;
< ok 0 0
> exec
|
|
| --
| -- Materialized view structure for `partitioned_mv`
| --
| CREATE MATERIALIZED VIEW `partitioned_mv` (`d`)
| COMMENT "
| REFRESH NOTHING"
| PARTITION BY (date_trunc('month', `d`))
| DISTRIBUTED BY RANDOM
| ORDER BY(`d`)
| REFRESH DEFERRED MANUAL
| PROPERTIES (
|   "replicated_storage" = "true",
|   "replication_num" = "1",
|   "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`
| FROM `omni_dump_roundtrip`.`open_range`;
< ok 0 0
> exec
|
|
| --
| -- Materialized view structure for `scheduled_mv`
| --
| CREATE MATERIALIZED VIEW `scheduled_mv` (`k`, `m`)
| COMMENT "refreshed daily"
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| REFRESH ASYNC START("2030-01-01 00:00:00") EVERY(INTERVAL 1 DAY)
| PROPERTIES (
|   "replicated_storage" = "true",
|   "replication_num" = "1",
|   "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, max(`materialized_view_base`.`v`) AS `m`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
< ok 0 0
> exec
|
|
| --
| -- Materialized view structure for `z_parent_mv`
| --
| CREATE MATERIALIZED VIEW `z_parent_mv` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| REFRESH MANUAL
| PROPERTIES (
|   "replicated_storage" = "true",
|   "replication_num" = "1",
|   "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, sum(`materialized_view_base`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
< ok 0 0
> exec
|
|
| --
| -- View structure for `z_parent_view`
| --
| CREATE VIEW `z_parent_view` (`k`, `v`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`materialized_view_base`.`k`, `omni_dump_roundtrip`.`materialized_view_base`.`v`
| FROM `omni_dump_roundtrip`.`materialized_view_base`;
< ok 0 0
> exec
|
|
| --
| -- Materialized view structure for `a_child_mv`
| --
| CREATE MATERIALIZED VIEW `a_child_mv` (`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| REFRESH MANUAL
| PROPERTIES (
|   "replicated_storage" = "true",
|   "replication_num" = "1",
|   "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_mv`.`k`, sum(`z_parent_mv`.`s`) AS `s2`
| FROM `omni_dump_roundtrip`.`z_parent_mv`
| GROUP BY `z_parent_mv`.`k`;
< ok 0 0
> exec
|
|
| --
| -- View structure for `a_child_view`
| --
| CREATE VIEW `a_child_view` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`;
< ok 0 0
> exec
|
|
| --
| -- View structure for `aa_union_view`
| --
| CREATE VIEW `aa_union_view` (`k`) SECURITY NONE AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) UNION ALL (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`);
< ok 0 0
> exec
|
|
| --
| -- View structure for `ab_cte_view`
| --
| CREATE VIEW `ab_cte_view` (`k`) SECURITY NONE AS WITH `c` (`k`) AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k`
| FROM `c`;
< ok 0 0
> exec
|
|
| --
| -- View structure for `ac_subquery_view`
| --
| CREATE VIEW `ac_subquery_view` (`k`) SECURITY NONE AS SELECT (SELECT max(`omni_dump_roundtrip`.`z_parent_view`.`k`) AS `max(k)`
| FROM `omni_dump_roundtrip`.`z_parent_view`) AS `k`;
< ok 0 0
> exec
|
|
| --
| -- View structure for `b_mv_view`
| --
| CREATE VIEW `b_mv_view` (`k`, `s`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_mv`.`k`, `omni_dump_roundtrip`.`z_parent_mv`.`s`
| FROM `omni_dump_roundtrip`.`z_parent_mv`;
< ok 0 0
> exec
|
|
| --
| -- View structure for `cyc_child`
| --
| CREATE VIEW `cyc_child` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`cyc_parent`.`k`
| FROM `omni_dump_roundtrip`.`cyc_parent`;
< ok 0 0
> exec
|
|
| --
| -- Materialized view structure for `mv_on_view`
| --
| CREATE MATERIALIZED VIEW `mv_on_view` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| REFRESH MANUAL
| PROPERTIES (
|   "replicated_storage" = "true",
|   "replication_num" = "1",
|   "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_view`.`k`, sum(`z_parent_view`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`z_parent_view`
| GROUP BY `z_parent_view`.`k`;
< ok 0 0
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
< result
< column "SCHEMA_NAME" "VARCHAR"
< row
: bytes
| omni_dump_roundtrip
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			COLUMN_DEFAULT,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			COLUMN_COMMENT,
| 			EXTRA
| 		FROM information_schema.columns
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
< result
< column "TABLE_NAME" "VARCHAR"
< column "ifnull(COLUMN_NAME, '')" "VARCHAR"
< column "ORDINAL_POSITION" "BIGINT"
< column "COLUMN_DEFAULT" "VARCHAR"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "VARCHAR"
< column "ifnull(CHARACTER_SET_NAME, '')" "VARCHAR"
< column "ifnull(COLLATION_NAME, '')" "VARCHAR"
< column "COLUMN_COMMENT" "VARCHAR"
< column "EXTRA" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| a_child_mv
: bytes
| s2
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| a_child_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aa_union_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| m
: int64 3
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| r
: int64 4
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| h
: int64 2
: bytes
|q "\x00"
: bytes
| YES
: bytes
| hll
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| b
: int64 3
: bytes
|q "\x00"
: bytes
| YES
: bytes
| bitmap
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| p
: int64 4
: null
: bytes
| YES
: bytes
| percentile
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| r
: int64 5
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| r
: int64 1
: null
: bytes
| NO
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| d
: int64 2
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_lists
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_lists
: bytes
| r
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_null
: int64 2
: bytes
| NULL
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_now
: int64 3
: bytes
| CURRENT_TIMESTAMP
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_call
: int64 4
: bytes
| uuid()
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| call
: int64 5
: bytes
| uuid()
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| now
: int64 6
: bytes
| CURRENT_TIMESTAMP
: bytes
| YES
: bytes
| datetime
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| empty
: int64 7
: bytes
|
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| escaped
: int64 8
: bytes
| a'b\c"d
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| nested
: int64 9
: null
: bytes
| YES
: bytes
| struct<a int(11), b array<varchar(65533)>>
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| pairs
: int64 10
: null
: bytes
| YES
: bytes
| map<int(11),varchar(65533)>
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| amount
: int64 11
: bytes
| 1.5
: bytes
| YES
: bytes
| decimal(38, 9)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| large
: int64 12
: null
: bytes
| YES
: bytes
| bigint(20) unsigned
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| raw
: int64 13
: null
: bytes
| YES
: bytes
| varbinary
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| flag
: int64 14
: bytes
| true
: bytes
| YES
: bytes
| tinyint(1)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| order
: int64 15
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| a\b"c
| d
: bytes
|
< row
: bytes
| cyc_child
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| tinyint(4)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| cyc_parent
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| tinyint(4)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| key column
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a value
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| d
: int64 3
: null
: bytes
| YES
: bytes
| datetime
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| w
: int64 4
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| dynamic_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| dynamic_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| k
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| external_mysql
: bytes
| a
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| external_mysql
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| w
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a word
: bytes
|
< row
: bytes
| invoker_view
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| it's "a" \ key
: bytes
|
< row
: bytes
| invoker_view
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| list_partitions
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| list_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| no_ranges
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| open_range
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| partitioned_mv
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| b
: int64 2
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| c
: int64 3
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| doubled
: int64 4
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
| g
: bytes
|
< row
: bytes
| primary_keys
: bytes
| label
: int64 5
: null
: bytes
| YES
: bytes
| varchar(65533)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| random_buckets
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| range_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| range_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| m
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| g
: int64 3
: null
: bytes
| NO
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			TABLE_TYPE,
| 			IFNULL(ENGINE, ''),
| 			IFNULL(TABLE_COLLATION, ''),
| 			IFNULL(TABLE_ROWS, 0),
| 			IFNULL(DATA_LENGTH, 0),
| 			IFNULL(INDEX_LENGTH, 0),
| 			IFNULL(DATA_FREE, 0),
| 			IFNULL(TABLE_COMMENT, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< column "ifnull(ENGINE, '')" "VARCHAR"
< column "ifnull(TABLE_COLLATION, '')" "VARCHAR"
< column "ifnull(TABLE_ROWS, 0)" "BIGINT"
< column "ifnull(DATA_LENGTH, 0)" "BIGINT"
< column "ifnull(INDEX_LENGTH, 0)" "BIGINT"
< column "ifnull(DATA_FREE, 0)" "BIGINT"
< column "ifnull(TABLE_COMMENT, '')" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| a_child_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aa_union_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| column_lists
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| column_shapes
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| cyc_child
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| cyc_parent
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| duplicate key table
< row
: bytes
| dynamic_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| external_mysql
: bytes
| BASE TABLE
: bytes
| MySQL
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| elsewhere
< row
: bytes
| indexed_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| invoker_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| reads as its "reader"
< row
: bytes
| list_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| no_ranges
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| open_range
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| partitioned_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
| REFRESH NOTHING
< row
: bytes
| primary_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| random_buckets
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| range_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| refreshed daily
< row
: bytes
| unique_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(TABLE_ENGINE, ''),
| 			IFNULL(TABLE_MODEL, ''),
| 			IFNULL(DISTRIBUTE_TYPE, ''),
| 			IFNULL(DISTRIBUTE_KEY, ''),
| 			IFNULL(DISTRIBUTE_BUCKET, 0),
| 			IFNULL(PROPERTIES, '')
| 		FROM information_schema.tables_config
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME
< result
< column "TABLE_NAME" "VARCHAR"
< column "ifnull(TABLE_ENGINE, '')" "VARCHAR"
< column "ifnull(TABLE_MODEL, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_TYPE, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_KEY, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_BUCKET, 0)" "INT"
< column "ifnull(PROPERTIES, '')" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| a_child_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| aa_union_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| OLAP
: bytes
| AGG_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| aggregate_types
: bytes
| OLAP
: bytes
| AGG_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| automatic_lists
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `r`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| b_mv_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| column_lists
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `a`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| column_shapes
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| cyc_child
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| cyc_parent
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 3
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| dynamic_partitions
: bytes
| OLAP
: bytes
| UNIQUE_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 0
: bytes
| {"compression":"LZ4","dynamic_partition.buckets":"2","dynamic_partition.enable":"true","dynamic_partition.end":"2","dynamic_partition.history_partition_num":"0","dynamic_partition.prefix":"p","dynamic_partition.start":"-2","dynamic_partition.time_unit":"DAY","dynamic_partition.time_zone":"Etc/UTC","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| expression_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| external_mysql
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| invoker_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| list_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| materialized_view_base
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| mv_on_view
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| no_ranges
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| open_range
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| partitioned_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| primary_keys
: bytes
| OLAP
: bytes
| PRIMARY_KEYS
: bytes
| HASH
: bytes
| `a`
: int64 2
: bytes
| {"compression":"LZ4","enable_persistent_index":"true","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| random_buckets
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"bucket_size":"4294967296","compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1","storage_medium":"HDD"}
< row
: bytes
| range_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| scheduled_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| unique_keys
: bytes
| OLAP
: bytes
| UNIQUE_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| z_parent_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| z_parent_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_types`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`automatic_lists`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_lists`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_shapes`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`duplicate_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`dynamic_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`expression_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`external_mysql`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`list_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`materialized_view_base`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`no_ranges`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`open_range`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`primary_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`random_buckets`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`range_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`unique_keys`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`a_child_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`aa_union_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ab_cte_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ac_subquery_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`b_mv_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_child`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_parent`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`invoker_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`z_parent_view`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`a_child_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`indexed_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`mv_on_view`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`partitioned_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`scheduled_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`z_parent_mv`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `s` int(11) SUM NULL COMMENT "",
|   `m` int(11) MAX NULL COMMENT "",
|   `r` varchar(10) REPLACE NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int(11) NOT NULL COMMENT "",
|   `h` hll HLL_UNION NULL COMMENT "",
|   `b` bitmap BITMAP_UNION NULL COMMENT "",
|   `p` percentile PERCENTILE_UNION NULL COMMENT "",
|   `r` int(11) REPLACE_IF_NOT_NULL NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL COMMENT "",
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`r`)
| PARTITION BY (`r`,`d`)
| DISTRIBUTED BY HASH(`r`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int(11) NOT NULL COMMENT "",
|   `r` varchar(10) NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`a`)
| PARTITION BY LIST(`a`,`r`)(
|   PARTITION p1 VALUES IN (('1', 'x'), ('2', 'y"z'))
| )
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int(11) NOT NULL COMMENT "",
|   `quoted_null` varchar(50) NULL DEFAULT "NULL" COMMENT "",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP" COMMENT "",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()" COMMENT "",
|   `call` varchar(50) NULL DEFAULT (uuid()) COMMENT "",
|   `now` datetime NULL DEFAULT CURRENT_TIMESTAMP COMMENT "",
|   `empty` varchar(50) NULL DEFAULT "" COMMENT "",
|   `escaped` varchar(20) NULL DEFAULT "a'b\\c\"d" COMMENT "",
|   `nested` struct<a int(11), b array<varchar(65533)>> NULL COMMENT "",
|   `pairs` map<int(11),varchar(65533)> NULL COMMENT "",
|   `amount` decimal(38, 9) NULL DEFAULT "1.5" COMMENT "",
|   `large` largeint(40) NULL COMMENT "",
|   `raw` varbinary NULL COMMENT "",
|   `flag` boolean NULL DEFAULT "true" COMMENT "",
|   `order` int(11) NULL COMMENT "a\\b\"c
| d"
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int(11) NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL COMMENT "",
|   `w` bigint(20) NULL AS `k` + 1 COMMENT "",
|   INDEX duplicate_keys_v (`v`) USING NGRAMBF("bloom_filter_fpp" = "0.05", "case_sensitive" = "true", "gram_num" = "2") COMMENT ''
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| COMMENT "duplicate key table"
| DISTRIBUTED BY HASH(`k`) BUCKETS 3 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261230 VALUES [("2026-12-30"), ("2026-12-31")),
| PARTITION p20261231 VALUES [("2026-12-31"), ("2027-01-01")),
| PARTITION p20270101 VALUES [("2027-01-01"), ("2027-01-02")))
| DISTRIBUTED BY HASH(`d`)
| PROPERTIES (
| "compression" = "LZ4",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.end" = "2",
| "dynamic_partition.history_partition_num" = "0",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| expression_partitions
: bytes
| CREATE TABLE `expression_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY date_trunc('month', d)
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| external_mysql
: bytes
| CREATE EXTERNAL TABLE `external_mysql` (
|   `a` int(11) NULL COMMENT "",
|   `b` varchar(20) NULL COMMENT ""
| ) ENGINE=MYSQL 
| COMMENT "elsewhere"
| PROPERTIES (
| "host" = "h",
| "port" = "3306",
| "user" = "u",
| "password" = "",
| "database" = "d",
| "table" = "t"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| PARTITION BY LIST(`k`)(
|   PARTITION p1 VALUES IN ('1', '2'),
|   PARTITION p2 VALUES IN ('3')
| )
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| no_ranges
: bytes
| CREATE TABLE `no_ranges` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p0 VALUES [("0000-01-01"), ("2025-01-01")),
| PARTITION p1 VALUES [("2025-01-01"), (MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| primary_keys
: bytes
| CREATE TABLE `primary_keys` (
|   `a` int(11) NOT NULL COMMENT "",
|   `b` int(11) NOT NULL COMMENT "",
|   `c` int(11) NULL COMMENT "",
|   `doubled` bigint(20) NULL AS a * 2 COMMENT "g",
|   `label` varchar(65533) NULL AS concat('x"y', CAST(a AS VARCHAR(65533))) COMMENT "",
|   INDEX primary_keys_b (`b`) USING BITMAP COMMENT 'ic"x'
| ) ENGINE=OLAP 
| PRIMARY KEY(`a`, `b`)
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| ORDER BY(`c`, `b`)
| PROPERTIES (
| "compression" = "LZ4",
| "enable_persistent_index" = "true",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_buckets
: bytes
| CREATE TABLE `random_buckets` (
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM
| PROPERTIES (
| "bucket_size" = "4294967296",
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| range_partitions
: bytes
| CREATE TABLE `range_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p2025 VALUES [("2025-01-01"), ("2026-01-01")),
| PARTITION p2026 VALUES [("2026-01-01"), ("2027-01-01")))
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT "",
|   `g` bigint(20) NOT NULL AUTO_INCREMENT COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view` (`k`) SECURITY NONE AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) UNION ALL (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`);
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view` (`k`) SECURITY NONE AS WITH `c` (`k`) AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k`
| FROM `c`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view` (`k`) SECURITY NONE AS SELECT (SELECT max(`omni_dump_roundtrip`.`z_parent_view`.`k`) AS `max(k)`
| FROM `omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view` (`k`, `s`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_mv`.`k`, `omni_dump_roundtrip`.`z_parent_mv`.`s`
| FROM `omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`cyc_parent`.`k`
| FROM `omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent` (`k`) SECURITY NONE AS WITH `cyc_child` (`k`) AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k`
| FROM `cyc_child`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| invoker_view
: bytes
| CREATE VIEW `invoker_view` (`a` COMMENT "it's \"a\" \\ key", `b`)
| COMMENT "reads as its \"reader\"" SECURITY INVOKER AS SELECT `omni_dump_roundtrip`.`duplicate_keys`.`k`, concat(`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q\'x\\y') AS `concat(v, 'q\'x\\y')`
| FROM `omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view` (`k`, `v`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`materialized_view_base`.`k`, `omni_dump_roundtrip`.`materialized_view_base`.`v`
| FROM `omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW `a_child_mv` (`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_mv`.`k`, sum(`z_parent_mv`.`s`) AS `s2`
| FROM `omni_dump_roundtrip`.`z_parent_mv`
| GROUP BY `z_parent_mv`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| indexed_mv
: bytes
| CREATE MATERIALIZED VIEW `indexed_mv` (`d`, `w` COMMENT "a word",
|   INDEX by_day (`d`) USING BITMAP COMMENT 'days',
|   INDEX by_word (`w`) USING NGRAMBF COMMENT '')
| DISTRIBUTED BY RANDOM
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`, CAST(`open_range`.`d` AS VARCHAR(20)) AS `w`
| FROM `omni_dump_roundtrip`.`open_range`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| mv_on_view
: bytes
| CREATE MATERIALIZED VIEW `mv_on_view` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_view`.`k`, sum(`z_parent_view`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`z_parent_view`
| GROUP BY `z_parent_view`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW `partitioned_mv` (`d`)
| COMMENT "
| REFRESH NOTHING"
| PARTITION BY (date_trunc('month', `d`))
| DISTRIBUTED BY RANDOM
| ORDER BY (d)
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`
| FROM `omni_dump_roundtrip`.`open_range`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| scheduled_mv
: bytes
| CREATE MATERIALIZED VIEW `scheduled_mv` (`k`, `m`)
| COMMENT "refreshed daily"
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH ASYNC START("2030-01-01 00:00:00") EVERY(INTERVAL 1 DAY)
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, max(`materialized_view_base`.`v`) AS `m`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW `z_parent_mv` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, sum(`materialized_view_base`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
< result
< column "SCHEMA_NAME" "VARCHAR"
< row
: bytes
| omni_dump_roundtrip
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			COLUMN_DEFAULT,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			COLUMN_COMMENT,
| 			EXTRA
| 		FROM information_schema.columns
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
< result
< column "TABLE_NAME" "VARCHAR"
< column "ifnull(COLUMN_NAME, '')" "VARCHAR"
< column "ORDINAL_POSITION" "BIGINT"
< column "COLUMN_DEFAULT" "VARCHAR"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "VARCHAR"
< column "ifnull(CHARACTER_SET_NAME, '')" "VARCHAR"
< column "ifnull(COLLATION_NAME, '')" "VARCHAR"
< column "COLUMN_COMMENT" "VARCHAR"
< column "EXTRA" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| a_child_mv
: bytes
| s2
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| a_child_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aa_union_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| m
: int64 3
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| r
: int64 4
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| h
: int64 2
: bytes
|q "\x00"
: bytes
| YES
: bytes
| hll
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| b
: int64 3
: bytes
|q "\x00"
: bytes
| YES
: bytes
| bitmap
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| p
: int64 4
: null
: bytes
| YES
: bytes
| percentile
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| r
: int64 5
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| r
: int64 1
: null
: bytes
| NO
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| d
: int64 2
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_lists
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_lists
: bytes
| r
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_null
: int64 2
: bytes
| NULL
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_now
: int64 3
: bytes
| CURRENT_TIMESTAMP
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| quoted_call
: int64 4
: bytes
| uuid()
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| call
: int64 5
: bytes
| uuid()
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| now
: int64 6
: bytes
| CURRENT_TIMESTAMP
: bytes
| YES
: bytes
| datetime
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| empty
: int64 7
: bytes
|
: bytes
| YES
: bytes
| varchar(50)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| escaped
: int64 8
: bytes
| a'b\c"d
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| nested
: int64 9
: null
: bytes
| YES
: bytes
| struct<a int(11), b array<varchar(65533)>>
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| pairs
: int64 10
: null
: bytes
| YES
: bytes
| map<int(11),varchar(65533)>
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| amount
: int64 11
: bytes
| 1.5
: bytes
| YES
: bytes
| decimal(38, 9)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| large
: int64 12
: null
: bytes
| YES
: bytes
| bigint(20) unsigned
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| raw
: int64 13
: null
: bytes
| YES
: bytes
| varbinary
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| flag
: int64 14
: bytes
| true
: bytes
| YES
: bytes
| tinyint(1)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| column_shapes
: bytes
| order
: int64 15
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| a\b"c
| d
: bytes
|
< row
: bytes
| cyc_child
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| tinyint(4)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| cyc_parent
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| tinyint(4)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| key column
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a value
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| d
: int64 3
: null
: bytes
| YES
: bytes
| datetime
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| w
: int64 4
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| dynamic_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| dynamic_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| k
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| external_mysql
: bytes
| a
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| external_mysql
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| w
: int64 2
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a word
: bytes
|
< row
: bytes
| invoker_view
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| it's "a" \ key
: bytes
|
< row
: bytes
| invoker_view
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| list_partitions
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| list_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| no_ranges
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| open_range
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| partitioned_mv
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| a
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| b
: int64 2
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| c
: int64 3
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| primary_keys
: bytes
| doubled
: int64 4
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
| g
: bytes
|
< row
: bytes
| primary_keys
: bytes
| label
: int64 5
: null
: bytes
| YES
: bytes
| varchar(65533)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| random_buckets
: bytes
| k
: int64 1
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| range_partitions
: bytes
| d
: int64 1
: null
: bytes
| NO
: bytes
| date
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| range_partitions
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| m
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| unique_keys
: bytes
| g
: int64 3
: null
: bytes
| NO
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| s
: int64 2
: null
: bytes
| YES
: bytes
| bigint(20)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| k
: int64 1
: null
: bytes
| NO
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| v
: int64 2
: null
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			TABLE_TYPE,
| 			IFNULL(ENGINE, ''),
| 			IFNULL(TABLE_COLLATION, ''),
| 			IFNULL(TABLE_ROWS, 0),
| 			IFNULL(DATA_LENGTH, 0),
| 			IFNULL(INDEX_LENGTH, 0),
| 			IFNULL(DATA_FREE, 0),
| 			IFNULL(TABLE_COMMENT, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< column "ifnull(ENGINE, '')" "VARCHAR"
< column "ifnull(TABLE_COLLATION, '')" "VARCHAR"
< column "ifnull(TABLE_ROWS, 0)" "BIGINT"
< column "ifnull(DATA_LENGTH, 0)" "BIGINT"
< column "ifnull(INDEX_LENGTH, 0)" "BIGINT"
< column "ifnull(DATA_FREE, 0)" "BIGINT"
< column "ifnull(TABLE_COMMENT, '')" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| a_child_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aa_union_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| aggregate_types
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| automatic_lists
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| b_mv_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| column_lists
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| column_shapes
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| cyc_child
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| cyc_parent
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| duplicate key table
< row
: bytes
| dynamic_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| expression_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| external_mysql
: bytes
| BASE TABLE
: bytes
| MySQL
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| elsewhere
< row
: bytes
| indexed_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| invoker_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| reads as its "reader"
< row
: bytes
| list_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| materialized_view_base
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| mv_on_view
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| no_ranges
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| open_range
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| partitioned_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
| REFRESH NOTHING
< row
: bytes
| primary_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| random_buckets
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| range_partitions
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| scheduled_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| refreshed daily
< row
: bytes
| unique_keys
: bytes
| BASE TABLE
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| z_parent_mv
: bytes
| VIEW
: bytes
| StarRocks
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| z_parent_view
: bytes
| VIEW
: bytes
|
: bytes
| utf8_general_ci
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(TABLE_ENGINE, ''),
| 			IFNULL(TABLE_MODEL, ''),
| 			IFNULL(DISTRIBUTE_TYPE, ''),
| 			IFNULL(DISTRIBUTE_KEY, ''),
| 			IFNULL(DISTRIBUTE_BUCKET, 0),
| 			IFNULL(PROPERTIES, '')
| 		FROM information_schema.tables_config
| 		WHERE TABLE_SCHEMA = 'omni_dump_roundtrip'
| 		ORDER BY TABLE_NAME
< result
< column "TABLE_NAME" "VARCHAR"
< column "ifnull(TABLE_ENGINE, '')" "VARCHAR"
< column "ifnull(TABLE_MODEL, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_TYPE, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_KEY, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_BUCKET, 0)" "INT"
< column "ifnull(PROPERTIES, '')" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| a_child_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| aa_union_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| ab_cte_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| ac_subquery_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| aggregate_keys
: bytes
| OLAP
: bytes
| AGG_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| aggregate_types
: bytes
| OLAP
: bytes
| AGG_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| automatic_lists
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `r`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| b_mv_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| column_lists
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `a`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| column_shapes
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| cyc_child
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| cyc_parent
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| duplicate_keys
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 3
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| dynamic_partitions
: bytes
| OLAP
: bytes
| UNIQUE_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 0
: bytes
| {"compression":"LZ4","dynamic_partition.buckets":"2","dynamic_partition.enable":"true","dynamic_partition.end":"2","dynamic_partition.history_partition_num":"0","dynamic_partition.prefix":"p","dynamic_partition.start":"-2","dynamic_partition.time_unit":"DAY","dynamic_partition.time_zone":"Etc/UTC","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| expression_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| external_mysql
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| indexed_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| invoker_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
< row
: bytes
| list_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| materialized_view_base
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| mv_on_view
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| no_ranges
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| open_range
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| partitioned_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| primary_keys
: bytes
| OLAP
: bytes
| PRIMARY_KEYS
: bytes
| HASH
: bytes
| `a`
: int64 2
: bytes
| {"compression":"LZ4","enable_persistent_index":"true","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| random_buckets
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| RANDOM
: bytes
|
: int64 0
: bytes
| {"bucket_size":"4294967296","compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1","storage_medium":"HDD"}
< row
: bytes
| range_partitions
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `d`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| scheduled_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| unique_keys
: bytes
| OLAP
: bytes
| UNIQUE_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 2
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| z_parent_mv
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `k`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| z_parent_view
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: int64 0
: bytes
|
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_types`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`automatic_lists`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_lists`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_shapes`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`duplicate_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`dynamic_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`expression_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`external_mysql`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`list_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`materialized_view_base`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`no_ranges`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`open_range`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`primary_keys`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`random_buckets`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`range_partitions`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`unique_keys`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`a_child_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`aa_union_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ab_cte_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ac_subquery_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`b_mv_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_child`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_parent`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`invoker_view`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`z_parent_view`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`a_child_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`indexed_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`mv_on_view`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`partitioned_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`scheduled_mv`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`z_parent_mv`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `s` int(11) SUM NULL COMMENT "",
|   `m` int(11) MAX NULL COMMENT "",
|   `r` varchar(10) REPLACE NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int(11) NOT NULL COMMENT "",
|   `h` hll HLL_UNION NULL COMMENT "",
|   `b` bitmap BITMAP_UNION NULL COMMENT "",
|   `p` percentile PERCENTILE_UNION NULL COMMENT "",
|   `r` int(11) REPLACE_IF_NOT_NULL NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL COMMENT "",
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`r`)
| PARTITION BY (`r`,`d`)
| DISTRIBUTED BY HASH(`r`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int(11) NOT NULL COMMENT "",
|   `r` varchar(10) NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`a`)
| PARTITION BY LIST(`a`,`r`)(
|   PARTITION p1 VALUES IN (('1', 'x'), ('2', 'y"z'))
| )
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int(11) NOT NULL COMMENT "",
|   `quoted_null` varchar(50) NULL DEFAULT "NULL" COMMENT "",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP" COMMENT "",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()" COMMENT "",
|   `call` varchar(50) NULL DEFAULT (uuid()) COMMENT "",
|   `now` datetime NULL DEFAULT CURRENT_TIMESTAMP COMMENT "",
|   `empty` varchar(50) NULL DEFAULT "" COMMENT "",
|   `escaped` varchar(20) NULL DEFAULT "a'b\\c\"d" COMMENT "",
|   `nested` struct<a int(11), b array<varchar(65533)>> NULL COMMENT "",
|   `pairs` map<int(11),varchar(65533)> NULL COMMENT "",
|   `amount` decimal(38, 9) NULL DEFAULT "1.5" COMMENT "",
|   `large` largeint(40) NULL COMMENT "",
|   `raw` varbinary NULL COMMENT "",
|   `flag` boolean NULL DEFAULT "true" COMMENT "",
|   `order` int(11) NULL COMMENT "a\\b\"c
| d"
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int(11) NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL COMMENT "",
|   `w` bigint(20) NULL AS `k` + 1 COMMENT "",
|   INDEX duplicate_keys_v (`v`) USING NGRAMBF("bloom_filter_fpp" = "0.05", "case_sensitive" = "true", "gram_num" = "2") COMMENT ''
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| COMMENT "duplicate key table"
| DISTRIBUTED BY HASH(`k`) BUCKETS 3 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261230 VALUES [("2026-12-30"), ("2026-12-31")),
| PARTITION p20261231 VALUES [("2026-12-31"), ("2027-01-01")),
| PARTITION p20270101 VALUES [("2027-01-01"), ("2027-01-02")))
| DISTRIBUTED BY HASH(`d`)
| PROPERTIES (
| "compression" = "LZ4",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.end" = "2",
| "dynamic_partition.history_partition_num" = "0",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| expression_partitions
: bytes
| CREATE TABLE `expression_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY date_trunc('month', d)
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| external_mysql
: bytes
| CREATE EXTERNAL TABLE `external_mysql` (
|   `a` int(11) NULL COMMENT "",
|   `b` varchar(20) NULL COMMENT ""
| ) ENGINE=MYSQL 
| COMMENT "elsewhere"
| PROPERTIES (
| "host" = "h",
| "port" = "3306",
| "user" = "u",
| "password" = "",
| "database" = "d",
| "table" = "t"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| PARTITION BY LIST(`k`)(
|   PARTITION p1 VALUES IN ('1', '2'),
|   PARTITION p2 VALUES IN ('3')
| )
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| no_ranges
: bytes
| CREATE TABLE `no_ranges` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p0 VALUES [("0000-01-01"), ("2025-01-01")),
| PARTITION p1 VALUES [("2025-01-01"), (MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| primary_keys
: bytes
| CREATE TABLE `primary_keys` (
|   `a` int(11) NOT NULL COMMENT "",
|   `b` int(11) NOT NULL COMMENT "",
|   `c` int(11) NULL COMMENT "",
|   `doubled` bigint(20) NULL AS a * 2 COMMENT "g",
|   `label` varchar(65533) NULL AS concat('x"y', CAST(a AS VARCHAR(65533))) COMMENT "",
|   INDEX primary_keys_b (`b`) USING BITMAP COMMENT 'ic"x'
| ) ENGINE=OLAP 
| PRIMARY KEY(`a`, `b`)
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| ORDER BY(`c`, `b`)
| PROPERTIES (
| "compression" = "LZ4",
| "enable_persistent_index" = "true",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_buckets
: bytes
| CREATE TABLE `random_buckets` (
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM
| PROPERTIES (
| "bucket_size" = "4294967296",
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| range_partitions
: bytes
| CREATE TABLE `range_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p2025 VALUES [("2025-01-01"), ("2026-01-01")),
| PARTITION p2026 VALUES [("2026-01-01"), ("2027-01-01")))
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT "",
|   `g` bigint(20) NOT NULL AUTO_INCREMENT COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view` (`k`) SECURITY NONE AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) UNION ALL (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`);
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view` (`k`) SECURITY NONE AS WITH `c` (`k`) AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k`
| FROM `c`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view` (`k`) SECURITY NONE AS SELECT (SELECT max(`omni_dump_roundtrip`.`z_parent_view`.`k`) AS `max(k)`
| FROM `omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view` (`k`, `s`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_mv`.`k`, `omni_dump_roundtrip`.`z_parent_mv`.`s`
| FROM `omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`cyc_parent`.`k`
| FROM `omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent` (`k`) SECURITY NONE AS WITH `cyc_child` (`k`) AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k`
| FROM `cyc_child`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| invoker_view
: bytes
| CREATE VIEW `invoker_view` (`a` COMMENT "it's \"a\" \\ key", `b`)
| COMMENT "reads as its \"reader\"" SECURITY INVOKER AS SELECT `omni_dump_roundtrip`.`duplicate_keys`.`k`, concat(`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q\'x\\y') AS `concat(v, 'q\'x\\y')`
| FROM `omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view` (`k`, `v`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`materialized_view_base`.`k`, `omni_dump_roundtrip`.`materialized_view_base`.`v`
| FROM `omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW `a_child_mv` (`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_mv`.`k`, sum(`z_parent_mv`.`s`) AS `s2`
| FROM `omni_dump_roundtrip`.`z_parent_mv`
| GROUP BY `z_parent_mv`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| indexed_mv
: bytes
| CREATE MATERIALIZED VIEW `indexed_mv` (`d`, `w` COMMENT "a word",
|   INDEX by_day (`d`) USING BITMAP COMMENT 'days',
|   INDEX by_word (`w`) USING NGRAMBF COMMENT '')
| DISTRIBUTED BY RANDOM
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`, CAST(`open_range`.`d` AS VARCHAR(20)) AS `w`
| FROM `omni_dump_roundtrip`.`open_range`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| mv_on_view
: bytes
| CREATE MATERIALIZED VIEW `mv_on_view` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_view`.`k`, sum(`z_parent_view`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`z_parent_view`
| GROUP BY `z_parent_view`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW `partitioned_mv` (`d`)
| COMMENT "
| REFRESH NOTHING"
| PARTITION BY (date_trunc('month', `d`))
| DISTRIBUTED BY RANDOM
| ORDER BY (d)
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`
| FROM `omni_dump_roundtrip`.`open_range`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| scheduled_mv
: bytes
| CREATE MATERIALIZED VIEW `scheduled_mv` (`k`, `m`)
| COMMENT "refreshed daily"
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH ASYNC START("2030-01-01 00:00:00") EVERY(INTERVAL 1 DAY)
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, max(`materialized_view_base`.`v`) AS `m`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW `z_parent_mv` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, sum(`materialized_view_base`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
> query
| SHOW CREATE TABLE `aggregate_keys`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `s` int(11) SUM NULL COMMENT "",
|   `m` int(11) MAX NULL COMMENT "",
|   `r` varchar(10) REPLACE NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `aggregate_types`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int(11) NOT NULL COMMENT "",
|   `h` hll HLL_UNION NULL COMMENT "",
|   `b` bitmap BITMAP_UNION NULL COMMENT "",
|   `p` percentile PERCENTILE_UNION NULL COMMENT "",
|   `r` int(11) REPLACE_IF_NOT_NULL NULL COMMENT ""
| ) ENGINE=OLAP 
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `automatic_lists`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL COMMENT "",
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`r`)
| PARTITION BY (`r`,`d`)
| DISTRIBUTED BY HASH(`r`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `column_lists`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int(11) NOT NULL COMMENT "",
|   `r` varchar(10) NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`a`)
| PARTITION BY LIST(`a`,`r`)(
|   PARTITION p1 VALUES IN (('1', 'x'), ('2', 'y"z'))
| )
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `column_shapes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int(11) NOT NULL COMMENT "",
|   `quoted_null` varchar(50) NULL DEFAULT "NULL" COMMENT "",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP" COMMENT "",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()" COMMENT "",
|   `call` varchar(50) NULL DEFAULT (uuid()) COMMENT "",
|   `now` datetime NULL DEFAULT CURRENT_TIMESTAMP COMMENT "",
|   `empty` varchar(50) NULL DEFAULT "" COMMENT "",
|   `escaped` varchar(20) NULL DEFAULT "a'b\\c\"d" COMMENT "",
|   `nested` struct<a int(11), b array<varchar(65533)>> NULL COMMENT "",
|   `pairs` map<int(11),varchar(65533)> NULL COMMENT "",
|   `amount` decimal(38, 9) NULL DEFAULT "1.5" COMMENT "",
|   `large` largeint(40) NULL COMMENT "",
|   `raw` varbinary NULL COMMENT "",
|   `flag` boolean NULL DEFAULT "true" COMMENT "",
|   `order` int(11) NULL COMMENT "a\\b\"c
| d"
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `duplicate_keys`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int(11) NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL COMMENT "",
|   `w` bigint(20) NULL AS `k` + 1 COMMENT "",
|   INDEX duplicate_keys_v (`v`) USING NGRAMBF("bloom_filter_fpp" = "0.05", "case_sensitive" = "true", "gram_num" = "2") COMMENT ''
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| COMMENT "duplicate key table"
| DISTRIBUTED BY HASH(`k`) BUCKETS 3 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `dynamic_partitions`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261230 VALUES [("2026-12-30"), ("2026-12-31")),
| PARTITION p20261231 VALUES [("2026-12-31"), ("2027-01-01")),
| PARTITION p20270101 VALUES [("2027-01-01"), ("2027-01-02")))
| DISTRIBUTED BY HASH(`d`)
| PROPERTIES (
| "compression" = "LZ4",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.end" = "2",
| "dynamic_partition.history_partition_num" = "0",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `expression_partitions`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| expression_partitions
: bytes
| CREATE TABLE `expression_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY date_trunc('month', d)
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `external_mysql`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| external_mysql
: bytes
| CREATE EXTERNAL TABLE `external_mysql` (
|   `a` int(11) NULL COMMENT "",
|   `b` varchar(20) NULL COMMENT ""
| ) ENGINE=MYSQL 
| COMMENT "elsewhere"
| PROPERTIES (
| "host" = "h",
| "port" = "3306",
| "user" = "u",
| "password" = "",
| "database" = "d",
| "table" = "t"
| );
> query
| SHOW CREATE TABLE `list_partitions`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| PARTITION BY LIST(`k`)(
|   PARTITION p1 VALUES IN ('1', '2'),
|   PARTITION p2 VALUES IN ('3')
| )
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `materialized_view_base`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `no_ranges`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| no_ranges
: bytes
| CREATE TABLE `no_ranges` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `open_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p0 VALUES [("0000-01-01"), ("2025-01-01")),
| PARTITION p1 VALUES [("2025-01-01"), (MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `primary_keys`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| primary_keys
: bytes
| CREATE TABLE `primary_keys` (
|   `a` int(11) NOT NULL COMMENT "",
|   `b` int(11) NOT NULL COMMENT "",
|   `c` int(11) NULL COMMENT "",
|   `doubled` bigint(20) NULL AS a * 2 COMMENT "g",
|   `label` varchar(65533) NULL AS concat('x"y', CAST(a AS VARCHAR(65533))) COMMENT "",
|   INDEX primary_keys_b (`b`) USING BITMAP COMMENT 'ic"x'
| ) ENGINE=OLAP 
| PRIMARY KEY(`a`, `b`)
| DISTRIBUTED BY HASH(`a`) BUCKETS 2 
| ORDER BY(`c`, `b`)
| PROPERTIES (
| "compression" = "LZ4",
| "enable_persistent_index" = "true",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `random_buckets`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_buckets
: bytes
| CREATE TABLE `random_buckets` (
|   `k` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM
| PROPERTIES (
| "bucket_size" = "4294967296",
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| );
> query
| SHOW CREATE TABLE `range_partitions`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| range_partitions
: bytes
| CREATE TABLE `range_partitions` (
|   `d` date NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p2025 VALUES [("2025-01-01"), ("2026-01-01")),
| PARTITION p2026 VALUES [("2026-01-01"), ("2027-01-01")))
| DISTRIBUTED BY HASH(`d`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE TABLE `unique_keys`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT "",
|   `g` bigint(20) NOT NULL AUTO_INCREMENT COMMENT ""
| ) ENGINE=OLAP 
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> query
| SHOW CREATE VIEW `a_child_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `aa_union_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view` (`k`) SECURITY NONE AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) UNION ALL (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`);
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `ab_cte_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view` (`k`) SECURITY NONE AS WITH `c` (`k`) AS (SELECT `omni_dump_roundtrip`.`z_parent_view`.`k`
| FROM `omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k`
| FROM `c`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `ac_subquery_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view` (`k`) SECURITY NONE AS SELECT (SELECT max(`omni_dump_roundtrip`.`z_parent_view`.`k`) AS `max(k)`
| FROM `omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `b_mv_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view` (`k`, `s`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`z_parent_mv`.`k`, `omni_dump_roundtrip`.`z_parent_mv`.`s`
| FROM `omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `cyc_child`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child` (`k`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`cyc_parent`.`k`
| FROM `omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `cyc_parent`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent` (`k`) SECURITY NONE AS WITH `cyc_child` (`k`) AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k`
| FROM `cyc_child`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `invoker_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| invoker_view
: bytes
| CREATE VIEW `invoker_view` (`a` COMMENT "it's \"a\" \\ key", `b`)
| COMMENT "reads as its \"reader\"" SECURITY INVOKER AS SELECT `omni_dump_roundtrip`.`duplicate_keys`.`k`, concat(`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q\'x\\y') AS `concat(v, 'q\'x\\y')`
| FROM `omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE VIEW `z_parent_view`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view` (`k`, `v`) SECURITY NONE AS SELECT `omni_dump_roundtrip`.`materialized_view_base`.`k`, `omni_dump_roundtrip`.`materialized_view_base`.`v`
| FROM `omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE MATERIALIZED VIEW `a_child_mv`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW `a_child_mv` (`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_mv`.`k`, sum(`z_parent_mv`.`s`) AS `s2`
| FROM `omni_dump_roundtrip`.`z_parent_mv`
| GROUP BY `z_parent_mv`.`k`;
> query
| SHOW CREATE MATERIALIZED VIEW `indexed_mv`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| indexed_mv
: bytes
| CREATE MATERIALIZED VIEW `indexed_mv` (`d`, `w` COMMENT "a word",
|   INDEX by_day (`d`) USING BITMAP COMMENT 'days',
|   INDEX by_word (`w`) USING NGRAMBF COMMENT '')
| DISTRIBUTED BY RANDOM
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`, CAST(`open_range`.`d` AS VARCHAR(20)) AS `w`
| FROM `omni_dump_roundtrip`.`open_range`;
> query
| SHOW CREATE MATERIALIZED VIEW `mv_on_view`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| mv_on_view
: bytes
| CREATE MATERIALIZED VIEW `mv_on_view` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `z_parent_view`.`k`, sum(`z_parent_view`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`z_parent_view`
| GROUP BY `z_parent_view`.`k`;
> query
| SHOW CREATE MATERIALIZED VIEW `partitioned_mv`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW `partitioned_mv` (`d`)
| COMMENT "
| REFRESH NOTHING"
| PARTITION BY (date_trunc('month', `d`))
| DISTRIBUTED BY RANDOM
| ORDER BY (d)
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `open_range`.`d`
| FROM `omni_dump_roundtrip`.`open_range`;
> query
| SHOW CREATE MATERIALIZED VIEW `scheduled_mv`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| scheduled_mv
: bytes
| CREATE MATERIALIZED VIEW `scheduled_mv` (`k`, `m`)
| COMMENT "refreshed daily"
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH ASYNC START("2030-01-01 00:00:00") EVERY(INTERVAL 1 DAY)
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, max(`materialized_view_base`.`v`) AS `m`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
> query
| SHOW CREATE MATERIALIZED VIEW `z_parent_mv`
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW `z_parent_mv` (`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `materialized_view_base`.`k`, sum(`materialized_view_base`.`v`) AS `s`
| FROM `omni_dump_roundtrip`.`materialized_view_base`
| GROUP BY `materialized_view_base`.`k`;
