-- pin: default pingcap/tidb:v8.5.5 sha256:f2178ff6cd26f190c64a92cf867148ec6ee6fa31e214cc402bfbbb6bf5f70f26 v8.5.5

== TestParseSessionOracle default#1
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 4
< error
| 1105 HY000 ERROR 1231 (42000): Variable 'sql_mode' can't be set to the value of '4'
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …line 1 column 17 near ""t" (a INT)" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 262144
< error
| 1105 HY000 ERROR 1231 (42000): Variable 'sql_mode' can't be set to the value of '262144'
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …line 1 column 17 near ""t" (a INT)" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 8
< error
| 1105 HY000 ERROR 1231 (42000): Variable 'sql_mode' can't be set to the value of '8'
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …line 1 column 17 near ""t" (a INT)" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| 1064 42000 …line 1 column 18 near ""t2" (a INT)" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| 1064 42000 …line 1 column 18 near ""t2" (a INT)" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| 1064 42000 …line 1 column 17 near ""t" (a INT)" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = 'a'
< error
| 1105 HY000 ERROR 1231 (42000): Variable 'sql_mode' can't be set to the value of 'A'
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SET sql_mode = ' traditional'
< error
| 1105 HY000 ERROR 1231 (42000): Variable 'sql_mode' can't be set to the value of ' TRADITIONAL'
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| 1064 42000 …line 1 column 17 near ""t" (a INT)" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET GLOBAL sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …line 1 column 17 near ""t" (a INT)" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET @@global.sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE "t" (a INT)
< error
| 1064 42000 …line 1 column 17 near ""t" (a INT)" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET GLOBAL max_connections = DEFAULT, sql_mode = 'ANSI_QUOTES'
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE t (a INT COMMENT "c")
< error
| 1064 42000 …line 1 column 34 near ""c")" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE t (a VARCHAR(10) DEFAULT "x")
< error
| 1064 42000 …line 1 column 43 near ")" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE /*!50000 "a\" */ (c INT);
< error
| 1064 42000 …line 1 column 39 near ""a\" */ (c INT);" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  SELECT "count"(*)
< error
| 1064 42000 …line 1 column 17 near "*)" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE TABLE t (a INT) ROW_FORMAT = "DYNAMIC"
< error
| 1064 42000 …line 1 column 46 near ""DYNAMIC"" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| CREATE TABLE t (a INT) ROW_FORMAT = `DYNAMIC`
< error
| 1064 42000 …line 1 column 45 near "`DYNAMIC`" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET GLOBAL foreign_key_checks = 1, sql_mode = 'ANSI_QUOTES'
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 'ANSI_QUOTES'
< ok 0 0
> exec
|  CREATE USER 'u' "@localhost"
< error
| 1064 42000 …line 1 column 29 near ""@localhost"" 
> exec
| SET GLOBAL sql_mode = DEFAULT
< ok 0 0
> exec
| SET sql_mode = DEFAULT
< ok 0 0
> exec
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 'DB2'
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
< ok 0 0
> exec
| SET sql_mode = 'MAXDB'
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
| DROP DATABASE IF EXISTS parse_session_oracle
< ok 0 0
> exec
| CREATE DATABASE parse_session_oracle
< ok 0 0
> exec
| USE parse_session_oracle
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
