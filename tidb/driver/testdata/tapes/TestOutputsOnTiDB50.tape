-- pin: tidb50 pingcap/tidb:v5.0.0 sha256:1f7859486664aeffbeea424d9c3c8c68d935ea325a99bca177facb65cd392032 v5.0.0

== TestOutputsOnTiDB50 tidb50#1
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
> query
| SHOW VARIABLES LIKE 'lower_case_table_names'
< result
< column "Variable_name" "VARCHAR"
< column "Value" "VARCHAR"
< row
: bytes
| lower_case_table_names
: bytes
| 2
> query
|
| 	SELECT
| 		user,
| 		host
| 	FROM mysql.user
| 	WHERE user <> ''
| 		AND user NOT LIKE 'mysql.%'
| 	ORDER BY user, host
| 	
< result
< column "user" "CHAR" "string"
< column "host" "CHAR" "string"
< row
: bytes
| root
: bytes
| %
> query
| SHOW GRANTS FOR 'root'@'%'
< result
< column "Grants for root@%" "VARCHAR"
< row
: bytes
| GRANT ALL PRIVILEGES ON *.* TO 'root'@'%' WITH GRANT OPTION
> query
|
| 		SELECT
| 			SCHEMA_NAME,
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE LOWER(SCHEMA_NAME) NOT IN ('information_schema', 'metrics_schema', 'mysql', 'performance_schema', 'sys')
| 		ORDER BY SCHEMA_NAME
< result
< column "SCHEMA_NAME" "VARCHAR"
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| omni50
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
< row
: bytes
| test
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> query
| SHOW VARIABLES LIKE 'foreign_key_checks'
< result
< column "Variable_name" "VARCHAR"
< column "Value" "VARCHAR"
< row
: bytes
| foreign_key_checks
: bytes
| OFF
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE TABLE accounts (
| 	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
| 	email VARCHAR(190) NOT NULL,
| 	phone VARCHAR(20) DEFAULT NULL COMMENT 'added',
| 	bio MEDIUMTEXT,
| 	status ENUM('open', 'closed') NOT NULL DEFAULT 'closed',
| 	tags SET('a', 'b', 'c') DEFAULT 'a,b',
| 	literal_ts VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
| 	balance DECIMAL(12, 4) NOT NULL DEFAULT 1.0000,
| 	ratio DOUBLE DEFAULT 1.5,
| 	doc JSON,
| 	email_lower VARCHAR(190) GENERATED ALWAYS AS (LOWER(email)) VIRTUAL,
| 	display_tag VARCHAR(220) GENERATED ALWAYS AS (CONCAT(email, ':', 'v1')) STORED,
| 	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
| 	updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
| 	seen TIMESTAMP NULL DEFAULT NULL,
| 	born DATE DEFAULT '2000-01-01',
| 	note VARCHAR(200) CHARACTER SET utf8 COLLATE utf8_general_ci COMMENT 'owner''s longer note',
| 	UNIQUE KEY uk_email (email),
| 	KEY idx_bio_prefix (bio(32)),
| 	KEY idx_phone (phone),
| 	KEY idx_ratio (ratio)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts, changed'
< ok 0 0
> exec
| CREATE TABLE sharded_events (
| 	id BIGINT PRIMARY KEY AUTO_RANDOM(6),
| 	account_id BIGINT NOT NULL,
| 	payload VARCHAR(128),
| 	KEY idx_account (account_id),
| 	CONSTRAINT fk_events_account_v2 FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE RESTRICT
| )
< ok 0 0
> exec
| CREATE TABLE random_ids (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT, w INT)
< ok 0 0
> exec
| CREATE TABLE clustered_codes (
| 	code VARCHAR(20) NOT NULL,
| 	region VARCHAR(10) NOT NULL,
| 	v BIGINT,
| 	PRIMARY KEY (code, region) CLUSTERED,
| 	KEY idx_v (v)
| )
< ok 0 0
> exec
| CREATE TABLE implicit_codes (code VARCHAR(20) PRIMARY KEY, v INT, w VARCHAR(5) DEFAULT 'x')
< ok 0 0
> exec
| CREATE TABLE nonclustered_ids (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 5 PRE_SPLIT_REGIONS = 2
< ok 0 0
> exec
| CREATE TABLE plain_ids (id INT PRIMARY KEY, v BIGINT NOT NULL DEFAULT 0, UNIQUE KEY uk_v (v))
< ok 0 0
> exec
| CREATE TABLE cached_ids (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT) AUTO_ID_CACHE = 200
< ok 0 0
> exec
| CREATE TABLE latin_notes (
| 	id INT PRIMARY KEY,
| 	body VARCHAR(80),
| 	raw VARBINARY(16) DEFAULT 'ab',
| 	yr YEAR DEFAULT 2021,
| 	at TIME(2) DEFAULT '10:00:00',
| 	n INT UNSIGNED ZEROFILL
| ) DEFAULT CHARSET=latin1 COMMENT='it''s a changed \\ note'
< ok 0 0
> exec
| CREATE TABLE metrics_range (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p_low VALUES LESS THAN (100) COMMENT 'first',
| 	PARTITION p_high VALUES LESS THAN MAXVALUE COMMENT 'last'
| )
< ok 0 0
> exec
| CREATE TABLE metrics_shard (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p10 VALUES LESS THAN (10) COMMENT 'first tenth',
| 	PARTITION p1 VALUES LESS THAN (30),
| 	PARTITION p40 VALUES LESS THAN (40) COMMENT 'added'
| )
< ok 0 0
> exec
| CREATE TABLE by_year (id INT NOT NULL, d DATE NOT NULL) PARTITION BY RANGE (YEAR(d)) (
| 	PARTITION p2019 VALUES LESS THAN (2020),
| 	PARTITION pmax VALUES LESS THAN MAXVALUE
| )
< ok 0 0
> exec
| CREATE TABLE by_day (id INT NOT NULL, d DATE NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (
| 	PARTITION p2020 VALUES LESS THAN ('2021-01-01'),
| 	PARTITION p2021 VALUES LESS THAN ('2022-01-01'),
| 	PARTITION pmax VALUES LESS THAN (MAXVALUE)
| )
< ok 0 0
> exec
| CREATE TABLE hashed (id INT NOT NULL, v INT) PARTITION BY HASH (id) PARTITIONS 6
< ok 0 0
> exec
| CREATE TABLE audit_log (
| 	id BIGINT AUTO_RANDOM(4) PRIMARY KEY,
| 	account_id BIGINT,
| 	at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
| 	KEY idx_audit_account (account_id),
| 	CONSTRAINT fk_audit_account FOREIGN KEY (account_id) REFERENCES accounts (id)
| ) COMMENT='created'
< ok 0 0
> exec
| CREATE TABLE new_codes (code VARCHAR(20), v INT, PRIMARY KEY (code) NONCLUSTERED) SHARD_ROW_ID_BITS = 2
< ok 0 0
> exec
| CREATE SEQUENCE seq_orders START WITH 10 INCREMENT BY 3 MINVALUE 1 MAXVALUE 20000 CACHE 50 CYCLE COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE seq_plain
< ok 0 0
> exec
| CREATE SEQUENCE seq_new START WITH 5 NOCYCLE
< ok 0 0
> exec
| CREATE VIEW v_open_accounts AS SELECT id AS acct_id, email AS acct_email, phone FROM accounts WHERE status = 'open'
< ok 0 0
> exec
| CREATE VIEW v_named_cols (`renamed_id`) AS SELECT id FROM accounts
< ok 0 0
> exec
| CREATE VIEW v_named_cols_ref AS SELECT renamed_id FROM v_named_cols
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_checked AS SELECT id, v FROM plain_ids WHERE v > 1 WITH CASCADED CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_event_counts AS SELECT a.id, COUNT(e.id) AS n FROM accounts a LEFT JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id
< ok 0 0
> exec
| CREATE VIEW v_ranked AS SELECT id, v, ROW_NUMBER() OVER (ORDER BY id) AS rn FROM plain_ids
< ok 0 0
> exec
| CREATE VIEW v_audit AS SELECT account_id, COUNT(*) AS n FROM audit_log GROUP BY account_id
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_phone
: bytes
| phone
: int64 1
: int64 1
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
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
| audit_log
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
| audit_log
: bytes
| idx_audit_account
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
< row
: bytes
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| clustered_codes
: bytes
| idx_v
: bytes
| v
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| new_codes
: bytes
| PRIMARY
: bytes
| code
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| phone
: int64 3
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| 'added'
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| bio
: int64 4
: null
: bytes
| YES
: bytes
| mediumtext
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
: int64 5
: bytes
| 'closed'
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
| tags
: int64 6
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 7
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
: int64 8
: bytes
| '1.0000'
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
| ratio
: int64 9
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
: int64 14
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
| seen
: int64 15
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 16
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 17
: null
: bytes
| YES
: bytes
| varchar(200)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s longer note'
: bytes
|
: bytes
|
< row
: bytes
| audit_log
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| audit_log
: bytes
| account_id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| audit_log
: bytes
| at
: int64 3
: bytes
| 'CURRENT_TIMESTAMP(3)'
: bytes
| YES
: bytes
| datetime(3)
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
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
: int64 3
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| w
: int64 3
: bytes
| 'x'
: bytes
| YES
: bytes
| varchar(5)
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
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(80)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2021'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| new_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| new_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| bigint(20)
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
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
: bytes
| w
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
| bigint(20)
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
| bigint(20)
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
| v_audit
: bytes
| account_id
: int64 1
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_audit
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_open_accounts
: bytes
| phone
: int64 3
: null
: bytes
| YES
: bytes
| varchar(20)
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 3
: null
: bytes
| YES
: bytes
| bigint(21)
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_audit
: bytes
| SELECT `account_id`,COUNT(1) AS `n` FROM `omni50`.`audit_log` GROUP BY `account_id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>1
: bytes
| INVOKER
: bytes
| CASCADED
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id`,`v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_audit`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_audit
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_audit` (`account_id`, `n`) AS SELECT `account_id`,COUNT(1) AS `n` FROM `omni50`.`audit_log` GROUP BY `account_id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>1
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`, `phone`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `v`, `rn`) AS SELECT `id`,`v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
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
| omni50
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
| omni50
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
| omni50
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
| seq_new
: int64 5
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
< row
: bytes
| seq_orders
: int64 10
: int64 1
: int64 20000
: int64 3
: int64 1
: int64 50
: bytes
| order seq
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| p2021
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2022-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p4
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p5
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
< row
: bytes
| metrics_shard
: bytes
| p40
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 40
: bytes
| added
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
| 'customer accounts, changed'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| audit_log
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
| 'created'
: bytes
| PK_AUTO_RANDOM_BITS=4
: bytes
| CLUSTERED
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a changed \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| new_codes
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
| SHARD_BITS=2
: bytes
| NONCLUSTERED
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=5
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
| PK_AUTO_RANDOM_BITS=6
: bytes
| CLUSTERED
< row
: bytes
| v_audit
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `phone` varchar(20) DEFAULT NULL COMMENT 'added',
|   `bio` mediumtext DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'closed',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '1.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_phone` (`phone`),
|   KEY `idx_ratio` (`ratio`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts, changed'
> query
| SHOW CREATE TABLE `omni50`.`audit_log`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| audit_log
: bytes
| CREATE TABLE `audit_log` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(4) */,
|   `account_id` bigint(20) DEFAULT NULL,
|   `at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_audit_account` (`account_id`),
|   CONSTRAINT `fk_audit_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='created'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `p2021` VALUES LESS THAN ("2022-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=200 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 6
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   `w` varchar(5) DEFAULT 'x',
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(80) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2021',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a changed \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p1` VALUES LESS THAN (30),
|   PARTITION `p40` VALUES LESS THAN (40)
| )
> query
| SHOW CREATE TABLE `omni50`.`new_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| new_codes
: bytes
| CREATE TABLE `new_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=2 */
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=5 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` bigint(20) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   `w` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account_v2` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| audit_log
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| new_codes
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_audit
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_new
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `phone` varchar(20) DEFAULT NULL COMMENT 'added',
|   `bio` mediumtext DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'closed',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '1.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_phone` (`phone`),
|   KEY `idx_ratio` (`ratio`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts, changed'
> query
| SHOW CREATE TABLE `audit_log`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| audit_log
: bytes
| CREATE TABLE `audit_log` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(4) */,
|   `account_id` bigint(20) DEFAULT NULL,
|   `at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_audit_account` (`account_id`),
|   CONSTRAINT `fk_audit_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='created'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `p2021` VALUES LESS THAN ("2022-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=200 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 6
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   `w` varchar(5) DEFAULT 'x',
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(80) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2021',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a changed \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p1` VALUES LESS THAN (30),
|   PARTITION `p40` VALUES LESS THAN (40)
| )
> query
| SHOW CREATE TABLE `new_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| new_codes
: bytes
| CREATE TABLE `new_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=2 */
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=5 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` bigint(20) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   `w` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account_v2` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE VIEW `v_audit`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_audit
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_audit` (`account_id`, `n`) AS SELECT `account_id`,COUNT(1) AS `n` FROM `omni50`.`audit_log` GROUP BY `account_id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>1
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`, `phone`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `v`, `rn`) AS SELECT `id`,`v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_new`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_new
: bytes
| CREATE SEQUENCE `seq_new` start with 5 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 20000 increment by 3 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE TABLE accounts (
| 	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
| 	email VARCHAR(190) NOT NULL,
| 	bio TEXT,
| 	status ENUM('open', 'closed') NOT NULL DEFAULT 'open',
| 	tags SET('a', 'b', 'c') DEFAULT 'a,b',
| 	literal_ts VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
| 	balance DECIMAL(12, 4) NOT NULL DEFAULT 0.0000,
| 	ratio DOUBLE DEFAULT 1.5,
| 	doc JSON,
| 	email_lower VARCHAR(190) GENERATED ALWAYS AS (LOWER(email)) VIRTUAL,
| 	display_tag VARCHAR(220) GENERATED ALWAYS AS (CONCAT(email, ':', 'v1')) STORED,
| 	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
| 	updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
| 	seen TIMESTAMP NULL DEFAULT NULL,
| 	born DATE DEFAULT '2000-01-01',
| 	note VARCHAR(100) CHARACTER SET utf8 COLLATE utf8_general_ci COMMENT 'owner''s note',
| 	UNIQUE KEY uk_email (email),
| 	KEY idx_bio_prefix (bio(32)),
| 	KEY idx_status_created (status, created_at) COMMENT 'status scan',
| 	KEY idx_ratio (ratio) INVISIBLE
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE sharded_events (
| 	id BIGINT PRIMARY KEY AUTO_RANDOM(5),
| 	account_id BIGINT NOT NULL,
| 	payload VARCHAR(128),
| 	KEY idx_account (account_id),
| 	CONSTRAINT fk_events_account FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE CASCADE ON UPDATE RESTRICT
| )
< ok 0 0
> exec
| CREATE TABLE random_ids (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT)
< ok 0 0
> exec
| CREATE TABLE clustered_codes (
| 	code VARCHAR(20) NOT NULL,
| 	region VARCHAR(10) NOT NULL,
| 	v INT,
| 	PRIMARY KEY (code, region) CLUSTERED
| )
< ok 0 0
> exec
| CREATE TABLE implicit_codes (code VARCHAR(20) PRIMARY KEY, v INT)
< ok 0 0
> exec
| CREATE TABLE nonclustered_ids (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 4 PRE_SPLIT_REGIONS = 2
< ok 0 0
> exec
| CREATE TABLE plain_ids (id INT PRIMARY KEY, v INT NOT NULL DEFAULT 0, UNIQUE KEY uk_v (v))
< ok 0 0
> exec
| CREATE TABLE keyless (a INT, b VARCHAR(10) CHARACTER SET latin1 COLLATE latin1_bin) SHARD_ROW_ID_BITS = 3
< ok 0 0
> exec
| CREATE TABLE cached_ids (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT) AUTO_ID_CACHE = 100
< ok 0 0
> exec
| CREATE TABLE latin_notes (
| 	id INT PRIMARY KEY,
| 	body VARCHAR(50),
| 	raw VARBINARY(16) DEFAULT 'ab',
| 	yr YEAR DEFAULT 2020,
| 	at TIME(2) DEFAULT '10:00:00',
| 	n INT UNSIGNED ZEROFILL
| ) DEFAULT CHARSET=latin1 COMMENT='it''s a \\ note'
< ok 0 0
> exec
| CREATE TABLE metrics_range (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p_low VALUES LESS THAN (100) COMMENT 'first',
| 	PARTITION p_high VALUES LESS THAN MAXVALUE COMMENT 'last'
| )
< ok 0 0
> exec
| CREATE TABLE metrics_shard (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p10 VALUES LESS THAN (10) COMMENT 'first tenth',
| 	PARTITION p2 VALUES LESS THAN (20),
| 	PARTITION p1 VALUES LESS THAN (30)
| )
< ok 0 0
> exec
| CREATE TABLE by_year (id INT NOT NULL, d DATE NOT NULL) PARTITION BY RANGE (YEAR(d)) (
| 	PARTITION p2019 VALUES LESS THAN (2020),
| 	PARTITION pmax VALUES LESS THAN MAXVALUE
| )
< ok 0 0
> exec
| CREATE TABLE by_day (id INT NOT NULL, d DATE NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (
| 	PARTITION p2020 VALUES LESS THAN ('2021-01-01'),
| 	PARTITION pmax VALUES LESS THAN (MAXVALUE)
| )
< ok 0 0
> exec
| CREATE TABLE hashed (id INT NOT NULL, v INT) PARTITION BY HASH (id) PARTITIONS 4
< ok 0 0
> exec
| CREATE SEQUENCE seq_orders START WITH 10 INCREMENT BY 2 MINVALUE 1 MAXVALUE 10000 CACHE 50 CYCLE COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE seq_plain
< ok 0 0
> exec
| CREATE SEQUENCE seq_nocache NOCACHE NOCYCLE
< ok 0 0
> exec
| CREATE VIEW v_open_accounts AS SELECT id AS acct_id, email AS acct_email FROM accounts WHERE status = 'open'
< ok 0 0
> exec
| CREATE VIEW v_named_cols (`renamed_id`) AS SELECT id FROM accounts
< ok 0 0
> exec
| CREATE VIEW v_named_cols_ref AS SELECT renamed_id FROM v_named_cols
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_checked AS SELECT id, v FROM plain_ids WHERE v > 0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_cascaded AS SELECT id, v FROM plain_ids WHERE v > 0 WITH CASCADED CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_event_counts AS SELECT a.id, COUNT(e.id) AS n FROM accounts a LEFT JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id
< ok 0 0
> exec
| CREATE VIEW v_union AS SELECT id FROM plain_ids UNION ALL SELECT ts FROM metrics_range
< ok 0 0
> exec
| CREATE VIEW v_ranked AS SELECT id, ROW_NUMBER() OVER (ORDER BY id) AS rn FROM plain_ids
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| NO
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| status
: int64 1
: int64 1
: bytes
| status scan
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| created_at
: int64 2
: int64 1
: bytes
| status scan
: null
: null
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
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| tags
: int64 5
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 6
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
: int64 7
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
| ratio
: int64 8
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 9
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
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
| seen
: int64 14
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 15
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 16
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(50)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2020'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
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
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| bigint(20)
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
| bigint(20)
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
| v_cascaded
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_cascaded
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 2
: null
: bytes
| YES
: bytes
| bigint(21)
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
| v_union
: bytes
| id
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_cascaded
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| INVOKER
: bytes
| LOCAL
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_union
: bytes
| SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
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
| omni50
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
| omni50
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
| omni50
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
| seq_nocache
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| keyless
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
| SHARD_BITS=3
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=4
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
< row
: bytes
| v_cascaded
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_union
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_status_created` (`status`,`created_at`),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| keyless
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_cascaded
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
< row
: bytes
| v_union
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_nocache
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_status_created` (`status`,`created_at`),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE VIEW `v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_nocache`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_nocache
: bytes
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 nocache nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE VIEW `v_cascaded` AS SELECT
|   1 AS `id`,
|   1 AS `v`
< ok 0 0
> exec
| CREATE VIEW `v_checked` AS SELECT
|   1 AS `id`,
|   1 AS `v`
< ok 0 0
> exec
| CREATE VIEW `v_event_counts` AS SELECT
|   1 AS `id`,
|   1 AS `n`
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
| CREATE VIEW `v_ranked` AS SELECT
|   1 AS `id`,
|   1 AS `rn`
< ok 0 0
> exec
| CREATE VIEW `v_union` AS SELECT
|   1 AS `id`
< ok 0 0
> exec
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner\'s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`, `created_at`) COMMENT 'status scan',
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`, `d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50500 PARTITION BY RANGE COLUMNS (d)
| (PARTITION p2020 VALUES LESS THAN ("2021-01-01") ENGINE=InnoDB,
|  PARTITION pmax VALUES LESS THAN MAXVALUE ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (YEAR(`d`))
| (PARTITION p2019 VALUES LESS THAN (2020) ENGINE=InnoDB,
|  PARTITION pmax VALUES LESS THAN MAXVALUE ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
< ok 0 0
> exec
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`, `region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY HASH (`id`)
| (PARTITION p0 ENGINE=InnoDB,
|  PARTITION p1 ENGINE=InnoDB,
|  PARTITION p2 ENGINE=InnoDB,
|  PARTITION p3 ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=3 */
< ok 0 0
> exec
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) unsigned DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it\'s a \\ note'
< ok 0 0
> exec
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (`ts`)
| (PARTITION p_low VALUES LESS THAN (100) ENGINE=InnoDB COMMENT 'first',
|  PARTITION p_high VALUES LESS THAN MAXVALUE ENGINE=InnoDB COMMENT 'last') */
< ok 0 0
> exec
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (`ts`)
| (PARTITION p10 VALUES LESS THAN (10) ENGINE=InnoDB COMMENT 'first tenth',
|  PARTITION p2 VALUES LESS THAN (20) ENGINE=InnoDB,
|  PARTITION p1 VALUES LESS THAN (30) ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
< ok 0 0
> exec
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_cascaded`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_cascaded` AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_checked`
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW `v_checked` AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_event_counts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_event_counts` AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_named_cols`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_named_cols_ref`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols_ref` AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_open_accounts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_ranked`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_ranked` AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_union`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_union` AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| NO
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| status
: int64 1
: int64 1
: bytes
| status scan
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| created_at
: int64 2
: int64 1
: bytes
| status scan
: null
: null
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
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| tags
: int64 5
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 6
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
: int64 7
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
| ratio
: int64 8
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 9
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
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
| seen
: int64 14
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 15
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 16
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(50)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2020'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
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
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| bigint(20)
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
| bigint(20)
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
| v_cascaded
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_cascaded
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 2
: null
: bytes
| YES
: bytes
| bigint(21)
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
| v_union
: bytes
| id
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_cascaded
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| INVOKER
: bytes
| LOCAL
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_union
: bytes
| SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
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
| omni50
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
| omni50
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
| omni50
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
| seq_nocache
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| keyless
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
| SHARD_BITS=3
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=4
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
< row
: bytes
| v_cascaded
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_union
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| keyless
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_cascaded
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
< row
: bytes
| v_union
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_nocache
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE VIEW `v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_nocache`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_nocache
: bytes
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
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
| CREATE VIEW `v_cascaded` AS SELECT
|   1 AS `id`,
|   1 AS `v`
< ok 0 0
> exec
| CREATE VIEW `v_checked` AS SELECT
|   1 AS `id`,
|   1 AS `v`
< ok 0 0
> exec
| CREATE VIEW `v_event_counts` AS SELECT
|   1 AS `id`,
|   1 AS `n`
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
| CREATE VIEW `v_ranked` AS SELECT
|   1 AS `id`,
|   1 AS `rn`
< ok 0 0
> exec
| CREATE VIEW `v_union` AS SELECT
|   1 AS `id`
< ok 0 0
> exec
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner\'s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`, `created_at`) COMMENT 'status scan',
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`, `d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50500 PARTITION BY RANGE COLUMNS (d)
| (PARTITION p2020 VALUES LESS THAN ("2021-01-01") ENGINE=InnoDB,
|  PARTITION pmax VALUES LESS THAN MAXVALUE ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (YEAR(`d`))
| (PARTITION p2019 VALUES LESS THAN (2020) ENGINE=InnoDB,
|  PARTITION pmax VALUES LESS THAN MAXVALUE ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
< ok 0 0
> exec
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`, `region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY HASH (`id`)
| (PARTITION p0 ENGINE=InnoDB,
|  PARTITION p1 ENGINE=InnoDB,
|  PARTITION p2 ENGINE=InnoDB,
|  PARTITION p3 ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=3 */
< ok 0 0
> exec
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) unsigned DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it\'s a \\ note'
< ok 0 0
> exec
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (`ts`)
| (PARTITION p_low VALUES LESS THAN (100) ENGINE=InnoDB COMMENT 'first',
|  PARTITION p_high VALUES LESS THAN MAXVALUE ENGINE=InnoDB COMMENT 'last') */
< ok 0 0
> exec
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (`ts`)
| (PARTITION p10 VALUES LESS THAN (10) ENGINE=InnoDB COMMENT 'first tenth',
|  PARTITION p2 VALUES LESS THAN (20) ENGINE=InnoDB,
|  PARTITION p1 VALUES LESS THAN (30) ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
< ok 0 0
> exec
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_cascaded`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_cascaded` AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_checked`
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW `v_checked` AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_event_counts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_event_counts` AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_named_cols`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_named_cols_ref`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols_ref` AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_open_accounts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_ranked`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_ranked` AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_union`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_union` AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| NO
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| status
: int64 1
: int64 1
: bytes
| status scan
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| created_at
: int64 2
: int64 1
: bytes
| status scan
: null
: null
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
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| tags
: int64 5
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 6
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
: int64 7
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
| ratio
: int64 8
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 9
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
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
| seen
: int64 14
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 15
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 16
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(50)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2020'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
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
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| bigint(20)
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
| bigint(20)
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
| v_cascaded
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_cascaded
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 2
: null
: bytes
| YES
: bytes
| bigint(21)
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
| v_union
: bytes
| id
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_cascaded
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| INVOKER
: bytes
| LOCAL
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_union
: bytes
| SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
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
| omni50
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
| omni50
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
| omni50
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
| seq_nocache
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| keyless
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
| SHARD_BITS=3
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=4
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
< row
: bytes
| v_cascaded
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_union
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| keyless
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_cascaded
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
< row
: bytes
| v_union
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_nocache
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE VIEW `v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_nocache`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_nocache
: bytes
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| SET SESSION tidb_enable_clustered_index = ON
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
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
| CREATE VIEW `v_cascaded` AS SELECT
|   1 AS `id`,
|   1 AS `v`
< ok 0 0
> exec
| CREATE VIEW `v_checked` AS SELECT
|   1 AS `id`,
|   1 AS `v`
< ok 0 0
> exec
| CREATE VIEW `v_event_counts` AS SELECT
|   1 AS `id`,
|   1 AS `n`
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
| CREATE VIEW `v_ranked` AS SELECT
|   1 AS `id`,
|   1 AS `rn`
< ok 0 0
> exec
| CREATE VIEW `v_union` AS SELECT
|   1 AS `id`
< ok 0 0
> exec
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner\'s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`, `created_at`) COMMENT 'status scan',
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`, `d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50500 PARTITION BY RANGE COLUMNS (d)
| (PARTITION p2020 VALUES LESS THAN ("2021-01-01") ENGINE=InnoDB,
|  PARTITION pmax VALUES LESS THAN MAXVALUE ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (YEAR(`d`))
| (PARTITION p2019 VALUES LESS THAN (2020) ENGINE=InnoDB,
|  PARTITION pmax VALUES LESS THAN MAXVALUE ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
< ok 0 0
> exec
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`, `region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY HASH (`id`)
| (PARTITION p0 ENGINE=InnoDB,
|  PARTITION p1 ENGINE=InnoDB,
|  PARTITION p2 ENGINE=InnoDB,
|  PARTITION p3 ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=3 */
< ok 0 0
> exec
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) unsigned DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it\'s a \\ note'
< ok 0 0
> exec
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (`ts`)
| (PARTITION p_low VALUES LESS THAN (100) ENGINE=InnoDB COMMENT 'first',
|  PARTITION p_high VALUES LESS THAN MAXVALUE ENGINE=InnoDB COMMENT 'last') */
< ok 0 0
> exec
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (`ts`)
| (PARTITION p10 VALUES LESS THAN (10) ENGINE=InnoDB COMMENT 'first tenth',
|  PARTITION p2 VALUES LESS THAN (20) ENGINE=InnoDB,
|  PARTITION p1 VALUES LESS THAN (30) ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
< ok 0 0
> exec
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_cascaded`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_cascaded` AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_checked`
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW `v_checked` AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_event_counts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_event_counts` AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_named_cols`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_named_cols_ref`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols_ref` AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_open_accounts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_ranked`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_ranked` AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_union`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_union` AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| NO
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| status
: int64 1
: int64 1
: bytes
| status scan
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| created_at
: int64 2
: int64 1
: bytes
| status scan
: null
: null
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
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| tags
: int64 5
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 6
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
: int64 7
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
| ratio
: int64 8
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 9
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
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
| seen
: int64 14
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 15
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 16
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(50)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2020'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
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
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| bigint(20)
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
| bigint(20)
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
| v_cascaded
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_cascaded
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 2
: null
: bytes
| YES
: bytes
| bigint(21)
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
| v_union
: bytes
| id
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_cascaded
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| INVOKER
: bytes
| LOCAL
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_union
: bytes
| SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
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
| omni50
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
| omni50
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
| omni50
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
| seq_nocache
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| keyless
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
| SHARD_BITS=3
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=4
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
< row
: bytes
| v_cascaded
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_union
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| keyless
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_cascaded
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
< row
: bytes
| v_union
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_nocache
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE VIEW `v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_nocache`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_nocache
: bytes
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| SET SESSION tidb_enable_clustered_index = INT_ONLY
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner\'s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`, `created_at`) COMMENT 'status scan',
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`, `d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50500 PARTITION BY RANGE COLUMNS (d)
| (PARTITION p2020 VALUES LESS THAN ("2021-01-01") ENGINE=InnoDB,
|  PARTITION pmax VALUES LESS THAN MAXVALUE ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (YEAR(`d`))
| (PARTITION p2019 VALUES LESS THAN (2020) ENGINE=InnoDB,
|  PARTITION pmax VALUES LESS THAN MAXVALUE ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
< ok 0 0
> exec
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`, `region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY HASH (`id`)
| (PARTITION p0 ENGINE=InnoDB,
|  PARTITION p1 ENGINE=InnoDB,
|  PARTITION p2 ENGINE=InnoDB,
|  PARTITION p3 ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=3 */
< ok 0 0
> exec
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) unsigned DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it\'s a \\ note'
< ok 0 0
> exec
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (`ts`)
| (PARTITION p_low VALUES LESS THAN (100) ENGINE=InnoDB COMMENT 'first',
|  PARTITION p_high VALUES LESS THAN MAXVALUE ENGINE=InnoDB COMMENT 'last') */
< ok 0 0
> exec
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| /*!50100 PARTITION BY RANGE (`ts`)
| (PARTITION p10 VALUES LESS THAN (10) ENGINE=InnoDB COMMENT 'first tenth',
|  PARTITION p2 VALUES LESS THAN (20) ENGINE=InnoDB,
|  PARTITION p1 VALUES LESS THAN (30) ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
< ok 0 0
> exec
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_cascaded`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_cascaded` AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_checked`
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW `v_checked` AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_event_counts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_event_counts` AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_named_cols`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_named_cols_ref`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols_ref` AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_open_accounts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_ranked`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_ranked` AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
< ok 0 0
> exec
| DROP VIEW IF EXISTS `v_union`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_union` AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| NO
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| status
: int64 1
: int64 1
: bytes
| status scan
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| created_at
: int64 2
: int64 1
: bytes
| status scan
: null
: null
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
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| tags
: int64 5
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 6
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
: int64 7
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
| ratio
: int64 8
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 9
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
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
| seen
: int64 14
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 15
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 16
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(50)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2020'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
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
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| bigint(20)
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
| bigint(20)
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
| v_cascaded
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_cascaded
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 2
: null
: bytes
| YES
: bytes
| bigint(21)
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
| v_union
: bytes
| id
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_cascaded
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| INVOKER
: bytes
| LOCAL
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_union
: bytes
| SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| keyless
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
| SHARD_BITS=3
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=4
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
< row
: bytes
| v_cascaded
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_union
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| keyless
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_cascaded
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
< row
: bytes
| v_union
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE VIEW `v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id`,`v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` FROM `omni50`.`metrics_range`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| CREATE TABLE `accounts` (
|   `id` bigint NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`) COMMENT 'status scan',
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE `by_day` (
|   `id` int NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(`d`)
| (PARTITION `p2020` VALUES LESS THAN ('2021-01-01'),
|  PARTITION `pmax` VALUES LESS THAN (MAXVALUE))
< ok 0 0
> exec
| CREATE TABLE `by_year` (
|   `id` int NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (YEAR(`d`))
| (PARTITION `p2019` VALUES LESS THAN (2020),
|  PARTITION `pmax` VALUES LESS THAN (MAXVALUE))
< ok 0 0
> exec
| CREATE TABLE `cached_ids` (
|   `id` bigint NOT NULL AUTO_INCREMENT,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
< ok 0 0
> exec
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `hashed` (
|   `id` int NOT NULL,
|   `v` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH (`id`) PARTITIONS 4
< ok 0 0
> exec
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `keyless` (
|   `a` int DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=3 */
< ok 0 0
> exec
| CREATE TABLE `latin_notes` (
|   `id` int NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \\ note'
< ok 0 0
> exec
| CREATE TABLE `metrics_range` (
|   `ts` int NOT NULL,
|   `val` bigint NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (`ts`)
| (PARTITION `p_low` VALUES LESS THAN (100) COMMENT 'first',
|  PARTITION `p_high` VALUES LESS THAN (MAXVALUE) COMMENT 'last')
< ok 0 0
> exec
| CREATE TABLE `metrics_shard` (
|   `ts` int NOT NULL,
|   `val` bigint NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (`ts`)
| (PARTITION `p10` VALUES LESS THAN (10) COMMENT 'first tenth',
|  PARTITION `p2` VALUES LESS THAN (20),
|  PARTITION `p1` VALUES LESS THAN (30))
< ok 0 0
> exec
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint NOT NULL,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
< ok 0 0
> exec
| CREATE TABLE `plain_ids` (
|   `id` int NOT NULL,
|   `v` int NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `random_ids` (
|   `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `sharded_events` (
|   `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `plain_ids` WHERE `v`>0
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `plain_ids` WHERE `v`>0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id` AS `id`,COUNT(`e`.`id`) AS `n` FROM `accounts` AS `a` LEFT JOIN `sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` AS `id` FROM `accounts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` AS `renamed_id` FROM `v_named_cols`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `accounts` WHERE `status`=_UTF8MB4'open'
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `plain_ids`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `metrics_range`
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| NO
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| status
: int64 1
: int64 1
: bytes
| status scan
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| created_at
: int64 2
: int64 1
: bytes
| status scan
: null
: null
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
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| tags
: int64 5
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 6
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
: int64 7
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
| ratio
: int64 8
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 9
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
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
| seen
: int64 14
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 15
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 16
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(50)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2020'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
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
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| bigint(20)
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
| bigint(20)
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
| v_cascaded
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_cascaded
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 2
: null
: bytes
| YES
: bytes
| bigint(21)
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
| v_union
: bytes
| id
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_cascaded
: bytes
| SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| INVOKER
: bytes
| LOCAL
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id` AS `id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` AS `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` AS `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_union
: bytes
| SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id` AS `id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` AS `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` AS `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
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
| omni50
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
| omni50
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
| omni50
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
| seq_nocache
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| keyless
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
| SHARD_BITS=3
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=4
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
< row
: bytes
| v_cascaded
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_union
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| keyless
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_cascaded
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
< row
: bytes
| v_union
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_nocache
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE VIEW `v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id` AS `id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` AS `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` AS `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_nocache`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_nocache
: bytes
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| CREATE TABLE `accounts` (
|   `id` bigint NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`) COMMENT 'status scan',
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE `by_day` (
|   `id` int NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(`d`)
| (PARTITION `p2020` VALUES LESS THAN ('2021-01-01'),
|  PARTITION `pmax` VALUES LESS THAN (MAXVALUE))
< ok 0 0
> exec
| CREATE TABLE `by_year` (
|   `id` int NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (YEAR(`d`))
| (PARTITION `p2019` VALUES LESS THAN (2020),
|  PARTITION `pmax` VALUES LESS THAN (MAXVALUE))
< ok 0 0
> exec
| CREATE TABLE `cached_ids` (
|   `id` bigint NOT NULL AUTO_INCREMENT,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
< ok 0 0
> exec
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `hashed` (
|   `id` int NOT NULL,
|   `v` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH (`id`) PARTITIONS 4
< ok 0 0
> exec
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `keyless` (
|   `a` int DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=3 */
< ok 0 0
> exec
| CREATE TABLE `latin_notes` (
|   `id` int NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \\ note'
< ok 0 0
> exec
| CREATE TABLE `metrics_range` (
|   `ts` int NOT NULL,
|   `val` bigint NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (`ts`)
| (PARTITION `p_low` VALUES LESS THAN (100) COMMENT 'first',
|  PARTITION `p_high` VALUES LESS THAN (MAXVALUE) COMMENT 'last')
< ok 0 0
> exec
| CREATE TABLE `metrics_shard` (
|   `ts` int NOT NULL,
|   `val` bigint NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (`ts`)
| (PARTITION `p10` VALUES LESS THAN (10) COMMENT 'first tenth',
|  PARTITION `p2` VALUES LESS THAN (20),
|  PARTITION `p1` VALUES LESS THAN (30))
< ok 0 0
> exec
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint NOT NULL,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
< ok 0 0
> exec
| CREATE TABLE `plain_ids` (
|   `id` int NOT NULL,
|   `v` int NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `random_ids` (
|   `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE TABLE `sharded_events` (
|   `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `plain_ids` WHERE `v`>0
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `plain_ids` WHERE `v`>0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id` AS `id`,COUNT(`e`.`id`) AS `n` FROM `accounts` AS `a` LEFT JOIN `sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` AS `id` FROM `accounts`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` AS `renamed_id` FROM `v_named_cols`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `accounts` WHERE `status`=_UTF8MB4'open'
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `plain_ids`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `metrics_range`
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| NO
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| status
: int64 1
: int64 1
: bytes
| status scan
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| created_at
: int64 2
: int64 1
: bytes
| status scan
: null
: null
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
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| tags
: int64 5
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 6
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
: int64 7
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
| ratio
: int64 8
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 9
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
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
| seen
: int64 14
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 15
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 16
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(50)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2020'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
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
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| bigint(20)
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
| bigint(20)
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
| v_cascaded
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_cascaded
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 2
: null
: bytes
| YES
: bytes
| bigint(21)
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
| v_union
: bytes
| id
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_cascaded
: bytes
| SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| INVOKER
: bytes
| LOCAL
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id` AS `id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` AS `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` AS `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_union
: bytes
| SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id` AS `id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` AS `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` AS `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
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
| omni50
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
| omni50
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
| omni50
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
| seq_nocache
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| keyless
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
| SHARD_BITS=3
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=4
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
< row
: bytes
| v_cascaded
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_union
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| keyless
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_cascaded
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
< row
: bytes
| v_union
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_nocache
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(50) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` int(11) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE VIEW `v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id` AS `id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` AS `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` AS `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_nocache`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_nocache
: bytes
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE TABLE accounts (
| 	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
| 	email VARCHAR(190) NOT NULL,
| 	bio TEXT,
| 	status ENUM('open', 'closed') NOT NULL DEFAULT 'open',
| 	tags SET('a', 'b', 'c') DEFAULT 'a,b',
| 	literal_ts VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
| 	balance DECIMAL(12, 4) NOT NULL DEFAULT 0.0000,
| 	ratio DOUBLE DEFAULT 1.5,
| 	doc JSON,
| 	email_lower VARCHAR(190) GENERATED ALWAYS AS (LOWER(email)) VIRTUAL,
| 	display_tag VARCHAR(220) GENERATED ALWAYS AS (CONCAT(email, ':', 'v1')) STORED,
| 	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
| 	updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
| 	seen TIMESTAMP NULL DEFAULT NULL,
| 	born DATE DEFAULT '2000-01-01',
| 	note VARCHAR(100) CHARACTER SET utf8 COLLATE utf8_general_ci COMMENT 'owner''s note',
| 	UNIQUE KEY uk_email (email),
| 	KEY idx_bio_prefix (bio(32)),
| 	KEY idx_status_created (status, created_at) COMMENT 'status scan',
| 	KEY idx_ratio (ratio) INVISIBLE
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE sharded_events (
| 	id BIGINT PRIMARY KEY AUTO_RANDOM(5),
| 	account_id BIGINT NOT NULL,
| 	payload VARCHAR(128),
| 	KEY idx_account (account_id),
| 	CONSTRAINT fk_events_account FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE CASCADE ON UPDATE RESTRICT
| )
< ok 0 0
> exec
| CREATE TABLE random_ids (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT)
< ok 0 0
> exec
| CREATE TABLE clustered_codes (
| 	code VARCHAR(20) NOT NULL,
| 	region VARCHAR(10) NOT NULL,
| 	v INT,
| 	PRIMARY KEY (code, region) CLUSTERED
| )
< ok 0 0
> exec
| CREATE TABLE implicit_codes (code VARCHAR(20) PRIMARY KEY, v INT)
< ok 0 0
> exec
| CREATE TABLE nonclustered_ids (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 4 PRE_SPLIT_REGIONS = 2
< ok 0 0
> exec
| CREATE TABLE plain_ids (id INT PRIMARY KEY, v INT NOT NULL DEFAULT 0, UNIQUE KEY uk_v (v))
< ok 0 0
> exec
| CREATE TABLE keyless (a INT, b VARCHAR(10) CHARACTER SET latin1 COLLATE latin1_bin) SHARD_ROW_ID_BITS = 3
< ok 0 0
> exec
| CREATE TABLE cached_ids (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT) AUTO_ID_CACHE = 100
< ok 0 0
> exec
| CREATE TABLE latin_notes (
| 	id INT PRIMARY KEY,
| 	body VARCHAR(50),
| 	raw VARBINARY(16) DEFAULT 'ab',
| 	yr YEAR DEFAULT 2020,
| 	at TIME(2) DEFAULT '10:00:00',
| 	n INT UNSIGNED ZEROFILL
| ) DEFAULT CHARSET=latin1 COMMENT='it''s a \\ note'
< ok 0 0
> exec
| CREATE TABLE metrics_range (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p_low VALUES LESS THAN (100) COMMENT 'first',
| 	PARTITION p_high VALUES LESS THAN MAXVALUE COMMENT 'last'
| )
< ok 0 0
> exec
| CREATE TABLE metrics_shard (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p10 VALUES LESS THAN (10) COMMENT 'first tenth',
| 	PARTITION p2 VALUES LESS THAN (20),
| 	PARTITION p1 VALUES LESS THAN (30)
| )
< ok 0 0
> exec
| CREATE TABLE by_year (id INT NOT NULL, d DATE NOT NULL) PARTITION BY RANGE (YEAR(d)) (
| 	PARTITION p2019 VALUES LESS THAN (2020),
| 	PARTITION pmax VALUES LESS THAN MAXVALUE
| )
< ok 0 0
> exec
| CREATE TABLE by_day (id INT NOT NULL, d DATE NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (
| 	PARTITION p2020 VALUES LESS THAN ('2021-01-01'),
| 	PARTITION pmax VALUES LESS THAN (MAXVALUE)
| )
< ok 0 0
> exec
| CREATE TABLE hashed (id INT NOT NULL, v INT) PARTITION BY HASH (id) PARTITIONS 4
< ok 0 0
> exec
| CREATE SEQUENCE seq_orders START WITH 10 INCREMENT BY 2 MINVALUE 1 MAXVALUE 10000 CACHE 50 CYCLE COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE seq_plain
< ok 0 0
> exec
| CREATE SEQUENCE seq_nocache NOCACHE NOCYCLE
< ok 0 0
> exec
| CREATE VIEW v_open_accounts AS SELECT id AS acct_id, email AS acct_email FROM accounts WHERE status = 'open'
< ok 0 0
> exec
| CREATE VIEW v_named_cols (`renamed_id`) AS SELECT id FROM accounts
< ok 0 0
> exec
| CREATE VIEW v_named_cols_ref AS SELECT renamed_id FROM v_named_cols
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_checked AS SELECT id, v FROM plain_ids WHERE v > 0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_cascaded AS SELECT id, v FROM plain_ids WHERE v > 0 WITH CASCADED CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_event_counts AS SELECT a.id, COUNT(e.id) AS n FROM accounts a LEFT JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id
< ok 0 0
> exec
| CREATE VIEW v_union AS SELECT id FROM plain_ids UNION ALL SELECT ts FROM metrics_range
< ok 0 0
> exec
| CREATE VIEW v_ranked AS SELECT id, ROW_NUMBER() OVER (ORDER BY id) AS rn FROM plain_ids
< ok 0 0
> exec
| DROP VIEW `v_cascaded`
< ok 0 0
> exec
| DROP VIEW `v_union`
< ok 0 0
> exec
| ALTER TABLE `accounts` DROP INDEX `idx_ratio`
< ok 0 0
> exec
| ALTER TABLE `accounts` DROP INDEX `idx_status_created`
< ok 0 0
> exec
| DROP TABLE `keyless`
< ok 0 0
> exec
| DROP SEQUENCE `seq_nocache`
< ok 0 0
> exec
| CREATE SEQUENCE `seq_new` start with 5 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| ALTER SEQUENCE `seq_orders` MAXVALUE 20000 INCREMENT BY 3
< ok 0 0
> exec
| CREATE TABLE `audit_log` (
|   `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(4) */,
|   `account_id` bigint DEFAULT NULL,
|   `at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_audit_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='created'
< ok 0 0
> exec
| CREATE TABLE `new_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=2 */
< ok 0 0
> exec
| ALTER TABLE `accounts` COMMENT='customer accounts, changed'
< ok 0 0
> exec
| ALTER TABLE `accounts` ADD COLUMN `phone` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL COMMENT 'added' AFTER `email`
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `balance` decimal(12,4) NOT NULL DEFAULT '1.0000'
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `bio` mediumtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note'
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `status` enum('open','closed') CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT 'closed'
< ok 0 0
> exec
| ALTER TABLE `accounts` ADD KEY `idx_phone` (`phone`)
< ok 0 0
> exec
| ALTER TABLE `accounts` ADD KEY `idx_ratio` (`ratio`)
< ok 0 0
> exec
| ALTER TABLE `by_day` PARTITION BY RANGE COLUMNS(`d`)
| (PARTITION `p2020` VALUES LESS THAN ('2021-01-01'),
|  PARTITION `p2021` VALUES LESS THAN ('2022-01-01'),
|  PARTITION `pmax` VALUES LESS THAN (MAXVALUE))
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `cached_ids` AUTO_ID_CACHE=200
< ok 0 0
> exec
| ALTER TABLE `clustered_codes` MODIFY COLUMN `v` bigint DEFAULT NULL
< ok 0 0
> exec
| ALTER TABLE `clustered_codes` ADD KEY `idx_v` (`v`)
< ok 0 0
> exec
| ALTER TABLE `hashed` PARTITION BY HASH (`id`) PARTITIONS 6
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `implicit_codes` ADD COLUMN `w` varchar(5) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT 'x' AFTER `v`
< ok 0 0
> exec
| ALTER TABLE `latin_notes` COMMENT='it''s a changed \\ note'
< ok 0 0
> exec
| ALTER TABLE `latin_notes` MODIFY COLUMN `body` varchar(80) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
< ok 0 0
> exec
| ALTER TABLE `latin_notes` MODIFY COLUMN `yr` year(4) DEFAULT '2021'
< ok 0 0
> exec
| ALTER TABLE `metrics_shard` PARTITION BY RANGE (`ts`)
| (PARTITION `p10` VALUES LESS THAN (10) COMMENT 'first tenth',
|  PARTITION `p1` VALUES LESS THAN (30),
|  PARTITION `p40` VALUES LESS THAN (40) COMMENT 'added')
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `nonclustered_ids` SHARD_ROW_ID_BITS=5
< ok 0 0
> exec
| ALTER TABLE `plain_ids` MODIFY COLUMN `v` bigint NOT NULL DEFAULT '0'
< ok 0 0
> exec
| ALTER TABLE `random_ids` ADD COLUMN `w` int DEFAULT NULL AFTER `v`
< ok 0 0
> exec
| ALTER TABLE `sharded_events` MODIFY COLUMN `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_audit` (`account_id`, `n`) AS SELECT `account_id` AS `account_id`,COUNT(1) AS `n` FROM `audit_log` GROUP BY `account_id`
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `plain_ids` WHERE `v`>1
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`, `phone`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` AS `phone` FROM `accounts` WHERE `status`=_UTF8MB4'open'
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `v`, `rn`) AS SELECT `id` AS `id`,`v` AS `v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `plain_ids`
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_phone
: bytes
| phone
: int64 1
: int64 1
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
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
| audit_log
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
| audit_log
: bytes
| idx_audit_account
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
< row
: bytes
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| clustered_codes
: bytes
| idx_v
: bytes
| v
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| new_codes
: bytes
| PRIMARY
: bytes
| code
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| phone
: int64 3
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| 'added'
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| bio
: int64 4
: null
: bytes
| YES
: bytes
| mediumtext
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
: int64 5
: bytes
| 'closed'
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
| tags
: int64 6
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 7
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
: int64 8
: bytes
| '1.0000'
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
| ratio
: int64 9
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
: int64 14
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
| seen
: int64 15
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 16
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 17
: null
: bytes
| YES
: bytes
| varchar(200)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s longer note'
: bytes
|
: bytes
|
< row
: bytes
| audit_log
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| audit_log
: bytes
| account_id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| audit_log
: bytes
| at
: int64 3
: bytes
| 'CURRENT_TIMESTAMP(3)'
: bytes
| YES
: bytes
| datetime(3)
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
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
: int64 3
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| w
: int64 3
: bytes
| 'x'
: bytes
| YES
: bytes
| varchar(5)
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
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(80)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2021'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| new_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| new_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| bigint(20)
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
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
: bytes
| w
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
| bigint(20)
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
| bigint(20)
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
| v_audit
: bytes
| account_id
: int64 1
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_audit
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_open_accounts
: bytes
| phone
: int64 3
: null
: bytes
| YES
: bytes
| varchar(20)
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 3
: null
: bytes
| YES
: bytes
| bigint(21)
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_audit
: bytes
| SELECT `account_id` AS `account_id`,COUNT(1) AS `n` FROM `omni50`.`audit_log` GROUP BY `account_id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>1
: bytes
| INVOKER
: bytes
| CASCADED
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` AS `phone` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id` AS `id`,`v` AS `v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_audit`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_audit
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_audit` (`account_id`, `n`) AS SELECT `account_id` AS `account_id`,COUNT(1) AS `n` FROM `omni50`.`audit_log` GROUP BY `account_id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>1
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`, `phone`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` AS `phone` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `v`, `rn`) AS SELECT `id` AS `id`,`v` AS `v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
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
| omni50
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
| omni50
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
| omni50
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
| seq_new
: int64 5
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
< row
: bytes
| seq_orders
: int64 10
: int64 1
: int64 20000
: int64 3
: int64 1
: int64 50
: bytes
| order seq
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
| 'customer accounts, changed'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| audit_log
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
| 'created'
: bytes
| PK_AUTO_RANDOM_BITS=4
: bytes
| CLUSTERED
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a changed \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| new_codes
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
| SHARD_BITS=2
: bytes
| NONCLUSTERED
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=5
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
| PK_AUTO_RANDOM_BITS=6
: bytes
| CLUSTERED
< row
: bytes
| v_audit
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `phone` varchar(20) DEFAULT NULL COMMENT 'added',
|   `bio` mediumtext DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'closed',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '1.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_phone` (`phone`),
|   KEY `idx_ratio` (`ratio`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts, changed'
> query
| SHOW CREATE TABLE `omni50`.`audit_log`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| audit_log
: bytes
| CREATE TABLE `audit_log` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(4) */,
|   `account_id` bigint(20) DEFAULT NULL,
|   `at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_audit_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='created'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=200 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   `w` varchar(5) DEFAULT 'x',
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(80) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2021',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a changed \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `omni50`.`new_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| new_codes
: bytes
| CREATE TABLE `new_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=2 */
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=5 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` bigint(20) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   `w` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_rand_base] AUTO_RANDOM_BASE=2 */
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| audit_log
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| new_codes
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_audit
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_new
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `phone` varchar(20) DEFAULT NULL COMMENT 'added',
|   `bio` mediumtext DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'closed',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '1.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_phone` (`phone`),
|   KEY `idx_ratio` (`ratio`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts, changed'
> query
| SHOW CREATE TABLE `audit_log`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| audit_log
: bytes
| CREATE TABLE `audit_log` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(4) */,
|   `account_id` bigint(20) DEFAULT NULL,
|   `at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_audit_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='created'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=200 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   `w` varchar(5) DEFAULT 'x',
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(80) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2021',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a changed \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `new_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| new_codes
: bytes
| CREATE TABLE `new_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=2 */
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=5 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` bigint(20) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   `w` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_rand_base] AUTO_RANDOM_BASE=2 */
> query
| SHOW CREATE VIEW `v_audit`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_audit
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_audit` (`account_id`, `n`) AS SELECT `account_id` AS `account_id`,COUNT(1) AS `n` FROM `omni50`.`audit_log` GROUP BY `account_id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>1
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`, `phone`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` AS `phone` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `v`, `rn`) AS SELECT `id` AS `id`,`v` AS `v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_new`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_new
: bytes
| CREATE SEQUENCE `seq_new` start with 5 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 20000 increment by 3 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE TABLE accounts (
| 	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
| 	email VARCHAR(190) NOT NULL,
| 	bio TEXT,
| 	status ENUM('open', 'closed') NOT NULL DEFAULT 'open',
| 	tags SET('a', 'b', 'c') DEFAULT 'a,b',
| 	literal_ts VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
| 	balance DECIMAL(12, 4) NOT NULL DEFAULT 0.0000,
| 	ratio DOUBLE DEFAULT 1.5,
| 	doc JSON,
| 	email_lower VARCHAR(190) GENERATED ALWAYS AS (LOWER(email)) VIRTUAL,
| 	display_tag VARCHAR(220) GENERATED ALWAYS AS (CONCAT(email, ':', 'v1')) STORED,
| 	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
| 	updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
| 	seen TIMESTAMP NULL DEFAULT NULL,
| 	born DATE DEFAULT '2000-01-01',
| 	note VARCHAR(100) CHARACTER SET utf8 COLLATE utf8_general_ci COMMENT 'owner''s note',
| 	UNIQUE KEY uk_email (email),
| 	KEY idx_bio_prefix (bio(32)),
| 	KEY idx_status_created (status, created_at) COMMENT 'status scan',
| 	KEY idx_ratio (ratio) INVISIBLE
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE sharded_events (
| 	id BIGINT PRIMARY KEY AUTO_RANDOM(5),
| 	account_id BIGINT NOT NULL,
| 	payload VARCHAR(128),
| 	KEY idx_account (account_id),
| 	CONSTRAINT fk_events_account FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE CASCADE ON UPDATE RESTRICT
| )
< ok 0 0
> exec
| CREATE TABLE random_ids (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT)
< ok 0 0
> exec
| CREATE TABLE clustered_codes (
| 	code VARCHAR(20) NOT NULL,
| 	region VARCHAR(10) NOT NULL,
| 	v INT,
| 	PRIMARY KEY (code, region) CLUSTERED
| )
< ok 0 0
> exec
| CREATE TABLE implicit_codes (code VARCHAR(20) PRIMARY KEY, v INT)
< ok 0 0
> exec
| CREATE TABLE nonclustered_ids (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 4 PRE_SPLIT_REGIONS = 2
< ok 0 0
> exec
| CREATE TABLE plain_ids (id INT PRIMARY KEY, v INT NOT NULL DEFAULT 0, UNIQUE KEY uk_v (v))
< ok 0 0
> exec
| CREATE TABLE keyless (a INT, b VARCHAR(10) CHARACTER SET latin1 COLLATE latin1_bin) SHARD_ROW_ID_BITS = 3
< ok 0 0
> exec
| CREATE TABLE cached_ids (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT) AUTO_ID_CACHE = 100
< ok 0 0
> exec
| CREATE TABLE latin_notes (
| 	id INT PRIMARY KEY,
| 	body VARCHAR(50),
| 	raw VARBINARY(16) DEFAULT 'ab',
| 	yr YEAR DEFAULT 2020,
| 	at TIME(2) DEFAULT '10:00:00',
| 	n INT UNSIGNED ZEROFILL
| ) DEFAULT CHARSET=latin1 COMMENT='it''s a \\ note'
< ok 0 0
> exec
| CREATE TABLE metrics_range (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p_low VALUES LESS THAN (100) COMMENT 'first',
| 	PARTITION p_high VALUES LESS THAN MAXVALUE COMMENT 'last'
| )
< ok 0 0
> exec
| CREATE TABLE metrics_shard (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p10 VALUES LESS THAN (10) COMMENT 'first tenth',
| 	PARTITION p2 VALUES LESS THAN (20),
| 	PARTITION p1 VALUES LESS THAN (30)
| )
< ok 0 0
> exec
| CREATE TABLE by_year (id INT NOT NULL, d DATE NOT NULL) PARTITION BY RANGE (YEAR(d)) (
| 	PARTITION p2019 VALUES LESS THAN (2020),
| 	PARTITION pmax VALUES LESS THAN MAXVALUE
| )
< ok 0 0
> exec
| CREATE TABLE by_day (id INT NOT NULL, d DATE NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (
| 	PARTITION p2020 VALUES LESS THAN ('2021-01-01'),
| 	PARTITION pmax VALUES LESS THAN (MAXVALUE)
| )
< ok 0 0
> exec
| CREATE TABLE hashed (id INT NOT NULL, v INT) PARTITION BY HASH (id) PARTITIONS 4
< ok 0 0
> exec
| CREATE SEQUENCE seq_orders START WITH 10 INCREMENT BY 2 MINVALUE 1 MAXVALUE 10000 CACHE 50 CYCLE COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE seq_plain
< ok 0 0
> exec
| CREATE SEQUENCE seq_nocache NOCACHE NOCYCLE
< ok 0 0
> exec
| CREATE VIEW v_open_accounts AS SELECT id AS acct_id, email AS acct_email FROM accounts WHERE status = 'open'
< ok 0 0
> exec
| CREATE VIEW v_named_cols (`renamed_id`) AS SELECT id FROM accounts
< ok 0 0
> exec
| CREATE VIEW v_named_cols_ref AS SELECT renamed_id FROM v_named_cols
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_checked AS SELECT id, v FROM plain_ids WHERE v > 0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_cascaded AS SELECT id, v FROM plain_ids WHERE v > 0 WITH CASCADED CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_event_counts AS SELECT a.id, COUNT(e.id) AS n FROM accounts a LEFT JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id
< ok 0 0
> exec
| CREATE VIEW v_union AS SELECT id FROM plain_ids UNION ALL SELECT ts FROM metrics_range
< ok 0 0
> exec
| CREATE VIEW v_ranked AS SELECT id, ROW_NUMBER() OVER (ORDER BY id) AS rn FROM plain_ids
< ok 0 0
> exec
| DROP VIEW `v_cascaded`
< ok 0 0
> exec
| DROP VIEW `v_union`
< ok 0 0
> exec
| ALTER TABLE `accounts` DROP INDEX `idx_ratio`
< ok 0 0
> exec
| ALTER TABLE `accounts` DROP INDEX `idx_status_created`
< ok 0 0
> exec
| DROP TABLE `keyless`
< ok 0 0
> exec
| DROP SEQUENCE `seq_nocache`
< ok 0 0
> exec
| CREATE SEQUENCE `seq_new` start with 5 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| ALTER SEQUENCE `seq_orders` MAXVALUE 20000 INCREMENT BY 3
< ok 0 0
> exec
| CREATE TABLE `audit_log` (
|   `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(4) */,
|   `account_id` bigint DEFAULT NULL,
|   `at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_audit_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='created'
< ok 0 0
> exec
| CREATE TABLE `new_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=2 */
< ok 0 0
> exec
| ALTER TABLE `accounts` COMMENT='customer accounts, changed'
< ok 0 0
> exec
| ALTER TABLE `accounts` ADD COLUMN `phone` varchar(20) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL COMMENT 'added' AFTER `email`
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `balance` decimal(12,4) NOT NULL DEFAULT '1.0000'
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `bio` mediumtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note'
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `status` enum('open','closed') CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT 'closed'
< ok 0 0
> exec
| ALTER TABLE `accounts` ADD KEY `idx_phone` (`phone`)
< ok 0 0
> exec
| ALTER TABLE `accounts` ADD KEY `idx_ratio` (`ratio`)
< ok 0 0
> exec
| ALTER TABLE `by_day` PARTITION BY RANGE COLUMNS(`d`)
| (PARTITION `p2020` VALUES LESS THAN ('2021-01-01'),
|  PARTITION `p2021` VALUES LESS THAN ('2022-01-01'),
|  PARTITION `pmax` VALUES LESS THAN (MAXVALUE))
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `cached_ids` AUTO_ID_CACHE=200
< ok 0 0
> exec
| ALTER TABLE `clustered_codes` MODIFY COLUMN `v` bigint DEFAULT NULL
< ok 0 0
> exec
| ALTER TABLE `clustered_codes` ADD KEY `idx_v` (`v`)
< ok 0 0
> exec
| ALTER TABLE `hashed` PARTITION BY HASH (`id`) PARTITIONS 6
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `implicit_codes` ADD COLUMN `w` varchar(5) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT 'x' AFTER `v`
< ok 0 0
> exec
| ALTER TABLE `latin_notes` COMMENT='it''s a changed \\ note'
< ok 0 0
> exec
| ALTER TABLE `latin_notes` MODIFY COLUMN `body` varchar(80) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
< ok 0 0
> exec
| ALTER TABLE `latin_notes` MODIFY COLUMN `yr` year(4) DEFAULT '2021'
< ok 0 0
> exec
| ALTER TABLE `metrics_shard` PARTITION BY RANGE (`ts`)
| (PARTITION `p10` VALUES LESS THAN (10) COMMENT 'first tenth',
|  PARTITION `p1` VALUES LESS THAN (30),
|  PARTITION `p40` VALUES LESS THAN (40) COMMENT 'added')
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `nonclustered_ids` SHARD_ROW_ID_BITS=5
< ok 0 0
> exec
| ALTER TABLE `plain_ids` MODIFY COLUMN `v` bigint NOT NULL DEFAULT '0'
< ok 0 0
> exec
| ALTER TABLE `random_ids` ADD COLUMN `w` int DEFAULT NULL AFTER `v`
< ok 0 0
> exec
| ALTER TABLE `sharded_events` MODIFY COLUMN `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_audit` (`account_id`, `n`) AS SELECT `account_id` AS `account_id`,COUNT(1) AS `n` FROM `audit_log` GROUP BY `account_id`
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `plain_ids` WHERE `v`>1
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`, `phone`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` AS `phone` FROM `accounts` WHERE `status`=_UTF8MB4'open'
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `v`, `rn`) AS SELECT `id` AS `id`,`v` AS `v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `plain_ids`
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_phone
: bytes
| phone
: int64 1
: int64 1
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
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
| audit_log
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
| audit_log
: bytes
| idx_audit_account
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
< row
: bytes
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| clustered_codes
: bytes
| idx_v
: bytes
| v
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| new_codes
: bytes
| PRIMARY
: bytes
| code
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| phone
: int64 3
: null
: bytes
| YES
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
: bytes
| 'added'
: bytes
|
: bytes
|
< row
: bytes
| accounts
: bytes
| bio
: int64 4
: null
: bytes
| YES
: bytes
| mediumtext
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
: int64 5
: bytes
| 'closed'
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
| tags
: int64 6
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 7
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
: int64 8
: bytes
| '1.0000'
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
| ratio
: int64 9
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
: int64 14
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
| seen
: int64 15
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 16
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 17
: null
: bytes
| YES
: bytes
| varchar(200)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s longer note'
: bytes
|
: bytes
|
< row
: bytes
| audit_log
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| audit_log
: bytes
| account_id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| audit_log
: bytes
| at
: int64 3
: bytes
| 'CURRENT_TIMESTAMP(3)'
: bytes
| YES
: bytes
| datetime(3)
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
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
: int64 3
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| w
: int64 3
: bytes
| 'x'
: bytes
| YES
: bytes
| varchar(5)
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
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(80)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2021'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| new_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| new_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| bigint(20)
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
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
: bytes
| w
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
| bigint(20)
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
| bigint(20)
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
| v_audit
: bytes
| account_id
: int64 1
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_audit
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_open_accounts
: bytes
| phone
: int64 3
: null
: bytes
| YES
: bytes
| varchar(20)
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 3
: null
: bytes
| YES
: bytes
| bigint(21)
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_audit
: bytes
| SELECT `account_id` AS `account_id`,COUNT(1) AS `n` FROM `omni50`.`audit_log` GROUP BY `account_id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>1
: bytes
| INVOKER
: bytes
| CASCADED
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` AS `phone` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id` AS `id`,`v` AS `v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_audit`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_audit
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_audit` (`account_id`, `n`) AS SELECT `account_id` AS `account_id`,COUNT(1) AS `n` FROM `omni50`.`audit_log` GROUP BY `account_id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>1
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`, `phone`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` AS `phone` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `v`, `rn`) AS SELECT `id` AS `id`,`v` AS `v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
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
| omni50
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
| omni50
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
| omni50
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
| seq_new
: int64 5
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
< row
: bytes
| seq_orders
: int64 10
: int64 1
: int64 20000
: int64 3
: int64 1
: int64 50
: bytes
| order seq
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
| 'customer accounts, changed'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| audit_log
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
| 'created'
: bytes
| PK_AUTO_RANDOM_BITS=4
: bytes
| CLUSTERED
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a changed \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| new_codes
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
| SHARD_BITS=2
: bytes
| NONCLUSTERED
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=5
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
| PK_AUTO_RANDOM_BITS=6
: bytes
| CLUSTERED
< row
: bytes
| v_audit
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `phone` varchar(20) DEFAULT NULL COMMENT 'added',
|   `bio` mediumtext DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'closed',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '1.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_phone` (`phone`),
|   KEY `idx_ratio` (`ratio`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts, changed'
> query
| SHOW CREATE TABLE `omni50`.`audit_log`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| audit_log
: bytes
| CREATE TABLE `audit_log` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(4) */,
|   `account_id` bigint(20) DEFAULT NULL,
|   `at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_audit_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='created'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=200 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   `w` varchar(5) DEFAULT 'x',
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(80) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2021',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a changed \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `omni50`.`new_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| new_codes
: bytes
| CREATE TABLE `new_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=2 */
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=5 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` bigint(20) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   `w` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_rand_base] AUTO_RANDOM_BASE=2 */
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| audit_log
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| new_codes
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_audit
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_new
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `phone` varchar(20) DEFAULT NULL COMMENT 'added',
|   `bio` mediumtext DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'closed',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '1.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_phone` (`phone`),
|   KEY `idx_ratio` (`ratio`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts, changed'
> query
| SHOW CREATE TABLE `audit_log`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| audit_log
: bytes
| CREATE TABLE `audit_log` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(4) */,
|   `account_id` bigint(20) DEFAULT NULL,
|   `at` datetime(3) DEFAULT CURRENT_TIMESTAMP(3),
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_audit_account` (`account_id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='created'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=200 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 4
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   `w` varchar(5) DEFAULT 'x',
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(80) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2021',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a changed \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p2` VALUES LESS THAN (20),
|   PARTITION `p1` VALUES LESS THAN (30)
| )
> query
| SHOW CREATE TABLE `new_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| new_codes
: bytes
| CREATE TABLE `new_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=2 */
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=5 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` bigint(20) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   `w` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_rand_base] AUTO_RANDOM_BASE=2 */
> query
| SHOW CREATE VIEW `v_audit`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_audit
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_audit` (`account_id`, `n`) AS SELECT `account_id` AS `account_id`,COUNT(1) AS `n` FROM `omni50`.`audit_log` GROUP BY `account_id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>1
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`, `phone`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email`,`phone` AS `phone` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `v`, `rn`) AS SELECT `id` AS `id`,`v` AS `v`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_new`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_new
: bytes
| CREATE SEQUENCE `seq_new` start with 5 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 20000 increment by 3 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE TABLE accounts (
| 	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
| 	email VARCHAR(190) NOT NULL,
| 	phone VARCHAR(20) DEFAULT NULL COMMENT 'added',
| 	bio MEDIUMTEXT,
| 	status ENUM('open', 'closed') NOT NULL DEFAULT 'closed',
| 	tags SET('a', 'b', 'c') DEFAULT 'a,b',
| 	literal_ts VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
| 	balance DECIMAL(12, 4) NOT NULL DEFAULT 1.0000,
| 	ratio DOUBLE DEFAULT 1.5,
| 	doc JSON,
| 	email_lower VARCHAR(190) GENERATED ALWAYS AS (LOWER(email)) VIRTUAL,
| 	display_tag VARCHAR(220) GENERATED ALWAYS AS (CONCAT(email, ':', 'v1')) STORED,
| 	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
| 	updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
| 	seen TIMESTAMP NULL DEFAULT NULL,
| 	born DATE DEFAULT '2000-01-01',
| 	note VARCHAR(200) CHARACTER SET utf8 COLLATE utf8_general_ci COMMENT 'owner''s longer note',
| 	UNIQUE KEY uk_email (email),
| 	KEY idx_bio_prefix (bio(32)),
| 	KEY idx_phone (phone),
| 	KEY idx_ratio (ratio)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts, changed'
< ok 0 0
> exec
| CREATE TABLE sharded_events (
| 	id BIGINT PRIMARY KEY AUTO_RANDOM(6),
| 	account_id BIGINT NOT NULL,
| 	payload VARCHAR(128),
| 	KEY idx_account (account_id),
| 	CONSTRAINT fk_events_account_v2 FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE RESTRICT
| )
< ok 0 0
> exec
| CREATE TABLE random_ids (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT, w INT)
< ok 0 0
> exec
| CREATE TABLE clustered_codes (
| 	code VARCHAR(20) NOT NULL,
| 	region VARCHAR(10) NOT NULL,
| 	v BIGINT,
| 	PRIMARY KEY (code, region) CLUSTERED,
| 	KEY idx_v (v)
| )
< ok 0 0
> exec
| CREATE TABLE implicit_codes (code VARCHAR(20) PRIMARY KEY, v INT, w VARCHAR(5) DEFAULT 'x')
< ok 0 0
> exec
| CREATE TABLE nonclustered_ids (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 5 PRE_SPLIT_REGIONS = 2
< ok 0 0
> exec
| CREATE TABLE plain_ids (id INT PRIMARY KEY, v BIGINT NOT NULL DEFAULT 0, UNIQUE KEY uk_v (v))
< ok 0 0
> exec
| CREATE TABLE cached_ids (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT) AUTO_ID_CACHE = 200
< ok 0 0
> exec
| CREATE TABLE latin_notes (
| 	id INT PRIMARY KEY,
| 	body VARCHAR(80),
| 	raw VARBINARY(16) DEFAULT 'ab',
| 	yr YEAR DEFAULT 2021,
| 	at TIME(2) DEFAULT '10:00:00',
| 	n INT UNSIGNED ZEROFILL
| ) DEFAULT CHARSET=latin1 COMMENT='it''s a changed \\ note'
< ok 0 0
> exec
| CREATE TABLE metrics_range (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p_low VALUES LESS THAN (100) COMMENT 'first',
| 	PARTITION p_high VALUES LESS THAN MAXVALUE COMMENT 'last'
| )
< ok 0 0
> exec
| CREATE TABLE metrics_shard (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p10 VALUES LESS THAN (10) COMMENT 'first tenth',
| 	PARTITION p1 VALUES LESS THAN (30),
| 	PARTITION p40 VALUES LESS THAN (40) COMMENT 'added'
| )
< ok 0 0
> exec
| CREATE TABLE by_year (id INT NOT NULL, d DATE NOT NULL) PARTITION BY RANGE (YEAR(d)) (
| 	PARTITION p2019 VALUES LESS THAN (2020),
| 	PARTITION pmax VALUES LESS THAN MAXVALUE
| )
< ok 0 0
> exec
| CREATE TABLE by_day (id INT NOT NULL, d DATE NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (
| 	PARTITION p2020 VALUES LESS THAN ('2021-01-01'),
| 	PARTITION p2021 VALUES LESS THAN ('2022-01-01'),
| 	PARTITION pmax VALUES LESS THAN (MAXVALUE)
| )
< ok 0 0
> exec
| CREATE TABLE hashed (id INT NOT NULL, v INT) PARTITION BY HASH (id) PARTITIONS 6
< ok 0 0
> exec
| CREATE TABLE audit_log (
| 	id BIGINT AUTO_RANDOM(4) PRIMARY KEY,
| 	account_id BIGINT,
| 	at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
| 	KEY idx_audit_account (account_id),
| 	CONSTRAINT fk_audit_account FOREIGN KEY (account_id) REFERENCES accounts (id)
| ) COMMENT='created'
< ok 0 0
> exec
| CREATE TABLE new_codes (code VARCHAR(20), v INT, PRIMARY KEY (code) NONCLUSTERED) SHARD_ROW_ID_BITS = 2
< ok 0 0
> exec
| CREATE SEQUENCE seq_orders START WITH 10 INCREMENT BY 3 MINVALUE 1 MAXVALUE 20000 CACHE 50 CYCLE COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE seq_plain
< ok 0 0
> exec
| CREATE SEQUENCE seq_new START WITH 5 NOCYCLE
< ok 0 0
> exec
| CREATE VIEW v_open_accounts AS SELECT id AS acct_id, email AS acct_email, phone FROM accounts WHERE status = 'open'
< ok 0 0
> exec
| CREATE VIEW v_named_cols (`renamed_id`) AS SELECT id FROM accounts
< ok 0 0
> exec
| CREATE VIEW v_named_cols_ref AS SELECT renamed_id FROM v_named_cols
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_checked AS SELECT id, v FROM plain_ids WHERE v > 1 WITH CASCADED CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_event_counts AS SELECT a.id, COUNT(e.id) AS n FROM accounts a LEFT JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id
< ok 0 0
> exec
| CREATE VIEW v_ranked AS SELECT id, v, ROW_NUMBER() OVER (ORDER BY id) AS rn FROM plain_ids
< ok 0 0
> exec
| CREATE VIEW v_audit AS SELECT account_id, COUNT(*) AS n FROM audit_log GROUP BY account_id
< ok 0 0
> exec
| DROP VIEW `v_audit`
< ok 0 0
> exec
| ALTER TABLE `accounts` DROP INDEX `idx_phone`
< ok 0 0
> exec
| ALTER TABLE `accounts` DROP INDEX `idx_ratio`
< ok 0 0
> exec
| ALTER TABLE `accounts` DROP COLUMN `phone`
< ok 0 0
> exec
| ALTER TABLE `clustered_codes` DROP INDEX `idx_v`
< ok 0 0
> exec
| ALTER TABLE `implicit_codes` DROP COLUMN `w`
< ok 0 0
> exec
| ALTER TABLE `random_ids` DROP COLUMN `w`
< ok 0 0
> exec
| DROP TABLE `audit_log`
< ok 0 0
> exec
| DROP TABLE `new_codes`
< ok 0 0
> exec
| DROP SEQUENCE `seq_new`
< ok 0 0
> exec
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| ALTER SEQUENCE `seq_orders` MAXVALUE 10000 INCREMENT BY 2
< ok 0 0
> exec
| CREATE TABLE `keyless` (
|   `a` int DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=3 */
< ok 0 0
> exec
| ALTER TABLE `accounts` COMMENT='customer accounts'
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `balance` decimal(12,4) NOT NULL DEFAULT '0.0000'
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `bio` text CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL
< error
| 8200 HY000 Unsupported modify column: length 65535 is less than origin 16777215, and tidb_enable_change_column_type is false
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note'
< error
| 8200 HY000 Unsupported modify column: length 100 is less than origin 200, and tidb_enable_change_column_type is false
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `status` enum('open','closed') CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT 'open'
< ok 0 0
> exec
| ALTER TABLE `accounts` ADD KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */
< ok 0 0
> exec
| ALTER TABLE `accounts` ADD KEY `idx_status_created` (`status`,`created_at`) COMMENT 'status scan'
< ok 0 0
> exec
| ALTER TABLE `by_day` PARTITION BY RANGE COLUMNS(`d`)
| (PARTITION `p2020` VALUES LESS THAN ('2021-01-01'),
|  PARTITION `pmax` VALUES LESS THAN (MAXVALUE))
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `cached_ids` AUTO_ID_CACHE=100
< ok 0 0
> exec
| ALTER TABLE `clustered_codes` MODIFY COLUMN `v` int DEFAULT NULL
< error
| 8200 HY000 Unsupported modify column: length 11 is less than origin 20, and tidb_enable_change_column_type is false
> exec
| ALTER TABLE `hashed` PARTITION BY HASH (`id`) PARTITIONS 4
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `latin_notes` COMMENT='it''s a \\ note'
< ok 0 0
> exec
| ALTER TABLE `latin_notes` MODIFY COLUMN `body` varchar(50) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
< error
| 8200 HY000 Unsupported modify column: length 50 is less than origin 80, and tidb_enable_change_column_type is false
> exec
| ALTER TABLE `latin_notes` MODIFY COLUMN `yr` year(4) DEFAULT '2020'
< ok 0 0
> exec
| ALTER TABLE `metrics_shard` PARTITION BY RANGE (`ts`)
| (PARTITION `p10` VALUES LESS THAN (10) COMMENT 'first tenth',
|  PARTITION `p2` VALUES LESS THAN (20),
|  PARTITION `p1` VALUES LESS THAN (30))
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `nonclustered_ids` SHARD_ROW_ID_BITS=4
< ok 0 0
> exec
| ALTER TABLE `plain_ids` MODIFY COLUMN `v` int NOT NULL DEFAULT '0'
< error
| 8200 HY000 Unsupported modify column: length 11 is less than origin 20, and tidb_enable_change_column_type is false
> exec
| ALTER TABLE `sharded_events` MODIFY COLUMN `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */
< error
| 8216 HY000 Invalid auto random: decreasing auto_random shard bits is not supported
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `plain_ids` WHERE `v`>0
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `plain_ids` WHERE `v`>0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `accounts` WHERE `status`=_UTF8MB4'open'
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `plain_ids`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `metrics_range`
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| NO
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| status
: int64 1
: int64 1
: bytes
| status scan
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| created_at
: int64 2
: int64 1
: bytes
| status scan
: null
: null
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
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| mediumtext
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
| tags
: int64 5
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 6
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
: int64 7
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
| ratio
: int64 8
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 9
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
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
| seen
: int64 14
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 15
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 16
: null
: bytes
| YES
: bytes
| varchar(200)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s longer note'
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
: int64 3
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(80)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2020'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| bigint(20)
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
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| bigint(20)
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
| bigint(20)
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
| v_cascaded
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_cascaded
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 2
: null
: bytes
| YES
: bytes
| bigint(21)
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
| v_union
: bytes
| id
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_cascaded
: bytes
| SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| INVOKER
: bytes
| LOCAL
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_union
: bytes
| SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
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
| omni50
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
| omni50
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
| omni50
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
| seq_nocache
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| p2021
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2022-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p4
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p5
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
< row
: bytes
| metrics_shard
: bytes
| p40
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 40
: bytes
| added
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| keyless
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
| SHARD_BITS=3
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=4
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
| PK_AUTO_RANDOM_BITS=6
: bytes
| CLUSTERED
< row
: bytes
| v_cascaded
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_union
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` mediumtext DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `p2021` VALUES LESS THAN ("2022-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 6
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(80) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p1` VALUES LESS THAN (30),
|   PARTITION `p40` VALUES LESS THAN (40)
| )
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` bigint(20) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account_v2` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| keyless
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_cascaded
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
< row
: bytes
| v_union
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_nocache
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` mediumtext DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `p2021` VALUES LESS THAN ("2022-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 6
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(80) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p1` VALUES LESS THAN (30),
|   PARTITION `p40` VALUES LESS THAN (40)
| )
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` bigint(20) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account_v2` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE VIEW `v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_nocache`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_nocache
: bytes
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE TABLE accounts (
| 	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
| 	email VARCHAR(190) NOT NULL,
| 	phone VARCHAR(20) DEFAULT NULL COMMENT 'added',
| 	bio MEDIUMTEXT,
| 	status ENUM('open', 'closed') NOT NULL DEFAULT 'closed',
| 	tags SET('a', 'b', 'c') DEFAULT 'a,b',
| 	literal_ts VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
| 	balance DECIMAL(12, 4) NOT NULL DEFAULT 1.0000,
| 	ratio DOUBLE DEFAULT 1.5,
| 	doc JSON,
| 	email_lower VARCHAR(190) GENERATED ALWAYS AS (LOWER(email)) VIRTUAL,
| 	display_tag VARCHAR(220) GENERATED ALWAYS AS (CONCAT(email, ':', 'v1')) STORED,
| 	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
| 	updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
| 	seen TIMESTAMP NULL DEFAULT NULL,
| 	born DATE DEFAULT '2000-01-01',
| 	note VARCHAR(200) CHARACTER SET utf8 COLLATE utf8_general_ci COMMENT 'owner''s longer note',
| 	UNIQUE KEY uk_email (email),
| 	KEY idx_bio_prefix (bio(32)),
| 	KEY idx_phone (phone),
| 	KEY idx_ratio (ratio)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts, changed'
< ok 0 0
> exec
| CREATE TABLE sharded_events (
| 	id BIGINT PRIMARY KEY AUTO_RANDOM(6),
| 	account_id BIGINT NOT NULL,
| 	payload VARCHAR(128),
| 	KEY idx_account (account_id),
| 	CONSTRAINT fk_events_account_v2 FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE RESTRICT
| )
< ok 0 0
> exec
| CREATE TABLE random_ids (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT, w INT)
< ok 0 0
> exec
| CREATE TABLE clustered_codes (
| 	code VARCHAR(20) NOT NULL,
| 	region VARCHAR(10) NOT NULL,
| 	v BIGINT,
| 	PRIMARY KEY (code, region) CLUSTERED,
| 	KEY idx_v (v)
| )
< ok 0 0
> exec
| CREATE TABLE implicit_codes (code VARCHAR(20) PRIMARY KEY, v INT, w VARCHAR(5) DEFAULT 'x')
< ok 0 0
> exec
| CREATE TABLE nonclustered_ids (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 5 PRE_SPLIT_REGIONS = 2
< ok 0 0
> exec
| CREATE TABLE plain_ids (id INT PRIMARY KEY, v BIGINT NOT NULL DEFAULT 0, UNIQUE KEY uk_v (v))
< ok 0 0
> exec
| CREATE TABLE cached_ids (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT) AUTO_ID_CACHE = 200
< ok 0 0
> exec
| CREATE TABLE latin_notes (
| 	id INT PRIMARY KEY,
| 	body VARCHAR(80),
| 	raw VARBINARY(16) DEFAULT 'ab',
| 	yr YEAR DEFAULT 2021,
| 	at TIME(2) DEFAULT '10:00:00',
| 	n INT UNSIGNED ZEROFILL
| ) DEFAULT CHARSET=latin1 COMMENT='it''s a changed \\ note'
< ok 0 0
> exec
| CREATE TABLE metrics_range (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p_low VALUES LESS THAN (100) COMMENT 'first',
| 	PARTITION p_high VALUES LESS THAN MAXVALUE COMMENT 'last'
| )
< ok 0 0
> exec
| CREATE TABLE metrics_shard (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p10 VALUES LESS THAN (10) COMMENT 'first tenth',
| 	PARTITION p1 VALUES LESS THAN (30),
| 	PARTITION p40 VALUES LESS THAN (40) COMMENT 'added'
| )
< ok 0 0
> exec
| CREATE TABLE by_year (id INT NOT NULL, d DATE NOT NULL) PARTITION BY RANGE (YEAR(d)) (
| 	PARTITION p2019 VALUES LESS THAN (2020),
| 	PARTITION pmax VALUES LESS THAN MAXVALUE
| )
< ok 0 0
> exec
| CREATE TABLE by_day (id INT NOT NULL, d DATE NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (
| 	PARTITION p2020 VALUES LESS THAN ('2021-01-01'),
| 	PARTITION p2021 VALUES LESS THAN ('2022-01-01'),
| 	PARTITION pmax VALUES LESS THAN (MAXVALUE)
| )
< ok 0 0
> exec
| CREATE TABLE hashed (id INT NOT NULL, v INT) PARTITION BY HASH (id) PARTITIONS 6
< ok 0 0
> exec
| CREATE TABLE audit_log (
| 	id BIGINT AUTO_RANDOM(4) PRIMARY KEY,
| 	account_id BIGINT,
| 	at DATETIME(3) DEFAULT CURRENT_TIMESTAMP(3),
| 	KEY idx_audit_account (account_id),
| 	CONSTRAINT fk_audit_account FOREIGN KEY (account_id) REFERENCES accounts (id)
| ) COMMENT='created'
< ok 0 0
> exec
| CREATE TABLE new_codes (code VARCHAR(20), v INT, PRIMARY KEY (code) NONCLUSTERED) SHARD_ROW_ID_BITS = 2
< ok 0 0
> exec
| CREATE SEQUENCE seq_orders START WITH 10 INCREMENT BY 3 MINVALUE 1 MAXVALUE 20000 CACHE 50 CYCLE COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE seq_plain
< ok 0 0
> exec
| CREATE SEQUENCE seq_new START WITH 5 NOCYCLE
< ok 0 0
> exec
| CREATE VIEW v_open_accounts AS SELECT id AS acct_id, email AS acct_email, phone FROM accounts WHERE status = 'open'
< ok 0 0
> exec
| CREATE VIEW v_named_cols (`renamed_id`) AS SELECT id FROM accounts
< ok 0 0
> exec
| CREATE VIEW v_named_cols_ref AS SELECT renamed_id FROM v_named_cols
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_checked AS SELECT id, v FROM plain_ids WHERE v > 1 WITH CASCADED CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_event_counts AS SELECT a.id, COUNT(e.id) AS n FROM accounts a LEFT JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id
< ok 0 0
> exec
| CREATE VIEW v_ranked AS SELECT id, v, ROW_NUMBER() OVER (ORDER BY id) AS rn FROM plain_ids
< ok 0 0
> exec
| CREATE VIEW v_audit AS SELECT account_id, COUNT(*) AS n FROM audit_log GROUP BY account_id
< ok 0 0
> exec
| DROP VIEW `v_audit`
< ok 0 0
> exec
| ALTER TABLE `accounts` DROP INDEX `idx_phone`
< ok 0 0
> exec
| ALTER TABLE `accounts` DROP INDEX `idx_ratio`
< ok 0 0
> exec
| ALTER TABLE `accounts` DROP COLUMN `phone`
< ok 0 0
> exec
| ALTER TABLE `clustered_codes` DROP INDEX `idx_v`
< ok 0 0
> exec
| ALTER TABLE `implicit_codes` DROP COLUMN `w`
< ok 0 0
> exec
| ALTER TABLE `random_ids` DROP COLUMN `w`
< ok 0 0
> exec
| DROP TABLE `audit_log`
< ok 0 0
> exec
| DROP TABLE `new_codes`
< ok 0 0
> exec
| DROP SEQUENCE `seq_new`
< ok 0 0
> exec
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
< ok 0 0
> exec
| ALTER SEQUENCE `seq_orders` MAXVALUE 10000 INCREMENT BY 2
< ok 0 0
> exec
| CREATE TABLE `keyless` (
|   `a` int DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=3 */
< ok 0 0
> exec
| ALTER TABLE `accounts` COMMENT='customer accounts'
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `balance` decimal(12,4) NOT NULL DEFAULT '0.0000'
< ok 0 0
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `bio` text CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL
< error
| 8200 HY000 Unsupported modify column: length 65535 is less than origin 16777215, and tidb_enable_change_column_type is false
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `note` varchar(100) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s note'
< error
| 8200 HY000 Unsupported modify column: length 100 is less than origin 200, and tidb_enable_change_column_type is false
> exec
| ALTER TABLE `accounts` MODIFY COLUMN `status` enum('open','closed') CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL DEFAULT 'open'
< ok 0 0
> exec
| ALTER TABLE `accounts` ADD KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */
< ok 0 0
> exec
| ALTER TABLE `accounts` ADD KEY `idx_status_created` (`status`,`created_at`) COMMENT 'status scan'
< ok 0 0
> exec
| ALTER TABLE `by_day` PARTITION BY RANGE COLUMNS(`d`)
| (PARTITION `p2020` VALUES LESS THAN ('2021-01-01'),
|  PARTITION `pmax` VALUES LESS THAN (MAXVALUE))
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `cached_ids` AUTO_ID_CACHE=100
< ok 0 0
> exec
| ALTER TABLE `clustered_codes` MODIFY COLUMN `v` int DEFAULT NULL
< error
| 8200 HY000 Unsupported modify column: length 11 is less than origin 20, and tidb_enable_change_column_type is false
> exec
| ALTER TABLE `hashed` PARTITION BY HASH (`id`) PARTITIONS 4
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `latin_notes` COMMENT='it''s a \\ note'
< ok 0 0
> exec
| ALTER TABLE `latin_notes` MODIFY COLUMN `body` varchar(50) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
< error
| 8200 HY000 Unsupported modify column: length 50 is less than origin 80, and tidb_enable_change_column_type is false
> exec
| ALTER TABLE `latin_notes` MODIFY COLUMN `yr` year(4) DEFAULT '2020'
< ok 0 0
> exec
| ALTER TABLE `metrics_shard` PARTITION BY RANGE (`ts`)
| (PARTITION `p10` VALUES LESS THAN (10) COMMENT 'first tenth',
|  PARTITION `p2` VALUES LESS THAN (20),
|  PARTITION `p1` VALUES LESS THAN (30))
< error
| 1105 HY000 alter table partition is unsupported
> exec
| ALTER TABLE `nonclustered_ids` SHARD_ROW_ID_BITS=4
< ok 0 0
> exec
| ALTER TABLE `plain_ids` MODIFY COLUMN `v` int NOT NULL DEFAULT '0'
< error
| 8200 HY000 Unsupported modify column: length 11 is less than origin 20, and tidb_enable_change_column_type is false
> exec
| ALTER TABLE `sharded_events` MODIFY COLUMN `id` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */
< error
| 8216 HY000 Invalid auto random: decreasing auto_random shard bits is not supported
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `plain_ids` WHERE `v`>0
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `plain_ids` WHERE `v`>0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `accounts` WHERE `status`=_UTF8MB4'open'
< ok 0 0
> exec
| CREATE OR REPLACE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `plain_ids`
< ok 0 0
> exec
| CREATE ALGORITHM=UNDEFINED SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `metrics_range`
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| idx_ratio
: bytes
| ratio
: int64 1
: int64 1
: bytes
|
: null
: null
: bytes
| NO
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| status
: int64 1
: int64 1
: bytes
| status scan
: null
: null
: bytes
| YES
< row
: bytes
| accounts
: bytes
| idx_status_created
: bytes
| created_at
: int64 2
: int64 1
: bytes
| status scan
: null
: null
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
| by_day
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
| by_day
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| cached_ids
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| code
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
| clustered_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
: bytes
|
: null
: null
: bytes
| YES
< row
: bytes
| implicit_codes
: bytes
| PRIMARY
: bytes
| code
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
| latin_notes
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
| nonclustered_ids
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
| plain_ids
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
| plain_ids
: bytes
| uk_v
: bytes
| v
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
| random_ids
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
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
| bigint(20)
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
| mediumtext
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
| tags
: int64 5
: bytes
| 'a,b'
: bytes
| YES
: bytes
| set('a','b','c')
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
: int64 6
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
: int64 7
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
| ratio
: int64 8
: bytes
| '1.5'
: bytes
| YES
: bytes
| double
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
| doc
: int64 9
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
: int64 10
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
: int64 11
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
: int64 12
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
: int64 13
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
| seen
: int64 14
: null
: bytes
| YES
: bytes
| timestamp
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
| born
: int64 15
: bytes
| '2000-01-01'
: bytes
| YES
: bytes
| date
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
| note
: int64 16
: null
: bytes
| YES
: bytes
| varchar(200)
: bytes
| utf8
: bytes
| utf8_general_ci
: bytes
| 'owner\'s longer note'
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_day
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| by_year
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| cached_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| clustered_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| clustered_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(10)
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
| clustered_codes
: bytes
| v
: int64 3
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| hashed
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| implicit_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(20)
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
| implicit_codes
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| keyless
: bytes
| b
: int64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| body
: int64 2
: null
: bytes
| YES
: bytes
| varchar(80)
: bytes
| latin1
: bytes
| latin1_bin
: bytes
| ''
: bytes
|
: bytes
|
< row
: bytes
| latin_notes
: bytes
| raw
: int64 3
: bytes
| 'ab'
: bytes
| YES
: bytes
| varbinary(16)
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
| latin_notes
: bytes
| yr
: int64 4
: bytes
| '2020'
: bytes
| YES
: bytes
| year(4) unsigned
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
| latin_notes
: bytes
| at
: int64 5
: bytes
| '10:00:00.00'
: bytes
| YES
: bytes
| time(2)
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
| latin_notes
: bytes
| n
: int64 6
: null
: bytes
| YES
: bytes
| int(10) unsigned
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
| ts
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
| bigint(20)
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
| int(11)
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
| bigint(20)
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
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| nonclustered_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| plain_ids
: bytes
| v
: int64 2
: bytes
| '0'
: bytes
| NO
: bytes
| bigint(20)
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
| random_ids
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| random_ids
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
| bigint(20)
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
| bigint(20)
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
| v_cascaded
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_cascaded
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_checked
: bytes
| v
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_event_counts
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_event_counts
: bytes
| n
: int64 2
: null
: bytes
| NO
: bytes
| bigint(21)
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
| v_named_cols
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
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
| ''
: bytes
|
: bytes
| auto_increment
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
| ''
: bytes
|
: bytes
| auto_increment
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
| v_ranked
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| v_ranked
: bytes
| rn
: int64 2
: null
: bytes
| YES
: bytes
| bigint(21)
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
| v_union
: bytes
| id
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
< row
: bytes
| v_cascaded
: bytes
| SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_checked
: bytes
| SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| INVOKER
: bytes
| LOCAL
< row
: bytes
| v_event_counts
: bytes
| SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols
: bytes
| SELECT `id` FROM `omni50`.`accounts`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_named_cols_ref
: bytes
| SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_open_accounts
: bytes
| SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_ranked
: bytes
| SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| DEFINER
: bytes
| CASCADED
< row
: bytes
| v_union
: bytes
| SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
: bytes
| DEFINER
: bytes
| CASCADED
> query
| SHOW CREATE VIEW `omni50`.`v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `omni50`.`v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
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
| omni50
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
| omni50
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
| omni50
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
| seq_nocache
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
< row
: bytes
| seq_plain
: int64 1
: int64 1
: int64 9223372036854775806
: int64 1
: int64 0
: int64 1000
: bytes
|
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| by_day
: bytes
| p2020
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| p2021
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2022-01-01"
: bytes
|
: bytes
|
< row
: bytes
| by_day
: bytes
| pmax
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| p2019
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| 2020
: bytes
|
: bytes
|
< row
: bytes
| by_year
: bytes
| pmax
: null
: bytes
| RANGE
: null
: bytes
| YEAR(`d`)
: null
: bytes
| MAXVALUE
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p3
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p4
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
< row
: bytes
| hashed
: bytes
| p5
: null
: bytes
| HASH
: null
: bytes
| `id`
: null
: bytes
|
: bytes
|
: bytes
|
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
< row
: bytes
| metrics_shard
: bytes
| p40
: null
: bytes
| RANGE
: null
: bytes
| `ts`
: null
: bytes
| 40
: bytes
| added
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| by_day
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| by_year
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| cached_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| clustered_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
< row
: bytes
| hashed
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| implicit_codes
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
< row
: bytes
| keyless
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
| SHARD_BITS=3
: bytes
| NONCLUSTERED
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| latin1_bin
: int64 0
: int64 0
: int64 0
: int64 0
: bytes
|
: bytes
| 'it\'s a \\ note'
: bytes
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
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
< row
: bytes
| nonclustered_ids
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
| SHARD_BITS=4
: bytes
| NONCLUSTERED
< row
: bytes
| plain_ids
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| random_ids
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
| PK_AUTO_RANDOM_BITS=6
: bytes
| CLUSTERED
< row
: bytes
| v_cascaded
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_checked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_event_counts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_ranked
: bytes
| VIEW
: bytes
|
: null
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
< row
: bytes
| v_union
: bytes
| VIEW
: bytes
|
: null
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
> query
| SHOW CREATE TABLE `omni50`.`accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` mediumtext DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `omni50`.`by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `p2021` VALUES LESS THAN ("2022-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `omni50`.`clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 6
> query
| SHOW CREATE TABLE `omni50`.`implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `omni50`.`latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(80) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `omni50`.`metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `omni50`.`metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p1` VALUES LESS THAN (30),
|   PARTITION `p40` VALUES LESS THAN (40)
| )
> query
| SHOW CREATE TABLE `omni50`.`nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `omni50`.`plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` bigint(20) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account_v2` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
< row
: bytes
| by_day
: bytes
| BASE TABLE
< row
: bytes
| by_year
: bytes
| BASE TABLE
< row
: bytes
| cached_ids
: bytes
| BASE TABLE
< row
: bytes
| clustered_codes
: bytes
| BASE TABLE
< row
: bytes
| hashed
: bytes
| BASE TABLE
< row
: bytes
| implicit_codes
: bytes
| BASE TABLE
< row
: bytes
| keyless
: bytes
| BASE TABLE
< row
: bytes
| latin_notes
: bytes
| BASE TABLE
< row
: bytes
| metrics_range
: bytes
| BASE TABLE
< row
: bytes
| metrics_shard
: bytes
| BASE TABLE
< row
: bytes
| nonclustered_ids
: bytes
| BASE TABLE
< row
: bytes
| plain_ids
: bytes
| BASE TABLE
< row
: bytes
| random_ids
: bytes
| BASE TABLE
< row
: bytes
| sharded_events
: bytes
| BASE TABLE
< row
: bytes
| v_cascaded
: bytes
| VIEW
< row
: bytes
| v_checked
: bytes
| VIEW
< row
: bytes
| v_event_counts
: bytes
| VIEW
< row
: bytes
| v_named_cols
: bytes
| VIEW
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
< row
: bytes
| v_open_accounts
: bytes
| VIEW
< row
: bytes
| v_ranked
: bytes
| VIEW
< row
: bytes
| v_union
: bytes
| VIEW
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
< row
: bytes
| seq_nocache
: bytes
| SEQUENCE
< row
: bytes
| seq_orders
: bytes
| SEQUENCE
< row
: bytes
| seq_plain
: bytes
| SEQUENCE
> query
| SHOW CREATE TABLE `accounts`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` mediumtext DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `tags` set('a','b','c') DEFAULT 'a,b',
|   `literal_ts` varchar(40) NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `ratio` double DEFAULT '1.5',
|   `doc` json DEFAULT NULL,
|   `email_lower` varchar(190) GENERATED ALWAYS AS (lower(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (concat(`email`, _utf8mb4':', _utf8mb4'v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `seen` timestamp NULL DEFAULT NULL,
|   `born` date DEFAULT '2000-01-01',
|   `note` varchar(200) CHARACTER SET utf8 COLLATE utf8_general_ci DEFAULT NULL COMMENT 'owner''s longer note',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_email` (`email`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   KEY `idx_ratio` (`ratio`) /*!80000 INVISIBLE */,
|   KEY `idx_status_created` (`status`,`created_at`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
> query
| SHOW CREATE TABLE `by_day`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_day
: bytes
| CREATE TABLE `by_day` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p2020` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `p2021` VALUES LESS THAN ("2022-01-01"),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `by_year`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| by_year
: bytes
| CREATE TABLE `by_year` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( YEAR(`d`) ) (
|   PARTITION `p2019` VALUES LESS THAN (2020),
|   PARTITION `pmax` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `cached_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| cached_ids
: bytes
| CREATE TABLE `cached_ids` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_id_cache] AUTO_ID_CACHE=100 */
> query
| SHOW CREATE TABLE `clustered_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| clustered_codes
: bytes
| CREATE TABLE `clustered_codes` (
|   `code` varchar(20) NOT NULL,
|   `region` varchar(10) NOT NULL,
|   `v` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `hashed`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| hashed
: bytes
| CREATE TABLE `hashed` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY HASH( `id` )
| PARTITIONS 6
> query
| SHOW CREATE TABLE `implicit_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| implicit_codes
: bytes
| CREATE TABLE `implicit_codes` (
|   `code` varchar(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| keyless
: bytes
| CREATE TABLE `keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=3 */
> query
| SHOW CREATE TABLE `latin_notes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| latin_notes
: bytes
| CREATE TABLE `latin_notes` (
|   `id` int(11) NOT NULL,
|   `body` varchar(80) DEFAULT NULL,
|   `raw` varbinary(16) DEFAULT 'ab',
|   `yr` year(4) DEFAULT '2020',
|   `at` time(2) DEFAULT '10:00:00.00',
|   `n` int(10) unsigned zerofill DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=latin1 COLLATE=latin1_bin COMMENT='it''s a \ note'
> query
| SHOW CREATE TABLE `metrics_range`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_range
: bytes
| CREATE TABLE `metrics_range` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p_low` VALUES LESS THAN (100),
|   PARTITION `p_high` VALUES LESS THAN (MAXVALUE)
| )
> query
| SHOW CREATE TABLE `metrics_shard`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| metrics_shard
: bytes
| CREATE TABLE `metrics_shard` (
|   `ts` int(11) NOT NULL,
|   `val` bigint(20) NOT NULL,
|   PRIMARY KEY (`ts`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE ( `ts` ) (
|   PARTITION `p10` VALUES LESS THAN (10),
|   PARTITION `p1` VALUES LESS THAN (30),
|   PARTITION `p40` VALUES LESS THAN (40)
| )
> query
| SHOW CREATE TABLE `nonclustered_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| nonclustered_ids
: bytes
| CREATE TABLE `nonclustered_ids` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=4 PRE_SPLIT_REGIONS=2 */
> query
| SHOW CREATE TABLE `plain_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| plain_ids
: bytes
| CREATE TABLE `plain_ids` (
|   `id` int(11) NOT NULL,
|   `v` bigint(20) NOT NULL DEFAULT '0',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   UNIQUE KEY `uk_v` (`v`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `random_ids`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| random_ids
: bytes
| CREATE TABLE `random_ids` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `sharded_events`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| sharded_events
: bytes
| CREATE TABLE `sharded_events` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(6) */,
|   `account_id` bigint(20) NOT NULL,
|   `payload` varchar(128) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_events_account_v2` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE VIEW `v_cascaded`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_cascaded
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_cascaded` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_checked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_checked
: bytes
| CREATE ALGORITHM=MERGE DEFINER=`root`@`172.17.0.1` SQL SECURITY INVOKER VIEW `v_checked` (`id`, `v`) AS SELECT `id` AS `id`,`v` AS `v` FROM `omni50`.`plain_ids` WHERE `v`>0
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_event_counts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_event_counts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_event_counts` (`id`, `n`) AS SELECT `a`.`id`,COUNT(`e`.`id`) AS `n` FROM `omni50`.`accounts` AS `a` LEFT JOIN `omni50`.`sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols` (`renamed_id`) AS SELECT `id` FROM `omni50`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_named_cols_ref`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_named_cols_ref` (`renamed_id`) AS SELECT `renamed_id` FROM `omni50`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_open_accounts`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_open_accounts
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_open_accounts` (`acct_id`, `acct_email`) AS SELECT `id` AS `acct_id`,`email` AS `acct_email` FROM `omni50`.`accounts` WHERE `status`=_UTF8MB4'open'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_ranked`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_ranked
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_ranked` (`id`, `rn`) AS SELECT `id` AS `id`,ROW_NUMBER() OVER (ORDER BY `id`) AS `rn` FROM `omni50`.`plain_ids`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE VIEW `v_union`
< result
< column "View" "VARCHAR"
< column "Create View" "VARCHAR"
< column "character_set_client" "VARCHAR"
< column "collation_connection" "VARCHAR"
< row
: bytes
| v_union
: bytes
| CREATE ALGORITHM=UNDEFINED DEFINER=`root`@`172.17.0.1` SQL SECURITY DEFINER VIEW `v_union` (`id`) AS SELECT `id` AS `id` FROM `omni50`.`plain_ids` UNION ALL SELECT `ts` AS `ts` FROM `omni50`.`metrics_range`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE SEQUENCE `seq_nocache`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_nocache
: bytes
| CREATE SEQUENCE `seq_nocache` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> query
| SHOW CREATE SEQUENCE `seq_orders`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_orders
: bytes
| CREATE SEQUENCE `seq_orders` start with 10 minvalue 1 maxvalue 10000 increment by 2 cache 50 cycle ENGINE=InnoDB COMMENT='order seq'
> query
| SHOW CREATE SEQUENCE `seq_plain`
< result
< column "Sequence" "VARCHAR"
< column "Create Sequence" "VARCHAR"
< row
: bytes
| seq_plain
: bytes
| CREATE SEQUENCE `seq_plain` start with 1 minvalue 1 maxvalue 9223372036854775806 increment by 1 cache 1000 nocycle ENGINE=InnoDB
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE TABLE bits (id INT PRIMARY KEY, flags BIT(8) DEFAULT b'111', mask BIT(1) NOT NULL DEFAULT b'0', wide BIT(64), extra BIT(4) DEFAULT b'11')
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| bits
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| bits
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| bits
: bytes
| flags
: int64 2
: bytes
|q "'\a'"
: bytes
| YES
: bytes
| bit(8) unsigned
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
| bits
: bytes
| mask
: int64 3
: bytes
| '\0'
: bytes
| NO
: bytes
| bit(1) unsigned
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
| bits
: bytes
| wide
: int64 4
: null
: bytes
| YES
: bytes
| bit(64) unsigned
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
| bits
: bytes
| extra
: int64 5
: bytes
|q "'\x03'"
: bytes
| YES
: bytes
| bit(4) unsigned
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| bits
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`bits`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| bits
: bytes
| CREATE TABLE `bits` (
|   `id` int(11) NOT NULL,
|   `flags` bit(8) DEFAULT b'111',
|   `mask` bit(1) NOT NULL DEFAULT b'0',
|   `wide` bit(64) DEFAULT NULL,
|   `extra` bit(4) DEFAULT b'11',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| bits
: bytes
| BASE TABLE
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
> query
| SHOW CREATE TABLE `bits`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| bits
: bytes
| CREATE TABLE `bits` (
|   `id` int(11) NOT NULL,
|   `flags` bit(8) DEFAULT b'111',
|   `mask` bit(1) NOT NULL DEFAULT b'0',
|   `wide` bit(64) DEFAULT NULL,
|   `extra` bit(4) DEFAULT b'11',
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE TABLE bits (id INT PRIMARY KEY, flags BIT(8) DEFAULT b'101', mask BIT(1) NOT NULL DEFAULT b'0', wide BIT(64))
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| bits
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| bits
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| bits
: bytes
| flags
: int64 2
: bytes
|q "'\x05'"
: bytes
| YES
: bytes
| bit(8) unsigned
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
| bits
: bytes
| mask
: int64 3
: bytes
| '\0'
: bytes
| NO
: bytes
| bit(1) unsigned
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
| bits
: bytes
| wide
: int64 4
: null
: bytes
| YES
: bytes
| bit(64) unsigned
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| bits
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`bits`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| bits
: bytes
| CREATE TABLE `bits` (
|   `id` int(11) NOT NULL,
|   `flags` bit(8) DEFAULT b'101',
|   `mask` bit(1) NOT NULL DEFAULT b'0',
|   `wide` bit(64) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
< row
: bytes
| bits
: bytes
| BASE TABLE
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
> query
| SHOW CREATE TABLE `bits`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| bits
: bytes
| CREATE TABLE `bits` (
|   `id` int(11) NOT NULL,
|   `flags` bit(8) DEFAULT b'101',
|   `mask` bit(1) NOT NULL DEFAULT b'0',
|   `wide` bit(64) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
|q "CREATE TABLE `bits` (\n  `id` int(11) NOT NULL,\n  `flags` bit(8) unsigned DEFAULT '\x05',\n  `mask` bit(1) unsigned NOT NULL DEFAULT '\\0',\n  `wide` bit(64) unsigned DEFAULT NULL,\n  PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin"
< error
|q "1064 42000 …line 3 column 26 near \"unsigned DEFAULT '\x05',\n  `mask` bit(1) unsigned NOT NULL DEFAULT '\\0',\n  `wide` bit(64) unsigned DEFAULT NULL,\n  PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin\" "
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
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
|q "CREATE TABLE `bits` (\n  `id` int(11) NOT NULL,\n  `flags` bit(8) unsigned DEFAULT '\x05',\n  `mask` bit(1) unsigned NOT NULL DEFAULT '\\0',\n  `wide` bit(64) unsigned DEFAULT NULL,\n  PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin"
< error
|q "1064 42000 …line 3 column 26 near \"unsigned DEFAULT '\x05',\n  `mask` bit(1) unsigned NOT NULL DEFAULT '\\0',\n  `wide` bit(64) unsigned DEFAULT NULL,\n  PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin\" "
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
> exec
| SET SESSION tidb_enable_clustered_index = ON
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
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
|q "CREATE TABLE `bits` (\n  `id` int(11) NOT NULL,\n  `flags` bit(8) unsigned DEFAULT '\x05',\n  `mask` bit(1) unsigned NOT NULL DEFAULT '\\0',\n  `wide` bit(64) unsigned DEFAULT NULL,\n  PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin"
< error
|q "1064 42000 …line 3 column 26 near \"unsigned DEFAULT '\x05',\n  `mask` bit(1) unsigned NOT NULL DEFAULT '\\0',\n  `wide` bit(64) unsigned DEFAULT NULL,\n  PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin\" "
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
> exec
| SET SESSION tidb_enable_clustered_index = INT_ONLY
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
|q "CREATE TABLE `bits` (\n  `id` int(11) NOT NULL,\n  `flags` bit(8) unsigned DEFAULT '\x05',\n  `mask` bit(1) unsigned NOT NULL DEFAULT '\\0',\n  `wide` bit(64) unsigned DEFAULT NULL,\n  PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin"
< error
|q "1064 42000 …line 3 column 26 near \"unsigned DEFAULT '\x05',\n  `mask` bit(1) unsigned NOT NULL DEFAULT '\\0',\n  `wide` bit(64) unsigned DEFAULT NULL,\n  PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */\n) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin\" "
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT TABLE_NAME, TABLE_TYPE FROM information_schema.TABLES WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "TABLE_TYPE" "VARCHAR"
> query
| SELECT SEQUENCE_NAME, 'SEQUENCE' FROM information_schema.SEQUENCES WHERE SEQUENCE_SCHEMA = ? ORDER BY SEQUENCE_NAME
: string
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "SEQUENCE" "VARCHAR" "string"
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| CREATE TABLE accounts (
| 	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
| 	email VARCHAR(190) NOT NULL,
| 	bio TEXT,
| 	status ENUM('open', 'closed') NOT NULL DEFAULT 'open',
| 	tags SET('a', 'b', 'c') DEFAULT 'a,b',
| 	literal_ts VARCHAR(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
| 	balance DECIMAL(12, 4) NOT NULL DEFAULT 0.0000,
| 	ratio DOUBLE DEFAULT 1.5,
| 	doc JSON,
| 	email_lower VARCHAR(190) GENERATED ALWAYS AS (LOWER(email)) VIRTUAL,
| 	display_tag VARCHAR(220) GENERATED ALWAYS AS (CONCAT(email, ':', 'v1')) STORED,
| 	created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
| 	updated_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
| 	seen TIMESTAMP NULL DEFAULT NULL,
| 	born DATE DEFAULT '2000-01-01',
| 	note VARCHAR(100) CHARACTER SET utf8 COLLATE utf8_general_ci COMMENT 'owner''s note',
| 	UNIQUE KEY uk_email (email),
| 	KEY idx_bio_prefix (bio(32)),
| 	KEY idx_status_created (status, created_at) COMMENT 'status scan',
| 	KEY idx_ratio (ratio) INVISIBLE
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE sharded_events (
| 	id BIGINT PRIMARY KEY AUTO_RANDOM(5),
| 	account_id BIGINT NOT NULL,
| 	payload VARCHAR(128),
| 	KEY idx_account (account_id),
| 	CONSTRAINT fk_events_account FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE CASCADE ON UPDATE RESTRICT
| )
< ok 0 0
> exec
| CREATE TABLE random_ids (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT)
< ok 0 0
> exec
| CREATE TABLE clustered_codes (
| 	code VARCHAR(20) NOT NULL,
| 	region VARCHAR(10) NOT NULL,
| 	v INT,
| 	PRIMARY KEY (code, region) CLUSTERED
| )
< ok 0 0
> exec
| CREATE TABLE implicit_codes (code VARCHAR(20) PRIMARY KEY, v INT)
< ok 0 0
> exec
| CREATE TABLE nonclustered_ids (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 4 PRE_SPLIT_REGIONS = 2
< ok 0 0
> exec
| CREATE TABLE plain_ids (id INT PRIMARY KEY, v INT NOT NULL DEFAULT 0, UNIQUE KEY uk_v (v))
< ok 0 0
> exec
| CREATE TABLE keyless (a INT, b VARCHAR(10) CHARACTER SET latin1 COLLATE latin1_bin) SHARD_ROW_ID_BITS = 3
< ok 0 0
> exec
| CREATE TABLE cached_ids (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT) AUTO_ID_CACHE = 100
< ok 0 0
> exec
| CREATE TABLE latin_notes (
| 	id INT PRIMARY KEY,
| 	body VARCHAR(50),
| 	raw VARBINARY(16) DEFAULT 'ab',
| 	yr YEAR DEFAULT 2020,
| 	at TIME(2) DEFAULT '10:00:00',
| 	n INT UNSIGNED ZEROFILL
| ) DEFAULT CHARSET=latin1 COMMENT='it''s a \\ note'
< ok 0 0
> exec
| CREATE TABLE metrics_range (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p_low VALUES LESS THAN (100) COMMENT 'first',
| 	PARTITION p_high VALUES LESS THAN MAXVALUE COMMENT 'last'
| )
< ok 0 0
> exec
| CREATE TABLE metrics_shard (
| 	ts INT NOT NULL,
| 	val BIGINT NOT NULL,
| 	PRIMARY KEY (ts)
| ) PARTITION BY RANGE (ts) (
| 	PARTITION p10 VALUES LESS THAN (10) COMMENT 'first tenth',
| 	PARTITION p2 VALUES LESS THAN (20),
| 	PARTITION p1 VALUES LESS THAN (30)
| )
< ok 0 0
> exec
| CREATE TABLE by_year (id INT NOT NULL, d DATE NOT NULL) PARTITION BY RANGE (YEAR(d)) (
| 	PARTITION p2019 VALUES LESS THAN (2020),
| 	PARTITION pmax VALUES LESS THAN MAXVALUE
| )
< ok 0 0
> exec
| CREATE TABLE by_day (id INT NOT NULL, d DATE NOT NULL, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (
| 	PARTITION p2020 VALUES LESS THAN ('2021-01-01'),
| 	PARTITION pmax VALUES LESS THAN (MAXVALUE)
| )
< ok 0 0
> exec
| CREATE TABLE hashed (id INT NOT NULL, v INT) PARTITION BY HASH (id) PARTITIONS 4
< ok 0 0
> exec
| CREATE SEQUENCE seq_orders START WITH 10 INCREMENT BY 2 MINVALUE 1 MAXVALUE 10000 CACHE 50 CYCLE COMMENT='order seq'
< ok 0 0
> exec
| CREATE SEQUENCE seq_plain
< ok 0 0
> exec
| CREATE SEQUENCE seq_nocache NOCACHE NOCYCLE
< ok 0 0
> exec
| CREATE VIEW v_open_accounts AS SELECT id AS acct_id, email AS acct_email FROM accounts WHERE status = 'open'
< ok 0 0
> exec
| CREATE VIEW v_named_cols (`renamed_id`) AS SELECT id FROM accounts
< ok 0 0
> exec
| CREATE VIEW v_named_cols_ref AS SELECT renamed_id FROM v_named_cols
< ok 0 0
> exec
| CREATE ALGORITHM=MERGE SQL SECURITY INVOKER VIEW v_checked AS SELECT id, v FROM plain_ids WHERE v > 0 WITH LOCAL CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_cascaded AS SELECT id, v FROM plain_ids WHERE v > 0 WITH CASCADED CHECK OPTION
< ok 0 0
> exec
| CREATE VIEW v_event_counts AS SELECT a.id, COUNT(e.id) AS n FROM accounts a LEFT JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id
< ok 0 0
> exec
| CREATE VIEW v_union AS SELECT id FROM plain_ids UNION ALL SELECT ts FROM metrics_range
< ok 0 0
> exec
| CREATE VIEW v_ranked AS SELECT id, ROW_NUMBER() OVER (ORDER BY id) AS rn FROM plain_ids
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT id, email FROM accounts WHERE status = 'open' AND created_at > '2020-01-01'
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Projection_4
: bytes
| 2666.67
: bytes
| root
: bytes
|
: bytes
| omni50.accounts.id, omni50.accounts.email
< row
: bytes
| └─Selection_5
: bytes
| 2666.67
: bytes
| root
: bytes
|
: bytes
| eq(omni50.accounts.status, "open")
< row
: bytes
|   └─TableReader_8
: bytes
| 3333.33
: bytes
| root
: bytes
|
: bytes
| data:Selection_7
< row
: bytes
|     └─Selection_7
: bytes
| 3333.33
: bytes
| cop[tikv]
: bytes
|
: bytes
| gt(omni50.accounts.created_at, 2020-01-01 00:00:00.000000)
< row
: bytes
|       └─TableFullScan_6
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:accounts
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT a.id, COUNT(*) AS n FROM accounts a JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id HAVING COUNT(*) > 1
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Projection_10
: bytes
| 6400.00
: bytes
| root
: bytes
|
: bytes
| omni50.accounts.id, Column#20
< row
: bytes
| └─Selection_11
: bytes
| 6400.00
: bytes
| root
: bytes
|
: bytes
| gt(Column#20, 1)
< row
: bytes
|   └─HashAgg_12
: bytes
| 8000.00
: bytes
| root
: bytes
|
: bytes
| group by:omni50.accounts.id, funcs:count(1)->Column#20, funcs:firstrow(omni50.accounts.id)->omni50.accounts.id
< row
: bytes
|     └─HashJoin_33
: bytes
| 12500.00
: bytes
| root
: bytes
|
: bytes
| inner join, equal:[eq(omni50.accounts.id, omni50.sharded_events.account_id)]
< row
: bytes
|       ├─IndexReader_50(Build)
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| index:IndexFullScan_49
< row
: bytes
|       │ └─IndexFullScan_49
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:e, index:idx_account(account_id)
: bytes
| keep order:false, stats:pseudo
< row
: bytes
|       └─IndexReader_42(Probe)
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| index:IndexFullScan_41
< row
: bytes
|         └─IndexFullScan_41
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:a, index:uk_email(email)
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT * FROM plain_ids WHERE v IN (SELECT ts FROM metrics_range WHERE val > 0)
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| HashJoin_25
: bytes
| 8333.33
: bytes
| root
: bytes
|
: bytes
| inner join, equal:[eq(omni50.plain_ids.v, omni50.metrics_range.ts)]
< row
: bytes
| ├─PartitionUnion_27(Build)
: bytes
| 6666.67
: bytes
| root
: bytes
|
: bytes
|
< row
: bytes
| │ ├─TableReader_30
: bytes
| 3333.33
: bytes
| root
: bytes
|
: bytes
| data:Selection_29
< row
: bytes
| │ │ └─Selection_29
: bytes
| 3333.33
: bytes
| cop[tikv]
: bytes
|
: bytes
| gt(omni50.metrics_range.val, 0)
< row
: bytes
| │ │   └─TableFullScan_28
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:metrics_range, partition:p_low
: bytes
| keep order:false, stats:pseudo
< row
: bytes
| │ └─TableReader_33
: bytes
| 3333.33
: bytes
| root
: bytes
|
: bytes
| data:Selection_32
< row
: bytes
| │   └─Selection_32
: bytes
| 3333.33
: bytes
| cop[tikv]
: bytes
|
: bytes
| gt(omni50.metrics_range.val, 0)
< row
: bytes
| │     └─TableFullScan_31
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:metrics_range, partition:p_high
: bytes
| keep order:false, stats:pseudo
< row
: bytes
| └─TableReader_35(Probe)
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_34
< row
: bytes
|   └─TableFullScan_34
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:plain_ids
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT id, ROW_NUMBER() OVER (PARTITION BY v ORDER BY id) AS rn FROM plain_ids
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Projection_7
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| omni50.plain_ids.id, Column#4
< row
: bytes
| └─Shuffle_14
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| execution info: concurrency:5, data sources:[TableReader_10]
< row
: bytes
|   └─Window_8
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| row_number()->Column#4 over(partition by omni50.plain_ids.v order by omni50.plain_ids.id)
< row
: bytes
|     └─Sort_13
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| omni50.plain_ids.v, omni50.plain_ids.id
< row
: bytes
|       └─TableReader_10
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_9
< row
: bytes
|         └─TableFullScan_9
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:plain_ids
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT id FROM plain_ids UNION SELECT ts FROM metrics_shard ORDER BY 1 LIMIT 10
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| TopN_19
: bytes
| 10.00
: bytes
| root
: bytes
|
: bytes
| Column#5, offset:0, count:10
< row
: bytes
| └─HashAgg_23
: bytes
| 32000.00
: bytes
| root
: bytes
|
: bytes
| group by:Column#5, funcs:firstrow(Column#5)->Column#5
< row
: bytes
|   └─Union_24
: bytes
| 40000.00
: bytes
| root
: bytes
|
: bytes
|
< row
: bytes
|     ├─TableReader_27
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_26
< row
: bytes
|     │ └─TableFullScan_26
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:plain_ids
: bytes
| keep order:false, stats:pseudo
< row
: bytes
|     └─PartitionUnion_31
: bytes
| 30000.00
: bytes
| root
: bytes
|
: bytes
|
< row
: bytes
|       ├─TableReader_33
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_32
< row
: bytes
|       │ └─TableFullScan_32
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:metrics_shard, partition:p10
: bytes
| keep order:false, stats:pseudo
< row
: bytes
|       ├─TableReader_35
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_34
< row
: bytes
|       │ └─TableFullScan_34
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:metrics_shard, partition:p2
: bytes
| keep order:false, stats:pseudo
< row
: bytes
|       └─TableReader_37
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_36
< row
: bytes
|         └─TableFullScan_36
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:metrics_shard, partition:p1
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT * FROM by_day WHERE d >= '2020-06-01'
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| PartitionUnion_8
: bytes
| 6666.67
: bytes
| root
: bytes
|
: bytes
|
< row
: bytes
| ├─IndexReader_14
: bytes
| 3333.33
: bytes
| root
: bytes
|
: bytes
| index:Selection_13
< row
: bytes
| │ └─Selection_13
: bytes
| 3333.33
: bytes
| cop[tikv]
: bytes
|
: bytes
| ge(omni50.by_day.d, 2020-06-01 00:00:00.000000)
< row
: bytes
| │   └─IndexFullScan_12
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:by_day, partition:p2020, index:PRIMARY(id, d)
: bytes
| keep order:false, stats:pseudo
< row
: bytes
| └─IndexReader_20
: bytes
| 3333.33
: bytes
| root
: bytes
|
: bytes
| index:Selection_19
< row
: bytes
|   └─Selection_19
: bytes
| 3333.33
: bytes
| cop[tikv]
: bytes
|
: bytes
| ge(omni50.by_day.d, 2020-06-01 00:00:00.000000)
< row
: bytes
|     └─IndexFullScan_18
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:by_day, partition:pmax, index:PRIMARY(id, d)
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT * FROM v_event_counts WHERE n > 0
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Projection_9
: bytes
| 6400.00
: bytes
| root
: bytes
|
: bytes
| omni50.accounts.id, Column#20
< row
: bytes
| └─Selection_10
: bytes
| 6400.00
: bytes
| root
: bytes
|
: bytes
| gt(Column#20, 0)
< row
: bytes
|   └─HashAgg_11
: bytes
| 8000.00
: bytes
| root
: bytes
|
: bytes
| group by:omni50.accounts.id, funcs:count(omni50.sharded_events.id)->Column#20, funcs:firstrow(omni50.accounts.id)->omni50.accounts.id
< row
: bytes
|     └─HashJoin_23
: bytes
| 12500.00
: bytes
| root
: bytes
|
: bytes
| left outer join, equal:[eq(omni50.accounts.id, omni50.sharded_events.account_id)]
< row
: bytes
|       ├─TableReader_38(Build)
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_37
< row
: bytes
|       │ └─TableFullScan_37
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:e
: bytes
| keep order:false, stats:pseudo
< row
: bytes
|       └─IndexReader_32(Probe)
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| index:IndexFullScan_31
< row
: bytes
|         └─IndexFullScan_31
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:a, index:uk_email(email)
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT /*+ USE_INDEX(accounts, uk_email) */ id FROM accounts WHERE email = 'x'
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Projection_4
: bytes
| 1.00
: bytes
| root
: bytes
|
: bytes
| omni50.accounts.id
< row
: bytes
| └─Point_Get_5
: bytes
| 1.00
: bytes
| root
: bytes
| table:accounts, index:uk_email(email)
: bytes
|
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT id FROM plain_ids WHERE id = 1 FOR UPDATE
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Point_Get_1
: bytes
| 1.00
: bytes
| root
: bytes
| table:plain_ids
: bytes
| handle:1
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT NEXTVAL(seq_plain)
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Projection_3
: bytes
| 1.00
: bytes
| root
: bytes
|
: bytes
| nextval(omni50.seq_plain)->Column#1
< row
: bytes
| └─TableDual_4
: bytes
| 1.00
: bytes
| root
: bytes
|
: bytes
| rows:1
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN TABLE plain_ids
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| TableReader_5
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_4
< row
: bytes
| └─TableFullScan_4
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:plain_ids
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT * FROM plain_ids
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| TableReader_5
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_4
< row
: bytes
| └─TableFullScan_4
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:plain_ids
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN SELECT * FROM plain_ids WHERE id > 1
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| TableReader_6
: bytes
| 3333.33
: bytes
| root
: bytes
|
: bytes
| data:TableRangeScan_5
< row
: bytes
| └─TableRangeScan_5
: bytes
| 3333.33
: bytes
| cop[tikv]
: bytes
| table:plain_ids
: bytes
| range:(1,+inf], keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN INSERT INTO plain_ids (id, v) VALUES (100, 1)
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Insert_1
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN INSERT INTO plain_ids (id, v) SELECT id + 1000, v FROM plain_ids
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Insert_1
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
< row
: bytes
| └─Projection_5
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| plus(omni50.plain_ids.id, 1000)->Column#5, omni50.plain_ids.v
< row
: bytes
|   └─TableReader_7
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_6
< row
: bytes
|     └─TableFullScan_6
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:plain_ids
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN REPLACE INTO plain_ids VALUES (1, 2)
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Insert_1
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN UPDATE accounts SET note = 'x' WHERE id = 1
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Update_4
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
< row
: bytes
| └─Point_Get_6
: bytes
| 1.00
: bytes
| root
: bytes
| table:accounts
: bytes
| handle:1
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN UPDATE accounts a JOIN sharded_events e ON e.account_id = a.id SET a.note = e.payload
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Update_6
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
< row
: bytes
| └─HashJoin_30
: bytes
| 12500.00
: bytes
| root
: bytes
|
: bytes
| inner join, equal:[eq(omni50.accounts.id, omni50.sharded_events.account_id)]
< row
: bytes
|   ├─TableReader_40(Build)
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_39
< row
: bytes
|   │ └─TableFullScan_39
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:e
: bytes
| keep order:false, stats:pseudo
< row
: bytes
|   └─TableReader_38(Probe)
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_37
< row
: bytes
|     └─TableFullScan_37
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:a
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN DELETE FROM sharded_events WHERE account_id = 1 ORDER BY id LIMIT 10
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Delete_6
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
< row
: bytes
| └─IndexLookUp_36
: bytes
| 10.00
: bytes
| root
: bytes
|
: bytes
| limit embedded(offset:0, count:10)
< row
: bytes
|   ├─Limit_35(Build)
: bytes
| 10.00
: bytes
| cop[tikv]
: bytes
|
: bytes
| offset:0, count:10
< row
: bytes
|   │ └─IndexRangeScan_33
: bytes
| 10.00
: bytes
| cop[tikv]
: bytes
| table:sharded_events, index:idx_account(account_id)
: bytes
| range:[1,1], keep order:true, stats:pseudo
< row
: bytes
|   └─TableRowIDScan_34(Probe)
: bytes
| 10.00
: bytes
| cop[tikv]
: bytes
| table:sharded_events
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN ALTER TABLE plain_ids ADD COLUMN z INT
< error
| 1064 42000 …line 1 column 13 near "ALTER TABLE plain_ids ADD COLUMN z INT" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT id, email FROM accounts WHERE status = 'open' AND created_at > '2020-01-01'
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT id, email FROM accounts WHERE status = 'open' AND created_at > '2020-01-01'" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT a.id, COUNT(*) AS n FROM accounts a JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id HAVING COUNT(*) > 1
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT a.id, COUNT(*) AS n FROM accounts a JOIN sharded_events e ON e.account_id = a.id GROUP BY a.id HAVING COUNT(*) > 1" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT * FROM plain_ids WHERE v IN (SELECT ts FROM metrics_range WHERE val > 0)
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT * FROM plain_ids WHERE v IN (SELECT ts FROM metrics_range WHERE val > 0)" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT id, ROW_NUMBER() OVER (PARTITION BY v ORDER BY id) AS rn FROM plain_ids
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT id, ROW_NUMBER() OVER (PARTITION BY v ORDER BY id) AS rn FROM plain_ids" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT id FROM plain_ids UNION SELECT ts FROM metrics_shard ORDER BY 1 LIMIT 10
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT id FROM plain_ids UNION SELECT ts FROM metrics_shard ORDER BY 1 LIMIT 10" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT * FROM by_day WHERE d >= '2020-06-01'
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT * FROM by_day WHERE d >= '2020-06-01'" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT * FROM v_event_counts WHERE n > 0
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT * FROM v_event_counts WHERE n > 0" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT /*+ USE_INDEX(accounts, uk_email) */ id FROM accounts WHERE email = 'x'
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT /*+ USE_INDEX(accounts, uk_email) */ id FROM accounts WHERE email = 'x'" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT id FROM plain_ids WHERE id = 1 FOR UPDATE
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT id FROM plain_ids WHERE id = 1 FOR UPDATE" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT NEXTVAL(seq_plain)
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT NEXTVAL(seq_plain)" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json TABLE plain_ids
< error
| 1064 42000 …line 1 column 24 near "tidb_json TABLE plain_ids" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT * FROM plain_ids
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT * FROM plain_ids" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json SELECT * FROM plain_ids WHERE id > 1
< error
| 1064 42000 …line 1 column 24 near "tidb_json SELECT * FROM plain_ids WHERE id > 1" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json INSERT INTO plain_ids (id, v) VALUES (100, 1)
< error
| 1064 42000 …line 1 column 24 near "tidb_json INSERT INTO plain_ids (id, v) VALUES (100, 1)" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json INSERT INTO plain_ids (id, v) SELECT id + 1000, v FROM plain_ids
< error
| 1064 42000 …line 1 column 24 near "tidb_json INSERT INTO plain_ids (id, v) SELECT id + 1000, v FROM plain_ids" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json REPLACE INTO plain_ids VALUES (1, 2)
< error
| 1064 42000 …line 1 column 24 near "tidb_json REPLACE INTO plain_ids VALUES (1, 2)" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json UPDATE accounts SET note = 'x' WHERE id = 1
< error
| 1064 42000 …line 1 column 24 near "tidb_json UPDATE accounts SET note = 'x' WHERE id = 1" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json UPDATE accounts a JOIN sharded_events e ON e.account_id = a.id SET a.note = e.payload
< error
| 1064 42000 …line 1 column 24 near "tidb_json UPDATE accounts a JOIN sharded_events e ON e.account_id = a.id SET a.note = e.payload" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json DELETE FROM sharded_events WHERE account_id = 1 ORDER BY id LIMIT 10
< error
| 1064 42000 …line 1 column 24 near "tidb_json DELETE FROM sharded_events WHERE account_id = 1 ORDER BY id LIMIT 10" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT=tidb_json ALTER TABLE plain_ids ADD COLUMN z INT
< error
| 1064 42000 …line 1 column 24 near "tidb_json ALTER TABLE plain_ids ADD COLUMN z INT" 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT `id`,`email` FROM `accounts` WHERE `status`='open' AND `created_at`>'2020-01-01' LIMIT 100
< result
< column "id" "BIGINT" "int64"
< column "email" "VARCHAR" "string"
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT `a`.`id`,COUNT(1) AS `n` FROM `accounts` AS `a` JOIN `sharded_events` AS `e` ON `e`.`account_id`=`a`.`id` GROUP BY `a`.`id` HAVING COUNT(1)>1 LIMIT 100
< result
< column "id" "BIGINT" "int64"
< column "n" "BIGINT" "int64"
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT * FROM `plain_ids` WHERE `v` IN (SELECT `ts` FROM `metrics_range` WHERE `val`>0) LIMIT 100
< result
< column "id" "INT" "int32"
< column "v" "INT" "int32"
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT `id`,ROW_NUMBER() OVER (PARTITION BY `v` ORDER BY `id`) AS `rn` FROM `plain_ids` LIMIT 100
< result
< column "id" "INT" "int32"
< column "rn" "BIGINT" "int64"
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT `id` FROM `plain_ids` UNION SELECT `ts` FROM `metrics_shard` ORDER BY 1 LIMIT 10
< result
< column "id" "INT" "int32"
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT * FROM `by_day` WHERE `d`>='2020-06-01' LIMIT 100
< result
< column "id" "INT" "int32"
< column "d" "DATE"
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT * FROM `v_event_counts` WHERE `n`>0 LIMIT 100
< result
< column "id" "BIGINT" "int64"
< column "n" "BIGINT" "int64"
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT `id` FROM `accounts` WHERE `email`='x' LIMIT 100
< result
< column "id" "BIGINT" "int64"
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT `id` FROM `plain_ids` WHERE `id`=1 LIMIT 100 FOR UPDATE
< result
< column "id" "INT" "int32"
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT NEXTVAL(`seq_plain`) LIMIT 100
< result
< column "NEXTVAL(`seq_plain`)" "BIGINT" "int64"
< row
: int64 1
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| TABLE `plain_ids` LIMIT 100
< result
< column "id" "INT" "int32"
< column "v" "INT" "int32"
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN FORMAT = 'brief' SELECT * FROM plain_ids
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| TableReader
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan
< row
: bytes
| └─TableFullScan
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:plain_ids
: bytes
| keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query ^
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| DESC FORMAT = 'row' SELECT * FROM plain_ids WHERE id > 1
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| TableReader_6
: bytes
| 3333.33
: bytes
| root
: bytes
|
: bytes
| data:TableRangeScan_5
< row
: bytes
| └─TableRangeScan_5
: bytes
| 3333.33
: bytes
| cop[tikv]
: bytes
| table:plain_ids
: bytes
| range:(1,+inf], keep order:false, stats:pseudo
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| EXPLAIN INSERT INTO plain_ids (id, v) VALUES (100, 1)
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Insert_1
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
> query
| EXPLAIN INSERT INTO plain_ids (id, v) SELECT id + 1000, v FROM plain_ids
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Insert_1
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
< row
: bytes
| └─Projection_5
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| plus(omni50.plain_ids.id, 1000)->Column#5, omni50.plain_ids.v
< row
: bytes
|   └─TableReader_7
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_6
< row
: bytes
|     └─TableFullScan_6
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:plain_ids
: bytes
| keep order:false, stats:pseudo
> query
| EXPLAIN REPLACE INTO plain_ids VALUES (1, 2)
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Insert_1
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
> query
| EXPLAIN UPDATE accounts SET note = 'x' WHERE id = 1
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Update_4
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
< row
: bytes
| └─Point_Get_6
: bytes
| 1.00
: bytes
| root
: bytes
| table:accounts
: bytes
| handle:1
> query
| EXPLAIN UPDATE accounts a JOIN sharded_events e ON e.account_id = a.id SET a.note = e.payload
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Update_6
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
< row
: bytes
| └─HashJoin_30
: bytes
| 12500.00
: bytes
| root
: bytes
|
: bytes
| inner join, equal:[eq(omni50.accounts.id, omni50.sharded_events.account_id)]
< row
: bytes
|   ├─TableReader_40(Build)
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_39
< row
: bytes
|   │ └─TableFullScan_39
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:e
: bytes
| keep order:false, stats:pseudo
< row
: bytes
|   └─TableReader_38(Probe)
: bytes
| 10000.00
: bytes
| root
: bytes
|
: bytes
| data:TableFullScan_37
< row
: bytes
|     └─TableFullScan_37
: bytes
| 10000.00
: bytes
| cop[tikv]
: bytes
| table:a
: bytes
| keep order:false, stats:pseudo
> query
| EXPLAIN DELETE FROM sharded_events WHERE account_id = 1 ORDER BY id LIMIT 10
< result
< column "id" "CHAR"
< column "estRows" "CHAR"
< column "task" "CHAR"
< column "access object" "CHAR"
< column "operator info" "CHAR"
< row
: bytes
| Delete_6
: bytes
| N/A
: bytes
| root
: bytes
|
: bytes
| N/A
< row
: bytes
| └─IndexLookUp_36
: bytes
| 10.00
: bytes
| root
: bytes
|
: bytes
| limit embedded(offset:0, count:10)
< row
: bytes
|   ├─Limit_35(Build)
: bytes
| 10.00
: bytes
| cop[tikv]
: bytes
|
: bytes
| offset:0, count:10
< row
: bytes
|   │ └─IndexRangeScan_33
: bytes
| 10.00
: bytes
| cop[tikv]
: bytes
| table:sharded_events, index:idx_account(account_id)
: bytes
| range:[1,1], keep order:true, stats:pseudo
< row
: bytes
|   └─TableRowIDScan_34(Probe)
: bytes
| 10.00
: bytes
| cop[tikv]
: bytes
| table:sharded_events
: bytes
| keep order:false, stats:pseudo
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_update (id INT PRIMARY KEY, a INT, b VARCHAR(10))
< ok 0 0
> exec
| INSERT INTO b_update VALUES (1, 1, 'x'), (2, 2, 'y'), (3, 3, 'z')
< ok 3 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| b_update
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_update
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_update
: bytes
| a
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_update
: bytes
| b
: int64 3
: null
: bytes
| YES
: bytes
| varchar(10)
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_update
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`b_update`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_update
: bytes
| CREATE TABLE `b_update` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_update`
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "b" "VARCHAR"
< row
: int64 1
: int64 1
: bytes
| x
< row
: int64 2
: int64 2
: bytes
| y
< row
: int64 3
: int64 3
: bytes
| z
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_update` LIKE `omni50`.`b_update`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_update` (`id`,`a`,`b`) SELECT `b_update`.`id`,`b_update`.`a`,`b_update`.`b` FROM b_update WHERE id < 3
< ok 2 0
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_update` COMMENT = 'task 1, source table (omni50, b_update)'
< ok 0 0
> exec
| UPDATE b_update SET a = a + 10 WHERE id < 3
< ok 2 0
> exec
| INSERT INTO `omni50`.`b_update` (`id`, `a`, `b`) SELECT `id`, `a`, `b` FROM `omni50_backup`.`_1__0_b_update` ON DUPLICATE KEY UPDATE `a` = VALUES(`a`)
< ok 4 0
> query
| SELECT * FROM `b_update`
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "b" "VARCHAR"
< row
: int64 1
: int64 1
: bytes
| x
< row
: int64 2
: int64 2
: bytes
| y
< row
: int64 3
: int64 3
: bytes
| z
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_delete (id BIGINT AUTO_INCREMENT PRIMARY KEY, v INT)
< ok 0 0
> exec
| INSERT INTO b_delete (v) VALUES (1), (2), (3)
< ok 3 1
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| b_delete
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_delete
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
| ''
: bytes
|
: bytes
| auto_increment
< row
: bytes
| b_delete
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_delete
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`b_delete`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_delete
: bytes
| CREATE TABLE `b_delete` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin AUTO_INCREMENT=2000001
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_delete`
< result
< column "id" "BIGINT" "int64"
< column "v" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
< row
: int64 3
: int64 3
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_delete` LIKE `omni50`.`b_delete`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_delete` (`id`,`v`) SELECT `b_delete`.`id`,`b_delete`.`v` FROM b_delete WHERE v > 0 ORDER BY id DESC LIMIT 2
< ok 2 2
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_delete` COMMENT = 'task 1, source table (omni50, b_delete)'
< ok 0 0
> exec
| DELETE FROM b_delete WHERE v > 0 ORDER BY id DESC LIMIT 2
< ok 2 0
> exec
| INSERT INTO `omni50`.`b_delete` (`id`, `v`) SELECT `id`, `v` FROM `omni50_backup`.`_1__0_b_delete`
< ok 2 3
> query
| SELECT * FROM `b_delete`
< result
< column "id" "BIGINT" "int64"
< column "v" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
< row
: int64 3
: int64 3
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_updates (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| INSERT INTO b_updates VALUES (1, 1), (2, 2), (3, 3), (4, 4), (5, 5), (6, 6)
< ok 6 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| b_updates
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_updates
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_updates
: bytes
| a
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_updates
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`b_updates`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_updates
: bytes
| CREATE TABLE `b_updates` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_updates`
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
< row
: int64 3
: int64 3
< row
: int64 4
: int64 4
< row
: int64 5
: int64 5
< row
: int64 6
: int64 6
> exec
| CREATE TABLE `omni50_backup`.`_1__b_updates_omni50` LIKE `omni50`.`b_updates`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__b_updates_omni50` (`id`,`a`)  (SELECT `b_updates`.`id`,`b_updates`.`a` FROM b_updates WHERE id = 1)
|   UNION DISTINCT
|   (SELECT `b_updates`.`id`,`b_updates`.`a` FROM b_updates WHERE id = 2)
|   UNION DISTINCT
|   (SELECT `b_updates`.`id`,`b_updates`.`a` FROM b_updates WHERE id = 3)
|   UNION DISTINCT
|   (SELECT `b_updates`.`id`,`b_updates`.`a` FROM b_updates WHERE id = 4)
|   UNION DISTINCT
|   (SELECT `b_updates`.`id`,`b_updates`.`a` FROM b_updates WHERE id = 5)
|   UNION DISTINCT
|   (SELECT `b_updates`.`id`,`b_updates`.`a` FROM b_updates WHERE id = 6)
< ok 6 0
> exec
| ALTER TABLE `omni50_backup`.`_1__b_updates_omni50` COMMENT = 'task 1, source table (omni50, b_updates)'
< ok 0 0
> exec
| UPDATE b_updates SET a = 10 WHERE id = 1
< ok 1 0
> exec
| UPDATE b_updates SET a = 20 WHERE id = 2
< ok 1 0
> exec
| UPDATE b_updates SET a = 30 WHERE id = 3
< ok 1 0
> exec
| UPDATE b_updates SET a = 40 WHERE id = 4
< ok 1 0
> exec
| UPDATE b_updates SET a = 50 WHERE id = 5
< ok 1 0
> exec
| UPDATE b_updates SET a = 60 WHERE id = 6
< ok 1 0
> exec
| INSERT INTO `omni50`.`b_updates` (`id`, `a`) SELECT `id`, `a` FROM `omni50_backup`.`_1__b_updates_omni50` ON DUPLICATE KEY UPDATE `a` = VALUES(`a`)
< ok 12 0
> query
| SELECT * FROM `b_updates`
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
< row
: int64 3
: int64 3
< row
: int64 4
: int64 4
< row
: int64 5
: int64 5
< row
: int64 6
: int64 6
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_parent (id INT PRIMARY KEY, v INT)
< ok 0 0
> exec
| CREATE TABLE b_child (id INT PRIMARY KEY, parent INT)
< ok 0 0
> exec
| INSERT INTO b_parent VALUES (1, 1), (2, 2)
< ok 2 0
> exec
| INSERT INTO b_child VALUES (1, 1), (2, 1), (3, 2)
< ok 3 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| b_child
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
| b_parent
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_child
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_child
: bytes
| parent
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_parent
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_parent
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_child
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| b_parent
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`b_child`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_child
: bytes
| CREATE TABLE `b_child` (
|   `id` int(11) NOT NULL,
|   `parent` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`b_parent`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_parent
: bytes
| CREATE TABLE `b_parent` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_parent`
< result
< column "id" "INT" "int32"
< column "v" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> query
| SELECT * FROM `b_child`
< result
< column "id" "INT" "int32"
< column "parent" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 1
< row
: int64 3
: int64 2
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_parent` LIKE `omni50`.`b_parent`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_parent` (`id`,`v`) SELECT DISTINCT `p`.`id`,`p`.`v` FROM b_parent p JOIN b_child c ON c.parent = p.id WHERE p.id = 1
< ok 1 0
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_parent` COMMENT = 'task 1, source table (omni50, b_parent)'
< ok 0 0
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_child` LIKE `omni50`.`b_child`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_child` (`id`,`parent`) SELECT DISTINCT `c`.`id`,`c`.`parent` FROM b_parent p JOIN b_child c ON c.parent = p.id WHERE p.id = 1
< ok 2 0
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_child` COMMENT = 'task 1, source table (omni50, b_child)'
< ok 0 0
> exec
| DELETE p, c FROM b_parent p JOIN b_child c ON c.parent = p.id WHERE p.id = 1
< ok 3 0
> exec
| INSERT INTO `omni50`.`b_child` (`id`, `parent`) SELECT `id`, `parent` FROM `omni50_backup`.`_1__0_b_child`
< ok 2 0
> exec
| INSERT INTO `omni50`.`b_parent` (`id`, `v`) SELECT `id`, `v` FROM `omni50_backup`.`_1__0_b_parent`
< ok 1 0
> query
| SELECT * FROM `b_parent`
< result
< column "id" "INT" "int32"
< column "v" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> query
| SELECT * FROM `b_child`
< result
< column "id" "INT" "int32"
< column "parent" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 1
< row
: int64 3
: int64 2
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_target (id INT PRIMARY KEY, v INT)
< ok 0 0
> exec
| CREATE TABLE b_source (id INT PRIMARY KEY, target INT)
< ok 0 0
> exec
| INSERT INTO b_target VALUES (1, 1), (2, 2)
< ok 2 0
> exec
| INSERT INTO b_source VALUES (1, 1), (2, 2)
< ok 2 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| b_source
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
| b_target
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_source
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_source
: bytes
| target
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_target
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_target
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_source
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
< row
: bytes
| b_target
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`b_source`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_source
: bytes
| CREATE TABLE `b_source` (
|   `id` int(11) NOT NULL,
|   `target` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
| SHOW CREATE TABLE `omni50`.`b_target`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_target
: bytes
| CREATE TABLE `b_target` (
|   `id` int(11) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_target`
< result
< column "id" "INT" "int32"
< column "v" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_target` LIKE `omni50`.`b_target`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_target` (`id`,`v`) SELECT DISTINCT `t`.`id`,`t`.`v` FROM b_target t JOIN b_source s ON s.target = t.id WHERE s.id = 2
< ok 1 0
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_target` COMMENT = 'task 1, source table (omni50, b_target)'
< ok 0 0
> exec
| UPDATE b_target t JOIN b_source s ON s.target = t.id SET t.v = s.id + 100 WHERE s.id = 2
< ok 1 0
> exec
| INSERT INTO `omni50`.`b_target` (`id`, `v`) SELECT `id`, `v` FROM `omni50_backup`.`_1__0_b_target` ON DUPLICATE KEY UPDATE `v` = VALUES(`v`)
< ok 2 0
> query
| SELECT * FROM `b_target`
< result
< column "id" "INT" "int32"
< column "v" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_generated (id INT PRIMARY KEY, a INT, g INT AS (a * 2) VIRTUAL, s INT AS (a + 1) STORED)
< ok 0 0
> exec
| INSERT INTO b_generated (id, a) VALUES (1, 1), (2, 2)
< ok 2 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| b_generated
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_generated
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_generated
: bytes
| a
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_generated
: bytes
| g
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
| ''
: bytes
| `a` * 2
: bytes
| VIRTUAL GENERATED
< row
: bytes
| b_generated
: bytes
| s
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
| ''
: bytes
| `a` + 1
: bytes
| STORED GENERATED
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_generated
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
| NOT_SHARDED(PK_IS_HANDLE)
: bytes
| CLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`b_generated`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_generated
: bytes
| CREATE TABLE `b_generated` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `g` int(11) GENERATED ALWAYS AS (`a` * 2) VIRTUAL,
|   `s` int(11) GENERATED ALWAYS AS (`a` + 1) STORED,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_generated`
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "g" "INT"
< column "s" "INT"
< row
: int64 1
: int64 1
: int64 2
: int64 2
< row
: int64 2
: int64 2
: int64 4
: int64 3
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_generated` LIKE `omni50`.`b_generated`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_generated` (`id`,`a`) SELECT `b_generated`.`id`,`b_generated`.`a` FROM b_generated WHERE id = 1
< ok 1 0
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_generated` COMMENT = 'task 1, source table (omni50, b_generated)'
< ok 0 0
> exec
| UPDATE b_generated SET a = 7 WHERE id = 1
< ok 1 0
> exec
| INSERT INTO `omni50`.`b_generated` (`id`, `a`) SELECT `id`, `a` FROM `omni50_backup`.`_1__0_b_generated` ON DUPLICATE KEY UPDATE `a` = VALUES(`a`)
< ok 2 0
> query
| SELECT * FROM `b_generated`
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "g" "INT"
< column "s" "INT"
< row
: int64 1
: int64 1
: int64 2
: int64 2
< row
: int64 2
: int64 2
: int64 4
: int64 3
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_random (id BIGINT AUTO_RANDOM PRIMARY KEY, v INT)
< ok 0 0
> exec
| SET @@allow_auto_random_explicit_insert = 1
< ok 0 0
> exec
| INSERT INTO b_random (id, v) VALUES (1, 1), (2, 2)
< ok 2 2
> exec
| SET @@allow_auto_random_explicit_insert = 0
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
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| b_random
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_random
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_random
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_random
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
> query
| SHOW CREATE TABLE `omni50`.`b_random`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_random
: bytes
| CREATE TABLE `b_random` (
|   `id` bigint(20) NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_rand_base] AUTO_RANDOM_BASE=30002 */
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_random`
< result
< column "id" "BIGINT" "int64"
< column "v" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_random` LIKE `omni50`.`b_random`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_random` (`id`,`v`) SELECT `b_random`.`id`,`b_random`.`v` FROM b_random WHERE v = 1
< error
| 8216 HY000 Invalid auto random: Explicit insertion on auto_random column is disabled. Try to set @@allow_auto_random_explicit_insert = true.
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_random` COMMENT = 'task 1, source table (omni50, b_random)'
< ok 0 0
> exec
| DELETE FROM b_random WHERE v = 1
< ok 1 0
> exec
| INSERT INTO `omni50`.`b_random` (`id`, `v`) SELECT `id`, `v` FROM `omni50_backup`.`_1__0_b_random`
< ok 0 0
> query
| SELECT * FROM `b_random`
< result
< column "id" "BIGINT" "int64"
< column "v" "INT"
< row
: int64 2
: int64 2
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_sharded (id BIGINT NOT NULL, v INT, PRIMARY KEY (id) NONCLUSTERED) SHARD_ROW_ID_BITS = 2
< ok 0 0
> exec
| INSERT INTO b_sharded VALUES (1, 1), (2, 2)
< ok 2 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| b_sharded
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_sharded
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_sharded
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_sharded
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
| SHARD_BITS=2
: bytes
| NONCLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`b_sharded`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_sharded
: bytes
| CREATE TABLE `b_sharded` (
|   `id` bigint(20) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin/*!90000 SHARD_ROW_ID_BITS=2 */
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_sharded`
< result
< column "id" "BIGINT" "int64"
< column "v" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_sharded` LIKE `omni50`.`b_sharded`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_sharded` (`id`,`v`) SELECT `b_sharded`.`id`,`b_sharded`.`v` FROM b_sharded WHERE id = 2
< ok 1 0
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_sharded` COMMENT = 'task 1, source table (omni50, b_sharded)'
< ok 0 0
> exec
| UPDATE b_sharded SET v = 5 WHERE id = 2
< ok 1 0
> exec
| INSERT INTO `omni50`.`b_sharded` (`id`, `v`) SELECT `id`, `v` FROM `omni50_backup`.`_1__0_b_sharded` ON DUPLICATE KEY UPDATE `v` = VALUES(`v`)
< ok 2 0
> query
| SELECT * FROM `b_sharded`
< result
< column "id" "BIGINT" "int64"
< column "v" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_codes (code VARCHAR(10) NOT NULL, region VARCHAR(5) NOT NULL, v INT, PRIMARY KEY (code, region) CLUSTERED)
< ok 0 0
> exec
| INSERT INTO b_codes VALUES ('a', 'x', 1), ('b', 'y', 2)
< ok 2 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| b_codes
: bytes
| PRIMARY
: bytes
| code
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
| b_codes
: bytes
| PRIMARY
: bytes
| region
: int64 2
: int64 0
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_codes
: bytes
| code
: int64 1
: null
: bytes
| NO
: bytes
| varchar(10)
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
| b_codes
: bytes
| region
: int64 2
: null
: bytes
| NO
: bytes
| varchar(5)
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
| b_codes
: bytes
| v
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_codes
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
| NOT_SHARDED
: bytes
| CLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`b_codes`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_codes
: bytes
| CREATE TABLE `b_codes` (
|   `code` varchar(10) NOT NULL,
|   `region` varchar(5) NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`code`,`region`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_codes`
< result
< column "code" "VARCHAR" "string"
< column "region" "VARCHAR" "string"
< column "v" "INT"
< row
: bytes
| a
: bytes
| x
: int64 1
< row
: bytes
| b
: bytes
| y
: int64 2
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_codes` LIKE `omni50`.`b_codes`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_codes` (`code`,`region`,`v`) SELECT `b_codes`.`code`,`b_codes`.`region`,`b_codes`.`v` FROM b_codes WHERE code = 'a'
< ok 1 0
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_codes` COMMENT = 'task 1, source table (omni50, b_codes)'
< ok 0 0
> exec
| DELETE FROM b_codes WHERE code = 'a'
< ok 1 0
> exec
| INSERT INTO `omni50`.`b_codes` (`code`, `region`, `v`) SELECT `code`, `region`, `v` FROM `omni50_backup`.`_1__0_b_codes`
< ok 1 0
> query
| SELECT * FROM `b_codes`
< result
< column "code" "VARCHAR" "string"
< column "region" "VARCHAR" "string"
< column "v" "INT"
< row
: bytes
| a
: bytes
| x
: int64 1
< row
: bytes
| b
: bytes
| y
: int64 2
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_parted (id INT NOT NULL, d DATE NOT NULL, v INT, PRIMARY KEY (id, d)) PARTITION BY RANGE COLUMNS (d) (PARTITION p0 VALUES LESS THAN ('2021-01-01'), PARTITION p1 VALUES LESS THAN (MAXVALUE))
< ok 0 0
> exec
| INSERT INTO b_parted VALUES (1, '2020-01-01', 1), (2, '2022-01-01', 2)
< ok 2 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| b_parted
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
| b_parted
: bytes
| PRIMARY
: bytes
| d
: int64 2
: int64 0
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_parted
: bytes
| id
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_parted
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_parted
: bytes
| v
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
< row
: bytes
| b_parted
: bytes
| p0
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| "2021-01-01"
: bytes
|
: bytes
|
< row
: bytes
| b_parted
: bytes
| p1
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| d
: null
: bytes
| MAXVALUE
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_parted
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`b_parted`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_parted
: bytes
| CREATE TABLE `b_parted` (
|   `id` int(11) NOT NULL,
|   `d` date NOT NULL,
|   `v` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`,`d`) /*T![clustered_index] NONCLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE COLUMNS(d) (
|   PARTITION `p0` VALUES LESS THAN ("2021-01-01"),
|   PARTITION `p1` VALUES LESS THAN (MAXVALUE)
| )
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_parted`
< result
< column "id" "INT" "int32"
< column "d" "DATE"
< column "v" "INT"
< row
: int64 2
: bytes
| 2022-01-01
: int64 2
< row
: int64 1
: bytes
| 2020-01-01
: int64 1
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_parted` LIKE `omni50`.`b_parted`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_parted` (`id`,`d`,`v`) SELECT `b_parted`.`id`,`b_parted`.`d`,`b_parted`.`v` FROM b_parted WHERE d > '2019-01-01'
< ok 2 0
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_parted` COMMENT = 'task 1, source table (omni50, b_parted)'
< ok 0 0
> exec
| UPDATE b_parted SET v = v + 1 WHERE d > '2019-01-01'
< ok 2 0
> exec
| INSERT INTO `omni50`.`b_parted` (`id`, `d`, `v`) SELECT `id`, `d`, `v` FROM `omni50_backup`.`_1__0_b_parted` ON DUPLICATE KEY UPDATE `v` = VALUES(`v`)
< ok 4 0
> query
| SELECT * FROM `b_parted`
< result
< column "id" "INT" "int32"
< column "d" "DATE"
< column "v" "INT"
< row
: int64 1
: bytes
| 2020-01-01
: int64 1
< row
: int64 2
: bytes
| 2022-01-01
: int64 2
> exec
| DROP DATABASE IF EXISTS omni50
< ok 0 0
> exec
| CREATE DATABASE omni50
< ok 0 0
> exec
| USE omni50
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni50_backup
< ok 0 0
> exec
| CREATE DATABASE omni50_backup
< ok 0 0
> exec
| CREATE TABLE b_keyless (a INT, b INT)
< ok 0 0
> exec
| INSERT INTO b_keyless VALUES (1, 1), (1, 1), (2, 2)
< ok 3 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR" "string"
< row
: bytes
| 5.7.25-TiDB-v5.0.0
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
| omni50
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR" "string"
< column "ORDINAL_POSITION" "BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "MEDIUMTEXT"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR" "string"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "GENERATION_EXPRESSION" "TEXT" "string"
< column "EXTRA" "VARCHAR"
< row
: bytes
| b_keyless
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
| ''
: bytes
|
: bytes
|
< row
: bytes
| b_keyless
: bytes
| b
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
| omni50
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "LONGTEXT" "string"
< column "IFNULL(SECURITY_TYPE, '')" "VARCHAR" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR" "string"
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
| omni50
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
| omni50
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
| omni50
< result
< column "SEQUENCE_NAME" "VARCHAR" "string"
< column "START" "BIGINT"
< column "MIN_VALUE" "BIGINT"
< column "MAX_VALUE" "BIGINT"
< column "INCREMENT" "BIGINT" "int64"
< column "CYCLE" "TINYINT" "int8"
< column "CACHE_VALUE" "BIGINT"
< column "IFNULL(COMMENT, '')" "VARCHAR" "string"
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
| 			''
| 		FROM INFORMATION_SCHEMA.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME ASC, PARTITION_ORDINAL_POSITION ASC, SUBPARTITION_ORDINAL_POSITION ASC;
| 	
: string
| omni50
< result
< column "TABLE_NAME" "VARCHAR"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "LONGTEXT"
< column "SUBPARTITION_EXPRESSION" "LONGTEXT"
< column "PARTITION_DESCRIPTION" "LONGTEXT"
< column "PARTITION_COMMENT" "VARCHAR"
< column "" "VARCHAR" "string"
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
| 			IFNULL(TIDB_PK_TYPE, '')
| 		FROM information_schema.TABLES
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni50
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
< row
: bytes
| b_keyless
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
| NOT_SHARDED
: bytes
| NONCLUSTERED
> query
| SHOW CREATE TABLE `omni50`.`b_keyless`
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| b_keyless
: bytes
| CREATE TABLE `b_keyless` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni50
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| SET SESSION sql_mode = @omni_saved_sql_mode
< ok 0 0
> query
| SELECT * FROM `b_keyless`
< result
< column "a" "INT"
< column "b" "INT"
< row
: int64 1
: int64 1
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| CREATE TABLE `omni50_backup`.`_1__0_b_keyless` LIKE `omni50`.`b_keyless`
< ok 0 0
> exec
| INSERT INTO `omni50_backup`.`_1__0_b_keyless` (`a`,`b`) SELECT `b_keyless`.`a`,`b_keyless`.`b` FROM b_keyless WHERE a = 1
< ok 2 0
> exec
| ALTER TABLE `omni50_backup`.`_1__0_b_keyless` COMMENT = 'task 1, source table (omni50, b_keyless)'
< ok 0 0
> exec
| DELETE FROM b_keyless WHERE a = 1
< ok 2 0
> exec
| INSERT INTO `omni50`.`b_keyless` (`a`, `b`) SELECT `a`, `b` FROM `omni50_backup`.`_1__0_b_keyless`
< ok 2 0
> query
| SELECT * FROM `b_keyless`
< result
< column "a" "INT"
< column "b" "INT"
< row
: int64 2
: int64 2
< row
: int64 1
: int64 1
< row
: int64 1
: int64 1
> exec
| CREATE DATABASE `omni50_charset_0` CHARACTER SET utf8mb4 COLLATE utf8mb4_bin
< ok 0 0
> query
| SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni50_charset_0
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_bin
> exec
| DROP DATABASE omni50_charset_0
< ok 0 0
> exec
| CREATE DATABASE `omni50_charset_1` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci
< ok 0 0
> query
| SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni50_charset_1
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> exec
| DROP DATABASE omni50_charset_1
< ok 0 0
> exec
| CREATE DATABASE `omni50_charset_2` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci
< ok 0 0
> query
| SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni50_charset_2
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8mb4
: bytes
| utf8mb4_unicode_ci
> exec
| DROP DATABASE omni50_charset_2
< ok 0 0
> exec
| CREATE DATABASE `omni50_charset_3` CHARACTER SET utf8 COLLATE utf8_bin
< ok 0 0
> query
| SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni50_charset_3
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8
: bytes
| utf8_bin
> exec
| DROP DATABASE omni50_charset_3
< ok 0 0
> exec
| CREATE DATABASE `omni50_charset_4` CHARACTER SET utf8 COLLATE utf8_general_ci
< ok 0 0
> query
| SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni50_charset_4
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| utf8
: bytes
| utf8_general_ci
> exec
| DROP DATABASE omni50_charset_4
< ok 0 0
> exec
| CREATE DATABASE `omni50_charset_5` CHARACTER SET latin1 COLLATE latin1_bin
< ok 0 0
> query
| SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni50_charset_5
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| latin1
: bytes
| latin1_bin
> exec
| DROP DATABASE omni50_charset_5
< ok 0 0
> exec
| CREATE DATABASE `omni50_charset_6` CHARACTER SET ascii COLLATE ascii_bin
< ok 0 0
> query
| SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni50_charset_6
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| ascii
: bytes
| ascii_bin
> exec
| DROP DATABASE omni50_charset_6
< ok 0 0
> exec
| CREATE DATABASE `omni50_charset_7` CHARACTER SET binary COLLATE binary
< ok 0 0
> query
| SELECT DEFAULT_CHARACTER_SET_NAME, DEFAULT_COLLATION_NAME FROM information_schema.SCHEMATA WHERE SCHEMA_NAME = ?
: string
| omni50_charset_7
< result
< column "DEFAULT_CHARACTER_SET_NAME" "VARCHAR"
< column "DEFAULT_COLLATION_NAME" "VARCHAR"
< row
: bytes
| binary
: bytes
| binary
> exec
| DROP DATABASE omni50_charset_7
< ok 0 0
