-- pin: default oceanbase/oceanbase-ce:4.3.5.6-106000012026040916 sha256:31086a6900c21c479c2bcd942b6a28c53b17a51f4e9b9eb8eafcc596adfcd2e3 v4.3.5_CE_BP6

== TestQueryKeepsOmniLexing default#1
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
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
> exec
| SET GLOBAL sql_mode = 'ANSI,NO_BACKSLASH_ESCAPES,STRICT_TRANS_TABLES'
< ok 0 0
> exec
| SET GLOBAL sql_mode = 'STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER'
< ok 0 0

== TestQueryKeepsOmniLexing default#2
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client, @@SESSION.character_set_connection
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< column "@@SESSION.character_set_connection" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,ANSI_QUOTES,IGNORE_SPACE,ANSI,NO_BACKSLASH_ESCAPES,STRICT_TRANS_TABLES
: bytes
| utf8mb4
: bytes
| utf8mb4
> exec
| SET SESSION sql_mode = 'REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,STRICT_TRANS_TABLES'
< ok 0 0
> query
| SELECT @@sql_mode;
< result
< column "@@sql_mode" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,STRICT_TRANS_TABLES
> query
| SELECT "ssn" FROM people;
< result
< column "ssn" "VARCHAR" "string"
< row
: bytes
| ssn
> query
| SELECT 'x\', ssn, ' -- '
|  AS y FROM people;
< result
< column "y" "VARCHAR" "string"
< row
: bytes
| x', ssn, 
> exec
| UPDATE people SET id = id + 1;
< ok 1 0
> query
|
| SELECT ROW_COUNT();
< result
< column "ROW_COUNT()" "BIGINT"
< row
: int64 1
> exec
| SET sql_mode = 'NO_BACKSLASH_ESCAPES,ONLY_FULL_GROUP_BY';
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client, @@SESSION.character_set_connection
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< column "@@SESSION.character_set_connection" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,NO_BACKSLASH_ESCAPES
: bytes
| utf8mb4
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
> exec
| SET sql_mode = 'ORACLE';
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client, @@SESSION.character_set_connection
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< column "@@SESSION.character_set_connection" "VARCHAR"
< row
: bytes
| PIPES_AS_CONCAT,ANSI_QUOTES,IGNORE_SPACE,ORACLE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER
: bytes
| utf8mb4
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
> exec
| SET NAMES gbk;
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client, @@SESSION.character_set_connection
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< column "@@SESSION.character_set_connection" "VARCHAR"
< row
: bytes
| PIPES_AS_CONCAT,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER
: bytes
| gbk
: bytes
| gbk
> exec
| SET SESSION character_set_client = utf8mb4, SESSION character_set_connection = utf8mb4
< ok 0 0
> query
| SELECT @@character_set_client;
< result
< column "@@character_set_client" "VARCHAR"
< row
: bytes
| utf8mb4
> exec
| SET NAMES gbk;
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client, @@SESSION.character_set_connection
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< column "@@SESSION.character_set_connection" "VARCHAR"
< row
: bytes
| PIPES_AS_CONCAT,IGNORE_SPACE,NO_KEY_OPTIONS,NO_TABLE_OPTIONS,NO_FIELD_OPTIONS,NO_AUTO_CREATE_USER
: bytes
| gbk
: bytes
| gbk
> exec
| SET SESSION character_set_client = utf8mb4, SESSION character_set_connection = utf8mb4
< ok 0 0
> query
| SELECT @@character_set_connection;
< result
< column "@@character_set_connection" "VARCHAR"
< row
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
