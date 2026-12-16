-- pin: default mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46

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
