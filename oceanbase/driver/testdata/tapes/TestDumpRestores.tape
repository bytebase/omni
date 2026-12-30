-- pin: default oceanbase/oceanbase-ce:4.3.5.6-106000012026040916 sha256:31086a6900c21c479c2bcd942b6a28c53b17a51f4e9b9eb8eafcc596adfcd2e3 v4.3.5_CE_BP6

== TestDumpRestores default#1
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
| 	reviewed_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
| 	note VARCHAR(100) COMMENT 'owner''s note',
| 	UNIQUE KEY uk_email (email),
| 	KEY idx_bio_prefix (bio(32))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='customer accounts';
< ok 0 0
> exec
| CREATE TABLE orders (
| 	id BIGINT NOT NULL AUTO_INCREMENT PRIMARY KEY,
| 	account_id BIGINT NOT NULL,
| 	total INT NOT NULL,
| 	KEY idx_account (account_id),
| 	CONSTRAINT fk_orders_account FOREIGN KEY (account_id) REFERENCES accounts (id) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;
< ok 0 0
> exec
| CREATE TABLE p_range (id INT, sold DATE) PARTITION BY RANGE (YEAR(sold)) (PARTITION p2020 VALUES LESS THAN (2021), PARTITION p_max VALUES LESS THAN MAXVALUE);
< ok 0 0
> exec
| CREATE TABLE p_range_cols (a INT, b VARCHAR(10)) PARTITION BY RANGE COLUMNS (a, b) (PARTITION p0 VALUES LESS THAN (10, 'm'), PARTITION p1 VALUES LESS THAN (MAXVALUE, MAXVALUE));
< ok 0 0
> exec
| CREATE TABLE p_list (a INT) PARTITION BY LIST (a) (PARTITION p_low VALUES IN (1, 2), PARTITION p_rest VALUES IN (DEFAULT));
< ok 0 0
> exec
| CREATE TABLE p_list_cols (a INT, b CHAR(2)) PARTITION BY LIST COLUMNS (a, b) (PARTITION p0 VALUES IN ((1, 'a'), (2, 'b')), PARTITION p1 VALUES IN ((3, 'c')));
< ok 0 0
> exec
| CREATE TABLE p_hash (a INT) PARTITION BY HASH (a) PARTITIONS 3;
< ok 0 0
> exec
| CREATE TABLE p_key (a INT PRIMARY KEY, b INT) PARTITION BY KEY () PARTITIONS 2;
< ok 0 0
> exec
| CREATE TABLE p_sub (a INT, b INT) PARTITION BY RANGE (a) SUBPARTITION BY HASH (b) SUBPARTITIONS 2 (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20));
< ok 0 0
> exec
| CREATE TABLE p_sub_named (a INT, b INT) PARTITION BY LIST (a) SUBPARTITION BY RANGE (b) (PARTITION p0 VALUES IN (1) (SUBPARTITION s0 VALUES LESS THAN (5), SUBPARTITION s1 VALUES LESS THAN MAXVALUE), PARTITION p1 VALUES IN (2) (SUBPARTITION s2 VALUES LESS THAN MAXVALUE));
< ok 0 0
> exec
| CREATE TABLE p_auto (a INT PRIMARY KEY) PARTITION BY RANGE () SIZE ('128MB');
< ok 0 0
> exec
| CREATE TABLE p_sub_template (a INT, b INT) PARTITION BY RANGE (a) SUBPARTITION BY LIST (b) SUBPARTITION TEMPLATE (SUBPARTITION s0 VALUES IN (1), SUBPARTITION s1 VALUES IN (DEFAULT)) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20));
< ok 0 0
> exec
| CREATE TABLE t_column_facts (
| 	id INT PRIMARY KEY,
| 	n INT DEFAULT ((1 + 1)),
| 	tag VARCHAR(20) DEFAULT (CONCAT('a', 'b')),
| 	literal VARCHAR(20) DEFAULT '(1 + 1)',
| 	secret INT INVISIBLE,
| 	j JSON,
| 	KEY k_tags ((CAST(j->'$.tags' AS UNSIGNED ARRAY))),
| 	KEY k_lead_tags (n, (CAST(j->'$.ids' AS UNSIGNED ARRAY)), tag),
| 	CONSTRAINT chk_literal CHECK (literal <> 'it''s' AND literal NOT LIKE '%\\_%')
| );
< ok 0 0
> exec
| CREATE EXTERNAL TABLE ext_feed (c1 INT, c2 VARCHAR(10) COMMENT 'owner''s note') LOCATION = '/tmp' PATTERN = '.*[.]csv' AUTO_REFRESH = IMMEDIATE FORMAT = (TYPE = 'CSV');
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW mv_accounts COMMENT 'owners'' materialized accounts' AS SELECT id, email FROM accounts;
< ok 0 0
> exec
| CREATE INDEX idx_mv_email ON mv_accounts (email);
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
| CREATE FUNCTION fn_format_tag(p_prefix VARCHAR(16) CHARSET utf8mb4, p_id BIGINT)
| RETURNS VARCHAR(64) CHARSET utf8mb4 COLLATE utf8mb4_general_ci
| DETERMINISTIC
| NO SQL
| COMMENT 'formats a tag'
| BEGIN
| 	RETURN CONCAT(p_prefix, '-', p_id);
| END;
< ok 0 0
> exec
| CREATE PROCEDURE sp_touch_order(IN p_id BIGINT, OUT p_total INT)
| COMMENT 'reads an order''s total from C:\\orders'
| BEGIN
| 	SELECT total INTO p_total FROM orders WHERE id = p_id;
| END;
< ok 0 0
> exec
| SET SESSION sql_mode = 'NO_BACKSLASH_ESCAPES,STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER'; CREATE FUNCTION fn_escaped(p VARCHAR(16)) RETURNS VARCHAR(32) CHARSET utf8mb4 DETERMINISTIC NO SQL COMMENT 'it''s C:\\path' RETURN CONCAT(p, '-escaped'); SET SESSION sql_mode = DEFAULT;
< ok 0 0
> exec
| CREATE TRIGGER trg_orders_bi BEFORE INSERT ON orders FOR EACH ROW BEGIN IF NEW.total < 0 THEN SET NEW.total = 0; END IF; END;
< ok 0 0
> exec
| CREATE TRIGGER trg_orders_bi_first BEFORE INSERT ON orders FOR EACH ROW PRECEDES trg_orders_bi SET NEW.total = NEW.total + 0;
< ok 0 0
> exec
| CREATE EVENT ev_daily_check ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' DISABLE DO DELETE FROM orders WHERE total < 0;
< ok 0 0
> exec
| CREATE EVENT ev_cleanup ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' DISABLE DO BEGIN DELETE FROM orders WHERE total < 0; DELETE FROM accounts WHERE status = 'closed'; END;
< ok 0 0
> exec
| CREATE EVENT ev_once ON SCHEDULE AT '2030-06-01 12:00:00' ON COMPLETION PRESERVE ENABLE COMMENT 'owner''s \\new once' DO DELETE FROM orders;
< ok 0 0
> exec
| CREATE EVENT ev_window ON SCHEDULE EVERY 90 MINUTE STARTS '2030-01-01 00:00:00' ENDS '2031-01-01 00:00:00' DISABLE DO DELETE FROM orders WHERE total = LENGTH('it''s \\\\ 50%');
< ok 0 0
> exec
| CREATE VIEW v_mv_emails AS SELECT email FROM mv_accounts;
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW mv_open_accounts AS SELECT acct_id FROM v_open_accounts;
< ok 0 0
> exec
| SET @omni_saved_sql_mode = @@SESSION.sql_mode, SESSION sql_mode = ''
< ok 0 0
> query
| SELECT VERSION()
< result
< column "VERSION()" "VARCHAR"
< row
: bytes
| 5.7.25-OceanBase_CE-v4.3.5.6
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				INDEX_NAME,
| 				COLUMN_NAME,
| 				COLLATION,
| 				IFNULL(SUB_PART, -1),
| 				EXPRESSION,
| 				SEQ_IN_INDEX,
| 				INDEX_TYPE,
| 				NON_UNIQUE,
| 				CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END,
| 				INDEX_COMMENT
| 			FROM information_schema.STATISTICS
| 			WHERE TABLE_SCHEMA = ?
| 			ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR"
< column "COLUMN_NAME" "VARCHAR"
< column "COLLATION" "VARCHAR" "string"
< column "IFNULL(SUB_PART, -1)" "BIGINT"
< column "EXPRESSION" "VARBINARY" "[]uint8"
< column "SEQ_IN_INDEX" "UNSIGNED BIGINT" "uint64"
< column "INDEX_TYPE" "VARCHAR"
< column "NON_UNIQUE" "BIGINT"
< column "CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END" "BIGINT" "int64"
< column "INDEX_COMMENT" "TEXT" "string"
< row
: bytes
| accounts
: bytes
| idx_bio_prefix
: bytes
| bio
: bytes
| A
: int64 32
: null
: uint64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| accounts
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
| customer accounts
< row
: bytes
| accounts
: bytes
| uk_email
: bytes
| email
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| orders
: bytes
| idx_account
: bytes
| account_id
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| orders
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| p_auto
: bytes
| PRIMARY
: bytes
| a
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| p_key
: bytes
| PRIMARY
: bytes
| a
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_lead_tags
: bytes
| n
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_lead_tags
: bytes
| SYS_NC_mvi_24
: bytes
| A
: int64 -1
: bytes
| json_query(`j`,'$.ids' RETURNING unsigned WITHOUT ARRAY WRAPPER asis error on error null on empty null on mismatch)
: uint64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_lead_tags
: bytes
| tag
: bytes
| A
: int64 -1
: null
: uint64 3
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_lead_tags
: bytes
| id
: bytes
| A
: int64 -1
: null
: uint64 4
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_lead_tags
: bytes
| __doc_id_0000000000000001
: bytes
| A
: int64 -1
: null
: uint64 5
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_tags
: bytes
| SYS_NC_mvi_22
: bytes
| A
: int64 -1
: bytes
| json_query(`j`,'$.tags' RETURNING unsigned WITHOUT ARRAY WRAPPER asis error on error null on empty null on mismatch)
: uint64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_tags
: bytes
| id
: bytes
| A
: int64 -1
: null
: uint64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_tags
: bytes
| __doc_id_0000000000000001
: bytes
| A
: int64 -1
: null
: uint64 3
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| __mv_container_0000000000000002
: bytes
| idx_mv_email
: bytes
| email
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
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
| 			EXTRA,
| 			NULL
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR"
< column "ORDINAL_POSITION" "UNSIGNED BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "VARCHAR"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "convert(GENERATION_EXPRESSION using BINARY)" "VARBINARY" "[]uint8"
< column "EXTRA" "VARCHAR"
< column "NULL" "NULL" "*interface {}"
< row
: bytes
| accounts
: bytes
| id
: uint64 1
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
: null
< row
: bytes
| accounts
: bytes
| email
: uint64 2
: null
: bytes
| NO
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| accounts
: bytes
| bio
: uint64 3
: null
: bytes
| YES
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| accounts
: bytes
| status
: uint64 4
: bytes
| 'open'
: bytes
| NO
: bytes
| enum('open','closed')
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| accounts
: bytes
| literal_ts
: uint64 5
: bytes
| 'CURRENT_TIMESTAMP'
: bytes
| NO
: bytes
| varchar(40)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| accounts
: bytes
| balance
: uint64 6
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
: null
< row
: bytes
| accounts
: bytes
| email_lower
: uint64 7
: bytes
| 'LOWER(`email`)'
: bytes
| YES
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
| LOWER(`email`)
: bytes
| VIRTUAL GENERATED
: null
< row
: bytes
| accounts
: bytes
| display_tag
: uint64 8
: bytes
| 'CONCAT(`email`,\':\',\'v1\')'
: bytes
| YES
: bytes
| varchar(220)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
| CONCAT(`email`,':','v1')
: bytes
| STORED GENERATED
: null
< row
: bytes
| accounts
: bytes
| created_at
: uint64 9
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
: null
< row
: bytes
| accounts
: bytes
| updated_at
: uint64 10
: bytes
| 'CURRENT_TIMESTAMP'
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
| on update current_timestamp(6)
: null
< row
: bytes
| accounts
: bytes
| reviewed_at
: uint64 11
: bytes
| 'CURRENT_TIMESTAMP'
: bytes
| NO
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
: null
< row
: bytes
| accounts
: bytes
| note
: uint64 12
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
: null
< row
: bytes
| ext_feed
: bytes
| c1
: uint64 1
: bytes
| 'metadata$filecol1'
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
| metadata$filecol1
: bytes
| STORED GENERATED
: null
< row
: bytes
| ext_feed
: bytes
| c2
: uint64 2
: bytes
| 'metadata$filecol2'
: bytes
| YES
: bytes
| varchar(10)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| 'owner\'s note'
: bytes
| metadata$filecol2
: bytes
| STORED GENERATED
: null
< row
: bytes
| mv_accounts
: bytes
| id
: uint64 1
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
: null
< row
: bytes
| mv_accounts
: bytes
| email
: uint64 2
: null
: bytes
| YES
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| mv_open_accounts
: bytes
| acct_id
: uint64 1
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
: null
< row
: bytes
| orders
: bytes
| id
: uint64 1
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
: null
< row
: bytes
| orders
: bytes
| account_id
: uint64 2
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
: null
< row
: bytes
| orders
: bytes
| total
: uint64 3
: null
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
: null
< row
: bytes
| p_auto
: bytes
| a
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
: bytes
|
: bytes
|
: null
< row
: bytes
| p_hash
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_key
: bytes
| a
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
: bytes
|
: bytes
|
: null
< row
: bytes
| p_key
: bytes
| b
: uint64 2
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
: null
< row
: bytes
| p_list
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_list_cols
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_list_cols
: bytes
| b
: uint64 2
: null
: bytes
| YES
: bytes
| char(2)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| p_range
: bytes
| id
: uint64 1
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
: null
< row
: bytes
| p_range
: bytes
| sold
: uint64 2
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
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| p_range_cols
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_range_cols
: bytes
| b
: uint64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| p_sub
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_sub
: bytes
| b
: uint64 2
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
: null
< row
: bytes
| p_sub_named
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_sub_named
: bytes
| b
: uint64 2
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
: null
< row
: bytes
| p_sub_template
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_sub_template
: bytes
| b
: uint64 2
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
: null
< row
: bytes
| t_column_facts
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
: bytes
|
: bytes
|
: null
< row
: bytes
| t_column_facts
: bytes
| n
: uint64 2
: bytes
| '(1 + 1)'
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
: null
< row
: bytes
| t_column_facts
: bytes
| tag
: uint64 3
: bytes
| 'CONCAT(\'a\',\'b\')'
: bytes
| YES
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| t_column_facts
: bytes
| literal
: uint64 4
: bytes
| '(1 + 1)'
: bytes
| YES
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| t_column_facts
: bytes
| secret
: uint64 5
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
| INVISIBLE
: null
< row
: bytes
| t_column_facts
: bytes
| j
: uint64 6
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
: null
< row
: bytes
| v_mv_emails
: bytes
| email
: uint64 1
: null
: bytes
| YES
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| v_named_cols
: bytes
| renamed_id
: uint64 1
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
: null
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
: uint64 1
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
: null
< row
: bytes
| v_open_accounts
: bytes
| acct_id
: uint64 1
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
: null
< row
: bytes
| v_open_accounts
: bytes
| acct_email
: uint64 2
: null
: bytes
| NO
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| __mv_container_0000000000000002
: bytes
| id
: uint64 1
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
: null
< row
: bytes
| __mv_container_0000000000000002
: bytes
| email
: uint64 2
: null
: bytes
| YES
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| __mv_container_0000000000000003
: bytes
| acct_id
: uint64 1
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
: null
> query
|
| 			SELECT
| 				tc.TABLE_NAME,
| 				cc.CONSTRAINT_NAME,
| 				cc.CHECK_CLAUSE,
| 				tc.ENFORCED
| 			FROM information_schema.CHECK_CONSTRAINTS cc
| 				JOIN information_schema.TABLE_CONSTRAINTS tc
| 					ON cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
| 					AND cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA
| 			WHERE tc.CONSTRAINT_TYPE = 'CHECK' AND tc.TABLE_SCHEMA = ?
| 			ORDER BY tc.TABLE_NAME, cc.CONSTRAINT_NAME
| 		
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< column "ENFORCED" "VARCHAR"
< row
: bytes
| t_column_facts
: bytes
| chk_literal
: bytes
| ((`literal` <> 'it\'s') and (not((`literal` like '%\\_%' escape '\\'))))
: bytes
| YES
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION,
| 			IFNULL(CHECK_OPTION, '')
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR"
< row
: bytes
| v_mv_emails
: bytes
| select `mv_accounts`.`email` AS `email` from `omni_dump_roundtrip`.`mv_accounts` `mv_accounts`
: bytes
| NONE
< row
: bytes
| v_named_cols
: bytes
| select `omni_dump_roundtrip`.`accounts`.`id` AS `renamed_id` from `omni_dump_roundtrip`.`accounts`
: bytes
| NONE
< row
: bytes
| v_named_cols_ref
: bytes
| select `omni_dump_roundtrip`.`v_named_cols`.`renamed_id` AS `renamed_id` from `omni_dump_roundtrip`.`v_named_cols`
: bytes
| NONE
< row
: bytes
| v_open_accounts
: bytes
| select `omni_dump_roundtrip`.`accounts`.`id` AS `acct_id`,`omni_dump_roundtrip`.`accounts`.`email` AS `acct_email` from `omni_dump_roundtrip`.`accounts` where (`omni_dump_roundtrip`.`accounts`.`status` = 'open')
: bytes
| NONE
> query
| SHOW CREATE VIEW `omni_dump_roundtrip`.`v_mv_emails`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`v_named_cols`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`v_named_cols_ref`;
| SHOW CREATE VIEW `omni_dump_roundtrip`.`v_open_accounts`
< result
< column "View" "VARCHAR" "string"
< column "Create View" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v_mv_emails
: bytes
| CREATE VIEW `v_mv_emails` AS select `mv_accounts`.`email` AS `email` from `omni_dump_roundtrip`.`mv_accounts` `mv_accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< result
< column "View" "VARCHAR" "string"
< column "Create View" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v_named_cols
: bytes
| CREATE VIEW `v_named_cols` AS select `omni_dump_roundtrip`.`accounts`.`id` AS `renamed_id` from `omni_dump_roundtrip`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< result
< column "View" "VARCHAR" "string"
< column "Create View" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE VIEW `v_named_cols_ref` AS select `omni_dump_roundtrip`.`v_named_cols`.`renamed_id` AS `renamed_id` from `omni_dump_roundtrip`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< result
< column "View" "VARCHAR" "string"
< column "Create View" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v_open_accounts
: bytes
| CREATE VIEW `v_open_accounts` AS select `omni_dump_roundtrip`.`accounts`.`id` AS `acct_id`,`omni_dump_roundtrip`.`accounts`.`email` AS `acct_email` from `omni_dump_roundtrip`.`accounts` where (`omni_dump_roundtrip`.`accounts`.`status` = 'open')
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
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
| omni_dump_roundtrip
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR"
< column "ACTION_TIMING" "VARCHAR"
< column "ACTION_STATEMENT" "TEXT" "string"
< column "SQL_MODE" "TEXT"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< row
: bytes
| trg_orders_bi_first
: bytes
| orders
: bytes
| INSERT
: bytes
| BEFORE
: bytes
| TRIGGER trg_orders_bi_first BEFORE INSERT ON orders FOR EACH ROW PRECEDES trg_orders_bi SET NEW.total = NEW.total + 0
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| trg_orders_bi
: bytes
| orders
: bytes
| INSERT
: bytes
| BEFORE
: bytes
| TRIGGER trg_orders_bi BEFORE INSERT ON orders FOR EACH ROW BEGIN IF NEW.total < 0 THEN SET NEW.total = 0; END IF; END
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
|
| 		SELECT
| 			EVENT_NAME,
| 			IFNULL(DEFINER, ''),
| 			IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 			IFNULL(INTERVAL_VALUE, ''),
| 			IFNULL(INTERVAL_FIELD, ''),
| 			IFNULL(CAST(STARTS AS CHAR), ''),
| 			IFNULL(CAST(ENDS AS CHAR), ''),
| 			IFNULL(STATUS, ''),
| 			IFNULL(ON_COMPLETION, ''),
| 			IFNULL(EVENT_COMMENT, ''),
| 			IFNULL(TIME_ZONE, ''),
| 			IFNULL(SQL_MODE, ''),
| 			IFNULL(EVENT_DEFINITION, '')
| 		FROM information_schema.EVENTS
| 		WHERE EVENT_SCHEMA = ?
| 		ORDER BY EVENT_NAME
: string
| omni_dump_roundtrip
< result
< column "EVENT_NAME" "VARCHAR"
< column "IFNULL(DEFINER, '')" "VARCHAR"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR"
< column "IFNULL(STATUS, '')" "VARCHAR"
< column "IFNULL(ON_COMPLETION, '')" "VARCHAR"
< column "IFNULL(EVENT_COMMENT, '')" "TEXT"
< column "IFNULL(TIME_ZONE, '')" "VARCHAR"
< column "IFNULL(SQL_MODE, '')" "TEXT"
< column "IFNULL(EVENT_DEFINITION, '')" "TEXT"
< row
: bytes
| ev_cleanup
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2030-01-01 00:00:00
: bytes
|
: bytes
| DISABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| DELETE FROM orders WHERE total < 0;DELETE FROM accounts WHERE status = 'closed';
< row
: bytes
| ev_daily_check
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2030-01-01 00:00:00
: bytes
|
: bytes
| DISABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| DELETE FROM orders WHERE total < 0;
< row
: bytes
| ev_once
: bytes
| root@%
: bytes
| 2030-06-01 12:00:00
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
| ENABLED
: bytes
| PRESERVE
: bytes
| owner's \new once
: bytes
| SYSTEM
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| DELETE FROM orders;
< row
: bytes
| ev_window
: bytes
| root@%
: bytes
|
: bytes
| 90
: bytes
| MINUTE
: bytes
| 2030-01-01 00:00:00
: bytes
| 2031-01-01 00:00:00
: bytes
| DISABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| DELETE FROM orders WHERE total = LENGTH('it''s \\\\ 50%');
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
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR"
< column "CONSTRAINT_NAME" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR"
< column "MATCH_OPTION" "VARCHAR"
< row
: bytes
| orders
: bytes
| fk_orders_account
: bytes
| accounts
: bytes
| CASCADE
: bytes
| RESTRICT
: bytes
| NONE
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
| omni_dump_roundtrip
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< row
: bytes
| omni_dump_roundtrip
: bytes
| orders
: bytes
| fk_orders_account
: bytes
| account_id
: bytes
| omni_dump_roundtrip
: bytes
| id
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
| 			SUBPARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM information_schema.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME, PARTITION_ORDINAL_POSITION, SUBPARTITION_ORDINAL_POSITION
: string
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "SUBPARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "TEXT"
< row
: bytes
| p_hash
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `a`
: null
: null
: null
: bytes
|
< row
: bytes
| p_hash
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `a`
: null
: null
: null
: bytes
|
< row
: bytes
| p_hash
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `a`
: null
: null
: null
: bytes
|
< row
: bytes
| p_key
: bytes
| p0
: null
: bytes
| KEY
: null
: bytes
|
: null
: null
: null
: bytes
|
< row
: bytes
| p_key
: bytes
| p1
: null
: bytes
| KEY
: null
: bytes
|
: null
: null
: null
: bytes
|
< row
: bytes
| p_list
: bytes
| p_low
: null
: bytes
| LIST
: null
: bytes
| `a`
: null
: bytes
| 1,2
: null
: bytes
|
< row
: bytes
| p_list
: bytes
| p_rest
: null
: bytes
| LIST
: null
: bytes
| `a`
: null
: bytes
| DEFAULT
: null
: bytes
|
< row
: bytes
| p_list_cols
: bytes
| p0
: null
: bytes
| LIST COLUMNS
: null
: bytes
| `a`, `b`
: null
: bytes
| (1,'a'),(2,'b')
: null
: bytes
|
< row
: bytes
| p_list_cols
: bytes
| p1
: null
: bytes
| LIST COLUMNS
: null
: bytes
| `a`, `b`
: null
: bytes
| (3,'c')
: null
: bytes
|
< row
: bytes
| p_range
: bytes
| p2020
: null
: bytes
| RANGE
: null
: bytes
| year(`sold`)
: null
: bytes
| 2021
: null
: bytes
|
< row
: bytes
| p_range
: bytes
| p_max
: null
: bytes
| RANGE
: null
: bytes
| year(`sold`)
: null
: bytes
| MAXVALUE
: null
: bytes
|
< row
: bytes
| p_range_cols
: bytes
| p0
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| `a`, `b`
: null
: bytes
| 10,'m'
: null
: bytes
|
< row
: bytes
| p_range_cols
: bytes
| p1
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| `a`, `b`
: null
: bytes
| MAXVALUE,MAXVALUE
: null
: bytes
|
< row
: bytes
| p_sub
: bytes
| p0
: bytes
| p0sp0
: bytes
| RANGE
: bytes
| HASH
: bytes
| `a`
: bytes
| `b`
: bytes
| 10
: null
: bytes
|
< row
: bytes
| p_sub
: bytes
| p0
: bytes
| p0sp1
: bytes
| RANGE
: bytes
| HASH
: bytes
| `a`
: bytes
| `b`
: bytes
| 10
: null
: bytes
|
< row
: bytes
| p_sub
: bytes
| p1
: bytes
| p1sp0
: bytes
| RANGE
: bytes
| HASH
: bytes
| `a`
: bytes
| `b`
: bytes
| 20
: null
: bytes
|
< row
: bytes
| p_sub
: bytes
| p1
: bytes
| p1sp1
: bytes
| RANGE
: bytes
| HASH
: bytes
| `a`
: bytes
| `b`
: bytes
| 20
: null
: bytes
|
< row
: bytes
| p_sub_named
: bytes
| p0
: bytes
| s0
: bytes
| LIST
: bytes
| RANGE
: bytes
| `a`
: bytes
| `b`
: bytes
| 1
: bytes
| 5
: bytes
|
< row
: bytes
| p_sub_named
: bytes
| p0
: bytes
| s1
: bytes
| LIST
: bytes
| RANGE
: bytes
| `a`
: bytes
| `b`
: bytes
| 1
: bytes
| MAXVALUE
: bytes
|
< row
: bytes
| p_sub_named
: bytes
| p1
: bytes
| s2
: bytes
| LIST
: bytes
| RANGE
: bytes
| `a`
: bytes
| `b`
: bytes
| 2
: bytes
| MAXVALUE
: bytes
|
< row
: bytes
| p_sub_template
: bytes
| p0
: bytes
| p0ss0
: bytes
| RANGE
: bytes
| LIST
: bytes
| `a`
: bytes
| `b`
: bytes
| 10
: bytes
| 1
: bytes
|
< row
: bytes
| p_sub_template
: bytes
| p0
: bytes
| p0ss1
: bytes
| RANGE
: bytes
| LIST
: bytes
| `a`
: bytes
| `b`
: bytes
| 10
: bytes
| DEFAULT
: bytes
|
< row
: bytes
| p_sub_template
: bytes
| p1
: bytes
| p1ss0
: bytes
| RANGE
: bytes
| LIST
: bytes
| `a`
: bytes
| `b`
: bytes
| 20
: bytes
| 1
: bytes
|
< row
: bytes
| p_sub_template
: bytes
| p1
: bytes
| p1ss1
: bytes
| RANGE
: bytes
| LIST
: bytes
| `a`
: bytes
| `b`
: bytes
| 20
: bytes
| DEFAULT
: bytes
|
> query
|
| 		SELECT
| 			r.ROUTINE_NAME,
| 			r.ROUTINE_TYPE,
| 			r.SQL_MODE,
| 			r.CHARACTER_SET_CLIENT,
| 			r.COLLATION_CONNECTION,
| 			r.DATABASE_COLLATION,
| 			IFNULL(r.ROUTINE_COMMENT, ''),
| 			IFNULL(p.CHARACTER_SET_NAME, ''),
| 			IFNULL(p.COLLATION_NAME, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES r
| 		LEFT JOIN INFORMATION_SCHEMA.PARAMETERS p
| 			ON p.SPECIFIC_SCHEMA = r.ROUTINE_SCHEMA AND p.SPECIFIC_NAME = r.SPECIFIC_NAME
| 			AND p.ROUTINE_TYPE = 'FUNCTION' AND p.ORDINAL_POSITION = 0
| 		WHERE r.ROUTINE_SCHEMA = ? AND r.ROUTINE_TYPE IN ('FUNCTION', 'PROCEDURE')
| 		ORDER BY r.ROUTINE_TYPE, r.ROUTINE_NAME;
| 	
: string
| omni_dump_roundtrip
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "VARCHAR"
< column "SQL_MODE" "TEXT"
< column "CHARACTER_SET_CLIENT" "VARCHAR"
< column "COLLATION_CONNECTION" "VARCHAR"
< column "DATABASE_COLLATION" "VARCHAR"
< column "IFNULL(r.ROUTINE_COMMENT, '')" "TEXT"
< column "IFNULL(p.CHARACTER_SET_NAME, '')" "VARCHAR"
< column "IFNULL(p.COLLATION_NAME, '')" "VARCHAR"
< row
: bytes
| fn_escaped
: bytes
| FUNCTION
: bytes
| NO_BACKSLASH_ESCAPES,STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
: bytes
| it's C:\path
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| fn_format_tag
: bytes
| FUNCTION
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
: bytes
| formats a tag
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| sp_touch_order
: bytes
| PROCEDURE
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
: bytes
| reads an order's total from C:\orders
: bytes
|
: bytes
|
> query
| SHOW CREATE FUNCTION `omni_dump_roundtrip`.`fn_escaped`;
| SHOW CREATE FUNCTION `omni_dump_roundtrip`.`fn_format_tag`
< result
< column "Function" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "Create Function" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| fn_escaped
: bytes
| NO_BACKSLASH_ESCAPES,STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| CREATE DEFINER = `root`@`%` FUNCTION `fn_escaped`(p VARCHAR(16)) RETURNS varchar(32)
|     NO SQL
|     DETERMINISTIC
|     COMMENT 'it's C:\path'
| RETURN CONCAT(p, '-escaped')
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Function" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "Create Function" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| fn_format_tag
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| CREATE DEFINER = `root`@`%` FUNCTION `fn_format_tag`(p_prefix VARCHAR(16) CHARSET utf8mb4, p_id BIGINT) RETURNS varchar(64)
|     NO SQL
|     DETERMINISTIC
|     COMMENT 'formats a tag'
| BEGIN
| 	RETURN CONCAT(p_prefix, '-', p_id);
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE PROCEDURE `omni_dump_roundtrip`.`sp_touch_order`
< result
< column "Procedure" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "Create Procedure" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| sp_touch_order
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| CREATE DEFINER = `root`@`%` PROCEDURE `sp_touch_order`(IN p_id BIGINT, OUT p_total INT)
|     READS SQL DATA
|     COMMENT 'reads an order's total from C:\orders'
| BEGIN
| 	SELECT total INTO p_total FROM orders WHERE id = p_id;
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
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
| omni_dump_roundtrip
< result
< column "TABLE_NAME" "CHAR"
< column "TABLE_TYPE" "VARCHAR" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" precision 20 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" precision 20 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" precision 20 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "VARCHAR"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "VARCHAR"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'customer accounts'
: bytes
| utf8mb4
< row
: bytes
| ext_feed
: bytes
| EXTERNAL TABLE
: bytes
| MEMORY
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| orders
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_auto
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_hash
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_key
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_list
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_list_cols
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_range
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_range_cols
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_sub
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_sub_named
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_sub_template
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| t_column_facts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| v_mv_emails
: bytes
| VIEW
: bytes
| MEMORY
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'VIEW'
: bytes
| utf8mb4
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
| MEMORY
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'VIEW'
: bytes
| utf8mb4
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
| MEMORY
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'VIEW'
: bytes
| utf8mb4
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
| MEMORY
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'VIEW'
: bytes
| utf8mb4
< row
: bytes
| __mv_container_0000000000000002
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'owners\' materialized accounts'
: bytes
| utf8mb4
< row
: bytes
| __mv_container_0000000000000003
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| SHOW CREATE TABLE `omni_dump_roundtrip`.`ext_feed`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| ext_feed
: bytes
| CREATE EXTERNAL TABLE `ext_feed` (
|   `c1` int(11) GENERATED ALWAYS AS (metadata$filecol1),
|   `c2` varchar(10) GENERATED ALWAYS AS (metadata$filecol2) COMMENT 'owner\'s note'
| ) 
| LOCATION='file:///tmp'
| PATTERN='.*[.]csv'
| AUTO_REFRESH = IMMEDIATE
| FORMAT (
|   TYPE = 'CSV',
|   ENCODING = 'utf8mb4'
| ) DEFAULT CHARSET = utf8mb4
> query
|
| 		SELECT MVIEW_NAME, CONTAINER_NAME, QUERY
| 		FROM oceanbase.DBA_MVIEWS
| 		WHERE OWNER = ?
| 		ORDER BY MVIEW_NAME
: string
| omni_dump_roundtrip
< result
< column "MVIEW_NAME" "VARCHAR" "string"
< column "CONTAINER_NAME" "VARCHAR" "string"
< column "QUERY" "TEXT" "string"
< row
: bytes
| mv_accounts
: bytes
| __mv_container_0000000000000002
: bytes
| select `omni_dump_roundtrip`.`accounts`.`id` AS `id`,`omni_dump_roundtrip`.`accounts`.`email` AS `email` from `omni_dump_roundtrip`.`accounts`
< row
: bytes
| mv_open_accounts
: bytes
| __mv_container_0000000000000003
: bytes
| select `omni_dump_roundtrip`.`v_open_accounts`.`acct_id` AS `acct_id` from `omni_dump_roundtrip`.`v_open_accounts`
> query
|
| 		SELECT MASTER, LOG_TABLE
| 		FROM oceanbase.DBA_MVIEW_LOGS
| 		WHERE LOG_OWNER = ?
| 		ORDER BY MASTER
: string
| omni_dump_roundtrip
< result
< column "MASTER" "VARCHAR" "string"
< column "LOG_TABLE" "VARCHAR" "string"
> query
| SHOW CREATE TABLE `omni_dump_roundtrip`.`accounts`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`orders`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`p_auto`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`p_hash`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`p_key`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`p_list`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`p_list_cols`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`p_range`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`p_range_cols`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`p_sub`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`p_sub_named`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`p_sub_template`;
| SHOW CREATE TABLE `omni_dump_roundtrip`.`t_column_facts`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `literal_ts` varchar(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `email_lower` varchar(190) GENERATED ALWAYS AS (LOWER(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (CONCAT(`email`,':','v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `reviewed_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
|   `note` varchar(100) DEFAULT NULL COMMENT 'owner\'s note',
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `uk_email` (`email`) BLOCK_SIZE 16384 LOCAL,
|   KEY `idx_bio_prefix` (`bio`(32)) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX AUTO_INCREMENT = 1 AUTO_INCREMENT_MODE = 'ORDER' DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0 COMMENT = 'customer accounts'
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| orders
: bytes
| CREATE TABLE `orders` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `account_id` bigint(20) NOT NULL,
|   `total` int(11) NOT NULL,
|   PRIMARY KEY (`id`),
|   CONSTRAINT `fk_orders_account` FOREIGN KEY (`account_id`) REFERENCES `omni_dump_roundtrip`.`accounts`(`id`) ON UPDATE RESTRICT ON DELETE CASCADE ,
|   KEY `idx_account` (`account_id`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX AUTO_INCREMENT = 1 AUTO_INCREMENT_MODE = 'ORDER' DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_auto
: bytes
| CREATE TABLE `p_auto` (
|   `a` int(11) NOT NULL,
|   PRIMARY KEY (`a`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by range() size ('128MB')
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_hash
: bytes
| CREATE TABLE `p_hash` (
|   `a` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by hash(`a`)
| (partition `p0`,
| partition `p1`,
| partition `p2`)
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_key
: bytes
| CREATE TABLE `p_key` (
|   `a` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`a`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by key()
| (partition `p0`,
| partition `p1`)
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_list
: bytes
| CREATE TABLE `p_list` (
|   `a` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by list(`a`)
| (partition `p_low` values in (1,2),
| partition `p_rest` values in (DEFAULT))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_list_cols
: bytes
| CREATE TABLE `p_list_cols` (
|   `a` int(11) DEFAULT NULL,
|   `b` char(2) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by list columns(`a`, `b`)
| (partition `p0` values in ((1,'a'),(2,'b')),
| partition `p1` values in ((3,'c')))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_range
: bytes
| CREATE TABLE `p_range` (
|   `id` int(11) DEFAULT NULL,
|   `sold` date DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by range(year(`sold`))
| (partition `p2020` values less than (2021),
| partition `p_max` values less than (MAXVALUE))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_range_cols
: bytes
| CREATE TABLE `p_range_cols` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by range columns(`a`, `b`)
| (partition `p0` values less than (10,'m'),
| partition `p1` values less than (MAXVALUE,MAXVALUE))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_sub
: bytes
| CREATE TABLE `p_sub` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by range(`a`) subpartition by hash(`b`) subpartition template (
| subpartition `p0`,
| subpartition `p1`)
| (partition `p0` values less than (10),
| partition `p1` values less than (20))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_sub_named
: bytes
| CREATE TABLE `p_sub_named` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by list(`a`) subpartition by range(`b`)
| (partition `p0` values in (1) (
| subpartition `s0` values less than (5),
| subpartition `s1` values less than (MAXVALUE)),
| partition `p1` values in (2) (
| subpartition `s2` values less than (MAXVALUE)))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_sub_template
: bytes
| CREATE TABLE `p_sub_template` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by range(`a`) subpartition by list(`b`) subpartition template (
| subpartition `s0` values in (1),
| subpartition `s1` values in (DEFAULT))
| (partition `p0` values less than (10),
| partition `p1` values less than (20))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t_column_facts
: bytes
| CREATE TABLE `t_column_facts` (
|   `id` int(11) NOT NULL,
|   `n` int(11) DEFAULT ((1 + 1)),
|   `tag` varchar(20) DEFAULT (CONCAT('a','b')),
|   `literal` varchar(20) DEFAULT '(1 + 1)',
|   `secret` int(11) INVISIBLE DEFAULT NULL,
|   `j` json DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   INDEX `k_tags` ((json_query(`j`,'$.tags' RETURNING unsigned WITHOUT ARRAY WRAPPER asis error on error null on empty null on mismatch))) BLOCK_SIZE 16384,
|   INDEX `k_lead_tags` (`n`, (json_query(`j`,'$.ids' RETURNING unsigned WITHOUT ARRAY WRAPPER asis error on error null on empty null on mismatch)), `tag`) BLOCK_SIZE 16384,
|   CONSTRAINT `chk_literal` CHECK (((`literal` <> 'it\'s') and (not((`literal` like '%\\_%' escape '\\')))))
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip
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
> query
|
| 		SELECT m.MVIEW_NAME, c.COLUMN_NAME, c.COLUMN_TYPE
| 		FROM oceanbase.DBA_MVIEWS m
| 		JOIN information_schema.COLUMNS c
| 		ON c.TABLE_SCHEMA = m.OWNER AND c.TABLE_NAME = m.CONTAINER_NAME
| 		WHERE m.OWNER = ?
| 		ORDER BY m.MVIEW_NAME, c.ORDINAL_POSITION
: string
| omni_dump_roundtrip
< result
< column "MVIEW_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT"
< row
: bytes
| mv_accounts
: bytes
| id
: bytes
| bigint(20)
< row
: bytes
| mv_accounts
: bytes
| email
: bytes
| varchar(190)
< row
: bytes
| mv_open_accounts
: bytes
| acct_id
: bytes
| bigint(20)
> query
|
| 		SELECT SPECIFIC_NAME, IFNULL(COLLATION_NAME, '')
| 		FROM information_schema.PARAMETERS
| 		WHERE SPECIFIC_SCHEMA = ? AND ROUTINE_TYPE = 'FUNCTION' AND ORDINAL_POSITION = 0
| 		ORDER BY SPECIFIC_NAME
: string
| omni_dump_roundtrip
< result
< column "SPECIFIC_NAME" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR"
< row
: bytes
| fn_escaped
: bytes
| utf8mb4_general_ci
< row
: bytes
| fn_format_tag
: bytes
| utf8mb4_general_ci
> exec
| USE `omni_dump_roundtrip_restored`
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
| CREATE VIEW `v_mv_emails` AS SELECT
|   1 AS `email`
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
| CREATE TABLE `accounts` (
|   `id` bigint NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `literal_ts` varchar(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `email_lower` varchar(190) GENERATED ALWAYS AS (LOWER(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (CONCAT(`email`,':','v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `reviewed_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
|   `note` varchar(100) DEFAULT NULL COMMENT 'owner\'s note',
|   PRIMARY KEY (`id`),
|   KEY `idx_bio_prefix` (`bio`(32)),
|   UNIQUE KEY `uk_email` (`email`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='customer accounts'
< ok 0 0
> exec
| CREATE TABLE `orders` (
|   `id` bigint NOT NULL AUTO_INCREMENT,
|   `account_id` bigint NOT NULL,
|   `total` int NOT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_account` (`account_id`),
|   CONSTRAINT `fk_orders_account` FOREIGN KEY (`account_id`) REFERENCES `accounts` (`id`) ON DELETE CASCADE ON UPDATE RESTRICT
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
< ok 0 0
> exec
| CREATE TABLE `p_auto` (
|   `a` int NOT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
< ok 0 0
> exec
| CREATE TABLE `p_hash` (
|   `a` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
| /*!50100 PARTITION BY HASH (`a`)
| (PARTITION `p0` ENGINE=InnoDB,
|  PARTITION `p1` ENGINE=InnoDB,
|  PARTITION `p2` ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `p_key` (
|   `a` int NOT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
| /*!50100 PARTITION BY KEY ()
| (PARTITION `p0` ENGINE=InnoDB,
|  PARTITION `p1` ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `p_list` (
|   `a` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
| /*!50100 PARTITION BY LIST (`a`)
| (PARTITION `p_low` VALUES IN (1,2) ENGINE=InnoDB,
|  PARTITION `p_rest` VALUES IN (DEFAULT) ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `p_list_cols` (
|   `a` int DEFAULT NULL,
|   `b` char(2) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
| /*!50500 PARTITION BY LIST COLUMNS (`a`, `b`)
| (PARTITION `p0` VALUES IN ((1,'a'),(2,'b')) ENGINE=InnoDB,
|  PARTITION `p1` VALUES IN ((3,'c')) ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `p_range` (
|   `id` int DEFAULT NULL,
|   `sold` date DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
| /*!50100 PARTITION BY RANGE (year(`sold`))
| (PARTITION `p2020` VALUES LESS THAN (2021) ENGINE=InnoDB,
|  PARTITION `p_max` VALUES LESS THAN MAXVALUE ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `p_range_cols` (
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
| /*!50500 PARTITION BY RANGE COLUMNS (`a`, `b`)
| (PARTITION `p0` VALUES LESS THAN (10,'m') ENGINE=InnoDB,
|  PARTITION `p1` VALUES LESS THAN (MAXVALUE,MAXVALUE) ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `p_sub` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
| /*!50100 PARTITION BY RANGE (`a`)
| SUBPARTITION BY HASH (`b`)
| SUBPARTITION TEMPLATE (SUBPARTITION `p0` ENGINE=InnoDB,
|  SUBPARTITION `p1` ENGINE=InnoDB)
| (PARTITION `p0` VALUES LESS THAN (10) ENGINE=InnoDB,
|  PARTITION `p1` VALUES LESS THAN (20) ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `p_sub_named` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
| /*!50100 PARTITION BY LIST (`a`)
| SUBPARTITION BY RANGE (`b`)
| (PARTITION `p0` VALUES IN (1) ENGINE=InnoDB
|  (SUBPARTITION `s0` VALUES LESS THAN (5) ENGINE=InnoDB,
|   SUBPARTITION `s1` VALUES LESS THAN MAXVALUE ENGINE=InnoDB),
|  PARTITION `p1` VALUES IN (2) ENGINE=InnoDB
|  (SUBPARTITION `s2` VALUES LESS THAN MAXVALUE ENGINE=InnoDB)) */
< ok 0 0
> exec
| CREATE TABLE `p_sub_template` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
| /*!50100 PARTITION BY RANGE (`a`)
| SUBPARTITION BY LIST (`b`)
| SUBPARTITION TEMPLATE (SUBPARTITION `s0` VALUES IN (1) ENGINE=InnoDB,
|  SUBPARTITION `s1` VALUES IN (DEFAULT) ENGINE=InnoDB)
| (PARTITION `p0` VALUES LESS THAN (10) ENGINE=InnoDB,
|  PARTITION `p1` VALUES LESS THAN (20) ENGINE=InnoDB) */
< ok 0 0
> exec
| CREATE TABLE `t_column_facts` (
|   `id` int NOT NULL,
|   `n` int DEFAULT ((1 + 1)),
|   `tag` varchar(20) DEFAULT (CONCAT('a','b')),
|   `literal` varchar(20) DEFAULT '(1 + 1)',
|   `secret` int DEFAULT NULL /*!80023 INVISIBLE */,
|   `j` json,
|   PRIMARY KEY (`id`),
|   KEY `k_lead_tags` (`n`, (json_query(`j`,'$.ids' RETURNING unsigned WITHOUT ARRAY WRAPPER asis error on error null on empty null on mismatch)), `tag`),
|   KEY `k_tags` ((json_query(`j`,'$.tags' RETURNING unsigned WITHOUT ARRAY WRAPPER asis error on error null on empty null on mismatch))),
|   CONSTRAINT `chk_literal` CHECK ((`literal` <> 'it\'s') and (not((`literal` like '%\\_%' escape '\\'))))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci
< ok 0 0
> exec
| CREATE EXTERNAL TABLE `ext_feed` (
|   `c1` int GENERATED ALWAYS AS (metadata$filecol1),
|   `c2` varchar(10) GENERATED ALWAYS AS (metadata$filecol2) COMMENT 'owner\'s note'
| )
| LOCATION = 'file:///tmp'
| PATTERN = '.*[.]csv'
| AUTO_REFRESH = IMMEDIATE
| FORMAT (TYPE = 'CSV', ENCODING = 'utf8mb4')
< ok 0 0
> exec
| SET @saved_cs_client = @@character_set_client, @saved_cs_results = @@character_set_results, @saved_col_connection = @@collation_connection, @saved_sql_mode = @@sql_mode, @saved_time_zone = @@time_zone
< ok 0 0
> exec
| SET character_set_client = utf8mb4
< ok 0 0
> exec
| SET character_set_results = utf8mb4
< ok 0 0
> exec
| SET collation_connection = utf8mb4_general_ci
< ok 0 0
> exec
| SET sql_mode = 'NO_BACKSLASH_ESCAPES,STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER'
< ok 0 0
> exec
| CREATE FUNCTION `fn_escaped`(p VARCHAR(16)) RETURNS varchar(32)
|     NO SQL
|     DETERMINISTIC
|     COMMENT 'it''s C:\\path'
| RETURN CONCAT(p, '-escaped')
< ok 0 0
> exec
| SET character_set_client = @saved_cs_client, character_set_results = @saved_cs_results, collation_connection = @saved_col_connection, sql_mode = @saved_sql_mode, time_zone = @saved_time_zone
< ok 0 0
> exec
| SET @saved_cs_client = @@character_set_client, @saved_cs_results = @@character_set_results, @saved_col_connection = @@collation_connection, @saved_sql_mode = @@sql_mode, @saved_time_zone = @@time_zone
< ok 0 0
> exec
| SET character_set_client = utf8mb4
< ok 0 0
> exec
| SET character_set_results = utf8mb4
< ok 0 0
> exec
| SET collation_connection = utf8mb4_general_ci
< ok 0 0
> exec
| SET sql_mode = 'STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER'
< ok 0 0
> exec
| CREATE FUNCTION `fn_format_tag`(p_prefix VARCHAR(16) CHARSET utf8mb4, p_id BIGINT) RETURNS varchar(64)
|     NO SQL
|     DETERMINISTIC
|     COMMENT 'formats a tag'
| BEGIN
| 	RETURN CONCAT(p_prefix, '-', p_id);
| END
< ok 0 0
> exec
| SET character_set_client = @saved_cs_client, character_set_results = @saved_cs_results, collation_connection = @saved_col_connection, sql_mode = @saved_sql_mode, time_zone = @saved_time_zone
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW `mv_accounts` COMMENT 'owners\' materialized accounts' AS select `accounts`.`id` AS `id`,`accounts`.`email` AS `email` from `accounts`
< ok 0 0
> exec
| CREATE INDEX `idx_mv_email` ON `mv_accounts` (`email`)
< ok 0 0
> exec
| CREATE OR REPLACE VIEW `v_open_accounts` AS select `accounts`.`id` AS `acct_id`,`accounts`.`email` AS `acct_email` from `accounts` where (`accounts`.`status` = 'open')
< ok 0 0
> exec
| CREATE MATERIALIZED VIEW `mv_open_accounts` AS select `v_open_accounts`.`acct_id` AS `acct_id` from `v_open_accounts`
< ok 0 0
> exec
| CREATE OR REPLACE VIEW `v_mv_emails` AS select `mv_accounts`.`email` AS `email` from `mv_accounts` `mv_accounts`
< ok 0 0
> exec
| CREATE OR REPLACE VIEW `v_named_cols` AS select `accounts`.`id` AS `renamed_id` from `accounts`
< ok 0 0
> exec
| CREATE OR REPLACE VIEW `v_named_cols_ref` AS select `v_named_cols`.`renamed_id` AS `renamed_id` from `v_named_cols`
< ok 0 0
> exec
| SET @saved_cs_client = @@character_set_client, @saved_cs_results = @@character_set_results, @saved_col_connection = @@collation_connection, @saved_sql_mode = @@sql_mode, @saved_time_zone = @@time_zone
< ok 0 0
> exec
| SET character_set_client = utf8mb4
< ok 0 0
> exec
| SET character_set_results = utf8mb4
< ok 0 0
> exec
| SET collation_connection = utf8mb4_general_ci
< ok 0 0
> exec
| SET sql_mode = 'STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER'
< ok 0 0
> exec
| CREATE PROCEDURE `sp_touch_order`(IN p_id BIGINT, OUT p_total INT)
|     READS SQL DATA
|     COMMENT 'reads an order''s total from C:\\orders'
| BEGIN
| 	SELECT total INTO p_total FROM orders WHERE id = p_id;
| END
< ok 0 0
> exec
| SET character_set_client = @saved_cs_client, character_set_results = @saved_cs_results, collation_connection = @saved_col_connection, sql_mode = @saved_sql_mode, time_zone = @saved_time_zone
< ok 0 0
> exec
| SET @saved_cs_client = @@character_set_client, @saved_cs_results = @@character_set_results, @saved_col_connection = @@collation_connection, @saved_sql_mode = @@sql_mode, @saved_time_zone = @@time_zone
< ok 0 0
> exec
| SET sql_mode = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION'
< ok 0 0
> exec
| SET time_zone = DEFAULT
< ok 0 0
> exec
| CREATE EVENT `ev_cleanup` ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO BEGIN DELETE FROM orders WHERE total < 0;DELETE FROM accounts WHERE status = 'closed'; END
< ok 0 0
> exec
| SET character_set_client = @saved_cs_client, character_set_results = @saved_cs_results, collation_connection = @saved_col_connection, sql_mode = @saved_sql_mode, time_zone = @saved_time_zone
< ok 0 0
> exec
| SET @saved_cs_client = @@character_set_client, @saved_cs_results = @@character_set_results, @saved_col_connection = @@collation_connection, @saved_sql_mode = @@sql_mode, @saved_time_zone = @@time_zone
< ok 0 0
> exec
| SET sql_mode = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION'
< ok 0 0
> exec
| SET time_zone = DEFAULT
< ok 0 0
> exec
| CREATE EVENT `ev_daily_check` ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM orders WHERE total < 0
< ok 0 0
> exec
| SET character_set_client = @saved_cs_client, character_set_results = @saved_cs_results, collation_connection = @saved_col_connection, sql_mode = @saved_sql_mode, time_zone = @saved_time_zone
< ok 0 0
> exec
| SET @saved_cs_client = @@character_set_client, @saved_cs_results = @@character_set_results, @saved_col_connection = @@collation_connection, @saved_sql_mode = @@sql_mode, @saved_time_zone = @@time_zone
< ok 0 0
> exec
| SET sql_mode = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION'
< ok 0 0
> exec
| SET time_zone = DEFAULT
< ok 0 0
> exec
| CREATE EVENT `ev_once` ON SCHEDULE AT '2030-06-01 12:00:00' ON COMPLETION PRESERVE ENABLE COMMENT 'owner''s \\new once' DO DELETE FROM orders
< ok 0 0
> exec
| SET character_set_client = @saved_cs_client, character_set_results = @saved_cs_results, collation_connection = @saved_col_connection, sql_mode = @saved_sql_mode, time_zone = @saved_time_zone
< ok 0 0
> exec
| SET @saved_cs_client = @@character_set_client, @saved_cs_results = @@character_set_results, @saved_col_connection = @@collation_connection, @saved_sql_mode = @@sql_mode, @saved_time_zone = @@time_zone
< ok 0 0
> exec
| SET sql_mode = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION'
< ok 0 0
> exec
| SET time_zone = DEFAULT
< ok 0 0
> exec
| CREATE EVENT `ev_window` ON SCHEDULE EVERY 90 MINUTE STARTS '2030-01-01 00:00:00' ENDS '2031-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM orders WHERE total = LENGTH('it''s \\\\ 50%')
< ok 0 0
> exec
| SET character_set_client = @saved_cs_client, character_set_results = @saved_cs_results, collation_connection = @saved_col_connection, sql_mode = @saved_sql_mode, time_zone = @saved_time_zone
< ok 0 0
> exec
| SET @saved_cs_client = @@character_set_client, @saved_cs_results = @@character_set_results, @saved_col_connection = @@collation_connection, @saved_sql_mode = @@sql_mode, @saved_time_zone = @@time_zone
< ok 0 0
> exec
| SET character_set_client = utf8mb4
< ok 0 0
> exec
| SET character_set_results = utf8mb4
< ok 0 0
> exec
| SET collation_connection = utf8mb4_general_ci
< ok 0 0
> exec
| SET sql_mode = 'STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER'
< ok 0 0
> exec
| CREATE TRIGGER `trg_orders_bi_first`
| BEFORE INSERT ON `orders` FOR EACH ROW
| SET NEW.total = NEW.total + 0
< ok 0 0
> exec
| SET character_set_client = @saved_cs_client, character_set_results = @saved_cs_results, collation_connection = @saved_col_connection, sql_mode = @saved_sql_mode, time_zone = @saved_time_zone
< ok 0 0
> exec
| SET @saved_cs_client = @@character_set_client, @saved_cs_results = @@character_set_results, @saved_col_connection = @@collation_connection, @saved_sql_mode = @@sql_mode, @saved_time_zone = @@time_zone
< ok 0 0
> exec
| SET character_set_client = utf8mb4
< ok 0 0
> exec
| SET character_set_results = utf8mb4
< ok 0 0
> exec
| SET collation_connection = utf8mb4_general_ci
< ok 0 0
> exec
| SET sql_mode = 'STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER'
< ok 0 0
> exec
| CREATE TRIGGER `trg_orders_bi`
| BEFORE INSERT ON `orders` FOR EACH ROW
| BEGIN IF NEW.total < 0 THEN SET NEW.total = 0; END IF; END
< ok 0 0
> exec
| SET character_set_client = @saved_cs_client, character_set_results = @saved_cs_results, collation_connection = @saved_col_connection, sql_mode = @saved_sql_mode, time_zone = @saved_time_zone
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
< column "VERSION()" "VARCHAR"
< row
: bytes
| 5.7.25-OceanBase_CE-v4.3.5.6
> query
|
| 			SELECT
| 				TABLE_NAME,
| 				INDEX_NAME,
| 				COLUMN_NAME,
| 				COLLATION,
| 				IFNULL(SUB_PART, -1),
| 				EXPRESSION,
| 				SEQ_IN_INDEX,
| 				INDEX_TYPE,
| 				NON_UNIQUE,
| 				CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END,
| 				INDEX_COMMENT
| 			FROM information_schema.STATISTICS
| 			WHERE TABLE_SCHEMA = ?
| 			ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_dump_roundtrip_restored
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR"
< column "COLUMN_NAME" "VARCHAR"
< column "COLLATION" "VARCHAR" "string"
< column "IFNULL(SUB_PART, -1)" "BIGINT"
< column "EXPRESSION" "VARBINARY" "[]uint8"
< column "SEQ_IN_INDEX" "UNSIGNED BIGINT" "uint64"
< column "INDEX_TYPE" "VARCHAR"
< column "NON_UNIQUE" "BIGINT"
< column "CASE IS_VISIBLE WHEN 'YES' THEN 1 ELSE 0 END" "BIGINT" "int64"
< column "INDEX_COMMENT" "TEXT" "string"
< row
: bytes
| accounts
: bytes
| idx_bio_prefix
: bytes
| bio
: bytes
| A
: int64 32
: null
: uint64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| accounts
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
| customer accounts
< row
: bytes
| accounts
: bytes
| uk_email
: bytes
| email
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| orders
: bytes
| idx_account
: bytes
| account_id
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| orders
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| p_auto
: bytes
| PRIMARY
: bytes
| a
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| p_key
: bytes
| PRIMARY
: bytes
| a
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_lead_tags
: bytes
| n
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_lead_tags
: bytes
| SYS_NC_mvi_22
: bytes
| A
: int64 -1
: bytes
| json_query(`j`,'$.ids' RETURNING unsigned WITHOUT ARRAY WRAPPER asis error on error null on empty null on mismatch)
: uint64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_lead_tags
: bytes
| tag
: bytes
| A
: int64 -1
: null
: uint64 3
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_lead_tags
: bytes
| id
: bytes
| A
: int64 -1
: null
: uint64 4
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_lead_tags
: bytes
| __doc_id_0000000000000004
: bytes
| A
: int64 -1
: null
: uint64 5
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_tags
: bytes
| SYS_NC_mvi_24
: bytes
| A
: int64 -1
: bytes
| json_query(`j`,'$.tags' RETURNING unsigned WITHOUT ARRAY WRAPPER asis error on error null on empty null on mismatch)
: uint64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_tags
: bytes
| id
: bytes
| A
: int64 -1
: null
: uint64 2
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| k_tags
: bytes
| __doc_id_0000000000000004
: bytes
| A
: int64 -1
: null
: uint64 3
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
< row
: bytes
| t_column_facts
: bytes
| PRIMARY
: bytes
| id
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 0
: int64 1
: bytes
|
< row
: bytes
| __mv_container_0000000000000005
: bytes
| idx_mv_email
: bytes
| email
: bytes
| A
: int64 -1
: null
: uint64 1
: bytes
| BTREE
: int64 1
: int64 1
: bytes
|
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
| 			EXTRA,
| 			NULL
| 		FROM information_schema.COLUMNS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_dump_roundtrip_restored
< result
< column "TABLE_NAME" "VARCHAR"
< column "IFNULL(COLUMN_NAME, '')" "VARCHAR"
< column "ORDINAL_POSITION" "UNSIGNED BIGINT"
< column "CASE WHEN COLUMN_DEFAULT is NULL THEN NULL ELSE QUOTE(COLUMN_DEFAULT) END" "VARCHAR"
< column "IS_NULLABLE" "VARCHAR"
< column "COLUMN_TYPE" "TEXT"
< column "IFNULL(CHARACTER_SET_NAME, '')" "VARCHAR"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR"
< column "QUOTE(COLUMN_COMMENT)" "VARCHAR"
< column "convert(GENERATION_EXPRESSION using BINARY)" "VARBINARY" "[]uint8"
< column "EXTRA" "VARCHAR"
< column "NULL" "NULL" "*interface {}"
< row
: bytes
| accounts
: bytes
| id
: uint64 1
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
: null
< row
: bytes
| accounts
: bytes
| email
: uint64 2
: null
: bytes
| NO
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| accounts
: bytes
| bio
: uint64 3
: null
: bytes
| YES
: bytes
| text
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| accounts
: bytes
| status
: uint64 4
: bytes
| 'open'
: bytes
| NO
: bytes
| enum('open','closed')
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| accounts
: bytes
| literal_ts
: uint64 5
: bytes
| 'CURRENT_TIMESTAMP'
: bytes
| NO
: bytes
| varchar(40)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| accounts
: bytes
| balance
: uint64 6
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
: null
< row
: bytes
| accounts
: bytes
| email_lower
: uint64 7
: bytes
| 'LOWER(`email`)'
: bytes
| YES
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
| LOWER(`email`)
: bytes
| VIRTUAL GENERATED
: null
< row
: bytes
| accounts
: bytes
| display_tag
: uint64 8
: bytes
| 'CONCAT(`email`,\':\',\'v1\')'
: bytes
| YES
: bytes
| varchar(220)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
| CONCAT(`email`,':','v1')
: bytes
| STORED GENERATED
: null
< row
: bytes
| accounts
: bytes
| created_at
: uint64 9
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
: null
< row
: bytes
| accounts
: bytes
| updated_at
: uint64 10
: bytes
| 'CURRENT_TIMESTAMP'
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
| on update current_timestamp(6)
: null
< row
: bytes
| accounts
: bytes
| reviewed_at
: uint64 11
: bytes
| 'CURRENT_TIMESTAMP'
: bytes
| NO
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
: null
< row
: bytes
| accounts
: bytes
| note
: uint64 12
: null
: bytes
| YES
: bytes
| varchar(100)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| 'owner\'s note'
: bytes
|
: bytes
|
: null
< row
: bytes
| ext_feed
: bytes
| c1
: uint64 1
: bytes
| 'metadata$filecol1'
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
| metadata$filecol1
: bytes
| STORED GENERATED
: null
< row
: bytes
| ext_feed
: bytes
| c2
: uint64 2
: bytes
| 'metadata$filecol2'
: bytes
| YES
: bytes
| varchar(10)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| 'owner\'s note'
: bytes
| metadata$filecol2
: bytes
| STORED GENERATED
: null
< row
: bytes
| mv_accounts
: bytes
| id
: uint64 1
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
: null
< row
: bytes
| mv_accounts
: bytes
| email
: uint64 2
: null
: bytes
| YES
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| mv_open_accounts
: bytes
| acct_id
: uint64 1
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
: null
< row
: bytes
| orders
: bytes
| id
: uint64 1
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
: null
< row
: bytes
| orders
: bytes
| account_id
: uint64 2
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
: null
< row
: bytes
| orders
: bytes
| total
: uint64 3
: null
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
: null
< row
: bytes
| p_auto
: bytes
| a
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
: bytes
|
: bytes
|
: null
< row
: bytes
| p_hash
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_key
: bytes
| a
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
: bytes
|
: bytes
|
: null
< row
: bytes
| p_key
: bytes
| b
: uint64 2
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
: null
< row
: bytes
| p_list
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_list_cols
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_list_cols
: bytes
| b
: uint64 2
: null
: bytes
| YES
: bytes
| char(2)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| p_range
: bytes
| id
: uint64 1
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
: null
< row
: bytes
| p_range
: bytes
| sold
: uint64 2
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
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| p_range_cols
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_range_cols
: bytes
| b
: uint64 2
: null
: bytes
| YES
: bytes
| varchar(10)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| p_sub
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_sub
: bytes
| b
: uint64 2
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
: null
< row
: bytes
| p_sub_named
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_sub_named
: bytes
| b
: uint64 2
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
: null
< row
: bytes
| p_sub_template
: bytes
| a
: uint64 1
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
: null
< row
: bytes
| p_sub_template
: bytes
| b
: uint64 2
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
: null
< row
: bytes
| t_column_facts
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
: bytes
|
: bytes
|
: null
< row
: bytes
| t_column_facts
: bytes
| n
: uint64 2
: bytes
| '(1 + 1)'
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
: null
< row
: bytes
| t_column_facts
: bytes
| tag
: uint64 3
: bytes
| 'CONCAT(\'a\',\'b\')'
: bytes
| YES
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| t_column_facts
: bytes
| literal
: uint64 4
: bytes
| '(1 + 1)'
: bytes
| YES
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| t_column_facts
: bytes
| secret
: uint64 5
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
| INVISIBLE
: null
< row
: bytes
| t_column_facts
: bytes
| j
: uint64 6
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
: null
< row
: bytes
| v_mv_emails
: bytes
| email
: uint64 1
: null
: bytes
| YES
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| v_named_cols
: bytes
| renamed_id
: uint64 1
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
: null
< row
: bytes
| v_named_cols_ref
: bytes
| renamed_id
: uint64 1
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
: null
< row
: bytes
| v_open_accounts
: bytes
| acct_id
: uint64 1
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
: null
< row
: bytes
| v_open_accounts
: bytes
| acct_email
: uint64 2
: null
: bytes
| NO
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| __mv_container_0000000000000005
: bytes
| id
: uint64 1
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
: null
< row
: bytes
| __mv_container_0000000000000005
: bytes
| email
: uint64 2
: null
: bytes
| YES
: bytes
| varchar(190)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| ''
: bytes
|
: bytes
|
: null
< row
: bytes
| __mv_container_0000000000000006
: bytes
| acct_id
: uint64 1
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
: null
> query
|
| 			SELECT
| 				tc.TABLE_NAME,
| 				cc.CONSTRAINT_NAME,
| 				cc.CHECK_CLAUSE,
| 				tc.ENFORCED
| 			FROM information_schema.CHECK_CONSTRAINTS cc
| 				JOIN information_schema.TABLE_CONSTRAINTS tc
| 					ON cc.CONSTRAINT_NAME = tc.CONSTRAINT_NAME
| 					AND cc.CONSTRAINT_SCHEMA = tc.CONSTRAINT_SCHEMA
| 			WHERE tc.CONSTRAINT_TYPE = 'CHECK' AND tc.TABLE_SCHEMA = ?
| 			ORDER BY tc.TABLE_NAME, cc.CONSTRAINT_NAME
| 		
: string
| omni_dump_roundtrip_restored
< result
< column "TABLE_NAME" "VARCHAR"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
< column "ENFORCED" "VARCHAR"
< row
: bytes
| t_column_facts
: bytes
| chk_literal
: bytes
| ((`literal` <> 'it\'s') and (not((`literal` like '%\\_%' escape '\\'))))
: bytes
| YES
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION,
| 			IFNULL(CHECK_OPTION, '')
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_dump_roundtrip_restored
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "VIEW_DEFINITION" "TEXT" "string"
< column "IFNULL(CHECK_OPTION, '')" "VARCHAR"
< row
: bytes
| v_mv_emails
: bytes
| select `mv_accounts`.`email` AS `email` from `omni_dump_roundtrip_restored`.`mv_accounts` `mv_accounts`
: bytes
| NONE
< row
: bytes
| v_named_cols
: bytes
| select `omni_dump_roundtrip_restored`.`accounts`.`id` AS `renamed_id` from `omni_dump_roundtrip_restored`.`accounts`
: bytes
| NONE
< row
: bytes
| v_named_cols_ref
: bytes
| select `omni_dump_roundtrip_restored`.`v_named_cols`.`renamed_id` AS `renamed_id` from `omni_dump_roundtrip_restored`.`v_named_cols`
: bytes
| NONE
< row
: bytes
| v_open_accounts
: bytes
| select `omni_dump_roundtrip_restored`.`accounts`.`id` AS `acct_id`,`omni_dump_roundtrip_restored`.`accounts`.`email` AS `acct_email` from `omni_dump_roundtrip_restored`.`accounts` where (`omni_dump_roundtrip_restored`.`accounts`.`status` = 'open')
: bytes
| NONE
> query
| SHOW CREATE VIEW `omni_dump_roundtrip_restored`.`v_mv_emails`;
| SHOW CREATE VIEW `omni_dump_roundtrip_restored`.`v_named_cols`;
| SHOW CREATE VIEW `omni_dump_roundtrip_restored`.`v_named_cols_ref`;
| SHOW CREATE VIEW `omni_dump_roundtrip_restored`.`v_open_accounts`
< result
< column "View" "VARCHAR" "string"
< column "Create View" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v_mv_emails
: bytes
| CREATE VIEW `v_mv_emails` AS select `mv_accounts`.`email` AS `email` from `omni_dump_roundtrip_restored`.`mv_accounts` `mv_accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< result
< column "View" "VARCHAR" "string"
< column "Create View" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v_named_cols
: bytes
| CREATE VIEW `v_named_cols` AS select `omni_dump_roundtrip_restored`.`accounts`.`id` AS `renamed_id` from `omni_dump_roundtrip_restored`.`accounts`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< result
< column "View" "VARCHAR" "string"
< column "Create View" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v_named_cols_ref
: bytes
| CREATE VIEW `v_named_cols_ref` AS select `omni_dump_roundtrip_restored`.`v_named_cols`.`renamed_id` AS `renamed_id` from `omni_dump_roundtrip_restored`.`v_named_cols`
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< result
< column "View" "VARCHAR" "string"
< column "Create View" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v_open_accounts
: bytes
| CREATE VIEW `v_open_accounts` AS select `omni_dump_roundtrip_restored`.`accounts`.`id` AS `acct_id`,`omni_dump_roundtrip_restored`.`accounts`.`email` AS `acct_email` from `omni_dump_roundtrip_restored`.`accounts` where (`omni_dump_roundtrip_restored`.`accounts`.`status` = 'open')
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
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
| omni_dump_roundtrip_restored
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR"
< column "ACTION_TIMING" "VARCHAR"
< column "ACTION_STATEMENT" "TEXT" "string"
< column "SQL_MODE" "TEXT"
< column "CHARACTER_SET_CLIENT" "VARCHAR" "string"
< column "COLLATION_CONNECTION" "VARCHAR" "string"
< row
: bytes
| trg_orders_bi_first
: bytes
| orders
: bytes
| INSERT
: bytes
| BEFORE
: bytes
| TRIGGER `trg_orders_bi_first`
| BEFORE INSERT ON `orders` FOR EACH ROW
| SET NEW.total = NEW.total + 0
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| trg_orders_bi
: bytes
| orders
: bytes
| INSERT
: bytes
| BEFORE
: bytes
| TRIGGER `trg_orders_bi`
| BEFORE INSERT ON `orders` FOR EACH ROW
| BEGIN IF NEW.total < 0 THEN SET NEW.total = 0; END IF; END
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
|
| 		SELECT
| 			EVENT_NAME,
| 			IFNULL(DEFINER, ''),
| 			IFNULL(CAST(EXECUTE_AT AS CHAR), ''),
| 			IFNULL(INTERVAL_VALUE, ''),
| 			IFNULL(INTERVAL_FIELD, ''),
| 			IFNULL(CAST(STARTS AS CHAR), ''),
| 			IFNULL(CAST(ENDS AS CHAR), ''),
| 			IFNULL(STATUS, ''),
| 			IFNULL(ON_COMPLETION, ''),
| 			IFNULL(EVENT_COMMENT, ''),
| 			IFNULL(TIME_ZONE, ''),
| 			IFNULL(SQL_MODE, ''),
| 			IFNULL(EVENT_DEFINITION, '')
| 		FROM information_schema.EVENTS
| 		WHERE EVENT_SCHEMA = ?
| 		ORDER BY EVENT_NAME
: string
| omni_dump_roundtrip_restored
< result
< column "EVENT_NAME" "VARCHAR"
< column "IFNULL(DEFINER, '')" "VARCHAR"
< column "IFNULL(CAST(EXECUTE_AT AS CHAR), '')" "VARCHAR"
< column "IFNULL(INTERVAL_VALUE, '')" "VARCHAR"
< column "IFNULL(INTERVAL_FIELD, '')" "VARCHAR"
< column "IFNULL(CAST(STARTS AS CHAR), '')" "VARCHAR"
< column "IFNULL(CAST(ENDS AS CHAR), '')" "VARCHAR"
< column "IFNULL(STATUS, '')" "VARCHAR"
< column "IFNULL(ON_COMPLETION, '')" "VARCHAR"
< column "IFNULL(EVENT_COMMENT, '')" "TEXT"
< column "IFNULL(TIME_ZONE, '')" "VARCHAR"
< column "IFNULL(SQL_MODE, '')" "TEXT"
< column "IFNULL(EVENT_DEFINITION, '')" "TEXT"
< row
: bytes
| ev_cleanup
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2030-01-01 00:00:00
: bytes
|
: bytes
| DISABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| DELETE FROM orders WHERE total < 0;DELETE FROM accounts WHERE status = 'closed';
< row
: bytes
| ev_daily_check
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2030-01-01 00:00:00
: bytes
|
: bytes
| DISABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| DELETE FROM orders WHERE total < 0;
< row
: bytes
| ev_once
: bytes
| root@%
: bytes
| 2030-06-01 12:00:00
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
| ENABLED
: bytes
| PRESERVE
: bytes
| owner's \new once
: bytes
| SYSTEM
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| DELETE FROM orders;
< row
: bytes
| ev_window
: bytes
| root@%
: bytes
|
: bytes
| 90
: bytes
| MINUTE
: bytes
| 2030-01-01 00:00:00
: bytes
| 2031-01-01 00:00:00
: bytes
| DISABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| DELETE FROM orders WHERE total = LENGTH('it''s \\\\ 50%');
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
| omni_dump_roundtrip_restored
< result
< column "TABLE_NAME" "VARCHAR"
< column "CONSTRAINT_NAME" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "DELETE_RULE" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR"
< column "MATCH_OPTION" "VARCHAR"
< row
: bytes
| orders
: bytes
| fk_orders_account
: bytes
| accounts
: bytes
| CASCADE
: bytes
| RESTRICT
: bytes
| NONE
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
| omni_dump_roundtrip_restored
< result
< column "TABLE_SCHEMA" "VARCHAR" "string"
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< row
: bytes
| omni_dump_roundtrip_restored
: bytes
| orders
: bytes
| fk_orders_account
: bytes
| account_id
: bytes
| omni_dump_roundtrip_restored
: bytes
| id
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
| 			SUBPARTITION_DESCRIPTION,
| 			PARTITION_COMMENT
| 		FROM information_schema.PARTITIONS
| 		WHERE TABLE_SCHEMA = ? AND PARTITION_NAME IS NOT NULL
| 		ORDER BY TABLE_NAME, PARTITION_ORDINAL_POSITION, SUBPARTITION_ORDINAL_POSITION
: string
| omni_dump_roundtrip_restored
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "PARTITION_NAME" "VARCHAR"
< column "SUBPARTITION_NAME" "VARCHAR"
< column "PARTITION_METHOD" "VARCHAR"
< column "SUBPARTITION_METHOD" "VARCHAR"
< column "PARTITION_EXPRESSION" "TEXT"
< column "SUBPARTITION_EXPRESSION" "TEXT"
< column "PARTITION_DESCRIPTION" "TEXT"
< column "SUBPARTITION_DESCRIPTION" "TEXT"
< column "PARTITION_COMMENT" "TEXT"
< row
: bytes
| p_hash
: bytes
| p0
: null
: bytes
| HASH
: null
: bytes
| `a`
: null
: null
: null
: bytes
|
< row
: bytes
| p_hash
: bytes
| p1
: null
: bytes
| HASH
: null
: bytes
| `a`
: null
: null
: null
: bytes
|
< row
: bytes
| p_hash
: bytes
| p2
: null
: bytes
| HASH
: null
: bytes
| `a`
: null
: null
: null
: bytes
|
< row
: bytes
| p_key
: bytes
| p0
: null
: bytes
| KEY
: null
: bytes
|
: null
: null
: null
: bytes
|
< row
: bytes
| p_key
: bytes
| p1
: null
: bytes
| KEY
: null
: bytes
|
: null
: null
: null
: bytes
|
< row
: bytes
| p_list
: bytes
| p_low
: null
: bytes
| LIST
: null
: bytes
| `a`
: null
: bytes
| 1,2
: null
: bytes
|
< row
: bytes
| p_list
: bytes
| p_rest
: null
: bytes
| LIST
: null
: bytes
| `a`
: null
: bytes
| DEFAULT
: null
: bytes
|
< row
: bytes
| p_list_cols
: bytes
| p0
: null
: bytes
| LIST COLUMNS
: null
: bytes
| `a`, `b`
: null
: bytes
| (1,'a'),(2,'b')
: null
: bytes
|
< row
: bytes
| p_list_cols
: bytes
| p1
: null
: bytes
| LIST COLUMNS
: null
: bytes
| `a`, `b`
: null
: bytes
| (3,'c')
: null
: bytes
|
< row
: bytes
| p_range
: bytes
| p2020
: null
: bytes
| RANGE
: null
: bytes
| year(`sold`)
: null
: bytes
| 2021
: null
: bytes
|
< row
: bytes
| p_range
: bytes
| p_max
: null
: bytes
| RANGE
: null
: bytes
| year(`sold`)
: null
: bytes
| MAXVALUE
: null
: bytes
|
< row
: bytes
| p_range_cols
: bytes
| p0
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| `a`, `b`
: null
: bytes
| 10,'m'
: null
: bytes
|
< row
: bytes
| p_range_cols
: bytes
| p1
: null
: bytes
| RANGE COLUMNS
: null
: bytes
| `a`, `b`
: null
: bytes
| MAXVALUE,MAXVALUE
: null
: bytes
|
< row
: bytes
| p_sub
: bytes
| p0
: bytes
| p0sp0
: bytes
| RANGE
: bytes
| HASH
: bytes
| `a`
: bytes
| `b`
: bytes
| 10
: null
: bytes
|
< row
: bytes
| p_sub
: bytes
| p0
: bytes
| p0sp1
: bytes
| RANGE
: bytes
| HASH
: bytes
| `a`
: bytes
| `b`
: bytes
| 10
: null
: bytes
|
< row
: bytes
| p_sub
: bytes
| p1
: bytes
| p1sp0
: bytes
| RANGE
: bytes
| HASH
: bytes
| `a`
: bytes
| `b`
: bytes
| 20
: null
: bytes
|
< row
: bytes
| p_sub
: bytes
| p1
: bytes
| p1sp1
: bytes
| RANGE
: bytes
| HASH
: bytes
| `a`
: bytes
| `b`
: bytes
| 20
: null
: bytes
|
< row
: bytes
| p_sub_named
: bytes
| p0
: bytes
| s0
: bytes
| LIST
: bytes
| RANGE
: bytes
| `a`
: bytes
| `b`
: bytes
| 1
: bytes
| 5
: bytes
|
< row
: bytes
| p_sub_named
: bytes
| p0
: bytes
| s1
: bytes
| LIST
: bytes
| RANGE
: bytes
| `a`
: bytes
| `b`
: bytes
| 1
: bytes
| MAXVALUE
: bytes
|
< row
: bytes
| p_sub_named
: bytes
| p1
: bytes
| s2
: bytes
| LIST
: bytes
| RANGE
: bytes
| `a`
: bytes
| `b`
: bytes
| 2
: bytes
| MAXVALUE
: bytes
|
< row
: bytes
| p_sub_template
: bytes
| p0
: bytes
| p0ss0
: bytes
| RANGE
: bytes
| LIST
: bytes
| `a`
: bytes
| `b`
: bytes
| 10
: bytes
| 1
: bytes
|
< row
: bytes
| p_sub_template
: bytes
| p0
: bytes
| p0ss1
: bytes
| RANGE
: bytes
| LIST
: bytes
| `a`
: bytes
| `b`
: bytes
| 10
: bytes
| DEFAULT
: bytes
|
< row
: bytes
| p_sub_template
: bytes
| p1
: bytes
| p1ss0
: bytes
| RANGE
: bytes
| LIST
: bytes
| `a`
: bytes
| `b`
: bytes
| 20
: bytes
| 1
: bytes
|
< row
: bytes
| p_sub_template
: bytes
| p1
: bytes
| p1ss1
: bytes
| RANGE
: bytes
| LIST
: bytes
| `a`
: bytes
| `b`
: bytes
| 20
: bytes
| DEFAULT
: bytes
|
> query
|
| 		SELECT
| 			r.ROUTINE_NAME,
| 			r.ROUTINE_TYPE,
| 			r.SQL_MODE,
| 			r.CHARACTER_SET_CLIENT,
| 			r.COLLATION_CONNECTION,
| 			r.DATABASE_COLLATION,
| 			IFNULL(r.ROUTINE_COMMENT, ''),
| 			IFNULL(p.CHARACTER_SET_NAME, ''),
| 			IFNULL(p.COLLATION_NAME, '')
| 		FROM
| 			INFORMATION_SCHEMA.ROUTINES r
| 		LEFT JOIN INFORMATION_SCHEMA.PARAMETERS p
| 			ON p.SPECIFIC_SCHEMA = r.ROUTINE_SCHEMA AND p.SPECIFIC_NAME = r.SPECIFIC_NAME
| 			AND p.ROUTINE_TYPE = 'FUNCTION' AND p.ORDINAL_POSITION = 0
| 		WHERE r.ROUTINE_SCHEMA = ? AND r.ROUTINE_TYPE IN ('FUNCTION', 'PROCEDURE')
| 		ORDER BY r.ROUTINE_TYPE, r.ROUTINE_NAME;
| 	
: string
| omni_dump_roundtrip_restored
< result
< column "ROUTINE_NAME" "VARCHAR" "string"
< column "ROUTINE_TYPE" "VARCHAR"
< column "SQL_MODE" "TEXT"
< column "CHARACTER_SET_CLIENT" "VARCHAR"
< column "COLLATION_CONNECTION" "VARCHAR"
< column "DATABASE_COLLATION" "VARCHAR"
< column "IFNULL(r.ROUTINE_COMMENT, '')" "TEXT"
< column "IFNULL(p.CHARACTER_SET_NAME, '')" "VARCHAR"
< column "IFNULL(p.COLLATION_NAME, '')" "VARCHAR"
< row
: bytes
| fn_escaped
: bytes
| FUNCTION
: bytes
| NO_BACKSLASH_ESCAPES,STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
: bytes
| it's C:\path
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| fn_format_tag
: bytes
| FUNCTION
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
: bytes
| formats a tag
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| sp_touch_order
: bytes
| PROCEDURE
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
: bytes
| reads an order's total from C:\orders
: bytes
|
: bytes
|
> query
| SHOW CREATE FUNCTION `omni_dump_roundtrip_restored`.`fn_escaped`;
| SHOW CREATE FUNCTION `omni_dump_roundtrip_restored`.`fn_format_tag`
< result
< column "Function" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "Create Function" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| fn_escaped
: bytes
| NO_BACKSLASH_ESCAPES,STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| CREATE DEFINER = `root`@`%` FUNCTION `fn_escaped`(p VARCHAR(16)) RETURNS varchar(32)
|     NO SQL
|     DETERMINISTIC
|     COMMENT 'it's C:\path'
| RETURN CONCAT(p, '-escaped')
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Function" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "Create Function" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| fn_format_tag
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| CREATE DEFINER = `root`@`%` FUNCTION `fn_format_tag`(p_prefix VARCHAR(16) CHARSET utf8mb4, p_id BIGINT) RETURNS varchar(64)
|     NO SQL
|     DETERMINISTIC
|     COMMENT 'formats a tag'
| BEGIN
| 	RETURN CONCAT(p_prefix, '-', p_id);
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE PROCEDURE `omni_dump_roundtrip_restored`.`sp_touch_order`
< result
< column "Procedure" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "Create Procedure" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| sp_touch_order
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
: bytes
| CREATE DEFINER = `root`@`%` PROCEDURE `sp_touch_order`(IN p_id BIGINT, OUT p_total INT)
|     READS SQL DATA
|     COMMENT 'reads an order's total from C:\orders'
| BEGIN
| 	SELECT total INTO p_total FROM orders WHERE id = p_id;
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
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
| omni_dump_roundtrip_restored
< result
< column "TABLE_NAME" "CHAR"
< column "TABLE_TYPE" "VARCHAR" "string"
< column "IFNULL(TABLES.ENGINE, '')" "VARCHAR"
< column "IFNULL(TABLES.TABLE_COLLATION, '')" "VARCHAR"
< column "IFNULL(TABLES.TABLE_ROWS, 0)" "DECIMAL" precision 20 scale 0
< column "IFNULL(TABLES.DATA_LENGTH, 0)" "DECIMAL" precision 20 scale 0
< column "IFNULL(TABLES.INDEX_LENGTH, 0)" "DECIMAL" precision 21 scale 0
< column "IFNULL(TABLES.DATA_FREE, 0)" "DECIMAL" precision 20 scale 0
< column "IFNULL(TABLES.CREATE_OPTIONS, '')" "VARCHAR"
< column "QUOTE(IFNULL(TABLES.TABLE_COMMENT, ''))" "VARCHAR"
< column "IFNULL(CCSA.CHARACTER_SET_NAME, '')" "VARCHAR"
< row
: bytes
| accounts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'customer accounts'
: bytes
| utf8mb4
< row
: bytes
| ext_feed
: bytes
| EXTERNAL TABLE
: bytes
| MEMORY
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| orders
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_auto
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_hash
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_key
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_list
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_list_cols
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_range
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_range_cols
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_sub
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_sub_named
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| p_sub_template
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| t_column_facts
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| v_mv_emails
: bytes
| VIEW
: bytes
| MEMORY
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'VIEW'
: bytes
| utf8mb4
< row
: bytes
| v_named_cols
: bytes
| VIEW
: bytes
| MEMORY
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'VIEW'
: bytes
| utf8mb4
< row
: bytes
| v_named_cols_ref
: bytes
| VIEW
: bytes
| MEMORY
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'VIEW'
: bytes
| utf8mb4
< row
: bytes
| v_open_accounts
: bytes
| VIEW
: bytes
| MEMORY
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'VIEW'
: bytes
| utf8mb4
< row
: bytes
| __mv_container_0000000000000005
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
| 0
: bytes
|
: bytes
| 'owners\' materialized accounts'
: bytes
| utf8mb4
< row
: bytes
| __mv_container_0000000000000006
: bytes
| BASE TABLE
: bytes
| InnoDB
: bytes
| utf8mb4_general_ci
: bytes
| 0
: bytes
| 0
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
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`ext_feed`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| ext_feed
: bytes
| CREATE EXTERNAL TABLE `ext_feed` (
|   `c1` int(11) GENERATED ALWAYS AS (metadata$filecol1),
|   `c2` varchar(10) GENERATED ALWAYS AS (metadata$filecol2) COMMENT 'owner\'s note'
| ) 
| LOCATION='file:///tmp'
| PATTERN='.*[.]csv'
| AUTO_REFRESH = IMMEDIATE
| FORMAT (
|   TYPE = 'CSV',
|   ENCODING = 'utf8mb4'
| ) DEFAULT CHARSET = utf8mb4
> query
|
| 		SELECT MVIEW_NAME, CONTAINER_NAME, QUERY
| 		FROM oceanbase.DBA_MVIEWS
| 		WHERE OWNER = ?
| 		ORDER BY MVIEW_NAME
: string
| omni_dump_roundtrip_restored
< result
< column "MVIEW_NAME" "VARCHAR" "string"
< column "CONTAINER_NAME" "VARCHAR" "string"
< column "QUERY" "TEXT" "string"
< row
: bytes
| mv_accounts
: bytes
| __mv_container_0000000000000005
: bytes
| select `omni_dump_roundtrip_restored`.`accounts`.`id` AS `id`,`omni_dump_roundtrip_restored`.`accounts`.`email` AS `email` from `omni_dump_roundtrip_restored`.`accounts`
< row
: bytes
| mv_open_accounts
: bytes
| __mv_container_0000000000000006
: bytes
| select `omni_dump_roundtrip_restored`.`v_open_accounts`.`acct_id` AS `acct_id` from `omni_dump_roundtrip_restored`.`v_open_accounts`
> query
|
| 		SELECT MASTER, LOG_TABLE
| 		FROM oceanbase.DBA_MVIEW_LOGS
| 		WHERE LOG_OWNER = ?
| 		ORDER BY MASTER
: string
| omni_dump_roundtrip_restored
< result
< column "MASTER" "VARCHAR" "string"
< column "LOG_TABLE" "VARCHAR" "string"
> query
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`accounts`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`orders`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`p_auto`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`p_hash`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`p_key`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`p_list`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`p_list_cols`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`p_range`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`p_range_cols`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`p_sub`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`p_sub_named`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`p_sub_template`;
| SHOW CREATE TABLE `omni_dump_roundtrip_restored`.`t_column_facts`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| accounts
: bytes
| CREATE TABLE `accounts` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `email` varchar(190) NOT NULL,
|   `bio` text DEFAULT NULL,
|   `status` enum('open','closed') NOT NULL DEFAULT 'open',
|   `literal_ts` varchar(40) NOT NULL DEFAULT 'CURRENT_TIMESTAMP',
|   `balance` decimal(12,4) NOT NULL DEFAULT '0.0000',
|   `email_lower` varchar(190) GENERATED ALWAYS AS (LOWER(`email`)) VIRTUAL,
|   `display_tag` varchar(220) GENERATED ALWAYS AS (CONCAT(`email`,':','v1')) STORED,
|   `created_at` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP,
|   `updated_at` datetime(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6) ON UPDATE CURRENT_TIMESTAMP(6),
|   `reviewed_at` datetime(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
|   `note` varchar(100) DEFAULT NULL COMMENT 'owner\'s note',
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `uk_email` (`email`) BLOCK_SIZE 16384 LOCAL,
|   KEY `idx_bio_prefix` (`bio`(32)) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX AUTO_INCREMENT = 1 AUTO_INCREMENT_MODE = 'ORDER' DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0 COMMENT = 'customer accounts'
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| orders
: bytes
| CREATE TABLE `orders` (
|   `id` bigint(20) NOT NULL AUTO_INCREMENT,
|   `account_id` bigint(20) NOT NULL,
|   `total` int(11) NOT NULL,
|   PRIMARY KEY (`id`),
|   CONSTRAINT `fk_orders_account` FOREIGN KEY (`account_id`) REFERENCES `omni_dump_roundtrip_restored`.`accounts`(`id`) ON UPDATE RESTRICT ON DELETE CASCADE ,
|   KEY `idx_account` (`account_id`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX AUTO_INCREMENT = 1 AUTO_INCREMENT_MODE = 'ORDER' DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_auto
: bytes
| CREATE TABLE `p_auto` (
|   `a` int(11) NOT NULL,
|   PRIMARY KEY (`a`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_hash
: bytes
| CREATE TABLE `p_hash` (
|   `a` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by hash(`a`)
| (partition `p0`,
| partition `p1`,
| partition `p2`)
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_key
: bytes
| CREATE TABLE `p_key` (
|   `a` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`a`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by key()
| (partition `p0`,
| partition `p1`)
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_list
: bytes
| CREATE TABLE `p_list` (
|   `a` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by list(`a`)
| (partition `p_low` values in (1,2),
| partition `p_rest` values in (DEFAULT))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_list_cols
: bytes
| CREATE TABLE `p_list_cols` (
|   `a` int(11) DEFAULT NULL,
|   `b` char(2) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by list columns(`a`, `b`)
| (partition `p0` values in ((1,'a'),(2,'b')),
| partition `p1` values in ((3,'c')))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_range
: bytes
| CREATE TABLE `p_range` (
|   `id` int(11) DEFAULT NULL,
|   `sold` date DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by range(year(`sold`))
| (partition `p2020` values less than (2021),
| partition `p_max` values less than (MAXVALUE))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_range_cols
: bytes
| CREATE TABLE `p_range_cols` (
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by range columns(`a`, `b`)
| (partition `p0` values less than (10,'m'),
| partition `p1` values less than (MAXVALUE,MAXVALUE))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_sub
: bytes
| CREATE TABLE `p_sub` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by range(`a`) subpartition by hash(`b`) subpartition template (
| subpartition `p0`,
| subpartition `p1`)
| (partition `p0` values less than (10),
| partition `p1` values less than (20))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_sub_named
: bytes
| CREATE TABLE `p_sub_named` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by list(`a`) subpartition by range(`b`)
| (partition `p0` values in (1) (
| subpartition `s0` values less than (5),
| subpartition `s1` values less than (MAXVALUE)),
| partition `p1` values in (2) (
| subpartition `s2` values less than (MAXVALUE)))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p_sub_template
: bytes
| CREATE TABLE `p_sub_template` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by range(`a`) subpartition by list(`b`) subpartition template (
| subpartition `s0` values in (1),
| subpartition `s1` values in (DEFAULT))
| (partition `p0` values less than (10),
| partition `p1` values less than (20))
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t_column_facts
: bytes
| CREATE TABLE `t_column_facts` (
|   `id` int(11) NOT NULL,
|   `n` int(11) DEFAULT ((1 + 1)),
|   `tag` varchar(20) DEFAULT (CONCAT('a','b')),
|   `literal` varchar(20) DEFAULT '(1 + 1)',
|   `secret` int(11) INVISIBLE DEFAULT NULL,
|   `j` json DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   INDEX `k_lead_tags` (`n`, (json_query(`j`,'$.ids' RETURNING unsigned WITHOUT ARRAY WRAPPER asis error on error null on empty null on mismatch)), `tag`) BLOCK_SIZE 16384,
|   INDEX `k_tags` ((json_query(`j`,'$.tags' RETURNING unsigned WITHOUT ARRAY WRAPPER asis error on error null on empty null on mismatch))) BLOCK_SIZE 16384,
|   CONSTRAINT `chk_literal` CHECK (((`literal` <> 'it\'s') and (not((`literal` like '%\\_%' escape '\\')))))
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
> query
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_dump_roundtrip_restored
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
> query
|
| 		SELECT m.MVIEW_NAME, c.COLUMN_NAME, c.COLUMN_TYPE
| 		FROM oceanbase.DBA_MVIEWS m
| 		JOIN information_schema.COLUMNS c
| 		ON c.TABLE_SCHEMA = m.OWNER AND c.TABLE_NAME = m.CONTAINER_NAME
| 		WHERE m.OWNER = ?
| 		ORDER BY m.MVIEW_NAME, c.ORDINAL_POSITION
: string
| omni_dump_roundtrip_restored
< result
< column "MVIEW_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLUMN_TYPE" "TEXT"
< row
: bytes
| mv_accounts
: bytes
| id
: bytes
| bigint(20)
< row
: bytes
| mv_accounts
: bytes
| email
: bytes
| varchar(190)
< row
: bytes
| mv_open_accounts
: bytes
| acct_id
: bytes
| bigint(20)
> query
|
| 		SELECT SPECIFIC_NAME, IFNULL(COLLATION_NAME, '')
| 		FROM information_schema.PARAMETERS
| 		WHERE SPECIFIC_SCHEMA = ? AND ROUTINE_TYPE = 'FUNCTION' AND ORDINAL_POSITION = 0
| 		ORDER BY SPECIFIC_NAME
: string
| omni_dump_roundtrip_restored
< result
< column "SPECIFIC_NAME" "VARCHAR" "string"
< column "IFNULL(COLLATION_NAME, '')" "VARCHAR"
< row
: bytes
| fn_escaped
: bytes
| utf8mb4_general_ci
< row
: bytes
| fn_format_tag
: bytes
| utf8mb4_general_ci
