-- pin: pg12 postgres:12.22-alpine sha256:7c8f4870583184ebadf7f17a6513620aac5f365a7938dc6a6911c1d5df2f481a REL_12_22
-- pin: pg13 postgres:13.23-alpine sha256:fb9065b6e3e213bdc07edd372a5b2a26245840b7fb65d1fd8b6700106d51805c REL_13_23
-- pin: pg14 postgres:14.25-alpine sha256:14078c4aa0db8e2e8492866138cafd796fc39afd5ecb5b1c6f26a912b07529f5 REL_14_25
-- pin: pg15 postgres:15.20-alpine sha256:5cb339462bde5e6b617acedf6c2a3008f3aadc44a3c0507dd22226ee1279aee8 REL_15_20
-- pin: pg16 postgres:16.16-alpine sha256:0adbf25a9e96d38823bb813f3ac0ed41fadb665c88f1df7fe6dbfb060cbdc106 REL_16_16
-- pin: pg17 postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestConversions pg12#1
> exec
| CREATE ROLE cvr_r
< ok 0 -
> exec
| CREATE SCHEMA cvs
< ok 0 -
> exec
| CREATE SCHEMA cvs2
< ok 0 -
> exec
| CREATE FUNCTION cvs.f5(integer, integer, cstring, internal, integer) RETURNS void LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) RETURNS integer LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.c2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< error
| 42710 conversion "c1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "utf8_to_iso_8859_1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.ascii_to_mic FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "ascii_to_mic" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'unicode' TO 'iso_8859_1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION pg_catalog.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP CONVERSION cvs.cd
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< error
| 42883 function cvs.f6(integer, integer, cstring, internal, integer) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, cvs.c2 CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS cvs.no_such_conversion
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION no_such_schema.c1
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS no_such_schema.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION pg_catalog.utf8_to_koi8_r CASCADE
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION ascii_to_mic
< error
| 2BP01 cannot drop conversion ascii_to_mic because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cn
< error
| 2BP01 cannot drop conversion cn because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = cvs
< ok 0 -
> exec
| DROP CONVERSION c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_temp.ct FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| SET search_path = pg_temp, cvs
< ok 0 -
> exec
| DROP CONVERSION ct
< error
| 42704 conversion "ct" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< error
| 42883 function cvs.f6(integer, integer, cstring, internal, integer) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< ok 0 -
> exec
| DROP FUNCTION cvs.f5(integer, integer, cstring, internal, integer)
< error
| 2BP01 cannot drop function cvs.f5(integer,integer,cstring,internal,integer) because other objects depend on it
| detail: conversion cvs.cf depends on function cvs.f5(integer,integer,cstring,internal,integer)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< error
| 42883 function cvs.f6(integer, integer, cstring, internal, integer) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< ok 0 -
> exec
| DROP FUNCTION cvs.f5(integer, integer, cstring, internal, integer) CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.cf IS 'x'
< error
| 42704 conversion "cvs.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c2
< error
| 42710 conversion "c2" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c1
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion RENAME TO cn
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO koi8_r_to_utf8
< error
| 42710 conversion "koi8_r_to_utf8" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< error
| 42710 conversion "c1" already exists in schema "cvs2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion SET SCHEMA cvs2
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cd2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion OWNER TO cvr_r
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP ROLE cvr_r
< error
| 2BP01 role "cvr_r" cannot be dropped because some objects depend on it
| detail: owner of conversion cvs.c1
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| REASSIGN OWNED BY cvr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.no_such_conversion IS 'x'
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_koi8_r IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_ascii IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop schema cvs2 because other objects depend on it
| detail: conversion cvs2.cn depends on schema cvs2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2 CASCADE
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< error
| 42883 function cvs.f6(integer, integer, cstring, internal, integer) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP CONVERSION cvs.c1
< error
| 55000 conversion cvs.c1 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 2BP01 cannot drop conversion cvs.c1 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION utf8_to_koi8_r
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.c1
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.cn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< ok 0 -
> exec
| DROP CONVERSION cvs.cn
< error
| 2BP01 cannot drop conversion cvs.cn because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -

== TestConversions pg13#1
> exec
| CREATE ROLE cvr_r
< ok 0 -
> exec
| CREATE SCHEMA cvs
< ok 0 -
> exec
| CREATE SCHEMA cvs2
< ok 0 -
> exec
| CREATE FUNCTION cvs.f5(integer, integer, cstring, internal, integer) RETURNS void LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) RETURNS integer LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.c2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< error
| 42710 conversion "c1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "utf8_to_iso_8859_1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.ascii_to_mic FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'unicode' TO 'iso_8859_1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION pg_catalog.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP CONVERSION cvs.cd
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< error
| 42883 function cvs.f6(integer, integer, cstring, internal, integer) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, cvs.c2 CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS cvs.no_such_conversion
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION no_such_schema.c1
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS no_such_schema.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION pg_catalog.utf8_to_koi8_r CASCADE
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION ascii_to_mic
< error
| 42704 conversion "ascii_to_mic" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cn
< error
| 2BP01 cannot drop conversion cn because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = cvs
< ok 0 -
> exec
| DROP CONVERSION c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_temp.ct FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| SET search_path = pg_temp, cvs
< ok 0 -
> exec
| DROP CONVERSION ct
< error
| 42704 conversion "ct" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< error
| 42883 function cvs.f6(integer, integer, cstring, internal, integer) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< ok 0 -
> exec
| DROP FUNCTION cvs.f5(integer, integer, cstring, internal, integer)
< error
| 2BP01 cannot drop function cvs.f5(integer,integer,cstring,internal,integer) because other objects depend on it
| detail: conversion cvs.cf depends on function cvs.f5(integer,integer,cstring,internal,integer)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< error
| 42883 function cvs.f6(integer, integer, cstring, internal, integer) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< ok 0 -
> exec
| DROP FUNCTION cvs.f5(integer, integer, cstring, internal, integer) CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.cf IS 'x'
< error
| 42704 conversion "cvs.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c2
< error
| 42710 conversion "c2" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c1
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion RENAME TO cn
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO koi8_r_to_utf8
< error
| 42710 conversion "koi8_r_to_utf8" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< error
| 42710 conversion "c1" already exists in schema "cvs2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion SET SCHEMA cvs2
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cd2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion OWNER TO cvr_r
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP ROLE cvr_r
< error
| 2BP01 role "cvr_r" cannot be dropped because some objects depend on it
| detail: owner of conversion cvs.c1
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| REASSIGN OWNED BY cvr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.no_such_conversion IS 'x'
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_koi8_r IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_ascii IS 'x'
< error
| 42704 conversion "utf8_to_ascii" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop schema cvs2 because other objects depend on it
| detail: conversion cvs2.cn depends on schema cvs2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2 CASCADE
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< error
| 42883 function cvs.f6(integer, integer, cstring, internal, integer) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP CONVERSION cvs.c1
< error
| 55000 conversion cvs.c1 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 2BP01 cannot drop conversion cvs.c1 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION utf8_to_koi8_r
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.c1
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.cn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< ok 0 -
> exec
| DROP CONVERSION cvs.cn
< error
| 2BP01 cannot drop conversion cvs.cn because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -

== TestConversions pg14#1
> exec
| CREATE ROLE cvr_r
< ok 0 -
> exec
| CREATE SCHEMA cvs
< ok 0 -
> exec
| CREATE SCHEMA cvs2
< ok 0 -
> exec
| CREATE FUNCTION cvs.f5(integer, integer, cstring, internal, integer) RETURNS void LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) RETURNS integer LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.c2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< error
| 42710 conversion "c1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "utf8_to_iso_8859_1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.ascii_to_mic FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'unicode' TO 'iso_8859_1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION pg_catalog.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP CONVERSION cvs.cd
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, cvs.c2 CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS cvs.no_such_conversion
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION no_such_schema.c1
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS no_such_schema.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION pg_catalog.utf8_to_koi8_r CASCADE
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION ascii_to_mic
< error
| 42704 conversion "ascii_to_mic" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cn
< error
| 2BP01 cannot drop conversion cn because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = cvs
< ok 0 -
> exec
| DROP CONVERSION c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_temp.ct FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| SET search_path = pg_temp, cvs
< ok 0 -
> exec
| DROP CONVERSION ct
< error
| 42704 conversion "ct" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean)
< error
| 2BP01 cannot drop function cvs.f6(integer,integer,cstring,internal,integer,boolean) because other objects depend on it
| detail: conversion cvs.cf depends on function cvs.f6(integer,integer,cstring,internal,integer,boolean)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.cf IS 'x'
< error
| 42704 conversion "cvs.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c2
< error
| 42710 conversion "c2" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c1
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion RENAME TO cn
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO koi8_r_to_utf8
< error
| 42710 conversion "koi8_r_to_utf8" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< error
| 42710 conversion "c1" already exists in schema "cvs2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion SET SCHEMA cvs2
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cd2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion OWNER TO cvr_r
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP ROLE cvr_r
< error
| 2BP01 role "cvr_r" cannot be dropped because some objects depend on it
| detail: owner of conversion cvs.c1
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| REASSIGN OWNED BY cvr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.no_such_conversion IS 'x'
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_koi8_r IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_ascii IS 'x'
< error
| 42704 conversion "utf8_to_ascii" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop schema cvs2 because other objects depend on it
| detail: conversion cvs2.cn depends on schema cvs2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2 CASCADE
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs2.cf IS 'x'
< error
| 42704 conversion "cvs2.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP CONVERSION cvs.c1
< error
| 55000 conversion cvs.c1 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 2BP01 cannot drop conversion cvs.c1 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION utf8_to_koi8_r
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.c1
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.cn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< ok 0 -
> exec
| DROP CONVERSION cvs.cn
< error
| 2BP01 cannot drop conversion cvs.cn because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -

== TestConversions pg15#1
> exec
| CREATE ROLE cvr_r
< ok 0 -
> exec
| CREATE SCHEMA cvs
< ok 0 -
> exec
| CREATE SCHEMA cvs2
< ok 0 -
> exec
| CREATE FUNCTION cvs.f5(integer, integer, cstring, internal, integer) RETURNS void LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) RETURNS integer LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.c2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< error
| 42710 conversion "c1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "utf8_to_iso_8859_1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.ascii_to_mic FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'unicode' TO 'iso_8859_1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION pg_catalog.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP CONVERSION cvs.cd
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, cvs.c2 CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS cvs.no_such_conversion
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION no_such_schema.c1
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS no_such_schema.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION pg_catalog.utf8_to_koi8_r CASCADE
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION ascii_to_mic
< error
| 42704 conversion "ascii_to_mic" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cn
< error
| 2BP01 cannot drop conversion cn because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = cvs
< ok 0 -
> exec
| DROP CONVERSION c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_temp.ct FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| SET search_path = pg_temp, cvs
< ok 0 -
> exec
| DROP CONVERSION ct
< error
| 42704 conversion "ct" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean)
< error
| 2BP01 cannot drop function cvs.f6(integer,integer,cstring,internal,integer,boolean) because other objects depend on it
| detail: conversion cvs.cf depends on function cvs.f6(integer,integer,cstring,internal,integer,boolean)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.cf IS 'x'
< error
| 42704 conversion "cvs.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c2
< error
| 42710 conversion "c2" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c1
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion RENAME TO cn
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO koi8_r_to_utf8
< error
| 42710 conversion "koi8_r_to_utf8" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< error
| 42710 conversion "c1" already exists in schema "cvs2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion SET SCHEMA cvs2
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cd2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion OWNER TO cvr_r
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP ROLE cvr_r
< error
| 2BP01 role "cvr_r" cannot be dropped because some objects depend on it
| detail: owner of conversion cvs.c1
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| REASSIGN OWNED BY cvr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.no_such_conversion IS 'x'
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_koi8_r IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_ascii IS 'x'
< error
| 42704 conversion "utf8_to_ascii" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop schema cvs2 because other objects depend on it
| detail: conversion cvs2.cn depends on schema cvs2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2 CASCADE
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs2.cf IS 'x'
< error
| 42704 conversion "cvs2.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP CONVERSION cvs.c1
< error
| 55000 conversion cvs.c1 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 2BP01 cannot drop conversion cvs.c1 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION utf8_to_koi8_r
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.c1
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.cn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< ok 0 -
> exec
| DROP CONVERSION cvs.cn
< error
| 2BP01 cannot drop conversion cvs.cn because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -

== TestConversions pg16#1
> exec
| CREATE ROLE cvr_r
< ok 0 -
> exec
| CREATE SCHEMA cvs
< ok 0 -
> exec
| CREATE SCHEMA cvs2
< ok 0 -
> exec
| CREATE FUNCTION cvs.f5(integer, integer, cstring, internal, integer) RETURNS void LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) RETURNS integer LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.c2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< error
| 42710 conversion "c1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "utf8_to_iso_8859_1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.ascii_to_mic FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'unicode' TO 'iso_8859_1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION pg_catalog.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP CONVERSION cvs.cd
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, cvs.c2 CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS cvs.no_such_conversion
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION no_such_schema.c1
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS no_such_schema.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION pg_catalog.utf8_to_koi8_r CASCADE
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION ascii_to_mic
< error
| 42704 conversion "ascii_to_mic" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cn
< error
| 2BP01 cannot drop conversion cn because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = cvs
< ok 0 -
> exec
| DROP CONVERSION c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_temp.ct FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| SET search_path = pg_temp, cvs
< ok 0 -
> exec
| DROP CONVERSION ct
< error
| 42704 conversion "ct" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean)
< error
| 2BP01 cannot drop function cvs.f6(integer,integer,cstring,internal,integer,boolean) because other objects depend on it
| detail: conversion cvs.cf depends on function cvs.f6(integer,integer,cstring,internal,integer,boolean)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.cf IS 'x'
< error
| 42704 conversion "cvs.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c2
< error
| 42710 conversion "c2" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c1
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion RENAME TO cn
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO koi8_r_to_utf8
< error
| 42710 conversion "koi8_r_to_utf8" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< error
| 42710 conversion "c1" already exists in schema "cvs2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion SET SCHEMA cvs2
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cd2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion OWNER TO cvr_r
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP ROLE cvr_r
< error
| 2BP01 role "cvr_r" cannot be dropped because some objects depend on it
| detail: owner of conversion cvs.c1
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| REASSIGN OWNED BY cvr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.no_such_conversion IS 'x'
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_koi8_r IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_ascii IS 'x'
< error
| 42704 conversion "utf8_to_ascii" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop schema cvs2 because other objects depend on it
| detail: conversion cvs2.cn depends on schema cvs2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2 CASCADE
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs2.cf IS 'x'
< error
| 42704 conversion "cvs2.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP CONVERSION cvs.c1
< error
| 55000 conversion cvs.c1 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 2BP01 cannot drop conversion cvs.c1 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION utf8_to_koi8_r
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.c1
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.cn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< ok 0 -
> exec
| DROP CONVERSION cvs.cn
< error
| 2BP01 cannot drop conversion cvs.cn because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -

== TestConversions pg17#1
> exec
| CREATE ROLE cvr_r
< ok 0 -
> exec
| CREATE SCHEMA cvs
< ok 0 -
> exec
| CREATE SCHEMA cvs2
< ok 0 -
> exec
| CREATE FUNCTION cvs.f5(integer, integer, cstring, internal, integer) RETURNS void LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) RETURNS integer LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.c2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< error
| 42710 conversion "c1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "utf8_to_iso_8859_1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.ascii_to_mic FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'unicode' TO 'iso_8859_1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION pg_catalog.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP CONVERSION cvs.cd
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, cvs.c2 CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS cvs.no_such_conversion
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION no_such_schema.c1
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS no_such_schema.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION pg_catalog.utf8_to_koi8_r CASCADE
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION ascii_to_mic
< error
| 42704 conversion "ascii_to_mic" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cn
< error
| 2BP01 cannot drop conversion cn because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = cvs
< ok 0 -
> exec
| DROP CONVERSION c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_temp.ct FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| SET search_path = pg_temp, cvs
< ok 0 -
> exec
| DROP CONVERSION ct
< error
| 42704 conversion "ct" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean)
< error
| 2BP01 cannot drop function cvs.f6(integer,integer,cstring,internal,integer,boolean) because other objects depend on it
| detail: conversion cvs.cf depends on function cvs.f6(integer,integer,cstring,internal,integer,boolean)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.cf IS 'x'
< error
| 42704 conversion "cvs.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c2
< error
| 42710 conversion "c2" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c1
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion RENAME TO cn
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO koi8_r_to_utf8
< error
| 42710 conversion "koi8_r_to_utf8" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< error
| 42710 conversion "c1" already exists in schema "cvs2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion SET SCHEMA cvs2
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cd2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion OWNER TO cvr_r
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP ROLE cvr_r
< error
| 2BP01 role "cvr_r" cannot be dropped because some objects depend on it
| detail: owner of conversion cvs.c1
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| REASSIGN OWNED BY cvr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.no_such_conversion IS 'x'
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_koi8_r IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_ascii IS 'x'
< error
| 42704 conversion "utf8_to_ascii" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop schema cvs2 because other objects depend on it
| detail: conversion cvs2.cn depends on schema cvs2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2 CASCADE
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs2.cf IS 'x'
< error
| 42704 conversion "cvs2.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP CONVERSION cvs.c1
< error
| 55000 conversion cvs.c1 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 2BP01 cannot drop conversion cvs.c1 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION utf8_to_koi8_r
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.c1
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.cn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< ok 0 -
> exec
| DROP CONVERSION cvs.cn
< error
| 2BP01 cannot drop conversion cvs.cn because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -

== TestConversions pg18#1
> exec
| CREATE ROLE cvr_r
< ok 0 -
> exec
| CREATE SCHEMA cvs
< ok 0 -
> exec
| CREATE SCHEMA cvs2
< ok 0 -
> exec
| CREATE FUNCTION cvs.f5(integer, integer, cstring, internal, integer) RETURNS void LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) RETURNS integer LANGUAGE c STRICT AS '$libdir/utf8_and_iso8859_1', 'utf8_to_iso8859_1'
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.c2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.c1 FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< error
| 42710 conversion "c1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "utf8_to_iso_8859_1" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION utf8_to_iso_8859_1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_catalog.ascii_to_mic FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE CONVERSION cvs.cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'unicode' TO 'iso_8859_1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'LATIN1' TO 'UTF8' FROM iso8859_1_to_utf8
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION pg_catalog.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP CONVERSION cvs.cd
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< error
| 42710 default conversion for UTF8 to LATIN1 already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, cvs.c2 CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS cvs.no_such_conversion
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION no_such_schema.c1
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION IF EXISTS no_such_schema.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION pg_catalog.utf8_to_koi8_r CASCADE
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION ascii_to_mic
< error
| 42704 conversion "ascii_to_mic" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cn
< error
| 2BP01 cannot drop conversion cn because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP CONVERSION cvs.c1, utf8_to_koi8_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = cvs
< ok 0 -
> exec
| DROP CONVERSION c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION pg_temp.ct FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| SET search_path = pg_temp, cvs
< ok 0 -
> exec
| DROP CONVERSION ct
< error
| 42704 conversion "ct" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean)
< error
| 2BP01 cannot drop function cvs.f6(integer,integer,cstring,internal,integer,boolean) because other objects depend on it
| detail: conversion cvs.cf depends on function cvs.f6(integer,integer,cstring,internal,integer,boolean)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP FUNCTION cvs.f6(integer, integer, cstring, internal, integer, boolean) CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.cf IS 'x'
< error
| 42704 conversion "cvs.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f5
< error
| 42883 function cvs.f5(integer, integer, cstring, internal, integer, boolean) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c2
< error
| 42710 conversion "c2" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO c1
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion RENAME TO cn
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs.ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccx
< error
| 42710 conversion "ccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO cn
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r RENAME TO koi8_r_to_utf8
< error
| 42710 conversion "koi8_r_to_utf8" already exists in schema "pg_catalog"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 RENAME TO cn
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs2
< error
| 42710 conversion "c1" already exists in schema "cvs2"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA cvs
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion SET SCHEMA cvs2
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA no_such_schema
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 SET SCHEMA pg_temp
< error
| 0A000 cannot move objects into or out of temporary schemas
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs.cd FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| CREATE DEFAULT CONVERSION cvs2.cd2 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER CONVERSION cvs.cd SET SCHEMA cvs2
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.no_such_conversion OWNER TO cvr_r
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r OWNER TO cvr_r
< ok 0 -
> exec
| DROP OWNED BY cvr_r
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| DROP ROLE cvr_r
< error
| 2BP01 role "cvr_r" cannot be dropped because some objects depend on it
| detail: owner of conversion cvs.c1
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION cvs.c1 OWNER TO cvr_r
< ok 0 -
> exec
| REASSIGN OWNED BY cvr_r TO CURRENT_USER
< ok 0 -
> exec
| DROP ROLE cvr_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.no_such_conversion IS 'x'
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_koi8_r IS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON CONVERSION utf8_to_ascii IS 'x'
< error
| 42704 conversion "utf8_to_ascii" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop schema cvs2 because other objects depend on it
| detail: conversion cvs2.cn depends on schema cvs2
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2 CASCADE
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER CONVERSION utf8_to_koi8_r SET SCHEMA cvs2
< ok 0 -
> exec
| DROP SCHEMA cvs2
< error
| 2BP01 cannot drop conversion cvs2.utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cf FOR 'UTF8' TO 'LATIN1' FROM cvs.f6
< ok 0 -
> exec
| DROP SCHEMA cvs CASCADE
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs2.cf IS 'x'
< error
| 42704 conversion "cvs2.cf" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.no_such_conversion
< error
| 42704 conversion "cvs.no_such_conversion" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore DROP CONVERSION cvs.c1
< error
| 55000 conversion cvs.c1 is not a member of extension "hstore"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP CONVERSION cvs.c1
< error
| 2BP01 cannot drop conversion cvs.c1 because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs.c1
< ok 0 -
> exec
| DROP EXTENSION hstore
< ok 0 -
> exec
| COMMENT ON CONVERSION cvs.c1 IS 'x'
< error
| 42704 conversion "cvs.c1" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION utf8_to_koi8_r
< ok 0 -
> exec
| DROP EXTENSION hstore
< error
| 2BP01 cannot drop conversion utf8_to_koi8_r because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.c1 FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.c1
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< error
| 42710 conversion "c1" already exists in schema "cvs"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION hstore SCHEMA cvs2
< ok 0 -
> exec
| CREATE CONVERSION cvs2.cn FOR 'UTF8' TO 'LATIN1' FROM utf8_to_iso8859_1
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD CONVERSION cvs2.cn
< ok 0 -
> exec
| ALTER EXTENSION hstore SET SCHEMA cvs
< ok 0 -
> exec
| DROP CONVERSION cvs.cn
< error
| 2BP01 cannot drop conversion cvs.cn because extension hstore requires it
| hint: You can drop extension hstore instead.
> exec
| ROLLBACK
< ok 0 -
