-- pin: default oceanbase/oceanbase-ce:4.3.5.6-106000012026040916 sha256:31086a6900c21c479c2bcd942b6a28c53b17a51f4e9b9eb8eafcc596adfcd2e3 v4.3.5_CE_BP6

== TestQueryColumnKinds default#1
> query
| SELECT @@SESSION.sql_mode
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< row
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
> exec
| CREATE TABLE qkinds (
|   id BIGINT PRIMARY KEY,
|   body BLOB,
|   tiny TINYBLOB,
|   medium MEDIUMBLOB,
|   large LONGBLOB,
|   raw VARBINARY(8),
|   ubig BIGINT UNSIGNED,
|   uintc INT UNSIGNED,
|   umedium MEDIUMINT UNSIGNED,
|   usmall SMALLINT UNSIGNED,
|   utiny TINYINT UNSIGNED
| );
< ok 0 0
> query
| SELECT @@SESSION.sql_mode
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< row
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
> exec
|
| INSERT INTO qkinds VALUES
|   (1, 0x00ff, 0x01, 0x02, 0x03, 0x10, 18446744073709551615, 4294967295, 16777215, 65535, 255),
|   (2, '', '', '', '', '', 0, 0, 0, 0, 0),
|   (3, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL, NULL);
< ok 3 0
> query
| SELECT @@SESSION.sql_mode
< result
< column "@@SESSION.sql_mode" "VARCHAR"
< row
: bytes
| STRICT_ALL_TABLES,NO_ZERO_IN_DATE,NO_AUTO_CREATE_USER
> query
| SELECT * FROM qkinds ORDER BY id;
< result
< column "id" "BIGINT" "int64"
< column "body" "BLOB" "[]uint8"
< column "tiny" "BLOB" "[]uint8"
< column "medium" "BLOB" "[]uint8"
< column "large" "BLOB" "[]uint8"
< column "raw" "VARBINARY" "[]uint8"
< column "ubig" "UNSIGNED BIGINT"
< column "uintc" "UNSIGNED INT"
< column "umedium" "UNSIGNED MEDIUMINT"
< column "usmall" "UNSIGNED SMALLINT"
< column "utiny" "UNSIGNED TINYINT"
< row
: int64 1
: bytes
|q "\x00\xff"
: bytes
|q "\x01"
: bytes
|q "\x02"
: bytes
|q "\x03"
: bytes
|q "\x10"
: uint64 18446744073709551615
: int64 4294967295
: int64 16777215
: int64 65535
: int64 255
< row
: int64 2
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: bytes
|
: uint64 0
: int64 0
: int64 0
: int64 0
: int64 0
< row
: int64 3
: null
: null
: null
: null
: null
: null
: null
: null
: null
: null
