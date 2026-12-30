-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8
-- pin: mariadb1011 mariadb:10.11.19 sha256:7d829180b5b2a9ba74f6242876ab401a0d7dd338a807e522ef92bc9698760f20 mariadb-10.11.19
-- pin: mariadb107 mariadb:10.7.8 sha256:9a48ac9f196f3d4fd6fea2cab59a49df9e7ca459bf14b2f7b85a0e38a5454571 mariadb-10.7.8
-- pin: mariadb114 mariadb:11.4.13 sha256:5e73baf8179b29f115101bb102763a47a017361f3e9792daccba6646c3ab1532 mariadb-11.4.13

== TestEventStatementIsTheServers/default default#1
> exec
| CREATE TABLE t (b VARCHAR(20))
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT once ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT once_dropped ON SCHEDULE AT '2035-06-01 12:00:00' + INTERVAL 1 DAY DISABLE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT bounds ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT ends_only ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT expression ON SCHEDULE EVERY 60*2 SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT padded ON SCHEDULE EVERY '05' MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_year_month ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_hour ON SCHEDULE EVERY '3 04' DAY_HOUR STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_minute ON SCHEDULE EVERY '1 02:03' DAY_MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_second ON SCHEDULE EVERY '1 02:03:04' DAY_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_hour_minute ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_hour_second ON SCHEDULE EVERY '01:30:05' HOUR_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_minute_second ON SCHEDULE EVERY '10:05' MINUTE_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT disabled ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT replica ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE ON SLAVE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT comment_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s \\ \n line\r \t tab \Z sub \0 nul "q" é' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE DEFINER=`a``b@c`@`10.0.%` EVENT definer ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT body ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
< ok 0 0
> exec
| SET SESSION sql_mode = 'NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT no_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
< ok 0 0
> exec
| SET SESSION sql_mode = 'NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT no_escapes_comment ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'C:\dir' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
| CREATE EVENT "ansi`s" ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
< ok 0 0
> exec
| SET SESSION sql_mode = 'ANSI_QUOTES,NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT ansi_no_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM "t" WHERE "b" = 'C:\'
< ok 0 0
> exec
| SET SESSION sql_mode = DEFAULT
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
| omni_event_statements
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
| omni_event_statements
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
| t
: bytes
| b
: uint64 1
: bytes
| 'NULL'
: bytes
| YES
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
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
| omni_event_statements
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
< row
: bytes
| ansi_no_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| ansi`s
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| it's \ 
|
: bytes
| SYSTEM
: bytes
| ANSI_QUOTES
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| body
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| bounds
: bytes
| root@%
: bytes
|
: bytes
| 2
: bytes
| WEEK
: bytes
| 2035-01-01 01:02:03
: bytes
| 2036-01-01 00:00:00
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| comment_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|q "it's \\ \n line\r \t tab \x1a sub "
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| definer
: bytes
| a`b@c@10.0.%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| disabled
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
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
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| ends_only
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| QUARTER
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_day_hour
: bytes
| root@%
: bytes
|
: bytes
| '3 4'
: bytes
| DAY_HOUR
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_day_minute
: bytes
| root@%
: bytes
|
: bytes
| '1 2:3'
: bytes
| DAY_MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_day_second
: bytes
| root@%
: bytes
|
: bytes
| '1 2:3:4'
: bytes
| DAY_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_hour_minute
: bytes
| root@%
: bytes
|
: bytes
| '1:30'
: bytes
| HOUR_MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_hour_second
: bytes
| root@%
: bytes
|
: bytes
| '1:30:5'
: bytes
| HOUR_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_minute_second
: bytes
| root@%
: bytes
|
: bytes
| '10:5'
: bytes
| MINUTE_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_year_month
: bytes
| root@%
: bytes
|
: bytes
| '1-6'
: bytes
| YEAR_MONTH
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| expression
: bytes
| root@%
: bytes
|
: bytes
| 120
: bytes
| SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| na`me "q" é
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| no_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| it's fine
: bytes
| SYSTEM
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| no_escapes_comment
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| C:\dir
: bytes
| SYSTEM
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| once
: bytes
| root@%
: bytes
| 2035-06-01 12:00:00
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
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| once_dropped
: bytes
| root@%
: bytes
| 2035-06-02 12:00:00
: bytes
|
: bytes
|
: bytes
|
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
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| padded
: bytes
| root@%
: bytes
|
: bytes
| 5
: bytes
| MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| replica
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| SLAVESIDE_DISABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `omni_event_statements`.`ansi_no_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`ansi``s`;
| SHOW CREATE EVENT `omni_event_statements`.`body`;
| SHOW CREATE EVENT `omni_event_statements`.`bounds`;
| SHOW CREATE EVENT `omni_event_statements`.`comment_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`definer`;
| SHOW CREATE EVENT `omni_event_statements`.`disabled`;
| SHOW CREATE EVENT `omni_event_statements`.`ends_only`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_hour`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_minute`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_hour_minute`;
| SHOW CREATE EVENT `omni_event_statements`.`every_hour_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_minute_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_year_month`;
| SHOW CREATE EVENT `omni_event_statements`.`expression`;
| SHOW CREATE EVENT `omni_event_statements`.`na``me "q" é`;
| SHOW CREATE EVENT `omni_event_statements`.`no_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`no_escapes_comment`;
| SHOW CREATE EVENT `omni_event_statements`.`once`;
| SHOW CREATE EVENT `omni_event_statements`.`once_dropped`;
| SHOW CREATE EVENT `omni_event_statements`.`padded`;
| SHOW CREATE EVENT `omni_event_statements`.`replica`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi_no_escapes
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi_no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM "t" WHERE "b" = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi`s
: bytes
| ANSI_QUOTES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi``s` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| body
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `body` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| bounds
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `bounds` ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| comment_escapes
: bytes
|
: bytes
| SYSTEM
: bytes
|q "CREATE DEFINER=`root`@`%` EVENT `comment_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\\\ \\n line\\r \t tab \x1a sub ' DO DELETE FROM t"
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| definer
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`a``b`@`c@10.0.%` EVENT `definer` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| disabled
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `disabled` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ends_only
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ends_only` ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_hour
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_hour` ON SCHEDULE EVERY '3 4' DAY_HOUR STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_minute` ON SCHEDULE EVERY '1 2:3' DAY_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_second` ON SCHEDULE EVERY '1 2:3:4' DAY_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_minute` ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_second` ON SCHEDULE EVERY '1:30:5' HOUR_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_minute_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_minute_second` ON SCHEDULE EVERY '10:5' MINUTE_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_year_month
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_year_month` ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| expression
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `expression` ON SCHEDULE EVERY 120 SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| na`me "q" é
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes_comment
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes_comment` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'C:\\dir' DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once` ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once_dropped
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once_dropped` ON SCHEDULE AT '2035-06-02 12:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| padded
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `padded` ON SCHEDULE EVERY 5 MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| replica
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `replica` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE ON SLAVE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| t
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
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_event_statements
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
> query
| SHOW CREATE EVENT `ansi_no_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi_no_escapes
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi_no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM "t" WHERE "b" = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `ansi``s`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi`s
: bytes
| ANSI_QUOTES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi``s` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `body`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| body
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `body` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `bounds`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| bounds
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `bounds` ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `comment_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| comment_escapes
: bytes
|
: bytes
| SYSTEM
: bytes
|q "CREATE DEFINER=`root`@`%` EVENT `comment_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\\\ \\n line\\r \t tab \x1a sub ' DO DELETE FROM t"
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `definer`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| definer
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`a``b`@`c@10.0.%` EVENT `definer` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `disabled`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| disabled
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `disabled` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `ends_only`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ends_only
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ends_only` ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_day_hour`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_hour
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_hour` ON SCHEDULE EVERY '3 4' DAY_HOUR STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_day_minute`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_minute` ON SCHEDULE EVERY '1 2:3' DAY_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_day_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_second` ON SCHEDULE EVERY '1 2:3:4' DAY_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_hour_minute`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_minute` ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_hour_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_second` ON SCHEDULE EVERY '1:30:5' HOUR_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_minute_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_minute_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_minute_second` ON SCHEDULE EVERY '10:5' MINUTE_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_year_month`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_year_month
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_year_month` ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `expression`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| expression
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `expression` ON SCHEDULE EVERY 120 SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `na``me "q" é`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| na`me "q" é
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `no_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `no_escapes_comment`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes_comment
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes_comment` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'C:\\dir' DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `once`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once` ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `once_dropped`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once_dropped
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once_dropped` ON SCHEDULE AT '2035-06-02 12:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `padded`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| padded
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `padded` ON SCHEDULE EVERY 5 MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `replica`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| replica
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `replica` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE ON SLAVE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci

== TestEventStatementIsTheServers/mariadb1011 mariadb1011#1
> exec
| CREATE TABLE t (b VARCHAR(20))
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT once ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT once_dropped ON SCHEDULE AT '2035-06-01 12:00:00' + INTERVAL 1 DAY DISABLE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT bounds ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT ends_only ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT expression ON SCHEDULE EVERY 60*2 SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT padded ON SCHEDULE EVERY '05' MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_year_month ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_hour ON SCHEDULE EVERY '3 04' DAY_HOUR STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_minute ON SCHEDULE EVERY '1 02:03' DAY_MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_second ON SCHEDULE EVERY '1 02:03:04' DAY_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_hour_minute ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_hour_second ON SCHEDULE EVERY '01:30:05' HOUR_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_minute_second ON SCHEDULE EVERY '10:05' MINUTE_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT disabled ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT replica ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE ON SLAVE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT comment_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s \\ \n line\r \t tab \Z sub \0 nul "q" é' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE DEFINER=`a``b@c`@`10.0.%` EVENT definer ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT body ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
< ok 0 0
> exec
| SET SESSION sql_mode = 'NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT no_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
< ok 0 0
> exec
| SET SESSION sql_mode = 'NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT no_escapes_comment ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'C:\dir' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
| CREATE EVENT "ansi`s" ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
< ok 0 0
> exec
| SET SESSION sql_mode = 'ANSI_QUOTES,NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT ansi_no_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM "t" WHERE "b" = 'C:\'
< ok 0 0
> exec
| SET SESSION sql_mode = DEFAULT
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
| omni_event_statements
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
| omni_event_statements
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
| t
: bytes
| b
: uint64 1
: bytes
| 'NULL'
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
| omni_event_statements
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
< row
: bytes
| ansi_no_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| ansi`s
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| it's \ 
|
: bytes
| SYSTEM
: bytes
| ANSI_QUOTES
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| body
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| bounds
: bytes
| root@%
: bytes
|
: bytes
| 2
: bytes
| WEEK
: bytes
| 2035-01-01 01:02:03
: bytes
| 2036-01-01 00:00:00
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| comment_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|q "it's \\ \n line\r \t tab \x1a sub "
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| definer
: bytes
| a`b@c@10.0.%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| disabled
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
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
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| ends_only
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| QUARTER
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_day_hour
: bytes
| root@%
: bytes
|
: bytes
| '3 4'
: bytes
| DAY_HOUR
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_day_minute
: bytes
| root@%
: bytes
|
: bytes
| '1 2:3'
: bytes
| DAY_MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_day_second
: bytes
| root@%
: bytes
|
: bytes
| '1 2:3:4'
: bytes
| DAY_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_hour_minute
: bytes
| root@%
: bytes
|
: bytes
| '1:30'
: bytes
| HOUR_MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_hour_second
: bytes
| root@%
: bytes
|
: bytes
| '1:30:5'
: bytes
| HOUR_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_minute_second
: bytes
| root@%
: bytes
|
: bytes
| '10:5'
: bytes
| MINUTE_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_year_month
: bytes
| root@%
: bytes
|
: bytes
| '1-6'
: bytes
| YEAR_MONTH
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| expression
: bytes
| root@%
: bytes
|
: bytes
| 120
: bytes
| SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| na`me "q" é
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| no_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| it's fine
: bytes
| SYSTEM
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| no_escapes_comment
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| C:\dir
: bytes
| SYSTEM
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| once
: bytes
| root@%
: bytes
| 2035-06-01 12:00:00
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
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| once_dropped
: bytes
| root@%
: bytes
| 2035-06-02 12:00:00
: bytes
|
: bytes
|
: bytes
|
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
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| padded
: bytes
| root@%
: bytes
|
: bytes
| 5
: bytes
| MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| replica
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| SLAVESIDE_DISABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `omni_event_statements`.`ansi_no_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`ansi``s`;
| SHOW CREATE EVENT `omni_event_statements`.`body`;
| SHOW CREATE EVENT `omni_event_statements`.`bounds`;
| SHOW CREATE EVENT `omni_event_statements`.`comment_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`definer`;
| SHOW CREATE EVENT `omni_event_statements`.`disabled`;
| SHOW CREATE EVENT `omni_event_statements`.`ends_only`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_hour`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_minute`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_hour_minute`;
| SHOW CREATE EVENT `omni_event_statements`.`every_hour_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_minute_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_year_month`;
| SHOW CREATE EVENT `omni_event_statements`.`expression`;
| SHOW CREATE EVENT `omni_event_statements`.`na``me "q" é`;
| SHOW CREATE EVENT `omni_event_statements`.`no_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`no_escapes_comment`;
| SHOW CREATE EVENT `omni_event_statements`.`once`;
| SHOW CREATE EVENT `omni_event_statements`.`once_dropped`;
| SHOW CREATE EVENT `omni_event_statements`.`padded`;
| SHOW CREATE EVENT `omni_event_statements`.`replica`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi_no_escapes
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi_no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM "t" WHERE "b" = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi`s
: bytes
| ANSI_QUOTES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi``s` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| body
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `body` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| bounds
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `bounds` ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| comment_escapes
: bytes
|
: bytes
| SYSTEM
: bytes
|q "CREATE DEFINER=`root`@`%` EVENT `comment_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\\\ \\n line\\r \t tab \x1a sub ' DO DELETE FROM t"
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| definer
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`a``b`@`c@10.0.%` EVENT `definer` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| disabled
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `disabled` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ends_only
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ends_only` ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_hour
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_hour` ON SCHEDULE EVERY '3 4' DAY_HOUR STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_minute` ON SCHEDULE EVERY '1 2:3' DAY_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_second` ON SCHEDULE EVERY '1 2:3:4' DAY_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_minute` ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_second` ON SCHEDULE EVERY '1:30:5' HOUR_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_minute_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_minute_second` ON SCHEDULE EVERY '10:5' MINUTE_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_year_month
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_year_month` ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| expression
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `expression` ON SCHEDULE EVERY 120 SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| na`me "q" é
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes_comment
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes_comment` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'C:\\dir' DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once` ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once_dropped
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once_dropped` ON SCHEDULE AT '2035-06-02 12:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| padded
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `padded` ON SCHEDULE EVERY 5 MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| replica
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `replica` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE ON SLAVE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| t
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
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_event_statements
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
| SHOW CREATE EVENT `ansi_no_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi_no_escapes
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi_no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM "t" WHERE "b" = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `ansi``s`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi`s
: bytes
| ANSI_QUOTES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi``s` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `body`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| body
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `body` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `bounds`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| bounds
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `bounds` ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `comment_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| comment_escapes
: bytes
|
: bytes
| SYSTEM
: bytes
|q "CREATE DEFINER=`root`@`%` EVENT `comment_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\\\ \\n line\\r \t tab \x1a sub ' DO DELETE FROM t"
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `definer`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| definer
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`a``b`@`c@10.0.%` EVENT `definer` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `disabled`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| disabled
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `disabled` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `ends_only`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ends_only
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ends_only` ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_day_hour`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_hour
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_hour` ON SCHEDULE EVERY '3 4' DAY_HOUR STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_day_minute`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_minute` ON SCHEDULE EVERY '1 2:3' DAY_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_day_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_second` ON SCHEDULE EVERY '1 2:3:4' DAY_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_hour_minute`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_minute` ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_hour_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_second` ON SCHEDULE EVERY '1:30:5' HOUR_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_minute_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_minute_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_minute_second` ON SCHEDULE EVERY '10:5' MINUTE_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_year_month`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_year_month
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_year_month` ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `expression`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| expression
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `expression` ON SCHEDULE EVERY 120 SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `na``me "q" é`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| na`me "q" é
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `no_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `no_escapes_comment`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes_comment
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes_comment` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'C:\\dir' DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `once`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once` ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `once_dropped`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once_dropped
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once_dropped` ON SCHEDULE AT '2035-06-02 12:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `padded`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| padded
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `padded` ON SCHEDULE EVERY 5 MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `replica`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| replica
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `replica` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE ON SLAVE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci

== TestEventStatementIsTheServers/mariadb107 mariadb107#1
> exec
| CREATE TABLE t (b VARCHAR(20))
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT once ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT once_dropped ON SCHEDULE AT '2035-06-01 12:00:00' + INTERVAL 1 DAY DISABLE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT bounds ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT ends_only ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT expression ON SCHEDULE EVERY 60*2 SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT padded ON SCHEDULE EVERY '05' MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_year_month ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_hour ON SCHEDULE EVERY '3 04' DAY_HOUR STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_minute ON SCHEDULE EVERY '1 02:03' DAY_MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_second ON SCHEDULE EVERY '1 02:03:04' DAY_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_hour_minute ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_hour_second ON SCHEDULE EVERY '01:30:05' HOUR_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_minute_second ON SCHEDULE EVERY '10:05' MINUTE_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT disabled ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT replica ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE ON SLAVE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT comment_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s \\ \n line\r \t tab \Z sub \0 nul "q" é' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE DEFINER=`a``b@c`@`10.0.%` EVENT definer ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT body ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
< ok 0 0
> exec
| SET SESSION sql_mode = 'NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT no_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
< ok 0 0
> exec
| SET SESSION sql_mode = 'NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT no_escapes_comment ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'C:\dir' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
| CREATE EVENT "ansi`s" ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
< ok 0 0
> exec
| SET SESSION sql_mode = 'ANSI_QUOTES,NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT ansi_no_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM "t" WHERE "b" = 'C:\'
< ok 0 0
> exec
| SET SESSION sql_mode = DEFAULT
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
| 10.7.8-MariaDB-1:10.7.8+maria~ubu2004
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
| omni_event_statements
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "COLLATION" "VARCHAR"
< column "IFNULL(SUB_PART, -1)" "BIGINT" "int64"
< column "SEQ_IN_INDEX" "BIGINT" "int64"
< column "INDEX_TYPE" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "INDEX_COMMENT" "VARCHAR" "string"
< column "IGNORED" "VARCHAR" "string"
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
| omni_event_statements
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
| t
: bytes
| b
: uint64 1
: bytes
| 'NULL'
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
| omni_event_statements
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_event_statements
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
| omni_event_statements
< result
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
< column "ACTION_STATEMENT" "TEXT" "string"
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
| omni_event_statements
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
< row
: bytes
| ansi_no_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| ansi`s
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| it's \ 
|
: bytes
| SYSTEM
: bytes
| ANSI_QUOTES
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| body
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| bounds
: bytes
| root@%
: bytes
|
: bytes
| 2
: bytes
| WEEK
: bytes
| 2035-01-01 01:02:03
: bytes
| 2036-01-01 00:00:00
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| comment_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|q "it's \\ \n line\r \t tab \x1a sub "
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| definer
: bytes
| a`b@c@10.0.%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| disabled
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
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
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| ends_only
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| QUARTER
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_day_hour
: bytes
| root@%
: bytes
|
: bytes
| '3 4'
: bytes
| DAY_HOUR
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_day_minute
: bytes
| root@%
: bytes
|
: bytes
| '1 2:3'
: bytes
| DAY_MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_day_second
: bytes
| root@%
: bytes
|
: bytes
| '1 2:3:4'
: bytes
| DAY_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_hour_minute
: bytes
| root@%
: bytes
|
: bytes
| '1:30'
: bytes
| HOUR_MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_hour_second
: bytes
| root@%
: bytes
|
: bytes
| '1:30:5'
: bytes
| HOUR_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_minute_second
: bytes
| root@%
: bytes
|
: bytes
| '10:5'
: bytes
| MINUTE_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| every_year_month
: bytes
| root@%
: bytes
|
: bytes
| '1-6'
: bytes
| YEAR_MONTH
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| expression
: bytes
| root@%
: bytes
|
: bytes
| 120
: bytes
| SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| na`me "q" é
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| no_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| it's fine
: bytes
| SYSTEM
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| no_escapes_comment
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| C:\dir
: bytes
| SYSTEM
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| once
: bytes
| root@%
: bytes
| 2035-06-01 12:00:00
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
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| once_dropped
: bytes
| root@%
: bytes
| 2035-06-02 12:00:00
: bytes
|
: bytes
|
: bytes
|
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
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| padded
: bytes
| root@%
: bytes
|
: bytes
| 5
: bytes
| MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
< row
: bytes
| replica
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| SLAVESIDE_DISABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `omni_event_statements`.`ansi_no_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`ansi``s`;
| SHOW CREATE EVENT `omni_event_statements`.`body`;
| SHOW CREATE EVENT `omni_event_statements`.`bounds`;
| SHOW CREATE EVENT `omni_event_statements`.`comment_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`definer`;
| SHOW CREATE EVENT `omni_event_statements`.`disabled`;
| SHOW CREATE EVENT `omni_event_statements`.`ends_only`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_hour`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_minute`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_hour_minute`;
| SHOW CREATE EVENT `omni_event_statements`.`every_hour_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_minute_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_year_month`;
| SHOW CREATE EVENT `omni_event_statements`.`expression`;
| SHOW CREATE EVENT `omni_event_statements`.`na``me "q" é`;
| SHOW CREATE EVENT `omni_event_statements`.`no_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`no_escapes_comment`;
| SHOW CREATE EVENT `omni_event_statements`.`once`;
| SHOW CREATE EVENT `omni_event_statements`.`once_dropped`;
| SHOW CREATE EVENT `omni_event_statements`.`padded`;
| SHOW CREATE EVENT `omni_event_statements`.`replica`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi_no_escapes
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi_no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM "t" WHERE "b" = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi`s
: bytes
| ANSI_QUOTES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi``s` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| body
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `body` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| bounds
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `bounds` ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| comment_escapes
: bytes
|
: bytes
| SYSTEM
: bytes
|q "CREATE DEFINER=`root`@`%` EVENT `comment_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\\\ \\n line\\r \t tab \x1a sub ' DO DELETE FROM t"
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| definer
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`a``b`@`c@10.0.%` EVENT `definer` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| disabled
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `disabled` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ends_only
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ends_only` ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_hour
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_hour` ON SCHEDULE EVERY '3 4' DAY_HOUR STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_minute` ON SCHEDULE EVERY '1 2:3' DAY_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_second` ON SCHEDULE EVERY '1 2:3:4' DAY_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_minute` ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_second` ON SCHEDULE EVERY '1:30:5' HOUR_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_minute_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_minute_second` ON SCHEDULE EVERY '10:5' MINUTE_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_year_month
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_year_month` ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| expression
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `expression` ON SCHEDULE EVERY 120 SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| na`me "q" é
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes_comment
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes_comment` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'C:\\dir' DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once` ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once_dropped
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once_dropped` ON SCHEDULE AT '2035-06-02 12:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| padded
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `padded` ON SCHEDULE EVERY 5 MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| replica
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `replica` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE ON SLAVE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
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
| omni_event_statements
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_NAME" "VARCHAR" "string"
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| t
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
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_event_statements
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
| SHOW CREATE EVENT `ansi_no_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi_no_escapes
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi_no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM "t" WHERE "b" = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `ansi``s`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi`s
: bytes
| ANSI_QUOTES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi``s` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `body`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| body
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `body` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `bounds`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| bounds
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `bounds` ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `comment_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| comment_escapes
: bytes
|
: bytes
| SYSTEM
: bytes
|q "CREATE DEFINER=`root`@`%` EVENT `comment_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\\\ \\n line\\r \t tab \x1a sub ' DO DELETE FROM t"
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `definer`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| definer
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`a``b`@`c@10.0.%` EVENT `definer` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `disabled`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| disabled
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `disabled` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `ends_only`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ends_only
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ends_only` ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_day_hour`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_hour
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_hour` ON SCHEDULE EVERY '3 4' DAY_HOUR STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_day_minute`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_minute` ON SCHEDULE EVERY '1 2:3' DAY_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_day_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_second` ON SCHEDULE EVERY '1 2:3:4' DAY_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_hour_minute`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_minute` ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_hour_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_second` ON SCHEDULE EVERY '1:30:5' HOUR_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_minute_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_minute_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_minute_second` ON SCHEDULE EVERY '10:5' MINUTE_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `every_year_month`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_year_month
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_year_month` ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `expression`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| expression
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `expression` ON SCHEDULE EVERY 120 SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `na``me "q" é`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| na`me "q" é
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `no_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `no_escapes_comment`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes_comment
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes_comment` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'C:\\dir' DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `once`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once` ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `once_dropped`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once_dropped
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once_dropped` ON SCHEDULE AT '2035-06-02 12:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `padded`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| padded
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `padded` ON SCHEDULE EVERY 5 MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci
> query
| SHOW CREATE EVENT `replica`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| replica
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `replica` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE ON SLAVE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci
: bytes
| utf8mb4_general_ci

== TestEventStatementIsTheServers/mariadb114 mariadb114#1
> exec
| CREATE TABLE t (b VARCHAR(20))
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT once ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT once_dropped ON SCHEDULE AT '2035-06-01 12:00:00' + INTERVAL 1 DAY DISABLE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT bounds ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT ends_only ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT expression ON SCHEDULE EVERY 60*2 SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT padded ON SCHEDULE EVERY '05' MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_year_month ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_hour ON SCHEDULE EVERY '3 04' DAY_HOUR STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_minute ON SCHEDULE EVERY '1 02:03' DAY_MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_day_second ON SCHEDULE EVERY '1 02:03:04' DAY_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_hour_minute ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_hour_second ON SCHEDULE EVERY '01:30:05' HOUR_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT every_minute_second ON SCHEDULE EVERY '10:05' MINUTE_SECOND STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT disabled ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT replica ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DISABLE ON SLAVE DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT comment_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s \\ \n line\r \t tab \Z sub \0 nul "q" é' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE DEFINER=`a``b@c`@`10.0.%` EVENT definer ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = ''
< ok 0 0
> exec
| CREATE EVENT body ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
< ok 0 0
> exec
| SET SESSION sql_mode = 'NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT no_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
< ok 0 0
> exec
| SET SESSION sql_mode = 'NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT no_escapes_comment ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'C:\dir' DO DELETE FROM t
< ok 0 0
> exec
| SET SESSION sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
| CREATE EVENT "ansi`s" ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
< ok 0 0
> exec
| SET SESSION sql_mode = 'ANSI_QUOTES,NO_BACKSLASH_ESCAPES'
< ok 0 0
> exec
| CREATE EVENT ansi_no_escapes ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' DO DELETE FROM "t" WHERE "b" = 'C:\'
< ok 0 0
> exec
| SET SESSION sql_mode = DEFAULT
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
| 11.4.13-MariaDB-ubu2404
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
| omni_event_statements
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
| omni_event_statements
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
| t
: bytes
| b
: uint64 1
: bytes
| 'NULL'
: bytes
| YES
: bytes
| varchar(20)
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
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
| omni_event_statements
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "CHECK_CLAUSE" "TEXT" "string"
> query
|
| 		SELECT
| 			TABLE_NAME,
| 			VIEW_DEFINITION
| 		FROM information_schema.VIEWS
| 		WHERE TABLE_SCHEMA = ?
| 		ORDER BY TABLE_NAME
: string
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
< row
: bytes
| ansi_no_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| ansi`s
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| it's \ 
|
: bytes
| SYSTEM
: bytes
| ANSI_QUOTES
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| body
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| bounds
: bytes
| root@%
: bytes
|
: bytes
| 2
: bytes
| WEEK
: bytes
| 2035-01-01 01:02:03
: bytes
| 2036-01-01 00:00:00
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| comment_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|q "it's \\ \n line\r \t tab \x1a sub "
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| definer
: bytes
| a`b@c@10.0.%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| disabled
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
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
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| ends_only
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| QUARTER
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_day_hour
: bytes
| root@%
: bytes
|
: bytes
| '3 4'
: bytes
| DAY_HOUR
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_day_minute
: bytes
| root@%
: bytes
|
: bytes
| '1 2:3'
: bytes
| DAY_MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_day_second
: bytes
| root@%
: bytes
|
: bytes
| '1 2:3:4'
: bytes
| DAY_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_hour_minute
: bytes
| root@%
: bytes
|
: bytes
| '1:30'
: bytes
| HOUR_MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_hour_second
: bytes
| root@%
: bytes
|
: bytes
| '1:30:5'
: bytes
| HOUR_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_minute_second
: bytes
| root@%
: bytes
|
: bytes
| '10:5'
: bytes
| MINUTE_SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| every_year_month
: bytes
| root@%
: bytes
|
: bytes
| '1-6'
: bytes
| YEAR_MONTH
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| expression
: bytes
| root@%
: bytes
|
: bytes
| 120
: bytes
| SECOND
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| na`me "q" é
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| no_escapes
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| it's fine
: bytes
| SYSTEM
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| no_escapes_comment
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
| C:\dir
: bytes
| SYSTEM
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| once
: bytes
| root@%
: bytes
| 2035-06-01 12:00:00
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
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| once_dropped
: bytes
| root@%
: bytes
| 2035-06-02 12:00:00
: bytes
|
: bytes
|
: bytes
|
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
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| padded
: bytes
| root@%
: bytes
|
: bytes
| 5
: bytes
| MINUTE
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| ENABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
< row
: bytes
| replica
: bytes
| root@%
: bytes
|
: bytes
| 1
: bytes
| DAY
: bytes
| 2035-01-01 00:00:00
: bytes
|
: bytes
| SLAVESIDE_DISABLED
: bytes
| NOT PRESERVE
: bytes
|
: bytes
| SYSTEM
: bytes
|
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `omni_event_statements`.`ansi_no_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`ansi``s`;
| SHOW CREATE EVENT `omni_event_statements`.`body`;
| SHOW CREATE EVENT `omni_event_statements`.`bounds`;
| SHOW CREATE EVENT `omni_event_statements`.`comment_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`definer`;
| SHOW CREATE EVENT `omni_event_statements`.`disabled`;
| SHOW CREATE EVENT `omni_event_statements`.`ends_only`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_hour`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_minute`;
| SHOW CREATE EVENT `omni_event_statements`.`every_day_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_hour_minute`;
| SHOW CREATE EVENT `omni_event_statements`.`every_hour_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_minute_second`;
| SHOW CREATE EVENT `omni_event_statements`.`every_year_month`;
| SHOW CREATE EVENT `omni_event_statements`.`expression`;
| SHOW CREATE EVENT `omni_event_statements`.`na``me "q" é`;
| SHOW CREATE EVENT `omni_event_statements`.`no_escapes`;
| SHOW CREATE EVENT `omni_event_statements`.`no_escapes_comment`;
| SHOW CREATE EVENT `omni_event_statements`.`once`;
| SHOW CREATE EVENT `omni_event_statements`.`once_dropped`;
| SHOW CREATE EVENT `omni_event_statements`.`padded`;
| SHOW CREATE EVENT `omni_event_statements`.`replica`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi_no_escapes
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi_no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM "t" WHERE "b" = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi`s
: bytes
| ANSI_QUOTES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi``s` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| body
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `body` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| bounds
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `bounds` ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| comment_escapes
: bytes
|
: bytes
| SYSTEM
: bytes
|q "CREATE DEFINER=`root`@`%` EVENT `comment_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\\\ \\n line\\r \t tab \x1a sub ' DO DELETE FROM t"
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| definer
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`a``b`@`c@10.0.%` EVENT `definer` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| disabled
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `disabled` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ends_only
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ends_only` ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_hour
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_hour` ON SCHEDULE EVERY '3 4' DAY_HOUR STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_minute` ON SCHEDULE EVERY '1 2:3' DAY_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_second` ON SCHEDULE EVERY '1 2:3:4' DAY_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_minute` ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_second` ON SCHEDULE EVERY '1:30:5' HOUR_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_minute_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_minute_second` ON SCHEDULE EVERY '10:5' MINUTE_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_year_month
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_year_month` ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| expression
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `expression` ON SCHEDULE EVERY 120 SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| na`me "q" é
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes_comment
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes_comment` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'C:\\dir' DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once` ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once_dropped
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once_dropped` ON SCHEDULE AT '2035-06-02 12:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| padded
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `padded` ON SCHEDULE EVERY 5 MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| replica
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `replica` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE ON SLAVE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| omni_event_statements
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
| t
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
|
| 		SELECT
| 			DEFAULT_CHARACTER_SET_NAME,
| 			DEFAULT_COLLATION_NAME
| 		FROM information_schema.SCHEMATA
| 		WHERE SCHEMA_NAME = ?
: string
| omni_event_statements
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
> query
| SHOW CREATE EVENT `ansi_no_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi_no_escapes
: bytes
| ANSI_QUOTES,NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi_no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM "t" WHERE "b" = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `ansi``s`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ansi`s
: bytes
| ANSI_QUOTES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ansi``s` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\ \n' DO DELETE FROM "t" WHERE "b" = 'x'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `body`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| body
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `body` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO BEGIN
|   -- it's a comment
|   DELETE FROM t WHERE b = 'it''s \\ \n 50%' OR b = "x"; /* done */
| END
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `bounds`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| bounds
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `bounds` ON SCHEDULE EVERY 2 WEEK STARTS '2035-01-01 01:02:03' ENDS '2036-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `comment_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| comment_escapes
: bytes
|
: bytes
| SYSTEM
: bytes
|q "CREATE DEFINER=`root`@`%` EVENT `comment_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s \\\\ \\n line\\r \t tab \x1a sub ' DO DELETE FROM t"
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `definer`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| definer
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`a``b`@`c@10.0.%` EVENT `definer` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `disabled`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| disabled
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `disabled` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `ends_only`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| ends_only
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `ends_only` ON SCHEDULE EVERY 1 QUARTER STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_day_hour`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_hour
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_hour` ON SCHEDULE EVERY '3 4' DAY_HOUR STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_day_minute`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_minute` ON SCHEDULE EVERY '1 2:3' DAY_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_day_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_day_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_day_second` ON SCHEDULE EVERY '1 2:3:4' DAY_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_hour_minute`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_minute
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_minute` ON SCHEDULE EVERY '1:30' HOUR_MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_hour_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_hour_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_hour_second` ON SCHEDULE EVERY '1:30:5' HOUR_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_minute_second`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_minute_second
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_minute_second` ON SCHEDULE EVERY '10:5' MINUTE_SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `every_year_month`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| every_year_month
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `every_year_month` ON SCHEDULE EVERY '1-6' YEAR_MONTH STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `expression`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| expression
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `expression` ON SCHEDULE EVERY 120 SECOND STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `na``me "q" é`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| na`me "q" é
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `na``me "q" é` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `no_escapes`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'it''s fine' DO DELETE FROM t WHERE b = 'C:\'
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `no_escapes_comment`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| no_escapes_comment
: bytes
| NO_BACKSLASH_ESCAPES
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `no_escapes_comment` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE COMMENT 'C:\\dir' DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `once`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once` ON SCHEDULE AT '2035-06-01 12:00:00' ON COMPLETION PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `once_dropped`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| once_dropped
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `once_dropped` ON SCHEDULE AT '2035-06-02 12:00:00' ON COMPLETION NOT PRESERVE DISABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `padded`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| padded
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `padded` ON SCHEDULE EVERY 5 MINUTE STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE ENABLE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
> query
| SHOW CREATE EVENT `replica`
< result
< column "Event" "VARCHAR" "string"
< column "sql_mode" "VARCHAR" "string"
< column "time_zone" "VARCHAR" "string"
< column "Create Event" "VARCHAR" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< column "Database Collation" "VARCHAR" "string"
< row
: bytes
| replica
: bytes
|
: bytes
| SYSTEM
: bytes
| CREATE DEFINER=`root`@`%` EVENT `replica` ON SCHEDULE EVERY 1 DAY STARTS '2035-01-01 00:00:00' ON COMPLETION NOT PRESERVE DISABLE ON SLAVE DO DELETE FROM t
: bytes
| utf8mb4
: bytes
| utf8mb4_uca1400_ai_ci
: bytes
| utf8mb4_uca1400_ai_ci
