-- pin: default pingcap/tidb:v8.5.5 sha256:f2178ff6cd26f190c64a92cf867148ec6ee6fa31e214cc402bfbbb6bf5f70f26 v8.5.5

== TestScriptsMatchTiDB/CREATE_DATABASE_own;_CREATE_TABLE_own.t_(a_INT);_ALTER_TABLE_own.t_RENAME_TO_t,_ADD_COLUMN_b_INT;_ALTER_TABLE_own.t_RENAME_TO_own.T,_ADD_COLUMN_b_INT;_ALTER_TABLE_own.t_RENAME_TO_t default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE DATABASE own
< ok 0 0
> exec
| CREATE TABLE own.t (a INT)
< ok 0 0
> exec
| ALTER TABLE own.t RENAME TO t, ADD COLUMN b INT
< error
| 8200 HY000 Unsupported multi schema change for rename table
> exec
| ALTER TABLE own.t RENAME TO own.T, ADD COLUMN b INT
< ok 0 0
> exec
| ALTER TABLE own.t RENAME TO t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_DATABASE_own;_USE_own;_CREATE_TABLE_t_(a_INT,_b_INT);_CREATE_TEMPORARY_TABLE_u_(x_INT);_DROP_DATABASE_own;_CREATE_DATABASE_own;_USE_own;_CREATE_TEMPORARY_TABLE_u_(x_INT);_CREATE_TABLE_u_(y_INT);_CREATE_TABLE_t_(y_INT) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE DATABASE own
< ok 0 0
> exec
| USE own
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE u (x INT)
< ok 0 0
> exec
| DROP DATABASE own
< ok 0 0
> exec
| CREATE DATABASE own
< ok 0 0
> exec
| USE own
< ok 0 0
> exec
| CREATE TEMPORARY TABLE u (x INT)
< error
| 1050 42S01 Table 'own.u' already exists
> exec
| CREATE TABLE u (y INT)
< ok 0 0
> exec
| CREATE TABLE t (y INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `y` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_SEQUENCE_s;_CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_ADD_b_INT_DEFAULT_NEXTVAL(s);_ALTER_SEQUENCE_s_MAXVALUE_50;_ALTER_SEQUENCE_s_START_WITH_60;_ALTER_SEQUENCE_s_MINVALUE_70;_CREATE_SEQUENCE_s2_INCREMENT_0;_CREATE_SEQUENCE_s2_START_5_MAXVALUE_3 default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD b INT DEFAULT NEXTVAL(s)
< error
| 8230 HY000 Unsupported using sequence as default value in add column 'b'
> exec
| ALTER SEQUENCE s MAXVALUE 50
< ok 0 0
> exec
| ALTER SEQUENCE s START WITH 60
< error
| 4136 HY000 Sequence 'test.s' values are conflicting
> exec
| ALTER SEQUENCE s MINVALUE 70
< error
| 4136 HY000 Sequence 'test.s' values are conflicting
> exec
| CREATE SEQUENCE s2 INCREMENT 0
< error
| 4136 HY000 Sequence 'test.s2' values are conflicting
> exec
| CREATE SEQUENCE s2 START 5 MAXVALUE 3
< error
| 4136 HY000 Sequence 'test.s2' values are conflicting
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT,_KEY_(id));_CREATE_TABLE_t_(c_INT,_FOREIGN_KEY_(c)_REFERENCES_p_(id));_ALTER_TABLE_t_MODIFY_c_INT_UNSIGNED;_ALTER_TABLE_t_MODIFY_c_SMALLINT;_ALTER_TABLE_p_MODIFY_id_INT_UNSIGNED;_ALTER_TABLE_p_MODIFY_id_INT;_ALTER_TABLE_p_MODIFY_id_BIGINT;_CREATE_TABLE_u_(c_INT_UNSIGNED,_FOREIGN_KEY_(c)_REFERENCES_p_(id)) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT, KEY (id))
< ok 0 0
> exec
| CREATE TABLE t (c INT, FOREIGN KEY (c) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t MODIFY c INT UNSIGNED
< ok 0 0
> exec
| ALTER TABLE t MODIFY c SMALLINT
< error
| 3780 HY000 Referencing column 'c' and referenced column 'id' in foreign key constraint 'fk_1' are incompatible.
> exec
| ALTER TABLE p MODIFY id INT UNSIGNED
< ok 0 0
> exec
| ALTER TABLE p MODIFY id INT
< ok 0 0
> exec
| ALTER TABLE p MODIFY id BIGINT
< error
| 3780 HY000 Referencing column 'c' and referenced column 'id' in foreign key constraint 'fk_1' are incompatible.
> exec
| CREATE TABLE u (c INT UNSIGNED, FOREIGN KEY (c) REFERENCES p (id))
< error
| 3780 HY000 Referencing column 'c' and referenced column 'id' in foreign key constraint 'fk_1' are incompatible.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `c` int unsigned DEFAULT NULL,
|   KEY `fk_1` (`c`),
|   CONSTRAINT `fk_1` FOREIGN KEY (`c`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id),_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id);_ALTER_TABLE_t_DROP_INDEX_fk_1;_ALTER_TABLE_t_ADD_INDEX_k_(b),_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES p (id), ADD FOREIGN KEY (a) REFERENCES p (id)
< ok 0 0
> exec
| ALTER TABLE t DROP INDEX fk_1
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX k (b), ADD FOREIGN KEY (b) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   KEY `fk_2` (`a`),
|   KEY `k` (`b`),
|   KEY `fk_3` (`b`),
|   CONSTRAINT `fk_1` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_2` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_3` FOREIGN KEY (`b`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id),_CONSTRAINT_F_FOREIGN_KEY_(b)_REFERENCES_p_(id));_CREATE_TABLE_t_(a_INT,_b_INT,_KEY_f_(b),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_TABLE_t_(a_INT,_KEY_f_(a),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id)) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id), CONSTRAINT F FOREIGN KEY (b) REFERENCES p (id))
< error
| 1826 HY000 Duplicate foreign key constraint name 'F'
> exec
| CREATE TABLE t (a INT, b INT, KEY f (b), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< error
| 1061 42000 duplicate key name f
> exec
| CREATE TABLE t (a INT, KEY f (a), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT,_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_FOREIGN_KEY_fk_1,_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_INDEX_fk_4_(a),_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT, FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY fk_1, ADD FOREIGN KEY (b) REFERENCES p (id)
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX fk_4 (a), ADD FOREIGN KEY (a) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   KEY `fk_1` (`a`),
|   KEY `fk_2` (`b`),
|   KEY `fk_4` (`a`),
|   CONSTRAINT `fk_2` FOREIGN KEY (`b`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_3` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT,_KEY_fk_1_(a));_ALTER_TABLE_t_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id),_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT, KEY fk_1 (a))
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES p (id), ADD FOREIGN KEY (b) REFERENCES p (id)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   KEY `fk_1` (`a`),
|   KEY `fk_2` (`b`),
|   CONSTRAINT `fk_1` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_2` FOREIGN KEY (`b`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_3` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT,_c_INT);_ALTER_TABLE_t_ADD_CONSTRAINT_x_FOREIGN_KEY_(a)_REFERENCES_p_(id),_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(c)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT, c INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT x FOREIGN KEY (a) REFERENCES p (id), ADD FOREIGN KEY (b) REFERENCES p (id)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (c) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   KEY `x` (`a`),
|   KEY `fk_1` (`b`),
|   KEY `fk_3` (`c`),
|   CONSTRAINT `x` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_1` FOREIGN KEY (`b`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_3` FOREIGN KEY (`c`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT,_c_INT);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id),_ADD_CONSTRAINT_x_FOREIGN_KEY_(b)_REFERENCES_p_(id),_ADD_FOREIGN_KEY_(c)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(c)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT, c INT)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES p (id), ADD CONSTRAINT x FOREIGN KEY (b) REFERENCES p (id), ADD FOREIGN KEY (c) REFERENCES p (id)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (c) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   KEY `fk_1` (`a`),
|   KEY `x` (`b`),
|   KEY `fk_2` (`c`),
|   CONSTRAINT `fk_1` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `x` FOREIGN KEY (`b`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_2` FOREIGN KEY (`c`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_4` FOREIGN KEY (`c`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT,_a_INT,_PRIMARY_KEY_(id)_NONCLUSTERED);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(id)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT, a INT, PRIMARY KEY (id) NONCLUSTERED)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (id) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] NONCLUSTERED */,
|   CONSTRAINT `fk_1` FOREIGN KEY (`id`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT,_a_INT,_PRIMARY_KEY_(id,_a));_ALTER_TABLE_t_ADD_FOREIGN_KEY_(id)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT, a INT, PRIMARY KEY (id, a))
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (id) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int NOT NULL,
|   PRIMARY KEY (`id`,`a`) /*T![clustered_index] CLUSTERED */,
|   CONSTRAINT `fk_1` FOREIGN KEY (`id`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_FOREIGN_KEY_(id)_REFERENCES_p_(id)) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, FOREIGN KEY (id) REFERENCES p (id))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   CONSTRAINT `fk_1` FOREIGN KEY (`id`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_i_(a));_ALTER_TABLE_t_ADD_COLUMN_b_INT,_RENAME_INDEX_i_TO_i;_ALTER_TABLE_t_RENAME_INDEX_i_TO_I;_ALTER_TABLE_t_RENAME_INDEX_`PRIMARY`_TO_k;_ALTER_TABLE_t_RENAME_INDEX_i_TO_`PRIMARY`;_ALTER_TABLE_t_RENAME_INDEX_nope_TO_nope;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_a;_ALTER_TABLE_t_RENAME_COLUMN_nope_TO_nope;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_A,_ADD_COLUMN_c_INT default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY i (a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN b INT, RENAME INDEX i TO i
< ok 0 0
> exec
| ALTER TABLE t RENAME INDEX i TO I
< ok 0 0
> exec
| ALTER TABLE t RENAME INDEX `PRIMARY` TO k
< error
| 1176 42000 Key 'PRIMARY' doesn't exist in table 't'
> exec
| ALTER TABLE t RENAME INDEX i TO `PRIMARY`
< ok 0 0
> exec
| ALTER TABLE t RENAME INDEX nope TO nope
< error
| 1176 42000 Key 'nope' doesn't exist in table 't'
> exec
| ALTER TABLE t RENAME COLUMN a TO a
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN nope TO nope
< error
| 1054 42S22 Unknown column 'nope' in 't'
> exec
| ALTER TABLE t RENAME COLUMN a TO A, ADD COLUMN c INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `PRIMARY` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_KEY_ka_(a));_ALTER_TABLE_t_ADD_FOREIGN_KEY_(id)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, KEY ka (a))
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (id) REFERENCES p (id)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `ka` (`a`),
|   KEY `fk_1` (`id`),
|   CONSTRAINT `fk_1` FOREIGN KEY (`id`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_2` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id),_MODIFY_a_VARCHAR(40) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES p (id), MODIFY a VARCHAR(40)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` varchar(40) DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   CONSTRAINT `fk_1` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_SET_GLOBAL_foreign_key_checks_=_0;_CREATE_TABLE_t_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_nope_(id));_SET_SESSION_foreign_key_checks_=_1;_CREATE_TABLE_u_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_nope_(id));_SET_GLOBAL_foreign_key_checks_=_1 default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| SET GLOBAL foreign_key_checks = 0
< ok 0 0
> exec
| CREATE TABLE t (a INT, FOREIGN KEY (a) REFERENCES nope (id))
< ok 0 0
> exec
| SET SESSION foreign_key_checks = 1
< ok 0 0
> exec
| CREATE TABLE u (a INT, FOREIGN KEY (a) REFERENCES nope (id))
< error
| 1824 HY000 Failed to open the referenced table 'nope'
> exec
| SET GLOBAL foreign_key_checks = 1
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   KEY `fk_1` (`a`),
|   CONSTRAINT `fk_1` FOREIGN KEY (`a`) REFERENCES `nope` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_CONSTRAINT_g_FOREIGN_KEY_(b)_REFERENCES_p_(id),_ADD_INDEX_g_(b);_ALTER_TABLE_t_ADD_CONSTRAINT_g_FOREIGN_KEY_(b)_REFERENCES_p_(id),_MODIFY_b_BIGINT;_ALTER_TABLE_p_DROP_COLUMN_id;_ALTER_TABLE_p_MODIFY_id_BIGINT;_ALTER_TABLE_p_RENAME_COLUMN_id_TO_pid;_TRUNCATE_TABLE_p;_DROP_TABLE_p;_DROP_TABLE_p,_t;_CREATE_TABLE_t_(a_INT) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT g FOREIGN KEY (b) REFERENCES p (id), ADD INDEX g (b)
< error
| 8200 HY000 Unsupported operate same index 'g'
> exec
| ALTER TABLE t ADD CONSTRAINT g FOREIGN KEY (b) REFERENCES p (id), MODIFY b BIGINT
< error
| 8200 HY000 Unsupported operate same column 'b'
> exec
| ALTER TABLE p DROP COLUMN id
< error
| 1829 HY000 Cannot drop column 'id': needed in a foreign key constraint 'f' of table 't'
> exec
| ALTER TABLE p MODIFY id BIGINT
< error
| 3780 HY000 Referencing column 'a' and referenced column 'id' in foreign key constraint 'f' are incompatible.
> exec
| ALTER TABLE p RENAME COLUMN id TO pid
< ok 0 0
> exec
| TRUNCATE TABLE p
< error
| 1701 42000 Cannot truncate a table referenced in a foreign key constraint (`test`.`t` CONSTRAINT `f`)
> exec
| DROP TABLE p
< error
| 3730 HY000 Cannot drop table 'p' referenced by a foreign key constraint 'f' on table 't'.
> exec
| DROP TABLE p, t
< ok 0 0
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id);_ALTER_TABLE_t_DROP_FOREIGN_KEY_fk_1,_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id)
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY fk_1, ADD FOREIGN KEY (b) REFERENCES p (id)
< error
| 1091 42000 Can't DROP 'fk_1'; check that column/key exists
> exec
| ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `f` (`a`),
|   KEY `fk_2` (`b`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_2` FOREIGN KEY (`b`) REFERENCES `p` (`id`),
|   CONSTRAINT `fk_3` FOREIGN KEY (`b`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_INDEX_ib_(b);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id),_DROP_INDEX_ib;_ALTER_TABLE_t_ADD_COLUMN_c_INT,_ADD_FOREIGN_KEY_(c)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_CONSTRAINT_g_FOREIGN_KEY_(b)_REFERENCES_p_(u);_ALTER_TABLE_t_ADD_CONSTRAINT_ib_FOREIGN_KEY_(b)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX ib (b)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id), DROP INDEX ib
< error
| 1553 HY000 Cannot drop index 'ib': needed in a foreign key constraint
> exec
| ALTER TABLE t ADD COLUMN c INT, ADD FOREIGN KEY (c) REFERENCES p (id)
< error
| 1072 42000 Key column 'c' doesn't exist in table
> exec
| ALTER TABLE t ADD CONSTRAINT g FOREIGN KEY (b) REFERENCES p (u)
< error
| 1822 HY000 Failed to add the foreign key constraint. Missing index for constraint 'g' in the referenced table 'p'
> exec
| ALTER TABLE t ADD CONSTRAINT ib FOREIGN KEY (b) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `f` (`a`),
|   KEY `ib` (`b`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `ib` FOREIGN KEY (`b`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_FOREIGN_KEY_f,_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id);_ALTER_TABLE_t_DROP_FOREIGN_KEY_f,_DROP_INDEX_f;_ALTER_TABLE_t_DROP_INDEX_f;_ALTER_TABLE_t_DROP_FOREIGN_KEY_f,_DROP_COLUMN_a;_ALTER_TABLE_t_DROP_COLUMN_a;_ALTER_TABLE_t_MODIFY_a_BIGINT;_ALTER_TABLE_t_DROP_FOREIGN_KEY_f,_MODIFY_a_BIGINT;_ALTER_TABLE_t_DROP_FOREIGN_KEY_f;_ALTER_TABLE_t_DROP_INDEX_f default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY f, ADD CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id)
< error
| 1826 HY000 Duplicate foreign key constraint name 'f'
> exec
| ALTER TABLE t DROP FOREIGN KEY f, DROP INDEX f
< error
| 1553 HY000 Cannot drop index 'f': needed in a foreign key constraint
> exec
| ALTER TABLE t DROP INDEX f
< error
| 1553 HY000 Cannot drop index 'f': needed in a foreign key constraint
> exec
| ALTER TABLE t DROP FOREIGN KEY f, DROP COLUMN a
< error
| 1828 HY000 Cannot drop column 'a': needed in a foreign key constraint 'f'
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 1828 HY000 Cannot drop column 'a': needed in a foreign key constraint 'f'
> exec
| ALTER TABLE t MODIFY a BIGINT
< error
| 3780 HY000 Referencing column 'a' and referenced column 'id' in foreign key constraint 'f' are incompatible.
> exec
| ALTER TABLE t DROP FOREIGN KEY f, MODIFY a BIGINT
< error
| 3780 HY000 Referencing column 'a' and referenced column 'id' in foreign key constraint 'f' are incompatible.
> exec
| ALTER TABLE t DROP FOREIGN KEY f
< ok 0 0
> exec
| ALTER TABLE t DROP INDEX f
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_RENAME_TO_t9;_ALTER_TABLE_t9_RENAME_TO_t;_ALTER_TABLE_t_DROP_FOREIGN_KEY_f;_ALTER_TABLE_t_ADD_CONSTRAINT_g_FOREIGN_KEY_(b)_REFERENCES_p_(nope);_ALTER_TABLE_t_ADD_CONSTRAINT_g_FOREIGN_KEY_(b,_a)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_CONSTRAINT_g_FOREIGN_KEY_(zz)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t RENAME TO t9
< ok 0 0
> exec
| ALTER TABLE t9 RENAME TO t
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY f
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT g FOREIGN KEY (b) REFERENCES p (nope)
< error
| 3734 HY000 Failed to add the foreign key constraint. Missing column 'nope' for constraint 'g' in the referenced table 'p'
> exec
| ALTER TABLE t ADD CONSTRAINT g FOREIGN KEY (b, a) REFERENCES p (id)
< error
| 1239 42000 Incorrect foreign key definition for 'g': Key reference and table reference don't match
> exec
| ALTER TABLE t ADD CONSTRAINT g FOREIGN KEY (zz) REFERENCES p (id)
< error
| 1072 42000 Key column 'zz' doesn't exist in table
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `f` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_SET_GLOBAL_foreign_key_checks_=_0;_DROP_TABLE_p;_SET_GLOBAL_foreign_key_checks_=_1 default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| SET GLOBAL foreign_key_checks = 0
< ok 0 0
> exec
| DROP TABLE p
< ok 0 0
> exec
| SET GLOBAL foreign_key_checks = 1
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_SET_foreign_key_checks_=_0;_ALTER_TABLE_t_MODIFY_a_BIGINT;_ALTER_TABLE_t_DROP_COLUMN_a;_ALTER_TABLE_t_ADD_CONSTRAINT_g_FOREIGN_KEY_(b)_REFERENCES_nope_(id);_DROP_TABLE_p default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| ALTER TABLE t MODIFY a BIGINT
< error
| 3780 HY000 Referencing column 'a' and referenced column 'id' in foreign key constraint 'f' are incompatible.
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 1828 HY000 Cannot drop column 'a': needed in a foreign key constraint 'f'
> exec
| ALTER TABLE t ADD CONSTRAINT g FOREIGN KEY (b) REFERENCES nope (id)
< ok 0 0
> exec
| DROP TABLE p
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `f` (`a`),
|   KEY `g` (`b`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `g` FOREIGN KEY (`b`) REFERENCES `nope` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_p_(id_VARCHAR(9)_PRIMARY_KEY);_CREATE_TABLE_t_(id_VARCHAR(9)_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(id)_REFERENCES_p_(id) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE p (id VARCHAR(9) PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id VARCHAR(9) PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (id) REFERENCES p (id)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` varchar(9) NOT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   CONSTRAINT `fk_1` FOREIGN KEY (`id`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_ADD_b_INT,_DROP_a;_ALTER_TABLE_t_DROP_a,_ADD_b_INT;_ALTER_TABLE_t_DROP_a,_ADD_COLUMN_(b_INT,_c_INT);_ALTER_TABLE_t_ADD_b_INT;_ALTER_TABLE_t_DROP_a default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD b INT, DROP a
< error
| 1090 42000 can't drop only column a in table t
> exec
| ALTER TABLE t DROP a, ADD b INT
< error
| 1090 42000 can't drop only column a in table t
> exec
| ALTER TABLE t DROP a, ADD COLUMN (b INT, c INT)
< error
| 1090 42000 can't drop only column a in table t
> exec
| ALTER TABLE t ADD b INT
< ok 0 0
> exec
| ALTER TABLE t DROP a
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT);_CREATE_SEQUENCE_s;_CREATE_VIEW_v_AS_SELECT_`nextval`(s);_CREATE_VIEW_w_AS_SELECT_`now`()_AS_n;_CREATE_VIEW_x_AS_SELECT_`nosuch`(a)_AS_n_FROM_t;_CREATE_TABLE_u_(a_INT)_PARTITION_BY_HASH_(`rand`())_PARTITIONS_2;_CREATE_TABLE_u_(a_INT)_PARTITION_BY_HASH_(`abs`(a))_PARTITIONS_2;_DROP_VIEW_w default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| CREATE VIEW v AS SELECT `nextval`(s)
< error
| 1054 42S22 Unknown column 's' in 'field list'
> exec
| CREATE VIEW w AS SELECT `now`() AS n
< ok 0 0
> exec
| CREATE VIEW x AS SELECT `nosuch`(a) AS n FROM t
< error
| 1305 42000 FUNCTION test.nosuch does not exist
> exec
| CREATE TABLE u (a INT) PARTITION BY HASH (`rand`()) PARTITIONS 2
< error
| 1564 HY000 This partition function is not allowed
> exec
| CREATE TABLE u (a INT) PARTITION BY HASH (`abs`(a)) PARTITIONS 2
< ok 0 0
> exec
| DROP VIEW w
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_KEY_(a(4)));_CREATE_TABLE_t_(b_BIGINT,_KEY_(b(8)));_CREATE_TABLE_t_(c_CHAR(4),_KEY_(c(4))) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, KEY (a(4)))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> exec
| CREATE TABLE t (b BIGINT, KEY (b(8)))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> exec
| CREATE TABLE t (c CHAR(4), KEY (c(4)))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `c` char(4) DEFAULT NULL,
|   KEY `c` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_(c_INT,_d_INT);_ALTER_TABLE_t_ADD_COLUMN_(e_INT,_e_INT);_ALTER_TABLE_t_ADD_COLUMN_(e_INT,_INDEX_k_(e));_ALTER_TABLE_t_ADD_COLUMN_(e_INT,_INDEX_k_(a));_ALTER_TABLE_t_ADD_COLUMN_(INDEX_k_(b));_ALTER_TABLE_t_ADD_COLUMN_(f_INT,_b_INT) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN (c INT, d INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN (e INT, e INT)
< error
| 8200 HY000 Unsupported operate same column 'e'
> exec
| ALTER TABLE t ADD COLUMN (e INT, INDEX k (e))
< error
| 1072 42000 column does not exist: e
> exec
| ALTER TABLE t ADD COLUMN (e INT, INDEX k (a))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN (INDEX k (b))
< error
| 1061 42000 Duplicate key name 'k'
> exec
| ALTER TABLE t ADD COLUMN (f INT, b INT)
< error
| 1060 42S21 Duplicate column name 'b'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   `d` int DEFAULT NULL,
|   `e` int DEFAULT NULL,
|   KEY `k` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_(c_INT,_d_INT,_PRIMARY_KEY_(a),_UNIQUE_KEY_u_(c));_ALTER_TABLE_t_ADD_COLUMN_(c_INT,_d_INT,_PRIMARY_KEY_(a),_UNIQUE_KEY_u_(b)) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN (c INT, d INT, PRIMARY KEY (a), UNIQUE KEY u (c))
< error
| 1072 42000 column does not exist: c
> exec
| ALTER TABLE t ADD COLUMN (c INT, d INT, PRIMARY KEY (a), UNIQUE KEY u (b))
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int NOT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   `d` int DEFAULT NULL,
|   PRIMARY KEY (`a`) /*T![clustered_index] NONCLUSTERED */,
|   UNIQUE KEY `u` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_UNIQUE,_ADD_COLUMN_c_INT;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_AUTO_INCREMENT,_ADD_COLUMN_c_INT;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_AS_(b)_STORED,_ADD_COLUMN_c_INT;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_DEFAULT_'x',_ADD_COLUMN_c_INT;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_AFTER_zz,_ADD_COLUMN_d_INT;_ALTER_TABLE_t_DROP_COLUMN_IF_EXISTS_zz,_ADD_COLUMN_e_INT;_ALTER_TABLE_t_MODIFY_COLUMN_IF_EXISTS_zz_INT_DEFAULT_'x',_ADD_COLUMN_f_INT;_ALTER_TABLE_t_CHANGE_COLUMN_IF_EXISTS_zz_a_INT,_ADD_COLUMN_g_INT;_ALTER_TABLE_t_DROP_INDEX_IF_EXISTS_zz,_ADD_COLUMN_h_INT;_ALTER_TABLE_t_ADD_INDEX_IF_NOT_EXISTS_k_(a),_ADD_COLUMN_i_INT;_ALTER_TABLE_t_ADD_INDEX_IF_NOT_EXISTS_k_(zz),_ADD_COLUMN_j_INT;_ALTER_TABLE_t_RENAME_INDEX_k_TO_k,_ADD_COLUMN_l_INT;_ALTER_TABLE_t_RENAME_INDEX_zz_TO_zz,_ADD_COLUMN_m_INT default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT UNIQUE, ADD COLUMN c INT
< error
| 8200 HY000 unsupported add column 'a' constraint UNIQUE KEY when altering 'test.t'
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT AUTO_INCREMENT, ADD COLUMN c INT
< error
| 8200 HY000 unsupported add column 'a' constraint AUTO_INCREMENT when altering 'test.t'
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT AS (b) STORED, ADD COLUMN c INT
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT DEFAULT 'x', ADD COLUMN c INT
< error
| 1060 42S21 Duplicate column name 'c'
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT AFTER zz, ADD COLUMN d INT
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN IF EXISTS zz, ADD COLUMN e INT
< ok 0 0
> exec
| ALTER TABLE t MODIFY COLUMN IF EXISTS zz INT DEFAULT 'x', ADD COLUMN f INT
< ok 0 0
> exec
| ALTER TABLE t CHANGE COLUMN IF EXISTS zz a INT, ADD COLUMN g INT
< ok 0 0
> exec
| ALTER TABLE t DROP INDEX IF EXISTS zz, ADD COLUMN h INT
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX IF NOT EXISTS k (a), ADD COLUMN i INT
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX IF NOT EXISTS k (zz), ADD COLUMN j INT
< ok 0 0
> exec
| ALTER TABLE t RENAME INDEX k TO k, ADD COLUMN l INT
< ok 0 0
> exec
| ALTER TABLE t RENAME INDEX zz TO zz, ADD COLUMN m INT
< error
| 1176 42000 Key 'zz' doesn't exist in table 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   `d` int DEFAULT NULL,
|   `e` int DEFAULT NULL,
|   `f` int DEFAULT NULL,
|   `g` int DEFAULT NULL,
|   `h` int DEFAULT NULL,
|   `i` int DEFAULT NULL,
|   `j` int DEFAULT NULL,
|   `l` int DEFAULT NULL,
|   KEY `k` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_UNIQUE;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_PRIMARY_KEY;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_VARCHAR(99999);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_AFTER_zz;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_AS_(zz);_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT_DEFAULT_'x' default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT UNIQUE
< error
| 8200 HY000 unsupported add column 'a' constraint UNIQUE KEY when altering 'test.t'
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT PRIMARY KEY
< error
| 8200 HY000 unsupported add column 'a' constraint PRIMARY KEY when altering 'test.t'
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a VARCHAR(99999)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT AFTER zz
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT AS (zz)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT DEFAULT 'x'
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_q_INT,_DROP_COLUMN_IF_EXISTS_q;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_q_INT,_DROP_COLUMN_q;_ALTER_TABLE_t_DROP_COLUMN_IF_EXISTS_q,_DROP_COLUMN_IF_EXISTS_q;_ALTER_TABLE_t_ADD_COLUMN_IF_NOT_EXISTS_a_INT,_MODIFY_a_BIGINT;_ALTER_TABLE_t_MODIFY_IF_EXISTS_z_INT,_ADD_COLUMN_z_INT default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN q INT, DROP COLUMN IF EXISTS q
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS q INT, DROP COLUMN q
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN IF EXISTS q, DROP COLUMN IF EXISTS q
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN IF NOT EXISTS a INT, MODIFY a BIGINT
< ok 0 0
> exec
| ALTER TABLE t MODIFY IF EXISTS z INT, ADD COLUMN z INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` bigint DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `z` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_INDEX_IF_NOT_EXISTS_k_(a),_ADD_INDEX_IF_NOT_EXISTS_k_(b);_ALTER_TABLE_t_ADD_INDEX_IF_NOT_EXISTS_k_(a);_ALTER_TABLE_t_ADD_INDEX_IF_NOT_EXISTS_k_(zz);_ALTER_TABLE_t_ADD_INDEX_IF_NOT_EXISTS_k_(b),_DROP_INDEX_k;_ALTER_TABLE_t_DROP_INDEX_IF_EXISTS_k,_ADD_INDEX_k_(a) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX IF NOT EXISTS k (a), ADD INDEX IF NOT EXISTS k (b)
< error
| 8200 HY000 Unsupported operate same index 'k'
> exec
| ALTER TABLE t ADD INDEX IF NOT EXISTS k (a)
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX IF NOT EXISTS k (zz)
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX IF NOT EXISTS k (b), DROP INDEX k
< ok 0 0
> exec
| ALTER TABLE t DROP INDEX IF EXISTS k, ADD INDEX k (a)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   KEY `k` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_INDEX_e_((a_+_b));_ALTER_TABLE_t_DROP_COLUMN_a;_ALTER_TABLE_t_ADD_INDEX_e2_((a));_ALTER_TABLE_t_ADD_INDEX_e2_((RAND()));_ALTER_TABLE_t_ADD_INDEX_e2_((zz_+_1));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_z;_ALTER_TABLE_t_DROP_INDEX_e;_CREATE_INDEX_e_ON_t_((a_+_1));_DROP_INDEX_e_ON_t;_CREATE_INDEX_e_ON_t_(zz);_DROP_INDEX_e_ON_t default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX e ((a + b))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 3837 HY000 Column 'a' has an expression index dependency and cannot be dropped or renamed
> exec
| ALTER TABLE t ADD INDEX e2 ((a))
< error
| 3762 HY000 Expression index on a column is not supported. Consider using a regular index instead
> exec
| ALTER TABLE t ADD INDEX e2 ((RAND()))
< error
| 3758 HY000 Expression of expression index 'e2' contains a disallowed function
> exec
| ALTER TABLE t ADD INDEX e2 ((zz + 1))
< error
| 1054 42S22 Unknown column 'zz' in 'expression'
> exec
| ALTER TABLE t RENAME COLUMN a TO z
< error
| 3837 HY000 Column 'a' has an expression index dependency and cannot be dropped or renamed
> exec
| ALTER TABLE t DROP INDEX e
< ok 0 0
> exec
| CREATE INDEX e ON t ((a + 1))
< ok 0 0
> exec
| DROP INDEX e ON t
< ok 0 0
> exec
| CREATE INDEX e ON t (zz)
< error
| 1072 42000 column does not exist: zz
> exec
| DROP INDEX e ON t
< error
| 1091 42000 index e doesn't exist
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_c_INT_AUTO_INCREMENT;_ALTER_TABLE_t_ADD_c_INT_AUTO_INCREMENT_UNIQUE;_ALTER_TABLE_t_MODIFY_a_INT_AUTO_INCREMENT;_ALTER_TABLE_t_ADD_c_INT_UNIQUE;_ALTER_TABLE_t_ADD_c_INT_PRIMARY_KEY;_ALTER_TABLE_t_ADD_c_INT_CHECK_(c_>_0);_ALTER_TABLE_t_ADD_c_INT_REFERENCES_p_(id);_ALTER_TABLE_t_MODIFY_a_INT_UNIQUE;_ALTER_TABLE_t_MODIFY_a_INT_PRIMARY_KEY default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD c INT AUTO_INCREMENT
< error
| 8200 HY000 unsupported add column 'c' constraint AUTO_INCREMENT when altering 'test.t'
> exec
| ALTER TABLE t ADD c INT AUTO_INCREMENT UNIQUE
< error
| 8200 HY000 unsupported add column 'c' constraint AUTO_INCREMENT when altering 'test.t'
> exec
| ALTER TABLE t MODIFY a INT AUTO_INCREMENT
< error
| 8200 HY000 Unsupported modify column: can't set auto_increment
> exec
| ALTER TABLE t ADD c INT UNIQUE
< error
| 8200 HY000 unsupported add column 'c' constraint UNIQUE KEY when altering 'test.t'
> exec
| ALTER TABLE t ADD c INT PRIMARY KEY
< error
| 8200 HY000 unsupported add column 'c' constraint PRIMARY KEY when altering 'test.t'
> exec
| ALTER TABLE t ADD c INT CHECK (c > 0)
< ok 0 0
> exec
| ALTER TABLE t ADD c INT REFERENCES p (id)
< error
| 1060 42S21 Duplicate column name 'c'
> exec
| ALTER TABLE t MODIFY a INT UNIQUE
< error
| 8200 HY000 can't change column constraint (UNIQUE KEY)
> exec
| ALTER TABLE t MODIFY a INT PRIMARY KEY
< error
| 8200 HY000 can't change column constraint (PRIMARY KEY)
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_c_INT_NOT_NULL_DEFAULT_NULL;_ALTER_TABLE_t_ADD_c_INT_DEFAULT_'x';_ALTER_TABLE_t_MODIFY_a_INT_DEFAULT_'x';_ALTER_TABLE_t_ALTER_a_SET_DEFAULT_'x';_ALTER_TABLE_t_ADD_c_DECIMAL(70,_2);_ALTER_TABLE_t_ADD_c_DECIMAL(5,_9);_ALTER_TABLE_t_ADD_c_DATETIME(9);_ALTER_TABLE_t_ADD_c_TEXT_DEFAULT_'x';_ALTER_TABLE_t_ADD_c_JSON_DEFAULT_'{}';_ALTER_TABLE_t_ADD_c_ENUM('a',_'a');_ALTER_TABLE_t_ADD_c_BIT(99);_ALTER_TABLE_t_ADD_c_VARCHAR(20000) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD c INT NOT NULL DEFAULT NULL
< error
| 1067 42000 Invalid default value for 'c'
> exec
| ALTER TABLE t ADD c INT DEFAULT 'x'
< error
| 1067 42000 Invalid default value for 'c'
> exec
| ALTER TABLE t MODIFY a INT DEFAULT 'x'
< error
| 1067 42000 Invalid default value for 'a'
> exec
| ALTER TABLE t ALTER a SET DEFAULT 'x'
< error
| 1067 42000 Invalid default value for 'a'
> exec
| ALTER TABLE t ADD c DECIMAL(70, 2)
< error
| 1426 42000 Too-big precision 70 specified for 'c'. Maximum is 65.
> exec
| ALTER TABLE t ADD c DECIMAL(5, 9)
< error
| 1427 42000 For float(M,D), double(M,D) or decimal(M,D), M must be >= D (column 'c').
> exec
| ALTER TABLE t ADD c DATETIME(9)
< error
| 1426 42000 Too-big precision 9 specified for 'c'. Maximum is 6.
> exec
| ALTER TABLE t ADD c TEXT DEFAULT 'x'
< error
| 1101 42000 BLOB/TEXT/JSON column 'c' can't have a default value
> exec
| ALTER TABLE t ADD c JSON DEFAULT '{}'
< error
| 1101 42000 BLOB/TEXT/JSON column 'c' can't have a default value
> exec
| ALTER TABLE t ADD c ENUM('a', 'a')
< error
| 1291 HY000 Column 'c' has duplicated value 'a' in ENUM
> exec
| ALTER TABLE t ADD c BIT(99)
< error
| 1439 42000 Display width out of range for column 'c' (max = 64)
> exec
| ALTER TABLE t ADD c VARCHAR(20000)
< error
| 1074 42000 Column length too big for column 'c' (max = 16383); use BLOB or TEXT instead
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_CACHE,_NOCACHE;_ALTER_TABLE_t_CACHE,_ADD_COLUMN_c_INT;_ALTER_TABLE_t_ATTRIBUTES_=_'k=v',_ADD_COLUMN_c_INT;_ALTER_TABLE_t_SHARD_ROW_ID_BITS_=_2_COMMENT_'x';_ALTER_TABLE_t_COMMENT_'x',_SHARD_ROW_ID_BITS_=_3;_ALTER_TABLE_t_COMMENT_'y',_SHARD_ROW_ID_BITS_=_2;_ALTER_TABLE_t_AUTO_ID_CACHE_=_5,_COMMENT_'x';_ALTER_TABLE_t_AUTO_ID_CACHE_=_5_COMMENT_=_'x',_ADD_COLUMN_c_INT default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t CACHE, NOCACHE
< error
| 8200 HY000 Unsupported multi schema change for alter table cache
> exec
| ALTER TABLE t CACHE, ADD COLUMN c INT
< error
| 8200 HY000 Unsupported multi schema change for alter table cache
> exec
| ALTER TABLE t ATTRIBUTES = 'k=v', ADD COLUMN c INT
< error
| 8200 HY000 Unsupported multi schema change for alter table attributes
> exec
| ALTER TABLE t SHARD_ROW_ID_BITS = 2 COMMENT 'x'
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', SHARD_ROW_ID_BITS = 3
< error
| 8200 HY000 Unsupported multi schema change for shard row ID
> exec
| ALTER TABLE t COMMENT 'y', SHARD_ROW_ID_BITS = 2
< ok 0 0
> exec
| ALTER TABLE t AUTO_ID_CACHE = 5, COMMENT 'x'
< error
| 8200 HY000 Unsupported multi schema change for modify auto id cache
> exec
| ALTER TABLE t AUTO_ID_CACHE = 5 COMMENT = 'x', ADD COLUMN c INT
< error
| 8200 HY000 Unsupported multi schema change for modify auto id cache
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T! SHARD_ROW_ID_BITS=2 */ COMMENT='y'

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_CHARSET_latin1;_ALTER_TABLE_t_CONVERT_TO_CHARACTER_SET_latin1;_ALTER_TABLE_t_CONVERT_TO_CHARACTER_SET_utf8mb4_COLLATE_utf8mb4_general_ci;_ALTER_TABLE_t_CHARSET_nope;_ALTER_TABLE_t_COLLATE_nope;_ALTER_TABLE_t_ENGINE_=_nope;_ALTER_TABLE_t_AUTO_ID_CACHE_=_1;_ALTER_TABLE_t_TTL_=_a_+_INTERVAL_1_DAY;_ALTER_TABLE_t_ADD_d_DATETIME;_ALTER_TABLE_t_TTL_=_d_+_INTERVAL_1_DAY;_ALTER_TABLE_t_DROP_COLUMN_d;_ALTER_TABLE_t_MODIFY_d_INT;_ALTER_TABLE_t_REMOVE_TTL;_ALTER_TABLE_t_DROP_COLUMN_d default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t CHARSET latin1
< error
| 8200 HY000 Unsupported modify charset from utf8mb4 to latin1
> exec
| ALTER TABLE t CONVERT TO CHARACTER SET latin1
< error
| 8200 HY000 Unsupported modify charset from utf8mb4 to latin1
> exec
| ALTER TABLE t CONVERT TO CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci
< ok 0 0
> exec
| ALTER TABLE t CHARSET nope
< error
| 1115 42000 Unknown character set: 'nope'
> exec
| ALTER TABLE t COLLATE nope
< error
| 1273 HY000 Unknown collation: 'nope'
> exec
| ALTER TABLE t ENGINE = nope
< error
| 1286 42000 Unknown storage engine 'nope'
> exec
| ALTER TABLE t AUTO_ID_CACHE = 1
< error
| 1105 HY000 Can't Alter AUTO_ID_CACHE between 1 and non-1, the underlying implementation is different
> exec
| ALTER TABLE t TTL = a + INTERVAL 1 DAY
< error
| 8148 HY000 Field 'a' is of a not supported type for TTL config, expect DATETIME, DATE or TIMESTAMP
> exec
| ALTER TABLE t ADD d DATETIME
< ok 0 0
> exec
| ALTER TABLE t TTL = d + INTERVAL 1 DAY
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN d
< error
| 8149 HY000 Cannot drop column 'd': needed in TTL config
> exec
| ALTER TABLE t MODIFY d INT
< error
| 8148 HY000 Field 'd' is of a not supported type for TTL config, expect DATETIME, DATE or TIMESTAMP
> exec
| ALTER TABLE t REMOVE TTL
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN d
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_COMMENT_'x',_AUTO_INCREMENT_=_100;_ALTER_TABLE_t_COMMENT_'x',_ENGINE_=_InnoDB;_ALTER_TABLE_t_COMMENT_'x',_ROW_FORMAT_=_COMPACT;_ALTER_TABLE_t_COMMENT_'x',_DISABLE_KEYS;_ALTER_TABLE_t_COMMENT_'x',_WITH_VALIDATION;_ALTER_TABLE_t_COMMENT_'x',_ADD_FULLTEXT_INDEX_ft_(b);_ALTER_TABLE_t_COMMENT_'x',_CHARSET_utf8mb4,_COLLATE_utf8mb4_general_ci default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', AUTO_INCREMENT = 100
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', ENGINE = InnoDB
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', ROW_FORMAT = COMPACT
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', DISABLE KEYS
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', WITH VALIDATION
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', ADD FULLTEXT INDEX ft (b)
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', CHARSET utf8mb4, COLLATE utf8mb4_general_ci
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci COMMENT='x'

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_COMMENT_'x',_RENAME_TO_t2;_ALTER_TABLE_t_RENAME_TO_t2,_RENAME_TO_t3;_ALTER_TABLE_t_RENAME_TO_T,_ADD_COLUMN_c_INT;_ALTER_TABLE_t_ADD_COLUMN_d_INT,_RENAME_TO_t;_ALTER_TABLE_t_ALGORITHM_=_INPLACE,_LOCK_=_NONE,_COMMENT_'y' default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', RENAME TO t2
< error
| 8200 HY000 Unsupported multi schema change for rename table
> exec
| ALTER TABLE t RENAME TO t2, RENAME TO t3
< error
| 8200 HY000 Unsupported multi schema change for rename table
> exec
| ALTER TABLE t RENAME TO T, ADD COLUMN c INT
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN d INT, RENAME TO t
< ok 0 0
> exec
| ALTER TABLE t ALGORITHM = INPLACE, LOCK = NONE, COMMENT 'y'
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   `d` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin COMMENT='y'

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_DROP_COLUMN_IF_EXISTS_a,_DROP_COLUMN_b;_ALTER_TABLE_t_CHANGE_IF_EXISTS_z_y_INT;_ALTER_TABLE_t_CHANGE_IF_EXISTS_b_y_INT;_ALTER_TABLE_t_DROP_INDEX_IF_EXISTS_z,_ADD_INDEX_z_(y) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN IF EXISTS a, DROP COLUMN b
< error
| 1090 42000 You can't delete all columns with ALTER TABLE; use DROP TABLE instead
> exec
| ALTER TABLE t CHANGE IF EXISTS z y INT
< ok 0 0
> exec
| ALTER TABLE t CHANGE IF EXISTS b y INT
< ok 0 0
> exec
| ALTER TABLE t DROP INDEX IF EXISTS z, ADD INDEX z (y)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `y` int DEFAULT NULL,
|   KEY `z` (`y`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_DROP_COLUMN_a,_DROP_COLUMN_b;_ALTER_TABLE_t_DROP_COLUMN_a,_DROP_COLUMN_b,_ADD_COLUMN_c_INT;_ALTER_TABLE_t_DROP_COLUMN_c;_ALTER_TABLE_t_DROP_COLUMN_a default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, DROP COLUMN b
< error
| 1090 42000 You can't delete all columns with ALTER TABLE; use DROP TABLE instead
> exec
| ALTER TABLE t DROP COLUMN a, DROP COLUMN b, ADD COLUMN c INT
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN c
< error
| 1090 42000 can't drop only column c in table t
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 1091 42000 Can't DROP 'a'; check that column/key exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `c` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_ALTER_TABLE_t_ADD_y_INT;_CREATE_INDEX_k_ON_t_(x);_DROP_TEMPORARY_TABLE_t;_ALTER_TABLE_t_ADD_y_INT;_CREATE_TEMPORARY_TABLE_u_(x_INT,_FOREIGN_KEY_(x)_REFERENCES_t_(a));_CREATE_TEMPORARY_TABLE_u_(x_INT)_PARTITION_BY_HASH_(x)_PARTITIONS_2;_CREATE_TEMPORARY_TABLE_u_LIKE_t default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
< ok 0 0
> exec
| ALTER TABLE t ADD y INT
< error
| 8200 HY000 TiDB doesn't support ALTER TABLE for local temporary table
> exec
| CREATE INDEX k ON t (x)
< error
| 8200 HY000 TiDB doesn't support CREATE INDEX for local temporary table
> exec
| DROP TEMPORARY TABLE t
< ok 0 0
> exec
| ALTER TABLE t ADD y INT
< ok 0 0
> exec
| CREATE TEMPORARY TABLE u (x INT, FOREIGN KEY (x) REFERENCES t (a))
< error
| 1215 HY000 Cannot add foreign key constraint
> exec
| CREATE TEMPORARY TABLE u (x INT) PARTITION BY HASH (x) PARTITIONS 2
< error
| 1562 HY000 Cannot create temporary table with partitions
> exec
| CREATE TEMPORARY TABLE u LIKE t
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `y` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_a,_a_FROM_t;_CREATE_VIEW_v_AS_SELECT_zz_FROM_t;_CREATE_VIEW_v_(x)_AS_SELECT_a,_b_FROM_t;_CREATE_VIEW_v0_(x)_AS_SELECT_a_FROM_t_ORDER_BY_b;_CREATE_VIEW_v1_(x)_AS_SELECT_a_+_1_FROM_t_GROUP_BY_a;_CREATE_VIEW_v_(x,_y,_z)_AS_SELECT_a,_b_FROM_t;_CREATE_VIEW_v_AS_SELECT_*;_CREATE_VIEW_v_AS_SELECT_nope.*_FROM_t;_CREATE_VIEW_v_AS_SELECT_a_FROM_t_WHERE_a_>_?;_CREATE_VIEW_v_AS_SELECT_@x;_CREATE_VIEW_v_AS_SELECT_nosuch(a)_FROM_t;_CREATE_VIEW_v_AS_SELECT_`abs`(a)_FROM_t;_CREATE_OR_REPLACE_VIEW_v_AS_SELECT_`now`()_AS_n;_CREATE_OR_REPLACE_VIEW_v_AS_SELECT_NEXTVAL(t) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a, a FROM t
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| CREATE VIEW v AS SELECT zz FROM t
< error
| 1054 42S22 Unknown column 'zz' in 'field list'
> exec
| CREATE VIEW v (x) AS SELECT a, b FROM t
< error
| 1353 HY000 In definition of view, derived table or common table expression, SELECT list and column names list have different column counts
> exec
| CREATE VIEW v0 (x) AS SELECT a FROM t ORDER BY b
< ok 0 0
> exec
| CREATE VIEW v1 (x) AS SELECT a + 1 FROM t GROUP BY a
< ok 0 0
> exec
| CREATE VIEW v (x, y, z) AS SELECT a, b FROM t
< error
| 1353 HY000 In definition of view, derived table or common table expression, SELECT list and column names list have different column counts
> exec
| CREATE VIEW v AS SELECT *
< error
| 1051 42S02 Unknown table ''
> exec
| CREATE VIEW v AS SELECT nope.* FROM t
< error
| 1051 42S02 Unknown table 'nope'
> exec
| CREATE VIEW v AS SELECT a FROM t WHERE a > ?
< error
| 1149 42000 syntax error, unexpected '?'
> exec
| CREATE VIEW v AS SELECT @x
< error
| 1351 HY000 View's SELECT contains a variable or parameter
> exec
| CREATE VIEW v AS SELECT nosuch(a) FROM t
< error
| 1305 42000 FUNCTION test.nosuch does not exist
> exec
| CREATE VIEW v AS SELECT `abs`(a) FROM t
< ok 0 0
> exec
| CREATE OR REPLACE VIEW v AS SELECT `now`() AS n
< ok 0 0
> exec
| CREATE OR REPLACE VIEW v AS SELECT NEXTVAL(t)
< error
| 1347 HY000 'test.t' is not SEQUENCE
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_a_FROM_t;_CREATE_INDEX_k_ON_v_(a);_CREATE_INDEX_k_ON_v_((1_+_1));_CREATE_VIEW_w_AS_SELECT_RANK()_OVER_w_FROM_t;_CREATE_VIEW_w_AS_SELECT_SUM(a)_OVER_(ROWS_BETWEEN_CURRENT_ROW_AND_1_PRECEDING)_FROM_t default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a FROM t
< ok 0 0
> exec
| CREATE INDEX k ON v (a)
< error
| 1105 HY000 Unknown charset 
> exec
| CREATE INDEX k ON v ((1 + 1))
< ok 0 0
> exec
| CREATE VIEW w AS SELECT RANK() OVER w FROM t
< error
| 3579 HY000 Window name 'w' is not defined.
> exec
| CREATE VIEW w AS SELECT SUM(a) OVER (ROWS BETWEEN CURRENT ROW AND 1 PRECEDING) FROM t
< error
| 3586 HY000 Window '<unnamed window>': frame start or end is negative, NULL or of non-integral type
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT,_KEY_i_(b))_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(20));_ALTER_TABLE_t_COMMENT_'x',_ADD_PARTITION_(PARTITION_p2_VALUES_LESS_THAN_(30));_ALTER_TABLE_t_COMMENT_'x',_DROP_PARTITION_p1;_ALTER_TABLE_t_COMMENT_'x',_TRUNCATE_PARTITION_p1;_ALTER_TABLE_t_COMMENT_'x',_DROP_PARTITION_p9;_ALTER_TABLE_t_ADD_COLUMN_c_INT,_ADD_INDEX_k_(b) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT, KEY i (b)) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20))
< ok 0 0
> exec
| ALTER TABLE t COMMENT 'x', ADD PARTITION (PARTITION p2 VALUES LESS THAN (30))
< error
| 8200 HY000 Unsupported multi schema change for add partition
> exec
| ALTER TABLE t COMMENT 'x', DROP PARTITION p1
< error
| 8200 HY000 Unsupported multi schema change for drop partition
> exec
| ALTER TABLE t COMMENT 'x', TRUNCATE PARTITION p1
< error
| 8200 HY000 Unsupported multi schema change for truncate partition
> exec
| ALTER TABLE t COMMENT 'x', DROP PARTITION p9
< error
| 1507 HY000 Error in list of partitions to DROP
> exec
| ALTER TABLE t ADD COLUMN c INT, ADD INDEX k (b)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   KEY `i` (`b`),
|   KEY `k` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (`a`)
| (PARTITION `p0` VALUES LESS THAN (10),
|  PARTITION `p1` VALUES LESS THAN (20))

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT,_KEY_i_(b))_PARTITION_BY_RANGE_(a)_(PARTITION_p0_VALUES_LESS_THAN_(10),_PARTITION_p1_VALUES_LESS_THAN_(20));_ALTER_TABLE_t_DROP_COLUMN_a;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_z;_ALTER_TABLE_t_MODIFY_a_BIGINT;_ALTER_TABLE_t_ADD_UNIQUE_u_(b);_ALTER_TABLE_t_ADD_UNIQUE_u_(a,_b);_ALTER_TABLE_t_ADD_PRIMARY_KEY_(b);_ALTER_TABLE_t_DROP_COLUMN_b;_ALTER_TABLE_t_CACHE;_ALTER_TABLE_t_ADD_PARTITION_(PARTITION_p1_VALUES_LESS_THAN_(30));_ALTER_TABLE_t_ADD_PARTITION_(PARTITION_p2_VALUES_LESS_THAN_(15));_ALTER_TABLE_t_DROP_PARTITION_p0;_ALTER_TABLE_t_DROP_PARTITION_p1 default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT, KEY i (b)) PARTITION BY RANGE (a) (PARTITION p0 VALUES LESS THAN (10), PARTITION p1 VALUES LESS THAN (20))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 3855 HY000 Column 'a' has a partitioning function dependency and cannot be dropped or renamed
> exec
| ALTER TABLE t RENAME COLUMN a TO z
< error
| 3855 HY000 Column 'a' has a partitioning function dependency and cannot be dropped or renamed
> exec
| ALTER TABLE t MODIFY a BIGINT
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE u (b)
< error
| 8264 HY000 Global Index is needed for index 'u', since the unique index is not including all partitioning columns, and GLOBAL is not given as IndexOption
> exec
| ALTER TABLE t ADD UNIQUE u (a, b)
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY (b)
< error
| 8264 HY000 Global Index is needed for index 'PRIMARY', since the unique index is not including all partitioning columns, and GLOBAL is not given as IndexOption
> exec
| ALTER TABLE t DROP COLUMN b
< error
| 8200 HY000 can't drop column b with composite index covered or Primary Key covered now
> exec
| ALTER TABLE t CACHE
< error
| 8242 HY000 'partition mode' is unsupported on cache tables.
> exec
| ALTER TABLE t ADD PARTITION (PARTITION p1 VALUES LESS THAN (30))
< error
| 1517 HY000 Duplicate partition name p1
> exec
| ALTER TABLE t ADD PARTITION (PARTITION p2 VALUES LESS THAN (15))
< error
| 1493 HY000 VALUES LESS THAN value must be strictly increasing for each partition
> exec
| ALTER TABLE t DROP PARTITION p0
< ok 0 0
> exec
| ALTER TABLE t DROP PARTITION p1
< error
| 1508 HY000 Cannot remove all partitions, use DROP TABLE instead
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` bigint DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   KEY `i` (`b`),
|   UNIQUE KEY `u` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
| PARTITION BY RANGE (`a`)
| (PARTITION `p1` VALUES LESS THAN (20))

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT,_KEY_k_(a),_KEY_k_(b));_CREATE_TABLE_t_(a_INT,_b_INT,_KEY_k_(a),_UNIQUE_KEY_K_(b));_CREATE_TABLE_t_(a_INT,_a_INT);_CREATE_TABLE_t_(a_INT,_KEY_(a),_KEY_(a));_CREATE_TABLE_u_(a_INT,_KEY_`PRIMARY`_(a));_CREATE_TABLE_u_(a_INT_PRIMARY_KEY,_PRIMARY_KEY_(a));_CREATE_TABLE_u_(a_INT,_KEY_k_(zz)) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT, KEY k (a), KEY k (b))
< error
| 1061 42000 Duplicate key name 'k'
> exec
| CREATE TABLE t (a INT, b INT, KEY k (a), UNIQUE KEY K (b))
< error
| 1061 42000 Duplicate key name 'K'
> exec
| CREATE TABLE t (a INT, a INT)
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| CREATE TABLE t (a INT, KEY (a), KEY (a))
< ok 0 0
> exec
| CREATE TABLE u (a INT, KEY `PRIMARY` (a))
< error
| 1280 42000 Incorrect index name 'PRIMARY'
> exec
| CREATE TABLE u (a INT PRIMARY KEY, PRIMARY KEY (a))
< error
| 1068 42000 Multiple primary key defined
> exec
| CREATE TABLE u (a INT, KEY k (zz))
< error
| 1072 42000 column does not exist: zz
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   KEY `a` (`a`),
|   KEY `a_2` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_b_INT_AS_(`rand`())_VIRTUAL);_CREATE_TABLE_t_(a_INT,_b_INT_AS_(`abs`(a))_VIRTUAL);_ALTER_TABLE_t_ADD_INDEX_e_((`rand`()));_ALTER_TABLE_t_ADD_INDEX_e_((`now`())) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, b INT AS (`rand`()) VIRTUAL)
< error
| 3102 HY000 Expression of generated column 'b' contains a disallowed function.
> exec
| CREATE TABLE t (a INT, b INT AS (`abs`(a)) VIRTUAL)
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX e ((`rand`()))
< error
| 3758 HY000 Expression of expression index 'e' contains a disallowed function
> exec
| ALTER TABLE t ADD INDEX e ((`now`()))
< error
| 3758 HY000 Expression of expression index 'e' contains a disallowed function
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int GENERATED ALWAYS AS (abs(`a`)) VIRTUAL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_g_INT_AS_(a_+_1),_h_INT_AS_(g_+_1)_STORED,_KEY_kg_(g));_ALTER_TABLE_t_DROP_COLUMN_a;_ALTER_TABLE_t_DROP_COLUMN_h,_DROP_COLUMN_g;_ALTER_TABLE_t_MODIFY_g_INT;_ALTER_TABLE_t_MODIFY_g_INT_AS_(a_+_2);_ALTER_TABLE_t_MODIFY_h_INT;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_z;_ALTER_TABLE_t_ADD_x_INT_AS_(nope_+_1);_ALTER_TABLE_t_ADD_x_INT_AS_(RAND());_ALTER_TABLE_t_ADD_x_INT_AS_(a_+_1)_STORED;_ALTER_TABLE_t_DROP_COLUMN_h default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, g INT AS (a + 1), h INT AS (g + 1) STORED, KEY kg (g))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 3108 HY000 Column 'a' has a generated column dependency.
> exec
| ALTER TABLE t DROP COLUMN h, DROP COLUMN g
< error
| 3108 HY000 Column 'g' has a generated column dependency.
> exec
| ALTER TABLE t MODIFY g INT
< error
| 3106 HY000 'Changing the STORED status' is not supported for generated columns.
> exec
| ALTER TABLE t MODIFY g INT AS (a + 2)
< error
| 3106 HY000 'modifying an indexed column' is not supported for generated columns.
> exec
| ALTER TABLE t MODIFY h INT
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO z
< error
| 3108 HY000 Column 'a' has a generated column dependency.
> exec
| ALTER TABLE t ADD x INT AS (nope + 1)
< error
| 1054 42S22 Unknown column 'nope' in 'generated column function'
> exec
| ALTER TABLE t ADD x INT AS (RAND())
< error
| 3102 HY000 Expression of generated column 'x' contains a disallowed function.
> exec
| ALTER TABLE t ADD x INT AS (a + 1) STORED
< error
| 3106 HY000 'Adding generated stored column through ALTER TABLE' is not supported for generated columns.
> exec
| ALTER TABLE t DROP COLUMN h
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `g` int GENERATED ALWAYS AS (`a` + 1) VIRTUAL,
|   KEY `kg` (`g`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT,_s_INT_AS_(a_+_1)_STORED,_v_INT_AS_(a_+_1));_ALTER_TABLE_t_MODIFY_a_INT_AS_(1)_STORED;_ALTER_TABLE_t_MODIFY_s_INT_AS_(a_+_1)_STORED;_ALTER_TABLE_t_MODIFY_s_INT;_ALTER_TABLE_t_MODIFY_v_INT_AS_(2)_STORED;_ALTER_TABLE_t_MODIFY_a_INT_AS_(1);_ALTER_TABLE_t_MODIFY_v_INT_AS_(a_+_2);_ALTER_TABLE_t_MODIFY_v_INT default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT, s INT AS (a + 1) STORED, v INT AS (a + 1))
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT AS (1) STORED
< error
| 3106 HY000 'modifying a stored column' is not supported for generated columns.
> exec
| ALTER TABLE t MODIFY s INT AS (a + 1) STORED
< ok 0 0
> exec
| ALTER TABLE t MODIFY s INT
< ok 0 0
> exec
| ALTER TABLE t MODIFY v INT AS (2) STORED
< error
| 3106 HY000 'Changing the STORED status' is not supported for generated columns.
> exec
| ALTER TABLE t MODIFY a INT AS (1)
< error
| 3106 HY000 'Changing the STORED status' is not supported for generated columns.
> exec
| ALTER TABLE t MODIFY v INT AS (a + 2)
< ok 0 0
> exec
| ALTER TABLE t MODIFY v INT
< error
| 3106 HY000 'Changing the STORED status' is not supported for generated columns.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `s` int DEFAULT NULL,
|   `v` int GENERATED ALWAYS AS (`a` + 2) VIRTUAL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT_AUTO_INCREMENT);_CREATE_TABLE_u_(a_INT_AUTO_INCREMENT,_b_INT_AUTO_INCREMENT,_KEY_(a),_KEY_(b));_DROP_TABLE_t;_CREATE_TABLE_t_(a_BIGINT_AUTO_RANDOM_PRIMARY_KEY,_b_INT);_ALTER_TABLE_t_ADD_c_BIGINT_AUTO_RANDOM;_ALTER_TABLE_t_DROP_COLUMN_a;_ALTER_TABLE_t_AUTO_RANDOM_BASE_=_5 default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT AUTO_INCREMENT)
< ok 0 0
> exec
| CREATE TABLE u (a INT AUTO_INCREMENT, b INT AUTO_INCREMENT, KEY (a), KEY (b))
< error
| 1075 42000 Incorrect table definition; there can be only one auto column and it must be defined as a key
> exec
| DROP TABLE t
< ok 0 0
> exec
| CREATE TABLE t (a BIGINT AUTO_RANDOM PRIMARY KEY, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD c BIGINT AUTO_RANDOM
< error
| 8216 HY000 Invalid auto random: unsupported add column 'c' constraint AUTO_RANDOM when altering 'test.t'
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 8200 HY000 Unsupported drop integer primary key
> exec
| ALTER TABLE t AUTO_RANDOM_BASE = 5
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` bigint NOT NULL /*T![auto_rand] AUTO_RANDOM(5) */,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`a`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin /*T![auto_rand_base] AUTO_RANDOM_BASE=5 */

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT_NOT_NULL,_b_INT_NOT_NULL,_PRIMARY_KEY_(a)_NONCLUSTERED);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(b);_ALTER_TABLE_t_DROP_PRIMARY_KEY;_ALTER_TABLE_t_ADD_PRIMARY_KEY_(b)_NONCLUSTERED;_ALTER_TABLE_t_DROP_INDEX_`PRIMARY` default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT NOT NULL, b INT NOT NULL, PRIMARY KEY (a) NONCLUSTERED)
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (b)
< error
| 1068 42000 Multiple primary key defined
> exec
| ALTER TABLE t DROP PRIMARY KEY
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY (b) NONCLUSTERED
< ok 0 0
> exec
| ALTER TABLE t DROP INDEX `PRIMARY`
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int NOT NULL,
|   `b` int NOT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT_NULL_PRIMARY_KEY);_CREATE_TABLE_t_(a_VARCHAR(9),_KEY_(a(0)));_CREATE_TABLE_t_(a_DECIMAL(40,_31));_CREATE_TABLE_t_(a_JSON,_v_INT_AS_(1)_VIRTUAL);_ALTER_TABLE_t_ADD_INDEX_e_((a->'$.x'));_ALTER_TABLE_t_ADD_INDEX_e_((a->>'$.x'));_ALTER_TABLE_t_ADD_FOREIGN_KEY_(v)_REFERENCES_t_(v) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT NULL PRIMARY KEY)
< error
| 1171 42000 All parts of a PRIMARY KEY must be NOT NULL; if you need NULL in a key, use UNIQUE instead
> exec
| CREATE TABLE t (a VARCHAR(9), KEY (a(0)))
< error
| 1391 HY000 Key part 'a' length cannot be 0
> exec
| CREATE TABLE t (a DECIMAL(40, 31))
< error
| 1425 42000 Too big scale 31 specified for column 'a'. Maximum is 30.
> exec
| CREATE TABLE t (a JSON, v INT AS (1) VIRTUAL)
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX e ((a->'$.x'))
< error
| 3753 HY000 Cannot create an expression index on a function that returns a JSON or GEOMETRY value
> exec
| ALTER TABLE t ADD INDEX e ((a->>'$.x'))
< error
| 3757 HY000 Cannot create an expression index on an expression that returns a BLOB or TEXT. Please consider using CAST
> exec
| ALTER TABLE t ADD FOREIGN KEY (v) REFERENCES t (v)
< error
| 3733 HY000 Foreign key 'fk_1' uses virtual column 'v' which is not supported.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` json DEFAULT NULL,
|   `v` int GENERATED ALWAYS AS (1) VIRTUAL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT_PRIMARY_KEY,_b_INT);_ALTER_TABLE_t_MODIFY_a_BIGINT;_ALTER_TABLE_t_MODIFY_a_VARCHAR(10);_ALTER_TABLE_t_CHANGE_a_z_INT;_ALTER_TABLE_t_MODIFY_z_INT_NULL;_ALTER_TABLE_t_MODIFY_b_VARCHAR(10);_ALTER_TABLE_t_MODIFY_b_INT_UNSIGNED;_ALTER_TABLE_t_MODIFY_b_TINYINT;_ALTER_TABLE_t_DROP_COLUMN_z default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT PRIMARY KEY, b INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a BIGINT
< ok 0 0
> exec
| ALTER TABLE t MODIFY a VARCHAR(10)
< error
| 8200 HY000 Unsupported modify column: this column has primary key flag
> exec
| ALTER TABLE t CHANGE a z INT
< error
| 8200 HY000 Unsupported modify column: this column has primary key flag
> exec
| ALTER TABLE t MODIFY z INT NULL
< error
| 1054 42S22 Unknown column 'z' in 't'
> exec
| ALTER TABLE t MODIFY b VARCHAR(10)
< ok 0 0
> exec
| ALTER TABLE t MODIFY b INT UNSIGNED
< ok 0 0
> exec
| ALTER TABLE t MODIFY b TINYINT
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN z
< error
| 1091 42000 Can't DROP 'z'; check that column/key exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` bigint NOT NULL,
|   `b` tinyint DEFAULT NULL,
|   PRIMARY KEY (`a`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_INT_PRIMARY_KEY_NONCLUSTERED);_ALTER_TABLE_t_ALTER_INDEX_`PRIMARY`_VISIBLE;_ALTER_TABLE_t_ALTER_INDEX_`PRIMARY`_INVISIBLE;_DROP_TABLE_t;_CREATE_TABLE_t_(a_INT_PRIMARY_KEY);_ALTER_TABLE_t_ALTER_INDEX_`primary`_VISIBLE default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a INT PRIMARY KEY NONCLUSTERED)
< ok 0 0
> exec
| ALTER TABLE t ALTER INDEX `PRIMARY` VISIBLE
< ok 0 0
> exec
| ALTER TABLE t ALTER INDEX `PRIMARY` INVISIBLE
< error
| 3522 HY000 A primary key index cannot be invisible
> exec
| DROP TABLE t
< ok 0 0
> exec
| CREATE TABLE t (a INT PRIMARY KEY)
< ok 0 0
> exec
| ALTER TABLE t ALTER INDEX `primary` VISIBLE
< error
| 1176 42000 Key 'primary' doesn't exist in table 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int NOT NULL,
|   PRIMARY KEY (`a`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_VARCHAR(40),_b_INT,_KEY_k_(a(30)));_ALTER_TABLE_t_MODIFY_a_INT default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a VARCHAR(40), b INT, KEY k (a(30)))
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   KEY `k` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_VARCHAR(40),_b_INT,_KEY_k_(a(30)));_ALTER_TABLE_t_MODIFY_a_TEXT;_ALTER_TABLE_t_ADD_INDEX_k2_(a);_ALTER_TABLE_t_ADD_s_TEXT,_ADD_INDEX_k3_(s) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a VARCHAR(40), b INT, KEY k (a(30)))
< ok 0 0
> exec
| ALTER TABLE t MODIFY a TEXT
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX k2 (a)
< error
| 1170 42000 BLOB/TEXT column 'a' used in key specification without a key length
> exec
| ALTER TABLE t ADD s TEXT, ADD INDEX k3 (s)
< error
| 1072 42000 column does not exist: s
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` text DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   KEY `k` (`a`(30))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_VARCHAR(40),_b_INT,_KEY_k_(a(30),_b));_ALTER_TABLE_t_MODIFY_a_VARCHAR(50);_ALTER_TABLE_t_MODIFY_a_VARCHAR(30);_ALTER_TABLE_t_MODIFY_a_VARCHAR(20);_ALTER_TABLE_t_ADD_INDEX_k2_(b(3));_ALTER_TABLE_t_ADD_INDEX_k2_(a(60)) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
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
| ALTER TABLE t MODIFY a VARCHAR(20)
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX k2 (b(3))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> exec
| ALTER TABLE t ADD INDEX k2 (a(60))
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` varchar(20) DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   KEY `k` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(a_VARCHAR(9),_b_INT)_PARTITION_BY_RANGE_(LENGTH(a))_(PARTITION_p0_VALUES_LESS_THAN_(3));_CREATE_TABLE_t_(b_INT)_PARTITION_BY_RANGE_(RAND())_(PARTITION_p0_VALUES_LESS_THAN_(1));_CREATE_TABLE_t_(b_INT) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (a VARCHAR(9), b INT) PARTITION BY RANGE (LENGTH(a)) (PARTITION p0 VALUES LESS THAN (3))
< error
| 1564 HY000 This partition function is not allowed
> exec
| CREATE TABLE t (b INT) PARTITION BY RANGE (RAND()) (PARTITION p0 VALUES LESS THAN (1))
< error
| 1564 HY000 This partition function is not allowed
> exec
| CREATE TABLE t (b INT)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(id_INT,_pid_INT,_KEY_(id),_FOREIGN_KEY_(pid)_REFERENCES_t_(id));_ALTER_TABLE_t_RENAME_COLUMN_id_TO_i2,_ADD_COLUMN_extra_INT;_ALTER_TABLE_t_CHANGE_i2_i3_INT,_ADD_COLUMN_more_INT;_ALTER_TABLE_t_DROP_COLUMN_i3,_ADD_COLUMN_last_INT;_ALTER_TABLE_t_DROP_COLUMN_i3;_ALTER_TABLE_t_DROP_COLUMN_pid default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (id INT, pid INT, KEY (id), FOREIGN KEY (pid) REFERENCES t (id))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN id TO i2, ADD COLUMN extra INT
< ok 0 0
> exec
| ALTER TABLE t CHANGE i2 i3 INT, ADD COLUMN more INT
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN i3, ADD COLUMN last INT
< error
| 1829 HY000 Cannot drop column 'i3': needed in a foreign key constraint 'fk_1' of table 't'
> exec
| ALTER TABLE t DROP COLUMN i3
< error
| 1829 HY000 Cannot drop column 'i3': needed in a foreign key constraint 'fk_1' of table 't'
> exec
| ALTER TABLE t DROP COLUMN pid
< error
| 1828 HY000 Cannot drop column 'pid': needed in a foreign key constraint 'fk_1'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `i3` int DEFAULT NULL,
|   `pid` int DEFAULT NULL,
|   `extra` int DEFAULT NULL,
|   `more` int DEFAULT NULL,
|   KEY `id` (`i3`),
|   KEY `fk_1` (`pid`),
|   CONSTRAINT `fk_1` FOREIGN KEY (`pid`) REFERENCES `t` (`i3`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_c_VARCHAR(20),_KEY_i_(a),_KEY_j_(a,_b));_ALTER_TABLE_t_ADD_COLUMN_g_INT_AS_(a_+_1),_DROP_COLUMN_b;_ALTER_TABLE_t_ADD_COLUMN_g_INT_AS_(a_+_1),_MODIFY_a_BIGINT;_ALTER_TABLE_t_ADD_COLUMN_h_INT_AS_(g_+_1),_ADD_COLUMN_k_INT_AS_(h_+_1);_ALTER_TABLE_t_DROP_COLUMN_g,_DROP_COLUMN_h;_ALTER_TABLE_t_ADD_INDEX_e_((a_+_1)),_MODIFY_a_BIGINT default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, c VARCHAR(20), KEY i (a), KEY j (a, b))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN g INT AS (a + 1), DROP COLUMN b
< error
| 8200 HY000 can't drop column b with composite index covered or Primary Key covered now
> exec
| ALTER TABLE t ADD COLUMN g INT AS (a + 1), MODIFY a BIGINT
< error
| 8200 HY000 Unsupported operate same column 'a'
> exec
| ALTER TABLE t ADD COLUMN h INT AS (g + 1), ADD COLUMN k INT AS (h + 1)
< error
| 1054 42S22 Unknown column 'g' in 'generated column function'
> exec
| ALTER TABLE t DROP COLUMN g, DROP COLUMN h
< error
| 1091 42000 Can't DROP 'g'; check that column/key exists
> exec
| ALTER TABLE t ADD INDEX e ((a + 1)), MODIFY a BIGINT
< error
| 8200 HY000 Unsupported operate same column 'a'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` varchar(20) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `i` (`a`),
|   KEY `j` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_c_VARCHAR(20),_KEY_i_(a),_KEY_j_(a,_b));_ALTER_TABLE_t_ADD_COLUMN_x_INT,_ADD_COLUMN_X_INT;_ALTER_TABLE_t_DROP_COLUMN_c,_DROP_COLUMN_c;_ALTER_TABLE_t_MODIFY_a_BIGINT,_MODIFY_a_INT;_ALTER_TABLE_t_MODIFY_a_BIGINT,_ALTER_a_SET_DEFAULT_1;_ALTER_TABLE_t_ALTER_a_SET_DEFAULT_1,_ALTER_a_DROP_DEFAULT;_ALTER_TABLE_t_CHANGE_a_x_INT,_CHANGE_b_x_INT;_ALTER_TABLE_t_ADD_COLUMN_x_INT,_RENAME_COLUMN_a_TO_x default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, c VARCHAR(20), KEY i (a), KEY j (a, b))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN x INT, ADD COLUMN X INT
< error
| 8200 HY000 Unsupported operate same column 'x'
> exec
| ALTER TABLE t DROP COLUMN c, DROP COLUMN c
< error
| 8200 HY000 Unsupported operate same column 'c'
> exec
| ALTER TABLE t MODIFY a BIGINT, MODIFY a INT
< error
| 8200 HY000 Unsupported operate same column 'a'
> exec
| ALTER TABLE t MODIFY a BIGINT, ALTER a SET DEFAULT 1
< error
| 8200 HY000 Unsupported operate same column 'a'
> exec
| ALTER TABLE t ALTER a SET DEFAULT 1, ALTER a DROP DEFAULT
< error
| 8200 HY000 Unsupported operate same column 'a'
> exec
| ALTER TABLE t CHANGE a x INT, CHANGE b x INT
< error
| 8200 HY000 Unsupported operate same column 'x'
> exec
| ALTER TABLE t ADD COLUMN x INT, RENAME COLUMN a TO x
< error
| 8200 HY000 Unsupported operate same column 'x'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` varchar(20) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `i` (`a`),
|   KEY `j` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_c_VARCHAR(20),_KEY_i_(a),_KEY_j_(a,_b));_ALTER_TABLE_t_ADD_COLUMN_x_INT,_ADD_INDEX_k_(x);_ALTER_TABLE_t_ADD_INDEX_k_(x),_ADD_COLUMN_x_INT;_ALTER_TABLE_t_ADD_COLUMN_x_INT,_ADD_COLUMN_y_INT_AFTER_x;_ALTER_TABLE_t_ADD_COLUMN_x_INT,_DROP_COLUMN_x;_ALTER_TABLE_t_ADD_COLUMN_x_INT,_MODIFY_x_BIGINT default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, c VARCHAR(20), KEY i (a), KEY j (a, b))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN x INT, ADD INDEX k (x)
< error
| 1072 42000 column does not exist: x
> exec
| ALTER TABLE t ADD INDEX k (x), ADD COLUMN x INT
< error
| 1072 42000 column does not exist: x
> exec
| ALTER TABLE t ADD COLUMN x INT, ADD COLUMN y INT AFTER x
< error
| 1054 42S22 Unknown column 'x' in 't'
> exec
| ALTER TABLE t ADD COLUMN x INT, DROP COLUMN x
< error
| 1091 42000 Can't DROP 'x'; check that column/key exists
> exec
| ALTER TABLE t ADD COLUMN x INT, MODIFY x BIGINT
< error
| 1054 42S22 Unknown column 'x' in 't'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` varchar(20) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `i` (`a`),
|   KEY `j` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_c_VARCHAR(20),_KEY_i_(a),_KEY_j_(a,_b));_ALTER_TABLE_t_ADD_INDEX_k_(a),_ADD_INDEX_k_(b);_ALTER_TABLE_t_ADD_INDEX_(a),_ADD_INDEX_(a);_ALTER_TABLE_t_ADD_INDEX_(a),_ADD_INDEX_(b);_ALTER_TABLE_t_DROP_INDEX_i,_DROP_INDEX_I;_ALTER_TABLE_t_ALTER_INDEX_i_INVISIBLE,_ALTER_INDEX_i_VISIBLE;_ALTER_TABLE_t_ALTER_INDEX_i_INVISIBLE,_DROP_INDEX_i;_ALTER_TABLE_t_ADD_UNIQUE_k_(a),_ADD_INDEX_k_(a) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, c VARCHAR(20), KEY i (a), KEY j (a, b))
< ok 0 0
> exec
| ALTER TABLE t ADD INDEX k (a), ADD INDEX k (b)
< error
| 8200 HY000 Unsupported operate same index 'k'
> exec
| ALTER TABLE t ADD INDEX (a), ADD INDEX (a)
< error
| 8200 HY000 Unsupported operate same index 'a'
> exec
| ALTER TABLE t ADD INDEX (a), ADD INDEX (b)
< ok 0 0
> exec
| ALTER TABLE t DROP INDEX i, DROP INDEX I
< error
| 8200 HY000 Unsupported operate same index 'i'
> exec
| ALTER TABLE t ALTER INDEX i INVISIBLE, ALTER INDEX i VISIBLE
< error
| 8200 HY000 Unsupported operate same index 'i'
> exec
| ALTER TABLE t ALTER INDEX i INVISIBLE, DROP INDEX i
< error
| 8200 HY000 Unsupported operate same index 'i'
> exec
| ALTER TABLE t ADD UNIQUE k (a), ADD INDEX k (a)
< error
| 8200 HY000 Unsupported operate same index 'k'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` varchar(20) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `i` (`a`),
|   KEY `j` (`a`,`b`),
|   KEY `a` (`a`),
|   KEY `b` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_c_VARCHAR(20),_KEY_i_(a),_KEY_j_(a,_b));_ALTER_TABLE_t_ADD_PRIMARY_KEY_(a),_DROP_PRIMARY_KEY;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(a) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, c VARCHAR(20), KEY i (a), KEY j (a, b))
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY (a), DROP PRIMARY KEY
< error
| 1068 42000 Multiple primary key defined
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (a)
< error
| 8200 HY000 Unsupported drop primary key when the table is using clustered index
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` varchar(20) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `i` (`a`),
|   KEY `j` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_c_VARCHAR(20),_KEY_i_(a),_KEY_j_(a,_b));_ALTER_TABLE_t_DROP_COLUMN_b,_DROP_INDEX_j;_ALTER_TABLE_t_DROP_INDEX_j,_DROP_COLUMN_b;_ALTER_TABLE_t_DROP_INDEX_j;_ALTER_TABLE_t_DROP_COLUMN_a,_DROP_INDEX_i;_ALTER_TABLE_t_DROP_COLUMN_b,_DROP_COLUMN_c default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, c VARCHAR(20), KEY i (a), KEY j (a, b))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN b, DROP INDEX j
< error
| 8200 HY000 can't drop column b with composite index covered or Primary Key covered now
> exec
| ALTER TABLE t DROP INDEX j, DROP COLUMN b
< error
| 8200 HY000 can't drop column b with composite index covered or Primary Key covered now
> exec
| ALTER TABLE t DROP INDEX j
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a, DROP INDEX i
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN b, DROP COLUMN c
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_c_VARCHAR(20),_KEY_i_(a),_KEY_j_(a,_b));_ALTER_TABLE_t_DROP_COLUMN_c,_ADD_INDEX_k_(c);_ALTER_TABLE_t_ADD_INDEX_k_(c),_DROP_COLUMN_c;_ALTER_TABLE_t_MODIFY_a_BIGINT,_ADD_INDEX_k_(a);_ALTER_TABLE_t_ADD_COLUMN_x_INT_AFTER_c,_DROP_COLUMN_c;_ALTER_TABLE_t_MODIFY_c_VARCHAR(30),_ADD_COLUMN_x_INT_AFTER_c;_ALTER_TABLE_t_ADD_COLUMN_y_INT_AFTER_c,_MODIFY_c_VARCHAR(40) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, c VARCHAR(20), KEY i (a), KEY j (a, b))
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN c, ADD INDEX k (c)
< error
| 8200 HY000 Unsupported operate same column 'c'
> exec
| ALTER TABLE t ADD INDEX k (c), DROP COLUMN c
< error
| 8200 HY000 Unsupported operate same column 'c'
> exec
| ALTER TABLE t MODIFY a BIGINT, ADD INDEX k (a)
< error
| 8200 HY000 Unsupported operate same column 'a'
> exec
| ALTER TABLE t ADD COLUMN x INT AFTER c, DROP COLUMN c
< error
| 8200 HY000 Unsupported operate same column 'c'
> exec
| ALTER TABLE t MODIFY c VARCHAR(30), ADD COLUMN x INT AFTER c
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN y INT AFTER c, MODIFY c VARCHAR(40)
< ok 0 0
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` varchar(40) DEFAULT NULL,
|   `y` int DEFAULT NULL,
|   `x` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `i` (`a`),
|   KEY `j` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_c_VARCHAR(20),_KEY_i_(a),_KEY_j_(a,_b));_ALTER_TABLE_t_DROP_INDEX_i,_ADD_INDEX_i_(b);_ALTER_TABLE_t_ADD_INDEX_i_(b),_DROP_INDEX_i;_ALTER_TABLE_t_DROP_COLUMN_c,_ADD_COLUMN_c_INT;_ALTER_TABLE_t_RENAME_INDEX_i_TO_k,_RENAME_INDEX_j_TO_i;_ALTER_TABLE_t_RENAME_INDEX_i_TO_k,_DROP_INDEX_k default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, c VARCHAR(20), KEY i (a), KEY j (a, b))
< ok 0 0
> exec
| ALTER TABLE t DROP INDEX i, ADD INDEX i (b)
< error
| 1061 42000 Duplicate key name 'i'
> exec
| ALTER TABLE t ADD INDEX i (b), DROP INDEX i
< error
| 1061 42000 Duplicate key name 'i'
> exec
| ALTER TABLE t DROP COLUMN c, ADD COLUMN c INT
< error
| 1060 42S21 Duplicate column name 'c'
> exec
| ALTER TABLE t RENAME INDEX i TO k, RENAME INDEX j TO i
< error
| 1061 42000 Duplicate key name 'i'
> exec
| ALTER TABLE t RENAME INDEX i TO k, DROP INDEX k
< error
| 1091 42000 index k doesn't exist
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` varchar(20) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `i` (`a`),
|   KEY `j` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_c_VARCHAR(20),_KEY_i_(a),_KEY_j_(a,_b));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_x,_RENAME_COLUMN_x_TO_y;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_x,_MODIFY_x_BIGINT;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_x,_MODIFY_a_BIGINT default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, c VARCHAR(20), KEY i (a), KEY j (a, b))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< error
| 1060 42S21 Duplicate column name 'b'
> exec
| ALTER TABLE t RENAME COLUMN a TO x, RENAME COLUMN x TO y
< error
| 1054 42S22 Unknown column 'x' in 't'
> exec
| ALTER TABLE t RENAME COLUMN a TO x, MODIFY x BIGINT
< error
| 1054 42S22 Unknown column 'x' in 't'
> exec
| ALTER TABLE t RENAME COLUMN a TO x, MODIFY a BIGINT
< error
| 8200 HY000 Unsupported operate same column 'a'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` varchar(20) DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `i` (`a`),
|   KEY `j` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TEMPORARY_TABLE_t_(a_INT);_ALTER_TABLE_t_COMPACT;_ALTER_TABLE_t_COMPACT_PARTITION_p0;_ALTER_TABLE_t_CACHE;_CREATE_SEQUENCE_s;_ALTER_TABLE_s_COMPACT;_ALTER_TABLE_s_COMPACT_PARTITION_p0;_ALTER_TABLE_s_CACHE default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TEMPORARY TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t COMPACT
< ok 0 0
> exec
| ALTER TABLE t COMPACT PARTITION p0
< error
| 1105 HY000 table:t is not a partition table, but user specify partition name list:[p0]
> exec
| ALTER TABLE t CACHE
< error
| 8200 HY000 TiDB doesn't support ALTER TABLE for local temporary table
> exec
| CREATE SEQUENCE s
< ok 0 0
> exec
| ALTER TABLE s COMPACT
< ok 0 0
> exec
| ALTER TABLE s COMPACT PARTITION p0
< error
| 1105 HY000 table:s is not a partition table, but user specify partition name list:[p0]
> exec
| ALTER TABLE s CACHE
< error
| 1347 HY000 'test.s' is not BASE TABLE
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `a` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TEMPORARY_TABLE_t_(a_INT)_PARTITION_BY_HASH_(a)_PARTITIONS_2;_CREATE_TEMPORARY_TABLE_t_(a_INT);_CREATE_TEMPORARY_TABLE_IF_NOT_EXISTS_t_(a_INT)_PARTITION_BY_HASH_(a)_PARTITIONS_2;_CREATE_TEMPORARY_TABLE_t_(a_INT)_PARTITION_BY_HASH_(a)_PARTITIONS_2 default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TEMPORARY TABLE t (a INT) PARTITION BY HASH (a) PARTITIONS 2
< error
| 1562 HY000 Cannot create temporary table with partitions
> exec
| CREATE TEMPORARY TABLE t (a INT)
< ok 0 0
> exec
| CREATE TEMPORARY TABLE IF NOT EXISTS t (a INT) PARTITION BY HASH (a) PARTITIONS 2
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (a INT) PARTITION BY HASH (a) PARTITIONS 2
< error
| 1050 42S01 Table 'test.t' already exists
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TEMPORARY TABLE `t` (
|   `a` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/CREATE_TEMPORARY_TABLE_tt_(a_INT,_KEY_k_(a),_KEY_k_(a));_CREATE_TABLE_t_(a_INT,_FOREIGN_KEY_(zz)_REFERENCES_t_(a));_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_FOREIGN_KEY_(a)_REFERENCES_t_(id));_ALTER_TABLE_t_DROP_PRIMARY_KEY default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| CREATE TEMPORARY TABLE tt (a INT, KEY k (a), KEY k (a))
< error
| 1061 42000 Duplicate key name 'k'
> exec
| CREATE TABLE t (a INT, FOREIGN KEY (zz) REFERENCES t (a))
< error
| 1072 42000 Key column 'zz' doesn't exist in table
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, FOREIGN KEY (a) REFERENCES t (id))
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY
< error
| 8200 HY000 Unsupported drop primary key when the table is using clustered index
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`) /*T![clustered_index] CLUSTERED */,
|   KEY `fk_1` (`a`),
|   CONSTRAINT `fk_1` FOREIGN KEY (`a`) REFERENCES `t` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/SET_GLOBAL_tidb_enable_check_constraint_=_1;_CREATE_TABLE_t_(a_INT,_CHECK_(nosuch_>_0));_CREATE_TABLE_t_(a_INT,_CONSTRAINT_k_CHECK_(nosuch_>_0));_CREATE_TABLE_t_(a_INT_CHECK_(nosuch_>_0));_CREATE_TABLE_t_(a_INT_CHECK_(b_>_0),_b_INT);_CREATE_TABLE_t_(a_INT_CHECK_(A_>_0),_b_INT,_CHECK_(a_>_b));_ALTER_TABLE_t_ADD_CHECK_(nosuch_>_0);_ALTER_TABLE_t_ADD_CONSTRAINT_k_CHECK_(nosuch_>_0) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| SET GLOBAL tidb_enable_check_constraint = 1
< ok 0 0
> exec
| CREATE TABLE t (a INT, CHECK (nosuch > 0))
< error
| 3820 HY000 Check constraint 't_chk_1' refers to non-existing column 'nosuch'.
> exec
| CREATE TABLE t (a INT, CONSTRAINT k CHECK (nosuch > 0))
< error
| 3820 HY000 Check constraint 'k' refers to non-existing column 'nosuch'.
> exec
| CREATE TABLE t (a INT CHECK (nosuch > 0))
< error
| 3813 HY000 Column check constraint 't_chk_1' references other column.
> exec
| CREATE TABLE t (a INT CHECK (b > 0), b INT)
< error
| 3813 HY000 Column check constraint 't_chk_1' references other column.
> exec
| CREATE TABLE t (a INT CHECK (A > 0), b INT, CHECK (a > b))
< ok 0 0
> exec
| ALTER TABLE t ADD CHECK (nosuch > 0)
< error
| 1054 42S22 Unknown column 'nosuch' in 'check constraint t_chk_3 expression'
> exec
| ALTER TABLE t ADD CONSTRAINT k CHECK (nosuch > 0)
< error
| 1054 42S22 Unknown column 'nosuch' in 'check constraint k expression'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   CONSTRAINT `t_chk_1` CHECK ((`a` > `b`)),
|   CONSTRAINT `t_chk_2` CHECK ((`A` > 0))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin

== TestScriptsMatchTiDB/SET_foreign_key_checks_=_0;_CREATE_TABLE_p_(a_INT,_b_INT);_CREATE_TABLE_t_(a_INT,_b_INT);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(a);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(a,_a)_REFERENCES_p_(a,_b);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(zz);_CREATE_TABLE_u_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_nosuch_(zz));_DROP_TABLE_u;_CREATE_INDEX_e_ON_t_((d_+_1));_ALTER_TABLE_t_ADD_INDEX_e_((d_+_1));_CREATE_TABLE_u_(a_INT,_KEY_((d_+_1))) default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| test
> exec
| SET foreign_key_checks = 0
< ok 0 0
> exec
| CREATE TABLE p (a INT, b INT)
< ok 0 0
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (a)
< error
| 1822 HY000 Failed to add the foreign key constraint. Missing index for constraint 'fk_1' in the referenced table 'p'
> exec
| ALTER TABLE t ADD FOREIGN KEY (a, a) REFERENCES p (a, b)
< error
| 1822 HY000 Failed to add the foreign key constraint. Missing index for constraint 'fk_1' in the referenced table 'p'
> exec
| ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES p (zz)
< error
| 3734 HY000 Failed to add the foreign key constraint. Missing column 'zz' for constraint 'fk_1' in the referenced table 'p'
> exec
| CREATE TABLE u (a INT, FOREIGN KEY (a) REFERENCES nosuch (zz))
< ok 0 0
> exec
| DROP TABLE u
< ok 0 0
> exec
| CREATE INDEX e ON t ((d + 1))
< error
| 1054 42S22 Unknown column 'd' in 'expression'
> exec
| ALTER TABLE t ADD INDEX e ((d + 1))
< error
| 1054 42S22 Unknown column 'd' in 'expression'
> exec
| CREATE TABLE u (a INT, KEY ((d + 1)))
< error
| 1054 42S22 Unknown column 'd' in 'expression'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR"
< column "Create Table" "VARCHAR"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_bin
