-- pin: default starrocks/allin1-ubuntu:3.4.10 sha256:8bc803ea7a5bb490c77117a456b32b792ccae698b1f0e47dfcafdac41542566d 3.4.10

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
| 	updated_at DATETIME NULL DEFAULT CURRENT_TIMESTAMP,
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
| REFRESH ASYNC
| PROPERTIES("replication_num" = "1")
| AS SELECT id, status FROM accounts
< ok 0 0
> query
| SELECT SCHEMA_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni_sync_corpus
< result
< column "SCHEMA_NAME" "VARCHAR"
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
| decimal(12, 4)
: bytes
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
| owner's note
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
| accounts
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
| customer accounts
< row
: bytes
| metrics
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
| mv_account_status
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
| orders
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
| v_open_accounts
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
| 		WHERE TABLE_SCHEMA = 'omni_sync_corpus'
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
| accounts
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `id`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| metrics
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `ts`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| mv_account_status
: bytes
| MATERIALIZED_VIEW
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `id`
: int64 1
: bytes
| {"mv_rewrite_staleness_second":"0","storage_medium":"HDD","replication_num":"1"}
< row
: bytes
| orders
: bytes
| OLAP
: bytes
| DUP_KEYS
: bytes
| HASH
: bytes
| `id`
: int64 1
: bytes
| {"compression":"LZ4","fast_schema_evolution":"true","replicated_storage":"true","replication_num":"1"}
< row
: bytes
| v_open_accounts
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
| SHOW CREATE TABLE `omni_sync_corpus`.`accounts`;
| SHOW CREATE TABLE `omni_sync_corpus`.`metrics`;
| SHOW CREATE TABLE `omni_sync_corpus`.`orders`;
| SHOW CREATE VIEW `omni_sync_corpus`.`v_open_accounts`;
| SHOW CREATE MATERIALIZED VIEW `omni_sync_corpus`.`mv_account_status`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL COMMENT "",
|   `email` varchar(190) NOT NULL COMMENT "login email",
|   `bio` varchar(65533) NULL COMMENT "",
|   `status` varchar(16) NOT NULL DEFAULT "open" COMMENT "",
|   `balance` decimal(12, 4) NOT NULL DEFAULT "0.0000" COMMENT "",
|   `flag` tinyint(4) NOT NULL DEFAULT "1" COMMENT "",
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP COMMENT "",
|   `updated_at` datetime NULL DEFAULT CURRENT_TIMESTAMP COMMENT "",
|   `note` varchar(100) NULL COMMENT "owner's note",
|   `dt` date NULL COMMENT "",
|   `payload` json NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`id`, `email`)
| COMMENT "customer accounts"
| DISTRIBUTED BY HASH(`id`) BUCKETS 1 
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
| metrics
: bytes
| CREATE TABLE `metrics` (
|   `ts` datetime NOT NULL COMMENT "",
|   `val` bigint(20) NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`ts`)
| PARTITION BY RANGE(`ts`)
| (PARTITION p2025 VALUES [("2025-01-01 00:00:00"), ("2026-01-01 00:00:00")),
| PARTITION p2026 VALUES [("2026-01-01 00:00:00"), ("2027-01-01 00:00:00")))
| DISTRIBUTED BY HASH(`ts`) BUCKETS 1 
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
| orders
: bytes
| CREATE TABLE `orders` (
|   `id` bigint(20) NOT NULL COMMENT "",
|   `account_id` bigint(20) NOT NULL COMMENT "",
|   `total` int(11) NULL DEFAULT "0" COMMENT "",
|   `created_on` date NULL COMMENT ""
| ) ENGINE=OLAP 
| DUPLICATE KEY(`id`)
| DISTRIBUTED BY HASH(`id`) BUCKETS 1 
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
| v_open_accounts
: bytes
| CREATE VIEW `v_open_accounts` (`acct_id`, `acct_email`) SECURITY NONE AS SELECT `omni_sync_corpus`.`accounts`.`id` AS `acct_id`, `omni_sync_corpus`.`accounts`.`email` AS `acct_email`
| FROM `omni_sync_corpus`.`accounts`
| WHERE `omni_sync_corpus`.`accounts`.`status` = 'open';
: bytes
| utf8
: bytes
| utf8_general_ci
< result
< column "Materialized View" "VARCHAR"
< column "Create Materialized View" "VARCHAR"
< row
: bytes
| mv_account_status
: bytes
| CREATE MATERIALIZED VIEW `mv_account_status` (`id`, `status`)
| DISTRIBUTED BY HASH(`id`) BUCKETS 1 
| REFRESH ASYNC
| PROPERTIES (
| "replicated_storage" = "true",
| "replication_num" = "1",
| "storage_medium" = "HDD"
| )
| AS SELECT `accounts`.`id`, `accounts`.`status`
| FROM `omni_sync_corpus`.`accounts`;
