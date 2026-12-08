-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12

== TestReturningOldNewMatchPostgres17 default#1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = a + 1 RETURNING old.a; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 177
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = a + 1 RETURNING WITH (OLD AS o, NEW AS n) o.a + n.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 177
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = a + 1 RETURNING WITH (NEW AS n, OLD AS o) o.a + n.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 177
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS SETOF t BEGIN ATOMIC DELETE FROM t RETURNING old.*; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 172
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS SETOF t BEGIN ATOMIC UPDATE t x SET a = 1 RETURNING WITH (NEW AS "N e") "N e".*; END
< error
| 42601 syntax error at or near "WITH"
| position: 179
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS t BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old; END
< error
| 42703 column "old" does not exist
| position: 171
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC INSERT INTO t VALUES (1) RETURNING WITH (OLD AS old, NEW AS new) new.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 179
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC INSERT INTO t VALUES (1) ON CONFLICT DO NOTHING RETURNING old.a; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 202
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE RETURNING WITH (OLD AS o) o.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 213
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT VALUES (u.a) RETURNING old.a, new.a; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 230
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC MERGE INTO t USING u AS old ON t.a = old.a WHEN MATCHED THEN UPDATE SET b = 'q' RETURNING old.c; END
< ok 0 -
> query
| SELECT 'function ' || p.proname, pg_catalog.pg_get_functiondef(p.oid)
| 		FROM pg_catalog.pg_proc p
| 		WHERE p.pronamespace = 'public'::pg_catalog.regnamespace AND p.prosqlbody IS NOT NULL
| 		UNION ALL
| 		SELECT 'rule ' || r.rulename, pg_catalog.pg_get_ruledef(r.oid)
| 		FROM pg_catalog.pg_rewrite r JOIN pg_catalog.pg_class c ON c.oid = r.ev_class
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND r.rulename <> '_RETURN'
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< column "pg_get_functiondef" "TEXT"
< row
: string
| function f
: string
| CREATE OR REPLACE FUNCTION public.f()
|  RETURNS text
|  LANGUAGE sql
| BEGIN ATOMIC
|  MERGE INTO t
|     USING u old
|     ON (t.a = old.a)
|     WHEN MATCHED
|      THEN UPDATE SET b = 'q'::text
|    RETURNING old.c;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE RETURNING WITH (OLD AS u) u.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 213
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (NEW AS old) old.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 173
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (OLD AS "select") "select".b; END
< error
| 42601 syntax error at or near "WITH"
| position: 174
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING (SELECT old.a); END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 181
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS SETOF int BEGIN ATOMIC WITH x AS (UPDATE t SET a = 1 RETURNING old.a) SELECT * FROM x; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 190
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old.a; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 174
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE TABLE old (a int, x text); CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE old SET a = 1 RETURNING old.x; END
< ok 0 -
> query
| SELECT 'function ' || p.proname, pg_catalog.pg_get_functiondef(p.oid)
| 		FROM pg_catalog.pg_proc p
| 		WHERE p.pronamespace = 'public'::pg_catalog.regnamespace AND p.prosqlbody IS NOT NULL
| 		UNION ALL
| 		SELECT 'rule ' || r.rulename, pg_catalog.pg_get_ruledef(r.oid)
| 		FROM pg_catalog.pg_rewrite r JOIN pg_catalog.pg_class c ON c.oid = r.ev_class
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND r.rulename <> '_RETURN'
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< column "pg_get_functiondef" "TEXT"
< row
: string
| function f
: string
| CREATE OR REPLACE FUNCTION public.f()
|  RETURNS text
|  LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE old SET a = 1
|    RETURNING old.x;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t AS old SET a = 1 RETURNING old.a; END
< ok 0 -
> query
| SELECT 'function ' || p.proname, pg_catalog.pg_get_functiondef(p.oid)
| 		FROM pg_catalog.pg_proc p
| 		WHERE p.pronamespace = 'public'::pg_catalog.regnamespace AND p.prosqlbody IS NOT NULL
| 		UNION ALL
| 		SELECT 'rule ' || r.rulename, pg_catalog.pg_get_ruledef(r.oid)
| 		FROM pg_catalog.pg_rewrite r JOIN pg_catalog.pg_class c ON c.oid = r.ev_class
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND r.rulename <> '_RETURN'
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< column "pg_get_functiondef" "TEXT"
< row
: string
| function f
: string
| CREATE OR REPLACE FUNCTION public.f()
|  RETURNS integer
|  LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t AS old SET a = 1
|    RETURNING old.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE t SET a = 1 FROM u AS new RETURNING new.c; END
< ok 0 -
> query
| SELECT 'function ' || p.proname, pg_catalog.pg_get_functiondef(p.oid)
| 		FROM pg_catalog.pg_proc p
| 		WHERE p.pronamespace = 'public'::pg_catalog.regnamespace AND p.prosqlbody IS NOT NULL
| 		UNION ALL
| 		SELECT 'rule ' || r.rulename, pg_catalog.pg_get_ruledef(r.oid)
| 		FROM pg_catalog.pg_rewrite r JOIN pg_catalog.pg_class c ON c.oid = r.ev_class
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND r.rulename <> '_RETURN'
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< column "pg_get_functiondef" "TEXT"
< row
: string
| function f
: string
| CREATE OR REPLACE FUNCTION public.f()
|  RETURNS text
|  LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|     FROM u new
|    RETURNING new.c;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION old() RETURNS SETOF t LANGUAGE sql AS 'SELECT * FROM t'; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE u SET a = 0 FROM old() RETURNING old.b; END
< ok 0 -
> query
| SELECT 'function ' || p.proname, pg_catalog.pg_get_functiondef(p.oid)
| 		FROM pg_catalog.pg_proc p
| 		WHERE p.pronamespace = 'public'::pg_catalog.regnamespace AND p.prosqlbody IS NOT NULL
| 		UNION ALL
| 		SELECT 'rule ' || r.rulename, pg_catalog.pg_get_ruledef(r.oid)
| 		FROM pg_catalog.pg_rewrite r JOIN pg_catalog.pg_class c ON c.oid = r.ev_class
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND r.rulename <> '_RETURN'
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< column "pg_get_functiondef" "TEXT"
< row
: string
| function f
: string
| CREATE OR REPLACE FUNCTION public.f()
|  RETURNS text
|  LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE u SET a = 0
|     FROM old() old(a, b)
|    RETURNING old.b;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION old() RETURNS SETOF t LANGUAGE sql AS 'SELECT * FROM t'; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE u SET a = 0 FROM old() RETURNING WITH (OLD AS old) old.b; END
< error
| 42601 syntax error at or near "WITH"
| position: 258
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE u SET a = 0 FROM t x JOIN t y USING (b) AS old RETURNING old.b; END
< ok 0 -
> query
| SELECT 'function ' || p.proname, pg_catalog.pg_get_functiondef(p.oid)
| 		FROM pg_catalog.pg_proc p
| 		WHERE p.pronamespace = 'public'::pg_catalog.regnamespace AND p.prosqlbody IS NOT NULL
| 		UNION ALL
| 		SELECT 'rule ' || r.rulename, pg_catalog.pg_get_ruledef(r.oid)
| 		FROM pg_catalog.pg_rewrite r JOIN pg_catalog.pg_class c ON c.oid = r.ev_class
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND r.rulename <> '_RETURN'
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< column "pg_get_functiondef" "TEXT"
< row
: string
| function f
: string
| CREATE OR REPLACE FUNCTION public.f()
|  RETURNS text
|  LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE u SET a = 0
|     FROM (t x
|       JOIN t y USING (b) AS old)
|    RETURNING x.b;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE u SET a = 0 FROM t x JOIN t y USING (b) AS old RETURNING WITH (OLD AS old) old.b; END
< error
| 42601 syntax error at or near "WITH"
| position: 209
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS o, OLD AS p) o.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 168
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (NEW AS o, NEW AS p) o.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 168
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS o, NEW AS o) o.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 168
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS t) t.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 168
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t AS x RETURNING WITH (OLD AS x) x.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 173
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t USING u RETURNING WITH (NEW AS u) u.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 176
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE TABLE old (a int, x text); CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE old SET a = 1 RETURNING WITH (NEW AS old) old.x; END
< error
| 42601 syntax error at or near "WITH"
| position: 210
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS new) new.a, old.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 168
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (OLD AS o) old.a; END
< error
| 42601 syntax error at or near "WITH"
| position: 173
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 WHERE old.a = 1 RETURNING a; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 169
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old.z; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 173
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT VALUES (u.a) RETURNING old.a, new.a; END; CREATE FUNCTION g() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old.a, new.a; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 230
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'UPDATE t SET a = 1 RETURNING old.a'
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 177
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a'
< error
| 42601 syntax error at or near "WITH"
| position: 177
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE x int; BEGIN UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a INTO x; RETURN x; END $$
< error
| 42601 syntax error at or near "WITH"
| position: 204
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; DO $$ DECLARE x int; BEGIN UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a INTO x; END $$
< error
| 42601 syntax error at or near "WITH"
| position: 155
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; PREPARE p AS UPDATE t SET a = 1 RETURNING old.a, new.a; DEALLOCATE p
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 141
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; PREPARE p AS UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a; DEALLOCATE p
< error
| 42601 syntax error at or near "WITH"
| position: 141
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE VIEW w AS WITH x AS (UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a) SELECT * FROM x
< error
| 42601 syntax error at or near "WITH"
| position: 156
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a WHERE t.a = old.a RETURNING old.a, new.b
< ok 0 -
> query
| SELECT 'function ' || p.proname, pg_catalog.pg_get_functiondef(p.oid)
| 		FROM pg_catalog.pg_proc p
| 		WHERE p.pronamespace = 'public'::pg_catalog.regnamespace AND p.prosqlbody IS NOT NULL
| 		UNION ALL
| 		SELECT 'rule ' || r.rulename, pg_catalog.pg_get_ruledef(r.oid)
| 		FROM pg_catalog.pg_rewrite r JOIN pg_catalog.pg_class c ON c.oid = r.ev_class
| 		WHERE c.relnamespace = 'public'::pg_catalog.regnamespace AND r.rulename <> '_RETURN'
| 		ORDER BY 1
< result
< column "?column?" "TEXT"
< column "pg_get_functiondef" "TEXT"
< row
: string
| rule r
: string
| CREATE RULE r AS
|     ON UPDATE TO public.v DO INSTEAD  UPDATE t SET a = new.a
|   WHERE (t.a = old.a)
|   RETURNING old.a,
|     new.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON DELETE TO v DO INSTEAD DELETE FROM t WHERE t.a = old.a RETURNING WITH (OLD AS o) o.*
< error
| 42601 syntax error at or near "WITH"
| position: 184
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS o) o.a, new.b
< error
| 42601 syntax error at or near "WITH"
| position: 175
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS old) old.*
< error
| 42601 syntax error at or near "WITH"
| position: 175
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS new) new.a, new.b
< error
| 42601 syntax error at or near "WITH"
| position: 175
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS o) o.a, o.a
< error
| 42601 syntax error at or near "WITH"
| position: 175
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING old.a, old.a
< error
| 42P17 RETURNING list's entry 2 has different type from column "b"
| detail: RETURNING list entry has type integer, but column has type text.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE TABLE w (a int, b varchar(5)); CREATE VIEW vw AS SELECT a, b::varchar(3) AS b FROM w; CREATE RULE r AS ON UPDATE TO vw DO INSTEAD UPDATE w SET a = new.a RETURNING old.a, w.b
< error
| 42P17 RETURNING list's entry 2 has different size from column "b"
| detail: RETURNING list entry has type character varying(5), but column has type character varying(3).
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON INSERT TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) RETURNING old.*
< error
| 42P01 invalid reference to FROM-clause entry for table "old"
| position: 188
| detail: There is an entry for table "old", but it cannot be referenced from this part of the query.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON INSERT TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) RETURNING new.*
< error
| 42P01 invalid reference to FROM-clause entry for table "new"
| position: 188
| detail: There is an entry for table "new", but it cannot be referenced from this part of the query.
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON INSERT TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) RETURNING WITH (NEW AS n) n.*
< error
| 42601 syntax error at or near "WITH"
| position: 188
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) ON CONFLICT DO NOTHING RETURNING old.a, new.b
< error
| 42P01 invalid reference to FROM-clause entry for table "old"
| position: 211
| detail: There is an entry for table "old", but it cannot be referenced from this part of the query.
