-- pin: pg12 postgres:12.22-alpine sha256:7c8f4870583184ebadf7f17a6513620aac5f365a7938dc6a6911c1d5df2f481a REL_12_22
-- pin: pg13 postgres:13.23-alpine sha256:fb9065b6e3e213bdc07edd372a5b2a26245840b7fb65d1fd8b6700106d51805c REL_13_23
-- pin: pg14 postgres:14.25-alpine sha256:14078c4aa0db8e2e8492866138cafd796fc39afd5ecb5b1c6f26a912b07529f5 REL_14_25
-- pin: pg15 postgres:15.20-alpine sha256:5cb339462bde5e6b617acedf6c2a3008f3aadc44a3c0507dd22226ee1279aee8 REL_15_20
-- pin: pg16 postgres:16.16-alpine sha256:0adbf25a9e96d38823bb813f3ac0ed41fadb665c88f1df7fe6dbfb060cbdc106 REL_16_16
-- pin: pg17 postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestLanguages pg12#1
> exec
| CREATE ROLE lang_r
< ok 0 -
> exec
| CREATE SCHEMA lp
< ok 0 -
> exec
| CREATE FUNCTION lp.h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.i(internal) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_inline_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.v(oid) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_validator'
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| CREATE TRUSTED LANGUAGE lang_t HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll HANDLER lp.h
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_a HANDLER lp.h VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql HANDLER lp.h
< error
| 42710 language "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE sql HANDLER lp.h
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE internal HANDLER lp.h
< error
| 42710 language "internal" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx HANDLER lp.h
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRUSTED PROCEDURAL LANGUAGE lang_n HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h NO VALIDATOR
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER now
< error
| 42809 function now must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.missing
< error
| 42883 function lp.missing() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER no_such_schema.h
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.missing
< error
| 42883 function lp.missing(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.v
< error
| 42883 function lp.v(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.missing
< error
| 42883 function lp.missing(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.i
< error
| 42883 function lp.i(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET search_path = public, pg_catalog
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< error
| 42809 function plpgsql_call_handler must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n
< error
| 42704 unsupported language "lang_n"
| hint: The supported languages are listed in the pg_pltemplate system catalog.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql
< error
| 42710 language "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a
< error
| 42704 unsupported language "lang_a"
| hint: The supported languages are listed in the pg_pltemplate system catalog.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl
< error
| 58P01 could not load library "/usr/local/lib/postgresql/plperl.so": Error loading shared library libperl.so: No such file or directory (needed by /usr/local/lib/postgresql/plperl.so)
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl HANDLER lp.h
< error
| 58P01 could not load library "/usr/local/lib/postgresql/plperl.so": Error loading shared library libperl.so: No such file or directory (needed by /usr/local/lib/postgresql/plperl.so)
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpython3u HANDLER lp.h
< error
| 58P01 could not load library "/usr/local/lib/postgresql/plpython3.so": Error loading shared library libpython3.12.so.1.0: No such file or directory (needed by /usr/local/lib/postgresql/plpython3.so)
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'anything'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_t AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperl AS 'return 1;'
< error
| 42704 language "plperl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperlu AS 'return 1;'
< error
| 42704 language "plperlu" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE pltcl AS 'return 1'
< error
| 42704 language "pltcl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpython3u AS 'return 1'
< error
| 42704 language "plpython3u" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'sql' AS 'SELECT 1'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'SQL' AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "SQL" AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "Lang_A" AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_b AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h() CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 57
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_h HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_h AS 'not valid'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_v HANDLER lp.h VALIDATOR plpgsql_validator
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_v AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 56
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 AS 'SELECT ''x''::text'
< error
| 42P13 return type mismatch in function declared to return integer
| detail: Actual return type is text.
| where: SQL function "f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 RETURN 1
< error
| 42601 syntax error at or near "RETURN"
| position: 50
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE internal RENAME TO internal2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE internal2 AS 'no_such_symbol'
< error
| 42883 there is no built-in function named "no_such_symbol"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION lo
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| DO $$ BEGIN END $$
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_t $$ BEGIN END $$
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_a $$ BEGIN END $$
< error
| 0A000 language "lang_a" does not support inline code execution
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE no_such_language $$ BEGIN END $$
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP PROCEDURAL LANGUAGE lang_t
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE IF EXISTS no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE sql
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE plpgsql
< error
| 2BP01 cannot drop language plpgsql because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: function lp.fa() depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| DROP FUNCTION lp.fa()
< error
| 42883 function lp.fa() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h()
< error
| 2BP01 cannot drop function lp.h() because other objects depend on it
| detail: language lang_a depends on function lp.h()\nlanguage lang_t depends on function lp.h()\nlanguage lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll depends on function lp.h()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.v(oid)
< error
| 2BP01 cannot drop function lp.v(oid) because other objects depend on it
| detail: language lang_t depends on function lp.v(oid)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER PROCEDURAL LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_t
< error
| 42710 language "lang_t" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language RENAME TO lang_b
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO sql
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language OWNER TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| DROP OWNED BY lang_r
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: language lang_c depends on function plpgsql_call_handler()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_c AS 'x'
< error
| 42704 language "lang_c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| REASSIGN OWNED BY lang_r TO CURRENT_USER
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE lang_a IS 'a language'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE no_such_language IS 'a language'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_t TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_a TO lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE no_such_language TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE sql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE plpgsql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE c TO lang_r
< error
| 42809 language "c" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE lang_a FROM lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE no_such_language FROM lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE plpgsql
< error
| 55000 language plpgsql is already a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< error
| 55000 language lang_a is not a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_c AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DO $$BEGIN DROP LANGUAGE lang_a CASCADE; END$$
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: extension hstore depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP OWNED BY lang_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_pl
< ok 0 -
> exec
| CREATE PROCEDURE lp.p() LANGUAGE lang_pl AS 'BEGIN CREATE TABLE lp.made (a int); END'
< ok 0 -
> exec
| CALL lp.p()
< ok 0 -
> exec
| CREATE TABLE lp.made (a int)
< error
| 42P07 relation "made" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql; CREATE EXTENSION plpgsql; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a; CREATE LANGUAGE lang_a HANDLER lp.h; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRANSFORM FOR integer LANGUAGE no_such_language (FROM SQL WITH FUNCTION lp.i(internal))
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM IF EXISTS FOR integer LANGUAGE no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TRANSFORM FOR integer LANGUAGE no_such_language IS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -

== TestLanguages pg13#1
> exec
| CREATE ROLE lang_r
< ok 0 -
> exec
| CREATE SCHEMA lp
< ok 0 -
> exec
| CREATE FUNCTION lp.h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.i(internal) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_inline_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.v(oid) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_validator'
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| CREATE TRUSTED LANGUAGE lang_t HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll HANDLER lp.h
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_a HANDLER lp.h VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql HANDLER lp.h
< error
| 42710 language "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE sql HANDLER lp.h
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE internal HANDLER lp.h
< error
| 42710 language "internal" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx HANDLER lp.h
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRUSTED PROCEDURAL LANGUAGE lang_n HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h NO VALIDATOR
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER now
< error
| 42809 function now must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.missing
< error
| 42883 function lp.missing() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER no_such_schema.h
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.missing
< error
| 42883 function lp.missing(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.v
< error
| 42883 function lp.v(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.missing
< error
| 42883 function lp.missing(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.i
< error
| 42883 function lp.i(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET search_path = public, pg_catalog
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< error
| 42809 function plpgsql_call_handler must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n
< error
| 58P01 could not open extension control file "/usr/local/share/postgresql/extension/lang_n.control": No such file or directory
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql
< error
| 42710 extension "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a
< error
| 58P01 could not open extension control file "/usr/local/share/postgresql/extension/lang_a.control": No such file or directory
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl
< error
| 58P01 could not load library "/usr/local/lib/postgresql/plperl.so": Error loading shared library libperl.so: No such file or directory (needed by /usr/local/lib/postgresql/plperl.so)
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpython3u HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'anything'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_t AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperl AS 'return 1;'
< error
| 42704 language "plperl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperlu AS 'return 1;'
< error
| 42704 language "plperlu" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE pltcl AS 'return 1'
< error
| 42704 language "pltcl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpython3u AS 'return 1'
< error
| 42704 language "plpython3u" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'sql' AS 'SELECT 1'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'SQL' AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "SQL" AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "Lang_A" AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_b AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h() CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 57
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_h HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_h AS 'not valid'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_v HANDLER lp.h VALIDATOR plpgsql_validator
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_v AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 56
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 AS 'SELECT ''x''::text'
< error
| 42P13 return type mismatch in function declared to return integer
| detail: Actual return type is text.
| where: SQL function "f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 RETURN 1
< error
| 42601 syntax error at or near "RETURN"
| position: 50
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE internal RENAME TO internal2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE internal2 AS 'no_such_symbol'
< error
| 42883 there is no built-in function named "no_such_symbol"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION lo
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| DO $$ BEGIN END $$
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_t $$ BEGIN END $$
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_a $$ BEGIN END $$
< error
| 0A000 language "lang_a" does not support inline code execution
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE no_such_language $$ BEGIN END $$
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP PROCEDURAL LANGUAGE lang_t
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE IF EXISTS no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE sql
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE plpgsql
< error
| 2BP01 cannot drop language plpgsql because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: function lp.fa() depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| DROP FUNCTION lp.fa()
< error
| 42883 function lp.fa() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h()
< error
| 2BP01 cannot drop function lp.h() because other objects depend on it
| detail: language lang_a depends on function lp.h()\nlanguage lang_t depends on function lp.h()\nlanguage lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll depends on function lp.h()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.v(oid)
< error
| 2BP01 cannot drop function lp.v(oid) because other objects depend on it
| detail: language lang_t depends on function lp.v(oid)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER PROCEDURAL LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_t
< error
| 42710 language "lang_t" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language RENAME TO lang_b
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO sql
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language OWNER TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| DROP OWNED BY lang_r
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: language lang_c depends on function plpgsql_call_handler()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_c AS 'x'
< error
| 42704 language "lang_c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| REASSIGN OWNED BY lang_r TO CURRENT_USER
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE lang_a IS 'a language'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE no_such_language IS 'a language'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_t TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_a TO lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE no_such_language TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE sql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE plpgsql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE c TO lang_r
< error
| 42809 language "c" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE lang_a FROM lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE no_such_language FROM lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE plpgsql
< error
| 55000 language plpgsql is already a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< error
| 55000 language lang_a is not a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_c AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DO $$BEGIN DROP LANGUAGE lang_a CASCADE; END$$
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: extension hstore depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP OWNED BY lang_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_pl
< ok 0 -
> exec
| CREATE PROCEDURE lp.p() LANGUAGE lang_pl AS 'BEGIN CREATE TABLE lp.made (a int); END'
< ok 0 -
> exec
| CALL lp.p()
< ok 0 -
> exec
| CREATE TABLE lp.made (a int)
< error
| 42P07 relation "made" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql; CREATE EXTENSION plpgsql; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a; CREATE LANGUAGE lang_a HANDLER lp.h; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRANSFORM FOR integer LANGUAGE no_such_language (FROM SQL WITH FUNCTION lp.i(internal))
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM IF EXISTS FOR integer LANGUAGE no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TRANSFORM FOR integer LANGUAGE no_such_language IS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -

== TestLanguages pg14#1
> exec
| CREATE ROLE lang_r
< ok 0 -
> exec
| CREATE SCHEMA lp
< ok 0 -
> exec
| CREATE FUNCTION lp.h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.i(internal) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_inline_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.v(oid) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_validator'
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| CREATE TRUSTED LANGUAGE lang_t HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll HANDLER lp.h
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_a HANDLER lp.h VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql HANDLER lp.h
< error
| 42710 language "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE sql HANDLER lp.h
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE internal HANDLER lp.h
< error
| 42710 language "internal" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx HANDLER lp.h
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRUSTED PROCEDURAL LANGUAGE lang_n HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h NO VALIDATOR
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER now
< error
| 42809 function now must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.missing
< error
| 42883 function lp.missing() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER no_such_schema.h
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.missing
< error
| 42883 function lp.missing(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.v
< error
| 42883 function lp.v(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.missing
< error
| 42883 function lp.missing(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.i
< error
| 42883 function lp.i(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET search_path = public, pg_catalog
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< error
| 42809 function plpgsql_call_handler must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n
< error
| 58P01 could not open extension control file "/usr/local/share/postgresql/extension/lang_n.control": No such file or directory
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql
< error
| 42710 extension "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a
< error
| 58P01 could not open extension control file "/usr/local/share/postgresql/extension/lang_a.control": No such file or directory
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl
< error
| 58P01 could not load library "/usr/local/lib/postgresql/plperl.so": Error loading shared library libperl.so: No such file or directory (needed by /usr/local/lib/postgresql/plperl.so)
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpython3u HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'anything'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_t AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperl AS 'return 1;'
< error
| 42704 language "plperl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperlu AS 'return 1;'
< error
| 42704 language "plperlu" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE pltcl AS 'return 1'
< error
| 42704 language "pltcl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpython3u AS 'return 1'
< error
| 42704 language "plpython3u" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'sql' AS 'SELECT 1'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'SQL' AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "SQL" AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "Lang_A" AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_b AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h() CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 57
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_h HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_h AS 'not valid'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_v HANDLER lp.h VALIDATOR plpgsql_validator
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_v AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 56
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 AS 'SELECT ''x''::text'
< error
| 42P13 return type mismatch in function declared to return integer
| detail: Actual return type is text.
| where: SQL function "f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 RETURN 1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE internal RENAME TO internal2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE internal2 AS 'no_such_symbol'
< error
| 42883 there is no built-in function named "no_such_symbol"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION lo
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| DO $$ BEGIN END $$
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_t $$ BEGIN END $$
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_a $$ BEGIN END $$
< error
| 0A000 language "lang_a" does not support inline code execution
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE no_such_language $$ BEGIN END $$
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP PROCEDURAL LANGUAGE lang_t
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE IF EXISTS no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE sql
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE plpgsql
< error
| 2BP01 cannot drop language plpgsql because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: function lp.fa() depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| DROP FUNCTION lp.fa()
< error
| 42883 function lp.fa() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h()
< error
| 2BP01 cannot drop function lp.h() because other objects depend on it
| detail: language lang_a depends on function lp.h()\nlanguage lang_t depends on function lp.h()\nlanguage lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll depends on function lp.h()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.v(oid)
< error
| 2BP01 cannot drop function lp.v(oid) because other objects depend on it
| detail: language lang_t depends on function lp.v(oid)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER PROCEDURAL LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_t
< error
| 42710 language "lang_t" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language RENAME TO lang_b
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO sql
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language OWNER TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| DROP OWNED BY lang_r
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: language lang_c depends on function plpgsql_call_handler()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_c AS 'x'
< error
| 42704 language "lang_c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| REASSIGN OWNED BY lang_r TO CURRENT_USER
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE lang_a IS 'a language'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE no_such_language IS 'a language'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_t TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_a TO lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE no_such_language TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE sql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE plpgsql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE c TO lang_r
< error
| 42809 language "c" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE lang_a FROM lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE no_such_language FROM lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE plpgsql
< error
| 55000 language plpgsql is already a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< error
| 55000 language lang_a is not a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_c AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DO $$BEGIN DROP LANGUAGE lang_a CASCADE; END$$
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: extension hstore depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP OWNED BY lang_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_pl
< ok 0 -
> exec
| CREATE PROCEDURE lp.p() LANGUAGE lang_pl AS 'BEGIN CREATE TABLE lp.made (a int); END'
< ok 0 -
> exec
| CALL lp.p()
< ok 0 -
> exec
| CREATE TABLE lp.made (a int)
< error
| 42P07 relation "made" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql; CREATE EXTENSION plpgsql; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a; CREATE LANGUAGE lang_a HANDLER lp.h; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRANSFORM FOR integer LANGUAGE no_such_language (FROM SQL WITH FUNCTION lp.i(internal))
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM IF EXISTS FOR integer LANGUAGE no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TRANSFORM FOR integer LANGUAGE no_such_language IS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -

== TestLanguages pg15#1
> exec
| CREATE ROLE lang_r
< ok 0 -
> exec
| CREATE SCHEMA lp
< ok 0 -
> exec
| CREATE FUNCTION lp.h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.i(internal) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_inline_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.v(oid) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_validator'
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| CREATE TRUSTED LANGUAGE lang_t HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll HANDLER lp.h
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_a HANDLER lp.h VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql HANDLER lp.h
< error
| 42710 language "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE sql HANDLER lp.h
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE internal HANDLER lp.h
< error
| 42710 language "internal" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx HANDLER lp.h
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRUSTED PROCEDURAL LANGUAGE lang_n HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h NO VALIDATOR
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER now
< error
| 42809 function now must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.missing
< error
| 42883 function lp.missing() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER no_such_schema.h
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.missing
< error
| 42883 function lp.missing(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.v
< error
| 42883 function lp.v(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.missing
< error
| 42883 function lp.missing(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.i
< error
| 42883 function lp.i(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET search_path = public, pg_catalog
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< error
| 42809 function plpgsql_call_handler must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n
< error
| 0A000 extension "lang_n" is not available
| detail: Could not open extension control file "/usr/local/share/postgresql/extension/lang_n.control": No such file or directory.
| hint: The extension must first be installed on the system where PostgreSQL is running.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql
< error
| 42710 extension "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a
< error
| 0A000 extension "lang_a" is not available
| detail: Could not open extension control file "/usr/local/share/postgresql/extension/lang_a.control": No such file or directory.
| hint: The extension must first be installed on the system where PostgreSQL is running.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl
< error
| 58P01 could not load library "/usr/local/lib/postgresql/plperl.so": Error loading shared library libperl.so: No such file or directory (needed by /usr/local/lib/postgresql/plperl.so)
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpython3u HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'anything'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_t AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperl AS 'return 1;'
< error
| 42704 language "plperl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperlu AS 'return 1;'
< error
| 42704 language "plperlu" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE pltcl AS 'return 1'
< error
| 42704 language "pltcl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpython3u AS 'return 1'
< error
| 42704 language "plpython3u" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'sql' AS 'SELECT 1'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'SQL' AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "SQL" AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "Lang_A" AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_b AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h() CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 57
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_h HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_h AS 'not valid'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_v HANDLER lp.h VALIDATOR plpgsql_validator
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_v AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 56
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 AS 'SELECT ''x''::text'
< error
| 42P13 return type mismatch in function declared to return integer
| detail: Actual return type is text.
| where: SQL function "f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 RETURN 1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE internal RENAME TO internal2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE internal2 AS 'no_such_symbol'
< error
| 42883 there is no built-in function named "no_such_symbol"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION lo
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| DO $$ BEGIN END $$
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_t $$ BEGIN END $$
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_a $$ BEGIN END $$
< error
| 0A000 language "lang_a" does not support inline code execution
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE no_such_language $$ BEGIN END $$
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP PROCEDURAL LANGUAGE lang_t
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE IF EXISTS no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE sql
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE plpgsql
< error
| 2BP01 cannot drop language plpgsql because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: function lp.fa() depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| DROP FUNCTION lp.fa()
< error
| 42883 function lp.fa() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h()
< error
| 2BP01 cannot drop function lp.h() because other objects depend on it
| detail: language lang_a depends on function lp.h()\nlanguage lang_t depends on function lp.h()\nlanguage lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll depends on function lp.h()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.v(oid)
< error
| 2BP01 cannot drop function lp.v(oid) because other objects depend on it
| detail: language lang_t depends on function lp.v(oid)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER PROCEDURAL LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_t
< error
| 42710 language "lang_t" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language RENAME TO lang_b
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO sql
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language OWNER TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| DROP OWNED BY lang_r
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: language lang_c depends on function plpgsql_call_handler()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_c AS 'x'
< error
| 42704 language "lang_c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| REASSIGN OWNED BY lang_r TO CURRENT_USER
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE lang_a IS 'a language'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE no_such_language IS 'a language'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_t TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_a TO lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE no_such_language TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE sql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE plpgsql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE c TO lang_r
< error
| 42809 language "c" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE lang_a FROM lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE no_such_language FROM lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE plpgsql
< error
| 55000 language plpgsql is already a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< error
| 55000 language lang_a is not a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_c AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DO $$BEGIN DROP LANGUAGE lang_a CASCADE; END$$
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: extension hstore depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP OWNED BY lang_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_pl
< ok 0 -
> exec
| CREATE PROCEDURE lp.p() LANGUAGE lang_pl AS 'BEGIN CREATE TABLE lp.made (a int); END'
< ok 0 -
> exec
| CALL lp.p()
< ok 0 -
> exec
| CREATE TABLE lp.made (a int)
< error
| 42P07 relation "made" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql; CREATE EXTENSION plpgsql; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a; CREATE LANGUAGE lang_a HANDLER lp.h; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRANSFORM FOR integer LANGUAGE no_such_language (FROM SQL WITH FUNCTION lp.i(internal))
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM IF EXISTS FOR integer LANGUAGE no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TRANSFORM FOR integer LANGUAGE no_such_language IS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -

== TestLanguages pg16#1
> exec
| CREATE ROLE lang_r
< ok 0 -
> exec
| CREATE SCHEMA lp
< ok 0 -
> exec
| CREATE FUNCTION lp.h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.i(internal) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_inline_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.v(oid) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_validator'
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| CREATE TRUSTED LANGUAGE lang_t HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll HANDLER lp.h
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_a HANDLER lp.h VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql HANDLER lp.h
< error
| 42710 language "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE sql HANDLER lp.h
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE internal HANDLER lp.h
< error
| 42710 language "internal" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx HANDLER lp.h
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRUSTED PROCEDURAL LANGUAGE lang_n HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h NO VALIDATOR
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER now
< error
| 42809 function now must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.missing
< error
| 42883 function lp.missing() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER no_such_schema.h
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.missing
< error
| 42883 function lp.missing(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.v
< error
| 42883 function lp.v(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.missing
< error
| 42883 function lp.missing(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.i
< error
| 42883 function lp.i(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET search_path = public, pg_catalog
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< error
| 42809 function plpgsql_call_handler must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n
< error
| 0A000 extension "lang_n" is not available
| detail: Could not open extension control file "/usr/local/share/postgresql/extension/lang_n.control": No such file or directory.
| hint: The extension must first be installed on the system where PostgreSQL is running.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql
< error
| 42710 extension "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a
< error
| 0A000 extension "lang_a" is not available
| detail: Could not open extension control file "/usr/local/share/postgresql/extension/lang_a.control": No such file or directory.
| hint: The extension must first be installed on the system where PostgreSQL is running.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl
< error
| 58P01 could not load library "/usr/local/lib/postgresql/plperl.so": Error loading shared library libperl.so: No such file or directory (needed by /usr/local/lib/postgresql/plperl.so)
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpython3u HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'anything'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_t AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperl AS 'return 1;'
< error
| 42704 language "plperl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperlu AS 'return 1;'
< error
| 42704 language "plperlu" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE pltcl AS 'return 1'
< error
| 42704 language "pltcl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpython3u AS 'return 1'
< error
| 42704 language "plpython3u" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'sql' AS 'SELECT 1'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'SQL' AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "SQL" AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "Lang_A" AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_b AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h() CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 57
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_h HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_h AS 'not valid'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_v HANDLER lp.h VALIDATOR plpgsql_validator
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_v AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 56
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 AS 'SELECT ''x''::text'
< error
| 42P13 return type mismatch in function declared to return integer
| detail: Actual return type is text.
| where: SQL function "f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 RETURN 1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE internal RENAME TO internal2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE internal2 AS 'no_such_symbol'
< error
| 42883 there is no built-in function named "no_such_symbol"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION lo
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| DO $$ BEGIN END $$
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_t $$ BEGIN END $$
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_a $$ BEGIN END $$
< error
| 0A000 language "lang_a" does not support inline code execution
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE no_such_language $$ BEGIN END $$
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP PROCEDURAL LANGUAGE lang_t
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE IF EXISTS no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE sql
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE plpgsql
< error
| 2BP01 cannot drop language plpgsql because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: function lp.fa() depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| DROP FUNCTION lp.fa()
< error
| 42883 function lp.fa() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h()
< error
| 2BP01 cannot drop function lp.h() because other objects depend on it
| detail: language lang_a depends on function lp.h()\nlanguage lang_t depends on function lp.h()\nlanguage lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll depends on function lp.h()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.v(oid)
< error
| 2BP01 cannot drop function lp.v(oid) because other objects depend on it
| detail: language lang_t depends on function lp.v(oid)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER PROCEDURAL LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_t
< error
| 42710 language "lang_t" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language RENAME TO lang_b
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO sql
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language OWNER TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| DROP OWNED BY lang_r
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: language lang_c depends on function plpgsql_call_handler()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_c AS 'x'
< error
| 42704 language "lang_c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| REASSIGN OWNED BY lang_r TO CURRENT_USER
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE lang_a IS 'a language'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE no_such_language IS 'a language'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_t TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_a TO lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE no_such_language TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE sql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE plpgsql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE c TO lang_r
< error
| 42809 language "c" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE lang_a FROM lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE no_such_language FROM lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE plpgsql
< error
| 55000 language plpgsql is already a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< error
| 55000 language lang_a is not a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_c AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DO $$BEGIN DROP LANGUAGE lang_a CASCADE; END$$
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: extension hstore depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP OWNED BY lang_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_pl
< ok 0 -
> exec
| CREATE PROCEDURE lp.p() LANGUAGE lang_pl AS 'BEGIN CREATE TABLE lp.made (a int); END'
< ok 0 -
> exec
| CALL lp.p()
< ok 0 -
> exec
| CREATE TABLE lp.made (a int)
< error
| 42P07 relation "made" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql; CREATE EXTENSION plpgsql; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a; CREATE LANGUAGE lang_a HANDLER lp.h; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRANSFORM FOR integer LANGUAGE no_such_language (FROM SQL WITH FUNCTION lp.i(internal))
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM IF EXISTS FOR integer LANGUAGE no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TRANSFORM FOR integer LANGUAGE no_such_language IS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -

== TestLanguages pg17#1
> exec
| CREATE ROLE lang_r
< ok 0 -
> exec
| CREATE SCHEMA lp
< ok 0 -
> exec
| CREATE FUNCTION lp.h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.i(internal) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_inline_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.v(oid) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_validator'
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| CREATE TRUSTED LANGUAGE lang_t HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll HANDLER lp.h
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_a HANDLER lp.h VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql HANDLER lp.h
< error
| 42710 language "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE sql HANDLER lp.h
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE internal HANDLER lp.h
< error
| 42710 language "internal" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx HANDLER lp.h
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRUSTED PROCEDURAL LANGUAGE lang_n HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h NO VALIDATOR
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER now
< error
| 42809 function now must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.missing
< error
| 42883 function lp.missing() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER no_such_schema.h
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.missing
< error
| 42883 function lp.missing(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.v
< error
| 42883 function lp.v(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.missing
< error
| 42883 function lp.missing(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.i
< error
| 42883 function lp.i(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET search_path = public, pg_catalog
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< error
| 42809 function plpgsql_call_handler must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n
< error
| 0A000 extension "lang_n" is not available
| detail: Could not open extension control file "/usr/local/share/postgresql/extension/lang_n.control": No such file or directory.
| hint: The extension must first be installed on the system where PostgreSQL is running.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql
< error
| 42710 extension "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a
< error
| 0A000 extension "lang_a" is not available
| detail: Could not open extension control file "/usr/local/share/postgresql/extension/lang_a.control": No such file or directory.
| hint: The extension must first be installed on the system where PostgreSQL is running.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl
< error
| 58P01 could not load library "/usr/local/lib/postgresql/plperl.so": Error loading shared library libperl.so: No such file or directory (needed by /usr/local/lib/postgresql/plperl.so)
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpython3u HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'anything'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_t AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperl AS 'return 1;'
< error
| 42704 language "plperl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperlu AS 'return 1;'
< error
| 42704 language "plperlu" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE pltcl AS 'return 1'
< error
| 42704 language "pltcl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpython3u AS 'return 1'
< error
| 42704 language "plpython3u" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'sql' AS 'SELECT 1'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'SQL' AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "SQL" AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "Lang_A" AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_b AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h() CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 57
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_h HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_h AS 'not valid'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_v HANDLER lp.h VALIDATOR plpgsql_validator
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_v AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 56
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 AS 'SELECT ''x''::text'
< error
| 42P13 return type mismatch in function declared to return integer
| detail: Actual return type is text.
| where: SQL function "f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 RETURN 1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE internal RENAME TO internal2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE internal2 AS 'no_such_symbol'
< error
| 42883 there is no built-in function named "no_such_symbol"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION lo
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| DO $$ BEGIN END $$
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_t $$ BEGIN END $$
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_a $$ BEGIN END $$
< error
| 0A000 language "lang_a" does not support inline code execution
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE no_such_language $$ BEGIN END $$
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP PROCEDURAL LANGUAGE lang_t
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE IF EXISTS no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE sql
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE plpgsql
< error
| 2BP01 cannot drop language plpgsql because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: function lp.fa() depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| DROP FUNCTION lp.fa()
< error
| 42883 function lp.fa() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h()
< error
| 2BP01 cannot drop function lp.h() because other objects depend on it
| detail: language lang_a depends on function lp.h()\nlanguage lang_t depends on function lp.h()\nlanguage lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll depends on function lp.h()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.v(oid)
< error
| 2BP01 cannot drop function lp.v(oid) because other objects depend on it
| detail: language lang_t depends on function lp.v(oid)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER PROCEDURAL LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_t
< error
| 42710 language "lang_t" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language RENAME TO lang_b
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO sql
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language OWNER TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| DROP OWNED BY lang_r
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: language lang_c depends on function plpgsql_call_handler()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_c AS 'x'
< error
| 42704 language "lang_c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| REASSIGN OWNED BY lang_r TO CURRENT_USER
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE lang_a IS 'a language'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE no_such_language IS 'a language'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_t TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_a TO lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE no_such_language TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE sql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE plpgsql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE c TO lang_r
< error
| 42809 language "c" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE lang_a FROM lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE no_such_language FROM lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE plpgsql
< error
| 55000 language plpgsql is already a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< error
| 55000 language lang_a is not a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_c AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DO $$BEGIN DROP LANGUAGE lang_a CASCADE; END$$
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: extension hstore depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP OWNED BY lang_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_pl
< ok 0 -
> exec
| CREATE PROCEDURE lp.p() LANGUAGE lang_pl AS 'BEGIN CREATE TABLE lp.made (a int); END'
< ok 0 -
> exec
| CALL lp.p()
< ok 0 -
> exec
| CREATE TABLE lp.made (a int)
< error
| 42P07 relation "made" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql; CREATE EXTENSION plpgsql; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a; CREATE LANGUAGE lang_a HANDLER lp.h; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRANSFORM FOR integer LANGUAGE no_such_language (FROM SQL WITH FUNCTION lp.i(internal))
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM IF EXISTS FOR integer LANGUAGE no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TRANSFORM FOR integer LANGUAGE no_such_language IS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -

== TestLanguages pg18#1
> exec
| CREATE ROLE lang_r
< ok 0 -
> exec
| CREATE SCHEMA lp
< ok 0 -
> exec
| CREATE FUNCTION lp.h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.i(internal) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_inline_handler'
< ok 0 -
> exec
| CREATE FUNCTION lp.v(oid) RETURNS void LANGUAGE c STRICT AS '$libdir/plpgsql', 'plpgsql_validator'
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| CREATE TRUSTED LANGUAGE lang_t HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll HANDLER lp.h
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_a HANDLER lp.h VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE lang_n HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql HANDLER lp.h
< error
| 42710 language "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE sql HANDLER lp.h
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE internal HANDLER lp.h
< error
| 42710 language "internal" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx HANDLER lp.h
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRUSTED PROCEDURAL LANGUAGE lang_n HANDLER lp.h INLINE lp.i VALIDATOR lp.v
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h NO VALIDATOR
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER now
< error
| 42809 function now must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.missing
< error
| 42883 function lp.missing() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER no_such_schema.h
< error
| 3F000 schema "no_such_schema" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.missing
< error
| 42883 function lp.missing(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h INLINE lp.v
< error
| 42883 function lp.v(internal) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.missing
< error
| 42883 function lp.missing(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER lp.h VALIDATOR lp.i
< error
| 42883 function lp.i(oid) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.plpgsql_call_handler() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET search_path = public, pg_catalog
< ok 0 -
> exec
| CREATE LANGUAGE lang_n HANDLER plpgsql_call_handler
< error
| 42809 function plpgsql_call_handler must return type language_handler
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_n
< error
| 0A000 extension "lang_n" is not available
| hint: The extension must first be installed on the system where PostgreSQL is running.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpgsql
< error
| 42710 extension "plpgsql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE OR REPLACE LANGUAGE plpgsql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_a
< error
| 0A000 extension "lang_a" is not available
| hint: The extension must first be installed on the system where PostgreSQL is running.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl
< error
| 58P01 could not load library "/usr/local/lib/postgresql/plperl.so": Error loading shared library libperl.so: No such file or directory (needed by /usr/local/lib/postgresql/plperl.so)
| where: SQL statement "CREATE FUNCTION plperl_call_handler() RETURNS language_handler\n  LANGUAGE c AS '$libdir/plperl'"\nextension script file "plperl--1.0.sql", near line 3
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plperl HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE plpython3u HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'anything'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_t AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperl AS 'return 1;'
< error
| 42704 language "plperl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plperlu AS 'return 1;'
< error
| 42704 language "plperlu" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE pltcl AS 'return 1'
< error
| 42704 language "pltcl" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpython3u AS 'return 1'
< error
| 42704 language "plpython3u" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'sql' AS 'SELECT 1'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE 'SQL' AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "SQL" AS 'SELECT 1'
< error
| 42704 language "SQL" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE "Lang_A" HANDLER lp.h
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE "Lang_A" AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_b AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h() CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< error
| 42704 language "lang_a" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 57
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_h HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_h AS 'not valid'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE LANGUAGE lang_v HANDLER lp.h VALIDATOR plpgsql_validator
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_v AS 'not valid'
< error
| 42601 syntax error at or near "not"
| position: 56
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 AS 'SELECT ''x''::text'
< error
| 42P13 return type mismatch in function declared to return integer
| detail: Actual return type is text.
| where: SQL function "f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO sql2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE sql2 RETURN 1
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE internal RENAME TO internal2
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE internal2 AS 'no_such_symbol'
< error
| 42883 there is no built-in function named "no_such_symbol"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE EXTENSION lo
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE no_such_language AS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| DO $$ BEGIN END $$
< error
| 42704 language "plpgsql" does not exist
| hint: Use CREATE EXTENSION to load the language into the database.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_t $$ BEGIN END $$
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE lang_a $$ BEGIN END $$
< error
| 0A000 language "lang_a" does not support inline code execution
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DO LANGUAGE no_such_language $$ BEGIN END $$
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP PROCEDURAL LANGUAGE lang_t
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE IF EXISTS no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE sql
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE plpgsql
< error
| 2BP01 cannot drop language plpgsql because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: function lp.fa() depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION lp.fa() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| DROP FUNCTION lp.fa()
< error
| 42883 function lp.fa() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because extension plpgsql requires it
| hint: You can drop extension plpgsql instead.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.h()
< error
| 2BP01 cannot drop function lp.h() because other objects depend on it
| detail: language lang_a depends on function lp.h()\nlanguage lang_t depends on function lp.h()\nlanguage lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll depends on function lp.h()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP FUNCTION lp.v(oid)
< error
| 2BP01 cannot drop function lp.v(oid) because other objects depend on it
| detail: language lang_t depends on function lp.v(oid)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER PROCEDURAL LANGUAGE lang_a RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lang_t
< error
| 42710 language "lang_t" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllx
< error
| 42710 language "lllllllllllllllllllllllllllllllllllllllllllllllllllllllllllllll" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language RENAME TO lang_b
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql RENAME TO lang_b
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a RENAME TO sql
< error
| 42710 language "sql" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE no_such_language OWNER TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO no_such_role
< error
| 42704 role "no_such_role" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE sql OWNER TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| DROP OWNED BY lang_r
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop desired object(s) because other objects depend on them
| detail: language lang_c depends on function plpgsql_call_handler()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE FUNCTION lp.f() RETURNS int LANGUAGE lang_c AS 'x'
< error
| 42704 language "lang_c" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| REASSIGN OWNED BY lang_r TO CURRENT_USER
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
< error
| 42710 language "lang_a" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE lang_a IS 'a language'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON LANGUAGE no_such_language IS 'a language'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_t TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE lang_a TO lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE no_such_language TO lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE sql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE plpgsql TO lang_r
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| GRANT USAGE ON LANGUAGE c TO lang_r
< error
| 42809 language "c" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE lang_a FROM lang_r
< error
| 42809 language "lang_a" is not trusted
| detail: GRANT and REVOKE are not allowed on untrusted languages, because only superusers can use untrusted languages.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| REVOKE USAGE ON LANGUAGE no_such_language FROM lang_r
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE plpgsql
< error
| 55000 language plpgsql is already a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE lang_a
< error
| 55000 language lang_a is not a member of extension "plpgsql"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql DROP LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE sql
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< error
| 2BP01 cannot drop language sql because it is required by the database system
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE LANGUAGE lang_a HANDLER lp.h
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_c AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER EXTENSION plpgsql ADD LANGUAGE lang_a
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP EXTENSION plpgsql CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DO $$BEGIN DROP LANGUAGE lang_a CASCADE; END$$
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP LANGUAGE lang_a
< error
| 2BP01 cannot drop language lang_a because other objects depend on it
| detail: extension hstore depends on language lang_a
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE ROLE lang_s SUPERUSER
< ok 0 -
> exec
| SET ROLE lang_s
< ok 0 -
> exec
| DROP EXTENSION plpgsql
< ok 0 -
> exec
| CREATE EXTENSION plpgsql
< ok 0 -
> exec
| RESET ROLE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| CREATE LANGUAGE lang_c HANDLER plpgsql_call_handler
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD LANGUAGE lang_c
< ok 0 -
> exec
| DROP OWNED BY lang_s CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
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
| ALTER LANGUAGE lang_a OWNER TO lang_r
< ok 0 -
> exec
| CREATE FUNCTION lp.g() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ALTER EXTENSION hstore ADD FUNCTION lp.g()
< ok 0 -
> exec
| DROP OWNED BY lang_r CASCADE
< ok 0 -
> exec
| CREATE EXTENSION hstore
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER LANGUAGE plpgsql RENAME TO lang_pl
< ok 0 -
> exec
| CREATE PROCEDURE lp.p() LANGUAGE lang_pl AS 'BEGIN CREATE TABLE lp.made (a int); END'
< ok 0 -
> exec
| CALL lp.p()
< ok 0 -
> exec
| CREATE TABLE lp.made (a int)
< error
| 42P07 relation "made" already exists
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP EXTENSION plpgsql; CREATE EXTENSION plpgsql; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE plpgsql AS 'BEGIN RETURN 1; END'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP LANGUAGE lang_a; CREATE LANGUAGE lang_a HANDLER lp.h; CREATE OR REPLACE FUNCTION lp.f() RETURNS int LANGUAGE lang_a AS 'x'
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TRANSFORM FOR integer LANGUAGE no_such_language (FROM SQL WITH FUNCTION lp.i(internal))
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| DROP TRANSFORM IF EXISTS FOR integer LANGUAGE no_such_language
< ok 0 -
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| COMMENT ON TRANSFORM FOR integer LANGUAGE no_such_language IS 'x'
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER EXTENSION plpgsql ADD TRANSFORM FOR integer LANGUAGE no_such_language
< error
| 42704 language "no_such_language" does not exist
> exec
| ROLLBACK
< ok 0 -
