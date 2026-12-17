-- pin: default oceanbase/oceanbase-ce:4.3.5.6-106000012026040916 sha256:31086a6900c21c479c2bcd942b6a28c53b17a51f4e9b9eb8eafcc596adfcd2e3 v4.3.5_CE_BP6

== TestScriptsMatchOceanBase/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_CREATE_TABLE_t_(a_INT_PRIMARY_KEY,_b_INT,_PRIMARY_KEY_(b));_CREATE_TABLE_t_(a_INT,_KEY_`PRIMARY`_(a));_CREATE_TABLE_t_(a_INT,_b_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id),_CONSTRAINT_F_FOREIGN_KEY_(b)_REFERENCES_p_(id));_CREATE_TABLE_t_(a_INT,_KEY_k_(a),_KEY_K_(a));_CREATE_TABLE_t_(a_TEXT,_KEY_(a));_CREATE_TABLE_t_(a_INT,_b_TEXT);_CREATE_INDEX_k_ON_t_(b) default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE t (a INT PRIMARY KEY, b INT, PRIMARY KEY (b))
< error
| 1062 23000 Duplicated primary key
> exec
| CREATE TABLE t (a INT, KEY `PRIMARY` (a))
< error
| 1280 42000 Incorrect index name 'PRIMARY'
> exec
| CREATE TABLE t (a INT, b INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id), CONSTRAINT F FOREIGN KEY (b) REFERENCES p (id))
< error
| 1215 HY000 Cannot add foreign key constraint
> exec
| CREATE TABLE t (a INT, KEY k (a), KEY K (a))
< error
| 1061 42000 Duplicate key name 'K'
> exec
| CREATE TABLE t (a TEXT, KEY (a))
< error
| 1167 42000 The used storage engine can't index column 'a'
> exec
| CREATE TABLE t (a INT, b TEXT)
< ok 0 0
> exec
| CREATE INDEX k ON t (b)
< error
| 1167 42000 The used storage engine can't index column 'b'
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_17" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| p
: bytes
| BASE TABLE
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `p`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p
: bytes
| CREATE TABLE `p` (
|   `id` int(11) NOT NULL,
|   PRIMARY KEY (`id`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` text DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_p_(id_INT_PRIMARY_KEY);_SET_GLOBAL_foreign_key_checks_=_0;_CREATE_TABLE_t_(a_INT,_FOREIGN_KEY_(a)_REFERENCES_nosuch_(id));_SET_GLOBAL_foreign_key_checks_=_1,_foreign_key_checks_=_0;_CREATE_TABLE_t_(a_INT,_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_nosuch_(id));_SET_foreign_key_checks_=_1 default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY)
< ok 0 0
> exec
| SET GLOBAL foreign_key_checks = 0
< ok 0 0
> exec
| CREATE TABLE t (a INT, FOREIGN KEY (a) REFERENCES nosuch (id))
< error
| 1146 42S02 Table doesn't exist
> exec
| SET GLOBAL foreign_key_checks = 1, foreign_key_checks = 0
< ok 0 0
> exec
| CREATE TABLE t (a INT, CONSTRAINT f FOREIGN KEY (a) REFERENCES nosuch (id))
< ok 0 0
> exec
| SET foreign_key_checks = 1
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_19" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| p
: bytes
| BASE TABLE
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `p`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p
: bytes
| CREATE TABLE `p` (
|   `id` int(11) NOT NULL,
|   PRIMARY KEY (`id`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `omni_t_scripts_19`.`nosuch`(`id`) ON UPDATE RESTRICT ON DELETE RESTRICT 
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_KEY_i_(a),_CONSTRAINT_ck_CHECK_(b_>_0),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_CHECK_(a_>_0),_ADD_x_INT;_ALTER_TABLE_t_ADD_x_INT_CHECK_(x_>_0),_ADD_y_INT;_ALTER_TABLE_t_ADD_x_INT_REFERENCES_p_(id)_CHECK_(nosuch_>_0),_ADD_y_INT;_ALTER_TABLE_t_ALTER_CHECK_ck_NOT_ENFORCED,_COMMENT_'x';_ALTER_TABLE_t_DROP_CHECK_ck,_ADD_z_INT default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, KEY i (a), CONSTRAINT ck CHECK (b > 0), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD CHECK (a > 0), ADD x INT
< error
| 1235 0A000 Add/modify constraint together with other DDLs not supported
> exec
| ALTER TABLE t ADD x INT CHECK (x > 0), ADD y INT
< error
| 1235 0A000 Add/modify constraint together with other DDLs not supported
> exec
| ALTER TABLE t ADD x INT REFERENCES p (id) CHECK (nosuch > 0), ADD y INT
< ok 0 0
> exec
| ALTER TABLE t ALTER CHECK ck NOT ENFORCED, COMMENT 'x'
< error
| 1235 0A000 Add/modify constraint together with other DDLs not supported
> exec
| ALTER TABLE t DROP CHECK ck, ADD z INT
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_09" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| p
: bytes
| BASE TABLE
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `p`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p
: bytes
| CREATE TABLE `p` (
|   `id` int(11) NOT NULL,
|   `u` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   `x` int(11) DEFAULT NULL,
|   `y` int(11) DEFAULT NULL,
|   `z` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `omni_t_scripts_09`.`p`(`id`) ON UPDATE RESTRICT ON DELETE RESTRICT ,
|   KEY `i` (`a`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_KEY_i_(a),_CONSTRAINT_ck_CHECK_(b_>_0),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_CONSTRAINT_g_FOREIGN_KEY_(b)_REFERENCES_p_(id),_LOCK_=_NONE,_MAX_ROWS_5;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_x_INT;_ALTER_TABLE_t_DROP_PRIMARY_KEY,_ADD_PRIMARY_KEY_(b),_ADD_x_INT;_ALTER_TABLE_t_ADD_x_INT,_ADD_PRIMARY_KEY_(b);_ALTER_TABLE_t_ADD_PRIMARY_KEY_(b),_DROP_PRIMARY_KEY,_ALGORITHM_=_INPLACE default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, KEY i (a), CONSTRAINT ck CHECK (b > 0), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD CONSTRAINT g FOREIGN KEY (b) REFERENCES p (id), LOCK = NONE, MAX_ROWS 5
< ok 0 0
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD x INT
< error
| 1235 0A000 Multiple complex DDLs about primary in single stmt not supported
> exec
| ALTER TABLE t DROP PRIMARY KEY, ADD PRIMARY KEY (b), ADD x INT
< error
| 1235 0A000 Multiple complex DDLs about primary in single stmt not supported
> exec
| ALTER TABLE t ADD x INT, ADD PRIMARY KEY (b)
< error
| 1068 42000 Multiple primary key defined
> exec
| ALTER TABLE t ADD PRIMARY KEY (b), DROP PRIMARY KEY, ALGORITHM = INPLACE
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_11" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| p
: bytes
| BASE TABLE
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `p`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p
: bytes
| CREATE TABLE `p` (
|   `id` int(11) NOT NULL,
|   `u` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) NOT NULL,
|   PRIMARY KEY (`b`),
|   CONSTRAINT `f` FOREIGN KEY (`a`) REFERENCES `omni_t_scripts_11`.`p`(`id`) ON UPDATE RESTRICT ON DELETE RESTRICT ,
|   CONSTRAINT `g` FOREIGN KEY (`b`) REFERENCES `omni_t_scripts_11`.`p`(`id`) ON UPDATE RESTRICT ON DELETE RESTRICT ,
|   KEY `i` (`a`) BLOCK_SIZE 16384 LOCAL,
|   CONSTRAINT `ck` CHECK ((`b` > 0))
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_KEY_i_(a),_CONSTRAINT_ck_CHECK_(b_>_0),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id),_ADD_x_INT;_ALTER_TABLE_t_ADD_FOREIGN_KEY_(x)_REFERENCES_p_(id),_ADD_x_INT;_ALTER_TABLE_t_DROP_FOREIGN_KEY_f,_ADD_FOREIGN_KEY_(a)_REFERENCES_p_(id);_ALTER_TABLE_t_COMMENT_'x',_ADD_FOREIGN_KEY_(b)_REFERENCES_p_(id);_ALTER_TABLE_t_DROP_FOREIGN_KEY_f,_DROP_FOREIGN_KEY_f default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, KEY i (a), CONSTRAINT ck CHECK (b > 0), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t ADD FOREIGN KEY (b) REFERENCES p (id), ADD x INT
< error
| 1235 0A000 Add/modify foreign key together with other DDLs not supported
> exec
| ALTER TABLE t ADD FOREIGN KEY (x) REFERENCES p (id), ADD x INT
< error
| 5031 HY000 Column not found
> exec
| ALTER TABLE t DROP FOREIGN KEY f, ADD FOREIGN KEY (a) REFERENCES p (id)
< error
| 1235 0A000 Add/modify foreign key together with other DDLs not supported
> exec
| ALTER TABLE t COMMENT 'x', ADD FOREIGN KEY (b) REFERENCES p (id)
< error
| 1235 0A000 Add/modify foreign key together with other DDLs not supported
> exec
| ALTER TABLE t DROP FOREIGN KEY f, DROP FOREIGN KEY f
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_10" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| p
: bytes
| BASE TABLE
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `p`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p
: bytes
| CREATE TABLE `p` (
|   `id` int(11) NOT NULL,
|   `u` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`) BLOCK_SIZE 16384 LOCAL,
|   CONSTRAINT `ck` CHECK ((`b` > 0))
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_p_(id_INT_PRIMARY_KEY,_u_INT);_CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_KEY_i_(a),_CONSTRAINT_ck_CHECK_(b_>_0),_CONSTRAINT_f_FOREIGN_KEY_(a)_REFERENCES_p_(id));_ALTER_TABLE_t_DROP_KEY_i;_ALTER_TABLE_t_ALTER_INDEX_i_INVISIBLE;_DROP_INDEX_i_ON_t;_ALTER_TABLE_t_ADD_KEY_i2_(a),_ADD_KEY_i3_(a,_b);_ALTER_TABLE_t_DROP_KEY_i3;_ALTER_TABLE_t_DROP_KEY_i;_ALTER_TABLE_t_DROP_KEY_i2;_ALTER_TABLE_t_DROP_FOREIGN_KEY_f;_ALTER_TABLE_t_DROP_KEY_i2 default#1
> exec
| CREATE TABLE p (id INT PRIMARY KEY, u INT)
< ok 0 0
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, KEY i (a), CONSTRAINT ck CHECK (b > 0), CONSTRAINT f FOREIGN KEY (a) REFERENCES p (id))
< ok 0 0
> exec
| ALTER TABLE t DROP KEY i
< error
| 5320 HY000 'i': used in a foreign key constraint
> exec
| ALTER TABLE t ALTER INDEX i INVISIBLE
< error
| 5320 HY000 'i': used in a foreign key constraint
> exec
| DROP INDEX i ON t
< error
| 5320 HY000 'i': used in a foreign key constraint
> exec
| ALTER TABLE t ADD KEY i2 (a), ADD KEY i3 (a, b)
< ok 0 0
> exec
| ALTER TABLE t DROP KEY i3
< ok 0 0
> exec
| ALTER TABLE t DROP KEY i
< ok 0 0
> exec
| ALTER TABLE t DROP KEY i2
< error
| 5320 HY000 'i2': used in a foreign key constraint
> exec
| ALTER TABLE t DROP FOREIGN KEY f
< ok 0 0
> exec
| ALTER TABLE t DROP KEY i2
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_12" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| p
: bytes
| BASE TABLE
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `p`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| p
: bytes
| CREATE TABLE `p` (
|   `id` int(11) NOT NULL,
|   `u` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   CONSTRAINT `ck` CHECK ((`b` > 0))
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(a_INT,_b_INT);_CREATE_VIEW_v_AS_SELECT_x.a_FROM_t;_CREATE_VIEW_v_AS_SELECT_t.x_FROM_t;_CREATE_VIEW_v_AS_SELECT_x.a;_CREATE_VIEW_v_AS_SELECT_a_FROM_t_WHERE_x_=_1;_CREATE_VIEW_v_AS_SELECT_a_FROM_t_WHERE_x.b_=_1;_CREATE_VIEW_v_AS_SELECT_t.a_FROM_t_JOIN_t_y_ON_t.a_=_y.x;_CREATE_VIEW_v_AS_SELECT_a_FROM_t_GROUP_BY_x;_CREATE_VIEW_v_AS_SELECT_a_FROM_t_GROUP_BY_a_HAVING_x_>_1;_CREATE_VIEW_v_AS_SELECT_a_FROM_t_ORDER_BY_x;_CREATE_VIEW_v_AS_SELECT_a_FROM_t_WHERE_b_=_1 default#1
> exec
| CREATE TABLE t (a INT, b INT)
< ok 0 0
> exec
| CREATE VIEW v AS SELECT x.a FROM t
< error
| 1054 42S22 Unknown column 'x.a' in 'field list'
> exec
| CREATE VIEW v AS SELECT t.x FROM t
< error
| 1054 42S22 Unknown column 't.x' in 'field list'
> exec
| CREATE VIEW v AS SELECT x.a
< error
| 1109 42S02 Unknown table 'x' in field list
> exec
| CREATE VIEW v AS SELECT a FROM t WHERE x = 1
< error
| 1054 42S22 Unknown column 'x' in 'where clause'
> exec
| CREATE VIEW v AS SELECT a FROM t WHERE x.b = 1
< error
| 1054 42S22 Unknown column 'x.b' in 'where clause'
> exec
| CREATE VIEW v AS SELECT t.a FROM t JOIN t y ON t.a = y.x
< error
| 1054 42S22 Unknown column 'y.x' in 'on clause'
> exec
| CREATE VIEW v AS SELECT a FROM t GROUP BY x
< error
| 1054 42S22 Unknown column 'x' in 'group statement'
> exec
| CREATE VIEW v AS SELECT a FROM t GROUP BY a HAVING x > 1
< error
| 1054 42S22 Unknown column 'x' in 'having clause'
> exec
| CREATE VIEW v AS SELECT a FROM t ORDER BY x
< error
| 1054 42S22 Unknown column 'x' in 'order clause'
> exec
| CREATE VIEW v AS SELECT a FROM t WHERE b = 1
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_20" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
< row
: bytes
| v
: bytes
| VIEW
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL,
|   `b` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
> query
| SHOW CREATE VIEW `v`
< result
< column "View" "VARCHAR" "string"
< column "Create View" "TEXT" "string"
< column "character_set_client" "VARCHAR" "string"
< column "collation_connection" "VARCHAR" "string"
< row
: bytes
| v
: bytes
| CREATE VIEW `v` AS select `omni_t_scripts_20`.`t`.`a` AS `a` from `omni_t_scripts_20`.`t` where (`omni_t_scripts_20`.`t`.`b` = 1)
: bytes
| utf8mb4
: bytes
| utf8mb4_general_ci

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_()_PARTITIONS_2;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_z default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT, PRIMARY KEY (a, b)) PARTITION BY KEY () PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN b TO z
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_15" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `z` int(11) NOT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`a`, `z`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by key()
| (partition `p0`,
| partition `p1`)

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(a_INT,_b_INT,_c_INT,_PRIMARY_KEY_(a,_b))_PARTITION_BY_KEY_(a,_b)_PARTITIONS_2;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_z;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a;_ALTER_TABLE_t_DROP_b;_ALTER_TABLE_t_CHANGE_b_z_INT;_ALTER_TABLE_t_MODIFY_z_INT_DEFAULT_3 default#1
> exec
| CREATE TABLE t (a INT, b INT, c INT, PRIMARY KEY (a, b)) PARTITION BY KEY (a, b) PARTITIONS 2
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN b TO z
< error
| 3855 HY000 Column 'b' has a partitioning function dependency and cannot be dropped or renamed.
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< error
| 3855 HY000 Column 'a' has a partitioning function dependency and cannot be dropped or renamed.
> exec
| ALTER TABLE t DROP b
< error
| 3855 HY000 Column 'b' has a partitioning function dependency and cannot be dropped or renamed.
> exec
| ALTER TABLE t CHANGE b z INT
< ok 0 0
> exec
| ALTER TABLE t MODIFY z INT DEFAULT 3
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_14" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) NOT NULL,
|   `z` int(11) NOT NULL DEFAULT '3',
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`a`, `z`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by key(`a`, `z`)
| (partition `p0`,
| partition `p1`)

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(a_INT,_b_INT_AS_(RAND())_VIRTUAL);_CREATE_TABLE_t_(a_INT_AUTO_INCREMENT,_b_INT_AUTO_INCREMENT,_KEY_(a),_KEY_(b));_CREATE_TABLE_t_(a_INT);_ALTER_TABLE_t_ADD_g_DATETIME_AS_(NOW()) default#1
> exec
| CREATE TABLE t (a INT, b INT AS (RAND()) VIRTUAL)
< error
| 3102 HY000 Expression of generated column contains a disallowed function
> exec
| CREATE TABLE t (a INT AUTO_INCREMENT, b INT AUTO_INCREMENT, KEY (a), KEY (b))
< error
| 1075 42000 Incorrect table definition; there can be only one auto column
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
| ALTER TABLE t ADD g DATETIME AS (NOW())
< error
| 3102 HY000 Expression of generated column contains a disallowed function
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_18" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `a` int(11) DEFAULT NULL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_INT,_g_INT_AS_(a_+_1),_KEY_f_((b_+_1)));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_z;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a;_ALTER_TABLE_t_RENAME_COLUMN_b_TO_z;_ALTER_TABLE_t_DROP_b;_ALTER_TABLE_t_DROP_a;_ALTER_TABLE_t_DROP_a,_DROP_g;_ALTER_TABLE_t_MODIFY_b_BIGINT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b INT, g INT AS (a + 1), KEY f ((b + 1)))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO z
< error
| 3108 HY000 Column 'a' has a generated column dependency
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< error
| 3108 HY000 Column 'a' has a generated column dependency
> exec
| ALTER TABLE t RENAME COLUMN b TO z
< error
| 3837 HY000 Column 'b' has a functional index dependency and cannot be dropped or renamed.
> exec
| ALTER TABLE t DROP b
< error
| 3837 HY000 Column 'b' has a functional index dependency and cannot be dropped or renamed.
> exec
| ALTER TABLE t DROP a
< error
| 3108 HY000 Column 'a' has a generated column dependency
> exec
| ALTER TABLE t DROP a, DROP g
< error
| 3108 HY000 Column 'a' has a generated column dependency
> exec
| ALTER TABLE t MODIFY b BIGINT
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_13" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` bigint(20) DEFAULT NULL,
|   `g` int(11) GENERATED ALWAYS AS ((`a` + 1)) VIRTUAL,
|   PRIMARY KEY (`id`),
|   KEY `f` ((`b` + 1)) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_ADD_KEY_i_(c),_RENAME_KEY_i_TO_k;_ALTER_TABLE_t_RENAME_KEY_i_TO_k,_ADD_KEY_i_(a);_ALTER_TABLE_t_RENAME_KEY_i_TO_j;_ALTER_TABLE_t_ADD_KEY_(b),_ADD_KEY_(b) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t ADD KEY i (c), RENAME KEY i TO k
< ok 0 0
> exec
| ALTER TABLE t RENAME KEY i TO k, ADD KEY i (a)
< error
| 1061 42000 Duplicate key name 'k'
> exec
| ALTER TABLE t RENAME KEY i TO j
< error
| 1061 42000 Duplicate key name 'j'
> exec
| ALTER TABLE t ADD KEY (b), ADD KEY (b)
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_04" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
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
|   KEY `k` (`a`) BLOCK_SIZE 16384 LOCAL,
|   KEY `j` (`b`) BLOCK_SIZE 16384 LOCAL,
|   KEY `i` (`c`) BLOCK_SIZE 16384 LOCAL,
|   KEY `b` (`b`) BLOCK_SIZE 16384 LOCAL,
|   KEY `b_2` (`b`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_ADD_KEY_k_(a(1)),_CONVERT_TO_CHARACTER_SET_gbk;_ALTER_TABLE_t_CONVERT_TO_CHARACTER_SET_utf8mb4,_DROP_KEY_i,_RENAME_KEY_j_TO_k;_ALTER_TABLE_t_DROP_KEY_i;_ALTER_TABLE_t_ADD_KEY_k_(c),_DEFAULT_CHARACTER_SET_gbk default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t ADD KEY k (a(1)), CONVERT TO CHARACTER SET gbk
< ok 0 0
> exec
| ALTER TABLE t CONVERT TO CHARACTER SET utf8mb4, DROP KEY i, RENAME KEY j TO k
< ok 0 0
> exec
| ALTER TABLE t DROP KEY i
< ok 0 0
> exec
| ALTER TABLE t ADD KEY k (c), DEFAULT CHARACTER SET gbk
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_22" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(10) CHARACTER SET utf8mb4 DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `j` (`b`) BLOCK_SIZE 16384 LOCAL,
|   KEY `k` (`c`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = gbk ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_ADD_KEY_k_(a),_DROP_KEY_k;_ALTER_TABLE_t_RENAME_KEY_i_TO_k,_RENAME_KEY_k_TO_i;_ALTER_TABLE_t_DROP_KEY_i,_ADD_KEY_i_(c);_ALTER_TABLE_t_ADD_UNIQUE_k_(c),_DROP_KEY_j;_ALTER_TABLE_t_DROP_KEY_nosuch,_ADD_KEY_k_(a) default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t ADD KEY k (a), DROP KEY k
< error
| 1091 42000 Can't DROP 'k'; check that column/key exists
> exec
| ALTER TABLE t RENAME KEY i TO k, RENAME KEY k TO i
< error
| 1176 42000 Key 'k' doesn't exist in table 't'
> exec
| ALTER TABLE t DROP KEY i, ADD KEY i (c)
< error
| 4179 HY000 Dropping and adding indexes at the same time is a high-risk operation, which is not supported
> exec
| ALTER TABLE t ADD UNIQUE k (c), DROP KEY j
< error
| 4179 HY000 Dropping and adding indexes at the same time is a high-risk operation, which is not supported
> exec
| ALTER TABLE t DROP KEY nosuch, ADD KEY k (a)
< error
| 1091 42000 Can't DROP 'nosuch'; check that column/key exists
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_06" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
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
|   KEY `i` (`a`) BLOCK_SIZE 16384 LOCAL,
|   KEY `j` (`b`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_ADD_KEY_k_(b(30)),_MODIFY_b_VARCHAR(40);_ALTER_TABLE_t_ADD_KEY_k2_(b(8)),_MODIFY_b_VARCHAR(5);_ALTER_TABLE_t_ADD_KEY_k3_(x),_ADD_x_INT;_ALTER_TABLE_t_ADD_KEY_k4_(x(5)),_ADD_y_INT;_ALTER_TABLE_t_ADD_KEY_k5_((y_+_1)),_ADD_y_INT default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t ADD KEY k (b(30)), MODIFY b VARCHAR(40)
< ok 0 0
> exec
| ALTER TABLE t ADD KEY k2 (b(8)), MODIFY b VARCHAR(5)
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> exec
| ALTER TABLE t ADD KEY k3 (x), ADD x INT
< ok 0 0
> exec
| ALTER TABLE t ADD KEY k4 (x(5)), ADD y INT
< error
| 1089 HY000 Incorrect prefix key; the used key part isn't a string, the used length is longer than the key part, or the storage engine doesn't support unique prefix keys
> exec
| ALTER TABLE t ADD KEY k5 ((y + 1)), ADD y INT
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_08" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `a` int(11) DEFAULT NULL,
|   `b` varchar(40) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   `x` int(11) DEFAULT NULL,
|   `y` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`a`) BLOCK_SIZE 16384 LOCAL,
|   KEY `j` (`b`) BLOCK_SIZE 16384 LOCAL,
|   KEY `k` (`b`(30)) BLOCK_SIZE 16384 LOCAL,
|   KEY `k3` (`x`) BLOCK_SIZE 16384 LOCAL,
|   KEY `k5` ((`y` + 1)) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_ADD_x_INT,_MODIFY_x_BIGINT;_ALTER_TABLE_t_ADD_x_INT,_DROP_x;_ALTER_TABLE_t_CHANGE_a_x_INT,_DROP_x;_ALTER_TABLE_t_MODIFY_a_BIGINT,_CHANGE_a_x_INT;_ALTER_TABLE_t_ALTER_a_SET_DEFAULT_1,_MODIFY_a_BIGINT;_ALTER_TABLE_t_RENAME_COLUMN_a_TO_x,_ALTER_x_SET_DEFAULT_1;_ALTER_TABLE_t_DROP_x,_MODIFY_x_INT;_ALTER_TABLE_t_DROP_a,_CHANGE_a_x_INT;_ALTER_TABLE_t_DROP_c,_DROP_c default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t ADD x INT, MODIFY x BIGINT
< error
| 1054 42S22 Unknown column 'x' in 't'
> exec
| ALTER TABLE t ADD x INT, DROP x
< error
| 1091 42000 Can't DROP 'x'; check that column/key exists
> exec
| ALTER TABLE t CHANGE a x INT, DROP x
< error
| 1091 42000 Can't DROP 'x'; check that column/key exists
> exec
| ALTER TABLE t MODIFY a BIGINT, CHANGE a x INT
< error
| 1054 42S22 Unknown column 'a' in 't'
> exec
| ALTER TABLE t ALTER a SET DEFAULT 1, MODIFY a BIGINT
< error
| 1054 42S22 Unknown column 'a' in 't'
> exec
| ALTER TABLE t RENAME COLUMN a TO x, ALTER x SET DEFAULT 1
< error
| 1054 42S22 Unknown column 'x' in 't'
> exec
| ALTER TABLE t DROP x, MODIFY x INT
< error
| 1054 42S22 Unknown column 'x' in 't'
> exec
| ALTER TABLE t DROP a, CHANGE a x INT
< error
| 1091 42000 Can't DROP 'a'; check that column/key exists
> exec
| ALTER TABLE t DROP c, DROP c
< error
| 1091 42000 Can't DROP 'c'; check that column/key exists
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_05" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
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
|   KEY `i` (`a`) BLOCK_SIZE 16384 LOCAL,
|   KEY `j` (`b`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_CHANGE_a_b_INT,_CHANGE_b_a_VARCHAR(10);_ALTER_TABLE_t_ADD_a_INT,_CHANGE_a_x_VARCHAR(10);_ALTER_TABLE_t_ADD_y_INT_AFTER_x,_RENAME_COLUMN_x_TO_z default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t CHANGE a b INT, CHANGE b a VARCHAR(10)
< ok 0 0
> exec
| ALTER TABLE t ADD a INT, CHANGE a x VARCHAR(10)
< ok 0 0
> exec
| ALTER TABLE t ADD y INT AFTER x, RENAME COLUMN x TO z
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_02" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `b` int(11) DEFAULT NULL,
|   `z` varchar(10) DEFAULT NULL,
|   `y` int(11) DEFAULT NULL,
|   `c` int(11) DEFAULT NULL,
|   `a` int(11) DEFAULT NULL,
|   PRIMARY KEY (`id`),
|   KEY `i` (`b`) BLOCK_SIZE 16384 LOCAL,
|   KEY `j` (`z`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_DROP_a,_ADD_a_INT;_ALTER_TABLE_t_DROP_a,_RENAME_COLUMN_b_TO_a;_ALTER_TABLE_t_DROP_a,_ADD_y_INT_AFTER_a;_ALTER_TABLE_t_DROP_b,_MODIFY_b_INT;_ALTER_TABLE_t_DROP_c,_MODIFY_y_BIGINT_AFTER_c default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t DROP a, ADD a INT
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| ALTER TABLE t DROP a, RENAME COLUMN b TO a
< error
| 1060 42S21 Duplicate column name 'a'
> exec
| ALTER TABLE t DROP a, ADD y INT AFTER a
< ok 0 0
> exec
| ALTER TABLE t DROP b, MODIFY b INT
< ok 0 0
> exec
| ALTER TABLE t DROP c, MODIFY y BIGINT AFTER c
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_03" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
< row
: bytes
| t
: bytes
| CREATE TABLE `t` (
|   `id` int(11) NOT NULL,
|   `y` bigint(20) DEFAULT NULL,
|   PRIMARY KEY (`id`)
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_MODIFY_a_INT_AFTER_a;_ALTER_TABLE_t_CHANGE_a_x_INT_AFTER_a;_ALTER_TABLE_t_CHANGE_x_a_INT_BEFORE_a;_ALTER_TABLE_t_MODIFY_a_INT_AFTER_c;_ALTER_TABLE_t_MODIFY_a_INT_AFTER_nosuch;_ALTER_TABLE_t_ADD_z_INT_AFTER_z default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT AFTER a
< ok 0 0
> exec
| ALTER TABLE t CHANGE a x INT AFTER a
< ok 0 0
> exec
| ALTER TABLE t CHANGE x a INT BEFORE a
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT AFTER c
< ok 0 0
> exec
| ALTER TABLE t MODIFY a INT AFTER nosuch
< error
| 1054 42S22 Unknown column 'nosuch' in 't'
> exec
| ALTER TABLE t ADD z INT AFTER z
< error
| 1054 42S22 Unknown column 'z' in 't'
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_07" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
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
|   KEY `i` (`a`) BLOCK_SIZE 16384 LOCAL,
|   KEY `j` (`b`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_PARTITION_BY_HASH_(id)_PARTITIONS_2,_ADD_UNIQUE_(a),_RENAME_KEY_i_TO_k;_ALTER_TABLE_t_DROP_KEY_i default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t PARTITION BY HASH (id) PARTITIONS 2, ADD UNIQUE (a), RENAME KEY i TO k
< ok 0 0
> exec
| ALTER TABLE t DROP KEY i
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_16" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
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
|   KEY `j` (`b`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
|  partition by hash(`id`)
| (partition `p0`,
| partition `p1`)

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO a
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_00" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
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
|   KEY `i` (`b`) BLOCK_SIZE 16384 LOCAL,
|   KEY `j` (`a`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_RENAME_COLUMN_a_TO_b,_RENAME_COLUMN_b_TO_c,_RENAME_COLUMN_c_TO_a default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t RENAME COLUMN a TO b, RENAME COLUMN b TO c, RENAME COLUMN c TO a
< ok 0 0
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_01" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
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
|   KEY `i` (`b`) BLOCK_SIZE 16384 LOCAL,
|   KEY `j` (`c`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0

== TestScriptsMatchOceanBase/CREATE_TABLE_t_(id_INT_PRIMARY_KEY,_a_INT,_b_VARCHAR(10),_c_INT,_KEY_i_(a),_KEY_j_(b));_ALTER_TABLE_t_RENAME_KEY_i_TO_j,_RENAME_KEY_j_TO_i;_ALTER_TABLE_t_RENAME_KEY_i_TO_j,_RENAME_KEY_j_TO_k;_ALTER_TABLE_t_RENAME_KEY_i_TO_k,_ADD_KEY_i_(c);_ALTER_TABLE_t_ADD_KEY_j_(c),_RENAME_KEY_j_TO_m;_ALTER_TABLE_t_RENAME_KEY_k_TO_K default#1
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT, b VARCHAR(10), c INT, KEY i (a), KEY j (b))
< ok 0 0
> exec
| ALTER TABLE t RENAME KEY i TO j, RENAME KEY j TO i
< error
| 1061 42000 Duplicate key name 'j'
> exec
| ALTER TABLE t RENAME KEY i TO j, RENAME KEY j TO k
< error
| 1061 42000 Duplicate key name 'j'
> exec
| ALTER TABLE t RENAME KEY i TO k, ADD KEY i (c)
< ok 0 0
> exec
| ALTER TABLE t ADD KEY j (c), RENAME KEY j TO m
< ok 0 0
> exec
| ALTER TABLE t RENAME KEY k TO K
< error
| 1061 42000 Duplicate key name 'K'
> query
| SHOW FULL TABLES
< result
< column "Tables_in_omni_t_scripts_21" "VARCHAR" "string"
< column "Table_type" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| BASE TABLE
> query
| SHOW CREATE TABLE `t`
< result
< column "Table" "VARCHAR" "string"
< column "Create Table" "TEXT" "string"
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
|   KEY `k` (`a`) BLOCK_SIZE 16384 LOCAL,
|   KEY `m` (`b`) BLOCK_SIZE 16384 LOCAL,
|   KEY `i` (`c`) BLOCK_SIZE 16384 LOCAL,
|   KEY `j` (`c`) BLOCK_SIZE 16384 LOCAL
| ) ORGANIZATION INDEX DEFAULT CHARSET = utf8mb4 ROW_FORMAT = DYNAMIC COMPRESSION = 'zstd_1.3.8' REPLICA_NUM = 1 BLOCK_SIZE = 16384 USE_BLOOM_FILTER = FALSE ENABLE_MACRO_BLOCK_BLOOM_FILTER = FALSE TABLET_SIZE = 134217728 PCTFREE = 0
