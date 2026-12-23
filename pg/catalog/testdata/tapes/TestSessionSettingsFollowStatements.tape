-- pin: pg12 postgres:12.22-alpine sha256:7c8f4870583184ebadf7f17a6513620aac5f365a7938dc6a6911c1d5df2f481a REL_12_22
-- pin: pg13 postgres:13.23-alpine sha256:fb9065b6e3e213bdc07edd372a5b2a26245840b7fb65d1fd8b6700106d51805c REL_13_23
-- pin: pg14 postgres:14.25-alpine sha256:14078c4aa0db8e2e8492866138cafd796fc39afd5ecb5b1c6f26a912b07529f5 REL_14_25
-- pin: pg15 postgres:15.20-alpine sha256:5cb339462bde5e6b617acedf6c2a3008f3aadc44a3c0507dd22226ee1279aee8 REL_15_20
-- pin: pg16 postgres:16.16-alpine sha256:0adbf25a9e96d38823bb813f3ac0ed41fadb665c88f1df7fe6dbfb060cbdc106 REL_16_16
-- pin: pg17 postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12
-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestSessionSettingsFollowStatements pg12#1
> exec
| CREATE FUNCTION guc_seq() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| DISCARD ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET work_mem
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "default_transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| default_transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config('work_mem', '8MB', false)
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config(name, '8MB', false) FROM pg_settings WHERE name = 'work_mem'
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "maintenance_work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| maintenance_work_mem=64MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET TIME ZONE INTERVAL '+05:30' HOUR TO MINUTE
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "TimeZone" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| TimeZone=<+05:30>-05:30
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d AS SELECT 1 AS a; UPDATE guc_d SET a = length(set_config('work_mem', '8MB', false)); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE PROCEDURE guc_p(x int) LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| CALL guc_p(1)
< ok 0 -
> exec
| DROP PROCEDURE guc_p(int)
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_f() RETURNS text LANGUAGE sql AS $$ SELECT set_config('work_mem', '8MB', false) $$
< ok 0 -
> exec
| SELECT guc_f()
< ok 1 -
> exec
| DROP FUNCTION guc_f()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE TABLE guc_t (a int)
< ok 0 -
> exec
| CREATE FUNCTION guc_trg() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); RETURN NEW; END $$
< ok 0 -
> exec
| CREATE TRIGGER guc_trg BEFORE INSERT ON guc_t FOR EACH ROW EXECUTE FUNCTION guc_trg()
< ok 0 -
> exec
| INSERT INTO guc_t VALUES (1)
< ok 1 -
> exec
| DROP TABLE guc_t
< ok 0 -
> exec
| DROP FUNCTION guc_trg()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE VIEW guc_v AS SELECT set_config('work_mem', '8MB', false) AS v
< ok 0 -
> exec
| SELECT * FROM guc_v
< ok 1 -
> exec
| DROP VIEW guc_v
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d (a int); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_one() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$
< ok 0 -
> exec
| SELECT guc_one()
< ok 1 -
> exec
| DROP FUNCTION guc_one()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| DROP FUNCTION guc_h()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -

== TestSessionSettingsFollowStatements pg13#1
> exec
| CREATE FUNCTION guc_seq() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| DISCARD ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET work_mem
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "default_transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| default_transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config('work_mem', '8MB', false)
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config(name, '8MB', false) FROM pg_settings WHERE name = 'work_mem'
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "maintenance_work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| maintenance_work_mem=64MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET TIME ZONE INTERVAL '+05:30' HOUR TO MINUTE
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "TimeZone" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| TimeZone=<+05:30>-05:30
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d AS SELECT 1 AS a; UPDATE guc_d SET a = length(set_config('work_mem', '8MB', false)); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE PROCEDURE guc_p(x int) LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| CALL guc_p(1)
< ok 0 -
> exec
| DROP PROCEDURE guc_p(int)
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_f() RETURNS text LANGUAGE sql AS $$ SELECT set_config('work_mem', '8MB', false) $$
< ok 0 -
> exec
| SELECT guc_f()
< ok 1 -
> exec
| DROP FUNCTION guc_f()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE TABLE guc_t (a int)
< ok 0 -
> exec
| CREATE FUNCTION guc_trg() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); RETURN NEW; END $$
< ok 0 -
> exec
| CREATE TRIGGER guc_trg BEFORE INSERT ON guc_t FOR EACH ROW EXECUTE FUNCTION guc_trg()
< ok 0 -
> exec
| INSERT INTO guc_t VALUES (1)
< ok 1 -
> exec
| DROP TABLE guc_t
< ok 0 -
> exec
| DROP FUNCTION guc_trg()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE VIEW guc_v AS SELECT set_config('work_mem', '8MB', false) AS v
< ok 0 -
> exec
| SELECT * FROM guc_v
< ok 1 -
> exec
| DROP VIEW guc_v
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d (a int); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_one() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$
< ok 0 -
> exec
| SELECT guc_one()
< ok 1 -
> exec
| DROP FUNCTION guc_one()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| DROP FUNCTION guc_h()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -

== TestSessionSettingsFollowStatements pg14#1
> exec
| CREATE FUNCTION guc_seq() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| DISCARD ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET work_mem
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "default_transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| default_transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config('work_mem', '8MB', false)
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config(name, '8MB', false) FROM pg_settings WHERE name = 'work_mem'
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "maintenance_work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| maintenance_work_mem=64MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET TIME ZONE INTERVAL '+05:30' HOUR TO MINUTE
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "TimeZone" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| TimeZone=<+05:30>-05:30
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d AS SELECT 1 AS a; UPDATE guc_d SET a = length(set_config('work_mem', '8MB', false)); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE PROCEDURE guc_p(x int) LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| CALL guc_p(1)
< ok 0 -
> exec
| DROP PROCEDURE guc_p(int)
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_f() RETURNS text LANGUAGE sql AS $$ SELECT set_config('work_mem', '8MB', false) $$
< ok 0 -
> exec
| SELECT guc_f()
< ok 1 -
> exec
| DROP FUNCTION guc_f()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE TABLE guc_t (a int)
< ok 0 -
> exec
| CREATE FUNCTION guc_trg() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); RETURN NEW; END $$
< ok 0 -
> exec
| CREATE TRIGGER guc_trg BEFORE INSERT ON guc_t FOR EACH ROW EXECUTE FUNCTION guc_trg()
< ok 0 -
> exec
| INSERT INTO guc_t VALUES (1)
< ok 1 -
> exec
| DROP TABLE guc_t
< ok 0 -
> exec
| DROP FUNCTION guc_trg()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE VIEW guc_v AS SELECT set_config('work_mem', '8MB', false) AS v
< ok 0 -
> exec
| SELECT * FROM guc_v
< ok 1 -
> exec
| DROP VIEW guc_v
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d (a int); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_one() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$
< ok 0 -
> exec
| SELECT guc_one()
< ok 1 -
> exec
| DROP FUNCTION guc_one()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| DROP FUNCTION guc_h()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -

== TestSessionSettingsFollowStatements pg15#1
> exec
| CREATE FUNCTION guc_seq() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| DISCARD ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET work_mem
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "default_transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| default_transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config('work_mem', '8MB', false)
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config(name, '8MB', false) FROM pg_settings WHERE name = 'work_mem'
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "maintenance_work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| maintenance_work_mem=64MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET TIME ZONE INTERVAL '+05:30' HOUR TO MINUTE
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "TimeZone" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| TimeZone=<+05:30>-05:30
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d AS SELECT 1 AS a; UPDATE guc_d SET a = length(set_config('work_mem', '8MB', false)); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE PROCEDURE guc_p(x int) LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| CALL guc_p(1)
< ok 0 -
> exec
| DROP PROCEDURE guc_p(int)
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_f() RETURNS text LANGUAGE sql AS $$ SELECT set_config('work_mem', '8MB', false) $$
< ok 0 -
> exec
| SELECT guc_f()
< ok 1 -
> exec
| DROP FUNCTION guc_f()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE TABLE guc_t (a int)
< ok 0 -
> exec
| CREATE FUNCTION guc_trg() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); RETURN NEW; END $$
< ok 0 -
> exec
| CREATE TRIGGER guc_trg BEFORE INSERT ON guc_t FOR EACH ROW EXECUTE FUNCTION guc_trg()
< ok 0 -
> exec
| INSERT INTO guc_t VALUES (1)
< ok 1 -
> exec
| DROP TABLE guc_t
< ok 0 -
> exec
| DROP FUNCTION guc_trg()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE VIEW guc_v AS SELECT set_config('work_mem', '8MB', false) AS v
< ok 0 -
> exec
| SELECT * FROM guc_v
< ok 1 -
> exec
| DROP VIEW guc_v
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d (a int); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_one() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$
< ok 0 -
> exec
| SELECT guc_one()
< ok 1 -
> exec
| DROP FUNCTION guc_one()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| DROP FUNCTION guc_h()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -

== TestSessionSettingsFollowStatements pg16#1
> exec
| CREATE FUNCTION guc_seq() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| DISCARD ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET work_mem
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "default_transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| default_transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config('work_mem', '8MB', false)
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config(name, '8MB', false) FROM pg_settings WHERE name = 'work_mem'
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "maintenance_work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| maintenance_work_mem=64MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET TIME ZONE INTERVAL '+05:30' HOUR TO MINUTE
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "TimeZone" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| TimeZone=<+05:30>-05:30
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d AS SELECT 1 AS a; UPDATE guc_d SET a = length(set_config('work_mem', '8MB', false)); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE PROCEDURE guc_p(x int) LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| CALL guc_p(1)
< ok 0 -
> exec
| DROP PROCEDURE guc_p(int)
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_f() RETURNS text LANGUAGE sql AS $$ SELECT set_config('work_mem', '8MB', false) $$
< ok 0 -
> exec
| SELECT guc_f()
< ok 1 -
> exec
| DROP FUNCTION guc_f()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE TABLE guc_t (a int)
< ok 0 -
> exec
| CREATE FUNCTION guc_trg() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); RETURN NEW; END $$
< ok 0 -
> exec
| CREATE TRIGGER guc_trg BEFORE INSERT ON guc_t FOR EACH ROW EXECUTE FUNCTION guc_trg()
< ok 0 -
> exec
| INSERT INTO guc_t VALUES (1)
< ok 1 -
> exec
| DROP TABLE guc_t
< ok 0 -
> exec
| DROP FUNCTION guc_trg()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE VIEW guc_v AS SELECT set_config('work_mem', '8MB', false) AS v
< ok 0 -
> exec
| SELECT * FROM guc_v
< ok 1 -
> exec
| DROP VIEW guc_v
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d (a int); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_one() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$
< ok 0 -
> exec
| SELECT guc_one()
< ok 1 -
> exec
| DROP FUNCTION guc_one()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| DROP FUNCTION guc_h()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -

== TestSessionSettingsFollowStatements pg17#1
> exec
| CREATE FUNCTION guc_seq() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| DISCARD ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET work_mem
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "default_transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| default_transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config('work_mem', '8MB', false)
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config(name, '8MB', false) FROM pg_settings WHERE name = 'work_mem'
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "maintenance_work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| maintenance_work_mem=64MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET TIME ZONE INTERVAL '+05:30' HOUR TO MINUTE
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "TimeZone" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| TimeZone=<+05:30>-05:30
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d AS SELECT 1 AS a; UPDATE guc_d SET a = length(set_config('work_mem', '8MB', false)); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE PROCEDURE guc_p(x int) LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| CALL guc_p(1)
< ok 0 -
> exec
| DROP PROCEDURE guc_p(int)
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_f() RETURNS text LANGUAGE sql AS $$ SELECT set_config('work_mem', '8MB', false) $$
< ok 0 -
> exec
| SELECT guc_f()
< ok 1 -
> exec
| DROP FUNCTION guc_f()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE TABLE guc_t (a int)
< ok 0 -
> exec
| CREATE FUNCTION guc_trg() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); RETURN NEW; END $$
< ok 0 -
> exec
| CREATE TRIGGER guc_trg BEFORE INSERT ON guc_t FOR EACH ROW EXECUTE FUNCTION guc_trg()
< ok 0 -
> exec
| INSERT INTO guc_t VALUES (1)
< ok 1 -
> exec
| DROP TABLE guc_t
< ok 0 -
> exec
| DROP FUNCTION guc_trg()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE VIEW guc_v AS SELECT set_config('work_mem', '8MB', false) AS v
< ok 0 -
> exec
| SELECT * FROM guc_v
< ok 1 -
> exec
| DROP VIEW guc_v
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d (a int); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_one() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$
< ok 0 -
> exec
| SELECT guc_one()
< ok 1 -
> exec
| DROP FUNCTION guc_one()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| DROP FUNCTION guc_h()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -

== TestSessionSettingsFollowStatements pg18#1
> exec
| CREATE FUNCTION guc_seq() RETURNS int LANGUAGE sql AS 'SELECT 1'
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| DISCARD ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET work_mem = '8MB'
< ok 0 -
> exec
| RESET work_mem
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "default_transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| default_transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET SESSION CHARACTERISTICS AS TRANSACTION ISOLATION LEVEL REPEATABLE READ
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "transaction_isolation" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| transaction_isolation=repeatable read
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config('work_mem', '8MB', false)
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SELECT set_config(name, '8MB', false) FROM pg_settings WHERE name = 'work_mem'
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "maintenance_work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| maintenance_work_mem=64MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| SET TIME ZONE INTERVAL '+05:30' HOUR TO MINUTE
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "TimeZone" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| TimeZone=<+05:30>-05:30
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d AS SELECT 1 AS a; UPDATE guc_d SET a = length(set_config('work_mem', '8MB', false)); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE PROCEDURE guc_p(x int) LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| CALL guc_p(1)
< ok 0 -
> exec
| DROP PROCEDURE guc_p(int)
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_f() RETURNS text LANGUAGE sql AS $$ SELECT set_config('work_mem', '8MB', false) $$
< ok 0 -
> exec
| SELECT guc_f()
< ok 1 -
> exec
| DROP FUNCTION guc_f()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE TABLE guc_t (a int)
< ok 0 -
> exec
| CREATE FUNCTION guc_trg() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); RETURN NEW; END $$
< ok 0 -
> exec
| CREATE TRIGGER guc_trg BEFORE INSERT ON guc_t FOR EACH ROW EXECUTE FUNCTION guc_trg()
< ok 0 -
> exec
| INSERT INTO guc_t VALUES (1)
< ok 1 -
> exec
| DROP TABLE guc_t
< ok 0 -
> exec
| DROP FUNCTION guc_trg()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE VIEW guc_v AS SELECT set_config('work_mem', '8MB', false) AS v
< ok 0 -
> exec
| SELECT * FROM guc_v
< ok 1 -
> exec
| DROP VIEW guc_v
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=8MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| DO $$ BEGIN CREATE TABLE guc_d (a int); DROP TABLE guc_d; END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_one() RETURNS int LANGUAGE plpgsql AS $$ BEGIN RETURN 1; END $$
< ok 0 -
> exec
| SELECT guc_one()
< ok 1 -
> exec
| DROP FUNCTION guc_one()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE FUNCTION guc_h() RETURNS language_handler LANGUAGE c AS '$libdir/plpgsql', 'plpgsql_call_handler'
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| DROP FUNCTION guc_h()
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
> exec
| CREATE OR REPLACE FUNCTION guc_set() RETURNS void LANGUAGE plpgsql AS $$ BEGIN PERFORM set_config('work_mem', '8MB', false); END $$
< ok 0 -
> exec
| SELECT 1
< ok 1 -
> exec
| ALTER FUNCTION guc_seq() SET "work_mem" FROM CURRENT
< ok 0 -
> query
| SELECT proconfig[1] FROM pg_proc WHERE proname = 'guc_seq'
< result
< column "proconfig" "TEXT"
< row
: string
| work_mem=4MB
> exec
| RESET ALL
< ok 0 -
> exec
| ALTER FUNCTION guc_seq() RESET ALL
< ok 0 -
