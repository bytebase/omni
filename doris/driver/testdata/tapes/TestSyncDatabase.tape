-- pin: default dyrnq/doris:3.1.4 sha256:88f99819c0877567b77d78cc8367f0e2dd4b6c1602fe17c6f4b1e332d8e315dd 3.1.4-rc02

== TestSyncDatabase default#1
> exec
| CREATE TABLE accounts (
| 	id BIGINT NOT NULL,
| 	email VARCHAR(190) NOT NULL COMMENT 'login email',
| 	bio TEXT NULL,
| 	status VARCHAR(16) NOT NULL DEFAULT 'open',
| 	balance DECIMAL(12, 4) NOT NULL DEFAULT '0.0000',
| 	flag TINYINT NOT NULL DEFAULT '1',
| 	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
| 	updated_at DATETIME(6) NULL DEFAULT CURRENT_TIMESTAMP(6),
| 	note VARCHAR(100) NULL COMMENT 'owner''s note',
| 	dt DATE NULL,
| 	payload JSON NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(id, email)
| COMMENT 'customer accounts'
| DISTRIBUTED BY HASH(id) BUCKETS 1
| PROPERTIES("replication_num" = "1")
< ok 0 0
> exec
| CREATE TABLE orders (
| 	id BIGINT NOT NULL,
| 	account_id BIGINT NOT NULL,
| 	total INT NULL DEFAULT '0',
| 	created_on DATE NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(id)
| DISTRIBUTED BY HASH(id) BUCKETS 1
| PROPERTIES("replication_num" = "1")
< ok 0 0
> exec
| CREATE TABLE metrics (
| 	ts DATETIME NOT NULL,
| 	val BIGINT NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(ts)
| PARTITION BY RANGE(ts) (
| 	PARTITION p2025 VALUES [('2025-01-01 00:00:00'), ('2026-01-01 00:00:00')),
| 	PARTITION p2026 VALUES [('2026-01-01 00:00:00'), ('2027-01-01 00:00:00'))
| )
| DISTRIBUTED BY HASH(ts) BUCKETS 1
| PROPERTIES("replication_num" = "1")
< ok 0 0
> exec
| CREATE VIEW v_open_accounts AS
| 	SELECT id AS acct_id, email AS acct_email FROM accounts WHERE status = 'open'
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW mv_account_status
| DISTRIBUTED BY HASH(id) BUCKETS 1
| PROPERTIES("replication_num" = "1")
| AS SELECT id, status FROM accounts
< ok 0 0
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_sync_corpus
< result
< column "SCHEMA_NAME" "CHAR"
< row
: bytes
| omni_sync_corpus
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
| 		WHERE TABLE_SCHEMA = 'omni_sync_corpus'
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
| accounts
: bytes
| id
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
| accounts
: bytes
| email
: int64 2
: null
: bytes
| NO
: bytes
| varchar(190)
: bytes
|
: bytes
|
: bytes
| login email
: bytes
|
< row
: bytes
| accounts
: bytes
| bio
: int64 3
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
| accounts
: bytes
| status
: int64 4
: bytes
| open
: bytes
| NO
: bytes
| varchar(16)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| balance
: int64 5
: bytes
| 0.0000
: bytes
| NO
: bytes
| decimalv3(12, 4)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| flag
: int64 6
: bytes
| 1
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
| accounts
: bytes
| created_at
: int64 7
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
| accounts
: bytes
| updated_at
: int64 8
: bytes
| CURRENT_TIMESTAMP(6)
: bytes
| YES
: bytes
| datetime(6)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| note
: int64 9
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
|
: bytes
|
: bytes
| owner''s note
: bytes
|
< row
: bytes
| accounts
: bytes
| dt
: int64 10
: null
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
| accounts
: bytes
| payload
: int64 11
: null
: bytes
| YES
: bytes
| json
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| metrics
: bytes
| ts
: int64 1
: null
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
| metrics
: bytes
| val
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
| mv_account_status
: bytes
| id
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
| mv_account_status
: bytes
| status
: int64 2
: null
: bytes
| NO
: bytes
| varchar(16)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| orders
: bytes
| id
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
| orders
: bytes
| account_id
: int64 2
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
| orders
: bytes
| total
: int64 3
: bytes
| 0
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
| orders
: bytes
| created_on
: int64 4
: null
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
| v_open_accounts
: bytes
| acct_id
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
| v_open_accounts
: bytes
| acct_email
: int64 2
: null
: bytes
| NO
: bytes
| varchar(190)
: bytes
|
: bytes
|
: bytes
|
: bytes
|
> query
| SELECT Name FROM mv_infos("database"="omni_sync_corpus") ORDER BY Name
< result
< column "Name" "TEXT"
< row
: bytes
| mv_account_status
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
| 		WHERE TABLE_SCHEMA = 'omni_sync_corpus'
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
| accounts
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
| customer accounts
< row
: bytes
| metrics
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
| mv_account_status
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
| orders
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
| v_open_accounts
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
| omni_sync_corpus
< result
< column "SPECIFIC_NAME" "CHAR"
> query
| SHOW CREATE TABLE `omni_sync_corpus`.`accounts`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint NOT NULL,
|   `email` varchar(190) NOT NULL COMMENT "login email",
|   `bio` text NULL,
|   `status` varchar(16) NOT NULL DEFAULT "open",
|   `balance` decimal(12,4) NOT NULL DEFAULT "0.0000",
|   `flag` tinyint NOT NULL DEFAULT "1",
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NULL DEFAULT CURRENT_TIMESTAMP(6),
|   `note` varchar(100) NULL COMMENT "owner''s note",
|   `dt` date NULL,
|   `payload` json NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`id`, `email`)
| COMMENT 'customer accounts'
| DISTRIBUTED BY HASH(`id`) BUCKETS 1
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
| SHOW CREATE TABLE `omni_sync_corpus`.`metrics`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| metrics
: bytes
| CREATE TABLE `metrics` (
|   `ts` datetime NOT NULL,
|   `val` bigint NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`ts`)
| PARTITION BY RANGE(`ts`)
| (PARTITION p2025 VALUES [('2025-01-01 00:00:00'), ('2026-01-01 00:00:00')),
| PARTITION p2026 VALUES [('2026-01-01 00:00:00'), ('2027-01-01 00:00:00')))
| DISTRIBUTED BY HASH(`ts`) BUCKETS 1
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
| SHOW CREATE TABLE `omni_sync_corpus`.`orders`
< result
< column "Table" "CHAR"
< column "Create Table" "CHAR"
< row
: bytes
| orders
: bytes
| CREATE TABLE `orders` (
|   `id` bigint NOT NULL,
|   `account_id` bigint NOT NULL,
|   `total` int NULL DEFAULT "0",
|   `created_on` date NULL
| ) ENGINE=OLAP
| DUPLICATE KEY(`id`)
| DISTRIBUTED BY HASH(`id`) BUCKETS 1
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
| SHOW CREATE VIEW `omni_sync_corpus`.`v_open_accounts`
< result
< column "View" "CHAR"
< column "Create View" "CHAR"
< column "character_set_client" "CHAR"
< column "collation_connection" "CHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE VIEW `v_open_accounts`
| (acct_id,acct_email)
|  AS SELECT `internal`.`omni_sync_corpus`.`accounts`.`id` AS `acct_id`, `internal`.`omni_sync_corpus`.`accounts`.`email` AS `acct_email` FROM `internal`.`omni_sync_corpus`.`accounts` WHERE `internal`.`omni_sync_corpus`.`accounts`.`status` = 'open';
: bytes
| utf8mb4
: bytes
| utf8mb4_0900_bin
> query
| SHOW CREATE MATERIALIZED VIEW `omni_sync_corpus`.`mv_account_status`
< result
< column "Materialized View" "CHAR"
< column "Create Materialized View" "CHAR"
< row
: bytes
| mv_account_status
: bytes
| CREATE MATERIALIZED VIEW mv_account_status
| (id,status)
| BUILD IMMEDIATE REFRESH AUTO ON MANUAL
| DUPLICATE KEY(`id`, `status`)
| DISTRIBUTED BY HASH(`id`) BUCKETS 1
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
| AS SELECT `internal`.`omni_sync_corpus`.`accounts`.`id`, `internal`.`omni_sync_corpus`.`accounts`.`status` FROM `internal`.`omni_sync_corpus`.`accounts`
> query
| DESC `omni_sync_corpus`.`accounts` ALL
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
| accounts
: bytes
| DUP_KEYS
: bytes
| id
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
| email
: bytes
| varchar(190)
: bytes
| varchar(190)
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
| bio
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
| status
: bytes
| varchar(16)
: bytes
| varchar(16)
: bytes
| No
: bytes
| false
: bytes
| open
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
| balance
: bytes
| DECIMAL(12, 4)
: bytes
| decimalv3(12,4)
: bytes
| No
: bytes
| false
: bytes
| 0.0000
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
| tinyint
: bytes
| tinyint
: bytes
| No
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
| created_at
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
< row
: bytes
|
: bytes
|
: bytes
| updated_at
: bytes
| DATETIME(6)
: bytes
| datetimev2(6)
: bytes
| Yes
: bytes
| false
: bytes
| CURRENT_TIMESTAMP(6)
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
| note
: bytes
| varchar(100)
: bytes
| varchar(100)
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
| dt
: bytes
| DATE
: bytes
| datev2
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
| payload
: bytes
| json
: bytes
| json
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
| DESC `omni_sync_corpus`.`metrics` ALL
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
| metrics
: bytes
| DUP_KEYS
: bytes
| ts
: bytes
| DATETIME
: bytes
| datetimev2(0)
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
| val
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
| NONE
: bytes
| true
: bytes
|
: bytes
|
> query
| DESC `omni_sync_corpus`.`orders` ALL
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
| orders
: bytes
| DUP_KEYS
: bytes
| id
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
| account_id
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
< row
: bytes
|
: bytes
|
: bytes
| total
: bytes
| int
: bytes
| int
: bytes
| Yes
: bytes
| false
: bytes
| 0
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
| created_on
: bytes
| DATE
: bytes
| datev2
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
| SHOW FULL FUNCTIONS FROM `omni_sync_corpus`
< result
< column "Signature" "CHAR"
< column "Return Type" "CHAR"
< column "Function Type" "CHAR"
< column "Intermediate Type" "CHAR"
< column "Properties" "CHAR"
