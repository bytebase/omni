-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8
-- pin: mariadb1011 mariadb:10.11.19 sha256:7d829180b5b2a9ba74f6242876ab401a0d7dd338a807e522ef92bc9698760f20 mariadb-10.11.19

== TestSystemVersioningAndPeriodsRoundTrip/default default#1
> exec
| CREATE TABLE sv (id INT, a INT INVISIBLE WITHOUT SYSTEM VERSIONING, b INT,
| 	rs TIMESTAMP(6) GENERATED ALWAYS AS ROW START, re TIMESTAMP(6) GENERATED ALWAYS AS ROW END,
| 	PERIOD FOR SYSTEM_TIME (rs, re), PRIMARY KEY (id)) WITH SYSTEM VERSIONING;
< ok 0 0
> exec
| CREATE TABLE stay (id INT, ds DATE, de DATE, v INT, CONSTRAINT own CHECK (ds < de), PERIOD FOR app (ds, de),
| 	PRIMARY KEY (id, app WITHOUT OVERLAPS), UNIQUE KEY uk (v, app WITHOUT OVERLAPS), UNIQUE KEY plain (v, de, ds));
< ok 0 0
> exec
| CREATE TABLE hist (id INT) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS '2024-01-01 00:00:00' PARTITIONS 3;
< ok 0 0
> exec
| CREATE TABLE lim (id INT NOT NULL) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME LIMIT 100
| 	SUBPARTITION BY KEY (id) SUBPARTITIONS 2 (PARTITION ph HISTORY, PARTITION pc CURRENT);
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 11.8.8-MariaDB-ubu2404
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			INDEX_NAME,
| 			COLUMN_NAME,
| 			COLLATION,
| 			IFNULL(SUB_PART, -1),
| 			SEQ_IN_INDEX,
| 			INDEX_TYPE,
| 			NON_UNIQUE,
| 			INDEX_COMMENT,
| 			IGNORED
| 		FROM information_schema.STATISTICS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "INDEX_COMMENT" "VARCHAR" "string"
< column "IGNORED" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| plain
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| re
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED BIGINT" "uint64"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "LONGBLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| id
: uint64 1
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| lim
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| ds
: uint64 2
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| de
: uint64 3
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| v
: uint64 4
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| a
: uint64 2
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
| INVISIBLE, WITHOUT SYSTEM VERSIONING
< row
: bytes
| sv
: bytes
| b
: uint64 3
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| rs
: uint64 4
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW START
: bytes
| STORED GENERATED
< row
: bytes
| sv
: bytes
| re
: uint64 5
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW END
: bytes
| STORED GENERATED
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				CONSTRAINT_NAME,
| 				CHECK_CLAUSE
| 			FROM information_schema.CHECK_CONSTRAINTS
| 			WHERE CONSTRAINT_SCHEMA = ?
| 			ORDER BY TABLE_NAME, CONSTRAINT_NAME
| 		
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< row
: bytes
| stay
: bytes
| app
: bytes
| `ds` < `de`
< row
: bytes
| stay
: bytes
| own
: bytes
| `ds` < `de`
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
< column "ACTION_STATEMENT" "TEXT"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "VARCHAR" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR" "string"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "MATCH_OPTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| p0
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-02-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| p1
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-03-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| pn
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`hist`;
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`lim`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| CREATE TABLE `hist` (
|   `id` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00'
| PARTITIONS 3
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| lim
: bytes
| CREATE TABLE `lim` (
|   `id` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME LIMIT 100
| SUBPARTITION BY KEY (`id`)
| SUBPARTITIONS 2
| (PARTITION `ph` HISTORY ENGINE = InnoDB,
|  PARTITION `pc` CURRENT ENGINE = InnoDB)
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ?
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| omni_versioning_roundtrip
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "LONGTEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "VARCHAR" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "TEXT" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 3
: bytes
| 49152
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
|
< row
: bytes
| lim
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 4
: bytes
| 65536
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
|
< row
: bytes
| stay
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
|
< row
: bytes
| sv
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`stay`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| CREATE TABLE `stay` (
|   `id` int(11) NOT NULL,
|   `ds` date NOT NULL,
|   `de` date NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PERIOD FOR `app` (`ds`, `de`),
|   PRIMARY KEY (`id`,`app` WITHOUT OVERLAPS),
|   UNIQUE KEY `uk` (`v`,`app` WITHOUT OVERLAPS),
|   UNIQUE KEY `plain` (`v`,`de`,`ds`),
|   CONSTRAINT `own` CHECK (`ds` < `de`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_versioning_roundtrip
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> exec
| DROP DATABASE `omni_versioning_roundtrip`
< ok 4 0
> exec
| CREATE DATABASE `omni_versioning_roundtrip`
< ok 1 0
> exec
| USE `omni_versioning_roundtrip`
< ok 0 0
> exec
| SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO'
< ok 0 0
> exec
| SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0
< ok 0 0
> exec
| SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0
< ok 0 0
> exec
| SET @OLD_EXPLICIT_DEFAULTS_FOR_TIMESTAMP=@@EXPLICIT_DEFAULTS_FOR_TIMESTAMP, EXPLICIT_DEFAULTS_FOR_TIMESTAMP=1
< ok 0 0
> exec
| CREATE TABLE `hist` (
|   `id` int DEFAULT NULL
| ) ENGINE=InnoDB COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING
| PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00'
| PARTITIONS 3
< ok 0 0
> exec
| CREATE TABLE `lim` (
|   `id` int NOT NULL
| ) ENGINE=InnoDB COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING
| PARTITION BY SYSTEM_TIME LIMIT 100
| SUBPARTITION BY KEY (`id`)
| SUBPARTITIONS 2
| (PARTITION `ph` HISTORY ENGINE=InnoDB,
|  PARTITION `pc` CURRENT ENGINE=InnoDB)
< ok 0 0
> exec
| CREATE TABLE `stay` (
|   `id` int NOT NULL,
|   `ds` date NOT NULL,
|   `de` date NOT NULL,
|   `v` int DEFAULT NULL,
|   PERIOD FOR `app` (`ds`, `de`),
|   PRIMARY KEY (`id`, `app` WITHOUT OVERLAPS),
|   UNIQUE KEY `plain` (`v`, `de`, `ds`),
|   UNIQUE KEY `uk` (`v`, `app` WITHOUT OVERLAPS),
|   CONSTRAINT `own` CHECK (`ds` < `de`)
| ) ENGINE=InnoDB COLLATE=utf8mb4_uca1400_ai_ci
< ok 0 0
> exec
| CREATE TABLE `sv` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL WITHOUT SYSTEM VERSIONING INVISIBLE,
|   `b` int DEFAULT NULL,
|   `rs` timestamp(6) GENERATED ALWAYS AS ROW START NOT NULL,
|   `re` timestamp(6) GENERATED ALWAYS AS ROW END NOT NULL,
|   PERIOD FOR SYSTEM_TIME (`rs`, `re`),
|   PRIMARY KEY (`id`, `re`)
| ) ENGINE=InnoDB COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING
< ok 0 0
> exec
| SET EXPLICIT_DEFAULTS_FOR_TIMESTAMP=@OLD_EXPLICIT_DEFAULTS_FOR_TIMESTAMP
< ok 0 0
> exec
| SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS
< ok 0 0
> exec
| SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS
< ok 0 0
> exec
| SET SQL_MODE=@OLD_SQL_MODE
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 11.8.8-MariaDB-ubu2404
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			INDEX_NAME,
| 			COLUMN_NAME,
| 			COLLATION,
| 			IFNULL(SUB_PART, -1),
| 			SEQ_IN_INDEX,
| 			INDEX_TYPE,
| 			NON_UNIQUE,
| 			INDEX_COMMENT,
| 			IGNORED
| 		FROM information_schema.STATISTICS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "INDEX_COMMENT" "VARCHAR" "string"
< column "IGNORED" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| plain
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| re
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED BIGINT" "uint64"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "LONGBLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| id
: uint64 1
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| lim
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| ds
: uint64 2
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| de
: uint64 3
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| v
: uint64 4
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| a
: uint64 2
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
| INVISIBLE, WITHOUT SYSTEM VERSIONING
< row
: bytes
| sv
: bytes
| b
: uint64 3
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| rs
: uint64 4
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW START
: bytes
| STORED GENERATED
< row
: bytes
| sv
: bytes
| re
: uint64 5
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW END
: bytes
| STORED GENERATED
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				CONSTRAINT_NAME,
| 				CHECK_CLAUSE
| 			FROM information_schema.CHECK_CONSTRAINTS
| 			WHERE CONSTRAINT_SCHEMA = ?
| 			ORDER BY TABLE_NAME, CONSTRAINT_NAME
| 		
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< row
: bytes
| stay
: bytes
| app
: bytes
| `ds` < `de`
< row
: bytes
| stay
: bytes
| own
: bytes
| `ds` < `de`
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
< column "ACTION_STATEMENT" "TEXT"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "VARCHAR" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR" "string"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "MATCH_OPTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| p0
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-02-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| p1
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-03-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| pn
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`hist`;
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`lim`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| CREATE TABLE `hist` (
|   `id` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00'
| PARTITIONS 3
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| lim
: bytes
| CREATE TABLE `lim` (
|   `id` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME LIMIT 100
| SUBPARTITION BY KEY (`id`)
| SUBPARTITIONS 2
| (PARTITION `ph` HISTORY ENGINE = InnoDB,
|  PARTITION `pc` CURRENT ENGINE = InnoDB)
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ?
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| omni_versioning_roundtrip
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "LONGTEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "VARCHAR" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "TEXT" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 3
: bytes
| 49152
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
|
< row
: bytes
| lim
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 4
: bytes
| 65536
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
|
< row
: bytes
| stay
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
|
< row
: bytes
| sv
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`stay`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| CREATE TABLE `stay` (
|   `id` int(11) NOT NULL,
|   `ds` date NOT NULL,
|   `de` date NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PERIOD FOR `app` (`ds`, `de`),
|   PRIMARY KEY (`id`,`app` WITHOUT OVERLAPS),
|   UNIQUE KEY `plain` (`v`,`de`,`ds`),
|   UNIQUE KEY `uk` (`v`,`app` WITHOUT OVERLAPS),
|   CONSTRAINT `own` CHECK (`ds` < `de`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_versioning_roundtrip
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0

== TestSystemVersioningAndPeriodsRoundTrip/default default#2
> exec
| CREATE TABLE sv (id INT PRIMARY KEY, a INT, b INT);
< ok 0 0
> exec
| CREATE TABLE stay (id INT NOT NULL, ds DATE NOT NULL, de DATE NOT NULL, v INT, CONSTRAINT own CHECK (ds < de));
< ok 0 0
> exec
| CREATE TABLE hist (id INT) WITH SYSTEM VERSIONING;
< ok 0 0
> exec
| CREATE TABLE lim (id INT NOT NULL) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME LIMIT 10;
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 11.8.8-MariaDB-ubu2404
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			INDEX_NAME,
| 			COLUMN_NAME,
| 			COLLATION,
| 			IFNULL(SUB_PART, -1),
| 			SEQ_IN_INDEX,
| 			INDEX_TYPE,
| 			NON_UNIQUE,
| 			INDEX_COMMENT,
| 			IGNORED
| 		FROM information_schema.STATISTICS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "INDEX_COMMENT" "VARCHAR" "string"
< column "IGNORED" "VARCHAR" "string"
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED BIGINT" "uint64"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "LONGBLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| id
: uint64 1
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| lim
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| ds
: uint64 2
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| de
: uint64 3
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| v
: uint64 4
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| a
: uint64 2
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| b
: uint64 3
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				CONSTRAINT_NAME,
| 				CHECK_CLAUSE
| 			FROM information_schema.CHECK_CONSTRAINTS
| 			WHERE CONSTRAINT_SCHEMA = ?
| 			ORDER BY TABLE_NAME, CONSTRAINT_NAME
| 		
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< row
: bytes
| stay
: bytes
| own
: bytes
| `ds` < `de`
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
< column "ACTION_STATEMENT" "TEXT"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "VARCHAR" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR" "string"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "MATCH_OPTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "VARCHAR" "string"
< row
: bytes
| lim
: bytes
| p0
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: null
: bytes
|
< row
: bytes
| lim
: bytes
| pn
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| CURRENT
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`lim`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| lim
: bytes
| CREATE TABLE `lim` (
|   `id` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME LIMIT 10
| PARTITIONS 2
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ?
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| omni_versioning_roundtrip
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "LONGTEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "VARCHAR" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "TEXT" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
|
< row
: bytes
| lim
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 2
: bytes
| 32768
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
|
< row
: bytes
| stay
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
|
< row
: bytes
| sv
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`stay`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| CREATE TABLE `stay` (
|   `id` int(11) NOT NULL,
|   `ds` date NOT NULL,
|   `de` date NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   CONSTRAINT `own` CHECK (`ds` < `de`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_versioning_roundtrip
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> exec
| SET @saved_explicit_defaults_for_timestamp = @@explicit_defaults_for_timestamp, explicit_defaults_for_timestamp = 1;
< ok 0 0
> exec
|
| SET @@system_versioning_alter_history = KEEP;
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`sv` DROP PRIMARY KEY;
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`sv` ADD COLUMN `rs` timestamp(6) GENERATED ALWAYS AS ROW START, ADD COLUMN `re` timestamp(6) GENERATED ALWAYS AS ROW END, ADD PERIOD FOR SYSTEM_TIME (`rs`, `re`), ADD SYSTEM VERSIONING;
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`sv` MODIFY COLUMN `a` int(11) DEFAULT NULL WITHOUT SYSTEM VERSIONING INVISIBLE;
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`stay` ADD PERIOD FOR `app` (`ds`, `de`);
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`stay` ADD PRIMARY KEY (`id`,`app` WITHOUT OVERLAPS);
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`stay` ADD UNIQUE KEY `plain` (`v`,`de`,`ds`);
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`stay` ADD UNIQUE KEY `uk` (`v`,`app` WITHOUT OVERLAPS);
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`sv` ADD PRIMARY KEY (`id`,`re`);
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`hist`  PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00'
| PARTITIONS 3;
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`lim`  PARTITION BY SYSTEM_TIME LIMIT 100
| SUBPARTITION BY KEY (`id`)
| SUBPARTITIONS 2
| (PARTITION `ph` HISTORY ENGINE = innodb,
|  PARTITION `pc` CURRENT ENGINE = innodb);
< ok 0 0
> exec
|
| SET explicit_defaults_for_timestamp = @saved_explicit_defaults_for_timestamp
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 11.8.8-MariaDB-ubu2404
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			INDEX_NAME,
| 			COLUMN_NAME,
| 			COLLATION,
| 			IFNULL(SUB_PART, -1),
| 			SEQ_IN_INDEX,
| 			INDEX_TYPE,
| 			NON_UNIQUE,
| 			INDEX_COMMENT,
| 			IGNORED
| 		FROM information_schema.STATISTICS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "INDEX_COMMENT" "VARCHAR" "string"
< column "IGNORED" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| plain
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| re
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED BIGINT" "uint64"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "LONGBLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| id
: uint64 1
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| lim
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| ds
: uint64 2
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| de
: uint64 3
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| v
: uint64 4
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| a
: uint64 2
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
| INVISIBLE, WITHOUT SYSTEM VERSIONING
< row
: bytes
| sv
: bytes
| b
: uint64 3
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| rs
: uint64 4
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW START
: bytes
| STORED GENERATED
< row
: bytes
| sv
: bytes
| re
: uint64 5
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW END
: bytes
| STORED GENERATED
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				CONSTRAINT_NAME,
| 				CHECK_CLAUSE
| 			FROM information_schema.CHECK_CONSTRAINTS
| 			WHERE CONSTRAINT_SCHEMA = ?
| 			ORDER BY TABLE_NAME, CONSTRAINT_NAME
| 		
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< row
: bytes
| stay
: bytes
| app
: bytes
| `ds` < `de`
< row
: bytes
| stay
: bytes
| own
: bytes
| `ds` < `de`
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
< column "ACTION_STATEMENT" "TEXT"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "VARCHAR" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR" "string"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "MATCH_OPTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| p0
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-02-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| p1
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-03-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| pn
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`hist`;
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`lim`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| CREATE TABLE `hist` (
|   `id` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00'
| PARTITIONS 3
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| lim
: bytes
| CREATE TABLE `lim` (
|   `id` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME LIMIT 100
| SUBPARTITION BY KEY (`id`)
| SUBPARTITIONS 2
| (PARTITION `ph` HISTORY ENGINE = InnoDB,
|  PARTITION `pc` CURRENT ENGINE = InnoDB)
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ?
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| omni_versioning_roundtrip
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "LONGTEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "VARCHAR" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "TEXT" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 3
: bytes
| 49152
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
|
< row
: bytes
| lim
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 4
: bytes
| 65536
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
|
< row
: bytes
| stay
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
|
< row
: bytes
| sv
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`stay`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| CREATE TABLE `stay` (
|   `id` int(11) NOT NULL,
|   `ds` date NOT NULL,
|   `de` date NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PERIOD FOR `app` (`ds`, `de`),
|   PRIMARY KEY (`id`,`app` WITHOUT OVERLAPS),
|   UNIQUE KEY `plain` (`v`,`de`,`ds`),
|   UNIQUE KEY `uk` (`v`,`app` WITHOUT OVERLAPS),
|   CONSTRAINT `own` CHECK (`ds` < `de`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_versioning_roundtrip
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0

== TestSystemVersioningAndPeriodsRoundTrip/mariadb1011 mariadb1011#1
> exec
| CREATE TABLE sv (id INT, a INT INVISIBLE WITHOUT SYSTEM VERSIONING, b INT,
| 	rs TIMESTAMP(6) GENERATED ALWAYS AS ROW START, re TIMESTAMP(6) GENERATED ALWAYS AS ROW END,
| 	PERIOD FOR SYSTEM_TIME (rs, re), PRIMARY KEY (id)) WITH SYSTEM VERSIONING;
< ok 0 0
> exec
| CREATE TABLE stay (id INT, ds DATE, de DATE, v INT, CONSTRAINT own CHECK (ds < de), PERIOD FOR app (ds, de),
| 	PRIMARY KEY (id, app WITHOUT OVERLAPS), UNIQUE KEY uk (v, app WITHOUT OVERLAPS), UNIQUE KEY plain (v, de, ds));
< ok 0 0
> exec
| CREATE TABLE hist (id INT) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS '2024-01-01 00:00:00' PARTITIONS 3;
< ok 0 0
> exec
| CREATE TABLE lim (id INT NOT NULL) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME LIMIT 100
| 	SUBPARTITION BY KEY (id) SUBPARTITIONS 2 (PARTITION ph HISTORY, PARTITION pc CURRENT);
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 10.11.19-MariaDB-ubu2204
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			INDEX_NAME,
| 			COLUMN_NAME,
| 			COLLATION,
| 			IFNULL(SUB_PART, -1),
| 			SEQ_IN_INDEX,
| 			INDEX_TYPE,
| 			NON_UNIQUE,
| 			INDEX_COMMENT,
| 			IGNORED
| 		FROM information_schema.STATISTICS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "INDEX_COMMENT" "VARCHAR" "string"
< column "IGNORED" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| plain
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| re
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED BIGINT" "uint64"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "LONGBLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| id
: uint64 1
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| lim
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| ds
: uint64 2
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| de
: uint64 3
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| v
: uint64 4
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| a
: uint64 2
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
| INVISIBLE, WITHOUT SYSTEM VERSIONING
< row
: bytes
| sv
: bytes
| b
: uint64 3
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| rs
: uint64 4
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW START
: bytes
| STORED GENERATED
< row
: bytes
| sv
: bytes
| re
: uint64 5
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW END
: bytes
| STORED GENERATED
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				CONSTRAINT_NAME,
| 				CHECK_CLAUSE
| 			FROM information_schema.CHECK_CONSTRAINTS
| 			WHERE CONSTRAINT_SCHEMA = ?
| 			ORDER BY TABLE_NAME, CONSTRAINT_NAME
| 		
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< row
: bytes
| stay
: bytes
| app
: bytes
| `ds` < `de`
< row
: bytes
| stay
: bytes
| own
: bytes
| `ds` < `de`
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
< column "ACTION_STATEMENT" "TEXT"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "VARCHAR" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR" "string"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "MATCH_OPTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| p0
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-02-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| p1
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-03-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| pn
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`hist`;
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`lim`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| CREATE TABLE `hist` (
|   `id` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00'
| PARTITIONS 3
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| lim
: bytes
| CREATE TABLE `lim` (
|   `id` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME LIMIT 100
| SUBPARTITION BY KEY (`id`)
| SUBPARTITIONS 2
| (PARTITION `ph` HISTORY ENGINE = InnoDB,
|  PARTITION `pc` CURRENT ENGINE = InnoDB)
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ?
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| omni_versioning_roundtrip
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "LONGTEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "VARCHAR" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "TEXT" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 3
: bytes
| 49152
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| lim
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 4
: bytes
| 65536
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| stay
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| sv
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`stay`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| CREATE TABLE `stay` (
|   `id` int(11) NOT NULL,
|   `ds` date NOT NULL,
|   `de` date NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PERIOD FOR `app` (`ds`, `de`),
|   PRIMARY KEY (`id`,`app` WITHOUT OVERLAPS),
|   UNIQUE KEY `uk` (`v`,`app` WITHOUT OVERLAPS),
|   UNIQUE KEY `plain` (`v`,`de`,`ds`),
|   CONSTRAINT `own` CHECK (`ds` < `de`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_versioning_roundtrip
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> exec
| DROP DATABASE `omni_versioning_roundtrip`
< ok 4 0
> exec
| CREATE DATABASE `omni_versioning_roundtrip`
< ok 1 0
> exec
| USE `omni_versioning_roundtrip`
< ok 0 0
> exec
| SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO'
< ok 0 0
> exec
| SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0
< ok 0 0
> exec
| SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0
< ok 0 0
> exec
| SET @OLD_EXPLICIT_DEFAULTS_FOR_TIMESTAMP=@@EXPLICIT_DEFAULTS_FOR_TIMESTAMP, EXPLICIT_DEFAULTS_FOR_TIMESTAMP=1
< ok 0 0
> exec
| CREATE TABLE `hist` (
|   `id` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci WITH SYSTEM VERSIONING
| PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00'
| PARTITIONS 3
< ok 0 0
> exec
| CREATE TABLE `lim` (
|   `id` int NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci WITH SYSTEM VERSIONING
| PARTITION BY SYSTEM_TIME LIMIT 100
| SUBPARTITION BY KEY (`id`)
| SUBPARTITIONS 2
| (PARTITION `ph` HISTORY ENGINE=InnoDB,
|  PARTITION `pc` CURRENT ENGINE=InnoDB)
< ok 0 0
> exec
| CREATE TABLE `stay` (
|   `id` int NOT NULL,
|   `ds` date NOT NULL,
|   `de` date NOT NULL,
|   `v` int DEFAULT NULL,
|   PERIOD FOR `app` (`ds`, `de`),
|   PRIMARY KEY (`id`, `app` WITHOUT OVERLAPS),
|   UNIQUE KEY `plain` (`v`, `de`, `ds`),
|   UNIQUE KEY `uk` (`v`, `app` WITHOUT OVERLAPS),
|   CONSTRAINT `own` CHECK (`ds` < `de`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
< ok 0 0
> exec
| CREATE TABLE `sv` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL WITHOUT SYSTEM VERSIONING INVISIBLE,
|   `b` int DEFAULT NULL,
|   `rs` timestamp(6) GENERATED ALWAYS AS ROW START NOT NULL,
|   `re` timestamp(6) GENERATED ALWAYS AS ROW END NOT NULL,
|   PERIOD FOR SYSTEM_TIME (`rs`, `re`),
|   PRIMARY KEY (`id`, `re`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci WITH SYSTEM VERSIONING
< ok 0 0
> exec
| SET EXPLICIT_DEFAULTS_FOR_TIMESTAMP=@OLD_EXPLICIT_DEFAULTS_FOR_TIMESTAMP
< ok 0 0
> exec
| SET FOREIGN_KEY_CHECKS=@OLD_FOREIGN_KEY_CHECKS
< ok 0 0
> exec
| SET UNIQUE_CHECKS=@OLD_UNIQUE_CHECKS
< ok 0 0
> exec
| SET SQL_MODE=@OLD_SQL_MODE
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 10.11.19-MariaDB-ubu2204
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			INDEX_NAME,
| 			COLUMN_NAME,
| 			COLLATION,
| 			IFNULL(SUB_PART, -1),
| 			SEQ_IN_INDEX,
| 			INDEX_TYPE,
| 			NON_UNIQUE,
| 			INDEX_COMMENT,
| 			IGNORED
| 		FROM information_schema.STATISTICS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "INDEX_COMMENT" "VARCHAR" "string"
< column "IGNORED" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| plain
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| re
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED BIGINT" "uint64"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "LONGBLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| id
: uint64 1
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| lim
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| ds
: uint64 2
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| de
: uint64 3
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| v
: uint64 4
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| a
: uint64 2
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
| INVISIBLE, WITHOUT SYSTEM VERSIONING
< row
: bytes
| sv
: bytes
| b
: uint64 3
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| rs
: uint64 4
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW START
: bytes
| STORED GENERATED
< row
: bytes
| sv
: bytes
| re
: uint64 5
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW END
: bytes
| STORED GENERATED
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				CONSTRAINT_NAME,
| 				CHECK_CLAUSE
| 			FROM information_schema.CHECK_CONSTRAINTS
| 			WHERE CONSTRAINT_SCHEMA = ?
| 			ORDER BY TABLE_NAME, CONSTRAINT_NAME
| 		
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< row
: bytes
| stay
: bytes
| app
: bytes
| `ds` < `de`
< row
: bytes
| stay
: bytes
| own
: bytes
| `ds` < `de`
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
< column "ACTION_STATEMENT" "TEXT"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "VARCHAR" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR" "string"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "MATCH_OPTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| p0
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-02-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| p1
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-03-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| pn
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`hist`;
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`lim`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| CREATE TABLE `hist` (
|   `id` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00'
| PARTITIONS 3
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| lim
: bytes
| CREATE TABLE `lim` (
|   `id` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME LIMIT 100
| SUBPARTITION BY KEY (`id`)
| SUBPARTITIONS 2
| (PARTITION `ph` HISTORY ENGINE = InnoDB,
|  PARTITION `pc` CURRENT ENGINE = InnoDB)
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ?
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| omni_versioning_roundtrip
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "LONGTEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "VARCHAR" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "TEXT" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 3
: bytes
| 49152
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| lim
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 4
: bytes
| 65536
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| stay
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| sv
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`stay`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| CREATE TABLE `stay` (
|   `id` int(11) NOT NULL,
|   `ds` date NOT NULL,
|   `de` date NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PERIOD FOR `app` (`ds`, `de`),
|   PRIMARY KEY (`id`,`app` WITHOUT OVERLAPS),
|   UNIQUE KEY `plain` (`v`,`de`,`ds`),
|   UNIQUE KEY `uk` (`v`,`app` WITHOUT OVERLAPS),
|   CONSTRAINT `own` CHECK (`ds` < `de`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_versioning_roundtrip
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0

== TestSystemVersioningAndPeriodsRoundTrip/mariadb1011 mariadb1011#2
> exec
| CREATE TABLE sv (id INT PRIMARY KEY, a INT, b INT);
< ok 0 0
> exec
| CREATE TABLE stay (id INT NOT NULL, ds DATE NOT NULL, de DATE NOT NULL, v INT, CONSTRAINT own CHECK (ds < de));
< ok 0 0
> exec
| CREATE TABLE hist (id INT) WITH SYSTEM VERSIONING;
< ok 0 0
> exec
| CREATE TABLE lim (id INT NOT NULL) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME LIMIT 10;
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 10.11.19-MariaDB-ubu2204
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			INDEX_NAME,
| 			COLUMN_NAME,
| 			COLLATION,
| 			IFNULL(SUB_PART, -1),
| 			SEQ_IN_INDEX,
| 			INDEX_TYPE,
| 			NON_UNIQUE,
| 			INDEX_COMMENT,
| 			IGNORED
| 		FROM information_schema.STATISTICS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "INDEX_COMMENT" "VARCHAR" "string"
< column "IGNORED" "VARCHAR" "string"
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED BIGINT" "uint64"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "LONGBLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| id
: uint64 1
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| lim
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| ds
: uint64 2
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| de
: uint64 3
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| v
: uint64 4
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| a
: uint64 2
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| b
: uint64 3
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				CONSTRAINT_NAME,
| 				CHECK_CLAUSE
| 			FROM information_schema.CHECK_CONSTRAINTS
| 			WHERE CONSTRAINT_SCHEMA = ?
| 			ORDER BY TABLE_NAME, CONSTRAINT_NAME
| 		
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< row
: bytes
| stay
: bytes
| own
: bytes
| `ds` < `de`
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
< column "ACTION_STATEMENT" "TEXT"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "VARCHAR" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR" "string"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "MATCH_OPTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "VARCHAR" "string"
< row
: bytes
| lim
: bytes
| p0
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: null
: bytes
|
< row
: bytes
| lim
: bytes
| pn
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| CURRENT
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`lim`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| lim
: bytes
| CREATE TABLE `lim` (
|   `id` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME LIMIT 10
| PARTITIONS 2
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ?
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| omni_versioning_roundtrip
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "LONGTEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "VARCHAR" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "TEXT" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| lim
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 2
: bytes
| 32768
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| stay
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| sv
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`stay`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| CREATE TABLE `stay` (
|   `id` int(11) NOT NULL,
|   `ds` date NOT NULL,
|   `de` date NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   CONSTRAINT `own` CHECK (`ds` < `de`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_versioning_roundtrip
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> exec
| SET @saved_explicit_defaults_for_timestamp = @@explicit_defaults_for_timestamp, explicit_defaults_for_timestamp = 1;
< ok 0 0
> exec
|
| SET @@system_versioning_alter_history = KEEP;
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`sv` DROP PRIMARY KEY;
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`sv` ADD COLUMN `rs` timestamp(6) GENERATED ALWAYS AS ROW START, ADD COLUMN `re` timestamp(6) GENERATED ALWAYS AS ROW END, ADD PERIOD FOR SYSTEM_TIME (`rs`, `re`), ADD SYSTEM VERSIONING;
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`sv` MODIFY COLUMN `a` int(11) DEFAULT NULL WITHOUT SYSTEM VERSIONING INVISIBLE;
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`stay` ADD PERIOD FOR `app` (`ds`, `de`);
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`stay` ADD PRIMARY KEY (`id`,`app` WITHOUT OVERLAPS);
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`stay` ADD UNIQUE KEY `plain` (`v`,`de`,`ds`);
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`stay` ADD UNIQUE KEY `uk` (`v`,`app` WITHOUT OVERLAPS);
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`sv` ADD PRIMARY KEY (`id`,`re`);
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`hist`  PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00'
| PARTITIONS 3;
< ok 0 0
> exec
|
| ALTER TABLE `omni_versioning_roundtrip`.`lim`  PARTITION BY SYSTEM_TIME LIMIT 100
| SUBPARTITION BY KEY (`id`)
| SUBPARTITIONS 2
| (PARTITION `ph` HISTORY ENGINE = innodb,
|  PARTITION `pc` CURRENT ENGINE = innodb);
< ok 0 0
> exec
|
| SET explicit_defaults_for_timestamp = @saved_explicit_defaults_for_timestamp
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 10.11.19-MariaDB-ubu2204
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			INDEX_NAME,
| 			COLUMN_NAME,
| 			COLLATION,
| 			IFNULL(SUB_PART, -1),
| 			SEQ_IN_INDEX,
| 			INDEX_TYPE,
| 			NON_UNIQUE,
| 			INDEX_COMMENT,
| 			IGNORED
| 		FROM information_schema.STATISTICS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "SEQ_IN_INDEX" "UNSIGNED INT" "uint32"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "INDEX_COMMENT" "VARCHAR" "string"
< column "IGNORED" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| plain
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| plain
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| PRIMARY
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| v
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| de
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| stay
: bytes
| uk
: bytes
| ds
: bytes
| A
: int64 -1
: int64 3
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: int64 1
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
< row
: bytes
| sv
: bytes
| PRIMARY
: bytes
| re
: bytes
| A
: int64 -1
: int64 2
: bytes
| BTREE
: int64 0
: bytes
|
: bytes
| NO
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			IFNULL(COLUMN_NAME, ''),
| 			ORDINAL_POSITION,
| 			CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END,
| 			IS_NULLABLE,
| 			COLUMN_TYPE,
| 			IFNULL(CHARACTER_SET_NAME, ''),
| 			IFNULL(COLLATION_NAME, ''),
| 			QUOTE(COLUMN_COMMENT),
| 			convert(GENERATION_EXPRESSION using BINARY),
| 			EXTRA
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "UNSIGNED BIGINT" "uint64"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT" "string"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR" "string"
< column "convert(GENERATION_EXPRESSION using BINARY)" "LONGBLOB" "[]uint8"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| id
: uint64 1
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| lim
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| ds
: uint64 2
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| de
: uint64 3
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
| ''
: null
: bytes
|
< row
: bytes
| stay
: bytes
| v
: uint64 4
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| id
: uint64 1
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
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| a
: uint64 2
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
| INVISIBLE, WITHOUT SYSTEM VERSIONING
< row
: bytes
| sv
: bytes
| b
: uint64 3
: bytes
| 'NULL'
: bytes
| YES
: bytes
| int(11)
: bytes
|
: bytes
|
: bytes
| ''
: null
: bytes
|
< row
: bytes
| sv
: bytes
| rs
: uint64 4
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW START
: bytes
| STORED GENERATED
< row
: bytes
| sv
: bytes
| re
: uint64 5
: null
: bytes
| NO
: bytes
| timestamp(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
| ROW END
: bytes
| STORED GENERATED
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				CONSTRAINT_NAME,
| 				CHECK_CLAUSE
| 			FROM information_schema.CHECK_CONSTRAINTS
| 			WHERE CONSTRAINT_SCHEMA = ?
| 			ORDER BY TABLE_NAME, CONSTRAINT_NAME
| 		
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< row
: bytes
| stay
: bytes
| app
: bytes
| `ds` < `de`
< row
: bytes
| stay
: bytes
| own
: bytes
| `ds` < `de`
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
> query
|
| 	SELECT
| 		TRIGGER_NAME,
| 		EVENT_OBJECT_TABLE,
| 		EVENT_MANIPULATION,
| 		ACTION_TIMING,
| 		ACTION_STATEMENT,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.TRIGGERS
| 	WHERE EVENT_OBJECT_SCHEMA = ?
| 	ORDER BY EVENT_OBJECT_TABLE ASC, EVENT_MANIPULATION ASC, ACTION_TIMING ASC, ACTION_ORDER ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
< column "ACTION_STATEMENT" "TEXT"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 	SELECT
| 		EVENT_NAME,
| 		DEFINER,
| 		IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 		IFNULL(INTERVAL_VALUE, ''),
| 		IFNULL(INTERVAL_FIELD, ''),
| 		IFNULL(CAST(STARTS AS CHAR), ''),
| 		IFNULL(CAST(ENDS AS CHAR), ''),
| 		STATUS,
| 		ON_COMPLETION,
| 		EVENT_COMMENT,
| 		TIME_ZONE,
| 		SQL_MODE,
| 		CHARACTER_SET_CLIENT,
| 		COLLATION_CONNECTION
| 	FROM INFORMATION_SCHEMA.EVENTS
| 	WHERE EVENT_SCHEMA = ?
| 	ORDER BY EVENT_NAME ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "EVENT_NAME" "VARCHAR" "string"
< column "DEFINER" "VARCHAR" "string"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR" "string"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR" "string"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR" "string"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR" "string"
< column "STATUS" "VARCHAR" "string"
< column "ON_COMPLETION" "VARCHAR" "string"
< column "EVENT_COMMENT" "VARCHAR" "string"
< column "TIME_ZONE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			REFERENCED_TABLE_NAME,
| 			DELETE_RULE,
| 			UPDATE_RULE,
| 			MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR" "string"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "MATCH_OPTION" "VARCHAR" "string"
> query
|
| 		SELECT
| 			TABLE_SCHEMA,
| 			TABLE_NAME,
| 			CONSTRAINT_NAME,
| 			COLUMN_NAME,
| 			REFERENCED_TABLE_SCHEMA,
| 			REFERENCED_COLUMN_NAME
| 		FROM INFORMATION_SCHEMA.KEY_COLUMN_USAGE
| 		WHERE POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, CONSTRAINT_NAME, ORDINAL_POSITION;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			PARTITION_NAME,
| 			SUBPARTITION_NAME,
| 			PARTITION_METHOD,
| 			SUBPARTITION_METHOD,
| 			PARTITION_EXPRESSION,
| 			SUBPARTITION_EXPRESSION,
| 			PARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| p0
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-02-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| p1
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| 2024-03-01 00:00:00
: bytes
|
< row
: bytes
| hist
: bytes
| pn
: null
: bytes
| SYSTEM_TIME
: null
: bytes
| unix_timestamp(`row_end`)
: null
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| ph
: bytes
| phsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: null
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp0
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
< row
: bytes
| lim
: bytes
| pc
: bytes
| pcsp1
: bytes
| SYSTEM_TIME
: bytes
| KEY
: bytes
| unix_timestamp(`row_end`)
: bytes
| `id`
: bytes
| CURRENT
: bytes
|
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`hist`;
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`lim`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| CREATE TABLE `hist` (
|   `id` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME INTERVAL 1 MONTH STARTS TIMESTAMP'2024-01-01 00:00:00'
| PARTITIONS 3
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| lim
: bytes
| CREATE TABLE `lim` (
|   `id` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci WITH SYSTEM VERSIONING
|  PARTITION BY SYSTEM_TIME LIMIT 100
| SUBPARTITION BY KEY (`id`)
| SUBPARTITIONS 2
| (PARTITION `ph` HISTORY ENGINE = InnoDB,
|  PARTITION `pc` CURRENT ENGINE = InnoDB)
> query
|
| 		SELECT
| 			ROUTINE_NAME,
| 			ROUTINE_TYPE,
| 			SQL_MODE,
| 			CHARACTER_SET_CLIENT,
| 			COLLATION_CONNECTION,
| 			DATABASE_COLLATION,
| 			IFNULL(ROUTINE_COMMENT, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES
| 		WHERE ROUTINE_SCHEMA = ?
| 		ORDER BY ROUTINE_TYPE, ROUTINE_NAME;
| 	
: string
| omni_versioning_roundtrip
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "VARCHAR" "string"
< column "SQL_MODE" "VARCHAR" "string"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< column "DATABASE_COLLATION" "VARCHAR" "string"
< column "IFNULL(ROUTINE_COMMENT, '')" "LONGTEXT" "string"
> query
|
| 		SELECT
| 			TABLES.TABLE_NAME,
| 			TABLES.TABLE_TYPE,
| 			IFNULL(TABLES.ENGINE, ''),
| 			IFNULL(TABLES.TABLE_COLLATION, ''),
| 			IFNULL(TABLES.TABLE_ROWS, 0),
| 			IFNULL(TABLES.DATA_LENGTH, 0),
| 			IFNULL(TABLES.INDEX_LENGTH, 0),
| 			IFNULL(TABLES.DATA_FREE, 0),
| 			IFNULL(TABLES.CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLES.TABLE_COMMENT, '')),
| 			IFNULL(CCSA.CHARACTER_SET_NAME, '')
| 		FROM information_schema.TABLES TABLES
| 		LEFT JOIN information_schema.COLLATION_CHARACTER_SET_APPLICABILITY CCSA
| 		ON TABLES.TABLE_COLLATION = CCSA.COLLATION_NAME
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_versioning_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "TABLE_TYPE" "VARCHAR" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" "string" precision 21 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "TEXT" "string"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "TEXT" "string"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< row
: bytes
| hist
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 3
: bytes
| 49152
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| lim
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 4
: bytes
| 65536
: bytes
| 0
: bytes
| 0
: bytes
| partitioned
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| stay
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 32768
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
< row
: bytes
| sv
: bytes
| SYSTEM VERSIONED
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 16384
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| ''
: bytes
| utf8mb4
> query
| SHOW CREATE TABLE `omni_versioning_roundtrip`.`stay`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| stay
: bytes
| CREATE TABLE `stay` (
|   `id` int(11) NOT NULL,
|   `ds` date NOT NULL,
|   `de` date NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PERIOD FOR `app` (`ds`, `de`),
|   PRIMARY KEY (`id`,`app` WITHOUT OVERLAPS),
|   UNIQUE KEY `plain` (`v`,`de`,`ds`),
|   UNIQUE KEY `uk` (`v`,`app` WITHOUT OVERLAPS),
|   CONSTRAINT `own` CHECK (`ds` < `de`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_versioning_roundtrip
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR" "string"
< column "DEFAULT_COLLATION_NAME" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
