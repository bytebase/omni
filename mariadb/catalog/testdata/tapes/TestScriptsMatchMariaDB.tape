-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestScriptsMatchMariaDB/ALTER_SEQUENCE_nosuch_RESTART_1;_CREATE_TABLE_bad_idx_(a_INT,_KEY_k_(nosuch));_CREATE_TABLE_bad_dup_(a_INT,_KEY_k_(a,_a));_CREATE_TABLE_empty_t;_CREATE_TABLE_IF_NOT_EXISTS_empty_t;_CREATE_TABLE_bad_per_(PERIOD_FOR_SYSTEM_TIME_(a,_b));_CREATE_TABLE_ok_norm_(x_INT_WITHOUT_SYSTEM_VERSIONING,_rs_INT_GENERATED_ALWAYS_AS_ROW_START,_re_INT_GENERATED_ALWAYS_AS_ROW_END,_PERIOD_FOR_SYSTEM_TIME_(rs,_re));_CREATE_VIEW_v_bad_AS_SELECT_nosuch;_CREATE_TABLE_ct_bad_AS_SELECT_nosuch;_CREATE_EVENT_ev_bad_ON_SCHEDULE_AT_nosuch_DO_COMMIT;_ALTER_EVENT_e_ON_SCHEDULE_EVERY_nosuch_DAY;_ALTER_EVENT_e_RENAME_TO_e;_CREATE_VIEW_v_var_AS_SELECT_1_AS_a,_CURRENT_TIMESTAMP_AS_ts,_@x_AS_u,_@@version_AS_ver;_CREATE_VIEW_v_ok_AS_SELECT_1_AS_a,_CURRENT_TIMESTAMP_AS_ts;_CREATE_TABLE_ct_ok_AS_SELECT_1_AS_a;_CREATE_EVENT_ev_ok_ON_SCHEDULE_AT_CURRENT_TIMESTAMP_+_INTERVAL_1_HOUR_DO_COMMIT;_RENAME_TABLE_nosuch_TO_nosuch,_nosuch_TO_nosuch default#1
> exec
| ALTER SEQUENCE nosuch RESTART 1
< error
| 4091 42S02 Unknown SEQUENCE: 'nosuch'
> exec
| CREATE TABLE bad_idx (a INT, KEY k (nosuch))
< error
| 1072 42000 Key column 'nosuch' doesn't exist in table
> exec
| CREATE TABLE bad_dup (a INT, KEY k (a, a))
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| CREATE TABLE empty_t
< error
| 1113 42000 A table must have at least 1 column
> exec
| CREATE TABLE IF NOT EXISTS empty_t
< error
| 1113 42000 A table must have at least 1 column
> exec
| CREATE TABLE bad_per (PERIOD FOR SYSTEM_TIME (a, b))
< error
| 4125 HY000 Wrong parameters for `bad_per`: missing 'WITH SYSTEM VERSIONING'
> exec
| CREATE TABLE ok_norm (x INT WITHOUT SYSTEM VERSIONING, rs INT GENERATED ALWAYS AS ROW START, re INT GENERATED ALWAYS AS ROW END, PERIOD FOR SYSTEM_TIME (rs, re))
< ok 0 0
> exec
| CREATE VIEW v_bad AS SELECT nosuch
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> exec
| CREATE TABLE ct_bad AS SELECT nosuch
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> exec
| CREATE EVENT ev_bad ON SCHEDULE AT nosuch DO COMMIT
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> exec
| ALTER EVENT e ON SCHEDULE EVERY nosuch DAY
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> exec
| ALTER EVENT e RENAME TO e
< error
| 1551 HY000 Same old and new event name
> exec
| CREATE VIEW v_var AS SELECT 1 AS a, CURRENT_TIMESTAMP AS ts, @x AS u, @@version AS ver
< error
| 1351 HY000 View's SELECT contains a variable or parameter
> exec
| CREATE VIEW v_ok AS SELECT 1 AS a, CURRENT_TIMESTAMP AS ts
< ok 0 0
> exec
| CREATE TABLE ct_ok AS SELECT 1 AS a
< ok 1 0
> exec
| CREATE EVENT ev_ok ON SCHEDULE AT CURRENT_TIMESTAMP + INTERVAL 1 HOUR DO COMMIT
< ok 0 0
> exec
| RENAME TABLE nosuch TO nosuch, nosuch TO nosuch
< error
| 1146 42S02 Table 'test.nosuch' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_SEQUENCE_ts_RESTART_5 default#1
> exec
| ALTER SEQUENCE ts RESTART 5
< error
| 4091 42S02 Unknown SEQUENCE: 'ts'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_s_ADD_CONSTRAINT_c_CHECK_(1),_ADD_KEY_(cache_size) default#1
> exec
| ALTER TABLE s ADD CONSTRAINT c CHECK (1), ADD KEY (cache_size)
< error
| 1146 42S02 Table 'test.s' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_ADD_CHECK_(other.f(a)_>_0) default#1
> exec
| ALTER TABLE t ADD CHECK (other.f(a) > 0)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_ADD_CONSTRAINT_c_CHECK_(a_<_SUM(a)) default#1
> exec
| ALTER TABLE t ADD CONSTRAINT c CHECK (a < SUM(a))
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_ADD_CONSTRAINT_c_CHECK_(a_<_nosuch(a)) default#1
> exec
| ALTER TABLE t ADD CONSTRAINT c CHECK (a < nosuch(a))
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_ADD_KEY_(a),_ALGORITHM_=_INSTANT default#1
> exec
| ALTER TABLE t ADD KEY (a), ALGORITHM = INSTANT
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_ADD_SYSTEM_VERSIONING default#1
> exec
| ALTER TABLE t ADD SYSTEM VERSIONING
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_ADD_s_SET('s')_BYTE,_ADD_KEY_(s(1)) default#1
> exec
| ALTER TABLE t ADD s SET('s') BYTE, ADD KEY (s(1))
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_DROP_FOREIGN_KEY_f,_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id) default#1
> exec
| ALTER TABLE t DROP FOREIGN KEY f, ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_FORCE,_ALGORITHM_=_INPLACE default#1
> exec
| ALTER TABLE t FORCE, ALGORITHM = INPLACE
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_KEY_BLOCK_SIZE_=_4,_ALGORITHM_=_INSTANT default#1
> exec
| ALTER TABLE t KEY_BLOCK_SIZE = 4, ALGORITHM = INSTANT
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_PARTITION_BY_HASH_(b) default#1
> exec
| ALTER TABLE t PARTITION BY HASH (b)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_PARTITION_BY_HASH_(nosuch) default#1
> exec
| ALTER TABLE t PARTITION BY HASH (nosuch)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_REBUILD_PARTITION_p0,_p0 default#1
> exec
| ALTER TABLE t REBUILD PARTITION p0, p0
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_ALGORITHM_=_COPY default#1
> exec
| ALTER TABLE t RENAME COLUMN a TO b, ALGORITHM = COPY
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/ALTER_TABLE_t_RENAME_COLUMN_a_TO_c,_DROP_COLUMN_a default#1
> exec
| ALTER TABLE t RENAME COLUMN a TO c, DROP COLUMN a
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_DATABASE_test2;_CREATE_TABLE_t_(a_INT);_CREATE_TRIGGER_test2.x_BEFORE_INSERT_ON_test.t_FOR_EACH_ROW_SET_@a_=_1 default#1
> exec
| CREATE DATABASE test2
< ok 1 0
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE TRIGGER test2.x BEFORE INSERT ON test.t FOR EACH ROW SET @a = 1
< error
| 1435 HY000 Trigger in wrong schema
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_DATABASE_test2;_CREATE_TABLE_test2.x_(a_INT);_CREATE_OR_REPLACE_DATABASE_test2;_CREATE_TABLE_test2.x_(a_INT) default#1
> exec
| CREATE DATABASE test2
< ok 1 0
> exec
| CREATE TABLE test2.x (a INT)
< ok 0 0
> exec
| CREATE OR REPLACE DATABASE test2
< ok 2 0
> exec
| CREATE TABLE test2.x (a INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_DATABASE_test2;_CREATE_TEMPORARY_TABLE_test2.t_(a_INT);_DROP_DATABASE_test2;_ALTER_TABLE_test2.t_ADD_b_INT;_CREATE_INDEX_i_ON_test2.t_(a);_TRUNCATE_TABLE_test2.t;_DROP_TABLE_test2.t default#1
> exec
| CREATE DATABASE test2
< ok 1 0
> exec
| CREATE TEMPORARY TABLE test2.t (a INT)
< ok 0 0
> exec
| DROP DATABASE test2
< ok 0 0
> exec
| ALTER TABLE test2.t ADD b INT
< ok 0 0
> exec
| CREATE INDEX i ON test2.t (a)
< ok 0 0
> exec
| TRUNCATE TABLE test2.t
< ok 0 0
> exec
| DROP TABLE test2.t
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_DATABASE_test2;_CREATE_TEMPORARY_TABLE_test2.t_(b_INT);_DROP_DATABASE_test2;_CREATE_DATABASE_test2;_CREATE_TABLE_test2.t_(a_INT);_ALTER_TABLE_test2.t_ADD_COLUMN_a_INT;_DROP_TABLE_test2.t;_ALTER_TABLE_test2.t_ADD_COLUMN_a_INT;_DROP_DATABASE_test2;_CREATE_TABLE_t_(a_INT) default#1
> exec
| CREATE DATABASE test2
< ok 1 0
> exec
| CREATE TEMPORARY TABLE test2.t (b INT)
< ok 0 0
> exec
| DROP DATABASE test2
< ok 0 0
> exec
| CREATE DATABASE test2
< ok 1 0
> exec
| CREATE TABLE test2.t (a INT)
< ok 0 0
> exec
| ALTER TABLE test2.t ADD COLUMN a INT
< ok 0 0
> exec
| DROP TABLE test2.t
< ok 0 0
> exec
| ALTER TABLE test2.t ADD COLUMN a INT
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| DROP DATABASE test2
< ok 1 0
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_EVENT_e2_ON_SCHEDULE_AT_'zzz'_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_1_DAY_STARTS_'zzz'_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_1_DAY_STARTS_'2030-01-01'_ENDS_'zzz'_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_1_MICROSECOND_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_'1.5'_SECOND_MICROSECOND_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_AT_'20300101'_DO_COMMIT;_CREATE_PROCEDURE_p2()_SET_zzz_=_1;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_1_DAY_DO_SET_zzz_=_1;_CREATE_VIEW_v2_AS_SELECT_CURRENT_TIME(7);_CREATE_VIEW_v2_AS_SELECT_NOW(6),_CURTIME(0x6) default#1
> exec
| CREATE EVENT e2 ON SCHEDULE AT 'zzz' DO COMMIT
< error
| 1525 HY000 Incorrect AT value: 'zzz'
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY STARTS 'zzz' DO COMMIT
< error
| 1525 HY000 Incorrect STARTS value: 'zzz'
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01' ENDS 'zzz' DO COMMIT
< error
| 1543 HY000 ENDS is either invalid or before STARTS
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 1 MICROSECOND DO COMMIT
< error
| 1235 42000 This version of MariaDB doesn't yet support 'MICROSECOND'
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY '1.5' SECOND_MICROSECOND DO COMMIT
< error
| 1235 42000 This version of MariaDB doesn't yet support 'MICROSECOND'
> exec
| CREATE EVENT e2 ON SCHEDULE AT '20300101' DO COMMIT
< ok 0 0
> exec
| CREATE PROCEDURE p2() SET zzz = 1
< error
| 1193 HY000 Unknown system variable 'zzz'
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY DO SET zzz = 1
< error
| 1193 HY000 Unknown system variable 'zzz'
> exec
| CREATE VIEW v2 AS SELECT CURRENT_TIME(7)
< error
| 1426 42000 Too big precision specified for 'curtime'. Maximum is 6
> exec
| CREATE VIEW v2 AS SELECT NOW(6), CURTIME(0x6)
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_OR_REPLACE_DATABASE_test;_CREATE_TABLE_y_(a_INT) default#1
> exec
| CREATE OR REPLACE DATABASE test
< ok 2 0
> exec
| CREATE TABLE y (a INT)
< error
| 1046 3D000 No database selected
> query
| SHOW CREATE TABLE t
< error
| 1046 3D000 No database selected

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_q;_ALTER_SEQUENCE_q_AS_INT;_ALTER_SEQUENCE_q_AS_BIGINT_UNSIGNED default#1
> exec
| CREATE SEQUENCE q
< ok 0 0
> exec
| ALTER SEQUENCE q AS INT
< error
| 1264 22003 Out of range value for column 'maximum_value' at row 1
> exec
| ALTER SEQUENCE q AS BIGINT UNSIGNED
< ok 1 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_q;_SET_sql_mode_=_'';_ALTER_SEQUENCE_q_AS_INT default#1
> exec
| CREATE SEQUENCE q
< ok 0 0
> exec
| SET sql_mode = ''
< ok 0 0
> exec
| ALTER SEQUENCE q AS INT
< ok 1 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_ALTER_SEQUENCE_s_INCREMENT_-9223372036854775808;_ALTER_SEQUENCE_s_INCREMENT_2_START_10_CACHE_100_CYCLE;_ALTER_TABLE_s_ADD_COLUMN_x_INT;_ALTER_TABLE_s_ADD_KEY_(cache_size);_ALTER_TABLE_s_DROP_COLUMN_cache_size;_ALTER_TABLE_s_DROP_COLUMN_nosuch;_ALTER_TABLE_s_MODIFY_nosuch_INT;_ALTER_TABLE_s_DROP_PRIMARY_KEY;_ALTER_TABLE_s_DROP_INDEX_nosuch;_ALTER_TABLE_s_ALTER_KEY_nosuch_IGNORED;_ALTER_TABLE_s_REMOVE_PARTITIONING;_ALTER_TABLE_s_DROP_SYSTEM_VERSIONING;_CREATE_TABLE_app_p_(id_INT,_s_DATE,_e_DATE,_PERIOD_FOR_p_(s,_e),_UNIQUE_(id,_p_WITHOUT_OVERLAPS));_CREATE_TABLE_ok_per_(id_INT,_s_TIMESTAMP(6)_GENERATED_ALWAYS_AS_ROW_START,_e_TIMESTAMP(6)_GENERATED_ALWAYS_AS_ROW_END,_PERIOD_FOR_SYSTEM_TIME_(s,_e))_WITH_SYSTEM_VERSIONING default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| ALTER SEQUENCE s INCREMENT -9223372036854775808
< error
| 4085 HY000 Sequence 'test.s' has out of range value for options
> exec
| ALTER SEQUENCE s INCREMENT 2 START 10 CACHE 100 CYCLE
< ok 0 0
> exec
| ALTER TABLE s ADD COLUMN x INT
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Wrong number of columns)
> exec
| ALTER TABLE s ADD KEY (cache_size)
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Sequence tables cannot have any keys)
> exec
| ALTER TABLE s DROP COLUMN cache_size
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Wrong number of columns)
> exec
| ALTER TABLE s DROP COLUMN nosuch
< error
| 1091 42000 Can't DROP COLUMN `nosuch`; check that it exists
> exec
| ALTER TABLE s MODIFY nosuch INT
< error
| 1054 42S22 Unknown column 'nosuch' in 's'
> exec
| ALTER TABLE s DROP PRIMARY KEY
< error
| 1091 42000 Can't DROP INDEX `PRIMARY`; check that it exists
> exec
| ALTER TABLE s DROP INDEX nosuch
< error
| 1091 42000 Can't DROP INDEX `nosuch`; check that it exists
> exec
| ALTER TABLE s ALTER KEY nosuch IGNORED
< error
| 1176 42000 Key 'nosuch' doesn't exist in table 's'
> exec
| ALTER TABLE s REMOVE PARTITIONING
< error
| 1505 HY000 Partition management on a not partitioned table is not possible
> exec
| ALTER TABLE s DROP SYSTEM VERSIONING
< error
| 4124 HY000 Table `s` is not system-versioned
> exec
| CREATE TABLE app_p (id INT, s DATE, e DATE, PERIOD FOR p (s, e), UNIQUE (id, p WITHOUT OVERLAPS))
< ok 0 0
> exec
| CREATE TABLE ok_per (id INT, s TIMESTAMP(6) GENERATED ALWAYS AS ROW START, e TIMESTAMP(6) GENERATED ALWAYS AS ROW END, PERIOD FOR SYSTEM_TIME (s, e)) WITH SYSTEM VERSIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_ALTER_TABLE_s_ADD_COLUMN_IF_NOT_EXISTS_cache_size_INT;_CREATE_TABLE_t_(a_INT) default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| ALTER TABLE s ADD COLUMN IF NOT EXISTS cache_size INT
< ok 0 0
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_ALTER_TABLE_s_COMMENT_'ok',_FORCE;_ALTER_TABLE_s_DROP_COLUMN_IF_EXISTS_nosuch;_ALTER_TABLE_s_RENAME_TO_s2;_DROP_SEQUENCE_s2 default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| ALTER TABLE s COMMENT 'ok', FORCE
< ok 0 0
> exec
| ALTER TABLE s DROP COLUMN IF EXISTS nosuch
< ok 0 0
> exec
| ALTER TABLE s RENAME TO s2
< ok 0 0
> exec
| DROP SEQUENCE s2
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_ALTER_TABLE_s_DROP_PRIMARY_KEY;_ALTER_TABLE_s_DROP_CONSTRAINT_x;_ALTER_TABLE_s_ADD_COLUMN_x_INT;_ALTER_TABLE_s_ADD_KEY_(cache_size);_ALTER_TABLE_s_ADD_PRIMARY_KEY_(cache_size);_ALTER_TABLE_s_ADD_CHECK_(cache_size_>_0);_ALTER_TABLE_s_ADD_FOREIGN_KEY_(cache_size)_REFERENCES_s_(cache_size);_ALTER_TABLE_s_DROP_COLUMN_cache_size;_ALTER_TABLE_s_MODIFY_cache_size_INT default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| ALTER TABLE s DROP PRIMARY KEY
< error
| 1091 42000 Can't DROP INDEX `PRIMARY`; check that it exists
> exec
| ALTER TABLE s DROP CONSTRAINT x
< error
| 1091 42000 Can't DROP CONSTRAINT `x`; check that it exists
> exec
| ALTER TABLE s ADD COLUMN x INT
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Wrong number of columns)
> exec
| ALTER TABLE s ADD KEY (cache_size)
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Sequence tables cannot have any keys)
> exec
| ALTER TABLE s ADD PRIMARY KEY (cache_size)
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Sequence tables cannot have any keys)
> exec
| ALTER TABLE s ADD CHECK (cache_size > 0)
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Sequence tables cannot have any constraints)
> exec
| ALTER TABLE s ADD FOREIGN KEY (cache_size) REFERENCES s (cache_size)
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Sequence tables cannot have any keys)
> exec
| ALTER TABLE s DROP COLUMN cache_size
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Wrong number of columns)
> exec
| ALTER TABLE s MODIFY cache_size INT
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (cache_size)
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_INDEX_i_ON_s_(cache_size);_ALTER_TABLE_s_PARTITION_BY_HASH_(cache_size)_PARTITIONS_2;_ALTER_TABLE_s_ADD_SYSTEM_VERSIONING;_ALTER_TABLE_s_ADD_PERIOD_FOR_p_(start_value,_minimum_value);_ALTER_TABLE_s_ORDER_BY_cache_size;_ALTER_TABLE_s_CHANGE_cache_size_x_INT;_ALTER_TABLE_s_CHANGE_cache_size_cache_size_INT;_ALTER_TABLE_s_RENAME_COLUMN_cache_size_TO_x;_ALTER_TABLE_s_ALTER_COLUMN_cache_size_SET_DEFAULT_5;_ALTER_TABLE_s_MODIFY_next_not_cached_value_INT;_ALTER_TABLE_s_MODIFY_cache_size_bigint(21)_unsigned_NOT_NULL;_ALTER_TABLE_s_ADD_UNIQUE_(cache_size) default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE INDEX i ON s (cache_size)
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Sequence tables cannot have any keys)
> exec
| ALTER TABLE s PARTITION BY HASH (cache_size) PARTITIONS 2
< error
| 1478 HY000 Table storage engine 'partition' does not support the create option 'SEQUENCE'
> exec
| ALTER TABLE s ADD SYSTEM VERSIONING
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Wrong number of columns)
> exec
| ALTER TABLE s ADD PERIOD FOR p (start_value, minimum_value)
< error
| 1063 42000 Incorrect column specifier for column 'start_value'
> exec
| ALTER TABLE s ORDER BY cache_size
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (ORDER BY)
> exec
| ALTER TABLE s CHANGE cache_size x INT
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (x)
> exec
| ALTER TABLE s CHANGE cache_size cache_size INT
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (cache_size)
> exec
| ALTER TABLE s RENAME COLUMN cache_size TO x
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (x)
> exec
| ALTER TABLE s ALTER COLUMN cache_size SET DEFAULT 5
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (cache_size)
> exec
| ALTER TABLE s MODIFY next_not_cached_value INT
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (next_not_cached_value)
> exec
| ALTER TABLE s MODIFY cache_size bigint(21) unsigned NOT NULL
< ok 0 0
> exec
| ALTER TABLE s ADD UNIQUE (cache_size)
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Sequence tables cannot have any keys)
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_SEQUENCE_sq_START_1_MINVALUE_1_MAXVALUE_100;_ALTER_SEQUENCE_sq_MAXVALUE_50_START_40;_ALTER_SEQUENCE_sq_NO_MAXVALUE;_ALTER_SEQUENCE_s_MAXVALUE_1 default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE SEQUENCE sq START 1 MINVALUE 1 MAXVALUE 100
< ok 0 0
> exec
| ALTER SEQUENCE sq MAXVALUE 50 START 40
< ok 0 0
> exec
| ALTER SEQUENCE sq NO MAXVALUE
< ok 0 0
> exec
| ALTER SEQUENCE s MAXVALUE 1
< error
| 4085 HY000 Sequence 'test.s' has out of range value for options
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_TABLE_bk_(id_int_PRIMARY_KEY,_s_date,_e_date,_g_int,_CONSTRAINT_chk_CHECK_(s_<=_e));_ALTER_TABLE_bk_DROP_COLUMN_e,_RENAME_COLUMN_s_TO_e default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE TABLE bk (id int PRIMARY KEY, s date, e date, g int, CONSTRAINT chk CHECK (s <= e))
< ok 0 0
> exec
| ALTER TABLE bk DROP COLUMN e, RENAME COLUMN s TO e
< error
| 1054 42S22 Unknown column 'e' in 'CHECK'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_TABLE_bk_(id_int_PRIMARY_KEY,_s_date,_e_date,_g_int,_CONSTRAINT_chk_CHECK_(s_<=_e));_ALTER_TABLE_bk_RENAME_COLUMN_s_TO_s2,_DROP_COLUMN_e;_ALTER_TABLE_bk_CHANGE_s_s2_DATE,_DROP_COLUMN_e;_ALTER_TABLE_bk_DROP_COLUMN_s,_ADD_COLUMN_s_DATE;_ALTER_TABLE_bk_RENAME_COLUMN_s_TO_s2,_DROP_COLUMN_g;_ALTER_TABLE_bk_DROP_COLUMN_s,_ADD_COLUMN_IF_NOT_EXISTS_s_DATE default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE TABLE bk (id int PRIMARY KEY, s date, e date, g int, CONSTRAINT chk CHECK (s <= e))
< ok 0 0
> exec
| ALTER TABLE bk RENAME COLUMN s TO s2, DROP COLUMN e
< error
| 1054 42S22 Unknown column 'e' in 'CHECK'
> exec
| ALTER TABLE bk CHANGE s s2 DATE, DROP COLUMN e
< error
| 1054 42S22 Unknown column 'e' in 'CHECK'
> exec
| ALTER TABLE bk DROP COLUMN s, ADD COLUMN s DATE
< error
| 1054 42S22 Unknown column 's' in 'CHECK'
> exec
| ALTER TABLE bk RENAME COLUMN s TO s2, DROP COLUMN g
< ok 0 0
> exec
| ALTER TABLE bk DROP COLUMN s, ADD COLUMN IF NOT EXISTS s DATE
< error
| 1091 42000 Can't DROP COLUMN `s`; check that it exists
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_TABLE_ty_(id_int_PRIMARY_KEY,_n_int,_s_varchar(10),_g_point);_ALTER_TABLE_ty_ADD_FULLTEXT_(s);_CREATE_SPATIAL_INDEX_k_ON_ty_(g);_ALTER_TABLE_ty_ADD_KEY_(s(3)) default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE TABLE ty (id int PRIMARY KEY, n int, s varchar(10), g point)
< ok 0 0
> exec
| ALTER TABLE ty ADD FULLTEXT (s)
< ok 0 0
> exec
| CREATE SPATIAL INDEX k ON ty (g)
< error
| 1252 42000 All parts of a SPATIAL index must be NOT NULL
> exec
| ALTER TABLE ty ADD KEY (s(3))
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_TABLE_ty_(id_int_PRIMARY_KEY,_n_int,_s_varchar(10),_g_point);_ALTER_TABLE_ty_ADD_KEY_USING_RTREE_(s);_CREATE_INDEX_k_USING_RTREE_ON_ty_(s) default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE TABLE ty (id int PRIMARY KEY, n int, s varchar(10), g point)
< ok 0 0
> exec
| ALTER TABLE ty ADD KEY USING RTREE (s)
< error
| 1210 HY000 Incorrect arguments to RTREE INDEX
> exec
| CREATE INDEX k USING RTREE ON ty (s)
< error
| 1210 HY000 Incorrect arguments to RTREE INDEX
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_TABLE_ty_(id_int_PRIMARY_KEY,_n_int,_s_varchar(10),_g_point);_ALTER_TABLE_ty_DROP_COLUMN_g;_ALTER_TABLE_ty_DROP_COLUMN_s;_ALTER_TABLE_ty_DROP_COLUMN_n;_ALTER_TABLE_ty_DROP_COLUMN_id,_ADD_next_not_cached_value_BIGINT;_ALTER_TABLE_ty_SEQUENCE=1 default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE TABLE ty (id int PRIMARY KEY, n int, s varchar(10), g point)
< ok 0 0
> exec
| ALTER TABLE ty DROP COLUMN g
< ok 0 0
> exec
| ALTER TABLE ty DROP COLUMN s
< ok 0 0
> exec
| ALTER TABLE ty DROP COLUMN n
< ok 0 0
> exec
| ALTER TABLE ty DROP COLUMN id, ADD next_not_cached_value BIGINT
< ok 0 0
> exec
| ALTER TABLE ty SEQUENCE=1
< error
| 4086 HY000 Sequence 'test.ty' table structure is invalid (Wrong number of columns)
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_TABLE_ty_(id_int_PRIMARY_KEY,_n_int,_s_varchar(10),_g_point);_ALTER_TABLE_ty_RENAME_COLUMN_s_TO_n2;_ALTER_TABLE_ty_ADD_SPATIAL_(n2) default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE TABLE ty (id int PRIMARY KEY, n int, s varchar(10), g point)
< ok 0 0
> exec
| ALTER TABLE ty RENAME COLUMN s TO n2
< ok 0 0
> exec
| ALTER TABLE ty ADD SPATIAL (n2)
< error
| 1210 HY000 Incorrect arguments to SPATIAL INDEX
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_TEMPORARY_TABLE_s_(a_INT);_ALTER_SEQUENCE_s_INCREMENT_BY_3 default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE TEMPORARY TABLE s (a INT)
< ok 0 0
> exec
| ALTER SEQUENCE s INCREMENT BY 3
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_TEMPORARY_TABLE_s_(a_INT);_ALTER_TABLE_s_ADD_b_INT default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE TEMPORARY TABLE s (a INT)
< ok 0 0
> exec
| ALTER TABLE s ADD b INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_TEMPORARY_TABLE_s_(a_INT);_DROP_SEQUENCE_s default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE TEMPORARY TABLE s (a INT)
< ok 0 0
> exec
| DROP SEQUENCE s
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_s;_CREATE_VIEW_vw_AS_SELECT_NEXTVAL(s),_LASTVAL(s),_NEXT_VALUE_FOR_s default#1
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE VIEW vw AS SELECT NEXTVAL(s), LASTVAL(s), NEXT VALUE FOR s
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_sq_START_1_MINVALUE_1_MAXVALUE_100;_ALTER_SEQUENCE_IF_EXISTS_nosuch_NOMINVALUE;_ALTER_SEQUENCE_IF_EXISTS_sq_NOMINVALUE default#1
> exec
| CREATE SEQUENCE sq START 1 MINVALUE 1 MAXVALUE 100
< ok 0 0
> exec
| ALTER SEQUENCE IF EXISTS nosuch NOMINVALUE
< ok 0 0
> exec
| ALTER SEQUENCE IF EXISTS sq NOMINVALUE
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_sq_START_1_MINVALUE_1_MAXVALUE_100;_ALTER_SEQUENCE_sq_MAXVALUE_1.5;_ALTER_SEQUENCE_sq_MINVALUE_-1.5 default#1
> exec
| CREATE SEQUENCE sq START 1 MINVALUE 1 MAXVALUE 100
< ok 0 0
> exec
| ALTER SEQUENCE sq MAXVALUE 1.5
< ok 0 0
> exec
| ALTER SEQUENCE sq MINVALUE -1.5
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_sq_START_1_MINVALUE_1_MAXVALUE_100;_ALTER_SEQUENCE_sq_MAXVALUE_1;_ALTER_SEQUENCE_sq_START_-1 default#1
> exec
| CREATE SEQUENCE sq START 1 MINVALUE 1 MAXVALUE 100
< ok 0 0
> exec
| ALTER SEQUENCE sq MAXVALUE 1
< error
| 4085 HY000 Sequence 'test.sq' has out of range value for options
> exec
| ALTER SEQUENCE sq START -1
< error
| 4085 HY000 Sequence 'test.sq' has out of range value for options
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_sq_START_1_MINVALUE_1_MAXVALUE_100;_ALTER_SEQUENCE_sq_MAXVALUE_50;_ALTER_SEQUENCE_sq_START_60 default#1
> exec
| CREATE SEQUENCE sq START 1 MINVALUE 1 MAXVALUE 100
< ok 0 0
> exec
| ALTER SEQUENCE sq MAXVALUE 50
< ok 0 0
> exec
| ALTER SEQUENCE sq START 60
< error
| 4085 HY000 Sequence 'test.sq' has out of range value for options
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_sq_START_1_MINVALUE_1_MAXVALUE_100;_ALTER_SEQUENCE_sq_MINVALUE_1.5;_ALTER_SEQUENCE_sq_MAXVALUE_-1.5 default#1
> exec
| CREATE SEQUENCE sq START 1 MINVALUE 1 MAXVALUE 100
< ok 0 0
> exec
| ALTER SEQUENCE sq MINVALUE 1.5
< error
| 4085 HY000 Sequence 'test.sq' has out of range value for options
> exec
| ALTER SEQUENCE sq MAXVALUE -1.5
< error
| 4085 HY000 Sequence 'test.sq' has out of range value for options
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_SEQUENCE_sq_START_1_MINVALUE_1_MAXVALUE_100;_DROP_SEQUENCE_sq;_CREATE_SEQUENCE_sq_MINVALUE_-10_START_-5;_ALTER_SEQUENCE_sq_START_-1 default#1
> exec
| CREATE SEQUENCE sq START 1 MINVALUE 1 MAXVALUE 100
< ok 0 0
> exec
| DROP SEQUENCE sq
< ok 0 0
> exec
| CREATE SEQUENCE sq MINVALUE -10 START -5
< ok 0 0
> exec
| ALTER SEQUENCE sq START -1
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_ai_(a_INT_AUTO_INCREMENT_PRIMARY_KEY);_CREATE_TABLE_ai2_(a_INT_AUTO_INCREMENT,_KEY_(a)) default#1
> exec
| CREATE TABLE ai (a INT AUTO_INCREMENT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE ai2 (a INT AUTO_INCREMENT, KEY (a))
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_chk_(id_int_PRIMARY_KEY,_a_int,_b_int,_c_int,_CONSTRAINT_k1_CHECK_(a_>_0),_CONSTRAINT_k2_CHECK_(b_>_c));_ALTER_TABLE_chk_DROP_COLUMN_b;_ALTER_TABLE_chk_DROP_COLUMN_a;_ALTER_TABLE_chk_RENAME_COLUMN_a_TO_a2;_ALTER_TABLE_chk_RENAME_COLUMN_b_TO_b2;_ALTER_TABLE_chk_CHANGE_a_a2_INT;_ALTER_TABLE_chk_DROP_CONSTRAINT_k2,_DROP_COLUMN_b;_ALTER_TABLE_chk_DROP_CONSTRAINT_k1,_ADD_CONSTRAINT_k1_CHECK_(b_>_0);_ALTER_TABLE_chk_DROP_COLUMN_b,_DROP_COLUMN_c;_ALTER_TABLE_chk_MODIFY_b_BIGINT;_ALTER_TABLE_chk_ADD_CONSTRAINT_K1_CHECK_(a_>_0);_ALTER_TABLE_chk_ADD_CONSTRAINT_k1_CHECK_(a_>_0);_ALTER_TABLE_chk_ADD_CONSTRAINT_IF_NOT_EXISTS_k1_CHECK_(a_>_0);_ALTER_TABLE_chk_ADD_CONSTRAINT_c9_CHECK_(nope_>_0);_ALTER_TABLE_chk_ADD_CHECK_(nope_>_0);_ALTER_TABLE_chk_ADD_CONSTRAINT_k1_UNIQUE_(a);_ALTER_TABLE_chk_DROP_CONSTRAINT_nope;_ALTER_TABLE_chk_DROP_CONSTRAINT_k1;_ALTER_TABLE_chk_DROP_CONSTRAINT_IF_EXISTS_nope;_ALTER_TABLE_chk_DROP_COLUMN_IF_EXISTS_b,_DROP_COLUMN_IF_EXISTS_c;_ALTER_TABLE_chk_DROP_COLUMN_b,_DROP_CONSTRAINT_IF_EXISTS_k2 default#1
> exec
| CREATE TABLE chk (id int PRIMARY KEY, a int, b int, c int, CONSTRAINT k1 CHECK (a > 0), CONSTRAINT k2 CHECK (b > c))
< ok 0 0
> exec
| ALTER TABLE chk DROP COLUMN b
< error
| 1054 42S22 Unknown column 'b' in 'CHECK'
> exec
| ALTER TABLE chk DROP COLUMN a
< ok 0 0
> exec
| ALTER TABLE chk RENAME COLUMN a TO a2
< error
| 1054 42S22 Unknown column 'a' in 'chk'
> exec
| ALTER TABLE chk RENAME COLUMN b TO b2
< ok 0 0
> exec
| ALTER TABLE chk CHANGE a a2 INT
< error
| 1054 42S22 Unknown column 'a' in 'chk'
> exec
| ALTER TABLE chk DROP CONSTRAINT k2, DROP COLUMN b
< error
| 1091 42000 Can't DROP COLUMN `b`; check that it exists
> exec
| ALTER TABLE chk DROP CONSTRAINT k1, ADD CONSTRAINT k1 CHECK (b > 0)
< error
| 1091 42000 Can't DROP CONSTRAINT `k1`; check that it exists
> exec
| ALTER TABLE chk DROP COLUMN b, DROP COLUMN c
< error
| 1054 42S22 Unknown column 'c' in 'CHECK'
> exec
| ALTER TABLE chk MODIFY b BIGINT
< error
| 1054 42S22 Unknown column 'b' in 'chk'
> exec
| ALTER TABLE chk ADD CONSTRAINT K1 CHECK (a > 0)
< error
| 1054 42S22 Unknown column 'a' in 'CHECK'
> exec
| ALTER TABLE chk ADD CONSTRAINT k1 CHECK (a > 0)
< error
| 1054 42S22 Unknown column 'a' in 'CHECK'
> exec
| ALTER TABLE chk ADD CONSTRAINT IF NOT EXISTS k1 CHECK (a > 0)
< error
| 1054 42S22 Unknown column 'a' in 'CHECK'
> exec
| ALTER TABLE chk ADD CONSTRAINT c9 CHECK (nope > 0)
< error
| 1054 42S22 Unknown column 'nope' in 'CHECK'
> exec
| ALTER TABLE chk ADD CHECK (nope > 0)
< error
| 1054 42S22 Unknown column 'nope' in 'CHECK'
> exec
| ALTER TABLE chk ADD CONSTRAINT k1 UNIQUE (a)
< error
| 1072 42000 Key column 'a' doesn't exist in table
> exec
| ALTER TABLE chk DROP CONSTRAINT nope
< error
| 1091 42000 Can't DROP CONSTRAINT `nope`; check that it exists
> exec
| ALTER TABLE chk DROP CONSTRAINT k1
< error
| 1091 42000 Can't DROP CONSTRAINT `k1`; check that it exists
> exec
| ALTER TABLE chk DROP CONSTRAINT IF EXISTS nope
< ok 0 0
> exec
| ALTER TABLE chk DROP COLUMN IF EXISTS b, DROP COLUMN IF EXISTS c
< error
| 1054 42S22 Unknown column 'c' in 'CHECK'
> exec
| ALTER TABLE chk DROP COLUMN b, DROP CONSTRAINT IF EXISTS k2
< error
| 1091 42000 Can't DROP COLUMN `b`; check that it exists
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_chk_(id_int_PRIMARY_KEY,_a_int,_b_int,_c_int,_CONSTRAINT_k1_CHECK_(a_>_0),_CONSTRAINT_k2_CHECK_(b_>_c));_ALTER_TABLE_chk_DROP_CONSTRAINT_k1,_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE chk (id int PRIMARY KEY, a int, b int, c int, CONSTRAINT k1 CHECK (a > 0), CONSTRAINT k2 CHECK (b > c))
< ok 0 0
> exec
| ALTER TABLE chk DROP CONSTRAINT k1, ALGORITHM = INSTANT
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_chk_(id_int_PRIMARY_KEY,_a_int,_b_int,_c_int,_CONSTRAINT_k1_CHECK_(a_>_0),_CONSTRAINT_k2_CHECK_(b_>_c));_ALTER_TABLE_chk_DROP_CONSTRAINT_k1;_ALTER_TABLE_chk_ADD_CONSTRAINT_k1_CHECK_(b_>_0);_ALTER_TABLE_chk_RENAME_COLUMN_a_TO_a2 default#1
> exec
| CREATE TABLE chk (id int PRIMARY KEY, a int, b int, c int, CONSTRAINT k1 CHECK (a > 0), CONSTRAINT k2 CHECK (b > c))
< ok 0 0
> exec
| ALTER TABLE chk DROP CONSTRAINT k1
< ok 0 0
> exec
| ALTER TABLE chk ADD CONSTRAINT k1 CHECK (b > 0)
< ok 0 0
> exec
| ALTER TABLE chk RENAME COLUMN a TO a2
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_chk_(id_int_PRIMARY_KEY,_a_int,_b_int,_c_int,_CONSTRAINT_k1_CHECK_(a_>_0),_CONSTRAINT_k2_CHECK_(b_>_c));_CREATE_SEQUENCE_q;_ALTER_TABLE_chk_ADD_COLUMN_q_INT_CHECK_(q_>_0);_ALTER_TABLE_chk_ADD_CONSTRAINT_q_CHECK_(a_>_0) default#1
> exec
| CREATE TABLE chk (id int PRIMARY KEY, a int, b int, c int, CONSTRAINT k1 CHECK (a > 0), CONSTRAINT k2 CHECK (b > c))
< ok 0 0
> exec
| CREATE SEQUENCE q
< ok 0 0
> exec
| ALTER TABLE chk ADD COLUMN q INT CHECK (q > 0)
< ok 0 0
> exec
| ALTER TABLE chk ADD CONSTRAINT q CHECK (a > 0)
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_from_other_LIKE_other_db.vt;_ALTER_TABLE_from_other_DROP_SYSTEM_VERSIONING default#1
> exec
| CREATE TABLE from_other LIKE other_db.vt
< error
| 1146 42S02 Table 'other_db.vt' doesn't exist
> exec
| ALTER TABLE from_other DROP SYSTEM VERSIONING
< error
| 1146 42S02 Table 'test.from_other' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_gen_(id_int_PRIMARY_KEY,_a_int,_v_int_AS_(a_+_1)_VIRTUAL,_st_int_AS_(a_+_2)_STORED);_ALTER_TABLE_gen_MODIFY_st_INT;_ALTER_TABLE_gen_ALTER_COLUMN_st_SET_DEFAULT_1;_ALTER_TABLE_gen_MODIFY_a_INT_AS_(id_+_1)_VIRTUAL;_ALTER_TABLE_gen_MODIFY_a_INT_AS_(id_+_1)_STORED;_ALTER_TABLE_gen_MODIFY_st_INT_AS_(a_+_5)_VIRTUAL;_ALTER_TABLE_gen_MODIFY_st_INT_AS_(a_+_9)_STORED;_ALTER_TABLE_gen_MODIFY_a_INT_AS_(id_+_1) default#1
> exec
| CREATE TABLE gen (id int PRIMARY KEY, a int, v int AS (a + 1) VIRTUAL, st int AS (a + 2) STORED)
< ok 0 0
> exec
| ALTER TABLE gen MODIFY st INT
< ok 0 0
> exec
| ALTER TABLE gen ALTER COLUMN st SET DEFAULT 1
< ok 0 0
> exec
| ALTER TABLE gen MODIFY a INT AS (id + 1) VIRTUAL
< error
| 1907 HY000 This is not yet supported for generated columns
> exec
| ALTER TABLE gen MODIFY a INT AS (id + 1) STORED
< ok 0 0
> exec
| ALTER TABLE gen MODIFY st INT AS (a + 5) VIRTUAL
< error
| 1907 HY000 This is not yet supported for generated columns
> exec
| ALTER TABLE gen MODIFY st INT AS (a + 9) STORED
< ok 0 0
> exec
| ALTER TABLE gen MODIFY a INT AS (id + 1)
< error
| 1907 HY000 This is not yet supported for generated columns
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_gen_(id_int_PRIMARY_KEY,_a_int,_v_int_AS_(a_+_1)_VIRTUAL,_st_int_AS_(a_+_2)_STORED);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_ALTER_TABLE_gen_MODIFY_v_INT;_ALTER_TABLE_gen_ALTER_COLUMN_v_SET_DEFAULT_1;_ALTER_TABLE_gen_MODIFY_v_INT_AS_(a_+_5)_STORED;_ALTER_TABLE_gen_MODIFY_v_INT_AS_(a_+_5)_VIRTUAL;_ALTER_TABLE_gen_MODIFY_v_BIGINT_AS_(a_+_1)_VIRTUAL;_ALTER_TABLE_gen_CHANGE_v_v2_INT_AS_(a_+_1)_VIRTUAL;_ALTER_TABLE_gen_CHANGE_v_v2_INT;_ALTER_TABLE_gen_MODIFY_v_INT_AS_(a_+_1)_PERSISTENT;_ALTER_TABLE_gen_MODIFY_v_INT_AS_(a_+_1);_ALTER_TABLE_gen_DROP_COLUMN_v,_ADD_COLUMN_v_INT default#1
> exec
| CREATE TABLE gen (id int PRIMARY KEY, a int, v int AS (a + 1) VIRTUAL, st int AS (a + 2) STORED)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| ALTER TABLE gen MODIFY v INT
< error
| 1907 HY000 This is not yet supported for generated columns
> exec
| ALTER TABLE gen ALTER COLUMN v SET DEFAULT 1
< ok 0 0
> exec
| ALTER TABLE gen MODIFY v INT AS (a + 5) STORED
< error
| 1907 HY000 This is not yet supported for generated columns
> exec
| ALTER TABLE gen MODIFY v INT AS (a + 5) VIRTUAL
< ok 0 0
> exec
| ALTER TABLE gen MODIFY v BIGINT AS (a + 1) VIRTUAL
< ok 0 0
> exec
| ALTER TABLE gen CHANGE v v2 INT AS (a + 1) VIRTUAL
< ok 0 0
> exec
| ALTER TABLE gen CHANGE v v2 INT
< error
| 1054 42S22 Unknown column 'v' in 'gen'
> exec
| ALTER TABLE gen MODIFY v INT AS (a + 1) PERSISTENT
< error
| 1054 42S22 Unknown column 'v' in 'gen'
> exec
| ALTER TABLE gen MODIFY v INT AS (a + 1)
< error
| 1054 42S22 Unknown column 'v' in 'gen'
> exec
| ALTER TABLE gen DROP COLUMN v, ADD COLUMN v INT
< error
| 1091 42000 Can't DROP COLUMN `v`; check that it exists
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_hp_(id_int)_PARTITION_BY_HASH_(id)_PARTITIONS_2;_ALTER_TABLE_hp_COALESCE_PARTITION_1 default#1
> exec
| CREATE TABLE hp (id int) PARTITION BY HASH (id) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE hp COALESCE PARTITION 1
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_hsh_(id_int_PRIMARY_KEY,_u_int)_PARTITION_BY_HASH_(id)_PARTITIONS_3;_ALTER_TABLE_hsh_DROP_COLUMN_id default#1
> exec
| CREATE TABLE hsh (id int PRIMARY KEY, u int) PARTITION BY HASH (id) PARTITIONS 3
< ok 0 0
> exec
| ALTER TABLE hsh DROP COLUMN id
< error
| 1054 42S22 Unknown column 'id' in 'PARTITION BY'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_hsh_(id_int_PRIMARY_KEY,_u_int)_PARTITION_BY_HASH_(id)_PARTITIONS_3;_ALTER_TABLE_hsh_DROP_PARTITION_p0;_ALTER_TABLE_hsh_COALESCE_PARTITION_3;_ALTER_TABLE_hsh_COALESCE_PARTITION_0;_ALTER_TABLE_hsh_REORGANIZE_PARTITION_p0,_p1_INTO_(PARTITION_p01);_ALTER_TABLE_hsh_ADD_UNIQUE_KEY_uk_(u);_ALTER_TABLE_hsh_COALESCE_PARTITION_2;_ALTER_TABLE_hsh_ADD_UNIQUE_KEY_uk_(id,_u);_ALTER_TABLE_hsh_ADD_PRIMARY_KEY_(u);_ALTER_TABLE_hsh_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(u);_ALTER_TABLE_hsh_MODIFY_id_BIGINT;_ALTER_TABLE_hsh_ADD_PARTITION_(PARTITION_p9_VALUES_LESS_THAN_(5));_ALTER_TABLE_hsh_ADD_PARTITION_(PARTITION_p0);_ALTER_TABLE_hsh_ADD_PARTITION_(PARTITION_p9);_ALTER_TABLE_hsh_REORGANIZE_PARTITION_p0_INTO_(PARTITION_p8,_PARTITION_p9);_ALTER_TABLE_hsh_REORGANIZE_PARTITION_p0_INTO_(PARTITION_p9);_ALTER_TABLE_hsh_TRUNCATE_PARTITION_nope;_ALTER_TABLE_hsh_TRUNCATE_PARTITION_ALL;_ALTER_TABLE_hsh_ADD_UNIQUE_KEY_uk_(u),_ALGORITHM=COPY;_CREATE_UNIQUE_INDEX_uk_ON_hsh_(u);_ALTER_TABLE_hsh_MODIFY_u_INT_UNIQUE;_ALTER_TABLE_hsh_ADD_UNIQUE_KEY_uk_(id) default#1
> exec
| CREATE TABLE hsh (id int PRIMARY KEY, u int) PARTITION BY HASH (id) PARTITIONS 3
< ok 0 0
> exec
| ALTER TABLE hsh DROP PARTITION p0
< error
| 1512 HY000 DROP PARTITION can only be used on RANGE/LIST partitions
> exec
| ALTER TABLE hsh COALESCE PARTITION 3
< error
| 1508 HY000 Cannot remove all partitions, use DROP TABLE instead
> exec
| ALTER TABLE hsh COALESCE PARTITION 0
< error
| 1515 HY000 At least one partition must be coalesced
> exec
| ALTER TABLE hsh REORGANIZE PARTITION p0, p1 INTO (PARTITION p01)
< error
| 1510 HY000 REORGANIZE PARTITION can only be used to reorganize partitions not to change their numbers
> exec
| ALTER TABLE hsh ADD UNIQUE KEY uk (u)
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function
> exec
| ALTER TABLE hsh COALESCE PARTITION 2
< ok 0 0
> exec
| ALTER TABLE hsh ADD UNIQUE KEY uk (id, u)
< ok 0 0
> exec
| ALTER TABLE hsh ADD PRIMARY KEY (u)
< error
| 1068 42000 Multiple primary key defined
> exec
| ALTER TABLE hsh DROP PRIMARY KEY, ADD PRIMARY KEY (u)
< error
| 1503 HY000 A PRIMARY KEY must include all columns in the table's partitioning function
> exec
| ALTER TABLE hsh MODIFY id BIGINT
< ok 0 0
> exec
| ALTER TABLE hsh ADD PARTITION (PARTITION p9 VALUES LESS THAN (5))
< error
| 1480 HY000 Only RANGE PARTITIONING can use VALUES LESS THAN in partition definition
> exec
| ALTER TABLE hsh ADD PARTITION (PARTITION p0)
< error
| 1517 HY000 Duplicate partition name p0
> exec
| ALTER TABLE hsh ADD PARTITION (PARTITION p9)
< ok 0 0
> exec
| ALTER TABLE hsh REORGANIZE PARTITION p0 INTO (PARTITION p8, PARTITION p9)
< error
| 1510 HY000 REORGANIZE PARTITION can only be used to reorganize partitions not to change their numbers
> exec
| ALTER TABLE hsh REORGANIZE PARTITION p0 INTO (PARTITION p9)
< error
| 1517 HY000 Duplicate partition name p9
> exec
| ALTER TABLE hsh TRUNCATE PARTITION nope
< error
| 1735 HY000 Unknown partition 'nope' in table 'hsh'
> exec
| ALTER TABLE hsh TRUNCATE PARTITION ALL
< ok 0 0
> exec
| ALTER TABLE hsh ADD UNIQUE KEY uk (u), ALGORITHM=COPY
< error
| 1061 42000 Duplicate key name 'uk'
> exec
| CREATE UNIQUE INDEX uk ON hsh (u)
< error
| 1061 42000 Duplicate key name 'uk'
> exec
| ALTER TABLE hsh MODIFY u INT UNIQUE
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function
> exec
| ALTER TABLE hsh ADD UNIQUE KEY uk (id)
< error
| 1061 42000 Duplicate key name 'uk'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_hsh_(id_int_PRIMARY_KEY,_u_int)_PARTITION_BY_HASH_(id)_PARTITIONS_3;_CREATE_SEQUENCE_q;_ALTER_TABLE_hsh_ADD_COLUMN_q_INT_UNIQUE default#1
> exec
| CREATE TABLE hsh (id int PRIMARY KEY, u int) PARTITION BY HASH (id) PARTITIONS 3
< ok 0 0
> exec
| CREATE SEQUENCE q
< ok 0 0
> exec
| ALTER TABLE hsh ADD COLUMN q INT UNIQUE
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_lst_(id_int_PRIMARY_KEY)_PARTITION_BY_LIST_(id)_(PARTITION_p0_VALUES_IN_(1,2),_PARTITION_p1_VALUES_IN_(3,4));_ALTER_TABLE_lst_ADD_PARTITION_(PARTITION_p2_VALUES_IN_(4,_5));_ALTER_TABLE_lst_ADD_PARTITION_(PARTITION_p2_VALUES_IN_(5));_ALTER_TABLE_lst_ADD_PARTITION_(PARTITION_p2_VALUES_IN_(7),_PARTITION_p3_VALUES_IN_(7));_ALTER_TABLE_lst_ADD_PARTITION_(PARTITION_p2_VALUES_IN_(NULL));_ALTER_TABLE_lst_ADD_PARTITION_(PARTITION_p2_VALUES_IN_(-1));_ALTER_TABLE_lst_ADD_PARTITION_(PARTITION_P0_VALUES_IN_(9)) default#1
> exec
| CREATE TABLE lst (id int PRIMARY KEY) PARTITION BY LIST (id) (PARTITION p0 VALUES IN (1,2), PARTITION p1 VALUES IN (3,4))
< ok 0 0
> exec
| ALTER TABLE lst ADD PARTITION (PARTITION p2 VALUES IN (4, 5))
< error
| 1495 HY000 Multiple definition of same constant in list partitioning
> exec
| ALTER TABLE lst ADD PARTITION (PARTITION p2 VALUES IN (5))
< ok 0 0
> exec
| ALTER TABLE lst ADD PARTITION (PARTITION p2 VALUES IN (7), PARTITION p3 VALUES IN (7))
< error
| 1517 HY000 Duplicate partition name p2
> exec
| ALTER TABLE lst ADD PARTITION (PARTITION p2 VALUES IN (NULL))
< error
| 1517 HY000 Duplicate partition name p2
> exec
| ALTER TABLE lst ADD PARTITION (PARTITION p2 VALUES IN (-1))
< error
| 1517 HY000 Duplicate partition name p2
> exec
| ALTER TABLE lst ADD PARTITION (PARTITION P0 VALUES IN (9))
< error
| 1517 HY000 Duplicate partition name P0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_my_(n_int)_ENGINE=MyISAM;_ALTER_TABLE_my_ADD_FULLTEXT_(n) default#1
> exec
| CREATE TABLE my (n int) ENGINE=MyISAM
< ok 0 0
> exec
| ALTER TABLE my ADD FULLTEXT (n)
< error
| 1283 HY000 Column 'n' cannot be part of FULLTEXT index
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_nk_(id_int_PRIMARY_KEY,_a_int,_d_int,_KEY_idx_d_(d),_KEY_a_(d,_a));_ALTER_TABLE_nk_ADD_FOREIGN_KEY_(a)_REFERENCES_nk;_ALTER_TABLE_nk_ADD_FOREIGN_KEY_IF_NOT_EXISTS_(a)_REFERENCES_nk;_ALTER_TABLE_nk_ADD_z_INT_REFERENCES_nk;_ALTER_TABLE_nk_ADD_z_INT_REFERENCES_nk_(z);_ALTER_TABLE_nk_ADD_FOREIGN_KEY_(d)_REFERENCES_nk;_ALTER_TABLE_nk_ADD_FOREIGN_KEY_(a)_REFERENCES_nk_(id);_ALTER_TABLE_nk_ADD_z_INT_REFERENCES_nk_(id);_ALTER_TABLE_nk_ADD_z_INT,_ADD_KEY_(z),_ADD_FOREIGN_KEY_(a)_REFERENCES_nk_(z) default#1
> exec
| CREATE TABLE nk (id int PRIMARY KEY, a int, d int, KEY idx_d (d), KEY a (d, a))
< ok 0 0
> exec
| ALTER TABLE nk ADD FOREIGN KEY (a) REFERENCES nk
< error
| 1005 HY000 Can't create table `test`.`nk` (errno: 150 "Foreign key constraint is incorrectly formed")
> exec
| ALTER TABLE nk ADD FOREIGN KEY IF NOT EXISTS (a) REFERENCES nk
< error
| 1005 HY000 Can't create table `test`.`nk` (errno: 150 "Foreign key constraint is incorrectly formed")
> exec
| ALTER TABLE nk ADD z INT REFERENCES nk
< error
| 1005 HY000 Can't create table `test`.`nk` (errno: 150 "Foreign key constraint is incorrectly formed")
> exec
| ALTER TABLE nk ADD z INT REFERENCES nk (z)
< error
| 1005 HY000 Can't create table `test`.`nk` (errno: 150 "Foreign key constraint is incorrectly formed")
> exec
| ALTER TABLE nk ADD FOREIGN KEY (d) REFERENCES nk
< ok 0 0
> exec
| ALTER TABLE nk ADD FOREIGN KEY (a) REFERENCES nk (id)
< ok 0 0
> exec
| ALTER TABLE nk ADD z INT REFERENCES nk (id)
< ok 0 0
> exec
| ALTER TABLE nk ADD z INT, ADD KEY (z), ADD FOREIGN KEY (a) REFERENCES nk (z)
< error
| 1060 42S21 Duplicate column name 'z'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_nk_(id_int_PRIMARY_KEY,_a_int,_d_int,_KEY_idx_d_(d),_KEY_a_(d,_a));_ALTER_TABLE_nk_ADD_KEY_(a);_ALTER_TABLE_nk_ADD_FOREIGN_KEY_(a)_REFERENCES_nk default#1
> exec
| CREATE TABLE nk (id int PRIMARY KEY, a int, d int, KEY idx_d (d), KEY a (d, a))
< ok 0 0
> exec
| ALTER TABLE nk ADD KEY (a)
< ok 0 0
> exec
| ALTER TABLE nk ADD FOREIGN KEY (a) REFERENCES nk
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_np_(id_INT)_PARTITION_BY_HASH_(id)_PARTITIONS_2;_ALTER_TABLE_np_COALESCE_PARTITION_1 default#1
> exec
| CREATE TABLE np (id INT) PARTITION BY HASH (id) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE np COALESCE PARTITION 1
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_nt_(a_INT,_FULLTEXT_(a));_CREATE_TABLE_ai_(a_INT_AUTO_INCREMENT,_b_INT,_KEY_(b));_CREATE_VIEW_vw_AS_SELECT_a_FROM_nosuch;_CREATE_VIEW_vw_AS_SELECT_*;_CREATE_VIEW_vw_AS_SELECT_a_FROM_DUAL;_CREATE_VIEW_vw_AS_SELECT_ROW(1,_2);_CREATE_VIEW_vw_AS_WITH_c_AS_(SELECT_1_AS_x)_SELECT_x_FROM_c default#1
> exec
| CREATE TABLE nt (a INT, FULLTEXT (a))
< error
| 1283 HY000 Column 'a' cannot be part of FULLTEXT index
> exec
| CREATE TABLE ai (a INT AUTO_INCREMENT, b INT, KEY (b))
< error
| 1075 42000 Incorrect table definition; there can be only one auto column and it must be defined as a key
> exec
| CREATE VIEW vw AS SELECT a FROM nosuch
< error
| 1146 42S02 Table 'test.nosuch' doesn't exist
> exec
| CREATE VIEW vw AS SELECT *
< error
| 1096 HY000 No tables used
> exec
| CREATE VIEW vw AS SELECT a FROM DUAL
< error
| 1054 42S22 Unknown column 'a' in 'SELECT'
> exec
| CREATE VIEW vw AS SELECT ROW(1, 2)
< error
| 1241 21000 Operand should contain 1 column(s)
> exec
| CREATE VIEW vw AS WITH c AS (SELECT 1 AS x) SELECT x FROM c
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_nt_(q_INT);_CREATE_VIEW_vw_AS_SELECT_q_FROM_nt default#1
> exec
| CREATE TABLE nt (q INT)
< ok 0 0
> exec
| CREATE VIEW vw AS SELECT q FROM nt
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE);_CREATE_TABLE_t_(x_INT,_FOREIGN_KEY_(x)_REFERENCES_p_(a));_ALTER_TABLE_p_CHANGE_a_b_BIGINT_NOT_NULL default#1
> exec
| CREATE TABLE p (a INT PRIMARY KEY, b VARCHAR(10) UNIQUE)
< ok 0 0
> exec
| CREATE TABLE t (x INT, FOREIGN KEY (x) REFERENCES p (a))
< ok 0 0
> exec
| ALTER TABLE p CHANGE a b BIGINT NOT NULL
< error
| 1060 42S21 Duplicate column name 'b'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `x` int(11) DEFAULT NULL,
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `p` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE);_CREATE_TABLE_t_(x_INT,_FOREIGN_KEY_(x)_REFERENCES_p_(a));_ALTER_TABLE_p_CHANGE_a_b_INT_NOT_NULL,_CHANGE_b_a_VARCHAR(10) default#1
> exec
| CREATE TABLE p (a INT PRIMARY KEY, b VARCHAR(10) UNIQUE)
< ok 0 0
> exec
| CREATE TABLE t (x INT, FOREIGN KEY (x) REFERENCES p (a))
< ok 0 0
> exec
| ALTER TABLE p CHANGE a b INT NOT NULL, CHANGE b a VARCHAR(10)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `x` int(11) DEFAULT NULL,
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `p` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE);_CREATE_TABLE_t_(x_INT,_FOREIGN_KEY_(x)_REFERENCES_p_(a));_ALTER_TABLE_p_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a;_ALTER_TABLE_t_MODIFY_x_INT_NOT_NULL default#1
> exec
| CREATE TABLE p (a INT PRIMARY KEY, b VARCHAR(10) UNIQUE)
< ok 0 0
> exec
| CREATE TABLE t (x INT, FOREIGN KEY (x) REFERENCES p (a))
< ok 0 0
> exec
| ALTER TABLE p RENAME COLUMN a TO b, RENAME COLUMN b TO a
< ok 0 0
> exec
| ALTER TABLE t MODIFY x INT NOT NULL
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `x` int(11) NOT NULL,
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `p` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE);_CREATE_TABLE_t_(x_INT,_FOREIGN_KEY_(x)_REFERENCES_p_(a));_ALTER_TABLE_p_RENAME_COLUMN_a_TO_c,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE p (a INT PRIMARY KEY, b VARCHAR(10) UNIQUE)
< ok 0 0
> exec
| CREATE TABLE t (x INT, FOREIGN KEY (x) REFERENCES p (a))
< ok 0 0
> exec
| ALTER TABLE p RENAME COLUMN a TO c, RENAME COLUMN b TO a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `x` int(11) DEFAULT NULL,
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `p` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_g_(id_INT_PRIMARY_KEY,_CONSTRAINT_g_ibfk_1_CHECK_(id_>_0),_CONSTRAINT_g_chk_1_FOREIGN_KEY_(id)_REFERENCES_p_(id));_RENAME_TABLE_g_TO_t default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE g (id INT PRIMARY KEY, CONSTRAINT g_ibfk_1 CHECK (id > 0), CONSTRAINT g_chk_1 FOREIGN KEY (id) REFERENCES p (id))
< ok 0 0
> exec
| RENAME TABLE g TO t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   PRIMARY KEY (`id`),
|   CONSTRAINT `g_chk_1` FOREIGN KEY (`id`) REFERENCES `p` (`id`),
|   CONSTRAINT `g_ibfk_1` CHECK (`id` > 0)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_g_(id_INT_PRIMARY_KEY,_a_INT,_CHECK_(a_>_0),_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_g_RENAME_TO_t default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE g (id INT PRIMARY KEY, a INT, CHECK (a > 0), FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE g RENAME TO t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `a` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `CONSTRAINT_1` CHECK (`a` > 0)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_g_(id_INT_PRIMARY_KEY,_a_INT,_CHECK_(a_>_0),_FOREIGN_KEY_(a)_REFERENCES_p_(id));_RENAME_TABLE_g_TO_t default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE g (id INT PRIMARY KEY, a INT, CHECK (a > 0), FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| RENAME TABLE g TO t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `a` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `CONSTRAINT_1` CHECK (`a` > 0)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_g_(id_INT_PRIMARY_KEY,_a_INT,_CONSTRAINT_g_ibfk_x_FOREIGN_KEY_(a)_REFERENCES_p_(id));_RENAME_TABLE_g_TO_t default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE g (id INT PRIMARY KEY, a INT, CONSTRAINT g_ibfk_x FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| RENAME TABLE g TO t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `g_ibfk_x` (`a`),
|   CONSTRAINT `t_ibfk_x` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id))_ENGINE_=_MyISAM;_ALTER_TABLE_t_DROP_FOREIGN_KEY_f;_ALTER_TABLE_t_DROP_FOREIGN_KEY_nosuch default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id)) ENGINE = MyISAM
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY f
< error
| 1091 42000 Can't DROP FOREIGN KEY `f`; check that it exists
> exec
| ALTER TABLE t DROP FOREIGN KEY nosuch
< error
| 1091 42000 Can't DROP FOREIGN KEY `nosuch`; check that it exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `f` (`a`)
| ) ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_SET_foreign_key_checks_=_0;_ALTER_TABLE_p_CHANGE_id_z_BIGINT default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE p CHANGE id z BIGINT
< error
| 1846 0A000 ALGORITHM=COPY is not supported. Reason: Columns participating in a foreign key are renamed. Try ALGORITHM=INPLACE
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_SET_foreign_key_checks_=_0;_ALTER_TABLE_p_DROP_COLUMN_id,_ADD_COLUMN_z_INT default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE p DROP COLUMN id, ADD COLUMN z INT
< error
| 1829 HY000 Cannot drop column 'id': needed in a foreign key constraint 'f' of table `test`.`t`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_SET_foreign_key_checks_=_0;_ALTER_TABLE_p_MODIFY_id_BIGINT default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE p MODIFY id BIGINT
< error
| 1833 HY000 Cannot change column 'id': used in a foreign key constraint 'f' of table 'test.t'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_SET_foreign_key_checks_=_0;_ALTER_TABLE_t_MODIFY_a_BIGINT default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE t MODIFY a BIGINT
< error
| 1832 HY000 Cannot change column 'a': used in a foreign key constraint 'f'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id)_ON_DELETE_SET_NULL);_SET_foreign_key_checks_=_0;_ALTER_TABLE_t_MODIFY_a_INT_NOT_NULL default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id) ON DELETE SET NULL)
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT NOT NULL
< error
| 1830 HY000 Column 'a' cannot be NOT NULL: needed in a foreign key constraint 'f' SET NULL
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`) ON DELETE SET NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_KEY_k_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id),_DROP_FOREIGN_KEY_f default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY k (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id), DROP FOREIGN KEY f
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 121 "Duplicate key on write or update")
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `k` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id),_ADD_CONSTRAINT_F_FOREIGN_KEY_(b)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id),_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id), ADD CONSTRAINT F FOREIGN KEY (b) REFERENCES p (id)
< error
| 1061 42000 Duplicate key name 'F'
> exec
| ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id), ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id)
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT,_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_FOREIGN_KEY_t_ibfk_1,_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id),_DROP_FOREIGN_KEY_t_ibfk_2;_ALTER_TABLE_t_DROP_FOREIGN_KEY_t_ibfk_3,_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id),_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id);_ALTER_TABLE_t_DROP_FOREIGN_KEY_t_ibfk_4,_DROP_FOREIGN_KEY_t_ibfk_5,_ADD_COLUMN_c_INT_REFERENCES_p_(id) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT, FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY t_ibfk_1, ADD FOREIGN KEY (a) REFERENCES p (id)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id), DROP FOREIGN KEY t_ibfk_2
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY t_ibfk_3, ADD FOREIGN KEY (a) REFERENCES p (id), ADD FOREIGN KEY (b) REFERENCES p (id)
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY t_ibfk_4, DROP FOREIGN KEY t_ibfk_5, ADD COLUMN c INT REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   KEY `b` (`b`),
|   KEY `c` (`c`),
|   CONSTRAINT `t_ibfk_6` FOREIGN KEY (`c`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT,_KEY_k_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_FOREIGN_KEY_f,_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id);_ALTER_TABLE_t_DROP_CONSTRAINT_f,_ADD_CONSTRAINT_F_FOREIGN_KEY_(b)_REFERENCES_p_(id);_ALTER_TABLE_t_DROP_FOREIGN_KEY_f,_ADD_COLUMN_c_INT_CONSTRAINT_f_REFERENCES_p_(id);_ALTER_TABLE_t_DROP_FOREIGN_KEY_f,_ADD_CONSTRAINT_g_FOREIGN_KEY_(a)_REFERENCES_p_(id) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT, KEY k (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY f, ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id)
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 121 "Duplicate key on write or update")
> exec
| ALTER TABLE t DROP CONSTRAINT f, ADD CONSTRAINT F FOREIGN KEY (b) REFERENCES p (id)
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 121 "Duplicate key on write or update")
> exec
| ALTER TABLE t DROP FOREIGN KEY f, ADD COLUMN c INT CONSTRAINT f REFERENCES p (id)
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 121 "Duplicate key on write or update")
> exec
| ALTER TABLE t DROP FOREIGN KEY f, ADD CONSTRAINT g FOREIGN KEY (a) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   KEY `k` (`a`),
|   CONSTRAINT `g` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_COLUMN_a_INT,_DROP_COLUMN_a default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a
< error
| 1828 HY000 Cannot drop column 'a': needed in a foreign key constraint 'test/f'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_FOREIGN_KEY_g_(b)_REFERENCES_p;_ALTER_TABLE_t_ADD_CONSTRAINT_h_FOREIGN_KEY_g_(b)_REFERENCES_p;_CREATE_TABLE_u_(a_INT,_FOREIGN_KEY_g_(a)_REFERENCES_p) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY g (b) REFERENCES p
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> exec
| ALTER TABLE t ADD CONSTRAINT h FOREIGN KEY g (b) REFERENCES p
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> exec
| CREATE TABLE u (a INT, FOREIGN KEY g (a) REFERENCES p)
< error
| 1005 HY000 Can't create table `test`.`u` (errno: 150 "Foreign key constraint is incorrectly formed")
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_COLUMN_a default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 1553 HY000 Cannot drop index 'f': needed in a foreign key constraint
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_FOREIGN_KEY_f;_CREATE_INDEX_f_ON_t_(a) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY f
< ok 0 0
> exec
| CREATE INDEX f ON t (a)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_FOREIGN_KEY_f;_CREATE_INDEX_g_ON_t_(a,_b) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY f
< ok 0 0
> exec
| CREATE INDEX g ON t (a, b)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `g` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_INDEX_f,_MODIFY_COLUMN_a_INT_UNIQUE default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP INDEX f, MODIFY COLUMN a INT UNIQUE
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`b`),
|   CONSTRAINT `f` FOREIGN KEY (`b`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_RENAME_INDEX_f_TO_g;_CREATE_INDEX_g_ON_t_(a) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t RENAME INDEX f TO g
< ok 0 0
> exec
| CREATE INDEX g ON t (a)
< error
| 1061 42000 Duplicate key name 'g'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `g` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_INDEX_f_ON_t_(a) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| CREATE INDEX f ON t (a)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_TEMPORARY_TABLE_p_(id_INT,_z_INT);_ALTER_TABLE_p_DROP_COLUMN_id;_TRUNCATE_TABLE_p;_DROP_TABLE_p default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| CREATE TEMPORARY TABLE p (id INT, z INT)
< ok 0 0
> exec
| ALTER TABLE p DROP COLUMN id
< ok 0 0
> exec
| TRUNCATE TABLE p
< ok 0 0
> exec
| DROP TABLE p
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_TEMPORARY_TABLE_p_(id_INT_PRIMARY_KEY);_ALTER_TABLE_p_DROP_PRIMARY_KEY;_ALTER_TABLE_p_RENAME_TO_q,_RENAME_COLUMN_id_TO_i2 default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| CREATE TEMPORARY TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| ALTER TABLE p DROP PRIMARY KEY
< ok 0 0
> exec
| ALTER TABLE p RENAME TO q, RENAME COLUMN id TO i2
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_TEMPORARY_TABLE_p_(id_INT_PRIMARY_KEY);_ALTER_TABLE_p_MODIFY_id_TEXT,_DROP_PRIMARY_KEY default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| CREATE TEMPORARY TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| ALTER TABLE p MODIFY id TEXT, DROP PRIMARY KEY
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_TEMPORARY_TABLE_p_(id_TEXT);_ALTER_TABLE_t_MODIFY_a_INT_NOT_NULL default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| CREATE TEMPORARY TABLE p (id TEXT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT NOT NULL
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_DROP_TABLE_p default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| DROP TABLE p
< error
| 1451 23000 Cannot delete or update a parent row: a foreign key constraint fails
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_SET_foreign_key_checks_=_0;_ALTER_TABLE_t_DROP_COLUMN_a default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 1828 HY000 Cannot drop column 'a': needed in a foreign key constraint 'test/f'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TEMPORARY_TABLE_p_(id_TEXT);_CREATE_TABLE_t_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_p_(id)) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE p (id TEXT)
< ok 0 0
> exec
| CREATE TABLE t (a INT, FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TEMPORARY_TABLE_t_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_p_(id)) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (a INT, FOREIGN KEY (a) REFERENCES p (id))
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT);_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_p_DROP_COLUMN_id default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE p DROP COLUMN id
< error
| 1829 HY000 Cannot drop column 'id': needed in a foreign key constraint 'f' of table `test`.`t`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT);_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_CHANGE_a_b_BIGINT default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t CHANGE a b BIGINT
< error
| 1846 0A000 ALGORITHM=COPY is not supported. Reason: Columns participating in a foreign key are renamed. Try ALGORITHM=INPLACE
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT);_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_SET_foreign_key_checks_=_0;_ALTER_TABLE_p_ENGINE_=_MyISAM default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE p ENGINE = MyISAM
< error
| 1217 23000 Cannot delete or update a parent row: a foreign key constraint fails
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT);_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_SET_foreign_key_checks_=_0;_ALTER_TABLE_t_ENGINE_=_MyISAM default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE t ENGINE = MyISAM
< error
| 1217 23000 Cannot delete or update a parent row: a foreign key constraint fails
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT);_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_SET_foreign_key_checks_=_0;_DROP_TABLE_p default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT)
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| DROP TABLE p
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_COLUMN_a,_ADD_COLUMN_a_INT,_MODIFY_b_BIGINT default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, ADD COLUMN a INT, MODIFY b BIGINT
< error
| 1828 HY000 Cannot drop column 'a': needed in a foreign key constraint 'f'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_COLUMN_a,_DROP_COLUMN_id default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, DROP COLUMN id
< error
| 1828 HY000 Cannot drop column 'a': needed in a foreign key constraint 'f'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_COLUMN_a,_MODIFY_b_BIGINT default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, MODIFY b BIGINT
< error
| 1828 HY000 Cannot drop column 'a': needed in a foreign key constraint 'f'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT,_KEY_(x));_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(x));_ALTER_TABLE_p_DROP_COLUMN_x default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT, KEY (x))
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (x))
< ok 0 0
> exec
| ALTER TABLE p DROP COLUMN x
< error
| 1553 HY000 Cannot drop index 'x': needed in a foreign key constraint
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`x`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT,_KEY_(x));_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(x));_ALTER_TABLE_p_DROP_COLUMN_x,_ALGORITHM_=_COPY default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT, KEY (x))
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (x))
< ok 0 0
> exec
| ALTER TABLE p DROP COLUMN x, ALGORITHM = COPY
< error
| 1829 HY000 Cannot drop column 'x': needed in a foreign key constraint 'f' of table `test`.`t`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`x`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_x_INT_NOT_NULL,_y_INT,_UNIQUE_KEY_(x));_CREATE_TABLE_t_(a_INT,_KEY_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_p_DROP_COLUMN_id default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, x INT NOT NULL, y INT, UNIQUE KEY (x))
< ok 0 0
> exec
| CREATE TABLE t (a INT, KEY (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE p DROP COLUMN id
< error
| 1829 HY000 Cannot drop column 'id': needed in a foreign key constraint 'test/f' of table `test`.`t`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_pa_(id_int_PRIMARY_KEY,_x_int)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10));_ALTER_TABLE_pa_DROP_COLUMN_IF_EXISTS_id default#1
> exec
| CREATE TABLE pa (id int PRIMARY KEY, x int) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10))
< ok 0 0
> exec
| ALTER TABLE pa DROP COLUMN IF EXISTS id
< error
| 1054 42S22 Unknown column 'id' in 'PARTITION BY'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(b_INT_PRIMARY_KEY);_CREATE_TABLE_a_(b_INT_PRIMARY_KEY,_a_INT,_d_INT,_KEY_idx_d_(d),_CONSTRAINT_a_FOREIGN_KEY_(a)_REFERENCES_parent_(b),_CONSTRAINT_chk_d_CHECK_(d_>_0));_ALTER_TABLE_a_ADD_CONSTRAINT_idx_d_FOREIGN_KEY_(a)_REFERENCES_parent_(b) default#1
> exec
| CREATE TABLE parent (b INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE a (b INT PRIMARY KEY, a INT, d INT, KEY idx_d (d), CONSTRAINT a FOREIGN KEY (a) REFERENCES parent (b), CONSTRAINT chk_d CHECK (d > 0))
< ok 0 0
> exec
| ALTER TABLE a ADD CONSTRAINT idx_d FOREIGN KEY (a) REFERENCES parent (b)
< error
| 1061 42000 Duplicate key name 'idx_d'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_ALTER_TABLE_parent_ADD_COLUMN_x_INT;_DROP_TABLE_parent default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| ALTER TABLE parent ADD COLUMN x INT
< ok 0 0
> exec
| DROP TABLE parent
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_ALTER_TABLE_parent_MODIFY_email_VARCHAR(200);_ALTER_TABLE_parent_CHANGE_id_id2_BIGINT;_DROP_TABLE_parent;_DROP_TABLE_IF_EXISTS_parent,_nosuch;_TRUNCATE_TABLE_parent;_ALTER_TABLE_parent_ENGINE_=_MyISAM;_ALTER_TABLE_parent_ENGINE_=_Aria;_ALTER_TABLE_parent_MODIFY_id_BIGINT;_ALTER_TABLE_parent_DROP_COLUMN_id;_ALTER_TABLE_parent_RENAME_COLUMN_id_TO_id2;_ALTER_TABLE_parent_CHANGE_id_id_BIGINT;_ALTER_TABLE_parent_MODIFY_id_SMALLINT;_ALTER_TABLE_parent_MODIFY_id_INT(5) default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| ALTER TABLE parent MODIFY email VARCHAR(200)
< ok 0 0
> exec
| ALTER TABLE parent CHANGE id id2 BIGINT
< ok 0 0
> exec
| DROP TABLE parent
< ok 0 0
> exec
| DROP TABLE IF EXISTS parent, nosuch
< ok 0 0
> exec
| TRUNCATE TABLE parent
< error
| 1146 42S02 Table 'test.parent' doesn't exist
> exec
| ALTER TABLE parent ENGINE = MyISAM
< error
| 1146 42S02 Table 'test.parent' doesn't exist
> exec
| ALTER TABLE parent ENGINE = Aria
< error
| 1146 42S02 Table 'test.parent' doesn't exist
> exec
| ALTER TABLE parent MODIFY id BIGINT
< error
| 1146 42S02 Table 'test.parent' doesn't exist
> exec
| ALTER TABLE parent DROP COLUMN id
< error
| 1146 42S02 Table 'test.parent' doesn't exist
> exec
| ALTER TABLE parent RENAME COLUMN id TO id2
< error
| 1146 42S02 Table 'test.parent' doesn't exist
> exec
| ALTER TABLE parent CHANGE id id BIGINT
< error
| 1146 42S02 Table 'test.parent' doesn't exist
> exec
| ALTER TABLE parent MODIFY id SMALLINT
< error
| 1146 42S02 Table 'test.parent' doesn't exist
> exec
| ALTER TABLE parent MODIFY id INT(5)
< error
| 1146 42S02 Table 'test.parent' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_child_(id_int_PRIMARY_KEY,_pid_int,_KEY_fk_pid(pid),_CONSTRAINT_fk_pid_FOREIGN_KEY_(pid)_REFERENCES_parent(id));_ALTER_TABLE_child_ADD_CONSTRAINT_f2_FOREIGN_KEY_(id)_REFERENCES_parent_(id),_ALGORITHM_=_INPLACE;_ALTER_TABLE_child_ADD_CONSTRAINT_f2_FOREIGN_KEY_(id)_REFERENCES_parent_(id),_ALGORITHM_=_INSTANT;_ALTER_TABLE_child_DROP_FOREIGN_KEY_fk_pid,_ALGORITHM_=_INSTANT;_ALTER_TABLE_child_ADD_CONSTRAINT_f2_FOREIGN_KEY_(id)_REFERENCES_parent_(id),_ALGORITHM_=_NOCOPY default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE child (id int PRIMARY KEY, pid int, KEY fk_pid(pid), CONSTRAINT fk_pid FOREIGN KEY (pid) REFERENCES parent(id))
< ok 0 0
> exec
| ALTER TABLE child ADD CONSTRAINT f2 FOREIGN KEY (id) REFERENCES parent (id), ALGORITHM = INPLACE
< error
| 1846 0A000 ALGORITHM=INPLACE is not supported. Reason: Adding foreign keys needs foreign_key_checks=OFF. Try ALGORITHM=COPY
> exec
| ALTER TABLE child ADD CONSTRAINT f2 FOREIGN KEY (id) REFERENCES parent (id), ALGORITHM = INSTANT
< error
| 1846 0A000 ALGORITHM=INSTANT is not supported. Reason: Adding foreign keys needs foreign_key_checks=OFF. Try ALGORITHM=COPY
> exec
| ALTER TABLE child DROP FOREIGN KEY fk_pid, ALGORITHM = INSTANT
< ok 0 0
> exec
| ALTER TABLE child ADD CONSTRAINT f2 FOREIGN KEY (id) REFERENCES parent (id), ALGORITHM = NOCOPY
< error
| 1846 0A000 ALGORITHM=NOCOPY is not supported. Reason: Adding foreign keys needs foreign_key_checks=OFF. Try ALGORITHM=COPY
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_child_(id_int_PRIMARY_KEY,_pid_int,_KEY_fk_pid(pid),_CONSTRAINT_fk_pid_FOREIGN_KEY_(pid)_REFERENCES_parent(id));_ALTER_TABLE_child_ADD_CONSTRAINT_fk_pid_CHECK_(id_>_0);_ALTER_TABLE_child_ADD_CONSTRAINT_IF_NOT_EXISTS_fk_pid_CHECK_(id_>_0);_ALTER_TABLE_child_DROP_CONSTRAINT_fk_pid;_ALTER_TABLE_child_ADD_CONSTRAINT_fk_pid_UNIQUE_(id) default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE child (id int PRIMARY KEY, pid int, KEY fk_pid(pid), CONSTRAINT fk_pid FOREIGN KEY (pid) REFERENCES parent(id))
< ok 0 0
> exec
| ALTER TABLE child ADD CONSTRAINT fk_pid CHECK (id > 0)
< error
| 1826 HY000 Duplicate CHECK constraint name 'fk_pid'
> exec
| ALTER TABLE child ADD CONSTRAINT IF NOT EXISTS fk_pid CHECK (id > 0)
< error
| 1826 HY000 Duplicate CHECK constraint name 'fk_pid'
> exec
| ALTER TABLE child DROP CONSTRAINT fk_pid
< ok 0 0
> exec
| ALTER TABLE child ADD CONSTRAINT fk_pid UNIQUE (id)
< error
| 1061 42000 Duplicate key name 'fk_pid'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_child_(id_int_PRIMARY_KEY,_pid_int,_KEY_fk_pid(pid),_CONSTRAINT_fk_pid_FOREIGN_KEY_(pid)_REFERENCES_parent(id));_ALTER_TABLE_child_DROP_FOREIGN_KEY_fk_pid;_DROP_TABLE_parent default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE child (id int PRIMARY KEY, pid int, KEY fk_pid(pid), CONSTRAINT fk_pid FOREIGN KEY (pid) REFERENCES parent(id))
< ok 0 0
> exec
| ALTER TABLE child DROP FOREIGN KEY fk_pid
< ok 0 0
> exec
| DROP TABLE parent
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_child_(id_int_PRIMARY_KEY,_pid_int,_KEY_fk_pid(pid),_CONSTRAINT_fk_pid_FOREIGN_KEY_(pid)_REFERENCES_parent(id));_ALTER_TABLE_child_MODIFY_pid_INT_NOT_NULL_DEFAULT_1;_ALTER_TABLE_child_CHANGE_pid_pid2_INT;_ALTER_TABLE_child_CHANGE_pid_pid2_BIGINT;_ALTER_TABLE_child_ENGINE_=_MyISAM,_COMMENT_'x';_ALTER_TABLE_child_ENGINE_=_InnoDB;_DROP_TABLE_child,_parent;_TRUNCATE_TABLE_child;_ALTER_TABLE_child_ENGINE_=_MyISAM;_ALTER_TABLE_child_ENGINE_=_MEMORY;_ALTER_TABLE_child_ENGINE_=_INNOBASE;_ALTER_TABLE_child_MODIFY_pid_VARCHAR(10);_ALTER_TABLE_child_MODIFY_pid_BIGINT;_ALTER_TABLE_child_DROP_FOREIGN_KEY_fk_pid,_MODIFY_pid_BIGINT;_ALTER_TABLE_child_DROP_COLUMN_pid;_ALTER_TABLE_child_MODIFY_pid_INT_NOT_NULL;_ALTER_TABLE_child_MODIFY_pid_MEDIUMINT default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE child (id int PRIMARY KEY, pid int, KEY fk_pid(pid), CONSTRAINT fk_pid FOREIGN KEY (pid) REFERENCES parent(id))
< ok 0 0
> exec
| ALTER TABLE child MODIFY pid INT NOT NULL DEFAULT 1
< ok 0 0
> exec
| ALTER TABLE child CHANGE pid pid2 INT
< ok 0 0
> exec
| ALTER TABLE child CHANGE pid pid2 BIGINT
< error
| 1054 42S22 Unknown column 'pid' in 'child'
> exec
| ALTER TABLE child ENGINE = MyISAM, COMMENT 'x'
< error
| 1217 23000 Cannot delete or update a parent row: a foreign key constraint fails
> exec
| ALTER TABLE child ENGINE = InnoDB
< ok 0 0
> exec
| DROP TABLE child, parent
< ok 0 0
> exec
| TRUNCATE TABLE child
< error
| 1146 42S02 Table 'test.child' doesn't exist
> exec
| ALTER TABLE child ENGINE = MyISAM
< error
| 1146 42S02 Table 'test.child' doesn't exist
> exec
| ALTER TABLE child ENGINE = MEMORY
< error
| 1146 42S02 Table 'test.child' doesn't exist
> exec
| ALTER TABLE child ENGINE = INNOBASE
< error
| 1146 42S02 Table 'test.child' doesn't exist
> exec
| ALTER TABLE child MODIFY pid VARCHAR(10)
< error
| 1146 42S02 Table 'test.child' doesn't exist
> exec
| ALTER TABLE child MODIFY pid BIGINT
< error
| 1146 42S02 Table 'test.child' doesn't exist
> exec
| ALTER TABLE child DROP FOREIGN KEY fk_pid, MODIFY pid BIGINT
< error
| 1146 42S02 Table 'test.child' doesn't exist
> exec
| ALTER TABLE child DROP COLUMN pid
< error
| 1146 42S02 Table 'test.child' doesn't exist
> exec
| ALTER TABLE child MODIFY pid INT NOT NULL
< error
| 1146 42S02 Table 'test.child' doesn't exist
> exec
| ALTER TABLE child MODIFY pid MEDIUMINT
< error
| 1146 42S02 Table 'test.child' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_child_(id_int_PRIMARY_KEY,_pid_int,_KEY_fk_pid(pid),_CONSTRAINT_fk_pid_FOREIGN_KEY_(pid)_REFERENCES_parent(id));_ALTER_TABLE_child_RENAME_COLUMN_pid_TO_old_pid;_ALTER_TABLE_child_ADD_COLUMN_pid_INT;_ALTER_TABLE_child_MODIFY_pid_BIGINT default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE child (id int PRIMARY KEY, pid int, KEY fk_pid(pid), CONSTRAINT fk_pid FOREIGN KEY (pid) REFERENCES parent(id))
< ok 0 0
> exec
| ALTER TABLE child RENAME COLUMN pid TO old_pid
< ok 0 0
> exec
| ALTER TABLE child ADD COLUMN pid INT
< ok 0 0
> exec
| ALTER TABLE child MODIFY pid BIGINT
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_child_(id_int_PRIMARY_KEY,_pid_int,_KEY_fk_pid(pid),_CONSTRAINT_fk_pid_FOREIGN_KEY_(pid)_REFERENCES_parent(id));_SET_foreign_key_checks=0;_ALTER_TABLE_child_ADD_CONSTRAINT_f2_FOREIGN_KEY_(id)_REFERENCES_parent_(id),_ALGORITHM_=_INPLACE default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE child (id int PRIMARY KEY, pid int, KEY fk_pid(pid), CONSTRAINT fk_pid FOREIGN KEY (pid) REFERENCES parent(id))
< ok 0 0
> exec
| SET foreign_key_checks=0
< ok 0 0
> exec
| ALTER TABLE child ADD CONSTRAINT f2 FOREIGN KEY (id) REFERENCES parent (id), ALGORITHM = INPLACE
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_child_(id_int_PRIMARY_KEY,_pid_int,_KEY_fk_pid(pid),_CONSTRAINT_fk_pid_FOREIGN_KEY_(pid)_REFERENCES_parent(id));_SET_foreign_key_checks_=_0;_ALTER_TABLE_child_ENGINE_=_MyISAM default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE child (id int PRIMARY KEY, pid int, KEY fk_pid(pid), CONSTRAINT fk_pid FOREIGN KEY (pid) REFERENCES parent(id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE child ENGINE = MyISAM
< error
| 1217 23000 Cannot delete or update a parent row: a foreign key constraint fails
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_chk_(id_int_PRIMARY_KEY,_a_int,_b_int,_c_int,_CONSTRAINT_k1_CHECK_(a_>_0),_CONSTRAINT_k2_CHECK_(b_>_c));_ALTER_TABLE_chk_ADD_CONSTRAINT_k1_FOREIGN_KEY_(a)_REFERENCES_parent_(id) default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE chk (id int PRIMARY KEY, a int, b int, c int, CONSTRAINT k1 CHECK (a > 0), CONSTRAINT k2 CHECK (b > c))
< ok 0 0
> exec
| ALTER TABLE chk ADD CONSTRAINT k1 FOREIGN KEY (a) REFERENCES parent (id)
< error
| 1826 HY000 Duplicate CHECK constraint name 'k1'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_rng_(id_int_PRIMARY_KEY)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(20));_ALTER_TABLE_rng_ADD_FOREIGN_KEY_(id)_REFERENCES_parent_(id) default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE rng (id int PRIMARY KEY) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20))
< ok 0 0
> exec
| ALTER TABLE rng ADD FOREIGN KEY (id) REFERENCES parent (id)
< error
| 1506 HY000 Partitioned tables do not support FOREIGN KEY
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_rng_(id_int_PRIMARY_KEY)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(20));_SET_foreign_key_checks=0;_ALTER_TABLE_rng_ADD_FOREIGN_KEY_(id)_REFERENCES_parent_(id) default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE rng (id int PRIMARY KEY) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20))
< ok 0 0
> exec
| SET foreign_key_checks=0
< ok 0 0
> exec
| ALTER TABLE rng ADD FOREIGN KEY (id) REFERENCES parent (id)
< error
| 1506 HY000 Partitioned tables do not support FOREIGN KEY
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_x_(a_INT,_CONSTRAINT_c_CHECK_(a_>_0),_CONSTRAINT_c_FOREIGN_KEY_(a)_REFERENCES_parent_(id));_CREATE_TABLE_x_(a_INT_REFERENCES_parent_(id))_PARTITION_BY_HASH_(a) default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE x (a INT, CONSTRAINT c CHECK (a > 0), CONSTRAINT c FOREIGN KEY (a) REFERENCES parent (id))
< error
| 1826 HY000 Duplicate CHECK constraint name 'c'
> exec
| CREATE TABLE x (a INT REFERENCES parent (id)) PARTITION BY HASH (a)
< error
| 1506 HY000 Partitioned tables do not support FOREIGN KEY
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TABLE_x_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_parent_(id))_PARTITION_BY_HASH_(a);_CREATE_TABLE_x_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_parent_(id))_ENGINE=MyISAM_PARTITION_BY_HASH_(a) default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TABLE x (a INT, FOREIGN KEY (a) REFERENCES parent (id)) PARTITION BY HASH (a)
< error
| 1506 HY000 Partitioned tables do not support FOREIGN KEY
> exec
| CREATE TABLE x (a INT, FOREIGN KEY (a) REFERENCES parent (id)) ENGINE=MyISAM PARTITION BY HASH (a)
< error
| 1506 HY000 Partitioned tables do not support FOREIGN KEY
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TEMPORARY_TABLE_parent_(a_INT);_DROP_TABLE_parent default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TEMPORARY TABLE parent (a INT)
< ok 0 0
> exec
| DROP TABLE parent
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_TEMPORARY_TABLE_parent_(a_INT);_TRUNCATE_TABLE_parent default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE TEMPORARY TABLE parent (a INT)
< ok 0 0
> exec
| TRUNCATE TABLE parent
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_DROP_TEMPORARY_TABLE_IF_EXISTS_parent;_DROP_TABLE_parent default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| DROP TEMPORARY TABLE IF EXISTS parent
< ok 0 0
> exec
| DROP TABLE parent
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_SET_FOREIGN_KEY_CHECKS_=_0;_DROP_TABLE_parent;_SET_FOREIGN_KEY_CHECKS_=_1;_CREATE_TABLE_parent_(id_INT_PRIMARY_KEY);_DROP_TABLE_parent default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| SET FOREIGN_KEY_CHECKS = 0
< ok 0 0
> exec
| DROP TABLE parent
< ok 0 0
> exec
| SET FOREIGN_KEY_CHECKS = 1
< ok 0 0
> exec
| CREATE TABLE parent (id INT PRIMARY KEY)
< ok 0 0
> exec
| DROP TABLE parent
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_SET_foreign_key_checks_=_0;_ALTER_TABLE_parent_DROP_COLUMN_id default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE parent DROP COLUMN id
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_SET_foreign_key_checks_=_0;_ALTER_TABLE_parent_ENGINE_=_MyISAM default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE parent ENGINE = MyISAM
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_SET_foreign_key_checks_=_0;_ALTER_TABLE_parent_MODIFY_id_BIGINT default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE parent MODIFY id BIGINT
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_SET_foreign_key_checks_=_0;_DROP_TABLE_parent default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| DROP TABLE parent
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_SET_foreign_key_checks_=_0;_TRUNCATE_TABLE_parent default#1
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| TRUNCATE TABLE parent
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_plain_new_(id_INT);_ALTER_TABLE_plain_new_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE plain_new (id INT)
< ok 0 0
> exec
| ALTER TABLE plain_new REMOVE PARTITIONING
< error
| 1505 HY000 Partition management on a not partitioned table is not possible
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_pt_(id_int_PRIMARY_KEY,_a_int)_PARTITION_BY_HASH_(id)_PARTITIONS_2;_ALTER_TABLE_pt_DROP_PARTITION_p0;_ALTER_TABLE_pt_ANALYZE_PARTITION_ALL;_ALTER_TABLE_pt_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE pt (id int PRIMARY KEY, a int) PARTITION BY HASH (id) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE pt DROP PARTITION p0
< error
| 1512 HY000 DROP PARTITION can only be used on RANGE/LIST partitions
> exec
| ALTER TABLE pt ANALYZE PARTITION ALL
< ok 0 0
> exec
| ALTER TABLE pt REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_pt_(id_int_PRIMARY_KEY,_a_int)_PARTITION_BY_HASH_(id)_PARTITIONS_2;_ALTER_TABLE_pt_REMOVE_PARTITIONING;_ALTER_TABLE_pt_DROP_PARTITION_p1 default#1
> exec
| CREATE TABLE pt (id int PRIMARY KEY, a int) PARTITION BY HASH (id) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE pt REMOVE PARTITIONING
< ok 0 0
> exec
| ALTER TABLE pt DROP PARTITION p1
< error
| 1505 HY000 Partition management on a not partitioned table is not possible
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r1_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_r1_ADD_INDEX_i_(a),_ALGORITHM_=_DEFAULT default#1
> exec
| CREATE TABLE r1 (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE r1 ADD INDEX i (a), ALGORITHM = DEFAULT
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r1_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_r1_MODIFY_a_BIGINT,_ALGORITHM_=_INSTANT,_ALGORITHM_=_COPY default#1
> exec
| CREATE TABLE r1 (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE r1 MODIFY a BIGINT, ALGORITHM = INSTANT, ALGORITHM = COPY
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r1_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_r1_MODIFY_a_INT,_ALGORITHM_=_INSTANT,_ALGORITHM_=_INPLACE default#1
> exec
| CREATE TABLE r1 (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE r1 MODIFY a INT, ALGORITHM = INSTANT, ALGORITHM = INPLACE
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r1_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_r1_MODIFY_a_INT_NULL,_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE r1 (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE r1 MODIFY a INT NULL, ALGORITHM = INSTANT
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r1_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_r1_DROP_INDEX_i,_ADD_INDEX_i_(a),_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE r1 (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE r1 DROP INDEX i, ADD INDEX i (a), ALGORITHM = INSTANT
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(a_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_INDEX_i_(c),_ADD_COLUMN_c_INT;_ALTER_TABLE_t_ADD_CHECK_(d_>_0),_ADD_COLUMN_d_INT;_ALTER_TABLE_t_ADD_FOREIGN_KEY_(e)_REFERENCES_r_(a),_ADD_COLUMN_e_INT;_ALTER_TABLE_t_ADD_PRIMARY_KEY_(f),_ADD_COLUMN_f_INT;_ALTER_TABLE_t_ADD_UNIQUE_(g),_ADD_COLUMN_g_INT_UNIQUE;_ALTER_TABLE_t_ADD_INDEX_j_(z),_RENAME_COLUMN_b_TO_z;_ALTER_TABLE_t_ADD_INDEX_l_(z),_RENAME_COLUMN_z_TO_y;_ALTER_TABLE_t_ADD_INDEX_l_(z),_CHANGE_z_y_INT;_ALTER_TABLE_t_ADD_INDEX_l_(z),_DROP_COLUMN_z;_ALTER_TABLE_t_ADD_INDEX_l_(z,_a),_DROP_COLUMN_a;_ALTER_TABLE_t_ADD_INDEX_l_(z(3)),_MODIFY_z_VARCHAR(20);_ALTER_TABLE_t_ADD_INDEX_a_(z),_ADD_INDEX_(a),_ADD_COLUMN_h_INT;_ALTER_TABLE_t_ADD_INDEX_nope_(zz),_ADD_COLUMN_a_INT default#1
> exec
| CREATE TABLE r (a INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX i (c), ADD COLUMN c INT
< ok 0 0
> exec
| ALTER TABLE t ADD CHECK (d > 0), ADD COLUMN d INT
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (e) REFERENCES r (a), ADD COLUMN e INT
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY (f), ADD COLUMN f INT
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE (g), ADD COLUMN g INT UNIQUE
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX j (z), RENAME COLUMN b TO z
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX l (z), RENAME COLUMN z TO y
< error
| 1072 42000 Key column 'z' doesn't exist in table
> exec
| ALTER TABLE t ADD INDEX l (z), CHANGE z y INT
< error
| 1072 42000 Key column 'z' doesn't exist in table
> exec
| ALTER TABLE t ADD INDEX l (z), DROP COLUMN z
< error
| 1072 42000 Key column 'z' doesn't exist in table
> exec
| ALTER TABLE t ADD INDEX l (z, a), DROP COLUMN a
< error
| 1072 42000 Key column 'a' doesn't exist in table
> exec
| ALTER TABLE t ADD INDEX l (z(3)), MODIFY z VARCHAR(20)
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX a (z), ADD INDEX (a), ADD COLUMN h INT
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX nope (zz), ADD COLUMN a INT
< error
| 1060 42S21 Duplicate column name 'a'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `z` varchar(20) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   `d` int(11) DEFAULT NULL,
|   `e` int(11) DEFAULT NULL,
|   `f` int(11) NOT NULL,
|   `g` int(11) DEFAULT NULL,
|   `h` int(11) DEFAULT NULL,
|   PRIMARY KEY (`f`),
|   UNIQUE KEY `g` (`g`),
|   UNIQUE KEY `g_2` (`g`),
|   KEY `i` (`c`),
|   KEY `e` (`e`),
|   KEY `j` (`z`),
|   KEY `l` (`z`(3)),
|   KEY `a` (`z`),
|   KEY `a_2` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`e`) REFERENCES `r` (`a`),
|   CONSTRAINT `CONSTRAINT_1` CHECK (`d` > 0)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_r_(id),_CONSTRAINT_F_FOREIGN_KEY_(a)_REFERENCES_r_(id)) default#1
> exec
| CREATE TABLE r (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES r (id), CONSTRAINT F FOREIGN KEY (a) REFERENCES r (id))
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 121 "Duplicate key on write or update")
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_r_(id),_CONSTRAINT_f_FOREIGN_KEY_(b)_REFERENCES_r_(id)) default#1
> exec
| CREATE TABLE r (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES r (id), CONSTRAINT f FOREIGN KEY (b) REFERENCES r (id))
< error
| 1061 42000 Duplicate key name 'f'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_ch2_(id_int_PRIMARY_KEY,_p_int,_KEY_fk_p_(p),_KEY_k2_(p,_id),_CONSTRAINT_fk_p2_FOREIGN_KEY_(p)_REFERENCES_r_(id));_ALTER_TABLE_ch2_DROP_INDEX_fk_p default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE ch2 (id int PRIMARY KEY, p int, KEY fk_p (p), KEY k2 (p, id), CONSTRAINT fk_p2 FOREIGN KEY (p) REFERENCES r (id))
< ok 0 0
> exec
| ALTER TABLE ch2 DROP INDEX fk_p
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_ch3_(id_int_PRIMARY_KEY,_p_int,_x_int,_KEY_fk_p_(p),_KEY_k_(x,_p),_CONSTRAINT_fk_p3_FOREIGN_KEY_(p)_REFERENCES_r_(id));_ALTER_TABLE_ch3_DROP_COLUMN_x,_DROP_INDEX_fk_p default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE ch3 (id int PRIMARY KEY, p int, x int, KEY fk_p (p), KEY k (x, p), CONSTRAINT fk_p3 FOREIGN KEY (p) REFERENCES r (id))
< ok 0 0
> exec
| ALTER TABLE ch3 DROP COLUMN x, DROP INDEX fk_p
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_ch_(id_int_PRIMARY_KEY,_p_int,_CONSTRAINT_fk_p_FOREIGN_KEY_(p)_REFERENCES_r_(id));_ALTER_TABLE_ch_ADD_KEY_k2_(p,_id);_ALTER_TABLE_ch_DROP_INDEX_fk_p default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE ch (id int PRIMARY KEY, p int, CONSTRAINT fk_p FOREIGN KEY (p) REFERENCES r (id))
< ok 0 0
> exec
| ALTER TABLE ch ADD KEY k2 (p, id)
< ok 0 0
> exec
| ALTER TABLE ch DROP INDEX fk_p
< error
| 1091 42000 Can't DROP INDEX `fk_p`; check that it exists
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_ch_(id_int_PRIMARY_KEY,_p_int,_CONSTRAINT_fk_p_FOREIGN_KEY_(p)_REFERENCES_r_(id));_ALTER_TABLE_ch_DROP_INDEX_fk_p;_DROP_INDEX_fk_p_ON_ch;_ALTER_TABLE_ch_DROP_COLUMN_p;_ALTER_TABLE_ch_DROP_FOREIGN_KEY_fk_p,_DROP_INDEX_fk_p default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE ch (id int PRIMARY KEY, p int, CONSTRAINT fk_p FOREIGN KEY (p) REFERENCES r (id))
< ok 0 0
> exec
| ALTER TABLE ch DROP INDEX fk_p
< error
| 1553 HY000 Cannot drop index 'fk_p': needed in a foreign key constraint
> exec
| DROP INDEX fk_p ON ch
< error
| 1553 HY000 Cannot drop index 'fk_p': needed in a foreign key constraint
> exec
| ALTER TABLE ch DROP COLUMN p
< error
| 1553 HY000 Cannot drop index 'fk_p': needed in a foreign key constraint
> exec
| ALTER TABLE ch DROP FOREIGN KEY fk_p, DROP INDEX fk_p
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_ch_(id_int_PRIMARY_KEY,_p_int,_CONSTRAINT_fk_p_FOREIGN_KEY_(p)_REFERENCES_r_(id));_SET_foreign_key_checks_=_0;_ALTER_TABLE_ch_DROP_INDEX_fk_p default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE ch (id int PRIMARY KEY, p int, CONSTRAINT fk_p FOREIGN KEY (p) REFERENCES r (id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE ch DROP INDEX fk_p
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_fc_(id_int_PRIMARY_KEY,_a_int,_d_int,_KEY_idx_d_(d),_CONSTRAINT_a_FOREIGN_KEY_(a)_REFERENCES_r_(id));_ALTER_TABLE_fc_ADD_CONSTRAINT_idx_d_FOREIGN_KEY_(a)_REFERENCES_r_(id);_ALTER_TABLE_fc_ADD_FOREIGN_KEY_idx_d_(a)_REFERENCES_r_(id);_ALTER_TABLE_fc_ADD_CONSTRAINT_idx_d_FOREIGN_KEY_(d)_REFERENCES_r_(id);_ALTER_TABLE_fc_ADD_CONSTRAINT_zz_FOREIGN_KEY_(a)_REFERENCES_r_(id);_ALTER_TABLE_fc_ADD_CONSTRAINT_idx_d_FOREIGN_KEY_IF_NOT_EXISTS_(a)_REFERENCES_r_(id);_ALTER_TABLE_fc_ADD_FOREIGN_KEY_(a)_REFERENCES_fc;_ALTER_TABLE_fc_ADD_FOREIGN_KEY_IF_NOT_EXISTS_(a)_REFERENCES_fc_(zz) default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE fc (id int PRIMARY KEY, a int, d int, KEY idx_d (d), CONSTRAINT a FOREIGN KEY (a) REFERENCES r (id))
< ok 0 0
> exec
| ALTER TABLE fc ADD CONSTRAINT idx_d FOREIGN KEY (a) REFERENCES r (id)
< error
| 1061 42000 Duplicate key name 'idx_d'
> exec
| ALTER TABLE fc ADD FOREIGN KEY idx_d (a) REFERENCES r (id)
< error
| 1061 42000 Duplicate key name 'idx_d'
> exec
| ALTER TABLE fc ADD CONSTRAINT idx_d FOREIGN KEY (d) REFERENCES r (id)
< ok 0 0
> exec
| ALTER TABLE fc ADD CONSTRAINT zz FOREIGN KEY (a) REFERENCES r (id)
< ok 0 0
> exec
| ALTER TABLE fc ADD CONSTRAINT idx_d FOREIGN KEY IF NOT EXISTS (a) REFERENCES r (id)
< ok 0 0
> exec
| ALTER TABLE fc ADD FOREIGN KEY (a) REFERENCES fc
< ok 0 0
> exec
| ALTER TABLE fc ADD FOREIGN KEY IF NOT EXISTS (a) REFERENCES fc (zz)
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_fc_(id_int_PRIMARY_KEY,_a_int,_d_int,_KEY_idx_d_(d),_CONSTRAINT_a_FOREIGN_KEY_(a)_REFERENCES_r_(id));_ALTER_TABLE_fc_ADD_CONSTRAINT_idx_d_FOREIGN_KEY_(a,_d)_REFERENCES_r_(id) default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE fc (id int PRIMARY KEY, a int, d int, KEY idx_d (d), CONSTRAINT a FOREIGN KEY (a) REFERENCES r (id))
< ok 0 0
> exec
| ALTER TABLE fc ADD CONSTRAINT idx_d FOREIGN KEY (a, d) REFERENCES r (id)
< error
| 1239 42000 Incorrect foreign key definition for 'idx_d': Key reference and table reference don't match
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_fc_(id_int_PRIMARY_KEY,_a_int,_d_int,_KEY_idx_d_(d),_CONSTRAINT_a_FOREIGN_KEY_(a)_REFERENCES_r_(id));_ALTER_TABLE_fc_DROP_INDEX_idx_d;_ALTER_TABLE_fc_ADD_CONSTRAINT_idx_d_FOREIGN_KEY_(a)_REFERENCES_r_(id) default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE fc (id int PRIMARY KEY, a int, d int, KEY idx_d (d), CONSTRAINT a FOREIGN KEY (a) REFERENCES r (id))
< ok 0 0
> exec
| ALTER TABLE fc DROP INDEX idx_d
< ok 0 0
> exec
| ALTER TABLE fc ADD CONSTRAINT idx_d FOREIGN KEY (a) REFERENCES r (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_nokey_(a_int);_ALTER_TABLE_nokey_ADD_FOREIGN_KEY_(nosuch)_REFERENCES_r_(id) default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE nokey (a int)
< ok 0 0
> exec
| ALTER TABLE nokey ADD FOREIGN KEY (nosuch) REFERENCES r (id)
< error
| 1072 42000 Key column 'nosuch' doesn't exist in table
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_pa_(id_int_PRIMARY_KEY,_x_int)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10));_ALTER_TABLE_pa_ADD_FOREIGN_KEY_IF_NOT_EXISTS_(x)_REFERENCES_r_(id) default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE pa (id int PRIMARY KEY, x int) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10))
< ok 0 0
> exec
| ALTER TABLE pa ADD FOREIGN KEY IF NOT EXISTS (x) REFERENCES r (id)
< error
| 1506 HY000 Partitioned tables do not support FOREIGN KEY
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_pa_(id_int_PRIMARY_KEY,_x_int)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10));_ALTER_TABLE_pa_DROP_COLUMN_IF_EXISTS_zz;_ALTER_TABLE_pa_ADD_CONSTRAINT_c_FOREIGN_KEY_IF_NOT_EXISTS_(x)_REFERENCES_r_(id) default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE pa (id int PRIMARY KEY, x int) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10))
< ok 0 0
> exec
| ALTER TABLE pa DROP COLUMN IF EXISTS zz
< ok 0 0
> exec
| ALTER TABLE pa ADD CONSTRAINT c FOREIGN KEY IF NOT EXISTS (x) REFERENCES r (id)
< error
| 1506 HY000 Partitioned tables do not support FOREIGN KEY
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_KEY_i_(a),_CONSTRAINT_fk1_FOREIGN_KEY_(a)_REFERENCES_r_(id));_ALTER_SEQUENCE_IF_EXISTS_t_NOMINVALUE default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id))
< ok 0 0
> exec
| ALTER SEQUENCE IF EXISTS t NOMINVALUE
< error
| 4089 42S02 'test.t' is not a SEQUENCE
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   CONSTRAINT `fk1` FOREIGN KEY (`a`) REFERENCES `r` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_KEY_i_(a),_CONSTRAINT_fk1_FOREIGN_KEY_(a)_REFERENCES_r_(id));_ALTER_SEQUENCE_t_RESTART_1;_ALTER_TABLE_t_REMOVE_PARTITIONING;_ALTER_TABLE_t_ADD_PARTITION_(PARTITION_p2_VALUES_LESS_THAN_(200));_ALTER_TABLE_t_ANALYZE_PARTITION_ALL;_CREATE_INDEX_k_ON_t_(nosuch);_CREATE_INDEX_IF_NOT_EXISTS_k_ON_t_(nosuch);_CREATE_INDEX_IF_NOT_EXISTS_i_ON_t_(nosuch);_CREATE_INDEX_k_ON_t_(a,_a);_ALTER_TABLE_t_ADD_KEY_k_(nosuch);_ALTER_TABLE_t_ADD_KEY_k_(a,_a);_ALTER_TABLE_t_ADD_COLUMN_q_INT,_ADD_INDEX_kq_(q);_ALTER_TABLE_t_ADD_(q_INT,_KEY_kq_(q));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_a2,_ADD_INDEX_ka2_(a2);_CREATE_OR_REPLACE_TABLE_t;_CREATE_TABLE_t;_CREATE_TABLE_IF_NOT_EXISTS_t;_CREATE_VIEW_v_ok2_AS_SELECT_a_FROM_t;_CREATE_VIEW_v_ok3_AS_SELECT_(SELECT_a_FROM_t_LIMIT_1)_AS_x;_ALTER_TABLE_t_DROP_SYSTEM_VERSIONING;_ALTER_TABLE_t_DROP_PERIOD_FOR_SYSTEM_TIME;_ALTER_TABLE_t_PARTITION_BY_SYSTEM_TIME;_ALTER_TABLE_t_ADD_COLUMN_x_INT_WITH_SYSTEM_VERSIONING;_ALTER_TABLE_t_ADD_SYSTEM_VERSIONING_PARTITION_BY_SYSTEM_TIME;_ALTER_TABLE_t_DROP_other.t.a;_ALTER_TABLE_t_DROP_test.t.a;_RENAME_TABLE_t_TO_t,_t_TO_t;_ALTER_TABLE_t_ALTER_a_SET_DEFAULT_a;_ALTER_TABLE_t_ADD_COLUMN_z_INT_DEFAULT_z;_ALTER_TABLE_t_ADD_COLUMN_z_INT_AS_(z_+_1);_ALTER_TABLE_t_ADD_COLUMN_z_INT_DEFAULT_nosuch;_ALTER_TABLE_t_ADD_CHECK_(nosuch_>_0);_ALTER_TABLE_t_ADD_COLUMN_z_INT_REFERENCES_r_(id,_id);_ALTER_TABLE_t_ADD_COLUMN_z_INT_DEFAULT_(a_+_1);_ALTER_TABLE_t_ADD_(z1_INT,_z2_INT_DEFAULT_(z1_+_1));_ALTER_TABLE_t_ADD_COLUMN_z_INT,_ADD_CHECK_(z_>_0);_ALTER_TABLE_t_ADD_COLUMN_c_INT,_ADD_COLUMN_IF_NOT_EXISTS_c_INT_DEFAULT_nosuch;_ALTER_TABLE_t_ADD_COLUMN_c_INT,_ADD_COLUMN_IF_NOT_EXISTS_c_INT_DEFAULT_c;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_c,_ADD_COLUMN_IF_NOT_EXISTS_c_INT_DEFAULT_nosuch;_ALTER_TABLE_t_ADD_INDEX_k_(a),_ADD_INDEX_IF_NOT_EXISTS_k_(nosuch);_ALTER_TABLE_t_ADD_INDEX_IF_NOT_EXISTS_k_(a),_ADD_INDEX_IF_NOT_EXISTS_k_(nosuch) default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id))
< ok 0 0
> exec
| ALTER SEQUENCE t RESTART 1
< error
| 4089 42S02 'test.t' is not a SEQUENCE
> exec
| ALTER TABLE t REMOVE PARTITIONING
< error
| 1505 HY000 Partition management on a not partitioned table is not possible
> exec
| ALTER TABLE t ADD PARTITION (PARTITION p2 VALUES LESS THAN (200))
< error
| 1505 HY000 Partition management on a not partitioned table is not possible
> exec
| ALTER TABLE t ANALYZE PARTITION ALL
< error
| 1505 HY000 Partition management on a not partitioned table is not possible
> exec
| CREATE INDEX k ON t (nosuch)
< error
| 1072 42000 Key column 'nosuch' doesn't exist in table
> exec
| CREATE INDEX IF NOT EXISTS k ON t (nosuch)
< error
| 1072 42000 Key column 'nosuch' doesn't exist in table
> exec
| CREATE INDEX IF NOT EXISTS i ON t (nosuch)
< ok 0 0
> exec
| CREATE INDEX k ON t (a, a)
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| ALTER TABLE t ADD KEY k (nosuch)
< error
| 1072 42000 Key column 'nosuch' doesn't exist in table
> exec
| ALTER TABLE t ADD KEY k (a, a)
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| ALTER TABLE t ADD COLUMN q INT, ADD INDEX kq (q)
< ok 0 0
> exec
| ALTER TABLE t ADD (q INT, KEY kq (q))
< error
| 1060 42S21 Duplicate column name 'q'
> exec
| ALTER TABLE t RENAME COLUMN a TO a2, ADD INDEX ka2 (a2)
< ok 0 0
> exec
| CREATE OR REPLACE TABLE t
< error
| 1113 42000 A table must have at least 1 column
> exec
| CREATE TABLE t
< error
| 1113 42000 A table must have at least 1 column
> exec
| CREATE TABLE IF NOT EXISTS t
< error
| 1113 42000 A table must have at least 1 column
> exec
| CREATE VIEW v_ok2 AS SELECT a FROM t
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| CREATE VIEW v_ok3 AS SELECT (SELECT a FROM t LIMIT 1) AS x
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t DROP SYSTEM VERSIONING
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t DROP PERIOD FOR SYSTEM_TIME
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t PARTITION BY SYSTEM_TIME
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD COLUMN x INT WITH SYSTEM VERSIONING
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD SYSTEM VERSIONING PARTITION BY SYSTEM_TIME
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t DROP other.t.a
< error
| 1102 42000 Incorrect database name 'other'
> exec
| ALTER TABLE t DROP test.t.a
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| RENAME TABLE t TO t, t TO t
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ALTER a SET DEFAULT a
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD COLUMN z INT DEFAULT z
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD COLUMN z INT AS (z + 1)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD COLUMN z INT DEFAULT nosuch
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD CHECK (nosuch > 0)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD COLUMN z INT REFERENCES r (id, id)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD COLUMN z INT DEFAULT (a + 1)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD (z1 INT, z2 INT DEFAULT (z1 + 1))
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD COLUMN z INT, ADD CHECK (z > 0)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD COLUMN c INT, ADD COLUMN IF NOT EXISTS c INT DEFAULT nosuch
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD COLUMN c INT, ADD COLUMN IF NOT EXISTS c INT DEFAULT c
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t RENAME COLUMN a TO c, ADD COLUMN IF NOT EXISTS c INT DEFAULT nosuch
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD INDEX k (a), ADD INDEX IF NOT EXISTS k (nosuch)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> exec
| ALTER TABLE t ADD INDEX IF NOT EXISTS k (a), ADD INDEX IF NOT EXISTS k (nosuch)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_KEY_i_(a),_CONSTRAINT_fk1_FOREIGN_KEY_(a)_REFERENCES_r_(id));_ALTER_TABLE_t_ADD_COLUMN_q_INT;_CREATE_VIEW_vw_AS_SELECT_q_FROM_t default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN q INT
< ok 0 0
> exec
| CREATE VIEW vw AS SELECT q FROM t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `q` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   CONSTRAINT `fk1` FOREIGN KEY (`a`) REFERENCES `r` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_KEY_i_(a),_CONSTRAINT_fk1_FOREIGN_KEY_(a)_REFERENCES_r_(id));_ALTER_TABLE_t_PARTITION_BY_HASH_(id)_PARTITIONS_2;_ALTER_TABLE_t_COALESCE_PARTITION_1 default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id))
< ok 0 0
> exec
| ALTER TABLE t PARTITION BY HASH (id) PARTITIONS 2
< error
| 1217 23000 Cannot delete or update a parent row: a foreign key constraint fails
> exec
| ALTER TABLE t COALESCE PARTITION 1
< error
| 1505 HY000 Partition management on a not partitioned table is not possible
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   CONSTRAINT `fk1` FOREIGN KEY (`a`) REFERENCES `r` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_KEY_i_(a),_CONSTRAINT_fk1_FOREIGN_KEY_(a)_REFERENCES_r_(id));_CREATE_SEQUENCE_s;_ALTER_TABLE_t_ADD_COLUMN_s_TIMESTAMP(6)_AS_ROW_START;_ALTER_TABLE_t_ADD_COLUMN_z_INT_DEFAULT_(NEXTVAL(s)) default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id))
< ok 0 0
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN s TIMESTAMP(6) AS ROW START
< error
| 4124 HY000 Table `t` is not system-versioned
> exec
| ALTER TABLE t ADD COLUMN z INT DEFAULT (NEXTVAL(s))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT nextval(`test`.`s`),
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   CONSTRAINT `fk1` FOREIGN KEY (`a`) REFERENCES `r` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_KEY_i_(a),_CONSTRAINT_fk1_FOREIGN_KEY_(a)_REFERENCES_r_(id));_CREATE_VIEW_v_AS_SELECT_1_AS_x;_ALTER_VIEW_v_AS_SELECT_nosuch_FROM_t;_CREATE_VIEW_vw_AS_SELECT_x.a,_a_AS_z,_(SELECT_nosuch_FROM_v)_AS_q_FROM_t_AS_x_WHERE_x.id_>_0_ORDER_BY_z default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id))
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| ALTER VIEW v AS SELECT nosuch FROM t
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> exec
| CREATE VIEW vw AS SELECT x.a, a AS z, (SELECT nosuch FROM v) AS q FROM t AS x WHERE x.id > 0 ORDER BY z
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   CONSTRAINT `fk1` FOREIGN KEY (`a`) REFERENCES `r` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_r_(id_int_PRIMARY_KEY);_CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_KEY_i_(a),_CONSTRAINT_fk1_FOREIGN_KEY_(a)_REFERENCES_r_(id));_CREATE_VIEW_vw_AS_SELECT_ROW_NUMBER()_OVER_w_FROM_t;_CREATE_VIEW_vw_AS_SELECT_RANK()_OVER_(ROWS_UNBOUNDED_PRECEDING)_FROM_t;_CREATE_VIEW_vw_AS_SELECT_NEXTVAL(t)_FROM_t;_CREATE_VIEW_vw_AS_SELECT_a_FROM_t_WHERE_a_LIKE_'x'_ESCAPE_a;_CREATE_VIEW_vw_AS_SELECT_MATCH_(a)_AGAINST_(a)_FROM_t;_CREATE_VIEW_vw_AS_SELECT_nosuch_FROM_t;_CREATE_VIEW_vw_AS_SELECT_a_FROM_t_WHERE_nosuch_>_0;_CREATE_VIEW_vw_AS_SELECT_a,_a_FROM_t;_CREATE_VIEW_vw_AS_SELECT_t.*;_CREATE_VIEW_vw_AS_SELECT_ROW_NUMBER()_OVER_w,_SUM(id)_OVER_(ROWS_UNBOUNDED_PRECEDING)_FROM_t_WINDOW_w_AS_(ORDER_BY_id);_CREATE_VIEW_vw_AS_SELECT_a_FROM_t_WHERE_a_LIKE_'x'_ESCAPE_'|';_CREATE_VIEW_vw_(c1,_c2)_AS_SELECT_a,_a_FROM_t;_CREATE_VIEW_vw_AS_SELECT_a,_a_+_1,_a_+_1_FROM_t default#1
> exec
| CREATE TABLE r (id int PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, KEY i (a), CONSTRAINT fk1 FOREIGN KEY (a) REFERENCES r (id))
< ok 0 0
> exec
| CREATE VIEW vw AS SELECT ROW_NUMBER() OVER w FROM t
< error
| 4009 HY000 Window specification with name 'w' is not defined
> exec
| CREATE VIEW vw AS SELECT RANK() OVER (ROWS UNBOUNDED PRECEDING) FROM t
< error
| 4017 HY000 Window frame is not allowed with 'rank'
> exec
| CREATE VIEW vw AS SELECT NEXTVAL(t) FROM t
< error
| 4089 42S02 'test.t' is not a SEQUENCE
> exec
| CREATE VIEW vw AS SELECT a FROM t WHERE a LIKE 'x' ESCAPE a
< error
| 1210 HY000 Incorrect arguments to ESCAPE
> exec
| CREATE VIEW vw AS SELECT MATCH (a) AGAINST (a) FROM t
< error
| 1210 HY000 Incorrect arguments to AGAINST
> exec
| CREATE VIEW vw AS SELECT nosuch FROM t
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> exec
| CREATE VIEW vw AS SELECT a FROM t WHERE nosuch > 0
< error
| 1054 42S22 Unknown column 'nosuch' in 'WHERE'
> exec
| CREATE VIEW vw AS SELECT a, a FROM t
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| CREATE VIEW vw AS SELECT t.*
< error
| 1051 42S02 Unknown table 'test.t'
> exec
| CREATE VIEW vw AS SELECT ROW_NUMBER() OVER w, SUM(id) OVER (ROWS UNBOUNDED PRECEDING) FROM t WINDOW w AS (ORDER BY id)
< ok 0 0
> exec
| CREATE VIEW vw AS SELECT a FROM t WHERE a LIKE 'x' ESCAPE '|'
< error
| 1050 42S01 Table 'vw' already exists
> exec
| CREATE VIEW vw (c1, c2) AS SELECT a, a FROM t
< error
| 1050 42S01 Table 'vw' already exists
> exec
| CREATE VIEW vw AS SELECT a, a + 1, a + 1 FROM t
< error
| 1050 42S01 Table 'vw' already exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   CONSTRAINT `fk1` FOREIGN KEY (`a`) REFERENCES `r` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_rng_(id_int_PRIMARY_KEY)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(20));_ALTER_TABLE_rng_DROP_PARTITION_IF_EXISTS_nope;_ALTER_TABLE_rng_DROP_PARTITION_IF_EXISTS_p0,_nope default#1
> exec
| CREATE TABLE rng (id int PRIMARY KEY) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20))
< ok 0 0
> exec
| ALTER TABLE rng DROP PARTITION IF EXISTS nope
< ok 0 0
> exec
| ALTER TABLE rng DROP PARTITION IF EXISTS p0, nope
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_rng_(id_int_PRIMARY_KEY)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(20));_ALTER_TABLE_rng_DROP_PARTITION_nope;_ALTER_TABLE_rng_TRUNCATE_PARTITION_p0,_nope;_ALTER_TABLE_rng_TRUNCATE_PARTITION_nope;_ALTER_TABLE_rng_ADD_PARTITION_(PARTITION_p2_VALUES_LESS_THAN_(30));_ALTER_TABLE_rng_ADD_PARTITION_(PARTITION_p2_VALUES_LESS_THAN_(15));_ALTER_TABLE_rng_ADD_PARTITION_(PARTITION_p2_VALUES_IN_(30));_ALTER_TABLE_rng_ADD_PARTITION_(PARTITION_p0_VALUES_LESS_THAN_(30));_ALTER_TABLE_rng_DROP_PARTITION_p0,_p1;_ALTER_TABLE_rng_DROP_PARTITION_p0,_p0;_ALTER_TABLE_rng_DROP_PARTITION_p0,_nope;_ALTER_TABLE_rng_DROP_COLUMN_id;_ALTER_TABLE_rng_REORGANIZE_PARTITION_nope_INTO_(PARTITION_p9_VALUES_LESS_THAN_(20));_ALTER_TABLE_rng_REORGANIZE_PARTITION_p1_INTO_(PARTITION_p9_VALUES_LESS_THAN_(30));_ALTER_TABLE_rng_ANALYZE_PARTITION_nope;_ALTER_TABLE_rng_REBUILD_PARTITION_nope;_ALTER_TABLE_rng_OPTIMIZE_PARTITION_nope;_ALTER_TABLE_rng_ADD_PARTITION_(PARTITION_p2_VALUES_LESS_THAN_(20));_ALTER_TABLE_rng_ADD_PARTITION_(PARTITION_p2_VALUES_LESS_THAN_MAXVALUE);_ALTER_TABLE_rng_ADD_PARTITION_(PARTITION_p2_VALUES_LESS_THAN_(30),_PARTITION_p3_VALUES_LESS_THAN_(25));_ALTER_TABLE_rng_ADD_PARTITION_(PARTITION_p2_VALUES_LESS_THAN_(30),_PARTITION_p2_VALUES_LESS_THAN_(40));_ALTER_TABLE_rng_ADD_PARTITION_(PARTITION_P1_VALUES_LESS_THAN_(99));_ALTER_TABLE_rng_DROP_PARTITION_P0 default#1
> exec
| CREATE TABLE rng (id int PRIMARY KEY) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20))
< ok 0 0
> exec
| ALTER TABLE rng DROP PARTITION nope
< error
| 1507 HY000 Wrong partition name or partition list
> exec
| ALTER TABLE rng TRUNCATE PARTITION p0, nope
< error
| 1735 HY000 Unknown partition 'nope' in table 'rng'
> exec
| ALTER TABLE rng TRUNCATE PARTITION nope
< error
| 1735 HY000 Unknown partition 'nope' in table 'rng'
> exec
| ALTER TABLE rng ADD PARTITION (PARTITION p2 VALUES LESS THAN (30))
< ok 0 0
> exec
| ALTER TABLE rng ADD PARTITION (PARTITION p2 VALUES LESS THAN (15))
< error
| 1517 HY000 Duplicate partition name p2
> exec
| ALTER TABLE rng ADD PARTITION (PARTITION p2 VALUES IN (30))
< error
| 1480 HY000 Only LIST PARTITIONING can use VALUES IN in partition definition
> exec
| ALTER TABLE rng ADD PARTITION (PARTITION p0 VALUES LESS THAN (30))
< error
| 1517 HY000 Duplicate partition name p0
> exec
| ALTER TABLE rng DROP PARTITION p0, p1
< ok 0 0
> exec
| ALTER TABLE rng DROP PARTITION p0, p0
< error
| 1508 HY000 Cannot remove all partitions, use DROP TABLE instead
> exec
| ALTER TABLE rng DROP PARTITION p0, nope
< error
| 1508 HY000 Cannot remove all partitions, use DROP TABLE instead
> exec
| ALTER TABLE rng DROP COLUMN id
< error
| 1090 42000 You can't delete all columns with ALTER TABLE; use DROP TABLE instead
> exec
| ALTER TABLE rng REORGANIZE PARTITION nope INTO (PARTITION p9 VALUES LESS THAN (20))
< error
| 1507 HY000 Wrong partition name or partition list
> exec
| ALTER TABLE rng REORGANIZE PARTITION p1 INTO (PARTITION p9 VALUES LESS THAN (30))
< error
| 1507 HY000 Wrong partition name or partition list
> exec
| ALTER TABLE rng ANALYZE PARTITION nope
< ok 0 0
> exec
| ALTER TABLE rng REBUILD PARTITION nope
< error
| 1507 HY000 Wrong partition name or partition list
> exec
| ALTER TABLE rng OPTIMIZE PARTITION nope
< ok 0 0
> exec
| ALTER TABLE rng ADD PARTITION (PARTITION p2 VALUES LESS THAN (20))
< error
| 1517 HY000 Duplicate partition name p2
> exec
| ALTER TABLE rng ADD PARTITION (PARTITION p2 VALUES LESS THAN MAXVALUE)
< error
| 1517 HY000 Duplicate partition name p2
> exec
| ALTER TABLE rng ADD PARTITION (PARTITION p2 VALUES LESS THAN (30), PARTITION p3 VALUES LESS THAN (25))
< error
| 1517 HY000 Duplicate partition name p2
> exec
| ALTER TABLE rng ADD PARTITION (PARTITION p2 VALUES LESS THAN (30), PARTITION p2 VALUES LESS THAN (40))
< error
| 1517 HY000 Duplicate partition name p2
> exec
| ALTER TABLE rng ADD PARTITION (PARTITION P1 VALUES LESS THAN (99))
< ok 0 0
> exec
| ALTER TABLE rng DROP PARTITION P0
< error
| 1507 HY000 Wrong partition name or partition list
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_rng_(id_int_PRIMARY_KEY)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(20));_CREATE_TABLE_hsh_(id_int_PRIMARY_KEY,_u_int)_PARTITION_BY_HASH_(id)_PARTITIONS_3;_ALTER_TABLE_rng_EXCHANGE_PARTITION_p0_WITH_TABLE_hsh default#1
> exec
| CREATE TABLE rng (id int PRIMARY KEY) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20))
< ok 0 0
> exec
| CREATE TABLE hsh (id int PRIMARY KEY, u int) PARTITION BY HASH (id) PARTITIONS 3
< ok 0 0
> exec
| ALTER TABLE rng EXCHANGE PARTITION p0 WITH TABLE hsh
< error
| 1732 HY000 Table to exchange with partition is partitioned: 'hsh'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_rp_(id_int)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10));_ALTER_TABLE_rp_COALESCE_PARTITION_1;_ALTER_TABLE_rp_ADD_PARTITION_(PARTITION_p9);_ALTER_TABLE_rp_ADD_PARTITION_PARTITIONS_2;_ALTER_TABLE_rp_REORGANIZE_PARTITION;_ALTER_TABLE_rp_ADD_PARTITION_(PARTITION_p9_VALUES_LESS_THAN_(1000)) default#1
> exec
| CREATE TABLE rp (id int) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10))
< ok 0 0
> exec
| ALTER TABLE rp COALESCE PARTITION 1
< error
| 1509 HY000 COALESCE PARTITION can only be used on HASH/KEY partitions
> exec
| ALTER TABLE rp ADD PARTITION (PARTITION p9)
< error
| 1479 HY000 Syntax error: RANGE PARTITIONING requires definition of VALUES LESS THAN for each partition
> exec
| ALTER TABLE rp ADD PARTITION PARTITIONS 2
< error
| 1492 HY000 For RANGE partitions each partition must be defined
> exec
| ALTER TABLE rp REORGANIZE PARTITION
< error
| 1511 HY000 REORGANIZE PARTITION without parameters can only be used on auto-partitioned tables using HASH PARTITIONs
> exec
| ALTER TABLE rp ADD PARTITION (PARTITION p9 VALUES LESS THAN (1000))
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_rp_(id_int)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10));_ALTER_TABLE_rp_PARTITION_BY_HASH_(id)_PARTITIONS_4;_ALTER_TABLE_rp_COALESCE_PARTITION_1 default#1
> exec
| CREATE TABLE rp (id int) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10))
< ok 0 0
> exec
| ALTER TABLE rp PARTITION BY HASH (id) PARTITIONS 4
< ok 0 0
> exec
| ALTER TABLE rp COALESCE PARTITION 1
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_s_(a_INT);_CREATE_TEMPORARY_SEQUENCE_s;_ALTER_TABLE_s_ADD_b_INT default#1
> exec
| CREATE TABLE s (a INT)
< ok 0 0
> exec
| CREATE TEMPORARY SEQUENCE s
< ok 0 0
> exec
| ALTER TABLE s ADD b INT
< error
| 4086 HY000 Sequence 'test.s' table structure is invalid (Wrong number of columns)
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_s_(a_INT);_CREATE_TEMPORARY_SEQUENCE_s;_DROP_TABLE_s default#1
> exec
| CREATE TABLE s (a INT)
< ok 0 0
> exec
| CREATE TEMPORARY SEQUENCE s
< ok 0 0
> exec
| DROP TABLE s
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_sub_(id_int_PRIMARY_KEY)_PARTITION_BY_RANGE_(id)_SUBPARTITION_BY_HASH_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10)_(SUBPARTITION_p0sp0));_ALTER_TABLE_sub_DROP_PARTITION_p0 default#1
> exec
| CREATE TABLE sub (id int PRIMARY KEY) PARTITION BY RANGE (id) SUBPARTITION BY HASH (id) (PARTITION p0 VALUES LESS THAN (10) (SUBPARTITION p0sp0))
< ok 0 0
> exec
| ALTER TABLE sub DROP PARTITION p0
< error
| 1508 HY000 Cannot remove all partitions, use DROP TABLE instead
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_DOUBLE,_b_INT);_ALTER_TABLE_t_ADD_c_DOUBLE_AS_(`rand`())_STORED;_ALTER_TABLE_t_ADD_CHECK_(a_>_`rand`());_ALTER_TABLE_t_ADD_CHECK_(b_>_`uuid_short`());_ALTER_TABLE_t_ADD_c_DOUBLE_AS_(`version`())_STORED;_ALTER_TABLE_t_ADD_c_DOUBLE_AS_(`connection_id`())_STORED default#1
> exec
| CREATE TABLE t (a DOUBLE, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD c DOUBLE AS (`rand`()) STORED
< error
| 1901 HY000 Function or expression 'rand()' cannot be used in the GENERATED ALWAYS AS clause of `c`
> exec
| ALTER TABLE t ADD CHECK (a > `rand`())
< error
| 1901 HY000 Function or expression 'rand()' cannot be used in the CHECK clause of `CONSTRAINT_1`
> exec
| ALTER TABLE t ADD CHECK (b > `uuid_short`())
< error
| 1901 HY000 Function or expression 'uuid_short()' cannot be used in the CHECK clause of `CONSTRAINT_1`
> exec
| ALTER TABLE t ADD c DOUBLE AS (`version`()) STORED
< error
| 1901 HY000 Function or expression 'version()' cannot be used in the GENERATED ALWAYS AS clause of `c`
> exec
| ALTER TABLE t ADD c DOUBLE AS (`connection_id`()) STORED
< error
| 1901 HY000 Function or expression 'connection_id()' cannot be used in the GENERATED ALWAYS AS clause of `c`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` double DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_GEOMETRY_DEFAULT_'x') default#1
> exec
| CREATE TABLE t (a GEOMETRY DEFAULT 'x')
< error
| 1416 22003 Cannot get geometry object from data you send to the GEOMETRY field
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_ADD_COLUMN_(b_INT,_KEY_(c)),_ADD_COLUMN_c_INT;_ALTER_TABLE_t_ADD_COLUMN_(d_TEXT,_KEY_(e(3))),_ADD_COLUMN_e_TEXT;_ALTER_TABLE_t_ADD_COLUMN_(f_INT,_KEY_(g)),_ADD_COLUMN_g_TEXT;_ALTER_TABLE_t_ADD_COLUMN_(h_INT,_UNIQUE_(zz)) default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN (b INT, KEY (c)), ADD COLUMN c INT
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN (d TEXT, KEY (e(3))), ADD COLUMN e TEXT
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN (f INT, KEY (g)), ADD COLUMN g TEXT
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN (h INT, UNIQUE (zz))
< error
| 1072 42000 Key column 'zz' doesn't exist in table
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   `d` text DEFAULT NULL,
|   `e` text DEFAULT NULL,
|   `f` int(11) DEFAULT NULL,
|   `g` text DEFAULT NULL,
|   KEY `c` (`c`),
|   KEY `e` (`e`(3)),
|   KEY `g` (`g`(768))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_ADD_s_SET('s')_BYTE,_ADD_KEY_(s(1));_ALTER_TABLE_t_ADD_e_ENUM('x','y')_BYTE,_ADD_KEY_(e(1));_ALTER_TABLE_t_ADD_f_SET('1','2','3','4','5','6','7','8','9')_BYTE,_ADD_KEY_(f(1));_ALTER_TABLE_t_ADD_f_SET('1','2','3','4','5','6','7','8','9')_BYTE,_ADD_KEY_(f(2));_ALTER_TABLE_t_ADD_g_ENUM('x')_CHARACTER_SET_binary,_ADD_KEY_(g(1));_ALTER_TABLE_t_ADD_h_SET('s'),_ADD_KEY_(h(1)) default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD s SET('s') BYTE, ADD KEY (s(1))
< ok 0 0
> exec
| ALTER TABLE t ADD e ENUM('x','y') BYTE, ADD KEY (e(1))
< ok 0 0
> exec
| ALTER TABLE t ADD f SET('1','2','3','4','5','6','7','8','9') BYTE, ADD KEY (f(1))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> exec
| ALTER TABLE t ADD f SET('1','2','3','4','5','6','7','8','9') BYTE, ADD KEY (f(2))
< ok 0 0
> exec
| ALTER TABLE t ADD g ENUM('x') CHARACTER SET binary, ADD KEY (g(1))
< ok 0 0
> exec
| ALTER TABLE t ADD h SET('s'), ADD KEY (h(1))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `s` set('s') CHARACTER SET binary DEFAULT NULL,
|   `e` enum('x','y') CHARACTER SET binary DEFAULT NULL,
|   `f` set('1','2','3','4','5','6','7','8','9') CHARACTER SET binary DEFAULT NULL,
|   `g` enum('x') CHARACTER SET binary DEFAULT NULL,
|   KEY `s` (`s`),
|   KEY `e` (`e`),
|   KEY `f` (`f`),
|   KEY `g` (`g`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_DROP_COLUMN_a,_ADD_COLUMN_IF_NOT_EXISTS_a_INT;_ALTER_TABLE_t_DROP_COLUMN_a,_ADD_COLUMN_IF_NOT_EXISTS_(a_INT);_ALTER_TABLE_t_DROP_COLUMN_a,_ADD_COLUMN_IF_NOT_EXISTS_(a_INT,_b_INT) default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, ADD COLUMN IF NOT EXISTS a INT
< error
| 1090 42000 You can't delete all columns with ALTER TABLE; use DROP TABLE instead
> exec
| ALTER TABLE t DROP COLUMN a, ADD COLUMN IF NOT EXISTS (a INT)
< error
| 1090 42000 You can't delete all columns with ALTER TABLE; use DROP TABLE instead
> exec
| ALTER TABLE t DROP COLUMN a, ADD COLUMN IF NOT EXISTS (a INT, b INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_DROP_PRIMARY_KEY default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY
< error
| 1091 42000 Can't DROP INDEX `PRIMARY`; check that it exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_MODIFY_IF_EXISTS_b_BIGINT,_ADD_COLUMN_IF_NOT_EXISTS_b_INT_AS_(zz_+_1);_ALTER_TABLE_t_CHANGE_IF_EXISTS_d_e_BIGINT,_ADD_COLUMN_IF_NOT_EXISTS_e_INT;_ALTER_TABLE_t_CHANGE_IF_EXISTS_d_e_BIGINT,_ADD_COLUMN_IF_NOT_EXISTS_d_INT;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT,_MODIFY_IF_EXISTS_b_BIGINT;_ALTER_TABLE_t_MODIFY_IF_EXISTS_y_BIGINT,_ADD_COLUMN_IF_NOT_EXISTS_y_INT_UNIQUE default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY IF EXISTS b BIGINT, ADD COLUMN IF NOT EXISTS b INT AS (zz + 1)
< ok 0 0
> exec
| ALTER TABLE t CHANGE IF EXISTS d e BIGINT, ADD COLUMN IF NOT EXISTS e INT
< ok 0 0
> exec
| ALTER TABLE t CHANGE IF EXISTS d e BIGINT, ADD COLUMN IF NOT EXISTS d INT
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT, MODIFY IF EXISTS b BIGINT
< ok 0 0
> exec
| ALTER TABLE t MODIFY IF EXISTS y BIGINT, ADD COLUMN IF NOT EXISTS y INT UNIQUE
< error
| 1072 42000 Key column 'y' doesn't exist in table
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `d` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_MODIFY_a_INT_NULL_PRIMARY_KEY default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT NULL PRIMARY KEY
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_PARTITION_BY_HASH_(nosuch);_ALTER_TABLE_t_PARTITION_BY_KEY_(nosuch);_ALTER_TABLE_t_PARTITION_BY_RANGE_COLUMNS_(nosuch)_(PARTITION_p_VALUES_LESS_THAN_(1));_CREATE_TABLE_u_(a_INT_PRIMARY_KEY)_PARTITION_BY_HASH_(nosuch) default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t PARTITION BY HASH (nosuch)
< error
| 1054 42S22 Unknown column 'nosuch' in 'PARTITION BY'
> exec
| ALTER TABLE t PARTITION BY KEY (nosuch)
< error
| 1488 HY000 Field in list of fields for partition function not found in table
> exec
| ALTER TABLE t PARTITION BY RANGE COLUMNS (nosuch) (PARTITION p VALUES LESS THAN (1))
< error
| 1488 HY000 Field in list of fields for partition function not found in table
> exec
| CREATE TABLE u (a INT PRIMARY KEY) PARTITION BY HASH (nosuch)
< error
| 1054 42S22 Unknown column 'nosuch' in 'PARTITION BY'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_SEQUENCE_=_1 default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t SEQUENCE = 1
< error
| 4086 HY000 Sequence 'test.t' table structure is invalid (Wrong number of columns)
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_1_DAY_STARTS_'2031-01-01'_ENDS_'2031-01-01'_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_1_DAY_STARTS_'2031-01-01'_ENDS_'2030-12-31'_DO_COMMIT default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY STARTS '2031-01-01' ENDS '2031-01-01' DO COMMIT
< error
| 1543 HY000 ENDS is either invalid or before STARTS
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY STARTS '2031-01-01' ENDS '2030-12-31' DO COMMIT
< error
| 1543 HY000 ENDS is either invalid or before STARTS
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_EVENT_e_ON_SCHEDULE_AT_a_DO_COMMIT;_CREATE_EVENT_e_ON_SCHEDULE_EVERY_a_DAY_DO_COMMIT default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE EVENT e ON SCHEDULE AT a DO COMMIT
< error
| 1054 42S22 Unknown column 'a' in 'SELECT'
> exec
| CREATE EVENT e ON SCHEDULE EVERY a DAY DO COMMIT
< error
| 1054 42S22 Unknown column 'a' in 'SELECT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_EVENT_e_ON_SCHEDULE_EVERY_'0'_DAY_DO_COMMIT;_CREATE_EVENT_e_ON_SCHEDULE_EVERY_'-1'_DAY_DO_COMMIT;_CREATE_EVENT_e_ON_SCHEDULE_EVERY_'1.5'_DAY_DO_COMMIT;_CREATE_EVENT_f_ON_SCHEDULE_EVERY_'1:0'_HOUR_MINUTE_DO_COMMIT default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE EVENT e ON SCHEDULE EVERY '0' DAY DO COMMIT
< error
| 1542 HY000 INTERVAL is either not positive or too big
> exec
| CREATE EVENT e ON SCHEDULE EVERY '-1' DAY DO COMMIT
< error
| 1542 HY000 INTERVAL is either not positive or too big
> exec
| CREATE EVENT e ON SCHEDULE EVERY '1.5' DAY DO COMMIT
< ok 0 0
> exec
| CREATE EVENT f ON SCHEDULE EVERY '1:0' HOUR_MINUTE DO COMMIT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_TABLE_u_(a_TEXT,_UNIQUE_KEY_(a(0)));_CREATE_TABLE_u_(a_TEXT,_PRIMARY_KEY_(a));_CREATE_TABLE_u_(a_INT,_KEY_`PRIMARY`_(a));_ALTER_TABLE_t_CONVERT_TO_CHARACTER_SET_latin1,_CONVERT_TO_CHARACTER_SET_utf8mb4;_CREATE_INDEX_`PRIMARY`_ON_t_(a);_ALTER_TABLE_t_ADD_KEY_`PRIMARY`_(a) default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE TABLE u (a TEXT, UNIQUE KEY (a(0)))
< error
| 1391 HY000 Key part 'a' length cannot be 0
> exec
| CREATE TABLE u (a TEXT, PRIMARY KEY (a))
< error
| 1170 42000 BLOB/TEXT column 'a' used in key specification without a key length
> exec
| CREATE TABLE u (a INT, KEY `PRIMARY` (a))
< error
| 1280 42000 Incorrect index name 'PRIMARY'
> exec
| ALTER TABLE t CONVERT TO CHARACTER SET latin1, CONVERT TO CHARACTER SET utf8mb4
< error
| 1302 HY000 Conflicting declarations: 'CHARACTER SET latin1' and 'CHARACTER SET utf8mb4'
> exec
| CREATE INDEX `PRIMARY` ON t (a)
< error
| 1280 42000 Incorrect index name 'PRIMARY'
> exec
| ALTER TABLE t ADD KEY `PRIMARY` (a)
< error
| 1280 42000 Incorrect index name 'PRIMARY'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_TEMPORARY_TABLE_t_(b_INT);_ALTER_TABLE_t_RENAME_TO_u,_ADD_c_INT default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (b INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME TO u, ADD c INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_TEMPORARY_TABLE_t_(b_INT);_CREATE_TABLE_u_LIKE_t default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (b INT)
< ok 0 0
> exec
| CREATE TABLE u LIKE t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_TEMPORARY_TABLE_t_(b_INT);_CREATE_TEMPORARY_TABLE_u_(c_INT);_ALTER_TABLE_t_RENAME_TO_u default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (b INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE u (c INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME TO u
< error
| 1050 42S01 Table 'u' already exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_TRIGGER_r_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_@x_=_1;_CREATE_TRIGGER_r_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_@x_=_1;_CREATE_TRIGGER_IF_NOT_EXISTS_r_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_NEW.n_=_1;_CREATE_TRIGGER_r_BEFORE_INSERT_ON_t_FOR_EACH_ROW_FOLLOWS_q_SET_@x_=_1;_CREATE_TRIGGER_IF_NOT_EXISTS_r_BEFORE_INSERT_ON_t_FOR_EACH_ROW_FOLLOWS_q_SET_@x_=_1 default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE TRIGGER r BEFORE INSERT ON t FOR EACH ROW SET @x = 1
< ok 0 0
> exec ^
< error
| 1359 HY000 Trigger 'test.r' already exists
> exec
| CREATE TRIGGER IF NOT EXISTS r BEFORE INSERT ON t FOR EACH ROW SET NEW.n = 1
< error
| 1054 42S22 Unknown column 'n' in 'NEW'
> exec
| CREATE TRIGGER r BEFORE INSERT ON t FOR EACH ROW FOLLOWS q SET @x = 1
< error
| 4031 HY000 Referenced trigger 'q' for the given action time and event type does not exist
> exec
| CREATE TRIGGER IF NOT EXISTS r BEFORE INSERT ON t FOR EACH ROW FOLLOWS q SET @x = 1
< error
| 4031 HY000 Referenced trigger 'q' for the given action time and event type does not exist
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_VIEW_v1_AS_SELECT_`linestring`(1);_CREATE_VIEW_v1_AS_SELECT_`linestring`(point(0,_0),_point(1,_1))_AS_x;_CREATE_VIEW_v2_AS_SELECT_`now`()_AS_x default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE VIEW v1 AS SELECT `linestring`(1)
< error
| 4079 HY000 Illegal parameter data type int for operation 'linestring'
> exec
| CREATE VIEW v1 AS SELECT `linestring`(point(0, 0), point(1, 1)) AS x
< ok 0 0
> exec
| CREATE VIEW v2 AS SELECT `now`() AS x
< error
| 1630 42000 FUNCTION test.now does not exist. Check the 'Function Name Parsing and Resolution' section in the Reference Manual
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_VIEW_v_AS_SELECT_1;_CREATE_TABLE_u_(a_INT,_a_INT);_ALTER_TABLE_t_ADD_b_INT_AFTER_b default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1
< ok 0 0
> exec
| CREATE TABLE u (a INT, a INT)
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| ALTER TABLE t ADD b INT AFTER b
< error
| 1054 42S22 Unknown column 'b' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT);_CREATE_VIEW_v_AS_WITH_c_AS_(SELECT_@x)_SELECT_1;_CREATE_VIEW_v_AS_SELECT_(SELECT_@x);_CREATE_VIEW_v_AS_WITH_c_AS_(SELECT_SUM(a)_OVER_(ROWS_BETWEEN_UNBOUNDED_FOLLOWING_AND_CURRENT_ROW)_FROM_t)_SELECT_1;_CREATE_VIEW_v_AS_SELECT_*_FROM_(VALUES_(1),_(2,_3))_d default#1
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE VIEW v AS WITH c AS (SELECT @x) SELECT 1
< error
| 1351 HY000 View's SELECT contains a variable or parameter
> exec
| CREATE VIEW v AS SELECT (SELECT @x)
< error
| 1351 HY000 View's SELECT contains a variable or parameter
> exec
| CREATE VIEW v AS WITH c AS (SELECT SUM(a) OVER (ROWS BETWEEN UNBOUNDED FOLLOWING AND CURRENT ROW) FROM t) SELECT 1
< ok 0 0
> exec
| CREATE VIEW v AS SELECT * FROM (VALUES (1), (2, 3)) d
< error
| 4099 HY000 The used table value constructor has a different number of values
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_ENGINE_=_InnoDB;_ALTER_TABLE_t_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_nosuch_(id),_ENGINE_=_MyISAM default#1
> exec
| CREATE TABLE t (a INT) ENGINE = InnoDB
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES nosuch (id), ENGINE = MyISAM
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `f` (`a`)
| ) ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_ENGINE_=_MyISAM;_ALTER_TABLE_t_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_nosuch_(id) default#1
> exec
| CREATE TABLE t (a INT) ENGINE = MyISAM
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES nosuch (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `f` (`a`)
| ) ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_ENGINE_=_MyISAM;_ALTER_TABLE_t_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_nosuch_(id),_ENGINE_=_InnoDB default#1
> exec
| CREATE TABLE t (a INT) ENGINE = MyISAM
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES nosuch (id), ENGINE = InnoDB
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_ENGINE_=_MyISAM;_ALTER_TABLE_t_ADD_b_INT_REFERENCES_nosuch_(id) default#1
> exec
| CREATE TABLE t (a INT) ENGINE = MyISAM
< ok 0 0
> exec
| ALTER TABLE t ADD b INT REFERENCES nosuch (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   KEY `b` (`b`)
| ) ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_ENGINE_=_MyISAM;_ALTER_TABLE_t_DROP_FOREIGN_KEY_f default#1
> exec
| CREATE TABLE t (a INT) ENGINE = MyISAM
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY f
< error
| 1091 42000 Can't DROP FOREIGN KEY `f`; check that it exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_PARTITION_BY_HASH_(a)_PARTITIONS_2 default#1
> exec
| CREATE TABLE t (a INT) PARTITION BY HASH (a) PARTITIONS 2
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY HASH (`a`)
| PARTITIONS 2

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_PARTITION_BY_LIST_(a)_(PARTITION_p0_VALUES_IN_(1));_ALTER_TABLE_t_ADD_PARTITION_PARTITIONS_2;_ALTER_TABLE_t_COALESCE_PARTITION_1 default#1
> exec
| CREATE TABLE t (a INT) PARTITION BY LIST (a) (PARTITION p0 VALUES IN (1))
< ok 0 0
> exec
| ALTER TABLE t ADD PARTITION PARTITIONS 2
< error
| 1492 HY000 For LIST partitions each partition must be defined
> exec
| ALTER TABLE t COALESCE PARTITION 1
< error
| 1509 HY000 COALESCE PARTITION can only be used on HASH/KEY partitions
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY LIST (`a`)
| (PARTITION `p0` VALUES IN (1) ENGINE = InnoDB)

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(-5),_PARTITION_p1_VALUES_LESS_THAN_(-10));_CREATE_TABLE_t_(a_INT)_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(-10),_PARTITION_p1_VALUES_LESS_THAN_(-5)) default#1
> exec
| CREATE TABLE t (a INT) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (-5), PARTITION p1 VALUES LESS THAN (-10))
< error
| 1493 HY000 VALUES LESS THAN value must be strictly increasing for each partition
> exec
| CREATE TABLE t (a INT) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (-10), PARTITION p1 VALUES LESS THAN (-5))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY RANGE (`a`)
| (PARTITION `p0` VALUES LESS THAN (-10) ENGINE = InnoDB,
|  PARTITION `p1` VALUES LESS THAN (-5) ENGINE = InnoDB)

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_PARTITION_BY_RANGE_(a)_(PARTITION_p_VALUES_LESS_THAN_(1));_ALTER_TABLE_t_REORGANIZE_PARTITION_x,_y_INTO_(PARTITION_z_VALUES_LESS_THAN_(3));_ALTER_TABLE_t_REORGANIZE_PARTITION_x_INTO_(PARTITION_z_VALUES_IN_(3));_ALTER_TABLE_t_REORGANIZE_PARTITION_p,_p_INTO_(PARTITION_z_VALUES_LESS_THAN_(3));_ALTER_TABLE_t_REORGANIZE_PARTITION_x_INTO_(PARTITION_z_VALUES_LESS_THAN_(3),_PARTITION_z_VALUES_LESS_THAN_(4)) default#1
> exec
| CREATE TABLE t (a INT) PARTITION BY RANGE (a) (PARTITION p VALUES LESS THAN (1))
< ok 0 0
> exec
| ALTER TABLE t REORGANIZE PARTITION x, y INTO (PARTITION z VALUES LESS THAN (3))
< error
| 1516 HY000 More partitions to reorganize than there are partitions
> exec
| ALTER TABLE t REORGANIZE PARTITION x INTO (PARTITION z VALUES IN (3))
< error
| 1480 HY000 Only LIST PARTITIONING can use VALUES IN in partition definition
> exec
| ALTER TABLE t REORGANIZE PARTITION p, p INTO (PARTITION z VALUES LESS THAN (3))
< error
| 1516 HY000 More partitions to reorganize than there are partitions
> exec
| ALTER TABLE t REORGANIZE PARTITION x INTO (PARTITION z VALUES LESS THAN (3), PARTITION z VALUES LESS THAN (4))
< error
| 1507 HY000 Wrong partition name or partition list
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY RANGE (`a`)
| (PARTITION `p` VALUES LESS THAN (1) ENGINE = InnoDB)

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_WITH_SYSTEM_VERSIONING;_ALTER_TABLE_t_ADD_SYSTEM_VERSIONING default#1
> exec
| CREATE TABLE t (a INT) WITH SYSTEM VERSIONING
< ok 0 0
> exec
| ALTER TABLE t ADD SYSTEM VERSIONING
< error
| 4135 HY000 Table `t` is already system-versioned
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT)_WITH_SYSTEM_VERSIONING_PARTITION_BY_SYSTEM_TIME_(PARTITION_p_HISTORY) default#1
> exec
| CREATE TABLE t (a INT) WITH SYSTEM VERSIONING PARTITION BY SYSTEM_TIME (PARTITION p HISTORY)
< error
| 4128 HY000 Wrong partitions for `t`: must have at least one HISTORY and exactly one last CURRENT
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_CHECK_(a_>_0));_ALTER_TABLE_t_ADD_COLUMN_(b_INT,_CHECK_(b_>_0),_CONSTRAINT_CONSTRAINT_2_CHECK_(b_<_9)),_ADD_CHECK_(a_<_7) default#1
> exec
| CREATE TABLE t (a INT, CHECK (a > 0))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN (b INT, CHECK (b > 0), CONSTRAINT CONSTRAINT_2 CHECK (b < 9)), ADD CHECK (a < 7)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   CONSTRAINT `CONSTRAINT_1` CHECK (`a` > 0),
|   CONSTRAINT `CONSTRAINT_3` CHECK (`b` > 0),
|   CONSTRAINT `CONSTRAINT_2` CHECK (`b` < 9),
|   CONSTRAINT `CONSTRAINT_4` CHECK (`a` < 7)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_CONSTRAINT_c_CHECK_(a_>_0));_ALTER_TABLE_t_ADD_CONSTRAINT_c_CHECK_(a_>_1),_DROP_CONSTRAINT_c default#1
> exec
| CREATE TABLE t (a INT, CONSTRAINT c CHECK (a > 0))
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT c CHECK (a > 1), DROP CONSTRAINT c
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   CONSTRAINT `c` CHECK (`a` > 1)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_CONSTRAINT_c_CHECK_(a_>_0));_ALTER_TABLE_t_DROP_CONSTRAINT_c,_ADD_CONSTRAINT_c_CHECK_(a_>_1) default#1
> exec
| CREATE TABLE t (a INT, CONSTRAINT c CHECK (a > 0))
< ok 0 0
> exec
| ALTER TABLE t DROP CONSTRAINT c, ADD CONSTRAINT c CHECK (a > 1)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   CONSTRAINT `c` CHECK (`a` > 1)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_CONSTRAINT_f_CHECK_(a_>_0));_ALTER_TABLE_t_DROP_FOREIGN_KEY_f default#1
> exec
| CREATE TABLE t (a INT, CONSTRAINT f CHECK (a > 0))
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY f
< error
| 1091 42000 Can't DROP FOREIGN KEY `f`; check that it exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   CONSTRAINT `f` CHECK (`a` > 0)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_KEY_c_(a));_ALTER_TABLE_t_ADD_CONSTRAINT_c_CHECK_(a_>_0) default#1
> exec
| CREATE TABLE t (a INT, KEY c (a))
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT c CHECK (a > 0)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `c` (`a`),
|   CONSTRAINT `c` CHECK (`a` > 0)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_KEY_f_(a));_ALTER_TABLE_t_DROP_CONSTRAINT_f default#1
> exec
| CREATE TABLE t (a INT, KEY f (a))
< ok 0 0
> exec
| ALTER TABLE t DROP CONSTRAINT f
< error
| 1091 42000 Can't DROP CONSTRAINT `f`; check that it exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   KEY `f` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_PRIMARY_KEY_(a));_ALTER_TABLE_t_DROP_CONSTRAINT_`PRIMARY` default#1
> exec
| CREATE TABLE t (a INT, PRIMARY KEY (a))
< ok 0 0
> exec
| ALTER TABLE t DROP CONSTRAINT `PRIMARY`
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_UNIQUE_KEY_c_(a));_ALTER_TABLE_t_ADD_CONSTRAINT_c_CHECK_(a_>_0) default#1
> exec
| CREATE TABLE t (a INT, UNIQUE KEY c (a))
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT c CHECK (a > 0)
< error
| 1826 HY000 Duplicate CHECK constraint name 'c'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   UNIQUE KEY `c` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_UNIQUE_KEY_f_(a));_ALTER_TABLE_t_DROP_FOREIGN_KEY_f default#1
> exec
| CREATE TABLE t (a INT, UNIQUE KEY f (a))
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY f
< error
| 1091 42000 Can't DROP FOREIGN KEY `f`; check that it exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   UNIQUE KEY `f` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_DECIMAL(5,2),_g_GEOMETRY,_v_VARCHAR(5));_CREATE_VIEW_v1_AS_SELECT_LINESTRING(1.5)_FROM_t;_CREATE_VIEW_v1_AS_SELECT_LINESTRING('a')_FROM_t;_CREATE_VIEW_v1_AS_SELECT_LINESTRING(g)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_POLYGON(b)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_1_FROM_t_ORDER_BY_POLYGON(v);_CREATE_VIEW_v3_AS_SELECT_1_FROM_t_WHERE_GEOMETRYCOLLECTION(a)_IS_NULL default#1
> exec
| CREATE TABLE t (a INT, b DECIMAL(5,2), g GEOMETRY, v VARCHAR(5))
< ok 0 0
> exec
| CREATE VIEW v1 AS SELECT LINESTRING(1.5) FROM t
< error
| 4079 HY000 Illegal parameter data type decimal for operation 'linestring'
> exec
| CREATE VIEW v1 AS SELECT LINESTRING('a') FROM t
< error
| 4079 HY000 Illegal parameter data type varchar for operation 'linestring'
> exec
| CREATE VIEW v1 AS SELECT LINESTRING(g) FROM t
< ok 0 0
> exec
| CREATE VIEW v2 AS SELECT POLYGON(b) FROM t
< error
| 4079 HY000 Illegal parameter data type decimal for operation 'polygon'
> exec
| CREATE VIEW v2 AS SELECT 1 FROM t ORDER BY POLYGON(v)
< error
| 4079 HY000 Illegal parameter data type varchar for operation 'polygon'
> exec
| CREATE VIEW v3 AS SELECT 1 FROM t WHERE GEOMETRYCOLLECTION(a) IS NULL
< error
| 4079 HY000 Illegal parameter data type int for operation 'geometrycollection'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` decimal(5,2) DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `v` varchar(5) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_1_AS_x_FROM_t_WINDOW_w_AS_(),_w_AS_();_CREATE_VIEW_v_AS_SELECT_SUM(a)_OVER_(ORDER_BY_a_ROWS_BETWEEN_CURRENT_ROW_AND_1_PRECEDING)_FROM_t default#1
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x FROM t WINDOW w AS (), w AS ()
< error
| 4010 HY000 Multiple window specifications with the same name 'w'
> exec
| CREATE VIEW v AS SELECT SUM(a) OVER (ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 PRECEDING) FROM t
< error
| 4014 HY000 Unacceptable combination of window frame bound specifications
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_SUM(a)_OVER_(w_PARTITION_BY_b)_FROM_t_WINDOW_w_AS_(PARTITION_BY_a);_CREATE_VIEW_v_AS_SELECT_SUM(a)_OVER_(w_ORDER_BY_b)_FROM_t_WINDOW_w_AS_(ORDER_BY_a);_CREATE_VIEW_v_AS_SELECT_SUM(a)_OVER_(w)_FROM_t_WINDOW_w_AS_(ROWS_CURRENT_ROW);_CREATE_VIEW_v_AS_SELECT_SUM(a)_OVER_w_FROM_t default#1
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT SUM(a) OVER (w PARTITION BY b) FROM t WINDOW w AS (PARTITION BY a)
< error
| 4011 HY000 Window specification referencing another one 'w' cannot contain partition list
> exec
| CREATE VIEW v AS SELECT SUM(a) OVER (w ORDER BY b) FROM t WINDOW w AS (ORDER BY a)
< error
| 4012 HY000 Referenced window specification 'w' already contains order list
> exec
| CREATE VIEW v AS SELECT SUM(a) OVER (w) FROM t WINDOW w AS (ROWS CURRENT ROW)
< error
| 4013 HY000 Referenced window specification 'w' cannot contain window frame
> exec
| CREATE VIEW v AS SELECT SUM(a) OVER w FROM t
< error
| 4009 HY000 Window specification with name 'w' is not defined
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_a_+_1,_a_+_1,_a_+_1_FROM_t default#1
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a + 1, a + 1, a + 1 FROM t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_a_+_1,_a_+_1_FROM_t default#1
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a + 1, a + 1 FROM t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_a_+_1_AS_x,_a_+_2_AS_x_FROM_t;_CREATE_VIEW_v_AS_SELECT_a,_b_AS_a_FROM_t;_CREATE_VIEW_v_AS_SELECT_a_AS_`b_+_1`,_b_+_1_FROM_t;_CREATE_VIEW_v2_AS_SELECT_b_+_1,_a_AS_`b_+_1`_FROM_t;_CREATE_VIEW_v3_AS_SELECT_1,_1;_CREATE_VIEW_v4_AS_SELECT_NOW(),_NOW();_CREATE_VIEW_v5_AS_SELECT_'a',_a_FROM_t;_CREATE_VIEW_v6_AS_SELECT_t.a,_a_FROM_t;_CREATE_VIEW_v7_AS_SELECT_(a),_a_FROM_t;_CREATE_VIEW_v8_AS_SELECT_a,_'a'_FROM_t default#1
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a + 1 AS x, a + 2 AS x FROM t
< error
| 1060 42S21 Duplicate column name 'x'
> exec
| CREATE VIEW v AS SELECT a, b AS a FROM t
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| CREATE VIEW v AS SELECT a AS `b + 1`, b + 1 FROM t
< ok 0 0
> exec
| CREATE VIEW v2 AS SELECT b + 1, a AS `b + 1` FROM t
< ok 0 0
> exec
| CREATE VIEW v3 AS SELECT 1, 1
< ok 0 0
> exec
| CREATE VIEW v4 AS SELECT NOW(), NOW()
< ok 0 0
> exec
| CREATE VIEW v5 AS SELECT 'a', a FROM t
< ok 0 0
> exec
| CREATE VIEW v6 AS SELECT t.a, a FROM t
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| CREATE VIEW v7 AS SELECT (a), a FROM t
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| CREATE VIEW v8 AS SELECT a, 'a' FROM t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT)_PARTITION_BY_KEY_(a)_PARTITIONS_2;_ALTER_TABLE_t_DROP_COLUMN_a default#1
> exec
| CREATE TABLE t (a INT, b INT) PARTITION BY KEY (a) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 1488 HY000 Field in list of fields for partition function not found in table
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY KEY (`a`)
| PARTITIONS 2

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT)_PARTITION_BY_KEY_(a)_PARTITIONS_2;_ALTER_TABLE_t_DROP_COLUMN_a,_ADD_COLUMN_a_INT default#1
> exec
| CREATE TABLE t (a INT, b INT) PARTITION BY KEY (a) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, ADD COLUMN a INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY KEY (`a`)
| PARTITIONS 2

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT)_PARTITION_BY_RANGE_(a)_SUBPARTITION_BY_HASH_(b)_SUBPARTITIONS_2_(PARTITION_p0_VALUES_LESS_THAN_(10));_ALTER_TABLE_t_DROP_COLUMN_b default#1
> exec
| CREATE TABLE t (a INT, b INT) PARTITION BY RANGE (a) SUBPARTITION BY HASH (b) SUBPARTITIONS 2 (PARTITION p0 VALUES LESS THAN (10))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN b
< error
| 1054 42S22 Unknown column 'b' in 'PARTITION BY'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY RANGE (`a`)
| SUBPARTITION BY HASH (`b`)
| SUBPARTITIONS 2
| (PARTITION `p0` VALUES LESS THAN (10) ENGINE = InnoDB)

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT)_PARTITION_BY_RANGE_(a)_SUBPARTITION_BY_HASH_(b)_SUBPARTITIONS_2_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(20));_ALTER_TABLE_t_CONVERT_PARTITION_p0_TO_TABLE_u default#1
> exec
| CREATE TABLE t (a INT, b INT) PARTITION BY RANGE (a) SUBPARTITION BY HASH (b) SUBPARTITIONS 2 (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20))
< ok 0 0
> exec
| ALTER TABLE t CONVERT PARTITION p0 TO TABLE u
< error
| 4184 HY000 Convert partition is not supported for subpartitioned table.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY RANGE (`a`)
| SUBPARTITION BY HASH (`b`)
| SUBPARTITIONS 2
| (PARTITION `p0` VALUES LESS THAN (10) ENGINE = InnoDB,
|  PARTITION `p1` VALUES LESS THAN (20) ENGINE = InnoDB)

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT)_PARTITION_BY_RANGE_COLUMNS_(a)_(PARTITION_p0_VALUES_LESS_THAN_(10));_ALTER_TABLE_t_DROP_COLUMN_a;_ALTER_TABLE_t_CHANGE_a_z_INT default#1
> exec
| CREATE TABLE t (a INT, b INT) PARTITION BY RANGE COLUMNS (a) (PARTITION p0 VALUES LESS THAN (10))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 1488 HY000 Field in list of fields for partition function not found in table
> exec
| ALTER TABLE t CHANGE a z INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `z` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY RANGE  COLUMNS(`z`)
| (PARTITION `p0` VALUES LESS THAN (10) ENGINE = InnoDB)

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT)_WITH_SYSTEM_VERSIONING;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_BIGINT;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_WITHOUT_SYSTEM_VERSIONING default#1
> exec
| CREATE TABLE t (a INT, b INT) WITH SYSTEM VERSIONING
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b BIGINT
< error
| 4119 HY000 Not allowed for system-versioned `test`.`t`. Change @@system_versioning_alter_history to proceed with ALTER.
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT WITHOUT SYSTEM VERSIONING
< error
| 4119 HY000 Not allowed for system-versioned `test`.`t`. Change @@system_versioning_alter_history to proceed with ALTER.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci WITH SYSTEM VERSIONING

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_CONSTRAINT_c_CHECK_(a_>_0));_ALTER_TABLE_t_DROP_CONSTRAINT_c,_ADD_CONSTRAINT_c_UNIQUE_(b) default#1
> exec
| CREATE TABLE t (a INT, b INT, CONSTRAINT c CHECK (a > 0))
< ok 0 0
> exec
| ALTER TABLE t DROP CONSTRAINT c, ADD CONSTRAINT c UNIQUE (b)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   UNIQUE KEY `c` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_CONSTRAINT_c_CHECK_(a_>_0),_UNIQUE_KEY_d_(a));_ALTER_TABLE_t_RENAME_KEY_d_TO_c default#1
> exec
| CREATE TABLE t (a INT, b INT, CONSTRAINT c CHECK (a > 0), UNIQUE KEY d (a))
< ok 0 0
> exec
| ALTER TABLE t RENAME KEY d TO c
< error
| 1826 HY000 Duplicate CHECK constraint name 'c'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   UNIQUE KEY `d` (`a`),
|   CONSTRAINT `c` CHECK (`a` > 0)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_PRIMARY_KEY_(a));_ALTER_TABLE_t_ADD_PRIMARY_KEY_IF_NOT_EXISTS_(a),_ALGORITHM=INSTANT;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_IF_NOT_EXISTS_(a),_ALGORITHM=INSTANT;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(a,_b),_ALGORITHM=INSTANT;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_IF_NOT_EXISTS_(b) default#1
> exec
| CREATE TABLE t (a INT, b INT, PRIMARY KEY (a))
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY IF NOT EXISTS (a), ALGORITHM=INSTANT
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY IF NOT EXISTS (a), ALGORITHM=INSTANT
< error
| 1846 0A000 ALGORITHM=INSTANT is not supported. Reason: Dropping a primary key is not allowed without also adding a new primary key. Try ALGORITHM=COPY
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (a, b), ALGORITHM=INSTANT
< error
| 1845 0A000 ALGORITHM=INSTANT is not supported for this operation. Try ALGORITHM=INPLACE
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY IF NOT EXISTS (b)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_(b)_PARTITIONS_2;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_b default#1
> exec
| CREATE TABLE t (a INT, b INT, PRIMARY KEY (a, b)) PARTITION BY KEY (b) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN b TO b
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) NOT NULL,
|   PRIMARY KEY (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY KEY (`b`)
| PARTITIONS 2

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT,_PRIMARY_KEY_(a,_b));_ALTER_TABLE_t_DROP_COLUMN_a,_ADD_COLUMN_a_INT default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT, PRIMARY KEY (a, b))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, ADD COLUMN a INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) NOT NULL,
|   `c` int(11) DEFAULT NULL,
|   `a` int(11) NOT NULL,
|   PRIMARY KEY (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_b;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_z;_ALTER_TABLE_t_DROP_COLUMN_z;_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN b TO b
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN b TO z
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN z
< error
| 1072 42000 Key column 'z' doesn't exist in table
> exec
| ALTER TABLE t REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `z` int(11) NOT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`a`,`z`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT,_d_INT,_e_INT,_f_INT,_g_INT,_h_INT);_ALTER_TABLE_t_SEQUENCE_=_1 default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT, d INT, e INT, f INT, g INT, h INT)
< ok 0 0
> exec
| ALTER TABLE t SEQUENCE = 1
< error
| 4086 HY000 Sequence 'test.t' table structure is invalid (a)
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   `d` int(11) DEFAULT NULL,
|   `e` int(11) DEFAULT NULL,
|   `f` int(11) DEFAULT NULL,
|   `g` int(11) DEFAULT NULL,
|   `h` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_ADD_UNIQUE_u_(a);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE u (a)
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function
> exec
| ALTER TABLE t REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) NOT NULL,
|   `c` int(11) NOT NULL,
|   PRIMARY KEY (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_ADD_UNIQUE_u_(a,_b),_ADD_UNIQUE_w_(a,_b,_c);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_DROP_KEY_u;_ALTER_TABLE_t_ADD_PRIMARY_KEY_(a);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE u (a, b), ADD UNIQUE w (a, b, c)
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, DROP KEY u
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY (a)
< ok 0 0
> exec
| ALTER TABLE t REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) NOT NULL,
|   `c` int(11) NOT NULL,
|   PRIMARY KEY (`a`),
|   UNIQUE KEY `w` (`a`,`b`,`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_ADD_UNIQUE_u_(a,_b);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(c);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(a);_ALTER_TABLE_t_DROP_PRIMARY_KEY;_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE u (a, b)
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (c)
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (a)
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY
< ok 0 0
> exec
| ALTER TABLE t REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) NOT NULL,
|   `c` int(11) NOT NULL,
|   UNIQUE KEY `u` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_DROP_COLUMN_b;_ALTER_TABLE_t_ADD_UNIQUE_u_(a);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN b
< error
| 1072 42000 Key column 'b' doesn't exist in table
> exec
| ALTER TABLE t ADD UNIQUE u (a)
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function
> exec
| ALTER TABLE t REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) NOT NULL,
|   `c` int(11) NOT NULL,
|   PRIMARY KEY (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(c),_ADD_UNIQUE_u_(a,_b);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (c), ADD UNIQUE u (a, b)
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function
> exec
| ALTER TABLE t REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) NOT NULL,
|   `c` int(11) NOT NULL,
|   PRIMARY KEY (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(c);_ALTER_TABLE_t_ADD_UNIQUE_u_(c);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (c)
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE u (c)
< ok 0 0
> exec
| ALTER TABLE t REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) NOT NULL,
|   `c` int(11) NOT NULL,
|   PRIMARY KEY (`c`),
|   UNIQUE KEY `u` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_DROP_PRIMARY_KEY;_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY
< error
| 1488 HY000 Field in list of fields for partition function not found in table
> exec
| ALTER TABLE t REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) NOT NULL,
|   `c` int(11) NOT NULL,
|   PRIMARY KEY (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_z;_CREATE_UNIQUE_INDEX_u_ON_t_(a,_z);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN b TO z
< ok 0 0
> exec
| CREATE UNIQUE INDEX u ON t (a, z)
< ok 0 0
> exec
| ALTER TABLE t REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `z` int(11) NOT NULL,
|   `c` int(11) NOT NULL,
|   PRIMARY KEY (`a`,`z`),
|   UNIQUE KEY `u` (`a`,`z`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_(a)_PARTITIONS_2;_ALTER_TABLE_t_DROP_PRIMARY_KEY;_ALTER_TABLE_t_ADD_PRIMARY_KEY_(c) default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY (a) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY (c)
< error
| 1503 HY000 A PRIMARY KEY must include all columns in the table's partitioning function
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) NOT NULL,
|   `c` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY KEY (`a`)
| PARTITIONS 2

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT_AS_(a)_VIRTUAL,_PRIMARY_KEY_(b)) default#1
> exec
| CREATE TABLE t (a INT, b INT AS (a) VIRTUAL, PRIMARY KEY (b))
< error
| 1903 HY000 Primary key cannot be defined upon a generated column
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_INT_NOT_NULL,_c_INT_NOT_NULL,_UNIQUE_u_(b),_UNIQUE_w_(b,_c))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_ADD_PRIMARY_KEY_(b,_c);_ALTER_TABLE_t_ADD_PRIMARY_KEY_(b);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT NOT NULL, c INT NOT NULL, UNIQUE u (b), UNIQUE w (b, c)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY (b, c)
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function
> exec
| ALTER TABLE t ADD PRIMARY KEY (b)
< ok 0 0
> exec
| ALTER TABLE t REMOVE PARTITIONING
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) NOT NULL,
|   `c` int(11) NOT NULL,
|   PRIMARY KEY (`b`),
|   UNIQUE KEY `u` (`b`),
|   UNIQUE KEY `w` (`b`,`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_b_TEXT);_CREATE_INDEX_x_ON_t_(b);_CREATE_UNIQUE_INDEX_y_ON_t_(b) default#1
> exec
| CREATE TABLE t (a INT, b TEXT)
< ok 0 0
> exec
| CREATE INDEX x ON t (b)
< ok 0 0
> exec
| CREATE UNIQUE INDEX y ON t (b)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` text DEFAULT NULL,
|   UNIQUE KEY `y` (`b`) USING HASH,
|   KEY `x` (`b`(768))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_d_DATETIME(3));_ALTER_TABLE_t_ADD_b_DATETIME_DEFAULT_NOW(7) default#1
> exec
| CREATE TABLE t (a INT, d DATETIME(3))
< ok 0 0
> exec
| ALTER TABLE t ADD b DATETIME DEFAULT NOW(7)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `d` datetime(3) DEFAULT NULL,
|   `b` datetime DEFAULT current_timestamp()
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_s_DATE,_e_DATE,_PERIOD_FOR_p_(s,_e));_ALTER_TABLE_t_ADD_PERIOD_FOR_q_(s,_e) default#1
> exec
| CREATE TABLE t (a INT, s DATE, e DATE, PERIOD FOR p (s, e))
< ok 0 0
> exec
| ALTER TABLE t ADD PERIOD FOR q (s, e)
< error
| 4154 HY000 Cannot specify more than one application-time period
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `s` date NOT NULL,
|   `e` date NOT NULL,
|   PERIOD FOR `p` (`s`, `e`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_s_DATE,_e_DATETIME,_PERIOD_FOR_p_(s,_e)) default#1
> exec
| CREATE TABLE t (a INT, s DATE, e DATETIME, PERIOD FOR p (s, e))
< error
| 4153 HY000 Fields of PERIOD FOR `p` have different types
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_s_INT,_e_INT,_PERIOD_FOR_p_(s,_e)) default#1
> exec
| CREATE TABLE t (a INT, s INT, e INT, PERIOD FOR p (s, e))
< error
| 1063 42000 Incorrect column specifier for column 's'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_s_TIMESTAMP(6)_GENERATED_ALWAYS_AS_ROW_START,_PERIOD_FOR_SYSTEM_TIME_(s,_s))_WITH_SYSTEM_VERSIONING default#1
> exec
| CREATE TABLE t (a INT, s TIMESTAMP(6) GENERATED ALWAYS AS ROW START, PERIOD FOR SYSTEM_TIME (s, s)) WITH SYSTEM VERSIONING
< error
| 4123 HY000 Table `t` must have at least one versioned column
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT,_s_TIMESTAMP(6)_GENERATED_ALWAYS_AS_ROW_START,_e_TIMESTAMP(6)_GENERATED_ALWAYS_AS_ROW_END,_PERIOD_FOR_SYSTEM_TIME_(e,_s))_WITH_SYSTEM_VERSIONING default#1
> exec
| CREATE TABLE t (a INT, s TIMESTAMP(6) GENERATED ALWAYS AS ROW START, e TIMESTAMP(6) GENERATED ALWAYS AS ROW END, PERIOD FOR SYSTEM_TIME (e, s)) WITH SYSTEM VERSIONING
< error
| 4126 HY000 PERIOD FOR SYSTEM_TIME must use columns `s` and `e`
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT_NULL_PRIMARY_KEY) default#1
> exec
| CREATE TABLE t (a INT NULL PRIMARY KEY)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE,_x_INT,_FOREIGN_KEY_(x)_REFERENCES_t_(a));_ALTER_TABLE_t_CHANGE_a_b_INT_NOT_NULL,_CHANGE_b_a_VARCHAR(10) default#1
> exec
| CREATE TABLE t (a INT PRIMARY KEY, b VARCHAR(10) UNIQUE, x INT, FOREIGN KEY (x) REFERENCES t (a))
< ok 0 0
> exec
| ALTER TABLE t CHANGE a b INT NOT NULL, CHANGE b a VARCHAR(10)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) NOT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `x` int(11) DEFAULT NULL,
|   PRIMARY KEY (`b`),
|   UNIQUE KEY `b` (`a`),
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `t` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_TEXT);_ALTER_TABLE_t_ADD_PRIMARY_KEY_(a);_ALTER_TABLE_t_ADD_KEY_(a(0));_CREATE_INDEX_i_ON_t_(a(0)) default#1
> exec
| CREATE TABLE t (a TEXT)
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY (a)
< error
| 1170 42000 BLOB/TEXT column 'a' used in key specification without a key length
> exec
| ALTER TABLE t ADD KEY (a(0))
< error
| 1391 HY000 Key part 'a' length cannot be 0
> exec
| CREATE INDEX i ON t (a(0))
< error
| 1391 HY000 Key part 'a' length cannot be 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` text DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_TINYINT,_b_INT,_c_BIGINT,_d_DECIMAL(10,2),_e_DATETIME(3),_f_BIT(9),_g_YEAR,_KEY_(a(1)),_KEY_(b(4)),_KEY_(c(8)),_KEY_(d(5)),_KEY_(e(7)),_KEY_(f(2)),_KEY_(g(1)));_ALTER_TABLE_t_ADD_KEY_(b(3));_ALTER_TABLE_t_ADD_KEY_(b(5));_ALTER_TABLE_t_ADD_h_ENUM('x'),_ADD_KEY_(h(1)) default#1
> exec
| CREATE TABLE t (a TINYINT, b INT, c BIGINT, d DECIMAL(10,2), e DATETIME(3), f BIT(9), g YEAR, KEY (a(1)), KEY (b(4)), KEY (c(8)), KEY (d(5)), KEY (e(7)), KEY (f(2)), KEY (g(1)))
< ok 0 0
> exec
| ALTER TABLE t ADD KEY (b(3))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> exec
| ALTER TABLE t ADD KEY (b(5))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> exec
| ALTER TABLE t ADD h ENUM('x'), ADD KEY (h(1))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` tinyint(4) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `c` bigint(20) DEFAULT NULL,
|   `d` decimal(10,2) DEFAULT NULL,
|   `e` datetime(3) DEFAULT NULL,
|   `f` bit(9) DEFAULT NULL,
|   `g` year(4) DEFAULT NULL,
|   KEY `a` (`a`),
|   KEY `b` (`b`),
|   KEY `c` (`c`),
|   KEY `d` (`d`),
|   KEY `e` (`e`),
|   KEY `f` (`f`),
|   KEY `g` (`g`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_VARCHAR(40),_b_INT,_KEY_k_(a(30),_b));_ALTER_TABLE_t_MODIFY_a_TEXT default#1
> exec
| CREATE TABLE t (a VARCHAR(40), b INT, KEY k (a(30), b))
< ok 0 0
> exec
| ALTER TABLE t MODIFY a TEXT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` text DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   KEY `k` (`a`(30),`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_VARCHAR(40),_b_INT,_KEY_k_(a(30),_b));_ALTER_TABLE_t_MODIFY_a_VARCHAR(50);_ALTER_TABLE_t_MODIFY_a_VARCHAR(30);_ALTER_TABLE_t_MODIFY_a_INT;_ALTER_TABLE_t_MODIFY_a_VARCHAR(10),_ADD_KEY_k2_(a(3));_ALTER_TABLE_t_CHANGE_a_z_INT,_ADD_KEY_k3_(z(3));_ALTER_TABLE_t_CHANGE_a_z_DATETIME default#1
> exec
| CREATE TABLE t (a VARCHAR(40), b INT, KEY k (a(30), b))
< ok 0 0
> exec
| ALTER TABLE t MODIFY a VARCHAR(50)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a VARCHAR(30)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT
< ok 0 0
> exec
| ALTER TABLE t MODIFY a VARCHAR(10), ADD KEY k2 (a(3))
< ok 0 0
> exec
| ALTER TABLE t CHANGE a z INT, ADD KEY k3 (z(3))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> exec
| ALTER TABLE t CHANGE a z DATETIME
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `z` datetime DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   KEY `k` (`z`,`b`),
|   KEY `k2` (`z`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(a_VARCHAR(5)_CHARACTER_SET_latin1,_b_VARCHAR(5)_CHARACTER_SET_utf8mb4_COLLATE_utf8mb4_bin);_CREATE_VIEW_v_AS_SELECT_1_FROM_t_WHERE_a_=_b default#1
> exec
| CREATE TABLE t (a VARCHAR(5) CHARACTER SET latin1, b VARCHAR(5) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 FROM t WHERE a = b
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` varchar(5) CHARACTER SET latin1 COLLATE latin1_swedish_ci DEFAULT NULL,
|   `b` varchar(5) CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_s_SERIAL,_ADD_COLUMN_IF_NOT_EXISTS_p_INT_NULL_PRIMARY_KEY;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_p_TEXT_PRIMARY_KEY;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_p_INT_PRIMARY_KEY,_ADD_COLUMN_q_INT_PRIMARY_KEY;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_p_INT_PRIMARY_KEY,_ADD_PRIMARY_KEY_(b);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_p_INT_PRIMARY_KEY,_ADD_PRIMARY_KEY_IF_NOT_EXISTS_(b);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_p_INT_UNIQUE,_ADD_UNIQUE_p_(b);_ALTER_TABLE_t_ADD_UNIQUE_p_(b),_ADD_COLUMN_IF_NOT_EXISTS_p_INT_UNIQUE;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_j_JSON_UNIQUE,_ADD_COLUMN_IF_NOT_EXISTS_k_TEXT_PRIMARY_KEY;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_k_TEXT_UNIQUE default#1
> exec
| CREATE TABLE t (b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS s SERIAL, ADD COLUMN IF NOT EXISTS p INT NULL PRIMARY KEY
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS p TEXT PRIMARY KEY
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS p INT PRIMARY KEY, ADD COLUMN q INT PRIMARY KEY
< error
| 1068 42000 Multiple primary key defined
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS p INT PRIMARY KEY, ADD PRIMARY KEY (b)
< error
| 1068 42000 Multiple primary key defined
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS p INT PRIMARY KEY, ADD PRIMARY KEY IF NOT EXISTS (b)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS p INT UNIQUE, ADD UNIQUE p (b)
< error
| 1061 42000 Duplicate key name 'p'
> exec
| ALTER TABLE t ADD UNIQUE p (b), ADD COLUMN IF NOT EXISTS p INT UNIQUE
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS j JSON UNIQUE, ADD COLUMN IF NOT EXISTS k TEXT PRIMARY KEY
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS k TEXT UNIQUE
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `s` bigint(20) unsigned NOT NULL AUTO_INCREMENT,
|   `p` int(11) NOT NULL,
|   `j` longtext CHARACTER SET utf8mb4 COLLATE utf8mb4_bin DEFAULT NULL CHECK (json_valid(`j`)),
|   `k` text NOT NULL,
|   PRIMARY KEY (`p`),
|   UNIQUE KEY `s` (`s`),
|   UNIQUE KEY `p` (`b`),
|   UNIQUE KEY `j` (`j`) USING HASH,
|   UNIQUE KEY `k` (`k`) USING HASH
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT);_ALTER_TABLE_t_ADD_COLUMN_c_INT,_CHANGE_c_c_BIGINT;_ALTER_TABLE_t_CHANGE_d_d_BIGINT,_ADD_COLUMN_d_INT;_ALTER_TABLE_t_ADD_COLUMN_d_INT,_CHANGE_d_e_BIGINT default#1
> exec
| CREATE TABLE t (b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN c INT, CHANGE c c BIGINT
< ok 0 0
> exec
| ALTER TABLE t CHANGE d d BIGINT, ADD COLUMN d INT
< error
| 1054 42S22 Unknown column 'd' in 't'
> exec
| ALTER TABLE t ADD COLUMN d INT, CHANGE d e BIGINT
< error
| 1054 42S22 Unknown column 'd' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `c` bigint(20) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT);_ALTER_TABLE_t_ALTER_b_SET_DEFAULT_(NOW(7)) default#1
> exec
| CREATE TABLE t (b INT)
< ok 0 0
> exec
| ALTER TABLE t ALTER b SET DEFAULT (NOW(7))
< error
| 1426 42000 Too big precision specified for 'current_timestamp'. Maximum is 6
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_ADD_COLUMN_a_INT,_ALTER_a_SET_DEFAULT_1 default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN a INT, ALTER a SET DEFAULT 1
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT 1
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_ADD_COLUMN_a_INT,_MODIFY_a_BIGINT default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN a INT, MODIFY a BIGINT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL,
|   `a` bigint(20) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_ALTER_IF_EXISTS_a_SET_DEFAULT_1,_ADD_COLUMN_a_INT default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t ALTER IF EXISTS a SET DEFAULT 1, ADD COLUMN a INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_ALTER_a_DROP_DEFAULT,_ADD_COLUMN_a_INT_NOT_NULL_DEFAULT_3 default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t ALTER a DROP DEFAULT, ADD COLUMN a INT NOT NULL DEFAULT 3
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL,
|   `a` int(11) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_ALTER_a_SET_DEFAULT_1,_ADD_COLUMN_a_INT default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t ALTER a SET DEFAULT 1, ADD COLUMN a INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT 1
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_ALTER_a_SET_DEFAULT_1,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t ALTER a SET DEFAULT 1, RENAME COLUMN b TO a
< error
| 1054 42S22 Unknown column 'a' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_ALTER_b_SET_DEFAULT_1,_DROP_COLUMN_b,_ADD_COLUMN_b_INT default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t ALTER b SET DEFAULT 1, DROP COLUMN b, ADD COLUMN b INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `z` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT 1
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_ALTER_b_SET_DEFAULT_1,_DROP_COLUMN_b,_ADD_COLUMN_c_INT default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t ALTER b SET DEFAULT 1, DROP COLUMN b, ADD COLUMN c INT
< error
| 1054 42S22 Unknown column 'b' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_ALTER_b_SET_DEFAULT_1,_MODIFY_b_INT default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t ALTER b SET DEFAULT 1, MODIFY b INT
< error
| 1054 42S22 Unknown column 'b' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_CHANGE_b_a_INT,_ALTER_a_SET_DEFAULT_1 default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t CHANGE b a INT, ALTER a SET DEFAULT 1
< error
| 1054 42S22 Unknown column 'a' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_CHANGE_b_a_INT,_ALTER_b_SET_DEFAULT_1 default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t CHANGE b a INT, ALTER b SET DEFAULT 1
< error
| 1054 42S22 Unknown column 'b' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_MODIFY_a_BIGINT,_ADD_COLUMN_a_INT default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a BIGINT, ADD COLUMN a INT
< error
| 1054 42S22 Unknown column 'a' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_MODIFY_b_INT,_ALTER_b_SET_DEFAULT_1 default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY b INT, ALTER b SET DEFAULT 1
< error
| 1054 42S22 Unknown column 'b' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_RENAME_COLUMN_b_TO_a,_ALTER_a_SET_DEFAULT_1 default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN b TO a, ALTER a SET DEFAULT 1
< error
| 1054 42S22 Unknown column 'a' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(b_INT,_z_INT);_ALTER_TABLE_t_RENAME_COLUMN_b_TO_a,_ALTER_b_SET_DEFAULT_1 default#1
> exec
| CREATE TABLE t (b INT, z INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN b TO a, ALTER b SET DEFAULT 1
< error
| 1054 42S22 Unknown column 'b' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_OR_REPLACE_TABLE_t_(y_INT);_DROP_TABLE_t default#1
> exec
| CREATE TABLE t (id INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE OR REPLACE TABLE t (y INT)
< ok 0 0
> exec
| DROP TABLE t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `y` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_OR_REPLACE_TEMPORARY_TABLE_t_(y_INT) default#1
> exec
| CREATE TABLE t (id INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE OR REPLACE TEMPORARY TABLE t (y INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `y` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_@x=1 default#1
> exec
| CREATE TABLE t (id INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET @x=1
< error
| 1361 HY000 Trigger's 't' is a view, temporary table or sequence
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_RENAME_TABLE_t_TO_w default#1
> exec
| CREATE TABLE t (id INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| RENAME TABLE t TO w
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_RENAME_TABLE_t_TO_w,_t_TO_z default#1
> exec
| CREATE TABLE t (id INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| RENAME TABLE t TO w, t TO z
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT);_CREATE_VIEW_v_AS_SELECT_1;_CREATE_TEMPORARY_TABLE_t_(x_INT);_RENAME_TABLE_t_TO_v default#1
> exec
| CREATE TABLE t (id INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| RENAME TABLE t TO v
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT,_FOREIGN_KEY_(id)_REFERENCES_t_(id)) default#1
> exec
| CREATE TABLE t (id INT, FOREIGN KEY (id) REFERENCES t (id))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) DEFAULT NULL,
|   KEY `id` (`id`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`id`) REFERENCES `t` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT,_a_INT,_b_INT)_PARTITION_BY_HASH_(a)_PARTITIONS_2;_ALTER_TABLE_t_ADD_COLUMN_a_INT,_DROP_COLUMN_a default#1
> exec
| CREATE TABLE t (id INT, a INT, b INT) PARTITION BY HASH (a) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY HASH (`a`)
| PARTITIONS 2

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT,_a_INT,_b_INT)_PARTITION_BY_HASH_(a)_PARTITIONS_2;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT, a INT, b INT) PARTITION BY HASH (a) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY HASH (`b`)
| PARTITIONS 2

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT,_b_INT);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(id)_REFERENCES_t_(b);_ALTER_TABLE_t_ADD_COLUMN_c_INT_REFERENCES_t_(c) default#1
> exec
| CREATE TABLE t (id INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (id) REFERENCES t (b)
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> exec
| ALTER TABLE t ADD COLUMN c INT REFERENCES t (c)
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT,_b_INT);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(id)_REFERENCES_t_(id);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(b)_REFERENCES_t_(b),_ADD_INDEX_(b) default#1
> exec
| CREATE TABLE t (id INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (id) REFERENCES t (id)
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> exec
| ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES t (b), ADD INDEX (b)
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_ALTER_TABLE_t_ADD_COLUMN_y_INT,_ADD_KEY_(x) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN y INT, ADD KEY (x)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL,
|   `y` int(11) DEFAULT NULL,
|   KEY `x` (`x`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_ALTER_TABLE_t_RENAME_TO_v;_ALTER_TABLE_v_RENAME_TO_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME TO v
< ok 0 0
> exec
| ALTER TABLE v RENAME TO t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_ALTER_TABLE_t_RENAME_TO_w default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME TO w
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_INDEX_i_ON_t_(x) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE INDEX i ON t (x)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL,
|   KEY `i` (`x`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TABLE_t_(y_INT) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE TABLE t (y INT)
< error
| 1050 42S01 Table 't' already exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TEMPORARY_TABLE_IF_NOT_EXISTS_t_(y_INT) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE IF NOT EXISTS t (y INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TEMPORARY_TABLE_t_(y_INT) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (y INT)
< error
| 1050 42S01 Table 't' already exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TEMPORARY_TABLE_v_(x_INT);_DROP_VIEW_v;_CREATE_VIEW_v_AS_SELECT_2_AS_y default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE v (x INT)
< ok 0 0
> exec
| DROP VIEW v
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 2 AS y
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_DROP_DATABASE_test;_CREATE_DATABASE_test;_USE_test;_ALTER_TABLE_t_ADD_COLUMN_y_INT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| DROP DATABASE test
< ok 2 0
> exec
| CREATE DATABASE test
< ok 1 0
> exec
| USE test
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN y INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL,
|   `y` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_DROP_TABLE_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| DROP TABLE t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_DROP_TEMPORARY_TABLE_t;_DROP_TEMPORARY_TABLE_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| DROP TEMPORARY TABLE t
< ok 0 0
> exec ^
< error
| 1051 42S02 Unknown table 'test.t'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_RENAME_TABLE_t_TO_w;_DROP_TABLE_t;_RENAME_TABLE_w_TO_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| RENAME TABLE t TO w
< ok 0 0
> exec
| DROP TABLE t
< ok 0 0
> exec
| RENAME TABLE w TO t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_ENUM('a'));_ALTER_TABLE_t_MODIFY_a_INT,_ALGORITHM_=_INPLACE default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a ENUM('a'))
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT, ALGORITHM = INPLACE
< error
| 1846 0A000 ALGORITHM=INPLACE is not supported. Reason: Cannot change column type. Try ALGORITHM=COPY
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` enum('a') DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_CHECK_(nosuch_>_1) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CHECK (nosuch > 1)
< error
| 1054 42S22 Unknown column 'nosuch' in 'CHECK'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_COLUMN_z_INT_AUTO_INCREMENT_UNIQUE,_ALGORITHM_=_INPLACE,_LOCK_=_NONE default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z INT AUTO_INCREMENT UNIQUE, ALGORITHM = INPLACE, LOCK = NONE
< error
| 1846 0A000 LOCK=NONE is not supported. Reason: Adding an auto-increment column requires a lock. Try LOCK=SHARED
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_COLUMN_z_INT_AUTO_INCREMENT_UNIQUE,_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z INT AUTO_INCREMENT UNIQUE, ALGORITHM = INSTANT
< error
| 1845 0A000 ALGORITHM=INSTANT is not supported for this operation. Try ALGORITHM=INPLACE
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_CONSTRAINT_c_CHECK_(a_<_NOW()) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT c CHECK (a < NOW())
< error
| 1901 HY000 Function or expression 'current_timestamp()' cannot be used in the CHECK clause of `c`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_CONSTRAINT_c_CHECK_(a_<_UNIX_TIMESTAMP()) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT c CHECK (a < UNIX_TIMESTAMP())
< error
| 1901 HY000 Function or expression 'unix_timestamp()' cannot be used in the CHECK clause of `c`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_CONSTRAINT_c_CHECK_(a_<_USER()) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT c CHECK (a < USER())
< error
| 1901 HY000 Function or expression 'user()' cannot be used in the CHECK clause of `c`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_CONSTRAINT_c_CHECK_(a_<_UUID()) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT c CHECK (a < UUID())
< error
| 1901 HY000 Function or expression 'uuid()' cannot be used in the CHECK clause of `c`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_g_DATETIME_AS_(NOW())_STORED default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g DATETIME AS (NOW()) STORED
< error
| 1901 HY000 Function or expression 'current_timestamp()' cannot be used in the GENERATED ALWAYS AS clause of `g`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_g_INT_AS_(@@sql_mode)_STORED default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g INT AS (@@sql_mode) STORED
< error
| 1901 HY000 Function or expression '@@sql_mode' cannot be used in the GENERATED ALWAYS AS clause of `g`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_g_INT_AS_(@x)_STORED default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g INT AS (@x) STORED
< error
| 1901 HY000 Function or expression '@x' cannot be used in the GENERATED ALWAYS AS clause of `g`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_g_INT_AS_(RAND())_STORED default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g INT AS (RAND()) STORED
< error
| 1901 HY000 Function or expression 'rand()' cannot be used in the GENERATED ALWAYS AS clause of `g`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_g_INT_AS_(nosuch) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g INT AS (nosuch)
< error
| 1054 42S22 Unknown column 'nosuch' in 'GENERATED ALWAYS AS'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_g_INT_DEFAULT_(nosuch) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g INT DEFAULT (nosuch)
< error
| 1054 42S22 Unknown column 'nosuch' in 'DEFAULT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_g_VARCHAR(50)_AS_(USER())_STORED default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g VARCHAR(50) AS (USER()) STORED
< error
| 1901 HY000 Function or expression 'user()' cannot be used in the GENERATED ALWAYS AS clause of `g`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_COMMENT_'x',_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', ALGORITHM = INSTANT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci COMMENT='x'

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_DROP_COLUMN_a,_ADD_KEY_k_(a) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, ADD KEY k (a)
< error
| 1072 42000 Key column 'a' doesn't exist in table
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(id)_IGNORED;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(a)_IGNORED default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (id) IGNORED
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (a) IGNORED
< error
| 4174 HY000 A primary key cannot be marked as IGNORE
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_1_AS_b,_'2345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789'_FROM_t_WHERE_? default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS b, '2345678901234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890123456789' FROM t WHERE ?
< error
| 1064 42000 …near '?' at line 1
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_?,_'1234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890'_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT ?, '1234567890123456789012345678901234567890123456789012345678901234567890123456789012345678901234567890' FROM t
< error
| 1064 42000 …near '?, '1234567890123456789012345678901234567890123456789012345678901234567890123...' at line 1
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_SUM(a)_OVER_(ORDER_BY_nosuch)_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT SUM(a) OVER (ORDER BY nosuch) FROM t
< error
| 1054 42S22 Unknown column 'nosuch' in 'ORDER BY'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_SUM(a)_OVER_(PARTITION_BY_nosuch)_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT SUM(a) OVER (PARTITION BY nosuch) FROM t
< error
| 1054 42S22 Unknown column 'nosuch' in 'GROUP BY'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_a_AS_q_FROM_t_HAVING_(SELECT_nosuch_FROM_t)_>_1 default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a AS q FROM t HAVING (SELECT nosuch FROM t) > 1
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_a_AS_q_FROM_t_HAVING_(SELECT_q_FROM_t)_>_1 default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a AS q FROM t HAVING (SELECT q FROM t) > 1
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_a_FROM_t_GROUP_BY_nosuch default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a FROM t GROUP BY nosuch
< error
| 1054 42S22 Unknown column 'nosuch' in 'GROUP BY'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_a_FROM_t_HAVING_nosuch_>_1 default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a FROM t HAVING nosuch > 1
< error
| 1054 42S22 Unknown column 'nosuch' in 'HAVING'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_a_FROM_t_ORDER_BY_nosuch default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a FROM t ORDER BY nosuch
< error
| 1054 42S22 Unknown column 'nosuch' in 'ORDER BY'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_a_FROM_t_UNION_SELECT_a_FROM_t_ORDER_BY_nosuch default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a FROM t UNION SELECT a FROM t ORDER BY nosuch
< error
| 1054 42S22 Unknown column 'nosuch' in 'ORDER BY'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_a_FROM_t_WHERE_(SELECT_nosuch_FROM_t)_>_1 default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a FROM t WHERE (SELECT nosuch FROM t) > 1
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_a_FROM_t_t1_JOIN_t_t2 default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a FROM t t1 JOIN t t2
< error
| 1052 23000 Column 'a' in SELECT is ambiguous
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_nosuch default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT nosuch
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_t.nosuch_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT t.nosuch FROM t
< error
| 1054 42S22 Unknown column 't.nosuch' in 'SELECT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_test.t.nosuch_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT test.t.nosuch FROM t
< error
| 1054 42S22 Unknown column 'test.t.nosuch' in 'SELECT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_x.*_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT x.* FROM t
< error
| 1051 42S02 Unknown table 'test.x'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_CREATE_VIEW_v_AS_SELECT_x.a_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT x.a FROM t
< error
| 1054 42S22 Unknown column 'x.a' in 'SELECT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_t_DROP_COLUMN_a,_CHANGE_id_a_INT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, CHANGE id a INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_t_DROP_COLUMN_a,_DROP_INDEX_i,_ADD_COLUMN_a_INT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, DROP INDEX i, ADD COLUMN a INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_t_DROP_COLUMN_a,_RENAME_COLUMN_id_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, RENAME COLUMN id TO a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_t_DROP_KEY_i,_ADD_KEY_i_(a,_id),_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE t DROP KEY i, ADD KEY i (a, id), ALGORITHM = INSTANT
< error
| 1846 0A000 ALGORITHM=INSTANT is not supported. Reason: ADD INDEX. Try ALGORITHM=NOCOPY
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_t_DROP_KEY_i,_ADD_KEY_j_(a),_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE t DROP KEY i, ADD KEY j (a), ALGORITHM = INSTANT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `j` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_t_DROP_KEY_i,_ADD_UNIQUE_KEY_i_(a),_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE t DROP KEY i, ADD UNIQUE KEY i (a), ALGORITHM = INSTANT
< error
| 1846 0A000 ALGORITHM=INSTANT is not supported. Reason: ADD INDEX. Try ALGORITHM=NOCOPY
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(a),_ALGORITHM_=_NOCOPY default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (a), ALGORITHM = NOCOPY
< error
| 1845 0A000 ALGORITHM=NOCOPY is not supported for this operation. Try ALGORITHM=INPLACE
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(id),_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (id), ALGORITHM = INSTANT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(id)_IGNORED default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (id) IGNORED
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_CHECK_(a_>_0),_ALGORITHM_=_INSTANT;_ALTER_TABLE_t_ADD_CHECK_(a_>_0),_ALGORITHM_=_INPLACE;_ALTER_TABLE_t_ADD_KEY_(a),_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CHECK (a > 0), ALGORITHM = INSTANT
< error
| 1845 0A000 ALGORITHM=INSTANT is not supported for this operation. Try ALGORITHM=COPY
> exec
| ALTER TABLE t ADD CHECK (a > 0), ALGORITHM = INPLACE
< error
| 1845 0A000 ALGORITHM=INPLACE is not supported for this operation. Try ALGORITHM=COPY
> exec
| ALTER TABLE t ADD KEY (a), ALGORITHM = INSTANT
< error
| 1846 0A000 ALGORITHM=INSTANT is not supported. Reason: ADD INDEX. Try ALGORITHM=NOCOPY
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_CHECK_(a_>_0);_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CHECK (a > 0)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   CONSTRAINT `CONSTRAINT_1` CHECK (`b` > 0)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_a_INT,_DROP_COLUMN_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_c_INT,_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(c)_PARTITION_BY_HASH_(c)_PARTITIONS_2 default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN c INT, DROP PRIMARY KEY, ADD PRIMARY KEY (c) PARTITION BY HASH (c) PARTITIONS 2
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `c` int(11) NOT NULL,
|   PRIMARY KEY (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY HASH (`c`)
| PARTITIONS 2

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_g_INT_AS_(a_+_1);_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN g INT AS (a + 1)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   `g` int(11) GENERATED ALWAYS AS (`b` + 1) VIRTUAL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_z_INT,_ADD_COLUMN_y_INT_AFTER_z,_MODIFY_a_INT_AFTER_y default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z INT, ADD COLUMN y INT AFTER z, MODIFY a INT AFTER y
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL,
|   `y` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_z_INT,_DROP_COLUMN_z default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z INT, DROP COLUMN z
< error
| 1091 42000 Can't DROP COLUMN `z`; check that it exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_CONSTRAINT_k_CHECK_(a_<_b);_ALTER_TABLE_t_RENAME_COLUMN_a_TO_z,_DROP_COLUMN_b;_ALTER_TABLE_t_DROP_COLUMN_a,_DROP_COLUMN_b;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_y,_RENAME_COLUMN_a_TO_z default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT k CHECK (a < b)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO z, DROP COLUMN b
< error
| 1054 42S22 Unknown column 'b' in 'CHECK'
> exec
| ALTER TABLE t DROP COLUMN a, DROP COLUMN b
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN b TO y, RENAME COLUMN a TO z
< error
| 1054 42S22 Unknown column 'b' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_CONSTRAINT_k_CHECK_(a_>_@x);_ALTER_TABLE_t_ADD_CONSTRAINT_k_CHECK_(a_>_CURRENT_TIMESTAMP) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT k CHECK (a > @x)
< error
| 1901 HY000 Function or expression '@x' cannot be used in the CHECK clause of `k`
> exec
| ALTER TABLE t ADD CONSTRAINT k CHECK (a > CURRENT_TIMESTAMP)
< error
| 1901 HY000 Function or expression 'current_timestamp()' cannot be used in the CHECK clause of `k`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_PRIMARY_KEY_(a),_DROP_PRIMARY_KEY default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY (a), DROP PRIMARY KEY
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_UNIQUE_KEY_u_(a);_ALTER_TABLE_t_ADD_CONSTRAINT_u_UNIQUE_(b),_DROP_CONSTRAINT_u default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE KEY u (a)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT u UNIQUE (b), DROP CONSTRAINT u
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `u` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_c_CHAR(5)_CHARACTER_SET_utf8_COLLATE_latin1_bin;_ALTER_TABLE_t_MODIFY_a_CHAR(5)_CHARACTER_SET_latin1_COLLATE_utf8mb4_bin;_CREATE_TABLE_u_(a_INT)_CHARSET_latin1_COLLATE_utf8mb4_bin;_CREATE_TABLE_u_(a_CHAR(5)_CHARACTER_SET_latin1_COLLATE_utf8mb4_bin) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD c CHAR(5) CHARACTER SET utf8 COLLATE latin1_bin
< error
| 1253 42000 COLLATION 'latin1_bin' is not valid for CHARACTER SET 'utf8mb3'
> exec
| ALTER TABLE t MODIFY a CHAR(5) CHARACTER SET latin1 COLLATE utf8mb4_bin
< error
| 1253 42000 COLLATION 'utf8mb4_bin' is not valid for CHARACTER SET 'latin1'
> exec
| CREATE TABLE u (a INT) CHARSET latin1 COLLATE utf8mb4_bin
< error
| 1253 42000 COLLATION 'utf8mb4_bin' is not valid for CHARACTER SET 'latin1'
> exec
| CREATE TABLE u (a CHAR(5) CHARACTER SET latin1 COLLATE utf8mb4_bin)
< error
| 1253 42000 COLLATION 'utf8mb4_bin' is not valid for CHARACTER SET 'latin1'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_g_DOUBLE_AS_(RAND()_+_NOW());_ALTER_TABLE_t_ADD_g_DATETIME_AS_(CURRENT_TIMESTAMP);_ALTER_TABLE_t_ADD_g_TIME_AS_(CURRENT_TIME);_ALTER_TABLE_t_ADD_g_DATE_AS_(CURRENT_DATE()) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g DOUBLE AS (RAND() + NOW())
< ok 0 0
> exec
| ALTER TABLE t ADD g DATETIME AS (CURRENT_TIMESTAMP)
< error
| 1060 42S21 Duplicate column name 'g'
> exec
| ALTER TABLE t ADD g TIME AS (CURRENT_TIME)
< error
| 1060 42S21 Duplicate column name 'g'
> exec
| ALTER TABLE t ADD g DATE AS (CURRENT_DATE())
< error
| 1060 42S21 Duplicate column name 'g'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `g` double GENERATED ALWAYS AS (rand() + current_timestamp()) VIRTUAL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_g_INT_AS_(a_+_1),_ADD_h_INT_AS_(g_+_1);_ALTER_TABLE_t_DROP_COLUMN_g,_MODIFY_h_INT;_ALTER_TABLE_t_DROP_COLUMN_g,_DROP_COLUMN_h,_DROP_COLUMN_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g INT AS (a + 1), ADD h INT AS (g + 1)
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN g, MODIFY h INT
< error
| 1907 HY000 This is not yet supported for generated columns
> exec
| ALTER TABLE t DROP COLUMN g, DROP COLUMN h, DROP COLUMN a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_g_INT_AS_(a_+_1);_ALTER_TABLE_t_DROP_COLUMN_a;_ALTER_TABLE_t_CHANGE_a_z_INT;_ALTER_TABLE_t_DROP_COLUMN_a,_ADD_COLUMN_a_INT;_ALTER_TABLE_t_DROP_COLUMN_a,_DROP_COLUMN_g default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g INT AS (a + 1)
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 1054 42S22 Unknown column 'a' in 'GENERATED ALWAYS AS'
> exec
| ALTER TABLE t CHANGE a z INT
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, ADD COLUMN a INT
< error
| 1091 42000 Can't DROP COLUMN `a`; check that it exists
> exec
| ALTER TABLE t DROP COLUMN a, DROP COLUMN g
< error
| 1091 42000 Can't DROP COLUMN `a`; check that it exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `z` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `g` int(11) GENERATED ALWAYS AS (`z` + 1) VIRTUAL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_s_TEXT,_ADD_KEY_(s);_CREATE_TABLE_u_(a_INT,_s_BLOB,_KEY_(a,_s));_CREATE_TEMPORARY_TABLE_u_(a_INT)_TABLESPACE_innodb_file_per_table default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD s TEXT, ADD KEY (s)
< ok 0 0
> exec
| CREATE TABLE u (a INT, s BLOB, KEY (a, s))
< error
| 1071 42000 Specified key was too long; max key length is 3072 bytes
> exec
| CREATE TEMPORARY TABLE u (a INT) TABLESPACE innodb_file_per_table
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `s` text DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `s` (`s`(768))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_ts_TIMESTAMP_NULL default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD ts TIMESTAMP NULL
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_CHANGE_a_z_INT_UNIQUE_KEY default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t CHANGE a z INT UNIQUE KEY
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `z` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `z` (`z`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_CONVERT_TO_CHARACTER_SET_utf8mb4_COLLATE_latin1_bin;_ALTER_TABLE_t_CONVERT_TO_CHARACTER_SET_DEFAULT_COLLATE_latin1_bin;_ALTER_TABLE_t_DEFAULT_CHARACTER_SET_UTF8_COLLATE_LATIN1_bin default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t CONVERT TO CHARACTER SET utf8mb4 COLLATE latin1_bin
< error
| 1253 42000 COLLATION 'latin1_bin' is not valid for CHARACTER SET 'utf8mb4'
> exec
| ALTER TABLE t CONVERT TO CHARACTER SET DEFAULT COLLATE latin1_bin
< error
| 1253 42000 COLLATION 'latin1_bin' is not valid for CHARACTER SET 'utf8mb4'
> exec
| ALTER TABLE t DEFAULT CHARACTER SET UTF8 COLLATE LATIN1_bin
< error
| 1253 42000 COLLATION 'latin1_bin' is not valid for CHARACTER SET 'utf8mb3'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_DROP_COLUMN_id,_ADD_COLUMN_id_INT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN id, ADD COLUMN id INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `id` int(11) NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_CHANGE_a_a_INT_PRIMARY_KEY,_ADD_PRIMARY_KEY_(b) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, CHANGE a a INT PRIMARY KEY, ADD PRIMARY KEY (b)
< error
| 1068 42000 Multiple primary key defined
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_MODIFY_a_INT_PRIMARY_KEY default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, MODIFY a INT PRIMARY KEY
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_MODIFY_a_INT_PRIMARY_KEY,_MODIFY_b_INT_PRIMARY_KEY default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, MODIFY a INT PRIMARY KEY, MODIFY b INT PRIMARY KEY
< error
| 1068 42000 Multiple primary key defined
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_MODIFY_a_INT_AFTER_z,_ADD_COLUMN_z_INT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT AFTER z, ADD COLUMN z INT
< error
| 1054 42S22 Unknown column 'z' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_MODIFY_a_INT_AS_(id_+_1)_STORED default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT AS (id + 1) STORED
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) GENERATED ALWAYS AS (`id` + 1) STORED,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_MODIFY_a_INT_AS_(id_+_1)_VIRTUAL default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT AS (id + 1) VIRTUAL
< error
| 1907 HY000 This is not yet supported for generated columns
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_MODIFY_a_INT_PRIMARY_KEY default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT PRIMARY KEY
< error
| 1068 42000 Multiple primary key defined
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_MODIFY_a_INT_UNIQUE;_ALTER_TABLE_t_MODIFY_a_INT_UNIQUE default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT UNIQUE
< ok 0 0
> exec ^
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `a` (`a`),
|   UNIQUE KEY `a_2` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_RENAME_COLUMN_a_TO_c,_ADD_KEY_k_(a) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO c, ADD KEY k (a)
< error
| 1072 42000 Key column 'a' doesn't exist in table
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_RENAME_COLUMN_a_TO_c,_MODIFY_a_BIGINT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO c, MODIFY a BIGINT
< error
| 1054 42S22 Unknown column 'a' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_RENAME_COLUMN_a_TO_c,_MODIFY_c_BIGINT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO c, MODIFY c BIGINT
< error
| 1054 42S22 Unknown column 'c' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_RENAME_COLUMN_id_TO_i2_PARTITION_BY_HASH_(i2)_PARTITIONS_2 default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN id TO i2 PARTITION BY HASH (i2) PARTITIONS 2
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `i2` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`i2`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY HASH (`i2`)
| PARTITIONS 2

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_TABLE_u_(a_INT_DEFAULT_(?));_CREATE_VIEW_v_AS_SELECT_a,_?_AS_x_FROM_t_WHERE_a_<>_'xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx' default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE TABLE u (a INT DEFAULT (?))
< error
| 1064 42000 …near '?))' at line 1
> exec
| CREATE VIEW v AS
| SELECT a,
| ? AS x FROM t WHERE a <> 'xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx'
< error
| 1064 42000 …near '? AS x FROM t WHERE a <> 'xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx...' at line 3
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_TABLE_u_(a_VARCHAR(20),_CHECK_(a_<>_'(select_one)')) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE TABLE u (a VARCHAR(20), CHECK (a <> '(select one)'))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_RENAME_TABLE_v_TO_nosuch.v default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| RENAME TABLE v TO nosuch.v
< error
| 1450 HY000 Changing schema from 'test' to 'nosuch' is not allowed
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_? default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT ?
< error
| 1064 42000 …near '?' at line 1
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_ROW_NUMBER()_OVER_(ROWS_BETWEEN_1_FOLLOWING_AND_CURRENT_ROW)_AS_n_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN 1 FOLLOWING AND CURRENT ROW) AS n FROM t
< error
| 4017 HY000 Window frame is not allowed with 'row_number'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_ROW_NUMBER()_OVER_(ROWS_BETWEEN_1_PRECEDING_AND_2_PRECEDING)_AS_n_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN 1 PRECEDING AND 2 PRECEDING) AS n FROM t
< error
| 4017 HY000 Window frame is not allowed with 'row_number'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_ROW_NUMBER()_OVER_(ROWS_BETWEEN_CURRENT_ROW_AND_1_PRECEDING)_AS_n_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN CURRENT ROW AND 1 PRECEDING) AS n FROM t
< error
| 4017 HY000 Window frame is not allowed with 'row_number'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_a_FROM_t_WHERE_nosuch_=_1;_CREATE_VIEW_v_AS_SELECT_nosuch_FROM_t;_CREATE_VIEW_v_AS_SELECT_x.a_FROM_t_x_JOIN_t_y_ON_x.id_=_y.nosuch;_CREATE_VIEW_v_AS_SELECT_a_FROM_t_WHERE_a_IN_(SELECT_nosuch_FROM_t) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a FROM t WHERE nosuch = 1
< error
| 1054 42S22 Unknown column 'nosuch' in 'WHERE'
> exec
| CREATE VIEW v AS SELECT nosuch FROM t
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> exec
| CREATE VIEW v AS SELECT x.a FROM t x JOIN t y ON x.id = y.nosuch
< error
| 1054 42S22 Unknown column 'y.nosuch' in 'ON'
> exec
| CREATE VIEW v AS SELECT a FROM t WHERE a IN (SELECT nosuch FROM t)
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_SET_SESSION_innodb_strict_mode_=_0;_ALTER_TABLE_t_COMPRESSION_=_'y' default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| SET SESSION innodb_strict_mode = 0
< ok 0 0
> exec
| ALTER TABLE t COMPRESSION = 'y'
< error
| 1911 HY000 Unknown option 'COMPRESSION'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_SET_SESSION_innodb_strict_mode_=_0;_ALTER_TABLE_t_ROW_FORMAT_=_FIXED;_ALTER_TABLE_t_ROW_FORMAT_=_COMPACT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| SET SESSION innodb_strict_mode = 0
< ok 0 0
> exec
| ALTER TABLE t ROW_FORMAT = FIXED
< ok 0 0
> exec
| ALTER TABLE t ROW_FORMAT = COMPACT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci ROW_FORMAT=COMPACT

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_g_INT_AS_(a_+_1));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, g INT AS (a + 1))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   `g` int(11) GENERATED ALWAYS AS (`b` + 1) VIRTUAL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_COLUMN_a_INT,_DROP_COLUMN_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_COLUMN_a_INT_AFTER_c,_DROP_COLUMN_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN a INT AFTER c, DROP COLUMN a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_COLUMN_b_INT,_CHANGE_b_z_INT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN b INT, CHANGE b z INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`z`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_COLUMN_b_INT,_RENAME_COLUMN_b_TO_z default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN b INT, RENAME COLUMN b TO z
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `z` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`z`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_INDEX_i_(c),_DROP_INDEX_i default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX i (c), DROP INDEX i
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `j` (`b`),
|   KEY `k` (`c`),
|   KEY `i` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_INDEX_i_(c),_RENAME_INDEX_i_TO_z default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX i (c), RENAME INDEX i TO z
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `z` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`),
|   KEY `i` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_CHANGE_a_b_BIGINT,_DROP_COLUMN_b default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t CHANGE a b BIGINT, DROP COLUMN b
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` bigint(20) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_CHANGE_a_b_INT,_CHANGE_b_a_VARCHAR(10) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t CHANGE a b INT, CHANGE b a VARCHAR(10)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`a`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_DROP_COLUMN_b,_RENAME_COLUMN_a_TO_b default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN b, RENAME COLUMN a TO b
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_MODIFY_a_BIGINT,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t MODIFY a BIGINT, RENAME COLUMN b TO a
< error
| 1060 42S21 Duplicate column name 'a'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b
< error
| 1060 42S21 Duplicate column name 'b'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_DROP_COLUMN_b default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, DROP COLUMN b
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`a`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a,_ADD_COLUMN_x_INT_AFTER_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a, ADD COLUMN x INT AFTER a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `x` int(11) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`a`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a,_ADD_KEY_zz_(a) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a, ADD KEY zz (a)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`a`),
|   KEY `k` (`c`),
|   KEY `zz` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_c,_RENAME_COLUMN_c_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO c, RENAME COLUMN c TO a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `c` varchar(10) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`c`),
|   KEY `k` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_d default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO d
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `d` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`d`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_z,_ADD_KEY_zz_(a) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO z, ADD KEY zz (a)
< error
| 1072 42000 Key column 'a' doesn't exist in table
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_z,_RENAME_COLUMN_b_TO_z default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO z, RENAME COLUMN b TO z
< error
| 1060 42S21 Duplicate column name 'z'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_INDEX_i_TO_j default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME INDEX i TO j
< error
| 1061 42000 Duplicate key name 'j'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_INDEX_i_TO_j,_DROP_INDEX_j default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME INDEX i TO j, DROP INDEX j
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `j` (`a`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_INDEX_i_TO_j,_RENAME_INDEX_j_TO_i default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME INDEX i TO j, RENAME INDEX j TO i
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `j` (`a`),
|   KEY `i` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_INDEX_i_TO_z,_RENAME_INDEX_j_TO_z default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b), KEY k (c))
< ok 0 0
> exec
| ALTER TABLE t RENAME INDEX i TO z, RENAME INDEX j TO z
< error
| 1061 42000 Duplicate key name 'z'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_g_INT_AS_(a_+_1));_ALTER_TABLE_t_DROP_COLUMN_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, g INT AS (a + 1))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 1054 42S22 Unknown column 'a' in 'GENERATED ALWAYS AS'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `g` int(11) GENERATED ALWAYS AS (`a` + 1) VIRTUAL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_g_INT_AS_(a_+_1));_ALTER_TABLE_t_DROP_COLUMN_a,_ADD_COLUMN_a_INT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, g INT AS (a + 1))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, ADD COLUMN a INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `g` int(11) GENERATED ALWAYS AS (`a` + 1) VIRTUAL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_g_INT_AS_(a_+_1));_ALTER_TABLE_t_DROP_COLUMN_a,_DROP_COLUMN_g default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, g INT AS (a + 1))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, DROP COLUMN g
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_g_INT_AS_(a_+_1));_ALTER_TABLE_t_DROP_COLUMN_a,_MODIFY_g_INT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, g INT AS (a + 1))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, MODIFY g INT
< error
| 1907 HY000 This is not yet supported for generated columns
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `g` int(11) GENERATED ALWAYS AS (`a` + 1) VIRTUAL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_g_INT_AS_(a_+_1)_STORED);_ALTER_TABLE_t_DROP_COLUMN_a,_MODIFY_g_INT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, g INT AS (a + 1) STORED)
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, MODIFY g INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `g` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_TEXT);_CREATE_FULLTEXT_INDEX_x_ON_t_(a)_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a TEXT)
< ok 0 0
> exec
| CREATE FULLTEXT INDEX x ON t (a) ALGORITHM = INSTANT
< error
| 1845 0A000 ALGORITHM=INSTANT is not supported for this operation. Try ALGORITHM=INPLACE
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` text DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_TEXT);_CREATE_INDEX_x_ON_t_(a)_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a TEXT)
< ok 0 0
> exec
| CREATE INDEX x ON t (a) ALGORITHM = INSTANT
< error
| 1846 0A000 ALGORITHM=INSTANT is not supported. Reason: ADD INDEX. Try ALGORITHM=NOCOPY
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` text DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_VARCHAR(10),_b_CHAR(5));_ALTER_TABLE_t_MODIFY_a_BIGINT_DEFAULT_5,_MODIFY_b_CHAR(6),_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a VARCHAR(10), b CHAR(5))
< ok 0 0
> exec
| ALTER TABLE t MODIFY a BIGINT DEFAULT 5, MODIFY b CHAR(6), ALGORITHM = INSTANT
< error
| 1846 0A000 ALGORITHM=INSTANT is not supported. Reason: Cannot change column type. Try ALGORITHM=COPY
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `b` char(5) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_VARCHAR(10),_b_CHAR(5));_ALTER_TABLE_t_MODIFY_a_CHAR(10),_ALGORITHM_=_INPLACE default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a VARCHAR(10), b CHAR(5))
< ok 0 0
> exec
| ALTER TABLE t MODIFY a CHAR(10), ALGORITHM = INPLACE
< error
| 1846 0A000 ALGORITHM=INPLACE is not supported. Reason: Cannot change column type. Try ALGORITHM=COPY
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `b` char(5) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_DATE_AS_(CURDATE())_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z DATE AS (CURDATE()) STORED
< error
| 1901 HY000 Function or expression 'curdate()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_DATE_AS_(UTC_DATE())_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z DATE AS (UTC_DATE()) STORED
< error
| 1901 HY000 Function or expression 'utc_date()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_INT_AS_(CONNECTION_ID())_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z INT AS (CONNECTION_ID()) STORED
< error
| 1901 HY000 Function or expression 'connection_id()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_INT_AS_(UNIX_TIMESTAMP())_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z INT AS (UNIX_TIMESTAMP()) STORED
< error
| 1901 HY000 Function or expression 'unix_timestamp()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_INT_AS_(UUID_SHORT())_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z INT AS (UUID_SHORT()) STORED
< error
| 1901 HY000 Function or expression 'uuid_short()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_INT_AS_(a_+_RAND(1))_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z INT AS (a + RAND(1)) STORED
< error
| 1901 HY000 Function or expression 'rand()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_VARCHAR(20000)_CHARACTER_SET_utf8mb4 default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z VARCHAR(20000) CHARACTER SET utf8mb4
< error
| 1074 42000 Column length too big for column 'z' (max = 16383); use BLOB or TEXT instead
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_VARCHAR(40)_AS_(CURRENT_USER())_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z VARCHAR(40) AS (CURRENT_USER()) STORED
< error
| 1901 HY000 Function or expression 'current_user()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_VARCHAR(40)_AS_(DATABASE())_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z VARCHAR(40) AS (DATABASE()) STORED
< error
| 1901 HY000 Function or expression 'database()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_VARCHAR(40)_AS_(SYS_GUID())_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z VARCHAR(40) AS (SYS_GUID()) STORED
< error
| 1901 HY000 Function or expression 'sys_guid()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_VARCHAR(40)_AS_(USER())_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z VARCHAR(40) AS (USER()) STORED
< error
| 1901 HY000 Function or expression 'user()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_COLUMN_z_VARCHAR(40)_AS_(VERSION())_STORED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN z VARCHAR(40) AS (VERSION()) STORED
< error
| 1901 HY000 Function or expression 'version()' cannot be used in the GENERATED ALWAYS AS clause of `z`
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ADD_UNIQUE_KEY_uq_(s);_ALTER_TABLE_t_DROP_CONSTRAINT_uq default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE KEY uq (s)
< ok 0 0
> exec
| ALTER TABLE t DROP CONSTRAINT uq
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_ENGINE_=_nope;_ALTER_TABLE_t_CONVERT_TO_CHARACTER_SET_nope;_ALTER_TABLE_t_CONVERT_TO_CHARACTER_SET_latin1_COLLATE_utf8mb4_bin;_ALTER_TABLE_t_ADD_INDEX_i2_(s),_ALGORITHM_=_INSTANT;_ALTER_TABLE_t_ADD_a2_CHAR_ASCII_COLLATE_utf8mb4_bin;_ALTER_TABLE_t_ADD_a2_CHAR_ASCII_COLLATE_BINARY;_ALTER_TABLE_t_ADD_a2_CHAR_CHARACTER_SET_latin1_COLLATE_latin1_bin default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t ENGINE = nope
< error
| 1286 42000 Unknown storage engine 'nope'
> exec
| ALTER TABLE t CONVERT TO CHARACTER SET nope
< error
| 1115 42000 Unknown character set: 'nope'
> exec
| ALTER TABLE t CONVERT TO CHARACTER SET latin1 COLLATE utf8mb4_bin
< error
| 1253 42000 COLLATION 'utf8mb4_bin' is not valid for CHARACTER SET 'latin1'
> exec
| ALTER TABLE t ADD INDEX i2 (s), ALGORITHM = INSTANT
< error
| 1846 0A000 ALGORITHM=INSTANT is not supported. Reason: ADD INDEX. Try ALGORITHM=NOCOPY
> exec
| ALTER TABLE t ADD a2 CHAR ASCII COLLATE utf8mb4_bin
< error
| 1253 42000 COLLATION 'utf8mb4_bin' is not valid for CHARACTER SET 'latin1'
> exec
| ALTER TABLE t ADD a2 CHAR ASCII COLLATE BINARY
< error
| 1253 42000 COLLATION 'binary' is not valid for CHARACTER SET 'latin1'
> exec
| ALTER TABLE t ADD a2 CHAR CHARACTER SET latin1 COLLATE latin1_bin
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   `a2` char(1) CHARACTER SET latin1 COLLATE latin1_bin DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_ALTER_TABLE_t_MODIFY_s_VARCHAR(100),_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| ALTER TABLE t MODIFY s VARCHAR(100), ALGORITHM = INSTANT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(100) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_CREATE_TABLE_parent_(id_int_PRIMARY_KEY,_email_varchar(100));_CREATE_VIEW_v2_AS_SELECT_nope.a_FROM_t_AS_x,_parent;_CREATE_VIEW_v2_AS_SELECT_a_FROM_t_WHERE_dt_>_CURRENT_DATE_-_INTERVAL_1_DAY_AND_ts_<_NOW()_AND_a_>_(SELECT_MAX(id)_FROM_parent) default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| CREATE TABLE parent (id int PRIMARY KEY, email varchar(100))
< ok 0 0
> exec
| CREATE VIEW v2 AS SELECT nope.a FROM t AS x, parent
< error
| 1054 42S22 Unknown column 'nope.a' in 'SELECT'
> exec
| CREATE VIEW v2 AS SELECT a FROM t WHERE dt > CURRENT_DATE - INTERVAL 1 DAY AND ts < NOW() AND a > (SELECT MAX(id) FROM parent)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_CREATE_TABLE_rng_(id_int_PRIMARY_KEY)_PARTITION_BY_RANGE_(id)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(20));_ALTER_TABLE_rng_EXCHANGE_PARTITION_nope_WITH_TABLE_t default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| CREATE TABLE rng (id int PRIMARY KEY) PARTITION BY RANGE (id) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20))
< ok 0 0
> exec
| ALTER TABLE rng EXCHANGE PARTITION nope WITH TABLE t
< error
| 1735 HY000 Unknown partition 'nope' in table 'rng'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_CREATE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_NEW.a_=_1;_CREATE_OR_REPLACE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_FOLLOWS_tr_SET_NEW.a_=_1 default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1
< ok 0 0
> exec
| CREATE OR REPLACE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW FOLLOWS tr SET NEW.a = 1
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_CREATE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_NEW.a_=_1;_CREATE_TRIGGER_IF_NOT_EXISTS_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_NEW.nope_=_1 default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1
< ok 0 0
> exec
| CREATE TRIGGER IF NOT EXISTS tr BEFORE INSERT ON t FOR EACH ROW SET NEW.nope = 1
< error
| 1054 42S22 Unknown column 'nope' in 'NEW'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_CREATE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_NEW.a_=_1;_CREATE_TRIGGER_tr2_BEFORE_INSERT_ON_t_FOR_EACH_ROW_PRECEDES_tr_SET_NEW.a_=_2 default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1
< ok 0 0
> exec
| CREATE TRIGGER tr2 BEFORE INSERT ON t FOR EACH ROW PRECEDES tr SET NEW.a = 2
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_CREATE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_NEW.a_=_1;_CREATE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_FOLLOWS_nope_SET_NEW.a_=_1 default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.a = 1
< ok 0 0
> exec
| CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW FOLLOWS nope SET NEW.a = 1
< error
| 4031 HY000 Referenced trigger 'nope' for the given action time and event type does not exist
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_CREATE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_NEW.nope_=_1;_CREATE_TRIGGER_tr_BEFORE_UPDATE_ON_t_FOR_EACH_ROW_SET_@x_=_OLD.nope;_CREATE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_FOLLOWS_nope_SET_NEW.a_=_1;_CREATE_TRIGGER_tr2_BEFORE_INSERT_ON_t_FOR_EACH_ROW_FOLLOWS_nope_SET_NEW.nope_=_1;_CREATE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_zzz_=_1;_CREATE_VIEW_v2_AS_SELECT_x.TRIM(LEADING_FROM_s)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_mariadb_schema.TRIM(LEADING_FROM_s),_oracle_schema.SUBSTRING(s_FROM_1)_FROM_t default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET NEW.nope = 1
< error
| 1054 42S22 Unknown column 'nope' in 'NEW'
> exec
| CREATE TRIGGER tr BEFORE UPDATE ON t FOR EACH ROW SET @x = OLD.nope
< error
| 1054 42S22 Unknown column 'nope' in 'OLD'
> exec
| CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW FOLLOWS nope SET NEW.a = 1
< error
| 4031 HY000 Referenced trigger 'nope' for the given action time and event type does not exist
> exec
| CREATE TRIGGER tr2 BEFORE INSERT ON t FOR EACH ROW FOLLOWS nope SET NEW.nope = 1
< error
| 1054 42S22 Unknown column 'nope' in 'NEW'
> exec
| CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET zzz = 1
< error
| 1193 HY000 Unknown system variable 'zzz'
> exec
| CREATE VIEW v2 AS SELECT x.TRIM(LEADING FROM s) FROM t
< error
| 1128 HY000 Function 'x.TRIM' is not defined
> exec
| CREATE VIEW v2 AS SELECT mariadb_schema.TRIM(LEADING FROM s), oracle_schema.SUBSTRING(s FROM 1) FROM t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_CREATE_VIEW_v2_AS_SELECT_nope_FROM_t;_CREATE_VIEW_v2_AS_SELECT_x.a_FROM_t_AS_y;_CREATE_VIEW_v2_AS_SELECT_ROW_NUMBER()_OVER_w_FROM_t;_CREATE_VIEW_v2_AS_SELECT_ROW_NUMBER()_OVER_(ROWS_BETWEEN_1_FOLLOWING_AND_CURRENT_ROW)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_a,_a_FROM_t;_CREATE_VIEW_v2_AS_SELECT_LINESTRING(a)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_JSON_VALUE(a,_'$')_FROM_t;_CREATE_VIEW_v2_AS_SELECT_DEFAULT(a)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_s_LIKE_'a'_ESCAPE_s_FROM_t;_CREATE_VIEW_v2_AS_SELECT_a_FROM_t_WHERE_a_>_0;_CREATE_VIEW_v2_AS_SELECT_ROW_NUMBER()_OVER_w_FROM_t_WINDOW_W_AS_();_CREATE_VIEW_v2_AS_SELECT_t.a,_a_AS_b,_test.t.id_FROM_t;_CREATE_VIEW_v2_AS_SELECT_test.x.id_FROM_t_AS_x;_CREATE_VIEW_v2_(x,_y)_AS_SELECT_a,_a_FROM_t;_CREATE_VIEW_v2_AS_WITH_t_AS_(SELECT_1_AS_z)_SELECT_z_FROM_t;_CREATE_VIEW_v2_AS_SELECT_NTILE(2)_OVER_(),_LEAD(a,_1)_OVER_(ORDER_BY_a)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_a_FROM_t_WHERE_a_=_DEFAULT(a);_CREATE_VIEW_v2_AS_SELECT_x.t.a_FROM_t;_CREATE_VIEW_v2_AS_SELECT_test.y.a_FROM_t_AS_y;_CREATE_VIEW_v2_AS_SELECT_t.nope_FROM_t;_CREATE_VIEW_v2_AS_SELECT_ROW_NUMBER()_OVER_(ROWS_BETWEEN_UNBOUNDED_FOLLOWING_AND_CURRENT_ROW)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_RANK()_OVER_(ORDER_BY_a_ROWS_UNBOUNDED_PRECEDING)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_?_FROM_t;_CREATE_VIEW_v2_AS_SELECT_a_FROM_t_WHERE_a_=_@x;_CREATE_VIEW_v2_AS_SELECT_POLYGON(s)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_MULTIPOINT(a,_a)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_LINESTRING(g)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_SUM(a)_OVER_(ROWS_BETWEEN_1_FOLLOWING_AND_CURRENT_ROW)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_SUM(a)_OVER_(ROWS_BETWEEN_UNBOUNDED_FOLLOWING_AND_CURRENT_ROW)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_SUM(a)_OVER_(ROWS_BETWEEN_CURRENT_ROW_AND_UNBOUNDED_PRECEDING)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_SUM(a)_OVER_(ROWS_BETWEEN_1_FOLLOWING_AND_1_PRECEDING)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_SUM(a)_OVER_(ROWS_BETWEEN_1_PRECEDING_AND_CURRENT_ROW_EXCLUDE_CURRENT_ROW)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_SUM(a)_OVER_w_FROM_t_WINDOW_w_AS_(),_w_AS_();_CREATE_VIEW_v2_AS_SELECT_SUM(a)_OVER_w_FROM_t_WINDOW_w_AS_(x);_CREATE_VIEW_v2_AS_SELECT_SUM(a)_OVER_(w)_FROM_t_WINDOW_w_AS_(ORDER_BY_a);_CREATE_VIEW_v2_AS_SELECT_SUM(a)_OVER_(x)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_GET_FORMAT(DATE,_'USA'),_CHAR(65_USING_utf8mb4),_TRIM(BOTH_'x'_FROM_s),_EXTRACT(YEAR_FROM_dt),_DATE_ADD(dt,_INTERVAL_1_DAY),_CONVERT(s_USING_latin1),_POSITION('a'_IN_s),_TIMESTAMPDIFF(DAY,_dt,_dt),_CURRENT_USER,_LOCALTIME_FROM_t;_CREATE_VIEW_v2_AS_SELECT_TIMESTAMPADD(MONTH,_1,_dt),_CAST(a_AS_CHAR),_WEIGHT_STRING(s_AS_CHAR(5)),_MATCH(s)_AGAINST_('x'),_COLUMN_CREATE('x',_a),_JSON_VALUE(s,_'$'),_SUBSTRING(s_FROM_1_FOR_2),_DATE_FORMAT(dt,_'%Y'),_CURRENT_DATE,_CURRENT_TIMESTAMP,_UTC_DATE,_SYSDATE(),_USER(),_CURTIME()_FROM_t;_CREATE_VIEW_v2_AS_SELECT_TRIM(TRANSACTION_FROM_a)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_LENGTH(nope)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_COUNT(*),_COUNT(DISTINCT_a),_GROUP_CONCAT(s_ORDER_BY_a_SEPARATOR_','),_JSON_ARRAYAGG(a),_STD(a)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_a.a_FROM_t_AS_a;_CREATE_VIEW_v2_AS_SELECT_x.a_FROM_t_AS_x_WHERE_t.a_=_1;_CREATE_VIEW_v2_AS_SELECT_a_FROM_t_WHERE_test.t.a_=_1;_CREATE_VIEW_v2_AS_SELECT_a_AS_b_FROM_t_ORDER_BY_b;_CREATE_VIEW_v2_AS_SELECT_a_AS_b_FROM_t_WHERE_b_>_1;_CREATE_VIEW_v2_AS_SELECT_NEXTVAL(t)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_s_FROM_t_WHERE_MATCH_(s)_AGAINST_('x'_IN_BOOLEAN_MODE);_CREATE_VIEW_v2_AS_SELECT_a_FROM_t_FOR_UPDATE;_CREATE_VIEW_v2_AS_SELECT_VALUE(a)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_t.*_FROM_t;_CREATE_VIEW_v2_AS_SELECT_EXTRACT(DAY_HOUR_FROM_dt),_DATE_SUB(dt,_INTERVAL_'1-1'_YEAR_MONTH),_TIMESTAMPDIFF(SQL_TSI_DAY,_dt,_dt),_CONVERT(s,_CHAR(5)),_CAST(s_AS_DATE),_STR_TO_DATE(s,_'%Y'),_GET_FORMAT(DATETIME,_'ISO'),_DAYNAME(dt),_LAST_DAY(dt),_JSON_EXTRACT(s,_'$.a'),_IF(a,_1,_2),_CASE_a_WHEN_1_THEN_2_END,_COALESCE(a,_1),_INTERVAL(a,_1,_2),_a_IN_(1,_2),_a_BETWEEN_1_AND_2,_s_LIKE_'x%',_s_REGEXP_'x',_MOD(a,_2),_BIT_COUNT(a)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_CHAR_LENGTH(s),_CHARSET(s),_COLLATION(s),_CONCAT_WS(',',_s,_s),_SUBSTRING_INDEX(s,_',',_1),_LOCATE('a',_s),_INSTR(s,_'a'),_REPLACE(s,_'a',_'b'),_LPAD(s,_5,_'x'),_FORMAT(a,_2),_HEX(a),_CRC32(s),_MD5(s),_SHA2(s,_256),_COMPRESS(s),_INET_ATON(s),_ST_ASTEXT(g),_ST_X(POINT(1,2)),_SOUNDEX(s),_DATE(ts)_FROM_t;_CREATE_VIEW_v2_AS_SELECT_ADDDATE(dt,_1),_SUBDATE(dt,_INTERVAL_1_MONTH),_DATE_ADD(dt,_INTERVAL_a_SECOND),_TIME_FORMAT(ts,_'%H'),_MAKEDATE(2020,_1),_FROM_UNIXTIME(a),_UNIX_TIMESTAMP(ts),_WEEK(dt,_1),_YEARWEEK(dt),_TO_DAYS(dt),_CONVERT_TZ(ts,_'+00:00',_'+01:00')_FROM_t default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| CREATE VIEW v2 AS SELECT nope FROM t
< error
| 1054 42S22 Unknown column 'nope' in 'SELECT'
> exec
| CREATE VIEW v2 AS SELECT x.a FROM t AS y
< error
| 1054 42S22 Unknown column 'x.a' in 'SELECT'
> exec
| CREATE VIEW v2 AS SELECT ROW_NUMBER() OVER w FROM t
< error
| 4009 HY000 Window specification with name 'w' is not defined
> exec
| CREATE VIEW v2 AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN 1 FOLLOWING AND CURRENT ROW) FROM t
< error
| 4017 HY000 Window frame is not allowed with 'row_number'
> exec
| CREATE VIEW v2 AS SELECT a, a FROM t
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| CREATE VIEW v2 AS SELECT LINESTRING(a) FROM t
< error
| 4079 HY000 Illegal parameter data type int for operation 'linestring'
> exec
| CREATE VIEW v2 AS SELECT JSON_VALUE(a, '$') FROM t
< ok 0 0
> exec
| CREATE VIEW v2 AS SELECT DEFAULT(a) FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT s LIKE 'a' ESCAPE s FROM t
< error
| 1210 HY000 Incorrect arguments to ESCAPE
> exec
| CREATE VIEW v2 AS SELECT a FROM t WHERE a > 0
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT ROW_NUMBER() OVER w FROM t WINDOW W AS ()
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT t.a, a AS b, test.t.id FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT test.x.id FROM t AS x
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 (x, y) AS SELECT a, a FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS WITH t AS (SELECT 1 AS z) SELECT z FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT NTILE(2) OVER (), LEAD(a, 1) OVER (ORDER BY a) FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT a FROM t WHERE a = DEFAULT(a)
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT x.t.a FROM t
< error
| 1054 42S22 Unknown column 'x.t.a' in 'SELECT'
> exec
| CREATE VIEW v2 AS SELECT test.y.a FROM t AS y
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT t.nope FROM t
< error
| 1054 42S22 Unknown column 't.nope' in 'SELECT'
> exec
| CREATE VIEW v2 AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN UNBOUNDED FOLLOWING AND CURRENT ROW) FROM t
< error
| 4017 HY000 Window frame is not allowed with 'row_number'
> exec
| CREATE VIEW v2 AS SELECT RANK() OVER (ORDER BY a ROWS UNBOUNDED PRECEDING) FROM t
< error
| 4017 HY000 Window frame is not allowed with 'rank'
> exec
| CREATE VIEW v2 AS SELECT ? FROM t
< error
| 1064 42000 …near '? FROM t' at line 1
> exec
| CREATE VIEW v2 AS SELECT a FROM t WHERE a = @x
< error
| 1351 HY000 View's SELECT contains a variable or parameter
> exec
| CREATE VIEW v2 AS SELECT POLYGON(s) FROM t
< error
| 4079 HY000 Illegal parameter data type varchar for operation 'polygon'
> exec
| CREATE VIEW v2 AS SELECT MULTIPOINT(a, a) FROM t
< error
| 4079 HY000 Illegal parameter data type int for operation 'multipoint'
> exec
| CREATE VIEW v2 AS SELECT LINESTRING(g) FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT SUM(a) OVER (ROWS BETWEEN 1 FOLLOWING AND CURRENT ROW) FROM t
< error
| 4014 HY000 Unacceptable combination of window frame bound specifications
> exec
| CREATE VIEW v2 AS SELECT SUM(a) OVER (ROWS BETWEEN UNBOUNDED FOLLOWING AND CURRENT ROW) FROM t
< error
| 4014 HY000 Unacceptable combination of window frame bound specifications
> exec
| CREATE VIEW v2 AS SELECT SUM(a) OVER (ROWS BETWEEN CURRENT ROW AND UNBOUNDED PRECEDING) FROM t
< error
| 4014 HY000 Unacceptable combination of window frame bound specifications
> exec
| CREATE VIEW v2 AS SELECT SUM(a) OVER (ROWS BETWEEN 1 FOLLOWING AND 1 PRECEDING) FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT SUM(a) OVER (ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) FROM t
< error
| 4022 HY000 Frame exclusion is not supported yet
> exec
| CREATE VIEW v2 AS SELECT SUM(a) OVER w FROM t WINDOW w AS (), w AS ()
< error
| 4010 HY000 Multiple window specifications with the same name 'w'
> exec
| CREATE VIEW v2 AS SELECT SUM(a) OVER w FROM t WINDOW w AS (x)
< error
| 4009 HY000 Window specification with name 'x' is not defined
> exec
| CREATE VIEW v2 AS SELECT SUM(a) OVER (w) FROM t WINDOW w AS (ORDER BY a)
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT SUM(a) OVER (x) FROM t
< error
| 4009 HY000 Window specification with name 'x' is not defined
> exec
| CREATE VIEW v2 AS SELECT GET_FORMAT(DATE, 'USA'), CHAR(65 USING utf8mb4), TRIM(BOTH 'x' FROM s), EXTRACT(YEAR FROM dt), DATE_ADD(dt, INTERVAL 1 DAY), CONVERT(s USING latin1), POSITION('a' IN s), TIMESTAMPDIFF(DAY, dt, dt), CURRENT_USER, LOCALTIME FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT TIMESTAMPADD(MONTH, 1, dt), CAST(a AS CHAR), WEIGHT_STRING(s AS CHAR(5)), MATCH(s) AGAINST ('x'), COLUMN_CREATE('x', a), JSON_VALUE(s, '$'), SUBSTRING(s FROM 1 FOR 2), DATE_FORMAT(dt, '%Y'), CURRENT_DATE, CURRENT_TIMESTAMP, UTC_DATE, SYSDATE(), USER(), CURTIME() FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT TRIM(TRANSACTION FROM a) FROM t
< error
| 1054 42S22 Unknown column 'TRANSACTION' in 'SELECT'
> exec
| CREATE VIEW v2 AS SELECT LENGTH(nope) FROM t
< error
| 1054 42S22 Unknown column 'nope' in 'SELECT'
> exec
| CREATE VIEW v2 AS SELECT COUNT(*), COUNT(DISTINCT a), GROUP_CONCAT(s ORDER BY a SEPARATOR ','), JSON_ARRAYAGG(a), STD(a) FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT a.a FROM t AS a
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT x.a FROM t AS x WHERE t.a = 1
< error
| 1054 42S22 Unknown column 't.a' in 'WHERE'
> exec
| CREATE VIEW v2 AS SELECT a FROM t WHERE test.t.a = 1
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT a AS b FROM t ORDER BY b
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT a AS b FROM t WHERE b > 1
< error
| 1054 42S22 Unknown column 'b' in 'WHERE'
> exec
| CREATE VIEW v2 AS SELECT NEXTVAL(t) FROM t
< error
| 4089 42S02 'test.t' is not a SEQUENCE
> exec
| CREATE VIEW v2 AS SELECT s FROM t WHERE MATCH (s) AGAINST ('x' IN BOOLEAN MODE)
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT a FROM t FOR UPDATE
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT VALUE(a) FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT t.* FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT EXTRACT(DAY_HOUR FROM dt), DATE_SUB(dt, INTERVAL '1-1' YEAR_MONTH), TIMESTAMPDIFF(SQL_TSI_DAY, dt, dt), CONVERT(s, CHAR(5)), CAST(s AS DATE), STR_TO_DATE(s, '%Y'), GET_FORMAT(DATETIME, 'ISO'), DAYNAME(dt), LAST_DAY(dt), JSON_EXTRACT(s, '$.a'), IF(a, 1, 2), CASE a WHEN 1 THEN 2 END, COALESCE(a, 1), INTERVAL(a, 1, 2), a IN (1, 2), a BETWEEN 1 AND 2, s LIKE 'x%', s REGEXP 'x', MOD(a, 2), BIT_COUNT(a) FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT CHAR_LENGTH(s), CHARSET(s), COLLATION(s), CONCAT_WS(',', s, s), SUBSTRING_INDEX(s, ',', 1), LOCATE('a', s), INSTR(s, 'a'), REPLACE(s, 'a', 'b'), LPAD(s, 5, 'x'), FORMAT(a, 2), HEX(a), CRC32(s), MD5(s), SHA2(s, 256), COMPRESS(s), INET_ATON(s), ST_ASTEXT(g), ST_X(POINT(1,2)), SOUNDEX(s), DATE(ts) FROM t
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT ADDDATE(dt, 1), SUBDATE(dt, INTERVAL 1 MONTH), DATE_ADD(dt, INTERVAL a SECOND), TIME_FORMAT(ts, '%H'), MAKEDATE(2020, 1), FROM_UNIXTIME(a), UNIX_TIMESTAMP(ts), WEEK(dt, 1), YEARWEEK(dt), TO_DAYS(dt), CONVERT_TZ(ts, '+00:00', '+01:00') FROM t
< error
| 1050 42S01 Table 'v2' already exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_CREATE_VIEW_v_AS_SELECT_1_AS_x;_ALTER_VIEW_v_AS_SELECT_nope_FROM_t default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| ALTER VIEW v AS SELECT nope FROM t
< error
| 1054 42S22 Unknown column 'nope' in 'SELECT'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_SET_STATEMENT_innodb_strict_mode_=_OFF_FOR_SET_sql_mode_=_'IGNORE_BAD_TABLE_OPTIONS';_ALTER_TABLE_t_x_=_1 default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| SET STATEMENT innodb_strict_mode = OFF FOR SET sql_mode = 'IGNORE_BAD_TABLE_OPTIONS'
< ok 0 0
> exec
| ALTER TABLE t x = 1
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci `x`=1

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_SET_STATEMENT_sql_mode_=_''_FOR_SET_innodb_strict_mode_=_OFF;_ALTER_TABLE_t_ROW_FORMAT_=_FIXED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| SET STATEMENT sql_mode = '' FOR SET innodb_strict_mode = OFF
< ok 0 0
> exec
| ALTER TABLE t ROW_FORMAT = FIXED
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci ROW_FORMAT=FIXED

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_SET_check_constraint_checks_=_0;_ALTER_TABLE_t_ADD_CONSTRAINT_c5_CHECK_(a_>_0),_ALGORITHM_=_INPLACE default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| SET check_constraint_checks = 0
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT c5 CHECK (a > 0), ALGORITHM = INPLACE
< error
| 1845 0A000 ALGORITHM=INPLACE is not supported for this operation. Try ALGORITHM=COPY
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_SET_innodb_strict_mode_=_OFF;_ALTER_TABLE_t_ENGINE_=_nope default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| SET innodb_strict_mode = OFF
< ok 0 0
> exec
| ALTER TABLE t ENGINE = nope
< error
| 1286 42000 Unknown storage engine 'nope'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_SET_innodb_strict_mode_=_OFF;_ALTER_TABLE_t_ROW_FORMAT_=_FIXED default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| SET innodb_strict_mode = OFF
< ok 0 0
> exec
| ALTER TABLE t ROW_FORMAT = FIXED
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci ROW_FORMAT=FIXED

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_SET_sql_mode='';_ALTER_TABLE_t_ENGINE_=_ARCHIVE,_ALGORITHM_=_INPLACE default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| SET sql_mode=''
< ok 0 0
> exec
| ALTER TABLE t ENGINE = ARCHIVE, ALGORITHM = INPLACE
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_SET_sql_mode='';_ALTER_TABLE_t_ENGINE_=_ARCHIVE,_ALGORITHM_=_NOCOPY default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| SET sql_mode=''
< ok 0 0
> exec
| ALTER TABLE t ENGINE = ARCHIVE, ALGORITHM = NOCOPY
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_SET_sql_mode_=_'';_ALTER_TABLE_t_ENGINE_=_nope default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| SET sql_mode = ''
< ok 0 0
> exec
| ALTER TABLE t ENGINE = nope
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(id_int_PRIMARY_KEY,_a_int,_s_varchar(20),_ts_timestamp_NULL,_g_geometry,_dt_date,_KEY_idx_a(a));_SET_sql_mode_=_'IGNORE_BAD_TABLE_OPTIONS';_ALTER_TABLE_t_x_=_1 default#1
> exec
| CREATE TABLE t (id int PRIMARY KEY, a int, s varchar(20), ts timestamp NULL, g geometry, dt date, KEY idx_a(a))
< ok 0 0
> exec
| SET sql_mode = 'IGNORE_BAD_TABLE_OPTIONS'
< ok 0 0
> exec
| ALTER TABLE t x = 1
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `s` varchar(20) DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   `g` geometry DEFAULT NULL,
|   `dt` date DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `idx_a` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci `x`=1

== TestScriptsMatchMariaDB/CREATE_TABLE_t_(next_not_cached_value_bigint(21)_NOT_NULL,_minimum_value_bigint(21)_NOT_NULL,_maximum_value_bigint(21)_NOT_NULL,_start_value_bigint(21)_NOT_NULL,_increment_bigint(21)_NOT_NULL,_cache_size_bigint(21)_unsigned_NOT_NULL,_cycle_option_tinyint(1)_unsigned_NOT_NULL,_cycle_count_bigint(21)_NOT_NULL);_ALTER_TABLE_t_SEQUENCE_=_1 default#1
> exec
| CREATE TABLE t (next_not_cached_value bigint(21) NOT NULL, minimum_value bigint(21) NOT NULL, maximum_value bigint(21) NOT NULL, start_value bigint(21) NOT NULL, increment bigint(21) NOT NULL, cache_size bigint(21) unsigned NOT NULL, cycle_option tinyint(1) unsigned NOT NULL, cycle_count bigint(21) NOT NULL)
< ok 0 0
> exec
| ALTER TABLE t SEQUENCE = 1
< error
| 1815 HY000 Internal error: Fewer than one row in the table
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `next_not_cached_value` bigint(21) NOT NULL,
|   `minimum_value` bigint(21) NOT NULL,
|   `maximum_value` bigint(21) NOT NULL,
|   `start_value` bigint(21) NOT NULL,
|   `increment` bigint(21) NOT NULL,
|   `cache_size` bigint(21) unsigned NOT NULL,
|   `cycle_option` tinyint(1) unsigned NOT NULL,
|   `cycle_count` bigint(21) NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_ty_(id_int_PRIMARY_KEY,_n_int,_s_varchar(10),_g_point);_ALTER_TABLE_ty_ADD_COLUMN_m_DATE;_CREATE_FULLTEXT_INDEX_k_ON_ty_(m) default#1
> exec
| CREATE TABLE ty (id int PRIMARY KEY, n int, s varchar(10), g point)
< ok 0 0
> exec
| ALTER TABLE ty ADD COLUMN m DATE
< ok 0 0
> exec
| CREATE FULLTEXT INDEX k ON ty (m)
< error
| 1283 HY000 Column 'm' cannot be part of FULLTEXT index
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_ty_(id_int_PRIMARY_KEY,_n_int,_s_varchar(10),_g_point);_ALTER_TABLE_ty_ADD_FULLTEXT_(n);_CREATE_SPATIAL_INDEX_k_ON_ty_(n);_ALTER_TABLE_ty_ADD_VECTOR_(n);_ALTER_TABLE_ty_ADD_KEY_(n(3));_ALTER_TABLE_ty_ADD_COLUMN_m_DATE,_ADD_FULLTEXT_(m);_ALTER_TABLE_ty_MODIFY_n_TEXT,_ADD_FULLTEXT_(n);_ALTER_TABLE_ty_ADD_COLUMN_IF_NOT_EXISTS_n_TEXT,_ADD_FULLTEXT_(n);_ALTER_TABLE_ty_ADD_COLUMN_x_INT_AUTO_INCREMENT;_ALTER_TABLE_ty_ADD_COLUMN_x_INT_AUTO_INCREMENT,_ADD_KEY_(x);_ALTER_TABLE_ty_ADD_COLUMN_x_INT_AUTO_INCREMENT_UNIQUE;_ALTER_TABLE_ty_SEQUENCE=1;_ALTER_TABLE_ty_SEQUENCE=0 default#1
> exec
| CREATE TABLE ty (id int PRIMARY KEY, n int, s varchar(10), g point)
< ok 0 0
> exec
| ALTER TABLE ty ADD FULLTEXT (n)
< error
| 1283 HY000 Column 'n' cannot be part of FULLTEXT index
> exec
| CREATE SPATIAL INDEX k ON ty (n)
< error
| 1210 HY000 Incorrect arguments to SPATIAL INDEX
> exec
| ALTER TABLE ty ADD VECTOR (n)
< error
| 1210 HY000 Incorrect arguments to VECTOR INDEX
> exec
| ALTER TABLE ty ADD KEY (n(3))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> exec
| ALTER TABLE ty ADD COLUMN m DATE, ADD FULLTEXT (m)
< error
| 1283 HY000 Column 'm' cannot be part of FULLTEXT index
> exec
| ALTER TABLE ty MODIFY n TEXT, ADD FULLTEXT (n)
< ok 0 0
> exec
| ALTER TABLE ty ADD COLUMN IF NOT EXISTS n TEXT, ADD FULLTEXT (n)
< ok 0 0
> exec
| ALTER TABLE ty ADD COLUMN x INT AUTO_INCREMENT
< error
| 1075 42000 Incorrect table definition; there can be only one auto column and it must be defined as a key
> exec
| ALTER TABLE ty ADD COLUMN x INT AUTO_INCREMENT, ADD KEY (x)
< ok 0 0
> exec
| ALTER TABLE ty ADD COLUMN x INT AUTO_INCREMENT UNIQUE
< error
| 1060 42S21 Duplicate column name 'x'
> exec
| ALTER TABLE ty SEQUENCE=1
< error
| 4086 HY000 Sequence 'test.ty' table structure is invalid (Wrong number of columns)
> exec
| ALTER TABLE ty SEQUENCE=0
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_ty_(id_int_PRIMARY_KEY,_n_int,_s_varchar(10),_g_point);_ALTER_TABLE_ty_CHANGE_n_n_TEXT;_CREATE_FULLTEXT_INDEX_k_ON_ty_(n) default#1
> exec
| CREATE TABLE ty (id int PRIMARY KEY, n int, s varchar(10), g point)
< ok 0 0
> exec
| ALTER TABLE ty CHANGE n n TEXT
< ok 0 0
> exec
| CREATE FULLTEXT INDEX k ON ty (n)
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_ty_(id_int_PRIMARY_KEY,_n_int,_s_varchar(10),_g_point);_ALTER_TABLE_ty_MODIFY_n_TEXT;_ALTER_TABLE_ty_ADD_FULLTEXT_(n) default#1
> exec
| CREATE TABLE ty (id int PRIMARY KEY, n int, s varchar(10), g point)
< ok 0 0
> exec
| ALTER TABLE ty MODIFY n TEXT
< ok 0 0
> exec
| ALTER TABLE ty ADD FULLTEXT (n)
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_u_(z_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_ALTER_TABLE_u_RENAME_TO_t;_DROP_TABLE_t default#1
> exec
| CREATE TABLE u (z INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| ALTER TABLE u RENAME TO t
< ok 0 0
> exec
| DROP TABLE t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_u_(z_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TABLE_t_(y_INT);_DROP_TABLE_t default#1
> exec
| CREATE TABLE u (z INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE TABLE t (y INT)
< ok 0 0
> exec
| DROP TABLE t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `y` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_u_(z_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TEMPORARY_TABLE_w_LIKE_u;_ALTER_TABLE_w_RENAME_TO_t default#1
> exec
| CREATE TABLE u (z INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE w LIKE u
< ok 0 0
> exec
| ALTER TABLE w RENAME TO t
< error
| 1050 42S01 Table 't' already exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_u_(z_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_VIEW_t_AS_SELECT_1_AS_y default#1
> exec
| CREATE TABLE u (z INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE VIEW t AS SELECT 1 AS y
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_u_(z_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_RENAME_TABLE_u_TO_t;_DROP_TABLE_t default#1
> exec
| CREATE TABLE u (z INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| RENAME TABLE u TO t
< ok 0 0
> exec
| DROP TABLE t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `z` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_w_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_w_ADD_FOREIGN_KEY_(a)_REFERENCES_w_(id),_RENAME_TO_t default#1
> exec
| CREATE TABLE w (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE w ADD FOREIGN KEY (a) REFERENCES w (id), RENAME TO t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `a` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`a`) REFERENCES `w` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_w_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_w_RENAME_TO_t,_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_w_(id) default#1
> exec
| CREATE TABLE w (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE w RENAME TO t, ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES w (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `w` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_x_(a_INT)_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p0_VALUES_LESS_THAN_(20));_CREATE_TABLE_x_(a_INT)_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(5));_CREATE_TABLE_x_(a_VARCHAR(10))_PARTITION_BY_HASH_(a);_CREATE_TABLE_x_(a_TEXT)_PARTITION_BY_KEY_(a);_CREATE_TABLE_x_(a_INT)_PARTITION_BY_LIST_(a)_(PARTITION_p0_VALUES_IN_(1,_1));_CREATE_TABLE_x_(a_INT)_PARTITION_BY_LIST_(a)_(PARTITION_p0_VALUES_IN_(1),_PARTITION_p1_VALUES_IN_(1));_CREATE_TABLE_x_(a_VARCHAR(10))_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(10));_CREATE_TABLE_x_(a_DATE)_PARTITION_BY_HASH_(a);_CREATE_TABLE_x_(a_DATE)_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(10));_CREATE_TABLE_x_(a_DECIMAL(5,2))_PARTITION_BY_HASH_(a);_CREATE_TABLE_x_(a_VARCHAR(10))_PARTITION_BY_LIST_(a)_(PARTITION_p0_VALUES_IN_(1));_CREATE_TABLE_x_(a_BLOB)_PARTITION_BY_KEY_(a);_CREATE_TABLE_x_(a_VARCHAR(10))_PARTITION_BY_KEY_(a);_CREATE_TABLE_x_(a_INT)_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_P0_VALUES_LESS_THAN_(20));_CREATE_TABLE_x_(a_INT)_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(10));_CREATE_TABLE_x_(a_INT)_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(-5),_PARTITION_p1_VALUES_LESS_THAN_(-10));_CREATE_TABLE_x_(a_INT)_PARTITION_BY_RANGE_COLUMNS_(a)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(5));_CREATE_TABLE_x_(a_INT)_PARTITION_BY_LIST_COLUMNS_(a)_(PARTITION_p0_VALUES_IN_(1),_PARTITION_p1_VALUES_IN_(1));_CREATE_TABLE_x_(a_INT)_PARTITION_BY_RANGE_(a+1)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(5));_CREATE_TABLE_x_(a_INT)_PARTITION_BY_HASH_(a)_(PARTITION_p0,_PARTITION_p0);_CREATE_TABLE_x_(a_INT)_PARTITION_BY_HASH_(a)_PARTITIONS_2_(PARTITION_p0,_PARTITION_p1) default#1
> exec
| CREATE TABLE x (a INT) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10), PARTITION p0 VALUES LESS THAN (20))
< error
| 1517 HY000 Duplicate partition name p0
> exec
| CREATE TABLE x (a INT) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (5))
< error
| 1493 HY000 VALUES LESS THAN value must be strictly increasing for each partition
> exec
| CREATE TABLE x (a VARCHAR(10)) PARTITION BY HASH (a)
< error
| 1659 HY000 Field 'a' is of a not allowed type for this type of partitioning
> exec
| CREATE TABLE x (a TEXT) PARTITION BY KEY (a)
< error
| 1502 HY000 A BLOB field is not allowed in partition function
> exec
| CREATE TABLE x (a INT) PARTITION BY LIST (a) (PARTITION p0 VALUES IN (1, 1))
< error
| 1495 HY000 Multiple definition of same constant in list partitioning
> exec
| CREATE TABLE x (a INT) PARTITION BY LIST (a) (PARTITION p0 VALUES IN (1), PARTITION p1 VALUES IN (1))
< error
| 1495 HY000 Multiple definition of same constant in list partitioning
> exec
| CREATE TABLE x (a VARCHAR(10)) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10))
< error
| 1659 HY000 Field 'a' is of a not allowed type for this type of partitioning
> exec
| CREATE TABLE x (a DATE) PARTITION BY HASH (a)
< error
| 1659 HY000 Field 'a' is of a not allowed type for this type of partitioning
> exec
| CREATE TABLE x (a DATE) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10))
< error
| 1659 HY000 Field 'a' is of a not allowed type for this type of partitioning
> exec
| CREATE TABLE x (a DECIMAL(5,2)) PARTITION BY HASH (a)
< error
| 1659 HY000 Field 'a' is of a not allowed type for this type of partitioning
> exec
| CREATE TABLE x (a VARCHAR(10)) PARTITION BY LIST (a) (PARTITION p0 VALUES IN (1))
< error
| 1659 HY000 Field 'a' is of a not allowed type for this type of partitioning
> exec
| CREATE TABLE x (a BLOB) PARTITION BY KEY (a)
< error
| 1502 HY000 A BLOB field is not allowed in partition function
> exec
| CREATE TABLE x (a VARCHAR(10)) PARTITION BY KEY (a)
< ok 0 0
> exec
| CREATE TABLE x (a INT) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10), PARTITION P0 VALUES LESS THAN (20))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (10))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (-5), PARTITION p1 VALUES LESS THAN (-10))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT) PARTITION BY RANGE COLUMNS (a) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (5))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT) PARTITION BY LIST COLUMNS (a) (PARTITION p0 VALUES IN (1), PARTITION p1 VALUES IN (1))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT) PARTITION BY RANGE (a+1) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (5))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT) PARTITION BY HASH (a) (PARTITION p0, PARTITION p0)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT) PARTITION BY HASH (a) PARTITIONS 2 (PARTITION p0, PARTITION p1)
< error
| 1050 42S01 Table 'x' already exists
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_x_(a_INT,_CONSTRAINT_k2_CHECK_(a_>_0));_CREATE_TABLE_x_(a_INT,_b_INT_AS_(RAND()));_CREATE_TABLE_x_(a_INT_INVISIBLE);_CREATE_TABLE_x_(a_ENUM('s','s'));_CREATE_TABLE_x_(a_VARCHAR(20000))_CHARSET_utf8mb4;_CREATE_TABLE_x_(a_VARCHAR(16383))_CHARSET_utf8mb4;_CREATE_TABLE_x_(a_VARCHAR(70000))_CHARSET_latin1;_CREATE_TABLE_x_(a_INT_AUTO_INCREMENT_KEY,_b_INT_AS_(a_+_1));_CREATE_TABLE_x_(a_INT,_b_INT_AS_(c_+_1),_c_INT_AS_(a_+_1));_CREATE_TABLE_x_(a_INT,_b_INT_AS_(c_+_1),_c_INT);_CREATE_TABLE_x_(a_INT_AUTO_INCREMENT_KEY,_CHECK_(a_>_0));_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_0_DAY_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_-1_DAY_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_1_DAY_STARTS_'2031-01-01'_ENDS_'2030-01-01'_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_1_DAY_STARTS_'2030-01-01'_ENDS_'2031-01-01_00:00:00'_DO_COMMIT;_CREATE_TABLE_x_(a_INT,_b_INT_AS_(a)_VIRTUAL,_CHECK_(b_>_RAND()));_CREATE_TABLE_x_(a_INT,_PRIMARY_KEY_(a)_IGNORED);_CREATE_TABLE_x_(a_INT_AUTO_INCREMENT_KEY,_b_INT,_CHECK_(b_>_0));_CREATE_TABLE_x_(a_INT,_CONSTRAINT_c_CHECK_(a_>_0),_CONSTRAINT_c_CHECK_(a_>_1));_CREATE_TABLE_x_(a_INT,_CONSTRAINT_c_CHECK_(a_>_0),_CONSTRAINT_c_UNIQUE_(a));_CREATE_TABLE_x_(a_INT,_CONSTRAINT_c_CHECK_(a_>_0),_UNIQUE_KEY_c_(a));_CREATE_TABLE_x_(a_INT,_CONSTRAINT_c_CHECK_(a_>_0),_KEY_c_(a));_CREATE_TABLE_x_(a_VARCHAR(20000)_CHARACTER_SET_utf8mb4);_CREATE_TABLE_x_(a_VARCHAR(20000)_CHARACTER_SET_latin1)_CHARSET_utf8mb4;_CREATE_TABLE_x_(a_VARCHAR(65533))_CHARSET_latin1;_CREATE_TABLE_x_(a_VARCHAR(65532))_CHARSET_latin1;_CREATE_TABLE_x_(a_VARCHAR(30000)_COLLATE_utf8mb4_bin)_CHARSET_latin1;_CREATE_TABLE_x_(a_INT_INVISIBLE,_b_INT_INVISIBLE);_CREATE_TABLE_x_(a_INT,_b_INT_AS_(c)_VIRTUAL,_c_INT_AS_(a)_STORED);_CREATE_TABLE_x_(a_INT,_b_INT_AS_(c)_STORED,_c_INT_AS_(a)_VIRTUAL);_CREATE_TABLE_x_(a_INT,_b_INT_AS_(c)_VIRTUAL,_c_INT_AS_(a)_VIRTUAL);_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_'0'_DAY_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_1_DAY_STARTS_'2031-01-01_00:00:01'_ENDS_'2031-01-01_00:00:00'_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_EVERY_1_DAY_STARTS_'2031-01-01'_ENDS_'2031-01-01'_DO_COMMIT;_CREATE_EVENT_e2_ON_SCHEDULE_AT_'2031-01-01'_DO_COMMIT;_ALTER_EVENT_nope_ON_SCHEDULE_EVERY_0_DAY;_CREATE_TABLE_x_(a_INT_AUTO_INCREMENT,_b_INT,_KEY_(a),_CONSTRAINT_c_CHECK_(a_+_b_>_0));_CREATE_TABLE_x_(a_INT_AUTO_INCREMENT_KEY_CHECK_(a_>_0));_CREATE_TABLE_x_(a_INT,_PRIMARY_KEY_(a)_NOT_IGNORED);_CREATE_TABLE_x_(a_FLOAT)_PARTITION_BY_HASH_(a);_CREATE_TABLE_x_(a_TIMESTAMP)_PARTITION_BY_HASH_(a);_CREATE_TABLE_x_(a_TIME)_PARTITION_BY_HASH_(a);_CREATE_TABLE_x_(a_CHAR(5))_PARTITION_BY_LIST_(a)_(PARTITION_p0_VALUES_IN_(1));_CREATE_TABLE_x_(a_SET('a','a'));_CREATE_TABLE_x_(a_VARCHAR(5)_CHARACTER_SET_utf8mb4_COLLATE_utf8_general_ci) default#1
> exec
| CREATE TABLE x (a INT, CONSTRAINT k2 CHECK (a > 0))
< ok 0 0
> exec
| CREATE TABLE x (a INT, b INT AS (RAND()))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT INVISIBLE)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a ENUM('s','s'))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a VARCHAR(20000)) CHARSET utf8mb4
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a VARCHAR(16383)) CHARSET utf8mb4
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a VARCHAR(70000)) CHARSET latin1
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT AUTO_INCREMENT KEY, b INT AS (a + 1))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, b INT AS (c + 1), c INT AS (a + 1))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, b INT AS (c + 1), c INT)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT AUTO_INCREMENT KEY, CHECK (a > 0))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 0 DAY DO COMMIT
< error
| 1542 HY000 INTERVAL is either not positive or too big
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY -1 DAY DO COMMIT
< error
| 1542 HY000 INTERVAL is either not positive or too big
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY STARTS '2031-01-01' ENDS '2030-01-01' DO COMMIT
< error
| 1543 HY000 ENDS is either invalid or before STARTS
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY STARTS '2030-01-01' ENDS '2031-01-01 00:00:00' DO COMMIT
< ok 0 0
> exec
| CREATE TABLE x (a INT, b INT AS (a) VIRTUAL, CHECK (b > RAND()))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, PRIMARY KEY (a) IGNORED)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT AUTO_INCREMENT KEY, b INT, CHECK (b > 0))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, CONSTRAINT c CHECK (a > 0), CONSTRAINT c CHECK (a > 1))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, CONSTRAINT c CHECK (a > 0), CONSTRAINT c UNIQUE (a))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, CONSTRAINT c CHECK (a > 0), UNIQUE KEY c (a))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, CONSTRAINT c CHECK (a > 0), KEY c (a))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a VARCHAR(20000) CHARACTER SET utf8mb4)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a VARCHAR(20000) CHARACTER SET latin1) CHARSET utf8mb4
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a VARCHAR(65533)) CHARSET latin1
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a VARCHAR(65532)) CHARSET latin1
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a VARCHAR(30000) COLLATE utf8mb4_bin) CHARSET latin1
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT INVISIBLE, b INT INVISIBLE)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, b INT AS (c) VIRTUAL, c INT AS (a) STORED)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, b INT AS (c) STORED, c INT AS (a) VIRTUAL)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, b INT AS (c) VIRTUAL, c INT AS (a) VIRTUAL)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY '0' DAY DO COMMIT
< error
| 1542 HY000 INTERVAL is either not positive or too big
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY STARTS '2031-01-01 00:00:01' ENDS '2031-01-01 00:00:00' DO COMMIT
< error
| 1543 HY000 ENDS is either invalid or before STARTS
> exec
| CREATE EVENT e2 ON SCHEDULE EVERY 1 DAY STARTS '2031-01-01' ENDS '2031-01-01' DO COMMIT
< error
| 1543 HY000 ENDS is either invalid or before STARTS
> exec
| CREATE EVENT e2 ON SCHEDULE AT '2031-01-01' DO COMMIT
< error
| 1537 HY000 Event 'e2' already exists
> exec
| ALTER EVENT nope ON SCHEDULE EVERY 0 DAY
< error
| 1542 HY000 INTERVAL is either not positive or too big
> exec
| CREATE TABLE x (a INT AUTO_INCREMENT, b INT, KEY (a), CONSTRAINT c CHECK (a + b > 0))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT AUTO_INCREMENT KEY CHECK (a > 0))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a INT, PRIMARY KEY (a) NOT IGNORED)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a FLOAT) PARTITION BY HASH (a)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a TIMESTAMP) PARTITION BY HASH (a)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a TIME) PARTITION BY HASH (a)
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a CHAR(5)) PARTITION BY LIST (a) (PARTITION p0 VALUES IN (1))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a SET('a','a'))
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a VARCHAR(5) CHARACTER SET utf8mb4 COLLATE utf8_general_ci)
< error
| 1253 42000 COLLATION 'utf8mb3_general_ci' is not valid for CHARACTER SET 'utf8mb4'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_x_(a_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_UNIQUE;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_UNIQUE;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_(b_INT_PRIMARY_KEY,_d_INT_UNIQUE);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_PRIMARY_KEY,_ALGORITHM=INSTANT;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_REFERENCES_x_(a);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_REFERENCES_x_(a);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_CONSTRAINT_fk_REFERENCES_x_(a);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_CONSTRAINT_fk_REFERENCES_x_(a);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT,_DROP_COLUMN_b,_ADD_INDEX_i_(b);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_(a_INT,_INDEX_ia_(a));_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_PRIMARY_KEY,_ADD_COLUMN_IF_NOT_EXISTS_b_INT_PRIMARY_KEY;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_e_INT,_ADD_COLUMN_IF_NOT_EXISTS_e_INT_UNIQUE;_ALTER_TABLE_t_MODIFY_IF_EXISTS_zz_VARCHAR(99999) default#1
> exec
| CREATE TABLE x (a INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT UNIQUE
< ok 0 0
> exec ^
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS (b INT PRIMARY KEY, d INT UNIQUE)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT PRIMARY KEY, ALGORITHM=INSTANT
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT REFERENCES x (a)
< ok 0 0
> exec ^
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT CONSTRAINT fk REFERENCES x (a)
< ok 0 0
> exec ^
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 121 "Duplicate key on write or update")
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT, DROP COLUMN b, ADD INDEX i (b)
< error
| 1072 42000 Key column 'b' doesn't exist in table
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS (a INT, INDEX ia (a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT PRIMARY KEY, ADD COLUMN IF NOT EXISTS b INT PRIMARY KEY
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS e INT, ADD COLUMN IF NOT EXISTS e INT UNIQUE
< ok 0 0
> exec
| ALTER TABLE t MODIFY IF EXISTS zz VARCHAR(99999)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) NOT NULL,
|   `d` int(11) DEFAULT NULL,
|   `e` int(11) DEFAULT NULL,
|   PRIMARY KEY (`b`),
|   UNIQUE KEY `b` (`b`),
|   UNIQUE KEY `d` (`d`),
|   UNIQUE KEY `e` (`e`),
|   KEY `ia` (`a`),
|   CONSTRAINT `fk` FOREIGN KEY (`a`) REFERENCES `x` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`a`) REFERENCES `x` (`a`),
|   CONSTRAINT `t_ibfk_2` FOREIGN KEY (`a`) REFERENCES `x` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_x_(a_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT_AUTO_INCREMENT_UNIQUE,_b_INT,_c_INT,_KEY_kb_(b),_CONSTRAINT_ck_CHECK_(b_>_0));_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_AUTO_INCREMENT_UNIQUE,_LOCK=NONE;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_(a_INT_AUTO_INCREMENT_UNIQUE),_LOCK=NONE;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_(a_INT_AUTO_INCREMENT_UNIQUE,_d_INT),_LOCK=NONE;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_AS_(c)_STORED,_ALGORITHM=INSTANT;_ALTER_TABLE_t_ADD_CONSTRAINT_IF_NOT_EXISTS_ck_CHECK_(b_>_1),_ALGORITHM=INSTANT;_ALTER_TABLE_t_ADD_INDEX_IF_NOT_EXISTS_kb_(b),_ALGORITHM=INSTANT;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_AS_(zz);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_DEFAULT_'x';_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_VARCHAR(99999);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_REFERENCES_nope_(a);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_CHECK_(zz_>_0);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_AFTER_zz;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_WITHOUT_SYSTEM_VERSIONING;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_TIMESTAMP(6)_GENERATED_ALWAYS_AS_ROW_START default#1
> exec
| CREATE TABLE x (a INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT AUTO_INCREMENT UNIQUE, b INT, c INT, KEY kb (b), CONSTRAINT ck CHECK (b > 0))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT AUTO_INCREMENT UNIQUE, LOCK=NONE
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS (a INT AUTO_INCREMENT UNIQUE), LOCK=NONE
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS (a INT AUTO_INCREMENT UNIQUE, d INT), LOCK=NONE
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT AS (c) STORED, ALGORITHM=INSTANT
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT IF NOT EXISTS ck CHECK (b > 1), ALGORITHM=INSTANT
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX IF NOT EXISTS kb (b), ALGORITHM=INSTANT
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT AS (zz)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT DEFAULT 'x'
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b VARCHAR(99999)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT REFERENCES nope (a)
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT CHECK (zz > 0)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT AFTER zz
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT WITHOUT SYSTEM VERSIONING
< error
| 4124 HY000 Table `t` is not system-versioned
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b TIMESTAMP(6) GENERATED ALWAYS AS ROW START
< error
| 4124 HY000 Table `t` is not system-versioned
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL AUTO_INCREMENT,
|   `b` int(11) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   `d` int(11) DEFAULT NULL,
|   UNIQUE KEY `a` (`a`),
|   KEY `kb` (`b`),
|   CONSTRAINT `ck` CHECK (`b` > 0)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_x_(a_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT_PRIMARY_KEY,_b_INT)_PARTITION_BY_HASH_(a)_PARTITIONS_2;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_REFERENCES_x_(a);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_b_INT_UNIQUE;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_c_INT_REFERENCES_x_(a) default#1
> exec
| CREATE TABLE x (a INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT PRIMARY KEY, b INT) PARTITION BY HASH (a) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT REFERENCES x (a)
< error
| 1506 HY000 Partitioned tables do not support FOREIGN KEY
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS b INT UNIQUE
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS c INT REFERENCES x (a)
< error
| 1506 HY000 Partitioned tables do not support FOREIGN KEY
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci
|  PARTITION BY HASH (`a`)
| PARTITIONS 2

== TestScriptsMatchMariaDB/CREATE_TABLE_x_(a_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT_PRIMARY_KEY,_b_INT,_KEY_c_(b),_KEY_s_(b));_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_d_INT_KEY,_ADD_COLUMN_IF_NOT_EXISTS_c_INT_UNIQUE;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_s_SERIAL;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_(e_INT_PRIMARY_KEY,_PRIMARY_KEY_(b));_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_COLUMN_IF_NOT_EXISTS_f_INT_PRIMARY_KEY;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_g_INT_UNIQUE_FIRST,_ADD_COLUMN_IF_NOT_EXISTS_g2_INT_UNIQUE_AFTER_a;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_h_INT_REFERENCES_x_(a),_ADD_COLUMN_IF_NOT_EXISTS_i_INT_CONSTRAINT_ci_REFERENCES_x_(a) default#1
> exec
| CREATE TABLE x (a INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT PRIMARY KEY, b INT, KEY c (b), KEY s (b))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS d INT KEY, ADD COLUMN IF NOT EXISTS c INT UNIQUE
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS s SERIAL
< error
| 1075 42000 Incorrect table definition; there can be only one auto column and it must be defined as a key
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS (e INT PRIMARY KEY, PRIMARY KEY (b))
< error
| 1068 42000 Multiple primary key defined
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD COLUMN IF NOT EXISTS f INT PRIMARY KEY
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS g INT UNIQUE FIRST, ADD COLUMN IF NOT EXISTS g2 INT UNIQUE AFTER a
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS h INT REFERENCES x (a), ADD COLUMN IF NOT EXISTS i INT CONSTRAINT ci REFERENCES x (a)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `g` int(11) DEFAULT NULL,
|   `a` int(11) NOT NULL,
|   `g2` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `d` int(11) NOT NULL,
|   `c` int(11) DEFAULT NULL,
|   `f` int(11) NOT NULL,
|   `h` int(11) DEFAULT NULL,
|   `i` int(11) DEFAULT NULL,
|   UNIQUE KEY `g` (`g`),
|   UNIQUE KEY `g2` (`g2`),
|   KEY `c` (`b`),
|   KEY `s` (`b`),
|   KEY `h` (`h`),
|   KEY `ci` (`i`),
|   CONSTRAINT `ci` FOREIGN KEY (`i`) REFERENCES `x` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`h`) REFERENCES `x` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TABLE_x_(a_VARCHAR(10)_CHARACTER_SET_latin1_COLLATE_utf8mb4_bin);_CREATE_TABLE_x_(a_VARCHAR(10)_CHARACTER_SET_utf8_COLLATE_utf8mb3_bin)_CHARSET_utf8mb4_COLLATE_utf8mb4_bin_ENGINE_heap;_ALTER_TABLE_nosuch_ENGINE_=_nope;_CREATE_TABLE_x_(a_int)_CHARSET_nope;_CREATE_TABLE_x_(a_int)_ENGINE_=_nope;_CREATE_TABLE_x_(a_int)_ENGINE_=_MyISAM;_CREATE_TABLE_x_(a_int)_ENGINE_=_Aria;_CREATE_TABLE_x_(a_int)_ENGINE_=_MEMORY;_CREATE_TABLE_x_(a_int)_ENGINE_=_MRG_MyISAM;_CREATE_TABLE_x_(a_int)_ENGINE_=_INNOBASE;_CREATE_TABLE_x_(a_int)_ENGINE_=_HEAP;_CREATE_TABLE_x_(a_int)_ENGINE_=_MERGE;_CREATE_TABLE_x_(a_int)_ENGINE_=_MARIA default#1
> exec
| CREATE TABLE x (a VARCHAR(10) CHARACTER SET latin1 COLLATE utf8mb4_bin)
< error
| 1253 42000 COLLATION 'utf8mb4_bin' is not valid for CHARACTER SET 'latin1'
> exec
| CREATE TABLE x (a VARCHAR(10) CHARACTER SET utf8 COLLATE utf8mb3_bin) CHARSET utf8mb4 COLLATE utf8mb4_bin ENGINE heap
< ok 0 0
> exec
| ALTER TABLE nosuch ENGINE = nope
< error
| 1286 42000 Unknown storage engine 'nope'
> exec
| CREATE TABLE x (a int) CHARSET nope
< error
| 1115 42000 Unknown character set: 'nope'
> exec
| CREATE TABLE x (a int) ENGINE = nope
< error
| 1286 42000 Unknown storage engine 'nope'
> exec
| CREATE TABLE x (a int) ENGINE = MyISAM
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a int) ENGINE = Aria
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a int) ENGINE = MEMORY
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a int) ENGINE = MRG_MyISAM
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a int) ENGINE = INNOBASE
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a int) ENGINE = HEAP
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a int) ENGINE = MERGE
< error
| 1050 42S01 Table 'x' already exists
> exec
| CREATE TABLE x (a int) ENGINE = MARIA
< error
| 1050 42S01 Table 'x' already exists
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TABLE_z_(id_INT,_a_INT_CHECK_(a_>_b),_b_INT);_ALTER_TABLE_z_DROP_COLUMN_a default#1
> exec
| CREATE TABLE z (id INT, a INT CHECK (a > b), b INT)
< ok 0 0
> exec
| ALTER TABLE z DROP COLUMN a
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TEMPORARY_SEQUENCE_s;_CREATE_TEMPORARY_TABLE_s_(a_INT) default#1
> exec
| CREATE TEMPORARY SEQUENCE s
< ok 0 0
> exec
| CREATE TEMPORARY TABLE s (a INT)
< error
| 1050 42S01 Table 's' already exists
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TEMPORARY_SEQUENCE_ts;_ALTER_SEQUENCE_IF_EXISTS_ts_RESTART_5 default#1
> exec
| CREATE TEMPORARY SEQUENCE ts
< ok 0 0
> exec
| ALTER SEQUENCE IF EXISTS ts RESTART 5
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TEMPORARY_SEQUENCE_ts;_DROP_SEQUENCE_ts default#1
> exec
| CREATE TEMPORARY SEQUENCE ts
< ok 0 0
> exec
| DROP SEQUENCE ts
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TEMPORARY_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_p_(id)) default#1
> exec
| CREATE TEMPORARY TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, FOREIGN KEY (a) REFERENCES p (id))
< error
| 1005 HY000 Can't create table `test`.`t` (errno: 150 "Foreign key constraint is incorrectly formed")
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TEMPORARY_TABLE_s_(a_INT);_CREATE_TEMPORARY_SEQUENCE_s default#1
> exec
| CREATE TEMPORARY TABLE s (a INT)
< ok 0 0
> exec
| CREATE TEMPORARY SEQUENCE s
< error
| 1050 42S01 Table 's' already exists
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_TEMPORARY_TABLE_t_(b_INT) default#1
> exec
| CREATE TEMPORARY TABLE t (b INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `b` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TRIGGER_tr_BEFORE_INSERT_ON_t_FOR_EACH_ROW_SET_@x=1 default#1
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| CREATE TRIGGER tr BEFORE INSERT ON t FOR EACH ROW SET @x=1
< error
| 1361 HY000 Trigger's 't' is a view, temporary table or sequence
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `x` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_TEMPORARY_TABLE_test2.t_(a_INT);_CREATE_TEMPORARY_TABLE_test2.t_(a_INT);_DROP_TABLE_test2.t default#1
> exec
| CREATE TEMPORARY TABLE test2.t (a INT)
< ok 0 0
> exec ^
< error
| 1050 42S01 Table 't' already exists
> exec
| DROP TABLE test2.t
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_UNIQUE_INDEX_c_ON_t_(a) default#1
> exec
| CREATE UNIQUE INDEX c ON t (a)
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_VIEW_t_AS_SELECT_1;_CREATE_OR_REPLACE_TEMPORARY_TABLE_t_(y_INT) default#1
> exec
| CREATE VIEW t AS SELECT 1
< ok 0 0
> exec
| CREATE OR REPLACE TEMPORARY TABLE t (y INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `y` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/CREATE_VIEW_v2_AS_SELECT_a_FROM_nosuch;_CREATE_VIEW_v2_AS_SELECT_@x;_CREATE_VIEW_v2_AS_VALUES_();_CREATE_VIEW_v2_AS_WITH_c_AS_(SELECT_1_AS_z)_SELECT_z_FROM_c;_CREATE_VIEW_v2_AS_SELECT_1_FROM_DUAL;_CREATE_VIEW_v2_AS_WITH_unused_AS_(SELECT_*_FROM_missing_tbl)_SELECT_1_AS_x;_CREATE_VIEW_v2_AS_SELECT_*_FROM_JSON_TABLE('[1]',_'$[*]'_COLUMNS_(x_INT_PATH_'$'))_AS_jt;_CREATE_VIEW_v2_AS_SELECT_@@version;_CREATE_VIEW_v2_AS_SELECT_LINESTRING(1);_CREATE_VIEW_v2_AS_SELECT_LINESTRING(POINT(1,1),_POINT(2,2));_CREATE_VIEW_v2_AS_VALUES_(1),_(1,_2);_CREATE_VIEW_v2_AS_SELECT_DATE_'2020-01-01',_TIME_'10:00:00',_TIMESTAMP_'2020-01-01_00:00:00' default#1
> exec
| CREATE VIEW v2 AS SELECT a FROM nosuch
< error
| 1146 42S02 Table 'test.nosuch' doesn't exist
> exec
| CREATE VIEW v2 AS SELECT @x
< error
| 1351 HY000 View's SELECT contains a variable or parameter
> exec
| CREATE VIEW v2 AS VALUES ()
< error
| 4141 HY000 Row with no elements is not allowed in table value constructor in this context
> exec
| CREATE VIEW v2 AS WITH c AS (SELECT 1 AS z) SELECT z FROM c
< ok 0 0
> exec
| CREATE VIEW v2 AS SELECT 1 FROM DUAL
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS WITH unused AS (SELECT * FROM missing_tbl) SELECT 1 AS x
< error
| 1146 42S02 Table 'test.missing_tbl' doesn't exist
> exec
| CREATE VIEW v2 AS SELECT * FROM JSON_TABLE('[1]', '$[*]' COLUMNS (x INT PATH '$')) AS jt
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS SELECT @@version
< error
| 1351 HY000 View's SELECT contains a variable or parameter
> exec
| CREATE VIEW v2 AS SELECT LINESTRING(1)
< error
| 4079 HY000 Illegal parameter data type int for operation 'linestring'
> exec
| CREATE VIEW v2 AS SELECT LINESTRING(POINT(1,1), POINT(2,2))
< error
| 1050 42S01 Table 'v2' already exists
> exec
| CREATE VIEW v2 AS VALUES (1), (1, 2)
< error
| 4099 HY000 The used table value constructor has a different number of values
> exec
| CREATE VIEW v2 AS SELECT DATE '2020-01-01', TIME '10:00:00', TIMESTAMP '2020-01-01 00:00:00'
< error
| 1050 42S01 Table 'v2' already exists
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_VIEW_v_AS_SELECT_1_AS_x;_ALTER_SEQUENCE_v_RESTART_1;_ALTER_VIEW_v_AS_SELECT_nosuch;_ALTER_TABLE_IF_EXISTS_v default#1
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| ALTER SEQUENCE v RESTART 1
< error
| 4089 42S02 'test.v' is not a SEQUENCE
> exec
| ALTER VIEW v AS SELECT nosuch
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> exec
| ALTER TABLE IF EXISTS v
< error
| 1347 HY000 'test.v' is not of type 'BASE TABLE'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_VIEW_vw_AS_SELECT_nosuch_FROM_v default#1
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE VIEW vw AS SELECT nosuch FROM v
< error
| 1054 42S22 Unknown column 'nosuch' in 'SELECT'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_VIEW_v_AS_SELECT_NOW(7);_CREATE_VIEW_v_AS_SELECT_SYSDATE(7);_CREATE_VIEW_v_AS_SELECT_UTC_TIME(8);_CREATE_VIEW_v_AS_SELECT_LOCALTIME(8);_CREATE_VIEW_v_AS_SELECT_CURTIME(8) default#1
> exec
| CREATE VIEW v AS SELECT NOW(7)
< error
| 1426 42000 Too big precision specified for 'current_timestamp'. Maximum is 6
> exec
| CREATE VIEW v AS SELECT SYSDATE(7)
< error
| 1426 42000 Too big precision specified for 'sysdate'. Maximum is 6
> exec
| CREATE VIEW v AS SELECT UTC_TIME(8)
< error
| 1426 42000 Too big precision specified for 'utc_time'. Maximum is 6
> exec
| CREATE VIEW v AS SELECT LOCALTIME(8)
< error
| 1426 42000 Too big precision specified for 'curtime'. Maximum is 6
> exec
| CREATE VIEW v AS SELECT CURTIME(8)
< error
| 1426 42000 Too big precision specified for 'curtime'. Maximum is 6
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_VIEW_v_AS_SELECT_SUM(a)_OVER_(RANGE_BETWEEN_1_PRECEDING_AND_2_PRECEDING)_FROM_t default#1
> exec
| CREATE VIEW v AS SELECT SUM(a) OVER (RANGE BETWEEN 1 PRECEDING AND 2 PRECEDING) FROM t
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/CREATE_VIEW_v_AS_SELECT_x_FROM_t default#1
> exec
| CREATE VIEW v AS SELECT x FROM t
< error
| 1146 42S02 Table 'test.t' doesn't exist
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/SET_STATEMENT_innodb_strict_mode_=_0_FOR_CREATE_TABLE_t_(a_INT)_ROW_FORMAT_=_FIXED default#1
> exec
| SET STATEMENT innodb_strict_mode = 0 FOR CREATE TABLE t (a INT) ROW_FORMAT = FIXED
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci ROW_FORMAT=FIXED

== TestScriptsMatchMariaDB/SET_STATEMENT_sql_mode_=_''_FOR_CREATE_TABLE_t_(a_VARCHAR(70000)) default#1
> exec
| SET STATEMENT sql_mode = '' FOR CREATE TABLE t (a VARCHAR(70000))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` mediumtext DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/SET_innodb_strict_mode_=_0;_CREATE_TABLE_t_(a_INT)_ROW_FORMAT_=_FIXED default#1
> exec
| SET innodb_strict_mode = 0
< ok 0 0
> exec
| CREATE TABLE t (a INT) ROW_FORMAT = FIXED
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci ROW_FORMAT=FIXED

== TestScriptsMatchMariaDB/SET_innodb_strict_mode_=_OFF;_CREATE_TABLE_t_(a_INT)_KEY_BLOCK_SIZE_=_7 default#1
> exec
| SET innodb_strict_mode = OFF
< ok 0 0
> exec
| CREATE TABLE t (a INT) KEY_BLOCK_SIZE = 7
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci KEY_BLOCK_SIZE=7

== TestScriptsMatchMariaDB/SET_sql_mode='';_CREATE_TABLE_x_(a_ENUM('s','s')) default#1
> exec
| SET sql_mode=''
< ok 0 0
> exec
| CREATE TABLE x (a ENUM('s','s'))
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/SET_sql_mode='';_CREATE_TABLE_x_(a_VARCHAR(20000))_CHARSET_utf8mb4 default#1
> exec
| SET sql_mode=''
< ok 0 0
> exec
| CREATE TABLE x (a VARCHAR(20000)) CHARSET utf8mb4
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/SET_sql_mode_=_'';_CREATE_TABLE_t_(a_DATE_DEFAULT_'0000-00-00') default#1
> exec
| SET sql_mode = ''
< ok 0 0
> exec
| CREATE TABLE t (a DATE DEFAULT '0000-00-00')
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` date DEFAULT '0000-00-00'
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/SET_sql_mode_=_'';_CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_ENGINE_=_nosuch default#1
> exec
| SET sql_mode = ''
< ok 0 0
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t ENGINE = nosuch
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/SET_sql_mode_=_'';_CREATE_TABLE_t_(a_INT)_ENGINE_=_nosuch default#1
> exec
| SET sql_mode = ''
< ok 0 0
> exec
| CREATE TABLE t (a INT) ENGINE = nosuch
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/SET_sql_mode_=_'';_CREATE_TABLE_t_(a_SET('a',_'a')) default#1
> exec
| SET sql_mode = ''
< ok 0 0
> exec
| CREATE TABLE t (a SET('a', 'a'))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` set('a','a') DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/SET_sql_mode_=_'';_CREATE_TABLE_t_(a_TEXT,_KEY_(a));_CREATE_TABLE_u_(a_VARCHAR(5000),_KEY_(a)) default#1
> exec
| SET sql_mode = ''
< ok 0 0
> exec
| CREATE TABLE t (a TEXT, KEY (a))
< ok 0 0
> exec
| CREATE TABLE u (a VARCHAR(5000), KEY (a))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` text DEFAULT NULL,
|   KEY `a` (`a`(768))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/SET_sql_mode_=_'';_CREATE_TABLE_t_(a_VARCHAR(70000)) default#1
> exec
| SET sql_mode = ''
< ok 0 0
> exec
| CREATE TABLE t (a VARCHAR(70000))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` mediumtext DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/SET_sql_mode_=_'ANSI_QUOTES';_CREATE_TABLE_t_("a"_INT_DEFAULT_"b") default#1
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
| CREATE TABLE t ("a" INT DEFAULT "b")
< error
| 1054 42S22 Unknown column 'b' in 'DEFAULT'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/SET_sql_mode_=_'NO_ZERO_DATE' default#1
> exec
| SET sql_mode = 'NO_ZERO_DATE'
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/SET_sql_mode_=_'NO_ZERO_DATE,STRICT_TRANS_TABLES' default#1
> exec
| SET sql_mode = 'NO_ZERO_DATE,STRICT_TRANS_TABLES'
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/SET_sql_mode_=_'STRICT_TRANS_TABLES';_CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_ENGINE_=_nosuch default#1
> exec
| SET sql_mode = 'STRICT_TRANS_TABLES'
< ok 0 0
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t ENGINE = nosuch
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_uca1400_ai_ci

== TestScriptsMatchMariaDB/SET_sql_mode_=_'TRADITIONAL';_CREATE_TABLE_t_(a_INT)_ENGINE_=_nosuch default#1
> exec
| SET sql_mode = 'TRADITIONAL'
< ok 0 0
> exec
| CREATE TABLE t (a INT) ENGINE = nosuch
< error
| 1286 42000 Unknown storage engine 'nosuch'
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist

== TestScriptsMatchMariaDB/SET_sql_mode_=_CONCAT(@@sql_mode,_',ANSI_QUOTES') default#1
> exec
| SET sql_mode = CONCAT(@@sql_mode, ',ANSI_QUOTES')
< ok 0 0
> query
| SHOW CREATE TABLE t
< error
| 1146 42S02 Table 'test.t' doesn't exist
