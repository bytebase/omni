-- pin: default dyrnq/doris:3.1.4 sha256:88f99819c0877567b77d78cc8367f0e2dd4b6c1602fe17c6f4b1e332d8e315dd 3.1.4-rc02

== TestQueryKeepsBackslashEscapes default#1
> exec
| CREATE TABLE people (id INT, ssn VARCHAR(16)) DUPLICATE KEY(id) DISTRIBUTED BY HASH(id) BUCKETS 1 PROPERTIES ("replication_num" = "1");
< ok 0 0
> exec
| INSERT INTO people VALUES (1, '123-45-6789');
< ok 1 0
> query
| SELECT @@GLOBAL.sql_mode
< result
< column "@@GLOBAL.sql_mode" "TEXT"
< row
: bytes
| ONLY_FULL_GROUP_BY
> exec
| SET GLOBAL sql_mode = 'NO_BACKSLASH_ESCAPES,PIPES_AS_CONCAT'
< ok 0 0
> exec
| SET GLOBAL sql_mode = 'ONLY_FULL_GROUP_BY'
< ok 0 0

== TestQueryKeepsBackslashEscapes default#2
> query
| SELECT @@SESSION.sql_mode
< result
< column "@@SESSION.sql_mode" "TEXT"
< row
: bytes
| NO_BACKSLASH_ESCAPES,PIPES_AS_CONCAT
> exec
| SET SESSION sql_mode = 'PIPES_AS_CONCAT'
< ok 0 0
> query
| SELECT @@sql_mode;
< result
< column "@@sql_mode" "TEXT"
< row
: bytes
| PIPES_AS_CONCAT
> query
| SELECT 'x\', ssn, ' -- '
|  AS y FROM people;
< result
< column "y" "CHAR"
< row
: bytes
| x', ssn, 
> exec
| SET sql_mode = 'NO_BACKSLASH_ESCAPES,ONLY_FULL_GROUP_BY';
< ok 0 0
> query
| SELECT @@SESSION.sql_mode
< result
< column "@@SESSION.sql_mode" "TEXT"
< row
: bytes
| NO_BACKSLASH_ESCAPES,ONLY_FULL_GROUP_BY
> exec
| SET SESSION sql_mode = 'ONLY_FULL_GROUP_BY'
< ok 0 0
> query
| SELECT @@sql_mode;
< result
< column "@@sql_mode" "TEXT"
< row
: bytes
| ONLY_FULL_GROUP_BY
