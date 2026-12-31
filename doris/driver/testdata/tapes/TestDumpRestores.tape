-- pin: default dyrnq/doris:3.1.4 sha256:88f99819c0877567b77d78cc8367f0e2dd4b6c1602fe17c6f4b1e332d8e315dd 3.1.4-rc02

== TestDumpRestores default#1
> exec
| -- The shapes a Doris schema dump must carry. Each table states a key model,
| -- a distribution, and properties that information_schema does not hold; the
| -- views and materialized views state definitions whose order matters; and the
| -- procedure's body holds semicolons.
|
| CREATE TABLE duplicate_keys (
| 	k INT NOT NULL COMMENT 'key column',
| 	v VARCHAR(20) NULL COMMENT 'a value',
| 	d DATETIME NULL,
| 	w INT GENERATED ALWAYS AS (k + 1)
| ) ENGINE=OLAP
| DUPLICATE KEY(k)
| COMMENT 'duplicate key table'
| DISTRIBUTED BY HASH(k) BUCKETS 3
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| -- A table with an inline index, added after creation so the dump reads it from
| -- SHOW CREATE TABLE rather than from the statement that made the table.
| CREATE INDEX duplicate_keys_v ON duplicate_keys (v) USING INVERTED;
< ok 0 0
> exec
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
| -- Dynamic partitioning: the server materializes a window of partitions around
| -- the current date and states them with the properties that maintain them.
| CREATE TABLE dynamic_partitions (
| 	d DATE NOT NULL,
| 	v INT NULL
| ) ENGINE=OLAP
| UNIQUE KEY(d)
| PARTITION BY RANGE(d) ()
| DISTRIBUTED BY HASH(d) BUCKETS AUTO
| PROPERTIES("replication_num" = "1", "dynamic_partition.enable" = "true", "dynamic_partition.time_unit" = "DAY", "dynamic_partition.start" = "-2", "dynamic_partition.end" = "2", "dynamic_partition.prefix" = "p", "dynamic_partition.buckets" = "2");
< ok 0 0
> exec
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
| -- A partition expression the server keeps as written.
| CREATE TABLE auto_partitions (
| 	d DATE NOT NULL,
| 	v INT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(d)
| AUTO PARTITION BY RANGE (date_trunc(d, 'day')) ()
| DISTRIBUTED BY HASH(d) BUCKETS AUTO
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| CREATE ALIAS FUNCTION alias_abs(INT) WITH PARAMETER(a) AS abs(a);
< ok 0 0
> exec
| -- A synchronous materialized view is an index on its table, not a table of its
| -- own: no catalogue lists it, and the table gains it asynchronously.
| CREATE TABLE sync_mv_base (
| 	k INT NOT NULL,
| 	v INT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW `smv_total` AS SELECT k, sum(v) AS s FROM sync_mv_base GROUP BY k;
< ok 0 0
> exec
| -- A name that needs quoting, which SHOW CREATE MATERIALIZED VIEW must keep. It
| -- is on a table of its own because Doris refuses a second ALTER on a table whose
| -- schema change is still running, which a restore would hit for two views on one.
| CREATE TABLE select_mv_base (
| 	k INT NOT NULL,
| 	v INT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW `select` AS SELECT k, max(v) AS m FROM select_mv_base GROUP BY k;
< ok 0 0
> exec
| CREATE TABLE materialized_view_base (
| 	k INT NOT NULL,
| 	v INT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(k)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| -- The names invert the dependency order: a_child_mv reads z_parent_mv, and
| -- a_child_view reads z_parent_view, so a dump that wrote them in name order
| -- would not restore.
| CREATE MATERIALIZED VIEW z_parent_mv
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1")
| AS SELECT k, sum(v) AS s FROM materialized_view_base GROUP BY k;
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW a_child_mv
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1")
| AS SELECT k, sum(s) AS s2 FROM z_parent_mv GROUP BY k;
< ok 0 0
> exec
| CREATE VIEW z_parent_view (k, v) AS SELECT k, v FROM materialized_view_base;
< ok 0 0
> exec
| CREATE VIEW a_child_view (k) AS SELECT k FROM z_parent_view;
< ok 0 0
> exec
| -- A view reads a materialized view, which Doris allows in this direction only.
| CREATE VIEW b_mv_view (k, s) AS SELECT k, s FROM z_parent_mv;
< ok 0 0
> exec
| -- A view that calls the function, so the dump must create functions first.
| CREATE VIEW af_function_view (k) AS SELECT alias_abs(k) AS k FROM materialized_view_base;
< ok 0 0
> exec
| -- A view body is a query, not a bare SELECT: a set operation, a WITH clause and
| -- a scalar subquery each read z_parent_view, and each is alphabetically before
| -- it, so the dump must see the reference inside the form to order them.
| CREATE VIEW aa_union_view (k) AS SELECT k FROM z_parent_view UNION ALL SELECT k FROM z_parent_view;
< ok 0 0
> exec
| CREATE VIEW ab_cte_view (k) AS WITH c AS (SELECT k FROM z_parent_view) SELECT k FROM c;
< ok 0 0
> exec
| CREATE VIEW ac_subquery_view (k) AS SELECT (SELECT max(k) FROM z_parent_view) AS k;
< ok 0 0
> exec
| -- A CTE that shares a name with a dumped view is not a dependency on it:
| -- cyc_parent's WITH clause defines cyc_child, and the view cyc_child reads
| -- cyc_parent. Taking the CTE for an object makes the pair a reference cycle,
| -- which falls back to name order, cyc_child first, and cannot restore.
| CREATE VIEW cyc_parent (k) AS WITH cyc_child AS (SELECT 1 AS k) SELECT k FROM cyc_child;
< ok 0 0
> exec
| CREATE VIEW cyc_child (k) AS SELECT k FROM cyc_parent;
< ok 0 0
> exec
| CREATE PROCEDURE proc_with_body(IN a INT) COMMENT 'doris procedure'
| BEGIN
| 	SET @first = a + 1;
| 	SET @second = @first * 2;
| END
< ok 0 0
> exec
| CREATE TABLE column_shapes (
| 	k INT NOT NULL,
| 	quoted_null VARCHAR(50) DEFAULT 'NULL',
| 	quoted_now VARCHAR(50) DEFAULT 'CURRENT_TIMESTAMP',
| 	quoted_call VARCHAR(50) DEFAULT 'uuid()',
| 	today DATE DEFAULT CURRENT_DATE,
| 	empty VARCHAR(50) DEFAULT '',
| 	escaped VARCHAR(20) DEFAULT 'a\'b\\c"d',
| 	nested STRUCT<a:INT, b:ARRAY<STRING>>,
| 	pairs MAP<INT, STRING>,
| 	amount DECIMAL(38, 9) DEFAULT '1.5',
| 	large LARGEINT DEFAULT '1',
| 	flag BOOLEAN DEFAULT 'true',
| 	body STRING,
| 	doc VARIANT,
| 	`order` INT COMMENT 'a\\b"c''
| d',
| 	INDEX body_words (body) USING INVERTED PROPERTIES("parser" = "english", "support_phrase" = "true") COMMENT 'ic"x''y'
| ) DUPLICATE KEY(k)
| COMMENT 'it''s "a" \\ table'
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1", "bloom_filter_columns" = "quoted_null");
< ok 0 0
> exec
| CREATE TABLE identities (
| 	k BIGINT NOT NULL AUTO_INCREMENT(100),
| 	stamped DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
| 	updated DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
| ) UNIQUE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1", "enable_unique_key_merge_on_write" = "true");
< ok 0 0
> exec
| CREATE TABLE aggregate_types (
| 	k INT NOT NULL,
| 	h HLL HLL_UNION,
| 	b BITMAP BITMAP_UNION,
| 	q QUANTILE_STATE QUANTILE_UNION,
| 	r INT REPLACE_IF_NOT_NULL DEFAULT '1'
| ) AGGREGATE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| CREATE TABLE automatic_lists (r VARCHAR(10) NOT NULL, v INT)
| DUPLICATE KEY(r)
| AUTO PARTITION BY LIST (r) ()
| DISTRIBUTED BY HASH(r) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| CREATE TABLE column_lists (a INT NOT NULL, r VARCHAR(10) NOT NULL)
| DUPLICATE KEY(a)
| PARTITION BY LIST(a, r) (
| 	PARTITION p1 VALUES IN (('1', 'x'), ('2', 'y z'))
| )
| DISTRIBUTED BY HASH(a) BUCKETS 2
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| CREATE TABLE default_lists (a INT NOT NULL)
| DUPLICATE KEY(a)
| PARTITION BY LIST(a) (PARTITION p1 VALUES IN ('1'), PARTITION other)
| DISTRIBUTED BY HASH(a) BUCKETS 2
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| CREATE TABLE open_range (d DATE NOT NULL, k INT NOT NULL)
| DUPLICATE KEY(d, k)
| PARTITION BY RANGE(d, k) (
| 	PARTITION p0 VALUES LESS THAN ('2025-01-01', '5'),
| 	PARTITION p1 VALUES LESS THAN (MAXVALUE, MAXVALUE)
| )
| DISTRIBUTED BY HASH(d) BUCKETS 2
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| CREATE TABLE commented_default (
| 	k INT NOT NULL,
| 	v VARCHAR(20) DEFAULT 'q"q' COMMENT 'a "default"',
| 	w VARCHAR(20) DEFAULT 'plain' COMMENT 'late',
| 	x VARCHAR(40) DEFAULT 'a" COMMENT "b',
| 	y VARCHAR(40) DEFAULT "it's \"q\"",
| 	z VARCHAR(40) DEFAULT 'back\\slash',
| 	b VARCHAR(40) DEFAULT 'it''s "b"',
| 	d VARCHAR(40) DEFAULT "it's ""d""",
| 	n VARCHAR(60) DEFAULT "one
| COMMENT 'Ann's table'
| two"
| )
| DUPLICATE KEY(k)
| COMMENT "Ann's table"
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
| CREATE VIEW commented_view (a COMMENT 'it''s "a" \\ key', b) COMMENT 'a "view"' AS SELECT k, concat(v, 'q''x\\y') FROM duplicate_keys;
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW partitioned_mv (d COMMENT 'the "day"', v)
| BUILD DEFERRED REFRESH AUTO ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00'
| DUPLICATE KEY(d)
| COMMENT 'REFRESH "nothing"'
| PARTITION BY (d)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES("replication_num" = "1")
| AS SELECT d, v FROM dynamic_partitions;
< ok 0 0
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
< result
< column "SCHEMA_NAME" "CHAR"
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
< column "TABLE_NAME" "CHAR"
< column "IFNULL(COLUMN_NAME, '')" "CHAR"
< column "ORDINAL_POSITION" "BIGINT"
< column "COLUMN_DEFAULT" "CHAR"
< column "IS_NULLABLE" "CHAR"
< column "COLUMN_TYPE" "CHAR"
< column "IFNULL(CHARACTER_SET_NAME, '')" "CHAR"
< column "IFNULL(COLLATION_NAME, '')" "CHAR"
< column "COLUMN_COMMENT" "CHAR"
< column "EXTRA" "CHAR"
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
| aa_union_view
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
| ab_cte_view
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
| af_function_view
: bytes
| k
: int64 1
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
| NO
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
| NO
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
| q
: int64 4
: null
: bytes
| NO
: bytes
| unknown
: bytes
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
: bytes
| 1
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
| auto_partitions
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
| auto_partitions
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
| today
: int64 5
: bytes
| CURRENT_DATE
: bytes
| YES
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
| column_shapes
: bytes
| empty
: int64 6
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
: int64 7
: bytes
| a\'b\\c"d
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
: int64 8
: null
: bytes
| YES
: bytes
| struct<int(11),array<string>>
: bytes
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
: int64 9
: null
: bytes
| YES
: bytes
| map<int(11),string>
: bytes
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
: int64 10
: bytes
| 1.5
: bytes
| YES
: bytes
| decimalv3(38, 9)
: bytes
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
: int64 11
: bytes
| 1
: bytes
| YES
: bytes
| largeint
: bytes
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
: int64 12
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
| body
: int64 13
: null
: bytes
| YES
: bytes
| string
: bytes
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
| doc
: int64 14
: null
: bytes
| YES
: bytes
| variant
: bytes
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
| ab"c''
| d
: bytes
|
< row
: bytes
| commented_default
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
| commented_default
: bytes
| v
: int64 2
: bytes
| q"q
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a "default"
: bytes
|
< row
: bytes
| commented_default
: bytes
| w
: int64 3
: bytes
| plain
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| late
: bytes
|
< row
: bytes
| commented_default
: bytes
| x
: int64 4
: bytes
| a" COMMENT "b
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| y
: int64 5
: bytes
| it's \"q\"
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| z
: int64 6
: bytes
| back\\slash
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| b
: int64 7
: bytes
| it''s "b"
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| d
: int64 8
: bytes
| it's ""d""
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| n
: int64 9
: bytes
| one
| COMMENT 'Ann's table'
| two
: bytes
| YES
: bytes
| varchar(60)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_view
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
| it''s "a" \ key
: bytes
|
< row
: bytes
| commented_view
: bytes
| b
: int64 2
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
| cyc_child
: bytes
| k
: int64 1
: null
: bytes
| NO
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
| NO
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
| default_lists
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
| identities
: bytes
| k
: int64 1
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
| identities
: bytes
| stamped
: int64 2
: bytes
| CURRENT_TIMESTAMP(3)
: bytes
| YES
: bytes
| datetime(3)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| identities
: bytes
| updated
: int64 3
: bytes
| CURRENT_TIMESTAMP
: bytes
| NO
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
| open_range
: bytes
| k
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
| the "day"
: bytes
|
< row
: bytes
| partitioned_mv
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
| select_mv_base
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
| select_mv_base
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
| sync_mv_base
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
| sync_mv_base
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
| SELECT Name FROM mv_infos("database"="omni_dump_roundtrip") ORDER BY Name
< result
< column "Name" "TEXT"
< row
: bytes
| a_child_mv
< row
: bytes
| partitioned_mv
< row
: bytes
| z_parent_mv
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
< column "TABLE_NAME" "CHAR"
< column "TABLE_TYPE" "CHAR"
< column "IFNULL(ENGINE, '')" "CHAR"
< column "IFNULL(TABLE_COLLATION, '')" "CHAR"
< column "IFNULL(TABLE_ROWS, 0)" "BIGINT"
< column "IFNULL(DATA_LENGTH, 0)" "BIGINT"
< column "IFNULL(INDEX_LENGTH, 0)" "BIGINT"
< column "IFNULL(DATA_FREE, 0)" "BIGINT"
< column "IFNULL(TABLE_COMMENT, '')" "CHAR"
< row
: bytes
| a_child_mv
: bytes
| BASE TABLE
: bytes
|
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| af_function_view
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| auto_partitions
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| it''s "a" \ table
< row
: bytes
| commented_default
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| Ann's table
< row
: bytes
| commented_view
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
| a "view"
< row
: bytes
| cyc_child
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| default_lists
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| identities
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| list_partitions
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| BASE TABLE
: bytes
|
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| REFRESH "nothing"
< row
: bytes
| select_mv_base
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| sync_mv_base
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| unique_keys
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| BASE TABLE
: bytes
|
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
> query
| SELECT SPECIFIC_NAME FROM information_schema.routines WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE = 'PROCEDURE' ORDER BY SPECIFIC_NAME
: string
| omni_dump_roundtrip
< result
< column "SPECIFIC_NAME" "CHAR"
< row
: bytes
| PROC_WITH_BODY
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int NOT NULL,
|   `s` int SUM NULL,
|   `m` int MAX NULL,
|   `r` varchar(10) REPLACE NULL
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_types`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int NOT NULL,
|   `h` hll HLL_UNION NOT NULL,
|   `b` bitmap BITMAP_UNION NOT NULL DEFAULT BITMAP_EMPTY,
|   `q` quantile_state QUANTILE_UNION NOT NULL,
|   `r` int REPLACE_IF_NOT_NULL NULL DEFAULT "1"
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`auto_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| auto_partitions
: bytes
| CREATE TABLE `auto_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| AUTO PARTITION BY RANGE (date_trunc(`d`, 'day'))
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`automatic_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`r`)
| AUTO PARTITION BY LIST (`r`)
| ()
| DISTRIBUTED BY HASH(`r`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int NOT NULL,
|   `r` varchar(10) NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`, `r`)
| (PARTITION p1 VALUES IN (("1", "x"),("2", "y z")))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_shapes`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int NOT NULL,
|   `quoted_null` varchar(50) NULL DEFAULT "NULL",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()",
|   `today` date NULL DEFAULT CURRENT_DATE,
|   `empty` varchar(50) NULL DEFAULT "",
|   `escaped` varchar(20) NULL DEFAULT "a\'b\\c"d",
|   `nested` struct<a:int,b:array<text>> NULL,
|   `pairs` map<int,text> NULL,
|   `amount` decimal(38,9) NULL DEFAULT "1.5",
|   `large` largeint NULL DEFAULT "1",
|   `flag` boolean NULL DEFAULT "true",
|   `body` text NULL,
|   `doc` variant NULL,
|   `order` int NULL COMMENT "ab\"c''
| d",
|   INDEX body_words (`body`) USING INVERTED PROPERTIES("lower_case" = "true", "parser" = "english", "support_phrase" = "true") COMMENT 'ic\"x''y'
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'it''s \"a\" \ table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "bloom_filter_columns" = "quoted_null",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`commented_default`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| commented_default
: bytes
| CREATE TABLE `commented_default` (
|   `k` int NOT NULL,
|   `v` varchar(20) NULL DEFAULT "q"q" COMMENT "a \"default\"",
|   `w` varchar(20) NULL DEFAULT "plain" COMMENT "late",
|   `x` varchar(40) NULL DEFAULT "a" COMMENT "b",
|   `y` varchar(40) NULL DEFAULT "it's \"q\"",
|   `z` varchar(40) NULL DEFAULT "back\\slash",
|   `b` varchar(40) NULL DEFAULT "it''s "b"",
|   `d` varchar(40) NULL DEFAULT "it's ""d""",
|   `n` varchar(60) NULL DEFAULT "one
| COMMENT 'Ann's table'
| two"
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'Ann's table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`default_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| default_lists
: bytes
| CREATE TABLE `default_lists` (
|   `a` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`)
| (PARTITION other,
| PARTITION p1 VALUES IN ("1"))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`duplicate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL,
|   `w` int AS ((`k` + 1)) NULL,
|   INDEX duplicate_keys_v (`v`) USING INVERTED
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'duplicate key table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 3
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`dynamic_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261231 VALUES [('2026-12-31'), ('2027-01-01')),
| PARTITION p20270101 VALUES [('2027-01-01'), ('2027-01-02')),
| PARTITION p20270102 VALUES [('2027-01-02'), ('2027-01-03')))
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.end" = "2",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.replication_allocation" = "tag.location.default: 1",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.create_history_partition" = "false",
| "dynamic_partition.history_partition_num" = "-1",
| "dynamic_partition.hot_partition_num" = "0",
| "dynamic_partition.reserved_history_periods" = "NULL",
| "dynamic_partition.storage_policy" = "",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`identities`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| identities
: bytes
| CREATE TABLE `identities` (
|   `k` bigint NOT NULL AUTO_INCREMENT(100),
|   `stamped` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
|   `updated` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`list_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| PARTITION BY LIST (`k`)
| (PARTITION p1 VALUES IN ("1","2"),
| PARTITION p2 VALUES IN ("3"))
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`materialized_view_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`open_range`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL,
|   `k` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`, `k`)
| PARTITION BY RANGE(`d`, `k`)
| (PARTITION p0 VALUES [('0000-01-01', "-2147483648"), ('2025-01-01', "5")),
| PARTITION p1 VALUES [('2025-01-01', "5"), (MAXVALUE, MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`select_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| CREATE TABLE `select_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`sync_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| CREATE TABLE `sync_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`unique_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int NOT NULL,
|   `v` int NULL,
|   `g` bigint NOT NULL AUTO_INCREMENT(1)
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`a_child_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`aa_union_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view` UNION ALL SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ab_cte_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view`
| (k)
|  AS WITH `c` AS (SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k` AS `k` FROM c;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ac_subquery_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view`
| (k)
|  AS SELECT (SELECT max(k) FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`af_function_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| af_function_view
: bytes
| CREATE VIEW `af_function_view`
| (k)
|  AS SELECT `omni_dump_roundtrip`.`alias_abs`(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`) AS `k` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`b_mv_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view`
| (k,s)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s` AS `s` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`commented_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| commented_view
: bytes
| CREATE VIEW `commented_view`
| (a comment 'it''s "a" \ key',b)
|  COMMENT 'a "view"' AS SELECT `internal`.`omni_dump_roundtrip`.`duplicate_keys`.`k` AS `a`, concat(`internal`.`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q''x\\y') AS `b` FROM `internal`.`omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_child`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`cyc_parent`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_parent`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent`
| (k)
|  AS WITH `cyc_child` AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k` AS `k` FROM cyc_child;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`z_parent_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view`
| (k,v)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v` AS `v` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`a_child_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW a_child_mv
| (k,s2)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`, sum(`internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s`) AS `s2` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv` GROUP BY `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`partitioned_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW partitioned_mv
| (d comment 'the "day"',v)
| BUILD DEFERRED REFRESH AUTO ON SCHEDULE EVERY 1 DAY STARTS "2030-01-01 00:00:00"
| DUPLICATE KEY(`d`)
| COMMENT 'REFRESH \"nothing\"'
| PARTITION BY (`d`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`d`, `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`v` FROM `internal`.`omni_dump_roundtrip`.`dynamic_partitions`
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`z_parent_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW z_parent_mv
| (k,s)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`, sum(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v`) AS `s` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base` GROUP BY `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`
> query
| SHOW CREATE PROCEDURE `omni_dump_roundtrip`.`PROC_WITH_BODY`
< result
< column "Procedure" "TEXT"
< column "Create Procedure" "TEXT"
< row
: bytes
| PROC_WITH_BODY
: bytes
| CREATE PROCEDURE proc_with_body(IN a INT) COMMENT 'doris procedure'
| BEGIN
| 	SET @first = a + 1;
| 	SET @second = @first * 2;
| END
> query
| DESC `omni_dump_roundtrip`.`aggregate_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| aggregate_keys
: bytes
| AGG_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| s
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| SUM
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| m
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| MAX
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| Yes
: bytes
| false
: null
: bytes
| REPLACE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`aggregate_types` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| aggregate_types
: bytes
| AGG_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| h
: bytes
| hll
: bytes
| hll
: bytes
| No
: bytes
| false
: bytes
|q "\x00"
: bytes
| HLL_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| b
: bytes
| bitmap
: bytes
| bitmap
: bytes
| No
: bytes
| false
: bytes
|q "\x00"
: bytes
| BITMAP_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| q
: bytes
| quantile_state
: bytes
| quantile_state
: bytes
| No
: bytes
| false
: null
: bytes
| QUANTILE_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: bytes
| 1
: bytes
| REPLACE_IF_NOT_NULL
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`auto_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| auto_partitions
: bytes
| DUP_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`automatic_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| automatic_lists
: bytes
| DUP_KEYS
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`column_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| column_lists
: bytes
| DUP_KEYS
: bytes
| a
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| No
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`column_shapes` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| column_shapes
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_null
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| NULL
: bytes
| NONE,BLOOM_FILTER
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_now
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_TIMESTAMP
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_call
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| uuid()
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| today
: bytes
| DATE
: bytes
| datev2
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_DATE
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| empty
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
|
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| escaped
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| a\'b\\c"d
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| nested
: bytes
| struct<a:int,b:array<text>>
: bytes
| struct<a:int,b:array<text>>
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| pairs
: bytes
| map<int,text>
: bytes
| map<int,text>
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| amount
: bytes
| DECIMAL(38, 9)
: bytes
| decimalv3(38,9)
: bytes
| Yes
: bytes
| false
: bytes
| 1.5
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| large
: bytes
| largeint
: bytes
| largeint
: bytes
| Yes
: bytes
| false
: bytes
| 1
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| flag
: bytes
| boolean
: bytes
| boolean
: bytes
| Yes
: bytes
| false
: bytes
| true
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| body
: bytes
| text
: bytes
| text
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| doc
: bytes
| variant
: bytes
| variant
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| order
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`commented_default` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| commented_default
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| q"q
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| w
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| plain
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| x
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| a" COMMENT "b
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| y
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it's \"q\"
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| z
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| back\\slash
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| b
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it''s "b"
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it's ""d""
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| n
: bytes
| varchar(60)
: bytes
| varchar(60)
: bytes
| Yes
: bytes
| false
: bytes
| one
| COMMENT 'Ann's table'
| two
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`default_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| default_lists
: bytes
| DUP_KEYS
: bytes
| a
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`duplicate_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| duplicate_keys
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| DATETIME
: bytes
| datetimev2(0)
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| w
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`dynamic_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| dynamic_partitions
: bytes
| UNIQUE_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`identities` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| identities
: bytes
| UNIQUE_KEYS
: bytes
| k
: bytes
| bigint
: bytes
| bigint
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| stamped
: bytes
| DATETIME(3)
: bytes
| datetimev2(3)
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_TIMESTAMP(3)
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| updated
: bytes
| DATETIME
: bytes
| datetimev2(0)
: bytes
| No
: bytes
| false
: bytes
| CURRENT_TIMESTAMP
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`list_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| list_partitions
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`materialized_view_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| materialized_view_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`open_range` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| open_range
: bytes
| DUP_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`select_mv_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| select
: bytes
| AGG_KEYS
: bytes
| mv_k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
| `k`
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| mva_MAX__`v`
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| MAX
: bytes
| true
: bytes
| `v`
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`sync_mv_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| smv_total
: bytes
| AGG_KEYS
: bytes
| mv_k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
| `k`
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| mva_SUM__CAST(`v` AS bigint)
: bytes
| bigint
: bytes
| bigint
: bytes
| Yes
: bytes
| false
: null
: bytes
| SUM
: bytes
| true
: bytes
| CAST(`v` AS bigint)
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`unique_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| unique_keys
: bytes
| UNIQUE_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| g
: bytes
| bigint
: bytes
| bigint
: bytes
| No
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| SHOW CREATE MATERIALIZED VIEW `select` ON `omni_dump_roundtrip`.`select_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| select
: bytes
| CREATE MATERIALIZED VIEW `select` AS SELECT k, max(v) AS m FROM select_mv_base GROUP BY k;
> query
| SHOW CREATE MATERIALIZED VIEW `smv_total` ON `omni_dump_roundtrip`.`sync_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| smv_total
: bytes
| CREATE MATERIALIZED VIEW `smv_total` AS SELECT k, sum(v) AS s FROM sync_mv_base GROUP BY k;
> query
| SHOW FULL FUNCTIONS FROM `omni_dump_roundtrip`
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
< row
: bytes
| alias_abs(int)
: bytes
| VARCHAR
: bytes
| Alias
: bytes
| NULL
: bytes
| {"parameter":"a","origin_function":"abs(`a`)"}
> query
| SHOW CREATE FUNCTION alias_abs(int)
< result
< column "Function Signature" "CHAR"
< column "Create Function" "CHAR"
< row
: bytes
| alias_abs(int)
: bytes
| CREATE ALIAS FUNCTION alias_abs(int) WITH PARAMETER(a) AS abs(`a`);
> query
| SHOW GLOBAL FULL FUNCTIONS
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
< result
< column "SCHEMA_NAME" "CHAR"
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
< column "TABLE_NAME" "CHAR"
< column "IFNULL(COLUMN_NAME, '')" "CHAR"
< column "ORDINAL_POSITION" "BIGINT"
< column "COLUMN_DEFAULT" "CHAR"
< column "IS_NULLABLE" "CHAR"
< column "COLUMN_TYPE" "CHAR"
< column "IFNULL(CHARACTER_SET_NAME, '')" "CHAR"
< column "IFNULL(COLLATION_NAME, '')" "CHAR"
< column "COLUMN_COMMENT" "CHAR"
< column "EXTRA" "CHAR"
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
| aa_union_view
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
| ab_cte_view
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
| af_function_view
: bytes
| k
: int64 1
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
| NO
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
| NO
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
| q
: int64 4
: null
: bytes
| NO
: bytes
| unknown
: bytes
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
: bytes
| 1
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
| auto_partitions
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
| auto_partitions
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
| today
: int64 5
: bytes
| CURRENT_DATE
: bytes
| YES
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
| column_shapes
: bytes
| empty
: int64 6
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
: int64 7
: bytes
| a\'b\\c"d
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
: int64 8
: null
: bytes
| YES
: bytes
| struct<int(11),array<string>>
: bytes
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
: int64 9
: null
: bytes
| YES
: bytes
| map<int(11),string>
: bytes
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
: int64 10
: bytes
| 1.5
: bytes
| YES
: bytes
| decimalv3(38, 9)
: bytes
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
: int64 11
: bytes
| 1
: bytes
| YES
: bytes
| largeint
: bytes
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
: int64 12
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
| body
: int64 13
: null
: bytes
| YES
: bytes
| string
: bytes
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
| doc
: int64 14
: null
: bytes
| YES
: bytes
| variant
: bytes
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
| ab"c''
| d
: bytes
|
< row
: bytes
| commented_default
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
| commented_default
: bytes
| v
: int64 2
: bytes
| q"q
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a "default"
: bytes
|
< row
: bytes
| commented_default
: bytes
| w
: int64 3
: bytes
| plain
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| late
: bytes
|
< row
: bytes
| commented_default
: bytes
| x
: int64 4
: bytes
| a" COMMENT "b
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| y
: int64 5
: bytes
| it's \"q\"
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| z
: int64 6
: bytes
| back\\slash
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| b
: int64 7
: bytes
| it''s "b"
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| d
: int64 8
: bytes
| it's ""d""
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| n
: int64 9
: bytes
| one
| COMMENT 'Ann's table'
| two
: bytes
| YES
: bytes
| varchar(60)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_view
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
| it''s "a" \ key
: bytes
|
< row
: bytes
| commented_view
: bytes
| b
: int64 2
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
| cyc_child
: bytes
| k
: int64 1
: null
: bytes
| NO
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
| NO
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
| default_lists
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
| identities
: bytes
| k
: int64 1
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
| identities
: bytes
| stamped
: int64 2
: bytes
| CURRENT_TIMESTAMP(3)
: bytes
| YES
: bytes
| datetime(3)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| identities
: bytes
| updated
: int64 3
: bytes
| CURRENT_TIMESTAMP
: bytes
| NO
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
| open_range
: bytes
| k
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
| the "day"
: bytes
|
< row
: bytes
| partitioned_mv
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
| select_mv_base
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
| select_mv_base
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
| sync_mv_base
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
| sync_mv_base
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
| SELECT Name FROM mv_infos("database"="omni_dump_roundtrip") ORDER BY Name
< result
< column "Name" "TEXT"
< row
: bytes
| a_child_mv
< row
: bytes
| partitioned_mv
< row
: bytes
| z_parent_mv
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
< column "TABLE_NAME" "CHAR"
< column "TABLE_TYPE" "CHAR"
< column "IFNULL(ENGINE, '')" "CHAR"
< column "IFNULL(TABLE_COLLATION, '')" "CHAR"
< column "IFNULL(TABLE_ROWS, 0)" "BIGINT"
< column "IFNULL(DATA_LENGTH, 0)" "BIGINT"
< column "IFNULL(INDEX_LENGTH, 0)" "BIGINT"
< column "IFNULL(DATA_FREE, 0)" "BIGINT"
< column "IFNULL(TABLE_COMMENT, '')" "CHAR"
< row
: bytes
| a_child_mv
: bytes
| BASE TABLE
: bytes
|
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| af_function_view
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| auto_partitions
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| it''s "a" \ table
< row
: bytes
| commented_default
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| Ann's table
< row
: bytes
| commented_view
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
| a "view"
< row
: bytes
| cyc_child
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| default_lists
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| identities
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| list_partitions
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| BASE TABLE
: bytes
|
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| REFRESH "nothing"
< row
: bytes
| select_mv_base
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| sync_mv_base
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| unique_keys
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| BASE TABLE
: bytes
|
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
> query
| SELECT SPECIFIC_NAME FROM information_schema.routines WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE = 'PROCEDURE' ORDER BY SPECIFIC_NAME
: string
| omni_dump_roundtrip
< result
< column "SPECIFIC_NAME" "CHAR"
< row
: bytes
| PROC_WITH_BODY
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int NOT NULL,
|   `s` int SUM NULL,
|   `m` int MAX NULL,
|   `r` varchar(10) REPLACE NULL
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_types`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int NOT NULL,
|   `h` hll HLL_UNION NOT NULL,
|   `b` bitmap BITMAP_UNION NOT NULL DEFAULT BITMAP_EMPTY,
|   `q` quantile_state QUANTILE_UNION NOT NULL,
|   `r` int REPLACE_IF_NOT_NULL NULL DEFAULT "1"
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`auto_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| auto_partitions
: bytes
| CREATE TABLE `auto_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| AUTO PARTITION BY RANGE (date_trunc(`d`, 'day'))
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`automatic_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`r`)
| AUTO PARTITION BY LIST (`r`)
| ()
| DISTRIBUTED BY HASH(`r`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int NOT NULL,
|   `r` varchar(10) NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`, `r`)
| (PARTITION p1 VALUES IN (("1", "x"),("2", "y z")))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_shapes`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int NOT NULL,
|   `quoted_null` varchar(50) NULL DEFAULT "NULL",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()",
|   `today` date NULL DEFAULT CURRENT_DATE,
|   `empty` varchar(50) NULL DEFAULT "",
|   `escaped` varchar(20) NULL DEFAULT "a\'b\\c"d",
|   `nested` struct<a:int,b:array<text>> NULL,
|   `pairs` map<int,text> NULL,
|   `amount` decimal(38,9) NULL DEFAULT "1.5",
|   `large` largeint NULL DEFAULT "1",
|   `flag` boolean NULL DEFAULT "true",
|   `body` text NULL,
|   `doc` variant NULL,
|   `order` int NULL COMMENT "ab\"c''
| d",
|   INDEX body_words (`body`) USING INVERTED PROPERTIES("lower_case" = "true", "parser" = "english", "support_phrase" = "true") COMMENT 'ic\"x''y'
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'it''s \"a\" \ table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "bloom_filter_columns" = "quoted_null",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`commented_default`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| commented_default
: bytes
| CREATE TABLE `commented_default` (
|   `k` int NOT NULL,
|   `v` varchar(20) NULL DEFAULT "q"q" COMMENT "a \"default\"",
|   `w` varchar(20) NULL DEFAULT "plain" COMMENT "late",
|   `x` varchar(40) NULL DEFAULT "a" COMMENT "b",
|   `y` varchar(40) NULL DEFAULT "it's \"q\"",
|   `z` varchar(40) NULL DEFAULT "back\\slash",
|   `b` varchar(40) NULL DEFAULT "it''s "b"",
|   `d` varchar(40) NULL DEFAULT "it's ""d""",
|   `n` varchar(60) NULL DEFAULT "one
| COMMENT 'Ann's table'
| two"
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'Ann's table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`default_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| default_lists
: bytes
| CREATE TABLE `default_lists` (
|   `a` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`)
| (PARTITION other,
| PARTITION p1 VALUES IN ("1"))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`duplicate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL,
|   `w` int AS ((`k` + 1)) NULL,
|   INDEX duplicate_keys_v (`v`) USING INVERTED
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'duplicate key table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 3
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`dynamic_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261231 VALUES [('2026-12-31'), ('2027-01-01')),
| PARTITION p20270101 VALUES [('2027-01-01'), ('2027-01-02')),
| PARTITION p20270102 VALUES [('2027-01-02'), ('2027-01-03')))
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.end" = "2",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.replication_allocation" = "tag.location.default: 1",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.create_history_partition" = "false",
| "dynamic_partition.history_partition_num" = "-1",
| "dynamic_partition.hot_partition_num" = "0",
| "dynamic_partition.reserved_history_periods" = "NULL",
| "dynamic_partition.storage_policy" = "",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`identities`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| identities
: bytes
| CREATE TABLE `identities` (
|   `k` bigint NOT NULL AUTO_INCREMENT(100),
|   `stamped` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
|   `updated` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`list_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| PARTITION BY LIST (`k`)
| (PARTITION p1 VALUES IN ("1","2"),
| PARTITION p2 VALUES IN ("3"))
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`materialized_view_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`open_range`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL,
|   `k` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`, `k`)
| PARTITION BY RANGE(`d`, `k`)
| (PARTITION p0 VALUES [('0000-01-01', "-2147483648"), ('2025-01-01', "5")),
| PARTITION p1 VALUES [('2025-01-01', "5"), (MAXVALUE, MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`select_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| CREATE TABLE `select_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`sync_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| CREATE TABLE `sync_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`unique_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int NOT NULL,
|   `v` int NULL,
|   `g` bigint NOT NULL AUTO_INCREMENT(1)
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`a_child_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`aa_union_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view` UNION ALL SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ab_cte_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view`
| (k)
|  AS WITH `c` AS (SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k` AS `k` FROM c;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ac_subquery_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view`
| (k)
|  AS SELECT (SELECT max(k) FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`af_function_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| af_function_view
: bytes
| CREATE VIEW `af_function_view`
| (k)
|  AS SELECT `omni_dump_roundtrip`.`alias_abs`(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`) AS `k` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`b_mv_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view`
| (k,s)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s` AS `s` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`commented_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| commented_view
: bytes
| CREATE VIEW `commented_view`
| (a comment 'it''s "a" \ key',b)
|  COMMENT 'a "view"' AS SELECT `internal`.`omni_dump_roundtrip`.`duplicate_keys`.`k` AS `a`, concat(`internal`.`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q''x\\y') AS `b` FROM `internal`.`omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_child`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`cyc_parent`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_parent`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent`
| (k)
|  AS WITH `cyc_child` AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k` AS `k` FROM cyc_child;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`z_parent_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view`
| (k,v)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v` AS `v` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`a_child_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW a_child_mv
| (k,s2)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`, sum(`internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s`) AS `s2` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv` GROUP BY `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`partitioned_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW partitioned_mv
| (d comment 'the "day"',v)
| BUILD DEFERRED REFRESH AUTO ON SCHEDULE EVERY 1 DAY STARTS "2030-01-01 00:00:00"
| DUPLICATE KEY(`d`)
| COMMENT 'REFRESH \"nothing\"'
| PARTITION BY (`d`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`d`, `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`v` FROM `internal`.`omni_dump_roundtrip`.`dynamic_partitions`
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`z_parent_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW z_parent_mv
| (k,s)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`, sum(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v`) AS `s` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base` GROUP BY `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`
> query
| SHOW CREATE PROCEDURE `omni_dump_roundtrip`.`PROC_WITH_BODY`
< result
< column "Procedure" "TEXT"
< column "Create Procedure" "TEXT"
< row
: bytes
| PROC_WITH_BODY
: bytes
| CREATE PROCEDURE proc_with_body(IN a INT) COMMENT 'doris procedure'
| BEGIN
| 	SET @first = a + 1;
| 	SET @second = @first * 2;
| END
> query
| DESC `omni_dump_roundtrip`.`aggregate_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| aggregate_keys
: bytes
| AGG_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| s
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| SUM
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| m
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| MAX
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| Yes
: bytes
| false
: null
: bytes
| REPLACE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`aggregate_types` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| aggregate_types
: bytes
| AGG_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| h
: bytes
| hll
: bytes
| hll
: bytes
| No
: bytes
| false
: bytes
|q "\x00"
: bytes
| HLL_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| b
: bytes
| bitmap
: bytes
| bitmap
: bytes
| No
: bytes
| false
: bytes
|q "\x00"
: bytes
| BITMAP_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| q
: bytes
| quantile_state
: bytes
| quantile_state
: bytes
| No
: bytes
| false
: null
: bytes
| QUANTILE_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: bytes
| 1
: bytes
| REPLACE_IF_NOT_NULL
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`auto_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| auto_partitions
: bytes
| DUP_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`automatic_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| automatic_lists
: bytes
| DUP_KEYS
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`column_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| column_lists
: bytes
| DUP_KEYS
: bytes
| a
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| No
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`column_shapes` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| column_shapes
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_null
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| NULL
: bytes
| NONE,BLOOM_FILTER
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_now
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_TIMESTAMP
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_call
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| uuid()
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| today
: bytes
| DATE
: bytes
| datev2
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_DATE
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| empty
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
|
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| escaped
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| a\'b\\c"d
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| nested
: bytes
| struct<a:int,b:array<text>>
: bytes
| struct<a:int,b:array<text>>
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| pairs
: bytes
| map<int,text>
: bytes
| map<int,text>
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| amount
: bytes
| DECIMAL(38, 9)
: bytes
| decimalv3(38,9)
: bytes
| Yes
: bytes
| false
: bytes
| 1.5
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| large
: bytes
| largeint
: bytes
| largeint
: bytes
| Yes
: bytes
| false
: bytes
| 1
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| flag
: bytes
| boolean
: bytes
| boolean
: bytes
| Yes
: bytes
| false
: bytes
| true
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| body
: bytes
| text
: bytes
| text
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| doc
: bytes
| variant
: bytes
| variant
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| order
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`commented_default` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| commented_default
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| q"q
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| w
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| plain
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| x
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| a" COMMENT "b
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| y
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it's \"q\"
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| z
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| back\\slash
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| b
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it''s "b"
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it's ""d""
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| n
: bytes
| varchar(60)
: bytes
| varchar(60)
: bytes
| Yes
: bytes
| false
: bytes
| one
| COMMENT 'Ann's table'
| two
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`default_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| default_lists
: bytes
| DUP_KEYS
: bytes
| a
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`duplicate_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| duplicate_keys
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| DATETIME
: bytes
| datetimev2(0)
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| w
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`dynamic_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| dynamic_partitions
: bytes
| UNIQUE_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`identities` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| identities
: bytes
| UNIQUE_KEYS
: bytes
| k
: bytes
| bigint
: bytes
| bigint
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| stamped
: bytes
| DATETIME(3)
: bytes
| datetimev2(3)
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_TIMESTAMP(3)
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| updated
: bytes
| DATETIME
: bytes
| datetimev2(0)
: bytes
| No
: bytes
| false
: bytes
| CURRENT_TIMESTAMP
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`list_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| list_partitions
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`materialized_view_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| materialized_view_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`open_range` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| open_range
: bytes
| DUP_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`select_mv_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| select
: bytes
| AGG_KEYS
: bytes
| mv_k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
| `k`
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| mva_MAX__`v`
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| MAX
: bytes
| true
: bytes
| `v`
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`sync_mv_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| smv_total
: bytes
| AGG_KEYS
: bytes
| mv_k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
| `k`
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| mva_SUM__CAST(`v` AS bigint)
: bytes
| bigint
: bytes
| bigint
: bytes
| Yes
: bytes
| false
: null
: bytes
| SUM
: bytes
| true
: bytes
| CAST(`v` AS bigint)
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`unique_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| unique_keys
: bytes
| UNIQUE_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| g
: bytes
| bigint
: bytes
| bigint
: bytes
| No
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| SHOW CREATE MATERIALIZED VIEW `select` ON `omni_dump_roundtrip`.`select_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| select
: bytes
| CREATE MATERIALIZED VIEW `select` AS SELECT k, max(v) AS m FROM select_mv_base GROUP BY k;
> query
| SHOW CREATE MATERIALIZED VIEW `smv_total` ON `omni_dump_roundtrip`.`sync_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| smv_total
: bytes
| CREATE MATERIALIZED VIEW `smv_total` AS SELECT k, sum(v) AS s FROM sync_mv_base GROUP BY k;
> query
| SHOW FULL FUNCTIONS FROM `omni_dump_roundtrip`
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
< row
: bytes
| alias_abs(int)
: bytes
| VARCHAR
: bytes
| Alias
: bytes
| NULL
: bytes
| {"parameter":"a","origin_function":"abs(`a`)"}
> query
| SHOW CREATE FUNCTION alias_abs(int)
< result
< column "Function Signature" "CHAR"
< column "Create Function" "CHAR"
< row
: bytes
| alias_abs(int)
: bytes
| CREATE ALIAS FUNCTION alias_abs(int) WITH PARAMETER(a) AS abs(`a`);
> query
| SHOW GLOBAL FULL FUNCTIONS
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
> query
| SHOW CREATE TABLE `aggregate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int NOT NULL,
|   `s` int SUM NULL,
|   `m` int MAX NULL,
|   `r` varchar(10) REPLACE NULL
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `aggregate_types`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int NOT NULL,
|   `h` hll HLL_UNION NOT NULL,
|   `b` bitmap BITMAP_UNION NOT NULL DEFAULT BITMAP_EMPTY,
|   `q` quantile_state QUANTILE_UNION NOT NULL,
|   `r` int REPLACE_IF_NOT_NULL NULL DEFAULT "1"
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `auto_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| auto_partitions
: bytes
| CREATE TABLE `auto_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| AUTO PARTITION BY RANGE (date_trunc(`d`, 'day'))
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `automatic_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`r`)
| AUTO PARTITION BY LIST (`r`)
| ()
| DISTRIBUTED BY HASH(`r`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `column_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int NOT NULL,
|   `r` varchar(10) NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`, `r`)
| (PARTITION p1 VALUES IN (("1", "x"),("2", "y z")))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `column_shapes`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int NOT NULL,
|   `quoted_null` varchar(50) NULL DEFAULT "NULL",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()",
|   `today` date NULL DEFAULT CURRENT_DATE,
|   `empty` varchar(50) NULL DEFAULT "",
|   `escaped` varchar(20) NULL DEFAULT "a\'b\\c"d",
|   `nested` struct<a:int,b:array<text>> NULL,
|   `pairs` map<int,text> NULL,
|   `amount` decimal(38,9) NULL DEFAULT "1.5",
|   `large` largeint NULL DEFAULT "1",
|   `flag` boolean NULL DEFAULT "true",
|   `body` text NULL,
|   `doc` variant NULL,
|   `order` int NULL COMMENT "ab\"c''
| d",
|   INDEX body_words (`body`) USING INVERTED PROPERTIES("lower_case" = "true", "parser" = "english", "support_phrase" = "true") COMMENT 'ic\"x''y'
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'it''s \"a\" \ table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "bloom_filter_columns" = "quoted_null",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `commented_default`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| commented_default
: bytes
| CREATE TABLE `commented_default` (
|   `k` int NOT NULL,
|   `v` varchar(20) NULL DEFAULT "q"q" COMMENT "a \"default\"",
|   `w` varchar(20) NULL DEFAULT "plain" COMMENT "late",
|   `x` varchar(40) NULL DEFAULT "a" COMMENT "b",
|   `y` varchar(40) NULL DEFAULT "it's \"q\"",
|   `z` varchar(40) NULL DEFAULT "back\\slash",
|   `b` varchar(40) NULL DEFAULT "it''s "b"",
|   `d` varchar(40) NULL DEFAULT "it's ""d""",
|   `n` varchar(60) NULL DEFAULT "one
| COMMENT 'Ann's table'
| two"
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'Ann's table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `default_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| default_lists
: bytes
| CREATE TABLE `default_lists` (
|   `a` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`)
| (PARTITION other,
| PARTITION p1 VALUES IN ("1"))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `duplicate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL,
|   `w` int AS ((`k` + 1)) NULL,
|   INDEX duplicate_keys_v (`v`) USING INVERTED
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'duplicate key table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 3
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `dynamic_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261231 VALUES [('2026-12-31'), ('2027-01-01')),
| PARTITION p20270101 VALUES [('2027-01-01'), ('2027-01-02')),
| PARTITION p20270102 VALUES [('2027-01-02'), ('2027-01-03')))
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.end" = "2",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.replication_allocation" = "tag.location.default: 1",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.create_history_partition" = "false",
| "dynamic_partition.history_partition_num" = "-1",
| "dynamic_partition.hot_partition_num" = "0",
| "dynamic_partition.reserved_history_periods" = "NULL",
| "dynamic_partition.storage_policy" = "",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `identities`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| identities
: bytes
| CREATE TABLE `identities` (
|   `k` bigint NOT NULL AUTO_INCREMENT(100),
|   `stamped` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
|   `updated` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `list_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| PARTITION BY LIST (`k`)
| (PARTITION p1 VALUES IN ("1","2"),
| PARTITION p2 VALUES IN ("3"))
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `materialized_view_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `open_range`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL,
|   `k` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`, `k`)
| PARTITION BY RANGE(`d`, `k`)
| (PARTITION p0 VALUES [('0000-01-01', "-2147483648"), ('2025-01-01', "5")),
| PARTITION p1 VALUES [('2025-01-01', "5"), (MAXVALUE, MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `select_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| CREATE TABLE `select_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE MATERIALIZED VIEW `select` ON `select_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| select
: bytes
| CREATE MATERIALIZED VIEW `select` AS SELECT k, max(v) AS m FROM select_mv_base GROUP BY k;
> query
| SHOW CREATE TABLE `sync_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| CREATE TABLE `sync_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE MATERIALIZED VIEW `smv_total` ON `sync_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| smv_total
: bytes
| CREATE MATERIALIZED VIEW `smv_total` AS SELECT k, sum(v) AS s FROM sync_mv_base GROUP BY k;
> query
| SHOW CREATE TABLE `unique_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int NOT NULL,
|   `v` int NULL,
|   `g` bigint NOT NULL AUTO_INCREMENT(1)
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE VIEW `a_child_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `aa_union_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view` UNION ALL SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `ab_cte_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view`
| (k)
|  AS WITH `c` AS (SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k` AS `k` FROM c;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `ac_subquery_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view`
| (k)
|  AS SELECT (SELECT max(k) FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `af_function_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| af_function_view
: bytes
| CREATE VIEW `af_function_view`
| (k)
|  AS SELECT `omni_dump_roundtrip`.`alias_abs`(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`) AS `k` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `b_mv_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view`
| (k,s)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s` AS `s` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `commented_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| commented_view
: bytes
| CREATE VIEW `commented_view`
| (a comment 'it''s "a" \ key',b)
|  COMMENT 'a "view"' AS SELECT `internal`.`omni_dump_roundtrip`.`duplicate_keys`.`k` AS `a`, concat(`internal`.`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q''x\\y') AS `b` FROM `internal`.`omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `cyc_child`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`cyc_parent`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `cyc_parent`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent`
| (k)
|  AS WITH `cyc_child` AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k` AS `k` FROM cyc_child;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `z_parent_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view`
| (k,v)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v` AS `v` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE MATERIALIZED VIEW `a_child_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW a_child_mv
| (k,s2)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`, sum(`internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s`) AS `s2` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv` GROUP BY `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`
> query
| SHOW CREATE MATERIALIZED VIEW `partitioned_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW partitioned_mv
| (d comment 'the "day"',v)
| BUILD DEFERRED REFRESH AUTO ON SCHEDULE EVERY 1 DAY STARTS "2030-01-01 00:00:00"
| DUPLICATE KEY(`d`)
| COMMENT 'REFRESH \"nothing\"'
| PARTITION BY (`d`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`d`, `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`v` FROM `internal`.`omni_dump_roundtrip`.`dynamic_partitions`
> query
| SHOW CREATE MATERIALIZED VIEW `z_parent_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW z_parent_mv
| (k,s)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`, sum(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v`) AS `s` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base` GROUP BY `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`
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
|   `k` int NOT NULL,
|   `s` int SUM NULL,
|   `m` int MAX NULL,
|   `r` varchar(10) REPLACE NULL
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `aggregate_types`
| --
| CREATE TABLE `aggregate_types` (
|   `k` int NOT NULL,
|   `h` hll HLL_UNION NOT NULL,
|   `b` bitmap BITMAP_UNION NOT NULL DEFAULT BITMAP_EMPTY,
|   `q` quantile_state QUANTILE_UNION NOT NULL,
|   `r` int REPLACE_IF_NOT_NULL NULL DEFAULT "1"
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `auto_partitions`
| --
| CREATE TABLE `auto_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| AUTO PARTITION BY RANGE (date_trunc(`d`, 'day')) ()
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `automatic_lists`
| --
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`r`)
| AUTO PARTITION BY LIST (`r`) ()
| DISTRIBUTED BY HASH(`r`) BUCKETS 1
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `column_lists`
| --
| CREATE TABLE `column_lists` (
|   `a` int NOT NULL,
|   `r` varchar(10) NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`, `r`) (
|   PARTITION `p1` VALUES IN (("1", "x"),("2", "y z"))
| )
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `column_shapes`
| --
| CREATE TABLE `column_shapes` (
|   `k` int NOT NULL,
|   `quoted_null` varchar(50) NULL DEFAULT "NULL",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()",
|   `today` date NULL DEFAULT CURRENT_DATE,
|   `empty` varchar(50) NULL DEFAULT "",
|   `escaped` varchar(20) NULL DEFAULT 'a\'b\\c"d',
|   `nested` struct<a:int,b:array<text>> NULL,
|   `pairs` map<int,text> NULL,
|   `amount` decimal(38,9) NULL DEFAULT "1.5",
|   `large` largeint NULL DEFAULT "1",
|   `flag` boolean NULL DEFAULT "true",
|   `body` text NULL,
|   `doc` variant NULL,
|   `order` int NULL COMMENT "ab\"c''
| d",
|   INDEX `body_words` (`body`) USING INVERTED PROPERTIES("lower_case" = "true", "parser" = "english", "support_phrase" = "true") COMMENT "ic\"x''y"
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT "it''s \"a\" \\ table"
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "bloom_filter_columns" = "quoted_null",
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `commented_default`
| --
| CREATE TABLE `commented_default` (
|   `k` int NOT NULL,
|   `v` varchar(20) NULL DEFAULT 'q"q' COMMENT "a \"default\"",
|   `w` varchar(20) NULL DEFAULT "plain" COMMENT "late",
|   `x` varchar(40) NULL DEFAULT 'a" COMMENT "b',
|   `y` varchar(40) NULL DEFAULT "it's \"q\"",
|   `z` varchar(40) NULL DEFAULT "back\\slash",
|   `b` varchar(40) NULL DEFAULT 'it''s "b"',
|   `d` varchar(40) NULL DEFAULT "it's ""d""",
|   `n` varchar(60) NULL DEFAULT "one
| COMMENT 'Ann's table'
| two"
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT "Ann's table"
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `default_lists`
| --
| CREATE TABLE `default_lists` (
|   `a` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`) (
|   PARTITION `other`,
|   PARTITION `p1` VALUES IN ("1")
| )
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `duplicate_keys`
| --
| CREATE TABLE `duplicate_keys` (
|   `k` int NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL,
|   `w` int AS ((`k` + 1)) NULL,
|   INDEX `duplicate_keys_v` (`v`) USING INVERTED
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT "duplicate key table"
| DISTRIBUTED BY HASH(`k`) BUCKETS 3
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `dynamic_partitions`
| --
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`) (
|   PARTITION `p20261231` VALUES [('2026-12-31'), ('2027-01-01')),
|   PARTITION `p20270101` VALUES [('2027-01-01'), ('2027-01-02')),
|   PARTITION `p20270102` VALUES [('2027-01-02'), ('2027-01-03'))
| )
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "dynamic_partition.buckets" = "2",
|   "dynamic_partition.create_history_partition" = "false",
|   "dynamic_partition.enable" = "true",
|   "dynamic_partition.end" = "2",
|   "dynamic_partition.history_partition_num" = "-1",
|   "dynamic_partition.hot_partition_num" = "0",
|   "dynamic_partition.prefix" = "p",
|   "dynamic_partition.replication_allocation" = "tag.location.default: 1",
|   "dynamic_partition.reserved_history_periods" = "NULL",
|   "dynamic_partition.start" = "-2",
|   "dynamic_partition.storage_policy" = "",
|   "dynamic_partition.time_unit" = "DAY",
|   "dynamic_partition.time_zone" = "Etc/UTC",
|   "enable_mow_light_delete" = "false",
|   "enable_single_replica_compaction" = "false",
|   "enable_unique_key_merge_on_write" = "true",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `identities`
| --
| CREATE TABLE `identities` (
|   `k` bigint NOT NULL AUTO_INCREMENT(100),
|   `stamped` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
|   `updated` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_mow_light_delete" = "false",
|   "enable_single_replica_compaction" = "false",
|   "enable_unique_key_merge_on_write" = "true",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `list_partitions`
| --
| CREATE TABLE `list_partitions` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| PARTITION BY LIST (`k`) (
|   PARTITION `p1` VALUES IN ("1","2"),
|   PARTITION `p2` VALUES IN ("3")
| )
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `materialized_view_base`
| --
| CREATE TABLE `materialized_view_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `open_range`
| --
| CREATE TABLE `open_range` (
|   `d` date NOT NULL,
|   `k` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`, `k`)
| PARTITION BY RANGE(`d`, `k`) (
|   PARTITION `p0` VALUES [('0000-01-01', "-2147483648"), ('2025-01-01', "5")),
|   PARTITION `p1` VALUES [('2025-01-01', "5"), (MAXVALUE, MAXVALUE))
| )
| DISTRIBUTED BY HASH(`d`) BUCKETS 2
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `select_mv_base`
| --
| CREATE TABLE `select_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `sync_mv_base`
| --
| CREATE TABLE `sync_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| --
| -- Table structure for `unique_keys`
| --
| CREATE TABLE `unique_keys` (
|   `k` int NOT NULL,
|   `v` int NULL,
|   `g` bigint NOT NULL AUTO_INCREMENT(1)
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_mow_light_delete" = "false",
|   "enable_single_replica_compaction" = "false",
|   "enable_unique_key_merge_on_write" = "true",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| );
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW `select` AS SELECT k, max(v) AS m FROM select_mv_base GROUP BY k;
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW `smv_total` AS SELECT k, sum(v) AS s FROM sync_mv_base GROUP BY k;
< ok 0 0
> exec
| --
| -- Function structure for alias_abs(int)
| --
| CREATE ALIAS FUNCTION alias_abs(int) WITH PARAMETER(a) AS abs(`a`);
< ok 0 0
> exec
| --
| -- View structure for `af_function_view`
| --
| CREATE VIEW `af_function_view` (`k`)
| AS SELECT `omni_dump_roundtrip`.`alias_abs`(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`) AS `k` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
< ok 0 0
> exec
| --
| -- View structure for `commented_view`
| --
| CREATE VIEW `commented_view` (`a` COMMENT "it''s \"a\" \\ key", `b`)
| COMMENT "a \"view\""
| AS SELECT `internal`.`omni_dump_roundtrip`.`duplicate_keys`.`k` AS `a`, concat(`internal`.`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q''x\\y') AS `b` FROM `internal`.`omni_dump_roundtrip`.`duplicate_keys`;
< ok 0 0
> exec
| --
| -- View structure for `cyc_parent`
| --
| CREATE VIEW `cyc_parent` (`k`)
| AS WITH `cyc_child` AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k` AS `k` FROM cyc_child;
< ok 0 0
> exec
| --
| -- Materialized view structure for `partitioned_mv`
| --
| CREATE MATERIALIZED VIEW `partitioned_mv` (`d` COMMENT "the \"day\"", `v`)
| BUILD DEFERRED REFRESH AUTO ON SCHEDULE EVERY 1 DAY STARTS "2030-01-01 00:00:00"
| DUPLICATE KEY(`d`)
| COMMENT "REFRESH \"nothing\""
| PARTITION BY (`d`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`d`, `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`v` FROM `internal`.`omni_dump_roundtrip`.`dynamic_partitions`;
< ok 0 0
> exec
| --
| -- Materialized view structure for `z_parent_mv`
| --
| CREATE MATERIALIZED VIEW `z_parent_mv` (`k`, `s`)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`, sum(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v`) AS `s` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base` GROUP BY `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`;
< ok 0 0
> exec
| --
| -- View structure for `z_parent_view`
| --
| CREATE VIEW `z_parent_view` (`k`, `v`)
| AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v` AS `v` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
< ok 0 0
> exec
| --
| -- Materialized view structure for `a_child_mv`
| --
| CREATE MATERIALIZED VIEW `a_child_mv` (`k`, `s2`)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
|   "disable_auto_compaction" = "false",
|   "enable_single_replica_compaction" = "false",
|   "group_commit_data_bytes" = "134217728",
|   "group_commit_interval_ms" = "10000",
|   "inverted_index_storage_format" = "V2",
|   "is_being_synced" = "false",
|   "light_schema_change" = "true",
|   "min_load_replica_num" = "-1",
|   "replication_allocation" = "tag.location.default: 1",
|   "storage_format" = "V2",
|   "storage_medium" = "hdd"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`, sum(`internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s`) AS `s2` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv` GROUP BY `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`;
< ok 0 0
> exec
| --
| -- View structure for `a_child_view`
| --
| CREATE VIEW `a_child_view` (`k`)
| AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
< ok 0 0
> exec
| --
| -- View structure for `aa_union_view`
| --
| CREATE VIEW `aa_union_view` (`k`)
| AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view` UNION ALL SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
< ok 0 0
> exec
| --
| -- View structure for `ab_cte_view`
| --
| CREATE VIEW `ab_cte_view` (`k`)
| AS WITH `c` AS (SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k` AS `k` FROM c;
< ok 0 0
> exec
| --
| -- View structure for `ac_subquery_view`
| --
| CREATE VIEW `ac_subquery_view` (`k`)
| AS SELECT (SELECT max(k) FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) AS `k`;
< ok 0 0
> exec
| --
| -- View structure for `b_mv_view`
| --
| CREATE VIEW `b_mv_view` (`k`, `s`)
| AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s` AS `s` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv`;
< ok 0 0
> exec
| --
| -- View structure for `cyc_child`
| --
| CREATE VIEW `cyc_child` (`k`)
| AS SELECT `internal`.`omni_dump_roundtrip`.`cyc_parent`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`cyc_parent`;
< ok 0 0
> exec
| CREATE PROCEDURE proc_with_body(IN a INT) COMMENT 'doris procedure'
| BEGIN
| 	SET @first = a + 1;
| 	SET @second = @first * 2;
| END
< ok 0 0
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
< result
< column "SCHEMA_NAME" "CHAR"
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
< column "TABLE_NAME" "CHAR"
< column "IFNULL(COLUMN_NAME, '')" "CHAR"
< column "ORDINAL_POSITION" "BIGINT"
< column "COLUMN_DEFAULT" "CHAR"
< column "IS_NULLABLE" "CHAR"
< column "COLUMN_TYPE" "CHAR"
< column "IFNULL(CHARACTER_SET_NAME, '')" "CHAR"
< column "IFNULL(COLLATION_NAME, '')" "CHAR"
< column "COLUMN_COMMENT" "CHAR"
< column "EXTRA" "CHAR"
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
| aa_union_view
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
| ab_cte_view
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
| af_function_view
: bytes
| k
: int64 1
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
| NO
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
| NO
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
| q
: int64 4
: null
: bytes
| NO
: bytes
| unknown
: bytes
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
: bytes
| 1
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
| auto_partitions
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
| auto_partitions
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
| today
: int64 5
: bytes
| CURRENT_DATE
: bytes
| YES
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
| column_shapes
: bytes
| empty
: int64 6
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
: int64 7
: bytes
| a\'b\\c"d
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
: int64 8
: null
: bytes
| YES
: bytes
| struct<int(11),array<string>>
: bytes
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
: int64 9
: null
: bytes
| YES
: bytes
| map<int(11),string>
: bytes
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
: int64 10
: bytes
| 1.5
: bytes
| YES
: bytes
| decimalv3(38, 9)
: bytes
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
: int64 11
: bytes
| 1
: bytes
| YES
: bytes
| largeint
: bytes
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
: int64 12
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
| body
: int64 13
: null
: bytes
| YES
: bytes
| string
: bytes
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
| doc
: int64 14
: null
: bytes
| YES
: bytes
| variant
: bytes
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
| ab"c''
| d
: bytes
|
< row
: bytes
| commented_default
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
| commented_default
: bytes
| v
: int64 2
: bytes
| q"q
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a "default"
: bytes
|
< row
: bytes
| commented_default
: bytes
| w
: int64 3
: bytes
| plain
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| late
: bytes
|
< row
: bytes
| commented_default
: bytes
| x
: int64 4
: bytes
| a" COMMENT "b
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| y
: int64 5
: bytes
| it's \"q\"
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| z
: int64 6
: bytes
| back\\slash
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| b
: int64 7
: bytes
| it''s "b"
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| d
: int64 8
: bytes
| it's ""d""
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| n
: int64 9
: bytes
| one
| COMMENT 'Ann's table'
| two
: bytes
| YES
: bytes
| varchar(60)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_view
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
| it''s "a" \ key
: bytes
|
< row
: bytes
| commented_view
: bytes
| b
: int64 2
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
| cyc_child
: bytes
| k
: int64 1
: null
: bytes
| NO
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
| NO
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
| default_lists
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
| identities
: bytes
| k
: int64 1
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
| identities
: bytes
| stamped
: int64 2
: bytes
| CURRENT_TIMESTAMP(3)
: bytes
| YES
: bytes
| datetime(3)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| identities
: bytes
| updated
: int64 3
: bytes
| CURRENT_TIMESTAMP
: bytes
| NO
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
| open_range
: bytes
| k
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
| the "day"
: bytes
|
< row
: bytes
| partitioned_mv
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
| select_mv_base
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
| select_mv_base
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
| sync_mv_base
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
| sync_mv_base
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
| SELECT Name FROM mv_infos("database"="omni_dump_roundtrip") ORDER BY Name
< result
< column "Name" "TEXT"
< row
: bytes
| a_child_mv
< row
: bytes
| partitioned_mv
< row
: bytes
| z_parent_mv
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
< column "TABLE_NAME" "CHAR"
< column "TABLE_TYPE" "CHAR"
< column "IFNULL(ENGINE, '')" "CHAR"
< column "IFNULL(TABLE_COLLATION, '')" "CHAR"
< column "IFNULL(TABLE_ROWS, 0)" "BIGINT"
< column "IFNULL(DATA_LENGTH, 0)" "BIGINT"
< column "IFNULL(INDEX_LENGTH, 0)" "BIGINT"
< column "IFNULL(DATA_FREE, 0)" "BIGINT"
< column "IFNULL(TABLE_COMMENT, '')" "CHAR"
< row
: bytes
| a_child_mv
: bytes
| BASE TABLE
: bytes
|
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| af_function_view
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| auto_partitions
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| it''s "a" \ table
< row
: bytes
| commented_default
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| Ann's table
< row
: bytes
| commented_view
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
| a "view"
< row
: bytes
| cyc_child
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| default_lists
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| identities
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| list_partitions
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| BASE TABLE
: bytes
|
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| REFRESH "nothing"
< row
: bytes
| select_mv_base
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| sync_mv_base
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| unique_keys
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| BASE TABLE
: bytes
|
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
> query
| SELECT SPECIFIC_NAME FROM information_schema.routines WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE = 'PROCEDURE' ORDER BY SPECIFIC_NAME
: string
| omni_dump_roundtrip
< result
< column "SPECIFIC_NAME" "CHAR"
< row
: bytes
| PROC_WITH_BODY
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int NOT NULL,
|   `s` int SUM NULL,
|   `m` int MAX NULL,
|   `r` varchar(10) REPLACE NULL
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_types`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int NOT NULL,
|   `h` hll HLL_UNION NOT NULL,
|   `b` bitmap BITMAP_UNION NOT NULL DEFAULT BITMAP_EMPTY,
|   `q` quantile_state QUANTILE_UNION NOT NULL,
|   `r` int REPLACE_IF_NOT_NULL NULL DEFAULT "1"
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`auto_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| auto_partitions
: bytes
| CREATE TABLE `auto_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| AUTO PARTITION BY RANGE (date_trunc(`d`, 'day'))
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`automatic_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`r`)
| AUTO PARTITION BY LIST (`r`)
| ()
| DISTRIBUTED BY HASH(`r`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int NOT NULL,
|   `r` varchar(10) NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`, `r`)
| (PARTITION p1 VALUES IN (("1", "x"),("2", "y z")))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_shapes`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int NOT NULL,
|   `quoted_null` varchar(50) NULL DEFAULT "NULL",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()",
|   `today` date NULL DEFAULT CURRENT_DATE,
|   `empty` varchar(50) NULL DEFAULT "",
|   `escaped` varchar(20) NULL DEFAULT "a\'b\\c"d",
|   `nested` struct<a:int,b:array<text>> NULL,
|   `pairs` map<int,text> NULL,
|   `amount` decimal(38,9) NULL DEFAULT "1.5",
|   `large` largeint NULL DEFAULT "1",
|   `flag` boolean NULL DEFAULT "true",
|   `body` text NULL,
|   `doc` variant NULL,
|   `order` int NULL COMMENT "ab\"c''
| d",
|   INDEX body_words (`body`) USING INVERTED PROPERTIES("lower_case" = "true", "parser" = "english", "support_phrase" = "true") COMMENT 'ic\"x''y'
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'it''s \"a\" \ table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "bloom_filter_columns" = "quoted_null",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`commented_default`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| commented_default
: bytes
| CREATE TABLE `commented_default` (
|   `k` int NOT NULL,
|   `v` varchar(20) NULL DEFAULT "q"q" COMMENT "a \"default\"",
|   `w` varchar(20) NULL DEFAULT "plain" COMMENT "late",
|   `x` varchar(40) NULL DEFAULT "a" COMMENT "b",
|   `y` varchar(40) NULL DEFAULT "it's \"q\"",
|   `z` varchar(40) NULL DEFAULT "back\\slash",
|   `b` varchar(40) NULL DEFAULT "it''s "b"",
|   `d` varchar(40) NULL DEFAULT "it's ""d""",
|   `n` varchar(60) NULL DEFAULT "one
| COMMENT 'Ann's table'
| two"
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'Ann's table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`default_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| default_lists
: bytes
| CREATE TABLE `default_lists` (
|   `a` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`)
| (PARTITION other,
| PARTITION p1 VALUES IN ("1"))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`duplicate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL,
|   `w` int AS ((`k` + 1)) NULL,
|   INDEX duplicate_keys_v (`v`) USING INVERTED
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'duplicate key table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 3
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`dynamic_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261231 VALUES [('2026-12-31'), ('2027-01-01')),
| PARTITION p20270101 VALUES [('2027-01-01'), ('2027-01-02')),
| PARTITION p20270102 VALUES [('2027-01-02'), ('2027-01-03')))
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.end" = "2",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.replication_allocation" = "tag.location.default: 1",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.create_history_partition" = "false",
| "dynamic_partition.history_partition_num" = "-1",
| "dynamic_partition.hot_partition_num" = "0",
| "dynamic_partition.reserved_history_periods" = "NULL",
| "dynamic_partition.storage_policy" = "",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`identities`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| identities
: bytes
| CREATE TABLE `identities` (
|   `k` bigint NOT NULL AUTO_INCREMENT(100),
|   `stamped` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
|   `updated` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`list_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| PARTITION BY LIST (`k`)
| (PARTITION p1 VALUES IN ("1","2"),
| PARTITION p2 VALUES IN ("3"))
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`materialized_view_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`open_range`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL,
|   `k` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`, `k`)
| PARTITION BY RANGE(`d`, `k`)
| (PARTITION p0 VALUES [('0000-01-01', "-2147483648"), ('2025-01-01', "5")),
| PARTITION p1 VALUES [('2025-01-01', "5"), (MAXVALUE, MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`select_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| CREATE TABLE `select_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`sync_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| CREATE TABLE `sync_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`unique_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int NOT NULL,
|   `v` int NULL,
|   `g` bigint NOT NULL AUTO_INCREMENT(1)
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`a_child_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`aa_union_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view` UNION ALL SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ab_cte_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view`
| (k)
|  AS WITH `c` AS (SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k` AS `k` FROM c;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ac_subquery_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view`
| (k)
|  AS SELECT (SELECT max(k) FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`af_function_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| af_function_view
: bytes
| CREATE VIEW `af_function_view`
| (k)
|  AS SELECT `omni_dump_roundtrip`.`alias_abs`(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`) AS `k` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`b_mv_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view`
| (k,s)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s` AS `s` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`commented_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| commented_view
: bytes
| CREATE VIEW `commented_view`
| (a comment 'it''s "a" \ key',b)
|  COMMENT 'a "view"' AS SELECT `internal`.`omni_dump_roundtrip`.`duplicate_keys`.`k` AS `a`, concat(`internal`.`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q''x\\y') AS `b` FROM `internal`.`omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_child`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`cyc_parent`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_parent`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent`
| (k)
|  AS WITH `cyc_child` AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k` AS `k` FROM cyc_child;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`z_parent_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view`
| (k,v)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v` AS `v` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`a_child_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW a_child_mv
| (k,s2)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`, sum(`internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s`) AS `s2` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv` GROUP BY `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`partitioned_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW partitioned_mv
| (d comment 'the "day"',v)
| BUILD DEFERRED REFRESH AUTO ON SCHEDULE EVERY 1 DAY STARTS "2030-01-01 00:00:00"
| DUPLICATE KEY(`d`)
| COMMENT 'REFRESH \"nothing\"'
| PARTITION BY (`d`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`d`, `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`v` FROM `internal`.`omni_dump_roundtrip`.`dynamic_partitions`
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`z_parent_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW z_parent_mv
| (k,s)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`, sum(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v`) AS `s` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base` GROUP BY `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`
> query
| SHOW CREATE PROCEDURE `omni_dump_roundtrip`.`PROC_WITH_BODY`
< result
< column "Procedure" "TEXT"
< column "Create Procedure" "TEXT"
< row
: bytes
| PROC_WITH_BODY
: bytes
| CREATE PROCEDURE proc_with_body(IN a INT) COMMENT 'doris procedure'
| BEGIN
| 	SET @first = a + 1;
| 	SET @second = @first * 2;
| END
> query
| DESC `omni_dump_roundtrip`.`aggregate_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| aggregate_keys
: bytes
| AGG_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| s
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| SUM
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| m
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| MAX
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| Yes
: bytes
| false
: null
: bytes
| REPLACE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`aggregate_types` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| aggregate_types
: bytes
| AGG_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| h
: bytes
| hll
: bytes
| hll
: bytes
| No
: bytes
| false
: bytes
|q "\x00"
: bytes
| HLL_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| b
: bytes
| bitmap
: bytes
| bitmap
: bytes
| No
: bytes
| false
: bytes
|q "\x00"
: bytes
| BITMAP_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| q
: bytes
| quantile_state
: bytes
| quantile_state
: bytes
| No
: bytes
| false
: null
: bytes
| QUANTILE_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: bytes
| 1
: bytes
| REPLACE_IF_NOT_NULL
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`auto_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| auto_partitions
: bytes
| DUP_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`automatic_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| automatic_lists
: bytes
| DUP_KEYS
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`column_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| column_lists
: bytes
| DUP_KEYS
: bytes
| a
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| No
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`column_shapes` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| column_shapes
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_null
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| NULL
: bytes
| NONE,BLOOM_FILTER
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_now
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_TIMESTAMP
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_call
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| uuid()
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| today
: bytes
| DATE
: bytes
| datev2
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_DATE
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| empty
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
|
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| escaped
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| a\'b\\c"d
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| nested
: bytes
| struct<a:int,b:array<text>>
: bytes
| struct<a:int,b:array<text>>
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| pairs
: bytes
| map<int,text>
: bytes
| map<int,text>
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| amount
: bytes
| DECIMAL(38, 9)
: bytes
| decimalv3(38,9)
: bytes
| Yes
: bytes
| false
: bytes
| 1.5
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| large
: bytes
| largeint
: bytes
| largeint
: bytes
| Yes
: bytes
| false
: bytes
| 1
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| flag
: bytes
| boolean
: bytes
| boolean
: bytes
| Yes
: bytes
| false
: bytes
| true
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| body
: bytes
| text
: bytes
| text
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| doc
: bytes
| variant
: bytes
| variant
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| order
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`commented_default` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| commented_default
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| q"q
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| w
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| plain
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| x
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| a" COMMENT "b
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| y
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it's \"q\"
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| z
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| back\\slash
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| b
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it''s "b"
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it's ""d""
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| n
: bytes
| varchar(60)
: bytes
| varchar(60)
: bytes
| Yes
: bytes
| false
: bytes
| one
| COMMENT 'Ann's table'
| two
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`default_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| default_lists
: bytes
| DUP_KEYS
: bytes
| a
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`duplicate_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| duplicate_keys
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| DATETIME
: bytes
| datetimev2(0)
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| w
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`dynamic_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| dynamic_partitions
: bytes
| UNIQUE_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`identities` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| identities
: bytes
| UNIQUE_KEYS
: bytes
| k
: bytes
| bigint
: bytes
| bigint
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| stamped
: bytes
| DATETIME(3)
: bytes
| datetimev2(3)
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_TIMESTAMP(3)
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| updated
: bytes
| DATETIME
: bytes
| datetimev2(0)
: bytes
| No
: bytes
| false
: bytes
| CURRENT_TIMESTAMP
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`list_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| list_partitions
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`materialized_view_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| materialized_view_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`open_range` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| open_range
: bytes
| DUP_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`select_mv_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| select
: bytes
| AGG_KEYS
: bytes
| mv_k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
| `k`
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| mva_MAX__`v`
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| MAX
: bytes
| true
: bytes
| `v`
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`sync_mv_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| smv_total
: bytes
| AGG_KEYS
: bytes
| mv_k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
| `k`
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| mva_SUM__CAST(`v` AS bigint)
: bytes
| bigint
: bytes
| bigint
: bytes
| Yes
: bytes
| false
: null
: bytes
| SUM
: bytes
| true
: bytes
| CAST(`v` AS bigint)
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`unique_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| unique_keys
: bytes
| UNIQUE_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| g
: bytes
| bigint
: bytes
| bigint
: bytes
| No
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| SHOW CREATE MATERIALIZED VIEW `select` ON `omni_dump_roundtrip`.`select_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| select
: bytes
| CREATE MATERIALIZED VIEW `select` AS SELECT k, max(v) AS m FROM select_mv_base GROUP BY k;
> query
| SHOW CREATE MATERIALIZED VIEW `smv_total` ON `omni_dump_roundtrip`.`sync_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| smv_total
: bytes
| CREATE MATERIALIZED VIEW `smv_total` AS SELECT k, sum(v) AS s FROM sync_mv_base GROUP BY k;
> query
| SHOW FULL FUNCTIONS FROM `omni_dump_roundtrip`
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
< row
: bytes
| alias_abs(int)
: bytes
| VARCHAR
: bytes
| Alias
: bytes
| NULL
: bytes
| {"parameter":"a","origin_function":"abs(`a`)"}
> query
| SHOW CREATE FUNCTION alias_abs(int)
< result
< column "Function Signature" "CHAR"
< column "Create Function" "CHAR"
< row
: bytes
| alias_abs(int)
: bytes
| CREATE ALIAS FUNCTION alias_abs(int) WITH PARAMETER(a) AS abs(`a`);
> query
| SHOW GLOBAL FULL FUNCTIONS
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
< result
< column "SCHEMA_NAME" "CHAR"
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
< column "TABLE_NAME" "CHAR"
< column "IFNULL(COLUMN_NAME, '')" "CHAR"
< column "ORDINAL_POSITION" "BIGINT"
< column "COLUMN_DEFAULT" "CHAR"
< column "IS_NULLABLE" "CHAR"
< column "COLUMN_TYPE" "CHAR"
< column "IFNULL(CHARACTER_SET_NAME, '')" "CHAR"
< column "IFNULL(COLLATION_NAME, '')" "CHAR"
< column "COLUMN_COMMENT" "CHAR"
< column "EXTRA" "CHAR"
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
| aa_union_view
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
| ab_cte_view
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
| af_function_view
: bytes
| k
: int64 1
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
| NO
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
| NO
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
| q
: int64 4
: null
: bytes
| NO
: bytes
| unknown
: bytes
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
: bytes
| 1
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
| auto_partitions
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
| auto_partitions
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
| today
: int64 5
: bytes
| CURRENT_DATE
: bytes
| YES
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
| column_shapes
: bytes
| empty
: int64 6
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
: int64 7
: bytes
| a\'b\\c"d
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
: int64 8
: null
: bytes
| YES
: bytes
| struct<int(11),array<string>>
: bytes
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
: int64 9
: null
: bytes
| YES
: bytes
| map<int(11),string>
: bytes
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
: int64 10
: bytes
| 1.5
: bytes
| YES
: bytes
| decimalv3(38, 9)
: bytes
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
: int64 11
: bytes
| 1
: bytes
| YES
: bytes
| largeint
: bytes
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
: int64 12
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
| body
: int64 13
: null
: bytes
| YES
: bytes
| string
: bytes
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
| doc
: int64 14
: null
: bytes
| YES
: bytes
| variant
: bytes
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
| ab"c''
| d
: bytes
|
< row
: bytes
| commented_default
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
| commented_default
: bytes
| v
: int64 2
: bytes
| q"q
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| a "default"
: bytes
|
< row
: bytes
| commented_default
: bytes
| w
: int64 3
: bytes
| plain
: bytes
| YES
: bytes
| varchar(20)
: bytes
|
: bytes
|
: bytes
| late
: bytes
|
< row
: bytes
| commented_default
: bytes
| x
: int64 4
: bytes
| a" COMMENT "b
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| y
: int64 5
: bytes
| it's \"q\"
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| z
: int64 6
: bytes
| back\\slash
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| b
: int64 7
: bytes
| it''s "b"
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| d
: int64 8
: bytes
| it's ""d""
: bytes
| YES
: bytes
| varchar(40)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_default
: bytes
| n
: int64 9
: bytes
| one
| COMMENT 'Ann's table'
| two
: bytes
| YES
: bytes
| varchar(60)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| commented_view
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
| it''s "a" \ key
: bytes
|
< row
: bytes
| commented_view
: bytes
| b
: int64 2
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
| cyc_child
: bytes
| k
: int64 1
: null
: bytes
| NO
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
| NO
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
| default_lists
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
| identities
: bytes
| k
: int64 1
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
| identities
: bytes
| stamped
: int64 2
: bytes
| CURRENT_TIMESTAMP(3)
: bytes
| YES
: bytes
| datetime(3)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| identities
: bytes
| updated
: int64 3
: bytes
| CURRENT_TIMESTAMP
: bytes
| NO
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
| open_range
: bytes
| k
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
| the "day"
: bytes
|
< row
: bytes
| partitioned_mv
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
| select_mv_base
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
| select_mv_base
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
| sync_mv_base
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
| sync_mv_base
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
| SELECT Name FROM mv_infos("database"="omni_dump_roundtrip") ORDER BY Name
< result
< column "Name" "TEXT"
< row
: bytes
| a_child_mv
< row
: bytes
| partitioned_mv
< row
: bytes
| z_parent_mv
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
< column "TABLE_NAME" "CHAR"
< column "TABLE_TYPE" "CHAR"
< column "IFNULL(ENGINE, '')" "CHAR"
< column "IFNULL(TABLE_COLLATION, '')" "CHAR"
< column "IFNULL(TABLE_ROWS, 0)" "BIGINT"
< column "IFNULL(DATA_LENGTH, 0)" "BIGINT"
< column "IFNULL(INDEX_LENGTH, 0)" "BIGINT"
< column "IFNULL(DATA_FREE, 0)" "BIGINT"
< column "IFNULL(TABLE_COMMENT, '')" "CHAR"
< row
: bytes
| a_child_mv
: bytes
| BASE TABLE
: bytes
|
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| af_function_view
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| auto_partitions
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| it''s "a" \ table
< row
: bytes
| commented_default
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| Ann's table
< row
: bytes
| commented_view
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
| a "view"
< row
: bytes
| cyc_child
: bytes
| VIEW
: bytes
| View
: bytes
| utf-8
: int64 -1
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| default_lists
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| identities
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| list_partitions
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| Doris
: bytes
| utf-8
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
| BASE TABLE
: bytes
|
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| REFRESH "nothing"
< row
: bytes
| select_mv_base
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| sync_mv_base
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
< row
: bytes
| unique_keys
: bytes
| BASE TABLE
: bytes
| Doris
: bytes
| utf-8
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
| BASE TABLE
: bytes
|
: bytes
| utf-8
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
| View
: bytes
| utf-8
: int64 -1
: int64 0
: int64 0
: int64 0
: bytes
|
> query
| SELECT SPECIFIC_NAME FROM information_schema.routines WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE = 'PROCEDURE' ORDER BY SPECIFIC_NAME
: string
| omni_dump_roundtrip
< result
< column "SPECIFIC_NAME" "CHAR"
< row
: bytes
| PROC_WITH_BODY
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int NOT NULL,
|   `s` int SUM NULL,
|   `m` int MAX NULL,
|   `r` varchar(10) REPLACE NULL
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`aggregate_types`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int NOT NULL,
|   `h` hll HLL_UNION NOT NULL,
|   `b` bitmap BITMAP_UNION NOT NULL DEFAULT BITMAP_EMPTY,
|   `q` quantile_state QUANTILE_UNION NOT NULL,
|   `r` int REPLACE_IF_NOT_NULL NULL DEFAULT "1"
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`auto_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| auto_partitions
: bytes
| CREATE TABLE `auto_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| AUTO PARTITION BY RANGE (date_trunc(`d`, 'day'))
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`automatic_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`r`)
| AUTO PARTITION BY LIST (`r`)
| ()
| DISTRIBUTED BY HASH(`r`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int NOT NULL,
|   `r` varchar(10) NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`, `r`)
| (PARTITION p1 VALUES IN (("1", "x"),("2", "y z")))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`column_shapes`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int NOT NULL,
|   `quoted_null` varchar(50) NULL DEFAULT "NULL",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()",
|   `today` date NULL DEFAULT CURRENT_DATE,
|   `empty` varchar(50) NULL DEFAULT "",
|   `escaped` varchar(20) NULL DEFAULT "a\'b\\c"d",
|   `nested` struct<a:int,b:array<text>> NULL,
|   `pairs` map<int,text> NULL,
|   `amount` decimal(38,9) NULL DEFAULT "1.5",
|   `large` largeint NULL DEFAULT "1",
|   `flag` boolean NULL DEFAULT "true",
|   `body` text NULL,
|   `doc` variant NULL,
|   `order` int NULL COMMENT "ab\"c''
| d",
|   INDEX body_words (`body`) USING INVERTED PROPERTIES("lower_case" = "true", "parser" = "english", "support_phrase" = "true") COMMENT 'ic\"x''y'
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'it''s \"a\" \ table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "bloom_filter_columns" = "quoted_null",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`commented_default`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| commented_default
: bytes
| CREATE TABLE `commented_default` (
|   `k` int NOT NULL,
|   `v` varchar(20) NULL DEFAULT "q"q" COMMENT "a \"default\"",
|   `w` varchar(20) NULL DEFAULT "plain" COMMENT "late",
|   `x` varchar(40) NULL DEFAULT "a" COMMENT "b",
|   `y` varchar(40) NULL DEFAULT "it's \"q\"",
|   `z` varchar(40) NULL DEFAULT "back\\slash",
|   `b` varchar(40) NULL DEFAULT "it''s "b"",
|   `d` varchar(40) NULL DEFAULT "it's ""d""",
|   `n` varchar(60) NULL DEFAULT "one
| COMMENT 'Ann's table'
| two"
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'Ann's table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`default_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| default_lists
: bytes
| CREATE TABLE `default_lists` (
|   `a` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`)
| (PARTITION other,
| PARTITION p1 VALUES IN ("1"))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`duplicate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL,
|   `w` int AS ((`k` + 1)) NULL,
|   INDEX duplicate_keys_v (`v`) USING INVERTED
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'duplicate key table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 3
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`dynamic_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261231 VALUES [('2026-12-31'), ('2027-01-01')),
| PARTITION p20270101 VALUES [('2027-01-01'), ('2027-01-02')),
| PARTITION p20270102 VALUES [('2027-01-02'), ('2027-01-03')))
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.end" = "2",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.replication_allocation" = "tag.location.default: 1",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.create_history_partition" = "false",
| "dynamic_partition.history_partition_num" = "-1",
| "dynamic_partition.hot_partition_num" = "0",
| "dynamic_partition.reserved_history_periods" = "NULL",
| "dynamic_partition.storage_policy" = "",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`identities`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| identities
: bytes
| CREATE TABLE `identities` (
|   `k` bigint NOT NULL AUTO_INCREMENT(100),
|   `stamped` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
|   `updated` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`list_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| PARTITION BY LIST (`k`)
| (PARTITION p1 VALUES IN ("1","2"),
| PARTITION p2 VALUES IN ("3"))
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`materialized_view_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`open_range`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL,
|   `k` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`, `k`)
| PARTITION BY RANGE(`d`, `k`)
| (PARTITION p0 VALUES [('0000-01-01', "-2147483648"), ('2025-01-01', "5")),
| PARTITION p1 VALUES [('2025-01-01', "5"), (MAXVALUE, MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`select_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| CREATE TABLE `select_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`sync_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| CREATE TABLE `sync_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`unique_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int NOT NULL,
|   `v` int NULL,
|   `g` bigint NOT NULL AUTO_INCREMENT(1)
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`a_child_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`aa_union_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view` UNION ALL SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ab_cte_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view`
| (k)
|  AS WITH `c` AS (SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k` AS `k` FROM c;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`ac_subquery_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view`
| (k)
|  AS SELECT (SELECT max(k) FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`af_function_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| af_function_view
: bytes
| CREATE VIEW `af_function_view`
| (k)
|  AS SELECT `omni_dump_roundtrip`.`alias_abs`(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`) AS `k` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`b_mv_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view`
| (k,s)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s` AS `s` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`commented_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| commented_view
: bytes
| CREATE VIEW `commented_view`
| (a comment 'it''s "a" \ key',b)
|  COMMENT 'a "view"' AS SELECT `internal`.`omni_dump_roundtrip`.`duplicate_keys`.`k` AS `a`, concat(`internal`.`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q''x\\y') AS `b` FROM `internal`.`omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_child`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`cyc_parent`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`cyc_parent`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent`
| (k)
|  AS WITH `cyc_child` AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k` AS `k` FROM cyc_child;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`z_parent_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view`
| (k,v)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v` AS `v` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`a_child_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW a_child_mv
| (k,s2)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`, sum(`internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s`) AS `s2` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv` GROUP BY `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`partitioned_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW partitioned_mv
| (d comment 'the "day"',v)
| BUILD DEFERRED REFRESH AUTO ON SCHEDULE EVERY 1 DAY STARTS "2030-01-01 00:00:00"
| DUPLICATE KEY(`d`)
| COMMENT 'REFRESH \"nothing\"'
| PARTITION BY (`d`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`d`, `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`v` FROM `internal`.`omni_dump_roundtrip`.`dynamic_partitions`
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_roundtrip`.`z_parent_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW z_parent_mv
| (k,s)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`, sum(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v`) AS `s` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base` GROUP BY `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`
> query
| SHOW CREATE PROCEDURE `omni_dump_roundtrip`.`PROC_WITH_BODY`
< result
< column "Procedure" "TEXT"
< column "Create Procedure" "TEXT"
< row
: bytes
| PROC_WITH_BODY
: bytes
| CREATE PROCEDURE proc_with_body(IN a INT) COMMENT 'doris procedure'
| BEGIN
| 	SET @first = a + 1;
| 	SET @second = @first * 2;
| END
> query
| DESC `omni_dump_roundtrip`.`aggregate_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| aggregate_keys
: bytes
| AGG_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| s
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| SUM
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| m
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| MAX
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| Yes
: bytes
| false
: null
: bytes
| REPLACE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`aggregate_types` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| aggregate_types
: bytes
| AGG_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| h
: bytes
| hll
: bytes
| hll
: bytes
| No
: bytes
| false
: bytes
|q "\x00"
: bytes
| HLL_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| b
: bytes
| bitmap
: bytes
| bitmap
: bytes
| No
: bytes
| false
: bytes
|q "\x00"
: bytes
| BITMAP_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| q
: bytes
| quantile_state
: bytes
| quantile_state
: bytes
| No
: bytes
| false
: null
: bytes
| QUANTILE_UNION
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: bytes
| 1
: bytes
| REPLACE_IF_NOT_NULL
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`auto_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| auto_partitions
: bytes
| DUP_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`automatic_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| automatic_lists
: bytes
| DUP_KEYS
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`column_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| column_lists
: bytes
| DUP_KEYS
: bytes
| a
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| r
: bytes
| varchar(10)
: bytes
| varchar(10)
: bytes
| No
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`column_shapes` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| column_shapes
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_null
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| NULL
: bytes
| NONE,BLOOM_FILTER
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_now
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_TIMESTAMP
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| quoted_call
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
| uuid()
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| today
: bytes
| DATE
: bytes
| datev2
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_DATE
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| empty
: bytes
| varchar(50)
: bytes
| varchar(50)
: bytes
| Yes
: bytes
| false
: bytes
|
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| escaped
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| a\'b\\c"d
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| nested
: bytes
| struct<a:int,b:array<text>>
: bytes
| struct<a:int,b:array<text>>
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| pairs
: bytes
| map<int,text>
: bytes
| map<int,text>
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| amount
: bytes
| DECIMAL(38, 9)
: bytes
| decimalv3(38,9)
: bytes
| Yes
: bytes
| false
: bytes
| 1.5
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| large
: bytes
| largeint
: bytes
| largeint
: bytes
| Yes
: bytes
| false
: bytes
| 1
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| flag
: bytes
| boolean
: bytes
| boolean
: bytes
| Yes
: bytes
| false
: bytes
| true
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| body
: bytes
| text
: bytes
| text
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| doc
: bytes
| variant
: bytes
| variant
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| order
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`commented_default` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| commented_default
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| q"q
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| w
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: bytes
| plain
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| x
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| a" COMMENT "b
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| y
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it's \"q\"
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| z
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| back\\slash
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| b
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it''s "b"
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| varchar(40)
: bytes
| varchar(40)
: bytes
| Yes
: bytes
| false
: bytes
| it's ""d""
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| n
: bytes
| varchar(60)
: bytes
| varchar(60)
: bytes
| Yes
: bytes
| false
: bytes
| one
| COMMENT 'Ann's table'
| two
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`default_lists` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| default_lists
: bytes
| DUP_KEYS
: bytes
| a
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`duplicate_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| duplicate_keys
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| varchar(20)
: bytes
| varchar(20)
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| DATETIME
: bytes
| datetimev2(0)
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| w
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`dynamic_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| dynamic_partitions
: bytes
| UNIQUE_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`identities` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| identities
: bytes
| UNIQUE_KEYS
: bytes
| k
: bytes
| bigint
: bytes
| bigint
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| stamped
: bytes
| DATETIME(3)
: bytes
| datetimev2(3)
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_TIMESTAMP(3)
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| updated
: bytes
| DATETIME
: bytes
| datetimev2(0)
: bytes
| No
: bytes
| false
: bytes
| CURRENT_TIMESTAMP
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`list_partitions` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| list_partitions
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`materialized_view_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| materialized_view_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`open_range` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| open_range
: bytes
| DUP_KEYS
: bytes
| d
: bytes
| DATE
: bytes
| datev2
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`select_mv_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| select
: bytes
| AGG_KEYS
: bytes
| mv_k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
| `k`
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| mva_MAX__`v`
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| MAX
: bytes
| true
: bytes
| `v`
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`sync_mv_base` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| smv_total
: bytes
| AGG_KEYS
: bytes
| mv_k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
| `k`
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| mva_SUM__CAST(`v` AS bigint)
: bytes
| bigint
: bytes
| bigint
: bytes
| Yes
: bytes
| false
: null
: bytes
| SUM
: bytes
| true
: bytes
| CAST(`v` AS bigint)
: bytes
|
> query
| DESC `omni_dump_roundtrip`.`unique_keys` ALL
< result
< column "IndexName" "CHAR"
< column "IndexKeysType" "CHAR"
< column "Field" "CHAR"
< column "Type" "CHAR"
< column "InternalType" "CHAR"
< column "Null" "CHAR"
< column "Key" "CHAR"
< column "Default" "CHAR"
< column "Extra" "CHAR"
< column "Visible" "CHAR"
< column "DefineExpr" "CHAR"
< column "WhereClause" "CHAR"
< row
: bytes
| unique_keys
: bytes
| UNIQUE_KEYS
: bytes
| k
: bytes
| int
: bytes
| int
: bytes
| No
: bytes
| true
: null
: bytes
|
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
< row
: bytes
|
: bytes
|
: bytes
| g
: bytes
| bigint
: bytes
| bigint
: bytes
| No
: bytes
| false
: null
: bytes
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| SHOW CREATE MATERIALIZED VIEW `select` ON `omni_dump_roundtrip`.`select_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| select
: bytes
| CREATE MATERIALIZED VIEW `select` AS SELECT k, max(v) AS m FROM select_mv_base GROUP BY k;
> query
| SHOW CREATE MATERIALIZED VIEW `smv_total` ON `omni_dump_roundtrip`.`sync_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| smv_total
: bytes
| CREATE MATERIALIZED VIEW `smv_total` AS SELECT k, sum(v) AS s FROM sync_mv_base GROUP BY k;
> query
| SHOW FULL FUNCTIONS FROM `omni_dump_roundtrip`
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
< row
: bytes
| alias_abs(int)
: bytes
| VARCHAR
: bytes
| Alias
: bytes
| NULL
: bytes
| {"parameter":"a","origin_function":"abs(`a`)"}
> query
| SHOW CREATE FUNCTION alias_abs(int)
< result
< column "Function Signature" "CHAR"
< column "Create Function" "CHAR"
< row
: bytes
| alias_abs(int)
: bytes
| CREATE ALIAS FUNCTION alias_abs(int) WITH PARAMETER(a) AS abs(`a`);
> query
| SHOW GLOBAL FULL FUNCTIONS
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
> query
| SHOW CREATE TABLE `aggregate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_keys
: bytes
| CREATE TABLE `aggregate_keys` (
|   `k` int NOT NULL,
|   `s` int SUM NULL,
|   `m` int MAX NULL,
|   `r` varchar(10) REPLACE NULL
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `aggregate_types`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| aggregate_types
: bytes
| CREATE TABLE `aggregate_types` (
|   `k` int NOT NULL,
|   `h` hll HLL_UNION NOT NULL,
|   `b` bitmap BITMAP_UNION NOT NULL DEFAULT BITMAP_EMPTY,
|   `q` quantile_state QUANTILE_UNION NOT NULL,
|   `r` int REPLACE_IF_NOT_NULL NULL DEFAULT "1"
| ) ENGINE=OLAP
| AGGREGATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `auto_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| auto_partitions
: bytes
| CREATE TABLE `auto_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`)
| AUTO PARTITION BY RANGE (date_trunc(`d`, 'day'))
| ()
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `automatic_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| automatic_lists
: bytes
| CREATE TABLE `automatic_lists` (
|   `r` varchar(10) NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`r`)
| AUTO PARTITION BY LIST (`r`)
| ()
| DISTRIBUTED BY HASH(`r`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `column_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_lists
: bytes
| CREATE TABLE `column_lists` (
|   `a` int NOT NULL,
|   `r` varchar(10) NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`, `r`)
| (PARTITION p1 VALUES IN (("1", "x"),("2", "y z")))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `column_shapes`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| column_shapes
: bytes
| CREATE TABLE `column_shapes` (
|   `k` int NOT NULL,
|   `quoted_null` varchar(50) NULL DEFAULT "NULL",
|   `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP",
|   `quoted_call` varchar(50) NULL DEFAULT "uuid()",
|   `today` date NULL DEFAULT CURRENT_DATE,
|   `empty` varchar(50) NULL DEFAULT "",
|   `escaped` varchar(20) NULL DEFAULT "a\'b\\c"d",
|   `nested` struct<a:int,b:array<text>> NULL,
|   `pairs` map<int,text> NULL,
|   `amount` decimal(38,9) NULL DEFAULT "1.5",
|   `large` largeint NULL DEFAULT "1",
|   `flag` boolean NULL DEFAULT "true",
|   `body` text NULL,
|   `doc` variant NULL,
|   `order` int NULL COMMENT "ab\"c''
| d",
|   INDEX body_words (`body`) USING INVERTED PROPERTIES("lower_case" = "true", "parser" = "english", "support_phrase" = "true") COMMENT 'ic\"x''y'
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'it''s \"a\" \ table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "bloom_filter_columns" = "quoted_null",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `commented_default`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| commented_default
: bytes
| CREATE TABLE `commented_default` (
|   `k` int NOT NULL,
|   `v` varchar(20) NULL DEFAULT "q"q" COMMENT "a \"default\"",
|   `w` varchar(20) NULL DEFAULT "plain" COMMENT "late",
|   `x` varchar(40) NULL DEFAULT "a" COMMENT "b",
|   `y` varchar(40) NULL DEFAULT "it's \"q\"",
|   `z` varchar(40) NULL DEFAULT "back\\slash",
|   `b` varchar(40) NULL DEFAULT "it''s "b"",
|   `d` varchar(40) NULL DEFAULT "it's ""d""",
|   `n` varchar(60) NULL DEFAULT "one
| COMMENT 'Ann's table'
| two"
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'Ann's table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `default_lists`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| default_lists
: bytes
| CREATE TABLE `default_lists` (
|   `a` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`a`)
| PARTITION BY LIST (`a`)
| (PARTITION other,
| PARTITION p1 VALUES IN ("1"))
| DISTRIBUTED BY HASH(`a`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `duplicate_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| duplicate_keys
: bytes
| CREATE TABLE `duplicate_keys` (
|   `k` int NOT NULL COMMENT "key column",
|   `v` varchar(20) NULL COMMENT "a value",
|   `d` datetime NULL,
|   `w` int AS ((`k` + 1)) NULL,
|   INDEX duplicate_keys_v (`v`) USING INVERTED
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| COMMENT 'duplicate key table'
| DISTRIBUTED BY HASH(`k`) BUCKETS 3
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `dynamic_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| dynamic_partitions
: bytes
| CREATE TABLE `dynamic_partitions` (
|   `d` date NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| UNIQUE KEY(`d`)
| PARTITION BY RANGE(`d`)
| (PARTITION p20261231 VALUES [('2026-12-31'), ('2027-01-01')),
| PARTITION p20270101 VALUES [('2027-01-01'), ('2027-01-02')),
| PARTITION p20270102 VALUES [('2027-01-02'), ('2027-01-03')))
| DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "dynamic_partition.enable" = "true",
| "dynamic_partition.time_unit" = "DAY",
| "dynamic_partition.time_zone" = "Etc/UTC",
| "dynamic_partition.start" = "-2",
| "dynamic_partition.end" = "2",
| "dynamic_partition.prefix" = "p",
| "dynamic_partition.replication_allocation" = "tag.location.default: 1",
| "dynamic_partition.buckets" = "2",
| "dynamic_partition.create_history_partition" = "false",
| "dynamic_partition.history_partition_num" = "-1",
| "dynamic_partition.hot_partition_num" = "0",
| "dynamic_partition.reserved_history_periods" = "NULL",
| "dynamic_partition.storage_policy" = "",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `identities`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| identities
: bytes
| CREATE TABLE `identities` (
|   `k` bigint NOT NULL AUTO_INCREMENT(100),
|   `stamped` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
|   `updated` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE TABLE `list_partitions`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| list_partitions
: bytes
| CREATE TABLE `list_partitions` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| PARTITION BY LIST (`k`)
| (PARTITION p1 VALUES IN ("1","2"),
| PARTITION p2 VALUES IN ("3"))
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `materialized_view_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| materialized_view_base
: bytes
| CREATE TABLE `materialized_view_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `open_range`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| open_range
: bytes
| CREATE TABLE `open_range` (
|   `d` date NOT NULL,
|   `k` int NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`d`, `k`)
| PARTITION BY RANGE(`d`, `k`)
| (PARTITION p0 VALUES [('0000-01-01', "-2147483648"), ('2025-01-01', "5")),
| PARTITION p1 VALUES [('2025-01-01', "5"), (MAXVALUE, MAXVALUE)))
| DISTRIBUTED BY HASH(`d`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE TABLE `select_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| CREATE TABLE `select_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE MATERIALIZED VIEW `select` ON `select_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| select_mv_base
: bytes
| select
: bytes
| CREATE MATERIALIZED VIEW `select` AS SELECT k, max(v) AS m FROM select_mv_base GROUP BY k;
> query
| SHOW CREATE TABLE `sync_mv_base`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| CREATE TABLE `sync_mv_base` (
|   `k` int NOT NULL,
|   `v` int NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| );
> query
| SHOW CREATE MATERIALIZED VIEW `smv_total` ON `sync_mv_base`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
< row
: bytes
| sync_mv_base
: bytes
| smv_total
: bytes
| CREATE MATERIALIZED VIEW `smv_total` AS SELECT k, sum(v) AS s FROM sync_mv_base GROUP BY k;
> query
| SHOW CREATE TABLE `unique_keys`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| unique_keys
: bytes
| CREATE TABLE `unique_keys` (
|   `k` int NOT NULL,
|   `v` int NULL,
|   `g` bigint NOT NULL AUTO_INCREMENT(1)
| ) ENGINE=OLAP
| UNIQUE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "enable_unique_key_merge_on_write" = "true",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728",
| "enable_mow_light_delete" = "false"
| );
> query
| SHOW CREATE VIEW `a_child_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| a_child_view
: bytes
| CREATE VIEW `a_child_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `aa_union_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| aa_union_view
: bytes
| CREATE VIEW `aa_union_view`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view` UNION ALL SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `ab_cte_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ab_cte_view
: bytes
| CREATE VIEW `ab_cte_view`
| (k)
|  AS WITH `c` AS (SELECT `internal`.`omni_dump_roundtrip`.`z_parent_view`.`k` FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) SELECT `c`.`k` AS `k` FROM c;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `ac_subquery_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| ac_subquery_view
: bytes
| CREATE VIEW `ac_subquery_view`
| (k)
|  AS SELECT (SELECT max(k) FROM `internal`.`omni_dump_roundtrip`.`z_parent_view`) AS `k`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `af_function_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| af_function_view
: bytes
| CREATE VIEW `af_function_view`
| (k)
|  AS SELECT `omni_dump_roundtrip`.`alias_abs`(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`) AS `k` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `b_mv_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| b_mv_view
: bytes
| CREATE VIEW `b_mv_view`
| (k,s)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s` AS `s` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `commented_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| commented_view
: bytes
| CREATE VIEW `commented_view`
| (a comment 'it''s "a" \ key',b)
|  COMMENT 'a "view"' AS SELECT `internal`.`omni_dump_roundtrip`.`duplicate_keys`.`k` AS `a`, concat(`internal`.`omni_dump_roundtrip`.`duplicate_keys`.`v`, 'q''x\\y') AS `b` FROM `internal`.`omni_dump_roundtrip`.`duplicate_keys`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `cyc_child`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_child
: bytes
| CREATE VIEW `cyc_child`
| (k)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`cyc_parent`.`k` AS `k` FROM `internal`.`omni_dump_roundtrip`.`cyc_parent`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `cyc_parent`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| cyc_parent
: bytes
| CREATE VIEW `cyc_parent`
| (k)
|  AS WITH `cyc_child` AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k` AS `k` FROM cyc_child;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE VIEW `z_parent_view`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| z_parent_view
: bytes
| CREATE VIEW `z_parent_view`
| (k,v)
|  AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k` AS `k`, `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v` AS `v` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE MATERIALIZED VIEW `a_child_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| a_child_mv
: bytes
| CREATE MATERIALIZED VIEW a_child_mv
| (k,s2)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s2`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`, sum(`internal`.`omni_dump_roundtrip`.`z_parent_mv`.`s`) AS `s2` FROM `internal`.`omni_dump_roundtrip`.`z_parent_mv` GROUP BY `internal`.`omni_dump_roundtrip`.`z_parent_mv`.`k`
> query
| SHOW CREATE MATERIALIZED VIEW `partitioned_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| partitioned_mv
: bytes
| CREATE MATERIALIZED VIEW partitioned_mv
| (d comment 'the "day"',v)
| BUILD DEFERRED REFRESH AUTO ON SCHEDULE EVERY 1 DAY STARTS "2030-01-01 00:00:00"
| DUPLICATE KEY(`d`)
| COMMENT 'REFRESH \"nothing\"'
| PARTITION BY (`d`)
| DISTRIBUTED BY RANDOM BUCKETS 2
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`d`, `internal`.`omni_dump_roundtrip`.`dynamic_partitions`.`v` FROM `internal`.`omni_dump_roundtrip`.`dynamic_partitions`
> query
| SHOW CREATE MATERIALIZED VIEW `z_parent_mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| z_parent_mv
: bytes
| CREATE MATERIALIZED VIEW z_parent_mv
| (k,s)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
| DUPLICATE KEY(`k`, `s`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1
| PROPERTIES (
| "replication_allocation" = "tag.location.default: 1",
| "min_load_replica_num" = "-1",
| "is_being_synced" = "false",
| "storage_medium" = "hdd",
| "storage_format" = "V2",
| "inverted_index_storage_format" = "V2",
| "light_schema_change" = "true",
| "disable_auto_compaction" = "false",
| "enable_single_replica_compaction" = "false",
| "group_commit_interval_ms" = "10000",
| "group_commit_data_bytes" = "134217728"
| )
| AS SELECT `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`, sum(`internal`.`omni_dump_roundtrip`.`materialized_view_base`.`v`) AS `s` FROM `internal`.`omni_dump_roundtrip`.`materialized_view_base` GROUP BY `internal`.`omni_dump_roundtrip`.`materialized_view_base`.`k`
