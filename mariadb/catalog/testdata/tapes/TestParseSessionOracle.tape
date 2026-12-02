-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestParseSessionOracle default#1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET LOCAL sql_mode = 'ANSI_QUOTES'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 262144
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 8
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 2 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET @m = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = @m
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET @m = 'ANSI_QUOTES', sql_mode = @m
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = 'a'
< error
| 1231 42000 Variable 'sql_mode' can't be set to the value of 'a'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET @n = 0
< ok 0 0
> exec
|  SET sql_mode = CONCAT('ANSI_QUOTES', @n)
< error
| 1231 42000 Variable 'sql_mode' can't be set to the value of 'ANSI_QUOTES0'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET @n = 4
< ok 0 0
> exec
|  SET sql_mode = @n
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = CONCAT(4)
< error
| 1231 42000 Variable 'sql_mode' can't be set to the value of '4'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = CONCAT(4)
< error
| 1231 42000 Variable 'sql_mode' can't be set to the value of '4'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = ' traditional'
< error
| 1231 42000 Variable 'sql_mode' can't be set to the value of ' traditional'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = ''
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET @@global.sql_mode = 'ANSI_QUOTES'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET GLOBAL max_connections = DEFAULT, sql_mode = 'ANSI_QUOTES'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE t (a VARCHAR(10) DEFAULT "x")
< error
| 1054 42S22 Unknown column 'x' in 'DEFAULT'
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 2 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 'ORACLE'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 'MSSQL'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 'POSTGRESQL'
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET sql_mode = 512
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
< ok 0 0
> exec
| SET STATEMENT sql_mode = 'ANSI_QUOTES' FOR SELECT 1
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 0 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
| DROP DATABASE IF EXISTS omni_testparsesessionoracle
< ok 1 0
> exec
| CREATE DATABASE omni_testparsesessionoracle
< ok 1 0
> exec
| USE omni_testparsesessionoracle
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
