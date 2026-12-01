-- pin: default pingcap/tidb:v8.5.5 sha256:f2178ff6cd26f190c64a92cf867148ec6ee6fa31e214cc402bfbbb6bf5f70f26 v8.5.5

== TestDumpRestores default#1
> exec
| USE `omni_dump_roundtrip`
< ok 0 0
> exec
| CREATE TABLE accounts (
| 	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
| 	email VARCHAR(190) NOT NULL,
| 	bio TEXT,
| 	status ENUM('open', 'closed') NOT NULL DEFAULT 'open',
| 	literal_ts VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
| 	balance DECIMAL(12, 4) NOT NULL DEFAULT 0.0000,
| 	email_lower VARCHAR(190) GENERATED ALWAYS AS (LOWER(email)) VIRTUAL,
| 	display_tag VARCHAR(220) GENERATED ALWAYS AS (CONCAT(email, ':', 'v1')) STORED,
| 	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
| 	updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
| 	note VARCHAR(100) COMMENT 'owner''s note',
| 	UNIQUE KEY uk_email (email),
| 	KEY idx_bio_prefix (bio(32)),
| 	KEY idx_expr ((LOWER(status)))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts';
< ok 0 0
> exec
| CREATE TABLE sharded_events (
| 	id BIGINT PRIMARY KEY AUTO_RANDOM(5, 64),
| 	account_id BIGINT NOT NULL,
| 	payload VARCHAR(128),
| 	KEY idx_account (account_id),
| 	CONSTRAINT fk_events_account FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin;
< ok 0 0
> exec
| CREATE TABLE metrics_range (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p_low VALUES LESS THAN (100) COMMENT 'first',
| 	PARTITION p_high VALUES LESS THAN MAXVALUE COMMENT 'last'
| );
< ok 0 0
> exec
| -- A partition's name order is not its ordinal order: a renderer that sorted the
| -- partitions by name would write p1 (30) before p10 (10), which the server
| -- refuses with "VALUES LESS THAN value must be strictly increasing".
| CREATE TABLE metrics_shard (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p10 VALUES LESS THAN (10) COMMENT 'first tenth',
| 	PARTITION p2 VALUES LESS THAN (20),
| 	PARTITION p1 VALUES LESS THAN (30)
| );
< ok 0 0
> exec
| CREATE SEQUENCE seq_orders START WITH 10 INCREMENT BY 2 MINVALUE 1 MAXVALUE 10000 CACHE 50 CYCLE COMMENT='order seq';
< ok 0 0
> exec
| CREATE VIEW v_open_accounts AS
| 	SELECT id AS acct_id, email AS acct_email FROM accounts WHERE status = 'open';
< ok 0 0
> exec
| CREATE VIEW v_named_cols (`renamed_id`) AS SELECT id FROM accounts;
< ok 0 0
> exec
| CREATE VIEW v_named_cols_ref AS
| 	SELECT renamed_id FROM v_named_cols;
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
| 8.0.11-TiDB-v8.5.5
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			KEY_NAME,
| 			COLUMN_NAME,
| 			SEQ_IN_INDEX,
| 			NON_UNIQUE,
| 			INDEX_COMMENT,
| 			SUB_PART,
| 			EXPRESSION,
| 			IS_VISIBLE
| 		FROM information_schema.TIDB_INDEXES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, KEY_NAME, SEQ_IN_INDEX
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "KEY_NAME" "VARCHAR"
< column "COLUMN_NAME" "VARCHAR"
< column "SEQ_IN_INDEX" "BIGINT"
< column "NON_UNIQUE" "BIGINT"
< column "INDEX_COMMENT" "VARCHAR"
< column "SUB_PART" "BIGINT"
< column "EXPRESSION" "VARCHAR"
< column "IS_VISIBLE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| PRIMARY
: bytes
| id
: int64 1
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_bio_prefix
: bytes
| bio
: int64 1
: int64 1
: bytes
|
: int64 32
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_expr
: bytes
| NULL
: int64 1
: int64 1
: bytes
|
: null
: bytes
| lower(`status`)
: bytes
| YES
< row
: bytes
| accounts
: bytes
| uk_email
: bytes
| email
: int64 1
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| metrics_range
: bytes
| PRIMARY
: bytes
| ts
: int64 1
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| metrics_shard
: bytes
| PRIMARY
: bytes
| ts
: int64 1
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| sharded_events
: bytes
| PRIMARY
: bytes
| id
: int64 1
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| sharded_events
: bytes
| idx_account
: bytes
| account_id
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| YES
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
| 			GENERATION_EXPRESSION,
| 			EXTRA
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "TEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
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
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
| auto_increment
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
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
|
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
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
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
| 'open'
: bytes
| NO
: bytes
| enum('open','closed')
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| literal_ts
: int64 5
: bytes
| 'CURRENT_TIMESTAMP'
: bytes
| NO
: bytes
| varchar(40)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| balance
: int64 6
: bytes
| '0.0000'
: bytes
| NO
: bytes
| decimal(12,4)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| email_lower
: int64 7
: null
: bytes
| YES
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
| lower(`email`)
: bytes
| VIRTUAL GENERATED
< row
: bytes
| accounts
: bytes
| display_tag
: int64 8
: null
: bytes
| YES
: bytes
| varchar(220)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
| concat(`email`, _utf8mb4':', _utf8mb4'v1')
: bytes
| STORED GENERATED
< row
: bytes
| accounts
: bytes
| created_at
: int64 9
: bytes
| 'CURRENT_TIMESTAMP'
: bytes
| NO
: bytes
| datetime
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| updated_at
: int64 10
: bytes
| 'CURRENT_TIMESTAMP(6)'
: bytes
| NO
: bytes
| datetime(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
| DEFAULT_GENERATED on update CURRENT_TIMESTAMP(6)
< row
: bytes
| accounts
: bytes
| note
: int64 11
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
< row
: bytes
| metrics_range
: bytes
| ts
: int64 1
: null
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| metrics_range
: bytes
| val
: int64 2
: null
: bytes
| NO
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| ts
: int64 1
: null
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| val
: int64 2
: null
: bytes
| NO
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| sharded_events
: bytes
| id
: int64 1
: null
: bytes
| NO
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| sharded_events
: bytes
| account_id
: int64 2
: null
: bytes
| NO
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| sharded_events
: bytes
| payload
: int64 3
: null
: bytes
| YES
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_named_cols
: bytes
| renamed_id
: int64 1
: null
: bytes
| YES
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
: int64 1
: null
: bytes
| YES
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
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
| YES
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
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
| YES
: bytes
| varchar(190)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION,
| 			IFNULL(SECURITY_TYPE, ''),
| 			IFNULL(CHECK_OPTION, '')
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` AS `id` FROM `omni_dump_roundtrip`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` AS `renamed_id` FROM `omni_dump_roundtrip`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni_dump_roundtrip`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` AS `id` FROM `omni_dump_roundtrip`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` AS `renamed_id` FROM `omni_dump_roundtrip`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni_dump_roundtrip`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
|
| 		SELECT
| 			kcu.TABLE_SCHEMA,
| 			fks.TABLE_NAME,
| 			fks.CONSTRAINT_NAME,
| 			kcu.COLUMN_NAME,
| 			kcu.REFERENCED_TABLE_SCHEMA,
| 			fks.REFERENCED_TABLE_NAME,
| 			kcu.REFERENCED_COLUMN_NAME,
| 			fks.DELETE_RULE,
| 			fks.UPDATE_RULE,
| 			fks.MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS fks
| 			JOIN INFORMATION_SCHEMA.KEY_COLUMN_USAGE kcu
| 			ON fks.CONSTRAINT_SCHEMA = kcu.TABLE_SCHEMA
| 				AND fks.TABLE_NAME = kcu.TABLE_NAME
| 				AND fks.CONSTRAINT_NAME = kcu.CONSTRAINT_NAME
| 		WHERE kcu.POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND fks.CONSTRAINT_SCHEMA = ?
| 		ORDER BY fks.TABLE_NAME, fks.CONSTRAINT_NAME, kcu.ORDINAL_POSITION;
| 	
: string
| omni_dump_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR" "string"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR" "string"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "MATCH_OPTION" "VARCHAR" "string"
< row
: bytes
| omni_dump_roundtrip
: bytes
| sharded_events
: bytes
| fk_events_account
: bytes
| account_id
: bytes
| omni_dump_roundtrip
: bytes
| accounts
: bytes
| id
: bytes
| CASCADE
: bytes
| RESTRICT
: bytes
| NONE
> query
|
| 		SELECT
| 			CONSTRAINT_NAME,
| 			CHECK_CLAUSE
| 		FROM information_schema.CHECK_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?
| 		ORDER BY CONSTRAINT_NAME
| 	
: string
| omni_dump_roundtrip
< result
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			REPLICA_COUNT,
| 			IFNULL(LOCATION_LABELS, '')
| 		FROM information_schema.TIFLASH_REPLICA
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
| 	
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "REPLICA_COUNT" "BIGINT"
< column "IFNULL(LOCATION_LABELS, '')" "VARCHAR" "string"
> query
|
| 		SELECT
| 			SEQUENCE_NAME,
| 			START,
| 			MIN_VALUE,
| 			MAX_VALUE,
| 			INCREMENT,
| 			CYCLE,
| 			CACHE_VALUE,
| 			IFNULL(COMMENT, '')
| 		FROM information_schema.SEQUENCES
| 		WHERE SEQUENCE_SCHEMA = ?
| 		ORDER BY SEQUENCE_NAME
: string
| omni_dump_roundtrip
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
< row
: bytes
| seq_orders
: int64 10
: int64 1
: int64 10000
: int64 2
: int64 1
: int64 50
: bytes
| order seq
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
| 			PARTITION_COMMENT,
| 			IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')" "VARCHAR" "string"
< row
: bytes
| metrics_range
: bytes
| p_low
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 100
: bytes
| first
: bytes
|
< row
: bytes
| metrics_range
: bytes
| p_high
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| MAXVALUE
: bytes
| last
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| p10
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 10
: bytes
| first tenth
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| p2
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 20
: bytes
|
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| p1
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 30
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
| 			IFNULL(CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLE_COMMENT, '')),
| 			IFNULL(TIDB_ROW_ID_SHARDING_INFO, ''),
| 			IFNULL(TIDB_PK_TYPE, ''),
| 			IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< column "IFNULL(ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLE_ROWS, 0)" "BIGINT" "int64"
< column "IFNULL(DATA_LENGTH, 0)" "BIGINT" "int64"
< column "IFNULL(INDEX_LENGTH, 0)" "BIGINT" "int64"
< column "IFNULL(DATA_FREE, 0)" "BIGINT" "int64"
< column "IFNULL(CREATE_OPTIONS, '')" "VARCHAR" "string"
< column "QUOTE(IFNULL(TABLE_COMMENT, ''))" "VARCHAR"
< column "IFNULL(TIDB_ROW_ID_SHARDING_INFO, '')" "VARCHAR" "string"
< column "IFNULL(TIDB_PK_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')" "VARCHAR" "string"
< row
: bytes
| accounts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'customer accounts'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
: bytes
|
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| partitioned
: bytes
| ''
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| partitioned
: bytes
| ''
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
: bytes
|
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
: bytes
| InnoDB
: bytes
| utf8mb4_bin
: int64 1
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| ''
: bytes
| NOT_SHARDED
: bytes
| NONCLUSTERED
: bytes
|
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| ''
: bytes
| PK_AUTO_RANDOM_BITS=5
: bytes
| CLUSTERED
: bytes
|
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: bytes
|
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'VIEW'
: bytes
|
: bytes
| NONCLUSTERED
: bytes
|
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: bytes
|
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'VIEW'
: bytes
|
: bytes
| NONCLUSTERED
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
|
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'VIEW'
: bytes
|
: bytes
| NONCLUSTERED
: bytes
|
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `note` varchar(100) DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_expr` ((lower(`status`)))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int NOT NULL,
|   `val` bigint NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (`ts`)
| (PARTITION `p_low` VALUES LESS THAN (100) COMMENT 'first',
|  PARTITION `p_high` VALUES LESS THAN (MAXVALUE) COMMENT 'last')
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int NOT NULL,
|   `val` bigint NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (`ts`)
| (PARTITION `p10` VALUES LESS THAN (10) COMMENT 'first tenth',
|  PARTITION `p2` VALUES LESS THAN (20),
|  PARTITION `p1` VALUES LESS THAN (30))
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME,
| 			IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< column "IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
|
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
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
| SET @OLD_SQL_MODE=@@SQL_MODE, SQL_MODE='NO_AUTO_VALUE_ON_ZERO'
< ok 0 0
> exec
| SET @OLD_UNIQUE_CHECKS=@@UNIQUE_CHECKS, UNIQUE_CHECKS=0
< ok 0 0
> exec
| SET @OLD_FOREIGN_KEY_CHECKS=@@FOREIGN_KEY_CHECKS, FOREIGN_KEY_CHECKS=0
< ok 0 0
> exec
| CREATE VIEW `v_named_cols` AS SELECT
|   1 AS `renamed_id`
< ok 0 0
> exec
| CREATE VIEW `v_named_cols_ref` AS SELECT
|   1 AS `renamed_id`
< ok 0 0
> exec
| CREATE VIEW `v_open_accounts` AS SELECT
|   1 AS `acct_id`,
|   1 AS `acct_email`
< ok 0 0
> exec
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
< ok 0 0
> exec
| CREATE TABLE `accounts` (
|   `id` bigint NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `literal_ts` varchar(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `note` varchar(100) DEFAULT NULL COMMENT 'owner\'s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_expr` ((lower(`status`))),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE `metrics_range` (
|   `ts` int NOT NULL,
|   `val` bigint NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (`ts`)
| (PARTITION p_low VALUES LESS THAN (100) ENGINE=InnoDB COMMENT 'first',
|  PARTITION p_high VALUES LESS THAN MAXVALUE ENGINE=InnoDB COMMENT 'last') */
< ok 0 0
> exec
| CREATE TABLE `metrics_shard` (
|   `ts` int NOT NULL,
|   `val` bigint NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (`ts`)
| (PARTITION p10 VALUES LESS THAN (10) ENGINE=InnoDB COMMENT 'first tenth',
|  PARTITION p2 VALUES LESS THAN (20) ENGINE=InnoDB,
|  PARTITION p1 VALUES LESS THAN (30) ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `sharded_events` (
|   `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_named_cols`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` AS `id` FROM `omni_dump_roundtrip`.`accounts`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_named_cols_ref`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols_ref` AS SELECT `renamed_id` AS `renamed_id` FROM `omni_dump_roundtrip`.`v_named_cols`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_open_accounts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni_dump_roundtrip`.`accounts` WHERE `status`=_UTF8MB4'open'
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
| 8.0.11-TiDB-v8.5.5
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			KEY_NAME,
| 			COLUMN_NAME,
| 			SEQ_IN_INDEX,
| 			NON_UNIQUE,
| 			INDEX_COMMENT,
| 			SUB_PART,
| 			EXPRESSION,
| 			IS_VISIBLE
| 		FROM information_schema.TIDB_INDEXES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, KEY_NAME, SEQ_IN_INDEX
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "KEY_NAME" "VARCHAR"
< column "COLUMN_NAME" "VARCHAR"
< column "SEQ_IN_INDEX" "BIGINT"
< column "NON_UNIQUE" "BIGINT"
< column "INDEX_COMMENT" "VARCHAR"
< column "SUB_PART" "BIGINT"
< column "EXPRESSION" "VARCHAR"
< column "IS_VISIBLE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| PRIMARY
: bytes
| id
: int64 1
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_bio_prefix
: bytes
| bio
: int64 1
: int64 1
: bytes
|
: int64 32
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_expr
: bytes
| NULL
: int64 1
: int64 1
: bytes
|
: null
: bytes
| lower(`status`)
: bytes
| YES
< row
: bytes
| accounts
: bytes
| uk_email
: bytes
| email
: int64 1
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| metrics_range
: bytes
| PRIMARY
: bytes
| ts
: int64 1
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| metrics_shard
: bytes
| PRIMARY
: bytes
| ts
: int64 1
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| sharded_events
: bytes
| PRIMARY
: bytes
| id
: int64 1
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| sharded_events
: bytes
| idx_account
: bytes
| account_id
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| YES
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
| 			GENERATION_EXPRESSION,
| 			EXTRA
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "TEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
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
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
| auto_increment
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
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
|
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
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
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
| 'open'
: bytes
| NO
: bytes
| enum('open','closed')
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| literal_ts
: int64 5
: bytes
| 'CURRENT_TIMESTAMP'
: bytes
| NO
: bytes
| varchar(40)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| balance
: int64 6
: bytes
| '0.0000'
: bytes
| NO
: bytes
| decimal(12,4)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| email_lower
: int64 7
: null
: bytes
| YES
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
| lower(`email`)
: bytes
| VIRTUAL GENERATED
< row
: bytes
| accounts
: bytes
| display_tag
: int64 8
: null
: bytes
| YES
: bytes
| varchar(220)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
| concat(`email`, _utf8mb4':', _utf8mb4'v1')
: bytes
| STORED GENERATED
< row
: bytes
| accounts
: bytes
| created_at
: int64 9
: bytes
| 'CURRENT_TIMESTAMP'
: bytes
| NO
: bytes
| datetime
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| updated_at
: int64 10
: bytes
| 'CURRENT_TIMESTAMP(6)'
: bytes
| NO
: bytes
| datetime(6)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
| DEFAULT_GENERATED on update CURRENT_TIMESTAMP(6)
< row
: bytes
| accounts
: bytes
| note
: int64 11
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
< row
: bytes
| metrics_range
: bytes
| ts
: int64 1
: null
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| metrics_range
: bytes
| val
: int64 2
: null
: bytes
| NO
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| ts
: int64 1
: null
: bytes
| NO
: bytes
| int
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| val
: int64 2
: null
: bytes
| NO
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| sharded_events
: bytes
| id
: int64 1
: null
: bytes
| NO
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| sharded_events
: bytes
| account_id
: int64 2
: null
: bytes
| NO
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| sharded_events
: bytes
| payload
: int64 3
: null
: bytes
| YES
: bytes
| varchar(128)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_named_cols
: bytes
| renamed_id
: int64 1
: null
: bytes
| YES
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
: int64 1
: null
: bytes
| YES
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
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
| YES
: bytes
| bigint
: bytes
|
: bytes
|
: bytes
| ''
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
| YES
: bytes
| varchar(190)
: bytes
|
: bytes
|
: bytes
| ''
: bytes
|
: bytes
|
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION,
| 			IFNULL(SECURITY_TYPE, ''),
| 			IFNULL(CHECK_OPTION, '')
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` AS `id` FROM `omni_dump_roundtrip`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` AS `renamed_id` FROM `omni_dump_roundtrip`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni_dump_roundtrip`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` AS `id` FROM `omni_dump_roundtrip`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` AS `renamed_id` FROM `omni_dump_roundtrip`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`%` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni_dump_roundtrip`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
|
| 		SELECT
| 			kcu.TABLE_SCHEMA,
| 			fks.TABLE_NAME,
| 			fks.CONSTRAINT_NAME,
| 			kcu.COLUMN_NAME,
| 			kcu.REFERENCED_TABLE_SCHEMA,
| 			fks.REFERENCED_TABLE_NAME,
| 			kcu.REFERENCED_COLUMN_NAME,
| 			fks.DELETE_RULE,
| 			fks.UPDATE_RULE,
| 			fks.MATCH_OPTION
| 		FROM INFORMATION_SCHEMA.REFERENTIAL_CONSTRAINTS fks
| 			JOIN INFORMATION_SCHEMA.KEY_COLUMN_USAGE kcu
| 			ON fks.CONSTRAINT_SCHEMA = kcu.TABLE_SCHEMA
| 				AND fks.TABLE_NAME = kcu.TABLE_NAME
| 				AND fks.CONSTRAINT_NAME = kcu.CONSTRAINT_NAME
| 		WHERE kcu.POSITION_IN_UNIQUE_CONSTRAINT IS NOT NULL AND fks.CONSTRAINT_SCHEMA = ?
| 		ORDER BY fks.TABLE_NAME, fks.CONSTRAINT_NAME, kcu.ORDINAL_POSITION;
| 	
: string
| omni_dump_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR" "string"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR" "string"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "MATCH_OPTION" "VARCHAR" "string"
< row
: bytes
| omni_dump_roundtrip
: bytes
| sharded_events
: bytes
| fk_events_account
: bytes
| account_id
: bytes
| omni_dump_roundtrip
: bytes
| accounts
: bytes
| id
: bytes
| CASCADE
: bytes
| RESTRICT
: bytes
| NONE
> query
|
| 		SELECT
| 			CONSTRAINT_NAME,
| 			CHECK_CLAUSE
| 		FROM information_schema.CHECK_CONSTRAINTS
| 		WHERE CONSTRAINT_SCHEMA = ?
| 		ORDER BY CONSTRAINT_NAME
| 	
: string
| omni_dump_roundtrip
< result
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			REPLICA_COUNT,
| 			IFNULL(LOCATION_LABELS, '')
| 		FROM information_schema.TIFLASH_REPLICA
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
| 	
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "REPLICA_COUNT" "BIGINT"
< column "IFNULL(LOCATION_LABELS, '')" "VARCHAR" "string"
> query
|
| 		SELECT
| 			SEQUENCE_NAME,
| 			START,
| 			MIN_VALUE,
| 			MAX_VALUE,
| 			INCREMENT,
| 			CYCLE,
| 			CACHE_VALUE,
| 			IFNULL(COMMENT, '')
| 		FROM information_schema.SEQUENCES
| 		WHERE SEQUENCE_SCHEMA = ?
| 		ORDER BY SEQUENCE_NAME
: string
| omni_dump_roundtrip
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
< row
: bytes
| seq_orders
: int64 10
: int64 1
: int64 10000
: int64 2
: int64 1
: int64 50
: bytes
| order seq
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
| 			PARTITION_COMMENT,
| 			IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')" "VARCHAR" "string"
< row
: bytes
| metrics_range
: bytes
| p_low
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 100
: bytes
| first
: bytes
|
< row
: bytes
| metrics_range
: bytes
| p_high
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| MAXVALUE
: bytes
| last
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| p10
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 10
: bytes
| first tenth
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| p2
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 20
: bytes
|
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| p1
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 30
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
| 			IFNULL(CREATE_OPTIONS, ''),
| 			QUOTE(IFNULL(TABLE_COMMENT, '')),
| 			IFNULL(TIDB_ROW_ID_SHARDING_INFO, ''),
| 			IFNULL(TIDB_PK_TYPE, ''),
| 			IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< column "IFNULL(ENGINE, '')" "VARCHAR" "string"
< column "IFNULL(TABLE_COLLATION, '')" "VARCHAR" "string"
< column "IFNULL(TABLE_ROWS, 0)" "BIGINT" "int64"
< column "IFNULL(DATA_LENGTH, 0)" "BIGINT" "int64"
< column "IFNULL(INDEX_LENGTH, 0)" "BIGINT" "int64"
< column "IFNULL(DATA_FREE, 0)" "BIGINT" "int64"
< column "IFNULL(CREATE_OPTIONS, '')" "VARCHAR" "string"
< column "QUOTE(IFNULL(TABLE_COMMENT, ''))" "VARCHAR"
< column "IFNULL(TIDB_ROW_ID_SHARDING_INFO, '')" "VARCHAR" "string"
< column "IFNULL(TIDB_PK_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')" "VARCHAR" "string"
< row
: bytes
| accounts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'customer accounts'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
: bytes
|
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| partitioned
: bytes
| ''
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
: bytes
|
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
| partitioned
: bytes
| ''
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
: bytes
|
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
: bytes
| InnoDB
: bytes
| utf8mb4_bin
: int64 1
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| ''
: bytes
| NOT_SHARDED
: bytes
| NONCLUSTERED
: bytes
|
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| ''
: bytes
| PK_AUTO_RANDOM_BITS=5
: bytes
| CLUSTERED
: bytes
|
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: bytes
|
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'VIEW'
: bytes
|
: bytes
| NONCLUSTERED
: bytes
|
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: bytes
|
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'VIEW'
: bytes
|
: bytes
| NONCLUSTERED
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
|
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'VIEW'
: bytes
|
: bytes
| NONCLUSTERED
: bytes
|
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `note` varchar(100) DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_expr` ((lower(`status`))),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int NOT NULL,
|   `val` bigint NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (`ts`)
| (PARTITION `p_low` VALUES LESS THAN (100) COMMENT 'first',
|  PARTITION `p_high` VALUES LESS THAN (MAXVALUE) COMMENT 'last')
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int NOT NULL,
|   `val` bigint NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (`ts`)
| (PARTITION `p10` VALUES LESS THAN (10) COMMENT 'first tenth',
|  PARTITION `p2` VALUES LESS THAN (20),
|  PARTITION `p1` VALUES LESS THAN (30))
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME,
| 			IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< column "IFNULL(TIDB_PLACEMENT_POLICY_NAME, '')" "VARCHAR" "string"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
|
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
