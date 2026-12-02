-- pin: default pingcap/tidb:v8.5.5 sha256:f2178ff6cd26f190c64a92cf867148ec6ee6fa31e214cc402bfbbb6bf5f70f26 v8.5.5

== TestQueryTemporalKinds/default-loc default#1
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> exec
| DROP TABLE IF EXISTS qtimes;
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> exec
|
| CREATE TABLE qtimes (
|   id BIGINT PRIMARY KEY,
|   ts TIMESTAMP(6) NULL,
|   dt DATETIME(6) NULL,
|   dt0 DATETIME NULL,
|   d DATE NULL
| );
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> exec
|
| INSERT INTO qtimes VALUES
|   (1, '2026-03-04 05:06:07.123456', '2026-03-04 05:06:07.123456', '2026-03-04 05:06:07', '2026-03-04'),
|   (2, NULL, NULL, NULL, NULL);
< ok 2 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT * FROM qtimes ORDER BY id;
< result
< column "id" "BIGINT" "int64"
< column "ts" "TIMESTAMP" precision 6 scale 6
< column "dt" "DATETIME" precision 6 scale 6
< column "dt0" "DATETIME" precision 0 scale 0
< column "d" "DATE"
< row
: int64 1
: time 2026-03-04T05:06:07.123456Z
: time 2026-03-04T05:06:07.123456Z
: time 2026-03-04T05:06:07Z
: time 2026-03-04T00:00:00Z
< row
: int64 2
: null
: null
: null
: null
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4

== TestQueryTemporalKinds/loc-plus8 default#1
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> exec
| DROP TABLE IF EXISTS qtimes;
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> exec
|
| CREATE TABLE qtimes (
|   id BIGINT PRIMARY KEY,
|   ts TIMESTAMP(6) NULL,
|   dt DATETIME(6) NULL,
|   dt0 DATETIME NULL,
|   d DATE NULL
| );
< ok 0 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> exec
|
| INSERT INTO qtimes VALUES
|   (1, '2026-03-04 05:06:07.123456', '2026-03-04 05:06:07.123456', '2026-03-04 05:06:07', '2026-03-04'),
|   (2, NULL, NULL, NULL, NULL);
< ok 2 0
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
> query
| SELECT * FROM qtimes ORDER BY id;
< result
< column "id" "BIGINT" "int64"
< column "ts" "TIMESTAMP" precision 6 scale 6
< column "dt" "DATETIME" precision 6 scale 6
< column "dt0" "DATETIME" precision 0 scale 0
< column "d" "DATE"
< row
: int64 1
: time 2026-03-04T05:06:07.123456+08:00
: time 2026-03-04T05:06:07.123456+08:00
: time 2026-03-04T05:06:07+08:00
: time 2026-03-04T00:00:00+08:00
< row
: int64 2
: null
: null
: null
: null
> query
| SELECT @@SESSION.sql_mode, @@SESSION.character_set_client
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< column "@@SESSION.character_set_client" "VARCHAR"
< row
: bytes
| ONLY_FULL_GROUP_BY,STRICT_TRANS_TABLES,NO_ZERO_IN_DATE,NO_ZERO_DATE,ERROR_FOR_DIVISION_BY_ZERO,NO_AUTO_CREATE_USER,NO_ENGINE_SUBSTITUTION
: bytes
| utf8mb4
