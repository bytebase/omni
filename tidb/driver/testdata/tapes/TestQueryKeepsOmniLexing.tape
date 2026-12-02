-- pin: default pingcap/tidb:v8.5.5 sha256:f2178ff6cd26f190c64a92cf867148ec6ee6fa31e214cc402bfbbb6bf5f70f26 v8.5.5

== TestQueryKeepsOmniLexing default#1
> exec
| USE `omni_qe_sql_mode`
< ok 0 0
> exec
| CREATE TABLE people (id INT, ssn VARCHAR(16));
< ok 0 0
> exec
| INSERT INTO people VALUES (1, '123-45-6789');
< ok 1 0
> query
| SELECT @@GLOBAL.sql_mode
< result
< column "@@GLOBAL.sql_mode" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
> exec
| SET GLOBAL sql_mode = 'ANSI,NO_BACKSLASH_ESCAPES,STRICT_TRANS_TABLES'
< ok 0 0
> exec
| SET GLOBAL sql_mode = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION'
< ok 0 0

== TestQueryKeepsOmniLexing default#2
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,ANSI_QUOTES,IGNORE_SPACE,ONLY_FULL_GROUP_BY,ANSI,NO_BACKSLASH_ESCAPES,STRICT_TRANS_TABLES
: bytes
| utf8mb4
> exec
| SET SESSION sql_mode = 'REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES'
< ok 0 0
> query
| SELECT @@sql_mode;
< result
< column "@@sql_mode" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES
: bytes
| utf8mb4
> query
| SELECT "ssn" FROM people;
< result
< column "ssn" "VARCHAR" "string"
< row
: bytes
| ssn
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES
: bytes
| utf8mb4
> query
| SELECT 'x\', ssn, ' -- '
|  AS y FROM people;
< result
< column "y" "VARCHAR" "string"
< row
: bytes
| x', ssn, 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES
: bytes
| utf8mb4
> query
| SELECT /*+ SET_VAR(sql_mode='ANSI_QUOTES') */ 1;
< result
< column "1" "BIGINT" "int64"
< row
: int64 1
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES
: bytes
| utf8mb4
> query
|
| SELECT "ssn" FROM people;
< result
< column "ssn" "VARCHAR" "string"
< row
: bytes
| ssn
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES
: bytes
| utf8mb4
> exec
| CREATE SESSION BINDING FOR SELECT * FROM people WHERE id = 1 USING SELECT /*+ SET_VAR(sql_mode='NO_BACKSLASH_ESCAPES') */ * FROM people WHERE id = 1;
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES
: bytes
| utf8mb4
> query
|
| SELECT * FROM people WHERE id = 1;
< result
< column "id" "INT"
< column "ssn" "VARCHAR"
< row
: int64 1
: bytes
| 123-45-6789
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES
: bytes
| utf8mb4
> query
|
| SELECT 'x\', ssn, ' -- '
|  AS y FROM people;
< result
< column "y" "VARCHAR" "string"
< row
: bytes
| x', ssn, 
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES
: bytes
| utf8mb4
> exec
| SET sql_mode = 'NO_BACKSLASH_ESCAPES,ONLY_FULL_GROUP_BY';
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| NO_BACKSLASH_ESCAPES,ONLY_FULL_GROUP_BY
: bytes
| utf8mb4
> exec
| SET SESSION sql_mode = 'ONLY_FULL_GROUP_BY'
< ok 0 0
> query
| SELECT @@sql_mode;
< result
< column "@@sql_mode" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY
: bytes
| utf8mb4
> exec
| SET sql_mode = 'ORACLE';
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| PIPES_AS_CONCAT,ANSI_QUOTES,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER,ORACLE
: bytes
| utf8mb4
> exec
| SET SESSION sql_mode = 'PIPES_AS_CONCAT,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER'
< ok 0 0
> query
| SELECT @@sql_mode;
< result
< column "@@sql_mode" "VARCHAR"
< row
: bytes
| PIPES_AS_CONCAT,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| PIPES_AS_CONCAT,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
> exec
| SET NAMES gbk;
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| PIPES_AS_CONCAT,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER
: bytes
| gbk
> exec
| SET SESSION character_set_client = utf8mb4
< ok 0 0
> query
| SELECT @@character_set_client;
< result
< column "@@character_set_client" "VARCHAR"
< row
: bytes
| utf8mb4
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| PIPES_AS_CONCAT,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
> query
| SELECT '中\', ssn, ' -- '
|  AS y FROM people;
< result
< column "y" "VARCHAR" "string"
< row
: bytes
|q "\xd6\xd0', ssn, "
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| PIPES_AS_CONCAT,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
