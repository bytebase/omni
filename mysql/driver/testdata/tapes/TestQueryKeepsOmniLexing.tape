-- pin: lctn1 mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46
-- pin: mysql84 mysql:8.4.13 sha256:a81d043930e51745522bd5c430961cf8286f0a23f0a9a2a6e0108f7ea71b0902 mysql-8.4.13

== TestQueryKeepsOmniLexing/lctn1 lctn1#1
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
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
> exec
| SET GLOBAL sql_mode = 'ANSI,NO_BACKSLASH_ESCAPES,STRICT_TRANS_TABLES'
< ok 0 0
> exec
| SET GLOBAL sql_mode = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION'
< ok 0 0

== TestQueryKeepsOmniLexing/lctn1 lctn1#2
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
< column "ROW_COUNT()" "BIGINT" "int64"
< row
: int64 1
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
| ONLY_FULL_GROUP_BY,NO_BACKSLASH_ESCAPES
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
| SET sql_mode = 'ANSI';
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,ANSI_QUOTES,IGNORE_SPACE,ONLY_FULL_GROUP_BY,ANSI
: bytes
| utf8mb4
> exec
| SET SESSION sql_mode = 'REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY'
< ok 0 0
> query
| SELECT @@sql_mode;
< result
< column "@@sql_mode" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY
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
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY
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
| SELECT '中\', ssn, ' -- '
|  AS y FROM people;
< result
< column "y" "VARCHAR" "string"
< row
: bytes
|q "\xd6\xd0', ssn, "

== TestQueryKeepsOmniLexing/mysql84 mysql84#1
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
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION
> exec
| SET GLOBAL sql_mode = 'ANSI,NO_BACKSLASH_ESCAPES,STRICT_TRANS_TABLES'
< ok 0 0
> exec
| SET GLOBAL sql_mode = 'ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_ENGINE_SUBSTITUTION'
< ok 0 0

== TestQueryKeepsOmniLexing/mysql84 mysql84#2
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
< column "ROW_COUNT()" "BIGINT" "int64"
< row
: int64 1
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
| ONLY_FULL_GROUP_BY,NO_BACKSLASH_ESCAPES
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
| SET sql_mode = 'ANSI';
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,ANSI_QUOTES,IGNORE_SPACE,ONLY_FULL_GROUP_BY,ANSI
: bytes
| utf8mb4
> exec
| SET SESSION sql_mode = 'REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY'
< ok 0 0
> query
| SELECT @@sql_mode;
< result
< column "@@sql_mode" "VARCHAR"
< row
: bytes
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY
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
| REAL_AS_FLOAT,PIPES_AS_CONCAT,IGNORE_SPACE,ONLY_FULL_GROUP_BY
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
| SELECT '中\', ssn, ' -- '
|  AS y FROM people;
< result
< column "y" "VARCHAR" "string"
< row
: bytes
|q "\xd6\xd0', ssn, "
