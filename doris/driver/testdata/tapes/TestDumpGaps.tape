-- pin: default dyrnq/doris:3.1.4 sha256:88f99819c0877567b77d78cc8367f0e2dd4b6c1602fe17c6f4b1e332d8e315dd 3.1.4-rc02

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
| r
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
| r1
: bytes
| DUP_KEYS
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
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
| SHOW CREATE MATERIALIZED VIEW r1 ON `omni_dump_gap_rollup`.`r`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_gap_rollup
< result
< column "SCHEMA_NAME" "CHAR"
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
| SELECT Name FROM mv_infos("database"="omni_dump_gap_rollup") ORDER BY Name
< result
< column "Name" "TEXT"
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
| r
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
> query
| SELECT SPECIFIC_NAME FROM information_schema.routines WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE = 'PROCEDURE' ORDER BY SPECIFIC_NAME
: string
| omni_dump_gap_rollup
< result
< column "SPECIFIC_NAME" "CHAR"
> query
| SHOW CREATE TABLE `omni_dump_gap_rollup`.`r`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| r
: bytes
| CREATE TABLE `r` (
|   `k` int NOT NULL,
|   `v` int NULL,
|   `d` datetime NULL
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
| DESC `omni_dump_gap_rollup`.`r` ALL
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
| r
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
| r1
: bytes
| DUP_KEYS
: bytes
| v
: bytes
| int
: bytes
| int
: bytes
| Yes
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
| SHOW CREATE MATERIALIZED VIEW `r1` ON `omni_dump_gap_rollup`.`r`
< result
< column "TableName" "CHAR"
< column "ViewName" "CHAR"
< column "CreateStmt" "CHAR"
> query
| SHOW FULL FUNCTIONS FROM `omni_dump_gap_rollup`
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"

== TestDumpGaps/variadic-function default#1
> exec
| CREATE ALIAS FUNCTION dump_gap_arity(INT, ...) WITH PARAMETER(a) AS abs(a)
< ok 0 0
> query
| SHOW FULL FUNCTIONS FROM `omni_dump_gap_variadic`
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
< row
: bytes
| dump_gap_arity(int...)
: bytes
| VARCHAR
: bytes
| Alias
: bytes
| NULL
: bytes
| {"parameter":"a","origin_function":"abs(`a`)"}
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_dump_gap_variadic
< result
< column "SCHEMA_NAME" "CHAR"
< row
: bytes
| omni_dump_gap_variadic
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_variadic'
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
> query
| SELECT Name FROM mv_infos("database"="omni_dump_gap_variadic") ORDER BY Name
< result
< column "Name" "TEXT"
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
| 		WHERE TABLE_SCHEMA = 'omni_dump_gap_variadic'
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
> query
| SELECT SPECIFIC_NAME FROM information_schema.routines WHERE ROUTINE_SCHEMA = ? AND ROUTINE_TYPE = 'PROCEDURE' ORDER BY SPECIFIC_NAME
: string
| omni_dump_gap_variadic
< result
< column "SPECIFIC_NAME" "CHAR"
> query
| SHOW FULL FUNCTIONS FROM `omni_dump_gap_variadic`
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
< row
: bytes
| dump_gap_arity(int...)
: bytes
| VARCHAR
: bytes
| Alias
: bytes
| NULL
: bytes
| {"parameter":"a","origin_function":"abs(`a`)"}
> query
| SHOW CREATE FUNCTION dump_gap_arity(int, ...)
< result
< column "Function Signature" "CHAR"
< column "Create Function" "CHAR"
< row
: bytes
| dump_gap_arity(int...)
: bytes
| CREATE ALIAS FUNCTION dump_gap_arity(int...) WITH PARAMETER(a) AS abs(`a`);
> query
| SHOW CREATE FUNCTION dump_gap_arity(int...)
< error
| 1105 HY000 errCode = 2, detailMessage = 
| extraneous input '...' expecting ')'(line 1, pos 39)
|
> exec
| DROP FUNCTION dump_gap_arity(int, ...)
< ok 0 0
> exec
| CREATE ALIAS FUNCTION dump_gap_arity(int...) WITH PARAMETER(a) AS abs(`a`);
< error
| 1105 HY000 errCode = 2, detailMessage = 
| extraneous input '...' expecting ')'(line 1, pos 40)
|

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
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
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
< column "SCHEMA_NAME" "CHAR"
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
| SELECT Name FROM mv_infos("database"="omni_dump_gap_relocate") ORDER BY Name
< result
< column "Name" "TEXT"
< row
: bytes
| mv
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
| mv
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
| t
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
| v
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
| omni_dump_gap_relocate
< result
< column "SPECIFIC_NAME" "CHAR"
> query
| SHOW CREATE TABLE `omni_dump_gap_relocate`.`t`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `k` int NOT NULL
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
| SHOW CREATE VIEW `omni_dump_gap_relocate`.`v`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| v
: bytes
| CREATE VIEW `v`
| (k)
|  AS SELECT `internal`.`omni_dump_gap_relocate`.`t`.`k` AS `k` FROM `internal`.`omni_dump_gap_relocate`.`t`;
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE MATERIALIZED VIEW `omni_dump_gap_relocate`.`mv`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| mv
: bytes
| CREATE MATERIALIZED VIEW mv
| (k)
| BUILD DEFERRED REFRESH COMPLETE ON MANUAL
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
| )
| AS SELECT `internal`.`omni_dump_gap_relocate`.`t`.`k` FROM `internal`.`omni_dump_gap_relocate`.`t`
> query
| DESC `omni_dump_gap_relocate`.`t` ALL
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
| t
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
> query
| SHOW FULL FUNCTIONS FROM `omni_dump_gap_relocate`
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
