-- pin: default starrocks/allin1-ubuntu:3.4.10 sha256:8bc803ea7a5bb490c77117a456b32b792ccae698b1f0e47dfcafdac41542566d 3.4.10

== TestDumpGaps/function-definition default#1
> exec
| CREATE FUNCTION dump_gap_fn(INT) RETURNS INT PROPERTIES("type" = "Python", "file" = "file:///data/deploy/starrocks/fe/conf/fe.conf", "symbol" = "f", "input_type" = "INT")
< ok 0 0
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_gap_function
< result
< column "SCHEMA_NAME" "VARCHAR"
< row
: bytes
| omni_dump_gap_function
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_function'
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_function'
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_function'
| 		ORDER BY TABLE_NAME
< result
< column "TABLE_NAME" "VARCHAR"
< column "ifnull(TABLE_ENGINE, '')" "VARCHAR"
< column "ifnull(TABLE_MODEL, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_TYPE, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_KEY, '')" "VARCHAR"
< column "ifnull(DISTRIBUTE_BUCKET, 0)" "INT"
< column "ifnull(PROPERTIES, '')" "VARCHAR"
> query
| SHOW CREATE FUNCTION dump_gap_fn(INT)
< error
| 1064 HY000 Getting syntax error at line 1, column 12. Detail message: No viable statement for input 'SHOW CREATE FUNCTION'.
> exec
| DROP FUNCTION dump_gap_fn(INT)
< ok 0 0

== TestDumpGaps/global-function-definition default#1
> exec
| CREATE GLOBAL FUNCTION dump_gap_global(INT) RETURNS INT PROPERTIES("type" = "Python", "file" = "file:///data/deploy/starrocks/fe/conf/fe.conf", "symbol" = "f", "input_type" = "INT");
< ok 0 0
> exec
|
| CREATE VIEW calls_global (g) AS SELECT dump_gap_global(1)
< ok 0 0
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_gap_global_function
< result
< column "SCHEMA_NAME" "VARCHAR"
< row
: bytes
| omni_dump_gap_global_function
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_global_function'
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
| calls_global
: bytes
| g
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_global_function'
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
| calls_global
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_global_function'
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
| calls_global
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
| SHOW CREATE VIEW `omni_dump_gap_global_function`.`calls_global`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| calls_global
: bytes
| CREATE VIEW `calls_global` (`g`) SECURITY NONE AS SELECT dump_gap_global(1) AS `dump_gap_global(1)`;
: bytes
| utf8
: bytes
| utf8_general_ci
> query
| SHOW CREATE GLOBAL FUNCTION dump_gap_global(INT)
< error
| 1064 HY000 Getting syntax error at line 1, column 12. Detail message: No viable statement for input 'SHOW CREATE GLOBAL'.

== TestDumpGaps/materialized-view-index-properties default#1
> exec
| CREATE TABLE t (
| 	k INT,
| 	s VARCHAR(20)
| ) ENGINE=OLAP
| DUPLICATE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
| CREATE MATERIALIZED VIEW mv (k, s, INDEX i (s) USING NGRAMBF ("gram_num" = "4"))
| REFRESH DEFERRED MANUAL
| PROPERTIES("replication_num" = "1")
| AS SELECT k, s FROM t
< ok 0 0
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_gap_mv_index
< result
< column "SCHEMA_NAME" "VARCHAR"
< row
: bytes
| omni_dump_gap_mv_index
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_mv_index'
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
| mv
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
| mv
: bytes
| s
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
| t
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
| t
: bytes
| s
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_mv_index'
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
| mv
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
| t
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_mv_index'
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
| mv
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
| t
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
> query
| SHOW CREATE TABLE `omni_dump_gap_mv_index`.`t`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_gap_mv_index`.`mv`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `k` int(11) NULL COMMENT "",
|   `s` varchar(20) NULL COMMENT ""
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
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| mv
: bytes
| CREATE MATERIALIZED VIEW `mv` (`k`, `s`,
|   INDEX i (`s`) USING NGRAMBF COMMENT '')
| DISTRIBUTED BY RANDOM
| REFRESH DEFERRED MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `t`.`k`, `t`.`s`
| FROM `omni_dump_gap_mv_index`.`t`;

== TestDumpGaps/rollup default#1
> exec
| CREATE TABLE r (
| 	k INT NOT NULL,
| 	v INT NULL,
| 	d DATETIME NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 1
| ROLLUP (r1 (v, k))
| PROPERTIES("replication_num" = "1")
< ok 0 0
> query
| DESC `omni_dump_gap_rollup`.`r` ALL
< result
< column "IndexName" "VARCHAR"
< column "IndexKeysType" "VARCHAR"
< column "Field" "VARCHAR"
< column "Type" "VARCHAR"
< column "Null" "VARCHAR"
< column "Key" "VARCHAR"
< column "Default" "VARCHAR"
< column "Extra" "VARCHAR"
< row
: bytes
| r
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| NO
: bytes
| true
: null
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
| YES
: bytes
| false
: null
: bytes
| NONE
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| datetime
: bytes
| YES
: bytes
| false
: null
: bytes
| NONE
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
< row
: bytes
| r1
: bytes
| DUP_KEYS
: bytes
| v
: bytes
| int
: bytes
| YES
: bytes
| true
: null
: bytes
| NONE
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
| NO
: bytes
| true
: null
: bytes
|
> query ^
< result
< column "IndexName" "VARCHAR"
< column "IndexKeysType" "VARCHAR"
< column "Field" "VARCHAR"
< column "Type" "VARCHAR"
< column "Null" "VARCHAR"
< column "Key" "VARCHAR"
< column "Default" "VARCHAR"
< column "Extra" "VARCHAR"
< row
: bytes
| r
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| NO
: bytes
| true
: null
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
| YES
: bytes
| false
: null
: bytes
| NONE
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| datetime
: bytes
| YES
: bytes
| false
: null
: bytes
| NONE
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
< row
: bytes
| r1
: bytes
| DUP_KEYS
: bytes
| v
: bytes
| int
: bytes
| YES
: bytes
| true
: null
: bytes
| NONE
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
| NO
: bytes
| true
: null
: bytes
|
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_gap_rollup`.`r1`
< error
| 1064 HY000 Getting analyzing error. Detail message: Table r1 is not found.
> query
| SHOW CREATE MATERIALIZED VIEW `r1` ON `omni_dump_gap_rollup`.`r`
< error
| 1064 HY000 Getting syntax error at line 1, column 35. Detail message: Unexpected input 'ON', the most similar input is {<EOF>, ';'}.
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_gap_rollup
< result
< column "SCHEMA_NAME" "VARCHAR"
< row
: bytes
| omni_dump_gap_rollup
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_rollup'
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
| r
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
| r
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
| r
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_rollup'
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
| r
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_rollup'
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
| r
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
> query
| SHOW CREATE TABLE `omni_dump_gap_rollup`.`r`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| r
: bytes
| CREATE TABLE `r` (
|   `k` int(11) NOT NULL COMMENT "",
|   `v` int(11) NULL COMMENT "",
|   `d` datetime NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| PROPERTIES (
| "compression" = "LZ4",
| "fast_schema_evolution" = "true",
| "replicated_storage" = "true",
| "replication_num" = "1"
| );
> exec
| CREATE DATABASE `omni_dump_gap_rollup_apply`
< ok 0 0
> exec
| USE `omni_dump_gap_rollup_apply`
< ok 0 0
> exec
| CREATE TABLE `omni_dump_gap_rollup_apply`.`r` (k INT NOT NULL, v INT NULL, d DATETIME NULL) ENGINE=OLAP DUPLICATE KEY(k) DISTRIBUTED BY HASH(k) BUCKETS 1 PROPERTIES("replication_num" = "1")
< ok 0 0
> exec
| create materialized view r1 as select v,k from r group by v,k
< ok 0 0
> exec
| USE `omni_dump_gap_rollup`
< ok 0 0
> query
| DESC `omni_dump_gap_rollup_apply`.`r` ALL
< result
< column "IndexName" "VARCHAR"
< column "IndexKeysType" "VARCHAR"
< column "Field" "VARCHAR"
< column "Type" "VARCHAR"
< column "Null" "VARCHAR"
< column "Key" "VARCHAR"
< column "Default" "VARCHAR"
< column "Extra" "VARCHAR"
< row
: bytes
| r
: bytes
| DUP_KEYS
: bytes
| k
: bytes
| int
: bytes
| NO
: bytes
| true
: null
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
| YES
: bytes
| false
: null
: bytes
| NONE
< row
: bytes
|
: bytes
|
: bytes
| d
: bytes
| datetime
: bytes
| YES
: bytes
| false
: null
: bytes
| NONE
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
< row
: bytes
| r1
: bytes
| AGG_KEYS
: bytes
| v
: bytes
| int
: bytes
| YES
: bytes
| true
: null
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
| NO
: bytes
| true
: null
: bytes
|
> exec
| DROP DATABASE `omni_dump_gap_rollup_apply`
< ok 0 0

== TestDumpGaps/view-definition-database-qualifier default#1
> exec
| CREATE TABLE t (
| 	k INT NOT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(k)
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1");
< ok 0 0
> exec
|
| CREATE MATERIALIZED VIEW mv
| DISTRIBUTED BY HASH(k) BUCKETS 1
| PROPERTIES("replication_num" = "1")
| AS SELECT k FROM t;
< ok 0 0
> exec
|
| CREATE VIEW v (k) AS SELECT k FROM t
< ok 0 0
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_gap_relocate
< result
< column "SCHEMA_NAME" "VARCHAR"
< row
: bytes
| omni_dump_gap_relocate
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_relocate'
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
| mv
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
| t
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
| v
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_relocate'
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
| mv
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
| t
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
| v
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_relocate'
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
| mv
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
| t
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
| v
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
| SHOW CREATE TABLE `omni_dump_gap_relocate`.`t`;
| SHOW CREATE VIEW `omni_dump_gap_relocate`.`v`;
| SHOW CREATE MATERIALIZED VIEW `omni_dump_gap_relocate`.`mv`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `k` int(11) NOT NULL COMMENT ""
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
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v
: bytes
| CREATE VIEW `v` (`k`) SECURITY NONE AS SELECT `omni_dump_gap_relocate`.`t`.`k`
| FROM `omni_dump_gap_relocate`.`t`;
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| mv
: bytes
| CREATE MATERIALIZED VIEW `mv` (`k`)
| DISTRIBUTED BY HASH(`k`) BUCKETS 1 
| REFRESH MANUAL
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `t`.`k`
| FROM `omni_dump_gap_relocate`.`t`;
