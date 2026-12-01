-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12

== TestContainerSequenceRangeMigration default#1
> exec
| DROP SCHEMA IF EXISTS "test_1" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_1"
< ok 0 -
> exec
| SET search_path TO "test_1", public;
| CREATE SEQUENCE s;
< ok 0 -
> exec
| SET search_path TO "test_1";
| ALTER SEQUENCE "s" INCREMENT BY 1;
| SELECT setval('"s"', 10, false) FROM "s" WHERE last_value < 10;
| ALTER SEQUENCE "s"
|     MINVALUE 10
|     START WITH 10
< ok 0 -
> query
| SELECT nextval('test_1.s')::text
< result
< column "nextval" "TEXT"
< row
: string
| 10
> exec
| DROP SCHEMA IF EXISTS "test_1" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_2" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_2"
< ok 0 -
> exec
| SET search_path TO "test_2", public;
| CREATE SEQUENCE s;SELECT nextval('s') FROM generate_series(1, 3);
< ok 3 -
> exec
| SET search_path TO "test_2";
| ALTER SEQUENCE "s" INCREMENT BY 1;
| SELECT setval('"s"', 10, false) FROM "s" WHERE last_value < 10;
| ALTER SEQUENCE "s"
|     MINVALUE 10
|     START WITH 10
< ok 0 -
> query
| SELECT nextval('test_2.s')::text
< result
< column "nextval" "TEXT"
< row
: string
| 10
> exec
| DROP SCHEMA IF EXISTS "test_2" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_3" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_3"
< ok 0 -
> exec
| SET search_path TO "test_3", public;
| CREATE SEQUENCE s;SELECT nextval('s') FROM generate_series(1, 20);
< ok 20 -
> exec
| SET search_path TO "test_3";
| ALTER SEQUENCE "s" INCREMENT BY 1;
| SELECT setval('"s"', 10, false) FROM "s" WHERE last_value < 10;
| ALTER SEQUENCE "s"
|     MINVALUE 10
|     START WITH 10
< ok 0 -
> query
| SELECT nextval('test_3.s')::text
< result
< column "nextval" "TEXT"
< row
: string
| 21
> exec
| DROP SCHEMA IF EXISTS "test_3" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_4" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_4"
< ok 0 -
> exec
| SET search_path TO "test_4", public;
| CREATE SEQUENCE s INCREMENT -1;SELECT nextval('s') FROM generate_series(1, 3);
< ok 3 -
> exec
| SET search_path TO "test_4";
| ALTER SEQUENCE "s" INCREMENT BY -1;
| SELECT setval('"s"', -10, false) FROM "s" WHERE last_value > -10;
| ALTER SEQUENCE "s"
|     MAXVALUE -10
|     START WITH -10
< ok 0 -
> query
| SELECT nextval('test_4.s')::text
< result
< column "nextval" "TEXT"
< row
: string
| -10
> exec
| DROP SCHEMA IF EXISTS "test_4" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_5" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_5"
< ok 0 -
> exec
| SET search_path TO "test_5", public;
| CREATE SEQUENCE s MAXVALUE 5;SELECT nextval('s') FROM generate_series(1, 2);
< ok 2 -
> exec
| SET search_path TO "test_5";
| ALTER SEQUENCE "s"
|     MINVALUE 10
|     MAXVALUE 20
|     START WITH 10
|     RESTART WITH 10
< ok 0 -
> query
| SELECT nextval('test_5.s')::text
< result
< column "nextval" "TEXT"
< row
: string
| 10
> exec
| DROP SCHEMA IF EXISTS "test_5" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_6" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_6"
< ok 0 -
> exec
| SET search_path TO "test_6", public;
| CREATE SEQUENCE s;SELECT nextval('s') FROM generate_series(1, 3);
< ok 3 -
> exec
| SET search_path TO "test_6";
| ALTER SEQUENCE "s"
|     INCREMENT BY -1
|     MINVALUE -9223372036854775808
|     MAXVALUE -1
|     START WITH -1
|     RESTART WITH -1
< ok 0 -
> query
| SELECT nextval('test_6.s')::text
< result
< column "nextval" "TEXT"
< row
: string
| -1
> exec
| DROP SCHEMA IF EXISTS "test_6" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_7" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_7"
< ok 0 -
> exec
| SET search_path TO "test_7", public;
| CREATE TABLE t (id int GENERATED ALWAYS AS IDENTITY, v int);INSERT INTO t (v) VALUES (1), (2);
< ok 2 -
> exec
| SET search_path TO "test_7";
| ALTER TABLE t ALTER COLUMN id SET INCREMENT BY 1;
| SELECT setval('"t_id_seq"', 10, false) FROM "t_id_seq" WHERE last_value < 10;
| ALTER TABLE t ALTER COLUMN id SET MINVALUE 10 SET START WITH 10
< ok 0 -
> query
| SELECT nextval('test_7.t_id_seq')::text
< result
< column "nextval" "TEXT"
< row
: string
| 10
> exec
| DROP SCHEMA IF EXISTS "test_7" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_8" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_8"
< ok 0 -
> exec
| SET search_path TO "test_8", public;
| CREATE TABLE t (id int GENERATED ALWAYS AS IDENTITY (MAXVALUE 5), v int);INSERT INTO t (v) VALUES (1);
< ok 1 -
> exec
| SET search_path TO "test_8";
| ALTER TABLE t ALTER COLUMN id SET MINVALUE 10 SET MAXVALUE 20 SET START WITH 10 RESTART WITH 10
< ok 0 -
> query
| SELECT nextval('test_8.t_id_seq')::text
< result
< column "nextval" "TEXT"
< row
: string
| 10
> exec
| DROP SCHEMA IF EXISTS "test_8" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_9" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_9"
< ok 0 -
> exec
| SET search_path TO "test_9", public;
| CREATE SEQUENCE s MAXVALUE 100;SELECT setval('s', 50);
< ok 1 -
> exec
| SET search_path TO "test_9";
| ALTER SEQUENCE "s"
|     MAXVALUE 20
< error
| 22023 RESTART value (50) cannot be greater than MAXVALUE (20)
> exec
| DROP SCHEMA IF EXISTS "test_9" CASCADE
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_10" CASCADE
< ok 0 -
> exec
| CREATE SCHEMA "test_10"
< ok 0 -
> exec
| SET search_path TO "test_10", public;
| CREATE SEQUENCE s;
< ok 0 -
> exec
| DROP SCHEMA IF EXISTS "test_10" CASCADE
< ok 0 -

== TestContainerSequenceRangeMigration/advance_holds_nextval default#1
> exec
| BEGIN;
| SET LOCAL search_path TO "test_10";
| ALTER SEQUENCE "s" INCREMENT BY 1;
| SELECT setval('"s"', 10, false) FROM "s" WHERE last_value < 10;
< ok 1 -
> exec
| ROLLBACK
< ok 0 -

== TestContainerSequenceRangeMigration/advance_holds_nextval default#2
> exec
| SET lock_timeout = '100ms';
| SELECT nextval('test_10.s')
< error
| 55P03 canceling statement due to lock timeout
