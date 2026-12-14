-- pin: mariadb107 mariadb:10.7.8 sha256:9a48ac9f196f3d4fd6fea2cab59a49df9e7ca459bf14b2f7b85a0e38a5454571 mariadb-10.7.8

== TestOldestReleaseBackups mariadb107#1
> exec
| CREATE TABLE limits (id INT PRIMARY KEY, a INT, b INT, g INT AS (a + b), UNIQUE KEY uk_b (b))
< ok 0 0
> exec
| INSERT INTO limits (id, a, b) VALUES (1, 1, 10), (2, 2, 20), (3, 3, 30), (4, 4, 40)
< ok 4 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| limits
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| b
: bytes
|
< row
: bytes
| g
: bytes
| VIRTUAL GENERATED
> query
| SELECT `id`, `a`, `b`, `g` FROM `omni_testoldestreleasebackups`.`limits` ORDER BY 1, 2, 3, 4
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "b" "INT"
< column "g" "INT"
< row
: int64 1
: int64 1
: int64 10
: int64 11
< row
: int64 2
: int64 2
: int64 20
: int64 22
< row
: int64 3
: int64 3
: int64 30
: int64 33
< row
: int64 4
: int64 4
: int64 40
: int64 44
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_limits_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`limits`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_limits_omni_testoldestreleasebackups` (`id`,`a`,`b`)  (SELECT `limits`.`id`,`limits`.`a`,`limits`.`b` FROM limits WHERE id = 1)
|   UNION DISTINCT
|   (SELECT `limits`.`id`,`limits`.`a`,`limits`.`b` FROM limits WHERE id > 1 ORDER BY id DESC LIMIT 1)
< ok 2 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_limits_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, limits)'
< ok 0 0
> exec
| DELETE FROM limits WHERE id > 1 ORDER BY id DESC LIMIT 1
< ok 1 0
> exec
|  DELETE FROM limits WHERE id = 1
< ok 1 0
> exec
| /*
| Original SQL:
| DELETE FROM limits WHERE id > 1 ORDER BY id DESC LIMIT 1; DELETE FROM limits WHERE id = 1
| */
| INSERT INTO `omni_testoldestreleasebackups`.`limits` (`id`, `a`, `b`) SELECT `id`, `a`, `b` FROM `omni_testoldestreleasebackups`.`bak_limits_omni_testoldestreleasebackups`
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| limits
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| b
: bytes
|
< row
: bytes
| g
: bytes
| VIRTUAL GENERATED
> query
| SELECT `id`, `a`, `b`, `g` FROM `omni_testoldestreleasebackups`.`limits` ORDER BY 1, 2, 3, 4
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "b" "INT"
< column "g" "INT"
< row
: int64 1
: int64 1
: int64 10
: int64 11
< row
: int64 2
: int64 2
: int64 20
: int64 22
< row
: int64 3
: int64 3
: int64 30
: int64 33
< row
: int64 4
: int64 4
: int64 40
: int64 44
> exec
| CREATE TABLE updates (id INT PRIMARY KEY, a INT, b INT, g INT AS (a * 2) STORED)
< ok 0 0
> exec
| INSERT INTO updates (id, a, b) VALUES (1, 1, 1), (2, 2, 2), (3, 3, 3)
< ok 3 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| updates
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| b
: bytes
|
< row
: bytes
| g
: bytes
| STORED GENERATED
> query
| SELECT `id`, `a`, `b`, `g` FROM `omni_testoldestreleasebackups`.`updates` ORDER BY 1, 2, 3, 4
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "b" "INT"
< column "g" "INT"
< row
: int64 1
: int64 1
: int64 1
: int64 2
< row
: int64 2
: int64 2
: int64 2
: int64 4
< row
: int64 3
: int64 3
: int64 3
: int64 6
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_updates_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`updates`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_updates_omni_testoldestreleasebackups` (`id`,`a`,`b`)  (SELECT `updates`.`id`,`updates`.`a`,`updates`.`b` FROM updates WHERE id = 1)
|   UNION DISTINCT
|   (SELECT `updates`.`id`,`updates`.`a`,`updates`.`b` FROM updates WHERE id = 2)
< ok 2 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_updates_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, updates)'
< ok 0 0
> exec
| UPDATE updates SET a = 10 WHERE id = 1
< ok 1 0
> exec
|  UPDATE updates SET b = 20 WHERE id = 2
< ok 1 0
> exec
| /*
| Original SQL:
| UPDATE updates SET a = 10 WHERE id = 1; UPDATE updates SET b = 20 WHERE id = 2
| */
| INSERT INTO `omni_testoldestreleasebackups`.`updates` (`id`, `a`, `b`) SELECT `id`, `a`, `b` FROM `omni_testoldestreleasebackups`.`bak_updates_omni_testoldestreleasebackups` ON DUPLICATE KEY UPDATE `a` = VALUES(`a`), `b` = VALUES(`b`)
< ok 4 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| updates
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| b
: bytes
|
< row
: bytes
| g
: bytes
| STORED GENERATED
> query
| SELECT `id`, `a`, `b`, `g` FROM `omni_testoldestreleasebackups`.`updates` ORDER BY 1, 2, 3, 4
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "b" "INT"
< column "g" "INT"
< row
: int64 1
: int64 1
: int64 1
: int64 2
< row
: int64 2
: int64 2
: int64 2
: int64 4
< row
: int64 3
: int64 3
: int64 3
: int64 6
> exec
| CREATE TABLE self_join (id INT PRIMARY KEY, a INT, b INT)
< ok 0 0
> exec
| INSERT INTO self_join VALUES (1, 1, 1), (2, 2, 2), (3, 3, 3)
< ok 3 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| self_join
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| b
: bytes
|
> query
| SELECT `id`, `a`, `b` FROM `omni_testoldestreleasebackups`.`self_join` ORDER BY 1, 2, 3
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "b" "INT"
< row
: int64 1
: int64 1
: int64 1
< row
: int64 2
: int64 2
: int64 2
< row
: int64 3
: int64 3
: int64 3
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_self_join_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`self_join`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_self_join_omni_testoldestreleasebackups` (`id`,`a`,`b`)  (SELECT DISTINCT `x`.`id`,`x`.`a`,`x`.`b` FROM self_join x JOIN self_join y ON x.id = y.id + 1)
|   UNION DISTINCT
|   (SELECT DISTINCT `y`.`id`,`y`.`a`,`y`.`b` FROM self_join x JOIN self_join y ON x.id = y.id + 1)
< ok 3 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_self_join_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, self_join)'
< ok 0 0
> exec
| UPDATE self_join x JOIN self_join y ON x.id = y.id + 1 SET x.a = 10, y.b = 20
< ok 4 0
> exec
| /*
| Original SQL:
| UPDATE self_join x JOIN self_join y ON x.id = y.id + 1 SET x.a = 10, y.b = 20
| */
| INSERT INTO `omni_testoldestreleasebackups`.`self_join` (`id`, `a`, `b`) SELECT `id`, `a`, `b` FROM `omni_testoldestreleasebackups`.`bak_self_join_omni_testoldestreleasebackups` ON DUPLICATE KEY UPDATE `a` = VALUES(`a`), `b` = VALUES(`b`)
< ok 6 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| self_join
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| b
: bytes
|
> query
| SELECT `id`, `a`, `b` FROM `omni_testoldestreleasebackups`.`self_join` ORDER BY 1, 2, 3
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "b" "INT"
< row
: int64 1
: int64 1
: int64 1
< row
: int64 2
: int64 2
: int64 2
< row
: int64 3
: int64 3
: int64 3
> exec
| CREATE TABLE one_to_many (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE TABLE children (id INT PRIMARY KEY, parent INT)
< ok 0 0
> exec
| INSERT INTO one_to_many VALUES (1, 1), (2, 2)
< ok 2 0
> exec
| INSERT INTO children VALUES (1, 1), (2, 1), (3, 2)
< ok 3 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| one_to_many
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`one_to_many` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| children
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| parent
: bytes
|
> query
| SELECT `id`, `parent` FROM `omni_testoldestreleasebackups`.`children` ORDER BY 1, 2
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
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_one_to_many_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`one_to_many`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_one_to_many_omni_testoldestreleasebackups` (`id`,`a`)  SELECT DISTINCT `p`.`id`,`p`.`a` FROM one_to_many p JOIN children c ON c.parent = p.id WHERE p.id = 1
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_one_to_many_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, one_to_many)'
< ok 0 0
> exec
| DELETE p FROM one_to_many p JOIN children c ON c.parent = p.id WHERE p.id = 1
< ok 1 0
> exec
| /*
| Original SQL:
| DELETE p FROM one_to_many p JOIN children c ON c.parent = p.id WHERE p.id = 1
| */
| INSERT INTO `omni_testoldestreleasebackups`.`one_to_many` (`id`, `a`) SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`bak_one_to_many_omni_testoldestreleasebackups`
< ok 1 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| one_to_many
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`one_to_many` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| children
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| parent
: bytes
|
> query
| SELECT `id`, `parent` FROM `omni_testoldestreleasebackups`.`children` ORDER BY 1, 2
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
| CREATE TABLE keyless_rows (id INT, a INT)
< ok 0 0
> exec
| INSERT INTO keyless_rows VALUES (1, 1), (1, 1), (2, 2)
< ok 3 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| keyless_rows
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`keyless_rows` ORDER BY 1, 2
< result
< column "id" "INT"
< column "a" "INT"
< row
: int64 1
: int64 1
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_keyless_rows_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`keyless_rows`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_keyless_rows_omni_testoldestreleasebackups` (`id`,`a`)  SELECT `keyless_rows`.`id`,`keyless_rows`.`a` FROM keyless_rows WHERE id = 1
< ok 2 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_keyless_rows_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, keyless_rows)'
< ok 0 0
> exec
| DELETE FROM keyless_rows WHERE id = 1
< ok 2 0
> exec
| /*
| Original SQL:
| DELETE FROM keyless_rows WHERE id = 1
| */
| INSERT INTO `omni_testoldestreleasebackups`.`keyless_rows` (`id`, `a`) SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`bak_keyless_rows_omni_testoldestreleasebackups`
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| keyless_rows
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`keyless_rows` ORDER BY 1, 2
< result
< column "id" "INT"
< column "a" "INT"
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
| CREATE TABLE invisible (id INT PRIMARY KEY, secret INT INVISIBLE DEFAULT 0)
< ok 0 0
> exec
| INSERT INTO invisible (id, secret) VALUES (1, 42), (2, 43)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| invisible
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| secret
: bytes
| INVISIBLE
> query
| SELECT `id`, `secret` FROM `omni_testoldestreleasebackups`.`invisible` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "secret" "INT"
< row
: int64 1
: int64 42
< row
: int64 2
: int64 43
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_invisible_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`invisible`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_invisible_omni_testoldestreleasebackups` (`id`,`secret`)  SELECT `invisible`.`id`,`invisible`.`secret` FROM invisible WHERE id = 1
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_invisible_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, invisible)'
< ok 0 0
> exec
| DELETE FROM invisible WHERE id = 1
< ok 1 0
> exec
| /*
| Original SQL:
| DELETE FROM invisible WHERE id = 1
| */
| INSERT INTO `omni_testoldestreleasebackups`.`invisible` (`id`, `secret`) SELECT `id`, `secret` FROM `omni_testoldestreleasebackups`.`bak_invisible_omni_testoldestreleasebackups`
< ok 1 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| invisible
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| secret
: bytes
| INVISIBLE
> query
| SELECT `id`, `secret` FROM `omni_testoldestreleasebackups`.`invisible` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "secret" "INT"
< row
: int64 1
: int64 42
< row
: int64 2
: int64 43
> exec
| CREATE TABLE parens (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE TABLE paren_peers (id INT PRIMARY KEY)
< ok 0 0
> exec
| INSERT INTO parens VALUES (1, 1), (2, 2)
< ok 2 0
> exec
| INSERT INTO paren_peers VALUES (1), (2)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| parens
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`parens` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_parens_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`parens`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_parens_omni_testoldestreleasebackups` (`id`,`a`)  SELECT DISTINCT `parens`.`id`,`parens`.`a` FROM (parens JOIN paren_peers ON parens.id = paren_peers.id) JOIN paren_peers AS p ON p.id = parens.id WHERE parens.id = 1
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_parens_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, parens)'
< ok 0 0
> exec
| UPDATE (parens JOIN paren_peers ON parens.id = paren_peers.id) JOIN paren_peers AS p ON p.id = parens.id SET parens.a = 9 WHERE parens.id = 1
< ok 1 0
> exec
| /*
| Original SQL:
| UPDATE (parens JOIN paren_peers ON parens.id = paren_peers.id) JOIN paren_peers AS p ON p.id = parens.id SET parens.a = 9 WHERE parens.id = 1
| */
| INSERT INTO `omni_testoldestreleasebackups`.`parens` (`id`, `a`) SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`bak_parens_omni_testoldestreleasebackups` ON DUPLICATE KEY UPDATE `a` = VALUES(`a`)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| parens
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`parens` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| CREATE TABLE `back``tick` (id INT PRIMARY KEY, `c``ol` INT)
< ok 0 0
> exec
| INSERT INTO `back``tick` VALUES (1, 1), (2, 2)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| back`tick
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| c`ol
: bytes
|
> query
| SELECT `id`, `c``ol` FROM `omni_testoldestreleasebackups`.`back``tick` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "c`ol" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_back``tick_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`back``tick`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_back``tick_omni_testoldestreleasebackups` (`id`,`c``ol`)  SELECT `back``tick`.`id`,`back``tick`.`c``ol` FROM `back``tick` WHERE `c``ol` = 1
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_back``tick_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, back`tick)'
< ok 0 0
> exec
| DELETE FROM `back``tick` WHERE `c``ol` = 1
< ok 1 0
> exec
| /*
| Original SQL:
| DELETE FROM `back``tick` WHERE `c``ol` = 1
| */
| INSERT INTO `omni_testoldestreleasebackups`.`back``tick` (`id`, `c``ol`) SELECT `id`, `c``ol` FROM `omni_testoldestreleasebackups`.`bak_back``tick_omni_testoldestreleasebackups`
< ok 1 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| back`tick
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| c`ol
: bytes
|
> query
| SELECT `id`, `c``ol` FROM `omni_testoldestreleasebackups`.`back``tick` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "c`ol" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| CREATE TABLE t (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| CREATE TABLE u (id INT PRIMARY KEY, b INT)
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_mariadb_analysis_backup_other
< ok 0 0
> exec
| CREATE DATABASE omni_mariadb_analysis_backup_other
< ok 1 0
> exec
| CREATE TABLE omni_mariadb_analysis_backup_other.t (id INT PRIMARY KEY, b INT)
< ok 0 0
> exec
| CREATE TABLE omni_mariadb_analysis_backup_other.u (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| INSERT INTO omni_mariadb_analysis_backup_other.t VALUES (1, 1)
< ok 1 0
> exec
| INSERT INTO omni_mariadb_analysis_backup_other.u VALUES (1, 1)
< ok 1 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
: string
| u
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_mariadb_analysis_backup_other`.`u` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
: string
| t
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| b
: bytes
|
> query
| SELECT `id`, `b` FROM `omni_mariadb_analysis_backup_other`.`t` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "b" "INT"
< row
: int64 1
: int64 1
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_u_omni_mariadb_analysis_backup_other` LIKE `omni_mariadb_analysis_backup_other`.`u`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_u_omni_mariadb_analysis_backup_other` (`id`,`a`)  SELECT DISTINCT `u`.`id`,`u`.`a` FROM omni_mariadb_analysis_backup_other.t JOIN omni_mariadb_analysis_backup_other.u ON omni_mariadb_analysis_backup_other.t.id = omni_mariadb_analysis_backup_other.u.id
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_u_omni_mariadb_analysis_backup_other` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, u)'
< ok 0 0
> exec
| UPDATE omni_mariadb_analysis_backup_other.t JOIN omni_mariadb_analysis_backup_other.u ON omni_mariadb_analysis_backup_other.t.id = omni_mariadb_analysis_backup_other.u.id SET a = 7
< ok 1 0
> exec
| /*
| Original SQL:
| UPDATE omni_mariadb_analysis_backup_other.t JOIN omni_mariadb_analysis_backup_other.u ON omni_mariadb_analysis_backup_other.t.id = omni_mariadb_analysis_backup_other.u.id SET a = 7
| */
| INSERT INTO `omni_mariadb_analysis_backup_other`.`u` (`id`, `a`) SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`bak_u_omni_mariadb_analysis_backup_other` ON DUPLICATE KEY UPDATE `a` = VALUES(`a`)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
: string
| u
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_mariadb_analysis_backup_other`.`u` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
: string
| t
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| b
: bytes
|
> query
| SELECT `id`, `b` FROM `omni_mariadb_analysis_backup_other`.`t` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "b" "INT"
< row
: int64 1
: int64 1
> exec
| CREATE TABLE stamped (id INT PRIMARY KEY, v INT, ts TIMESTAMP NOT NULL DEFAULT '2000-01-01 00:00:00' ON UPDATE CURRENT_TIMESTAMP)
< ok 0 0
> exec
| INSERT INTO stamped VALUES (1, 1, '2000-01-01 00:00:00'), (2, 2, '2000-01-01 00:00:00')
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| stamped
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| v
: bytes
|
< row
: bytes
| ts
: bytes
| on update current_timestamp()
> query
| SELECT `id`, `v`, `ts` FROM `omni_testoldestreleasebackups`.`stamped` ORDER BY 1, 2, 3
< result
< column "id" "INT" "int32"
< column "v" "INT"
< column "ts" "TIMESTAMP" precision 0 scale 0
< row
: int64 1
: int64 1
: bytes
| 2000-01-01 00:00:00
< row
: int64 2
: int64 2
: bytes
| 2000-01-01 00:00:00
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_stamped_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`stamped`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_stamped_omni_testoldestreleasebackups` (`id`,`v`,`ts`)  SELECT `stamped`.`id`,`stamped`.`v`,`stamped`.`ts` FROM stamped WHERE id = 1
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_stamped_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, stamped)'
< ok 0 0
> exec
| UPDATE stamped SET v = 5 WHERE id = 1
< ok 1 0
> exec
| /*
| Original SQL:
| UPDATE stamped SET v = 5 WHERE id = 1
| */
| INSERT INTO `omni_testoldestreleasebackups`.`stamped` (`id`, `v`, `ts`) SELECT `id`, `v`, `ts` FROM `omni_testoldestreleasebackups`.`bak_stamped_omni_testoldestreleasebackups` ON DUPLICATE KEY UPDATE `v` = VALUES(`v`), `ts` = VALUES(`ts`)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| stamped
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| v
: bytes
|
< row
: bytes
| ts
: bytes
| on update current_timestamp()
> query
| SELECT `id`, `v`, `ts` FROM `omni_testoldestreleasebackups`.`stamped` ORDER BY 1, 2, 3
< result
< column "id" "INT" "int32"
< column "v" "INT"
< column "ts" "TIMESTAMP" precision 0 scale 0
< row
: int64 1
: int64 1
: bytes
| 2000-01-01 00:00:00
< row
: int64 2
: int64 2
: bytes
| 2000-01-01 00:00:00
> exec
| CREATE TABLE swapped_key (id INT PRIMARY KEY, u INT NOT NULL, UNIQUE KEY uk_u (u))
< ok 0 0
> exec
| INSERT INTO swapped_key VALUES (1, 10), (2, 20)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| swapped_key
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| u
: bytes
|
> query
| SELECT `id`, `u` FROM `omni_testoldestreleasebackups`.`swapped_key` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "u" "INT" "int32"
< row
: int64 1
: int64 10
< row
: int64 2
: int64 20
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_swapped_key_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`swapped_key`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_swapped_key_omni_testoldestreleasebackups` (`id`,`u`)  (SELECT `swapped_key`.`id`,`swapped_key`.`u` FROM swapped_key WHERE id = 1)
|   UNION DISTINCT
|   (SELECT `swapped_key`.`id`,`swapped_key`.`u` FROM swapped_key WHERE id = 1)
|   UNION DISTINCT
|   (SELECT `swapped_key`.`id`,`swapped_key`.`u` FROM swapped_key WHERE id = 2)
< ok 2 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_swapped_key_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, swapped_key)'
< ok 0 0
> exec
| UPDATE swapped_key SET u = 30 WHERE id = 1
< ok 1 0
> exec
|  UPDATE swapped_key SET u = 10 WHERE id = 2
< ok 1 0
> exec
|  UPDATE swapped_key SET u = 20 WHERE id = 1
< ok 1 0
> exec
| CREATE TABLE outer_keep (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE outer_gone (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| INSERT INTO outer_keep VALUES (1), (2)
< ok 2 0
> exec
| INSERT INTO outer_gone VALUES (1, 1)
< ok 1 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| outer_gone
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`outer_gone` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_gone
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| outer_gone
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_keep
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_gone
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_keep
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_outer_gone_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`outer_gone`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_outer_gone_omni_testoldestreleasebackups` (`id`,`a`)  SELECT DISTINCT `t`.`id`,`t`.`a` FROM outer_keep u LEFT JOIN outer_gone t ON t.id = u.id WHERE `t`.`id` IS NOT NULL
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_outer_gone_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, outer_gone)'
< ok 0 0
> exec
| DELETE t FROM outer_keep u LEFT JOIN outer_gone t ON t.id = u.id
< ok 1 0
> exec
| /*
| Original SQL:
| DELETE t FROM outer_keep u LEFT JOIN outer_gone t ON t.id = u.id
| */
| INSERT INTO `omni_testoldestreleasebackups`.`outer_gone` (`id`, `a`) SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`bak_outer_gone_omni_testoldestreleasebackups`
< ok 1 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| outer_gone
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`outer_gone` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
> exec
| CREATE TABLE single_key (id INT PRIMARY KEY, u INT NOT NULL, UNIQUE KEY uk_u (u))
< ok 0 0
> exec
| INSERT INTO single_key VALUES (1, 10), (2, 20)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| single_key
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| u
: bytes
|
> query
| SELECT `id`, `u` FROM `omni_testoldestreleasebackups`.`single_key` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "u" "INT" "int32"
< row
: int64 1
: int64 10
< row
: int64 2
: int64 20
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_gone
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| outer_gone
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_keep
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| single_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| single_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_gone
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_keep
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_single_key_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`single_key`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_single_key_omni_testoldestreleasebackups` (`id`,`u`)  SELECT `single_key`.`id`,`single_key`.`u` FROM single_key WHERE id = 1
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_single_key_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, single_key)'
< ok 0 0
> exec
| UPDATE single_key SET u = 30 WHERE id = 1
< ok 1 0
> exec
| /*
| Original SQL:
| UPDATE single_key SET u = 30 WHERE id = 1
| */
| INSERT INTO `omni_testoldestreleasebackups`.`single_key` (`id`, `u`) SELECT `id`, `u` FROM `omni_testoldestreleasebackups`.`bak_single_key_omni_testoldestreleasebackups` ON DUPLICATE KEY UPDATE `u` = VALUES(`u`)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| single_key
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| u
: bytes
|
> query
| SELECT `id`, `u` FROM `omni_testoldestreleasebackups`.`single_key` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "u" "INT" "int32"
< row
: int64 1
: int64 10
< row
: int64 2
: int64 20
> exec
| CREATE TABLE comments (id INT PRIMARY KEY, note VARCHAR(10))
< ok 0 0
> exec
| INSERT INTO comments VALUES (1, '*/'), (2, 'x')
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| comments
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| note
: bytes
|
> query
| SELECT `id`, `note` FROM `omni_testoldestreleasebackups`.`comments` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "note" "VARCHAR"
< row
: int64 1
: bytes
| */
< row
: int64 2
: bytes
| x
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| comments
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| comments
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_gone
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| outer_gone
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_keep
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| single_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| single_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| comments
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_gone
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_keep
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_comments_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`comments`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_comments_omni_testoldestreleasebackups` (`id`,`note`)  SELECT `comments`.`id`,`comments`.`note` FROM comments WHERE note = '*/'
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_comments_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, comments)'
< ok 0 0
> exec
| DELETE /* note */ FROM comments WHERE note = '*/'
< ok 1 0
> exec
| /*
| Original SQL:
| DELETE /* note * / FROM comments WHERE note = '* /'
| */
| INSERT INTO `omni_testoldestreleasebackups`.`comments` (`id`, `note`) SELECT `id`, `note` FROM `omni_testoldestreleasebackups`.`bak_comments_omni_testoldestreleasebackups`
< ok 1 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| comments
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| note
: bytes
|
> query
| SELECT `id`, `note` FROM `omni_testoldestreleasebackups`.`comments` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "note" "VARCHAR"
< row
: int64 1
: bytes
| */
< row
: int64 2
: bytes
| x
> exec
| CREATE TABLE returning_rows (id INT PRIMARY KEY, a INT)
< ok 0 0
> exec
| INSERT INTO returning_rows VALUES (1, 1), (2, 2)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| returning_rows
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`returning_rows` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| comments
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| comments
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_gone
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| outer_gone
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_keep
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| single_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| single_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| comments
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_gone
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_keep
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| returning_rows
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_returning_rows_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`returning_rows`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_returning_rows_omni_testoldestreleasebackups` (`id`,`a`)  SELECT `returning_rows`.`id`,`returning_rows`.`a` FROM returning_rows WHERE id = 1
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_returning_rows_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, returning_rows)'
< ok 0 0
> exec
| DELETE FROM returning_rows WHERE id = 1 RETURNING id
< ok 0 0
> exec
| /*
| Original SQL:
| DELETE FROM returning_rows WHERE id = 1 RETURNING id
| */
| INSERT INTO `omni_testoldestreleasebackups`.`returning_rows` (`id`, `a`) SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`bak_returning_rows_omni_testoldestreleasebackups`
< ok 1 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| returning_rows
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
> query
| SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`returning_rows` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "a" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> exec
| CREATE TABLE generated_key (id INT, a INT, g INT AS (a + 1), UNIQUE KEY uk_g (g))
< ok 0 0
> exec
| INSERT INTO generated_key (id, a) VALUES (1, 1), (2, 2)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| generated_key
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| g
: bytes
| VIRTUAL GENERATED
> query
| SELECT `id`, `a`, `g` FROM `omni_testoldestreleasebackups`.`generated_key` ORDER BY 1, 2, 3
< result
< column "id" "INT"
< column "a" "INT"
< column "g" "INT"
< row
: int64 1
: int64 1
: int64 2
< row
: int64 2
: int64 2
: int64 3
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| comments
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| comments
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_gone
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| outer_gone
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_keep
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| single_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| single_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| comments
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| generated_key
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_gone
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_keep
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| returning_rows
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_generated_key_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`generated_key`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_generated_key_omni_testoldestreleasebackups` (`id`,`a`)  SELECT `generated_key`.`id`,`generated_key`.`a` FROM generated_key WHERE id = 1
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_generated_key_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, generated_key)'
< ok 0 0
> exec
| UPDATE generated_key SET a = a + 10 WHERE id = 1
< ok 1 0
> exec
| CREATE TABLE nullable_key (u INT NULL, v INT, UNIQUE KEY uk_u (u))
< ok 0 0
> exec
| INSERT INTO nullable_key VALUES (NULL, 1), (2, 2)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| nullable_key
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| u
: bytes
|
< row
: bytes
| v
: bytes
|
> query
| SELECT `u`, `v` FROM `omni_testoldestreleasebackups`.`nullable_key` ORDER BY 1, 2
< result
< column "u" "INT"
< column "v" "INT"
< row
: null
: int64 1
< row
: int64 2
: int64 2
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| comments
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| comments
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| nullable_key
: bytes
| u
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| nullable_key
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_gone
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| outer_gone
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_keep
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| single_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| single_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| comments
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| generated_key
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| nullable_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_gone
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_keep
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| returning_rows
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_nullable_key_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`nullable_key`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_nullable_key_omni_testoldestreleasebackups` (`u`,`v`)  SELECT `nullable_key`.`u`,`nullable_key`.`v` FROM nullable_key WHERE u IS NULL
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_nullable_key_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, nullable_key)'
< ok 0 0
> exec
| UPDATE nullable_key SET v = 3 WHERE u IS NULL
< ok 1 0
> exec
| CREATE TABLE generated_default (id INT PRIMARY KEY, a INT, g INT AS (a + 1))
< ok 0 0
> exec
| INSERT INTO generated_default (id, a) VALUES (1, 1), (2, 2)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| generated_default
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| g
: bytes
| VIRTUAL GENERATED
> query
| SELECT `id`, `a`, `g` FROM `omni_testoldestreleasebackups`.`generated_default` ORDER BY 1, 2, 3
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "g" "INT"
< row
: int64 1
: int64 1
: int64 2
< row
: int64 2
: int64 2
: int64 3
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| comments
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| comments
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_default
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| generated_default
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_default
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| generated_key
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| nullable_key
: bytes
| u
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| nullable_key
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_gone
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| outer_gone
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_keep
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| single_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| single_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| comments
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| generated_default
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| generated_key
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| nullable_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_gone
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_keep
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| returning_rows
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_generated_default_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`generated_default`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_generated_default_omni_testoldestreleasebackups` (`id`,`a`)  SELECT `generated_default`.`id`,`generated_default`.`a` FROM generated_default WHERE id = 1
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_generated_default_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, generated_default)'
< ok 0 0
> exec
| UPDATE generated_default SET generated_default.a = 5, generated_default.g = DEFAULT WHERE id = 1
< ok 1 0
> exec
| /*
| Original SQL:
| UPDATE generated_default SET generated_default.a = 5, generated_default.g = DEFAULT WHERE id = 1
| */
| INSERT INTO `omni_testoldestreleasebackups`.`generated_default` (`id`, `a`) SELECT `id`, `a` FROM `omni_testoldestreleasebackups`.`bak_generated_default_omni_testoldestreleasebackups` ON DUPLICATE KEY UPDATE `a` = VALUES(`a`)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| generated_default
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| g
: bytes
| VIRTUAL GENERATED
> query
| SELECT `id`, `a`, `g` FROM `omni_testoldestreleasebackups`.`generated_default` ORDER BY 1, 2, 3
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "g" "INT"
< row
: int64 1
: int64 1
: int64 2
< row
: int64 2
: int64 2
: int64 3
> exec
| CREATE TABLE chained_key (id INT PRIMARY KEY, a INT, g1 INT AS (a + 1), g2 INT AS (g1 + 1), UNIQUE KEY uk_g2 (g2))
< ok 0 0
> exec
| INSERT INTO chained_key (id, a) VALUES (1, 10), (2, 20)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| chained_key
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| g1
: bytes
| VIRTUAL GENERATED
< row
: bytes
| g2
: bytes
| VIRTUAL GENERATED
> query
| SELECT `id`, `a`, `g1`, `g2` FROM `omni_testoldestreleasebackups`.`chained_key` ORDER BY 1, 2, 3, 4
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "g1" "INT"
< column "g2" "INT"
< row
: int64 1
: int64 10
: int64 11
: int64 12
< row
: int64 2
: int64 20
: int64 21
: int64 22
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| chained_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| chained_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| chained_key
: bytes
| g1
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| chained_key
: bytes
| g2
: bytes
| `g1` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| comments
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| comments
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_default
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| generated_default
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_default
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| generated_key
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| nullable_key
: bytes
| u
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| nullable_key
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_gone
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| outer_gone
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_keep
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| single_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| single_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| chained_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| chained_key
: bytes
| uk_g2
: int64 0
: bytes
| g2
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| comments
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| generated_default
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| generated_key
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| nullable_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_gone
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_keep
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| returning_rows
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_chained_key_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`chained_key`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_chained_key_omni_testoldestreleasebackups` (`id`,`a`)  (SELECT `chained_key`.`id`,`chained_key`.`a` FROM chained_key WHERE id = 1)
|   UNION DISTINCT
|   (SELECT `chained_key`.`id`,`chained_key`.`a` FROM chained_key WHERE id = 1)
|   UNION DISTINCT
|   (SELECT `chained_key`.`id`,`chained_key`.`a` FROM chained_key WHERE id = 2)
< ok 2 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_chained_key_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, chained_key)'
< ok 0 0
> exec
| UPDATE chained_key SET a = 30 WHERE id = 1
< ok 1 0
> exec
|  UPDATE chained_key SET a = 10 WHERE id = 2
< ok 1 0
> exec
|  UPDATE chained_key SET a = 20 WHERE id = 1
< ok 1 0
> exec
| CREATE TABLE summed_key (id INT PRIMARY KEY, a INT, b INT, g INT AS (a + b) STORED, UNIQUE KEY uk_g (g))
< ok 0 0
> exec
| INSERT INTO summed_key (id, a, b) VALUES (1, 10, 1), (2, 20, 11)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| summed_key
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| a
: bytes
|
< row
: bytes
| b
: bytes
|
< row
: bytes
| g
: bytes
| STORED GENERATED
> query
| SELECT `id`, `a`, `b`, `g` FROM `omni_testoldestreleasebackups`.`summed_key` ORDER BY 1, 2, 3, 4
< result
< column "id" "INT" "int32"
< column "a" "INT"
< column "b" "INT"
< column "g" "INT"
< row
: int64 1
: int64 10
: int64 1
: int64 11
< row
: int64 2
: int64 20
: int64 11
: int64 31
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| g1
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| g2
: bytes
| `g1` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| chained_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| chained_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| chained_key
: bytes
| g1
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| chained_key
: bytes
| g2
: bytes
| `g1` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| comments
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| comments
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_default
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| generated_default
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_default
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| generated_key
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| nullable_key
: bytes
| u
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| nullable_key
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_gone
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| outer_gone
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_keep
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| single_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| single_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| summed_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| summed_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| summed_key
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| summed_key
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| uk_g2
: int64 0
: bytes
| g2
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| chained_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| chained_key
: bytes
| uk_g2
: int64 0
: bytes
| g2
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| comments
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| generated_default
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| generated_key
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| nullable_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_gone
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_keep
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| returning_rows
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| summed_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| summed_key
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_summed_key_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`summed_key`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_summed_key_omni_testoldestreleasebackups` (`id`,`a`,`b`)  SELECT `summed_key`.`id`,`summed_key`.`a`,`summed_key`.`b` FROM summed_key ORDER BY id
< ok 2 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_summed_key_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, summed_key)'
< ok 0 0
> exec
| UPDATE summed_key SET a = 0 ORDER BY id
< ok 2 0
> exec
| CREATE DATABASE IF NOT EXISTS omni_mariadb_analysis_backup_other
< ok 0 0
> exec
| CREATE TABLE xdb_twin (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE omni_mariadb_analysis_backup_other.xdb_twin (id INT PRIMARY KEY)
< ok 0 0
> exec
| CREATE TABLE omni_mariadb_analysis_backup_other.xdb_twin_child (id INT PRIMARY KEY, twin_id INT, CONSTRAINT fk_xdb_twin_child FOREIGN KEY (twin_id) REFERENCES omni_mariadb_analysis_backup_other.xdb_twin (id) ON DELETE CASCADE)
< ok 0 0
> exec
| INSERT INTO xdb_twin VALUES (1), (2)
< ok 2 0
> exec
| INSERT INTO omni_mariadb_analysis_backup_other.xdb_twin VALUES (1), (2)
< ok 2 0
> exec
| INSERT INTO omni_mariadb_analysis_backup_other.xdb_twin_child VALUES (1, 1), (2, 2)
< ok 2 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| xdb_twin
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
> query
| SELECT `id` FROM `omni_testoldestreleasebackups`.`xdb_twin` ORDER BY 1
< result
< column "id" "INT" "int32"
< row
: int64 1
< row
: int64 2
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
: string
| xdb_twin
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
> query
| SELECT `id` FROM `omni_mariadb_analysis_backup_other`.`xdb_twin` ORDER BY 1
< result
< column "id" "INT" "int32"
< row
: int64 1
< row
: int64 2
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
: string
| xdb_twin_child
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| twin_id
: bytes
|
> query
| SELECT `id`, `twin_id` FROM `omni_mariadb_analysis_backup_other`.`xdb_twin_child` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "twin_id" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| back`tick
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| c`ol
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| g1
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| g2
: bytes
| `g1` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_keyless_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| bak_summed_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_summed_key_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_summed_key_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_summed_key_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| chained_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| chained_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| chained_key
: bytes
| g1
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| chained_key
: bytes
| g2
: bytes
| `g1` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| children
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| children
: bytes
| parent
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| comments
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| comments
: bytes
| note
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_default
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| generated_default
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_default
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| generated_key
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| generated_key
: bytes
| g
: bytes
| `a` + 1
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| invisible
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| invisible
: bytes
| secret
: bytes
|
: bytes
| YES
: bytes
| INVISIBLE
< row
: bytes
| keyless_rows
: bytes
| id
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| keyless_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| limits
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| limits
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| VIRTUAL GENERATED
< row
: bytes
| nullable_key
: bytes
| u
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| nullable_key
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| one_to_many
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| one_to_many
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_gone
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| outer_gone
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| outer_keep
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| parens
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| paren_peers
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| returning_rows
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| self_join
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| self_join
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| single_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| single_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| stamped
: bytes
| v
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| stamped
: bytes
| ts
: bytes
|
: bytes
| NO
: bytes
| on update current_timestamp()
< row
: bytes
| summed_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| summed_key
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| summed_key
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| summed_key
: bytes
| g
: bytes
| `a` + `b`
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| swapped_key
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| swapped_key
: bytes
| u
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| updates
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| updates
: bytes
| g
: bytes
| `a` * 2
: bytes
| YES
: bytes
| STORED GENERATED
< row
: bytes
| xdb_twin
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| back`tick
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_back`tick_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_chained_key_omni_testoldestreleasebackups
: bytes
| uk_g2
: int64 0
: bytes
| g2
< row
: bytes
| bak_comments_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_generated_default_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_generated_key_omni_testoldestreleasebackups
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| bak_invisible_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_limits_omni_testoldestreleasebackups
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| bak_nullable_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_one_to_many_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_outer_gone_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_parens_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_returning_rows_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_self_join_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_single_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_stamped_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_summed_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_summed_key_omni_testoldestreleasebackups
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_swapped_key_omni_testoldestreleasebackups
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| bak_updates_omni_testoldestreleasebackups
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| bak_u_omni_mariadb_analysis_backup_other
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| chained_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| chained_key
: bytes
| uk_g2
: int64 0
: bytes
| g2
< row
: bytes
| children
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| comments
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| generated_default
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| generated_key
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| invisible
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| limits
: bytes
| uk_b
: int64 0
: bytes
| b
< row
: bytes
| nullable_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| one_to_many
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_gone
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| outer_keep
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| parens
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| paren_peers
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| returning_rows
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| self_join
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| single_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| stamped
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| summed_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| summed_key
: bytes
| uk_g
: int64 0
: bytes
| g
< row
: bytes
| swapped_key
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| swapped_key
: bytes
| uk_u
: int64 0
: bytes
| u
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| updates
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| xdb_twin
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_testoldestreleasebackups
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> query
| SELECT TABLE_NAME, COLUMN_NAME, IFNULL(GENERATION_EXPRESSION, ''), IS_NULLABLE, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "IFNULL(GENERATION_EXPRESSION, '')" "LONGTEXT" "string"
< column "IS_NULLABLE" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| t
: bytes
| b
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| u
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| u
: bytes
| a
: bytes
|
: bytes
| YES
: bytes
|
< row
: bytes
| xdb_twin
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| xdb_twin_child
: bytes
| id
: bytes
|
: bytes
| NO
: bytes
|
< row
: bytes
| xdb_twin_child
: bytes
| twin_id
: bytes
|
: bytes
| YES
: bytes
|
> query
| SELECT TABLE_NAME, INDEX_NAME, NON_UNIQUE, COLUMN_NAME FROM information_schema.STATISTICS WHERE TABLE_SCHEMA = ? ORDER BY TABLE_NAME, INDEX_NAME, SEQ_IN_INDEX
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "INDEX_NAME" "VARCHAR" "string"
< column "NON_UNIQUE" "BIGINT" "int64"
< column "COLUMN_NAME" "VARCHAR" "string"
< row
: bytes
| t
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| u
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| xdb_twin
: bytes
| PRIMARY
: int64 0
: bytes
| id
< row
: bytes
| xdb_twin_child
: bytes
| fk_xdb_twin_child
: int64 1
: bytes
| twin_id
< row
: bytes
| xdb_twin_child
: bytes
| PRIMARY
: int64 0
: bytes
| id
> query
| SELECT k.TABLE_NAME, k.CONSTRAINT_NAME, k.COLUMN_NAME, k.REFERENCED_TABLE_SCHEMA, k.REFERENCED_TABLE_NAME, k.REFERENCED_COLUMN_NAME, r.UPDATE_RULE, r.DELETE_RULE FROM information_schema.KEY_COLUMN_USAGE k JOIN information_schema.REFERENTIAL_CONSTRAINTS r ON r.CONSTRAINT_SCHEMA = k.CONSTRAINT_SCHEMA AND r.CONSTRAINT_NAME = k.CONSTRAINT_NAME WHERE k.TABLE_SCHEMA = ? AND k.REFERENCED_TABLE_NAME IS NOT NULL ORDER BY k.TABLE_NAME, k.CONSTRAINT_NAME, k.ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
< result
< column "TABLE_NAME" "VARCHAR" "string"
< column "CONSTRAINT_NAME" "VARCHAR" "string"
< column "COLUMN_NAME" "VARCHAR" "string"
< column "REFERENCED_TABLE_SCHEMA" "VARCHAR"
< column "REFERENCED_TABLE_NAME" "VARCHAR"
< column "REFERENCED_COLUMN_NAME" "VARCHAR"
< column "UPDATE_RULE" "VARCHAR" "string"
< column "DELETE_RULE" "VARCHAR" "string"
< row
: bytes
| xdb_twin_child
: bytes
| fk_xdb_twin_child
: bytes
| twin_id
: bytes
| omni_mariadb_analysis_backup_other
: bytes
| xdb_twin
: bytes
| id
: bytes
| RESTRICT
: bytes
| CASCADE
> query
| SELECT EVENT_OBJECT_TABLE, TRIGGER_NAME, EVENT_MANIPULATION, ACTION_TIMING FROM information_schema.TRIGGERS WHERE EVENT_OBJECT_SCHEMA = ? ORDER BY EVENT_OBJECT_TABLE, TRIGGER_NAME
: string
| omni_mariadb_analysis_backup_other
< result
< column "EVENT_OBJECT_TABLE" "VARCHAR" "string"
< column "TRIGGER_NAME" "VARCHAR" "string"
< column "EVENT_MANIPULATION" "VARCHAR" "string"
< column "ACTION_TIMING" "VARCHAR" "string"
> exec
| CREATE TABLE `omni_testoldestreleasebackups`.`bak_xdb_twin_omni_testoldestreleasebackups` LIKE `omni_testoldestreleasebackups`.`xdb_twin`
< ok 0 0
> exec
|
| INSERT INTO `omni_testoldestreleasebackups`.`bak_xdb_twin_omni_testoldestreleasebackups` (`id`)  SELECT `xdb_twin`.`id` FROM xdb_twin WHERE id = 1
< ok 1 0
> exec
| ALTER TABLE `omni_testoldestreleasebackups`.`bak_xdb_twin_omni_testoldestreleasebackups` COMMENT = 'oldest, source table (omni_testoldestreleasebackups, xdb_twin)'
< ok 0 0
> exec
| DELETE FROM xdb_twin WHERE id = 1
< ok 1 0
> exec
| /*
| Original SQL:
| DELETE FROM xdb_twin WHERE id = 1
| */
| INSERT INTO `omni_testoldestreleasebackups`.`xdb_twin` (`id`) SELECT `id` FROM `omni_testoldestreleasebackups`.`bak_xdb_twin_omni_testoldestreleasebackups`
< ok 1 0
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_testoldestreleasebackups
: string
| xdb_twin
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
> query
| SELECT `id` FROM `omni_testoldestreleasebackups`.`xdb_twin` ORDER BY 1
< result
< column "id" "INT" "int32"
< row
: int64 1
< row
: int64 2
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
: string
| xdb_twin
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
> query
| SELECT `id` FROM `omni_mariadb_analysis_backup_other`.`xdb_twin` ORDER BY 1
< result
< column "id" "INT" "int32"
< row
: int64 1
< row
: int64 2
> query
| SELECT COLUMN_NAME, EXTRA FROM information_schema.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ? ORDER BY ORDINAL_POSITION
: string
| omni_mariadb_analysis_backup_other
: string
| xdb_twin_child
< result
< column "COLUMN_NAME" "VARCHAR" "string"
< column "EXTRA" "VARCHAR" "string"
< row
: bytes
| id
: bytes
|
< row
: bytes
| twin_id
: bytes
|
> query
| SELECT `id`, `twin_id` FROM `omni_mariadb_analysis_backup_other`.`xdb_twin_child` ORDER BY 1, 2
< result
< column "id" "INT" "int32"
< column "twin_id" "INT"
< row
: int64 1
: int64 1
< row
: int64 2
: int64 2
