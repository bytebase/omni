-- pin: default mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46

== TestScriptsMatchMySQL/CREATE_DATABASE_test2;_CREATE_TEMPORARY_TABLE_test2.t_(b_INT);_DROP_DATABASE_test2;_CREATE_DATABASE_test2;_CREATE_TABLE_test2.t_(a_INT);_ALTER_TABLE_test2.t_ADD_COLUMN_a_INT;_DROP_TABLE_test2.t;_ALTER_TABLE_test2.t_ADD_COLUMN_a_INT;_DROP_DATABASE_test2;_CREATE_TABLE_t_(a_INT) default#1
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
|   `a` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE);_CREATE_TABLE_t_(x_INT,_FOREIGN_KEY_(x)_REFERENCES_p_(a));_ALTER_TABLE_p_CHANGE_a_b_BIGINT_NOT_NULL default#1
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
|   `x` int DEFAULT NULL,
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `p` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE);_CREATE_TABLE_t_(x_INT,_FOREIGN_KEY_(x)_REFERENCES_p_(a));_ALTER_TABLE_p_CHANGE_a_b_INT_NOT_NULL,_CHANGE_b_a_VARCHAR(10) default#1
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
|   `x` int DEFAULT NULL,
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `p` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE);_CREATE_TABLE_t_(x_INT,_FOREIGN_KEY_(x)_REFERENCES_p_(a));_ALTER_TABLE_p_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE p (a INT PRIMARY KEY, b VARCHAR(10) UNIQUE)
< ok 0 0
> exec
| CREATE TABLE t (x INT, FOREIGN KEY (x) REFERENCES p (a))
< ok 0 0
> exec
| ALTER TABLE p RENAME COLUMN a TO b, RENAME COLUMN b TO a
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
|   `x` int DEFAULT NULL,
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `p` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE);_CREATE_TABLE_t_(x_INT,_FOREIGN_KEY_(x)_REFERENCES_p_(a));_ALTER_TABLE_p_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a;_ALTER_TABLE_t_MODIFY_x_INT_NOT_NULL default#1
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
|   `x` int NOT NULL,
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `p` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE);_CREATE_TABLE_t_(x_INT,_FOREIGN_KEY_(x)_REFERENCES_p_(a));_ALTER_TABLE_p_RENAME_COLUMN_a_TO_c,_RENAME_COLUMN_b_TO_a default#1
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
|   `x` int DEFAULT NULL,
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `p` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_g_(id_INT_PRIMARY_KEY,_CONSTRAINT_g_ibfk_1_CHECK_(id_>_0),_CONSTRAINT_g_chk_1_FOREIGN_KEY_(id)_REFERENCES_p_(id));_RENAME_TABLE_g_TO_t default#1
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
|   `id` int NOT NULL,
|   PRIMARY KEY (`id`),
|   CONSTRAINT `g_chk_1` FOREIGN KEY (`id`) REFERENCES `p` (`id`),
|   CONSTRAINT `g_ibfk_1` CHECK ((`id` > 0))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_g_(id_INT_PRIMARY_KEY,_a_INT,_CHECK_(a_>_0),_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_g_RENAME_TO_t default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `a` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `t_chk_1` CHECK ((`a` > 0))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_g_(id_INT_PRIMARY_KEY,_a_INT,_CHECK_(a_>_0),_FOREIGN_KEY_(a)_REFERENCES_p_(id));_RENAME_TABLE_g_TO_t default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `a` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`a`) REFERENCES `p` (`id`),
|   CONSTRAINT `t_chk_1` CHECK ((`a` > 0))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_g_(id_INT_PRIMARY_KEY,_a_INT,_CONSTRAINT_g_ibfk_x_FOREIGN_KEY_(a)_REFERENCES_p_(id));_RENAME_TABLE_g_TO_t default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `g_ibfk_x` (`a`),
|   CONSTRAINT `t_ibfk_x` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id))_ENGINE_=_MyISAM;_ALTER_TABLE_t_DROP_FOREIGN_KEY_f;_ALTER_TABLE_t_DROP_FOREIGN_KEY_nosuch default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id)) ENGINE = MyISAM
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY f
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY nosuch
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
|   `a` int DEFAULT NULL,
|   KEY `f` (`a`)
| ) ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT,_b_INT,_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_FOREIGN_KEY_t_ibfk_1,_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id);_ALTER_TABLE_t_DROP_FOREIGN_KEY_t_ibfk_2,_ADD_CONSTRAINT_t_ibfk_2_FOREIGN_KEY_(a)_REFERENCES_p_(id);_ALTER_TABLE_t_ADD_CONSTRAINT_T_ibfk_2_FOREIGN_KEY_(b)_REFERENCES_p_(id),_DROP_FOREIGN_KEY_t_ibfk_2;_ALTER_TABLE_t_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id),_DROP_FOREIGN_KEY_t_ibfk_2;_ALTER_TABLE_t_DROP_FOREIGN_KEY_t_ibfk_3;_ALTER_TABLE_t_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id) default#1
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
| ALTER TABLE t DROP FOREIGN KEY t_ibfk_2, ADD CONSTRAINT t_ibfk_2 FOREIGN KEY (a) REFERENCES p (id)
< error
| 1826 HY000 Duplicate foreign key constraint name 't_ibfk_2'
> exec
| ALTER TABLE t ADD CONSTRAINT T_ibfk_2 FOREIGN KEY (b) REFERENCES p (id), DROP FOREIGN KEY t_ibfk_2
< error
| 1826 HY000 Duplicate foreign key constraint name 'T_ibfk_2'
> exec
| ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id), DROP FOREIGN KEY t_ibfk_2
< ok 0 0
> exec
| ALTER TABLE t DROP FOREIGN KEY t_ibfk_3
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id)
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
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   KEY `a` (`a`),
|   KEY `b` (`b`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`b`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_COLUMN_a_INT,_DROP_COLUMN_a default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_FOREIGN_KEY_g_(b)_REFERENCES_p;_ALTER_TABLE_t_ADD_CONSTRAINT_h_FOREIGN_KEY_g_(b)_REFERENCES_p;_CREATE_TABLE_u_(a_INT,_FOREIGN_KEY_g_(a)_REFERENCES_p) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY g (b) REFERENCES p
< error
| 1239 42000 Incorrect foreign key definition for 'foreign key without name': Key reference and table reference don't match
> exec
| ALTER TABLE t ADD CONSTRAINT h FOREIGN KEY g (b) REFERENCES p
< error
| 1239 42000 Incorrect foreign key definition for 'h': Key reference and table reference don't match
> exec
| CREATE TABLE u (a INT, FOREIGN KEY g (a) REFERENCES p)
< error
| 1239 42000 Incorrect foreign key definition for 'foreign key without name': Key reference and table reference don't match
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ALTER_INDEX_f_INVISIBLE;_CREATE_INDEX_f_ON_t_(a) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ALTER INDEX f INVISIBLE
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_FOREIGN_KEY_f;_CREATE_INDEX_f_ON_t_(a) default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_FOREIGN_KEY_f;_CREATE_INDEX_g_ON_t_(a,_b) default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `g` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_INDEX_f,_MODIFY_COLUMN_a_INT_UNIQUE default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `a` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`b`),
|   CONSTRAINT `f` FOREIGN KEY (`b`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_RENAME_INDEX_f_TO_g;_CREATE_INDEX_g_ON_t_(a) default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `g` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_INDEX_f_ON_t_(a) default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_TEMPORARY_TABLE_p_(id_INT,_z_INT);_ALTER_TABLE_p_DROP_COLUMN_id;_TRUNCATE_TABLE_p;_DROP_TABLE_p default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_TEMPORARY_TABLE_p_(id_INT_PRIMARY_KEY);_ALTER_TABLE_p_DROP_PRIMARY_KEY;_ALTER_TABLE_p_RENAME_TO_q,_RENAME_COLUMN_id_TO_i2 default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_TEMPORARY_TABLE_p_(id_INT_PRIMARY_KEY);_ALTER_TABLE_p_MODIFY_id_TEXT,_DROP_PRIMARY_KEY default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_CREATE_TEMPORARY_TABLE_p_(id_TEXT);_ALTER_TABLE_t_MODIFY_a_INT_NOT_NULL default#1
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
|   `id` int NOT NULL,
|   `a` int NOT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_DROP_TABLE_p;_ALTER_TABLE_t_ALTER_CONSTRAINT_f_ENFORCED default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| DROP TABLE p
< error
| 3730 HY000 Cannot drop table 'p' referenced by a foreign key constraint 'f' on table 't'.
> exec
| ALTER TABLE t ALTER CONSTRAINT f ENFORCED
< error
| 3941 HY000 Altering constraint enforcement is not supported for the constraint 'f'. Enforcement state alter is not supported for the PRIMARY, UNIQUE and FOREIGN KEY type constraints.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (`a`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TEMPORARY_TABLE_p_(id_TEXT);_CREATE_TABLE_t_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_p_(id)) default#1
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
|   `a` int DEFAULT NULL,
|   KEY `a` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`a`) REFERENCES `p` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_ADD_COLUMN_(b_INT,_KEY_(c)),_ADD_COLUMN_c_INT;_ALTER_TABLE_t_ADD_COLUMN_(d_TEXT,_KEY_(e(3))),_ADD_COLUMN_e_TEXT;_ALTER_TABLE_t_ADD_COLUMN_(f_INT,_KEY_(g)),_ADD_COLUMN_g_TEXT;_ALTER_TABLE_t_ADD_COLUMN_(f_INT,_UNIQUE_(zz)) default#1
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
< error
| 1170 42000 BLOB/TEXT column 'g' used in key specification without a key length
> exec
| ALTER TABLE t ADD COLUMN (f INT, UNIQUE (zz))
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
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   `d` text,
|   `e` text,
|   KEY `c` (`c`),
|   KEY `e` (`e`(3))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT)_ENGINE_=_INNOBASE;_ALTER_TABLE_t_ENGINE_=_Innobase,_ADD_b_INT;_CREATE_TABLE_u_(a_INT)_ENGINE_=_innobas default#1
> exec
| CREATE TABLE t (a INT) ENGINE = INNOBASE
< ok 0 0
> exec
| ALTER TABLE t ENGINE = Innobase, ADD b INT
< ok 0 0
> exec
| CREATE TABLE u (a INT) ENGINE = innobas
< error
| 1286 42000 Unknown storage engine 'innobas'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT)_ENGINE_=_MyISAM;_ALTER_TABLE_t_ADD_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_nosuch_(id) default#1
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
|   `a` int DEFAULT NULL,
|   KEY `f` (`a`)
| ) ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT)_PARTITION_BY_LIST_(a)_(PARTITION_p0_VALUES_IN_(1));_ALTER_TABLE_t_ADD_PARTITION_PARTITIONS_2;_ALTER_TABLE_t_COALESCE_PARTITION_1 default#1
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
|   `a` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
| /*!50100 PARTITION BY LIST (`a`)
| (PARTITION p0 VALUES IN (1) ENGINE = InnoDB) */

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_q_(id))_ENGINE_=_MyISAM default#1
> exec
| CREATE TABLE t (a INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id), CONSTRAINT f FOREIGN KEY (a) REFERENCES q (id)) ENGINE = MyISAM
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
|   `a` int DEFAULT NULL,
|   KEY `f` (`a`)
| ) ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_nosuch_(id))_ENGINE_=_MyISAM default#1
> exec
| CREATE TABLE t (a INT, FOREIGN KEY (a) REFERENCES nosuch (id)) ENGINE = MyISAM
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
|   `a` int DEFAULT NULL,
|   KEY `a` (`a`)
| ) ENGINE=MyISAM DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_(b)_PARTITIONS_2;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_b default#1
> exec
| CREATE TABLE t (a INT, b INT, PRIMARY KEY (a, b)) PARTITION BY KEY (b) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN b TO b
< error
| 3855 HY000 Column 'b' has a partitioning function dependency and cannot be dropped or renamed.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int NOT NULL,
|   `b` int NOT NULL,
|   PRIMARY KEY (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
| /*!50100 PARTITION BY KEY (b)
| PARTITIONS 2 */

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_b;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_z;_ALTER_TABLE_t_DROP_COLUMN_z;_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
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
|   `a` int NOT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_ADD_UNIQUE_u_(a);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE u (a)
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function (prefixed columns are not considered).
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
|   `a` int NOT NULL,
|   `b` int NOT NULL,
|   `c` int NOT NULL,
|   PRIMARY KEY (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_ADD_UNIQUE_u_(a,_b),_ADD_UNIQUE_w_(a,_b,_c);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_DROP_KEY_u;_ALTER_TABLE_t_ADD_PRIMARY_KEY_(a);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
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
|   `a` int NOT NULL,
|   `b` int NOT NULL,
|   `c` int NOT NULL,
|   PRIMARY KEY (`a`),
|   UNIQUE KEY `w` (`a`,`b`,`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_ADD_UNIQUE_u_(a,_b);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(c);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(a);_ALTER_TABLE_t_DROP_PRIMARY_KEY;_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE u (a, b)
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (c)
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function (prefixed columns are not considered).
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
|   `a` int NOT NULL,
|   `b` int NOT NULL,
|   `c` int NOT NULL,
|   UNIQUE KEY `u` (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_DROP_COLUMN_b;_ALTER_TABLE_t_ADD_UNIQUE_u_(a);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN b
< ok 0 0
> exec
| ALTER TABLE t ADD UNIQUE u (a)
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
|   `a` int NOT NULL,
|   `c` int NOT NULL,
|   PRIMARY KEY (`a`),
|   UNIQUE KEY `u` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(c),_ADD_UNIQUE_u_(a,_b);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT NOT NULL, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (c), ADD UNIQUE u (a, b)
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function (prefixed columns are not considered).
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
|   `a` int NOT NULL,
|   `b` int NOT NULL,
|   `c` int NOT NULL,
|   PRIMARY KEY (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(c);_ALTER_TABLE_t_ADD_UNIQUE_u_(c);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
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
|   `a` int NOT NULL,
|   `b` int NOT NULL,
|   `c` int NOT NULL,
|   PRIMARY KEY (`c`),
|   UNIQUE KEY `u` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_DROP_PRIMARY_KEY;_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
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
|   `a` int NOT NULL,
|   `b` int NOT NULL,
|   `c` int NOT NULL,
|   PRIMARY KEY (`a`,`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT_NOT_NULL,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_z;_CREATE_UNIQUE_INDEX_u_ON_t_(a,_z);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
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
|   `a` int NOT NULL,
|   `z` int NOT NULL,
|   `c` int NOT NULL,
|   PRIMARY KEY (`a`,`z`),
|   UNIQUE KEY `u` (`a`,`z`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT,_b_INT_NOT_NULL,_c_INT_NOT_NULL,_UNIQUE_u_(b),_UNIQUE_w_(b,_c))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_ADD_PRIMARY_KEY_(b,_c);_ALTER_TABLE_t_ADD_PRIMARY_KEY_(b);_ALTER_TABLE_t_REMOVE_PARTITIONING default#1
> exec
| CREATE TABLE t (a INT, b INT NOT NULL, c INT NOT NULL, UNIQUE u (b), UNIQUE w (b, c)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t ADD PRIMARY KEY (b, c)
< error
| 1503 HY000 A UNIQUE INDEX must include all columns in the table's partitioning function (prefixed columns are not considered).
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
|   `a` int DEFAULT NULL,
|   `b` int NOT NULL,
|   `c` int NOT NULL,
|   PRIMARY KEY (`b`),
|   UNIQUE KEY `u` (`b`),
|   UNIQUE KEY `w` (`b`,`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_INT_PRIMARY_KEY,_b_VARCHAR(10)_UNIQUE,_x_INT,_FOREIGN_KEY_(x)_REFERENCES_t_(a));_ALTER_TABLE_t_CHANGE_a_b_INT_NOT_NULL,_CHANGE_b_a_VARCHAR(10) default#1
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
|   `b` int NOT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `x` int DEFAULT NULL,
|   PRIMARY KEY (`b`),
|   UNIQUE KEY `b` (`a`),
|   KEY `x` (`x`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`x`) REFERENCES `t` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_TINYINT,_b_INT,_c_BIGINT,_d_DECIMAL(10,2),_e_DATETIME(3),_f_BIT(9),_g_YEAR,_KEY_(a(1)),_KEY_(b(4)),_KEY_(c(8)),_KEY_(d(5)),_KEY_(e(7)),_KEY_(f(2)),_KEY_(g(1)));_ALTER_TABLE_t_ADD_KEY_(b(3));_ALTER_TABLE_t_ADD_KEY_(b(5));_ALTER_TABLE_t_ADD_h_ENUM('x'),_ADD_KEY_(h(1)) default#1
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
|   `a` tinyint DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` bigint DEFAULT NULL,
|   `d` decimal(10,2) DEFAULT NULL,
|   `e` datetime(3) DEFAULT NULL,
|   `f` bit(9) DEFAULT NULL,
|   `g` year DEFAULT NULL,
|   KEY `a` (`a`),
|   KEY `b` (`b`),
|   KEY `c` (`c`),
|   KEY `d` (`d`),
|   KEY `e` (`e`),
|   KEY `f` (`f`),
|   KEY `g` (`g`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_VARCHAR(40),_b_INT,_KEY_k_(a(30),_b));_ALTER_TABLE_t_MODIFY_a_TEXT default#1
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
|   `a` text,
|   `b` int DEFAULT NULL,
|   KEY `k` (`a`(30),`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(a_VARCHAR(40),_b_INT,_KEY_k_(a(30),_b));_ALTER_TABLE_t_MODIFY_a_VARCHAR(50);_ALTER_TABLE_t_MODIFY_a_VARCHAR(30);_ALTER_TABLE_t_MODIFY_a_INT;_ALTER_TABLE_t_MODIFY_a_VARCHAR(10),_ADD_KEY_k2_(a(3));_ALTER_TABLE_t_CHANGE_a_z_INT,_ADD_KEY_k3_(z(3));_ALTER_TABLE_t_CHANGE_a_z_DATETIME default#1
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
|   `b` int DEFAULT NULL,
|   KEY `k` (`z`,`b`),
|   KEY `k2` (`z`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT,_a_INT,_b_INT)_PARTITION_BY_HASH_(a)_PARTITIONS_2;_ALTER_TABLE_t_ADD_COLUMN_a_INT,_DROP_COLUMN_a default#1
> exec
| CREATE TABLE t (id INT, a INT, b INT) PARTITION BY HASH (a) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a
< error
| 3855 HY000 Column 'a' has a partitioning function dependency and cannot be dropped or renamed.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int DEFAULT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
| /*!50100 PARTITION BY HASH (`a`)
| PARTITIONS 2 */

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT,_a_INT,_b_INT)_PARTITION_BY_HASH_(a)_PARTITIONS_2;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT, a INT, b INT) PARTITION BY HASH (a) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< error
| 3855 HY000 Column 'a' has a partitioning function dependency and cannot be dropped or renamed.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int DEFAULT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
| /*!50100 PARTITION BY HASH (`a`)
| PARTITIONS 2 */

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_ default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| CREATE TEMPORARY TABLE t (x INT)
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
|   `x` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_ALTER_TABLE_t_ADD_COLUMN_y_INT,_ADD_KEY_(x) default#1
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
|   `x` int DEFAULT NULL,
|   `y` int DEFAULT NULL,
|   KEY `x` (`x`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_ALTER_TABLE_t_RENAME_TO_v;_ALTER_TABLE_v_RENAME_TO_t default#1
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
|   `x` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_ALTER_TABLE_t_RENAME_TO_w default#1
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
|   `id` int NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_INDEX_i_ON_t_(x) default#1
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
|   `x` int DEFAULT NULL,
|   KEY `i` (`x`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TABLE_t_(y_INT) default#1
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
|   `x` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TEMPORARY_TABLE_IF_NOT_EXISTS_t_(y_INT) default#1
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
|   `x` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TEMPORARY_TABLE_t_(y_INT) default#1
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
|   `x` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TEMPORARY_TABLE_v_(x_INT);_DROP_VIEW_v;_CREATE_VIEW_v_AS_SELECT_2_AS_y default#1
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
|   `x` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_DROP_DATABASE_test;_CREATE_DATABASE_test;_USE_test;_ALTER_TABLE_t_ADD_COLUMN_y_INT default#1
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
|   `x` int DEFAULT NULL,
|   `y` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_DROP_TABLE_t default#1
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
|   `id` int NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_DROP_TEMPORARY_TABLE_t default#1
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
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_DROP_TEMPORARY_TABLE_t;_DROP_TEMPORARY_TABLE_t default#1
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
|   `id` int NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_CREATE_TEMPORARY_TABLE_t_(x_INT);_RENAME_TABLE_t_TO_w;_DROP_TABLE_t;_RENAME_TABLE_w_TO_t default#1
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
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT);_ALTER_TABLE_t_ADD_FOREIGN_KEY_(a)_REFERENCES_t_(id),_RENAME_TO_u;_ALTER_TABLE_u_RENAME_TO_v,_ADD_FOREIGN_KEY_(a)_REFERENCES_u_(id);_ALTER_TABLE_v_ADD_FOREIGN_KEY_(a)_REFERENCES_t_(id),_RENAME_TO_t;_ALTER_TABLE_v_RENAME_TO_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (a) REFERENCES t (id), RENAME TO u
< ok 0 0
> exec
| ALTER TABLE u RENAME TO v, ADD FOREIGN KEY (a) REFERENCES u (id)
< ok 0 0
> exec
| ALTER TABLE v ADD FOREIGN KEY (a) REFERENCES t (id), RENAME TO t
< error
| 1824 HY000 Failed to open the referenced table 't'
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
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `a` (`a`),
|   CONSTRAINT `t_ibfk_1` FOREIGN KEY (`a`) REFERENCES `t` (`id`),
|   CONSTRAINT `t_ibfk_2` FOREIGN KEY (`a`) REFERENCES `t` (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_CHECK_(a_>_0),_ALGORITHM_=_INSTANT;_ALTER_TABLE_t_ADD_CHECK_(a_>_0),_ALGORITHM_=_INPLACE;_ALTER_TABLE_t_ADD_KEY_(a),_ALGORITHM_=_INSTANT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CHECK (a > 0), ALGORITHM = INSTANT
< error
| 1845 0A000 ALGORITHM=INSTANT is not supported for this operation. Try ALGORITHM=COPY.
> exec
| ALTER TABLE t ADD CHECK (a > 0), ALGORITHM = INPLACE
< error
| 1845 0A000 ALGORITHM=INPLACE is not supported for this operation. Try ALGORITHM=COPY.
> exec
| ALTER TABLE t ADD KEY (a), ALGORITHM = INSTANT
< error
| 1845 0A000 ALGORITHM=INSTANT is not supported for this operation. Try ALGORITHM=COPY/INPLACE.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_CHECK_(a_>_0);_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CHECK (a > 0)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< error
| 3959 HY000 Check constraint 't_chk_1' uses column 'a', hence column cannot be dropped or renamed.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   CONSTRAINT `t_chk_1` CHECK ((`a` > 0))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_c_INT,_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(c)_PARTITION_BY_HASH_(c)_PARTITIONS_2 default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `c` int NOT NULL,
|   PRIMARY KEY (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
| /*!50100 PARTITION BY HASH (`c`)
| PARTITIONS 2 */

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_COLUMN_g_INT_AS_(a_+_1);_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN g INT AS (a + 1)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< error
| 3108 HY000 Column 'a' has a generated column dependency.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `g` int GENERATED ALWAYS AS ((`a` + 1)) VIRTUAL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_CONSTRAINT_k_CHECK_(a_<_b);_ALTER_TABLE_t_RENAME_COLUMN_a_TO_z,_DROP_COLUMN_b;_ALTER_TABLE_t_DROP_COLUMN_a,_DROP_COLUMN_b;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_y,_RENAME_COLUMN_a_TO_z default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT k CHECK (a < b)
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO z, DROP COLUMN b
< error
| 3959 HY000 Check constraint 'k' uses column 'b', hence column cannot be dropped or renamed.
> exec
| ALTER TABLE t DROP COLUMN a, DROP COLUMN b
< error
| 3959 HY000 Check constraint 'k' uses column 'a', hence column cannot be dropped or renamed.
> exec
| ALTER TABLE t RENAME COLUMN b TO y, RENAME COLUMN a TO z
< error
| 3959 HY000 Check constraint 'k' uses column 'b', hence column cannot be dropped or renamed.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   CONSTRAINT `k` CHECK ((`a` < `b`))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_CONSTRAINT_k_CHECK_(a_>_@x);_ALTER_TABLE_t_ADD_CONSTRAINT_k_CHECK_(a_>_(SELECT_1));_ALTER_TABLE_t_ADD_CONSTRAINT_k_CHECK_(a_>_(SELECT_RAND()));_ALTER_TABLE_t_ADD_CONSTRAINT_k_CHECK_(a_>_CURRENT_TIMESTAMP) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT k CHECK (a > @x)
< error
| 3816 HY000 An expression of a check constraint 'k' cannot refer to a user or system variable.
> exec
| ALTER TABLE t ADD CONSTRAINT k CHECK (a > (SELECT 1))
< error
| 3815 HY000 An expression of a check constraint 'k' contains disallowed function.
> exec
| ALTER TABLE t ADD CONSTRAINT k CHECK (a > (SELECT RAND()))
< error
| 3814 HY000 An expression of a check constraint 'k' contains disallowed function: rand.
> exec
| ALTER TABLE t ADD CONSTRAINT k CHECK (a > CURRENT_TIMESTAMP)
< error
| 3814 HY000 An expression of a check constraint 'k' contains disallowed function: now.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_KEY_f_((a_+_1));_ALTER_TABLE_t_ADD_COLUMN_a_INT,_DROP_COLUMN_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD KEY f ((a + 1))
< ok 0 0
> exec
| ALTER TABLE t ADD COLUMN a INT, DROP COLUMN a
< error
| 3837 HY000 Column 'a' has a functional index dependency and cannot be dropped or renamed.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (((`a` + 1)))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_KEY_f_((a_+_1));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD KEY f ((a + 1))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< error
| 3837 HY000 Column 'a' has a functional index dependency and cannot be dropped or renamed.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `f` (((`a` + 1)))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_KEY_i_(n),_ADD_COLUMN_n_INT;_ALTER_TABLE_t_ADD_KEY_j_(a(3)),_MODIFY_a_VARCHAR(20);_ALTER_TABLE_t_ADD_KEY_l_(b(3)),_CHANGE_b_z_VARCHAR(20);_ALTER_TABLE_t_ADD_KEY_m_(z(30)),_MODIFY_z_VARCHAR(10);_ALTER_TABLE_t_ADD_KEY_m_(a),_MODIFY_a_TEXT;_ALTER_TABLE_t_ADD_UNIQUE_(q),_ADD_COLUMN_q_INT_UNIQUE;_ALTER_TABLE_t_ADD_CHECK_(r_>_0),_ADD_COLUMN_r_INT;_ALTER_TABLE_t_ADD_KEY_(a),_RENAME_COLUMN_a_TO_y;_ALTER_TABLE_t_ADD_KEY_(y),_RENAME_COLUMN_a_TO_y default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD KEY i (n), ADD COLUMN n INT
< ok 0 0
> exec
| ALTER TABLE t ADD KEY j (a(3)), MODIFY a VARCHAR(20)
< ok 0 0
> exec
| ALTER TABLE t ADD KEY l (b(3)), CHANGE b z VARCHAR(20)
< error
| 1072 42000 Key column 'b' doesn't exist in table
> exec
| ALTER TABLE t ADD KEY m (z(30)), MODIFY z VARCHAR(10)
< error
| 1054 42S22 Unknown column 'z' in 't'
> exec
| ALTER TABLE t ADD KEY m (a), MODIFY a TEXT
< error
| 1170 42000 BLOB/TEXT column 'a' used in key specification without a key length
> exec
| ALTER TABLE t ADD UNIQUE (q), ADD COLUMN q INT UNIQUE
< ok 0 0
> exec
| ALTER TABLE t ADD CHECK (r > 0), ADD COLUMN r INT
< ok 0 0
> exec
| ALTER TABLE t ADD KEY (a), RENAME COLUMN a TO y
< error
| 1072 42000 Key column 'a' doesn't exist in table
> exec
| ALTER TABLE t ADD KEY (y), RENAME COLUMN a TO y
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
|   `id` int NOT NULL,
|   `y` varchar(20) DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `n` int DEFAULT NULL,
|   `q` int DEFAULT NULL,
|   `r` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `q` (`q`),
|   UNIQUE KEY `q_2` (`q`),
|   KEY `i` (`n`),
|   KEY `j` (`y`(3)),
|   KEY `y` (`y`),
|   CONSTRAINT `t_chk_1` CHECK ((`r` > 0))
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_PRIMARY_KEY_(a),_DROP_PRIMARY_KEY default#1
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
|   `id` int NOT NULL,
|   `a` int NOT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_UNIQUE_KEY_u_(a);_ALTER_TABLE_t_ADD_CONSTRAINT_u_UNIQUE_(b),_DROP_CONSTRAINT_u default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `u` (`b`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_c_BIT(65);_ALTER_TABLE_t_ADD_c_BIT(4294967296);_ALTER_TABLE_t_ADD_c_INT(256);_ALTER_TABLE_t_ADD_c_INT(4294967296) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD c BIT(65)
< error
| 1439 42000 Display width out of range for column 'c' (max = 64)
> exec
| ALTER TABLE t ADD c BIT(4294967296)
< error
| 1439 42000 Display width out of range for column 'c' (max = 4294967295)
> exec
| ALTER TABLE t ADD c INT(256)
< error
| 1439 42000 Display width out of range for column 'c' (max = 255)
> exec
| ALTER TABLE t ADD c INT(4294967296)
< error
| 1439 42000 Display width out of range for column 'c' (max = 4294967295)
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_c_CHAR(5)_CHARACTER_SET_utf8_COLLATE_latin1_bin;_ALTER_TABLE_t_MODIFY_a_CHAR(5)_CHARACTER_SET_latin1_COLLATE_utf8mb4_bin;_CREATE_TABLE_u_(a_INT)_CHARSET_latin1_COLLATE_utf8mb4_bin;_CREATE_TABLE_u_(a_CHAR(5)_CHARACTER_SET_latin1_COLLATE_utf8mb4_bin) default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_g_DOUBLE_AS_(RAND()_+_NOW());_ALTER_TABLE_t_ADD_g_DATETIME_AS_(CURRENT_TIMESTAMP);_ALTER_TABLE_t_ADD_g_TIME_AS_(CURRENT_TIME);_ALTER_TABLE_t_ADD_g_DATE_AS_(CURRENT_DATE());_ALTER_TABLE_t_ADD_g_INT_AS_(position_(a)) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g DOUBLE AS (RAND() + NOW())
< error
| 3763 HY000 Expression of generated column 'g' contains a disallowed function: rand.
> exec
| ALTER TABLE t ADD g DATETIME AS (CURRENT_TIMESTAMP)
< error
| 3763 HY000 Expression of generated column 'g' contains a disallowed function: now.
> exec
| ALTER TABLE t ADD g TIME AS (CURRENT_TIME)
< error
| 3763 HY000 Expression of generated column 'g' contains a disallowed function: curtime.
> exec
| ALTER TABLE t ADD g DATE AS (CURRENT_DATE())
< error
| 3763 HY000 Expression of generated column 'g' contains a disallowed function: curdate.
> exec
| ALTER TABLE t ADD g INT AS (position (a))
< error
| 3763 HY000 Expression of generated column 'g' contains a disallowed function: `position`.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_g_INT_AS_(@x_+_RAND());_ALTER_TABLE_t_ADD_g_INT_AS_((SELECT_1));_ALTER_TABLE_t_ADD_g_INT_AS_(RAND()_+_(SELECT_1));_ALTER_TABLE_t_ADD_g_INT_AS_((SELECT_RAND()));_ALTER_TABLE_t_ADD_g_INT_DEFAULT_(@x);_ALTER_TABLE_t_ADD_g_INT_DEFAULT_((SELECT_1)) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g INT AS (@x + RAND())
< error
| 3772 HY000 Default value expression of column 'g' cannot refer user or system variables.
> exec
| ALTER TABLE t ADD g INT AS ((SELECT 1))
< error
| 3102 HY000 Expression of generated column 'g' contains a disallowed function.
> exec
| ALTER TABLE t ADD g INT AS (RAND() + (SELECT 1))
< error
| 3763 HY000 Expression of generated column 'g' contains a disallowed function: rand.
> exec
| ALTER TABLE t ADD g INT AS ((SELECT RAND()))
< error
| 3763 HY000 Expression of generated column 'g' contains a disallowed function: rand.
> exec
| ALTER TABLE t ADD g INT DEFAULT (@x)
< error
| 3772 HY000 Default value expression of column 'g' cannot refer user or system variables.
> exec
| ALTER TABLE t ADD g INT DEFAULT ((SELECT 1))
< error
| 3769 HY000 Default value expression of column 'g' contains a disallowed function.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_g_INT_AS_(a_+_1),_ADD_h_INT_AS_(g_+_1);_ALTER_TABLE_t_DROP_COLUMN_g,_MODIFY_h_INT;_ALTER_TABLE_t_DROP_COLUMN_g,_DROP_COLUMN_h,_DROP_COLUMN_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g INT AS (a + 1), ADD h INT AS (g + 1)
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN g, MODIFY h INT
< error
| 3106 HY000 'Changing the STORED status' is not supported for generated columns.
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_g_INT_AS_(a_+_1);_ALTER_TABLE_t_DROP_COLUMN_a;_ALTER_TABLE_t_CHANGE_a_z_INT;_ALTER_TABLE_t_DROP_COLUMN_a,_ADD_COLUMN_a_INT;_ALTER_TABLE_t_DROP_COLUMN_a,_DROP_COLUMN_g default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g INT AS (a + 1)
< ok 0 0
> exec
| ALTER TABLE t DROP COLUMN a
< error
| 3108 HY000 Column 'a' has a generated column dependency.
> exec
| ALTER TABLE t CHANGE a z INT
< error
| 3108 HY000 Column 'a' has a generated column dependency.
> exec
| ALTER TABLE t DROP COLUMN a, ADD COLUMN a INT
< error
| 3108 HY000 Column 'a' has a generated column dependency.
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_s_SET('s')_BYTE,_ADD_KEY_(s(1)) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD s SET('s') BYTE, ADD KEY (s(1))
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `s` set('s') CHARACTER SET binary COLLATE binary DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `s` (`s`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_s_TEXT,_ADD_KEY_(s);_CREATE_TABLE_u_(a_INT,_s_BLOB,_KEY_(a,_s));_CREATE_TEMPORARY_TABLE_u_(a_INT)_TABLESPACE_innodb_file_per_table default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD s TEXT, ADD KEY (s)
< error
| 1170 42000 BLOB/TEXT column 's' used in key specification without a key length
> exec
| CREATE TABLE u (a INT, s BLOB, KEY (a, s))
< error
| 1170 42000 BLOB/TEXT column 's' used in key specification without a key length
> exec
| CREATE TEMPORARY TABLE u (a INT) TABLESPACE innodb_file_per_table
< error
| 1478 HY000 InnoDB: TABLESPACE=innodb_file_per_table option is disallowed for temporary tables with INNODB_STRICT_MODE=ON. This option is deprecated and will be removed in a future release
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_ts_TIMESTAMP_NULL;_CREATE_VIEW_v_AS_SELECT_CAST(ts_AT_TIME_ZONE_'UTC'_AS_DATETIME)_AS_d_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD ts TIMESTAMP NULL
< ok 0 0
> exec
| CREATE VIEW v AS SELECT CAST(ts AT TIME ZONE 'UTC' AS DATETIME) AS d FROM t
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_ADD_ts_TIMESTAMP_NULL;_CREATE_VIEW_v_AS_SELECT_CAST(ts_AT_TIME_ZONE_'utc'_AS_DATETIME)_AS_d_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t ADD ts TIMESTAMP NULL
< ok 0 0
> exec
| CREATE VIEW v AS SELECT CAST(ts AT TIME ZONE 'utc' AS DATETIME) AS d FROM t
< error
| 1298 HY000 Unknown or incorrect time zone: 'utc'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `ts` timestamp NULL DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_CHANGE_a_z_INT_UNIQUE_KEY default#1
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
|   `id` int NOT NULL,
|   `z` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `z` (`z`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_CONVERT_TO_CHARACTER_SET_utf8mb4_COLLATE_latin1_bin;_ALTER_TABLE_t_CONVERT_TO_CHARACTER_SET_DEFAULT_COLLATE_latin1_bin;_ALTER_TABLE_t_DEFAULT_CHARACTER_SET_UTF8_COLLATE_LATIN1_bin default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_DROP_COLUMN_id,_ADD_COLUMN_id_INT default#1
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
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   `id` int NOT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_CHANGE_a_a_INT_PRIMARY_KEY,_ADD_PRIMARY_KEY_(b) default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_MODIFY_a_INT_PRIMARY_KEY default#1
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
|   `id` int NOT NULL,
|   `a` int NOT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_DROP_PRIMARY_KEY,_MODIFY_a_INT_PRIMARY_KEY,_MODIFY_b_INT_PRIMARY_KEY default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_MODIFY_a_INT_AS_(id_+_1)_STORED default#1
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
|   `id` int NOT NULL,
|   `a` int GENERATED ALWAYS AS ((`id` + 1)) STORED,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_MODIFY_a_INT_AS_(id_+_1)_VIRTUAL default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT AS (id + 1) VIRTUAL
< error
| 3106 HY000 'Changing the STORED status' is not supported for generated columns.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_MODIFY_a_INT_PRIMARY_KEY default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_MODIFY_a_INT_UNIQUE;_ALTER_TABLE_t_MODIFY_a_INT_UNIQUE default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   UNIQUE KEY `a` (`a`),
|   UNIQUE KEY `a_2` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_PARTITION_BY_RANGE_(id);_ALTER_TABLE_t_PARTITION_BY_LIST_COLUMNS_(id);_CREATE_TABLE_u_(a_INT)_PARTITION_BY_LIST_(a) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| ALTER TABLE t PARTITION BY RANGE (id)
< error
| 1492 HY000 For RANGE partitions each partition must be defined
> exec
| ALTER TABLE t PARTITION BY LIST COLUMNS (id)
< error
| 1492 HY000 For LIST partitions each partition must be defined
> exec
| CREATE TABLE u (a INT) PARTITION BY LIST (a)
< error
| 1492 HY000 For LIST partitions each partition must be defined
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_ALTER_TABLE_t_RENAME_COLUMN_id_TO_i2_PARTITION_BY_HASH_(i2)_PARTITIONS_2 default#1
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
|   `i2` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`i2`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
| /*!50100 PARTITION BY HASH (`i2`)
| PARTITIONS 2 */

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_TABLE_u_(a_INT_DEFAULT_(?));_CREATE_VIEW_v_AS_SELECT_a,_?_AS_x_FROM_t_WHERE_a_<>_'xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx' default#1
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
| 1064 42000 …near '? AS x FROM t WHERE a <> 'xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx' at line 3
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_TABLE_u_(a_VARCHAR(20),_CHECK_(a_<>_'(select_one)'));_ALTER_TABLE_t_ADD_CHECK_(other.f(a)_>_0);_ALTER_TABLE_t_ADD_g_INT_AS_(other.f(a)) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE TABLE u (a VARCHAR(20), CHECK (a <> '(select one)'))
< ok 0 0
> exec
| ALTER TABLE t ADD CHECK (other.f(a) > 0)
< error
| 3814 HY000 An expression of a check constraint 't_chk_1' contains disallowed function: `other`.`f`.
> exec
| ALTER TABLE t ADD g INT AS (other.f(a))
< error
| 3763 HY000 Expression of generated column 'g' contains a disallowed function: `other`.`f`.
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_1_AS_x;_RENAME_TABLE_v_TO_nosuch.v default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT 1 AS x
< ok 0 0
> exec
| RENAME TABLE v TO nosuch.v
< error
| 1049 42000 Unknown database 'nosuch'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_? default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_ROW_NUMBER()_OVER_(ROWS_BETWEEN_1_FOLLOWING_AND_CURRENT_ROW)_AS_n_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN 1 FOLLOWING AND CURRENT ROW) AS n FROM t
< error
| 3586 HY000 Window '<unnamed window>': frame start or end is negative, NULL or of non-integral type
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_ROW_NUMBER()_OVER_(ROWS_BETWEEN_1_PRECEDING_AND_2_PRECEDING)_AS_n_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN 1 PRECEDING AND 2 PRECEDING) AS n FROM t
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_ROW_NUMBER()_OVER_(ROWS_BETWEEN_CURRENT_ROW_AND_1_PRECEDING)_AS_n_FROM_t default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT ROW_NUMBER() OVER (ROWS BETWEEN CURRENT ROW AND 1 PRECEDING) AS n FROM t
< error
| 3586 HY000 Window '<unnamed window>': frame start or end is negative, NULL or of non-integral type
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_a_FROM_t_WHERE_nosuch_=_1;_CREATE_VIEW_v_AS_SELECT_nosuch_FROM_t;_CREATE_VIEW_v_AS_SELECT_x.a_FROM_t_x_JOIN_t_y_ON_x.id_=_y.nosuch;_CREATE_VIEW_v_AS_SELECT_a_FROM_t_WHERE_a_IN_(SELECT_nosuch_FROM_t) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT a FROM t WHERE nosuch = 1
< error
| 1054 42S22 Unknown column 'nosuch' in 'where clause'
> exec
| CREATE VIEW v AS SELECT nosuch FROM t
< error
| 1054 42S22 Unknown column 'nosuch' in 'field list'
> exec
| CREATE VIEW v AS SELECT x.a FROM t x JOIN t y ON x.id = y.nosuch
< error
| 1054 42S22 Unknown column 'y.nosuch' in 'on clause'
> exec
| CREATE VIEW v AS SELECT a FROM t WHERE a IN (SELECT nosuch FROM t)
< error
| 1054 42S22 Unknown column 'nosuch' in 'field list'
> query
| SHOW CREATE TABLE t
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_SET_SESSION_innodb_strict_mode_=_0;_ALTER_TABLE_t_COMPRESSION_=_'y' default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| SET SESSION innodb_strict_mode = 0
< ok 0 0
> exec
| ALTER TABLE t COMPRESSION = 'y'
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci COMPRESSION='y'

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT);_SET_SESSION_innodb_strict_mode_=_0;_ALTER_TABLE_t_ROW_FORMAT_=_FIXED;_ALTER_TABLE_t_ROW_FORMAT_=_COMPACT default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci ROW_FORMAT=COMPACT

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_COLUMN_a_INT,_DROP_COLUMN_a default#1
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
|   `id` int NOT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_COLUMN_a_INT_AFTER_c,_DROP_COLUMN_a default#1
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
|   `id` int NOT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_COLUMN_b_INT,_CHANGE_b_z_INT default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `z` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`z`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_COLUMN_b_INT,_RENAME_COLUMN_b_TO_z default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `z` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   `b` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`z`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_INDEX_i_(c),_DROP_INDEX_i default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `j` (`b`),
|   KEY `k` (`c`),
|   KEY `i` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_ADD_INDEX_i_(c),_RENAME_INDEX_i_TO_z default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `z` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`),
|   KEY `i` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_CHANGE_a_b_BIGINT,_DROP_COLUMN_b default#1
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
|   `id` int NOT NULL,
|   `b` bigint DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_CHANGE_a_b_INT,_CHANGE_b_a_VARCHAR(10) default#1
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`a`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_DROP_COLUMN_b,_RENAME_COLUMN_a_TO_b default#1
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_MODIFY_a_BIGINT,_RENAME_COLUMN_b_TO_a default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_DROP_COLUMN_b default#1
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`a`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a,_ADD_COLUMN_x_INT_AFTER_a default#1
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `x` int DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`a`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a,_ADD_KEY_zz_(a) default#1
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   `a` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`a`),
|   KEY `k` (`c`),
|   KEY `zz` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_c,_RENAME_COLUMN_c_TO_a default#1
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   `c` varchar(10) DEFAULT NULL,
|   `a` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`c`),
|   KEY `k` (`a`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_d default#1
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
|   `id` int NOT NULL,
|   `b` int DEFAULT NULL,
|   `d` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`),
|   KEY `j` (`d`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_z,_ADD_KEY_zz_(a) default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_z,_RENAME_COLUMN_b_TO_z default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_INDEX_i_TO_j default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_INDEX_i_TO_j,_DROP_INDEX_j default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `j` (`a`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_INDEX_i_TO_j,_RENAME_INDEX_j_TO_i default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `j` (`a`),
|   KEY `i` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b),_KEY_k_(c));_ALTER_TABLE_t_RENAME_INDEX_i_TO_z,_RENAME_INDEX_j_TO_z default#1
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
|   `id` int NOT NULL,
|   `a` int DEFAULT NULL,
|   `b` varchar(10) DEFAULT NULL,
|   `c` int DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`),
|   KEY `j` (`b`),
|   KEY `k` (`c`)
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_u_(z_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_ALTER_TABLE_u_RENAME_TO_t;_DROP_TABLE_t default#1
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
|   `z` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_u_(z_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TABLE_t_(y_INT);_DROP_TABLE_t default#1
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
|   `y` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_u_(z_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_TEMPORARY_TABLE_w_LIKE_u;_ALTER_TABLE_w_RENAME_TO_t default#1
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
|   `x` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_u_(z_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_CREATE_VIEW_t_AS_SELECT_1_AS_y default#1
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
|   `x` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci

== TestScriptsMatchMySQL/CREATE_TABLE_u_(z_INT);_CREATE_TEMPORARY_TABLE_t_(x_INT);_RENAME_TABLE_u_TO_t;_DROP_TABLE_t default#1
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
|   `z` int DEFAULT NULL
| ) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_ai_ci
