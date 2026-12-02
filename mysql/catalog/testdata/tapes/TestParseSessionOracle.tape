-- pin: default mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46

== TestParseSessionOracle default#1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE "t" ("a" INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI'
< ok 0 0
> exec
|  CREATE TABLE "t" ("a b" INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET @@session.sql_mode = 'ansi_quotes'
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = CONCAT(@@sql_mode, ',ANSI_QUOTES')
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 4
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET @m = 'ANSI_QUOTES', sql_mode = @m
< error
| 1231 42000 Variable 'sql_mode' can't be set to the value of 'NULL'
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …near '"t" (a INT)' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET NAMES utf8mb4, sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| /*!50003 SET sql_mode = 'ANSI_QUOTES' */
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = "ANSI_QUOTES"
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET @saved = @@sql_mode
< ok 0 0
> exec
|  SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
|  SET sql_mode = @saved
< ok 0 0
> exec
|  CREATE TABLE "t2" (a INT)
< error
| 1064 42000 …near '"t2" (a INT)' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET @saved = @@sql_mode
< ok 0 0
> exec
|  SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
|  SET sql_mode = @saved
< ok 0 0
> exec
|  CREATE TABLE t2 (a INT COMMENT "c")
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 2 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
|  SET sql_mode = DEFAULT
< ok 0 0
> exec
|  CREATE TABLE "t2" (a INT)
< error
| 1064 42000 …near '"t2" (a INT)' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = "TRADITIONAL"
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …near '"t" (a INT)' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = ('')
< ok 0 0
> exec
|  CREATE TABLE t (a INT COMMENT "c")
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES,STRICT_TRANS_TABLES'
< ok 0 0
> exec
|  SET sql_mode = REPLACE(@@sql_mode, 'ANSI_QUOTES', '')
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …near '"t" (a INT)' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES,BOGUS'
< error
| 1231 42000 Variable 'sql_mode' can't be set to the value of 'BOGUS'
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …near '"t" (a INT)' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = @never_set
< error
| 1231 42000 Variable 'sql_mode' can't be set to the value of 'NULL'
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET GLOBAL sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …near '"t" (a INT)' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET GLOBAL sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = DEFAULT
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET GLOBAL sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET @g = @@global.sql_mode
< ok 0 0
> exec
|  SET sql_mode = @g
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE t (a INT COMMENT "c")
< error
| 1064 42000 …near '"c")' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE t (a VARCHAR(10) DEFAULT "x")
< error
| 1064 42000 …near '"x")' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE "a""b" ("c\d" INT, "_utf8mb4" INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE /*!50000 "a\" */ (c INT);
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SELECT "count"(*)
< error
| 1064 42000 …near '*)' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE t (a INT) ROW_FORMAT = "DYNAMIC"
< error
| 1064 42000 …near '"DYNAMIC"' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET GLOBAL foreign_key_checks = 1, sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …near '"t" (a INT)' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET @"saved" = @@sql_mode
< ok 0 0
> exec
|  SET sql_mode = ''
< ok 0 0
> exec
|  SET sql_mode = @"saved"
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE USER 'u' "@localhost"
< error
| 1064 42000 …near '"@localhost"' at line 1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 0 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
|  SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE VIEW "v" AS SELECT "a" AS "b" FROM "t"
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 2 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| CREATE TABLE t (a INT)
< ok 0 0
> exec
|  SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TRIGGER "tr" BEFORE INSERT ON "t" FOR EACH ROW SET NEW."a" = 1
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_t_parse_session
< ok 1 0
> exec
| CREATE DATABASE omni_t_parse_session
< ok 1 0
> exec
| USE omni_t_parse_session
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
| CREATE PROCEDURE "p"()
| BEGIN
|   SET sql_mode = '';
|   SELECT "a" FROM "t";
| END
< ok 0 0
> exec
| CREATE TABLE "t" (a INT)
< ok 0 0
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
