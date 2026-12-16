-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestReturningOldNewMatchPostgres pg18#1
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = a + 1 RETURNING old.a; END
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
|  UPDATE t SET a = (t.a + 1)
|    RETURNING old.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = (t.a + 1)
|    RETURNING old.a;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  UPDATE t SET a = (t.a + 1)
|    RETURNING old.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = a + 1 RETURNING WITH (OLD AS o, NEW AS n) o.a + n.a; END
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
|  UPDATE t SET a = (t.a + 1)
|    RETURNING WITH (OLD AS o, NEW AS n) (o.a + n.a);
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = (t.a + 1)
|    RETURNING WITH (OLD AS o, NEW AS n) (o.a + n.a);
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  UPDATE t SET a = (t.a + 1)
|    RETURNING WITH (OLD AS o, NEW AS n) (o.a + n.a);
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = a + 1 RETURNING WITH (NEW AS n, OLD AS o) o.a + n.a; END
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
|  UPDATE t SET a = (t.a + 1)
|    RETURNING WITH (OLD AS o, NEW AS n) (o.a + n.a);
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = (t.a + 1)
|    RETURNING WITH (OLD AS o, NEW AS n) (o.a + n.a);
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  UPDATE t SET a = (t.a + 1)
|    RETURNING WITH (OLD AS o, NEW AS n) (o.a + n.a);
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS SETOF t BEGIN ATOMIC DELETE FROM t RETURNING old.*; END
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
|  RETURNS SETOF t
|  LANGUAGE sql
| BEGIN ATOMIC
|  DELETE FROM t
|    RETURNING old.a,
|      old.b;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS SETOF t
| LANGUAGE sql
| BEGIN ATOMIC
|  DELETE FROM t
|    RETURNING old.a,
|      old.b;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  RETURNS SETOF t
|  LANGUAGE sql
| BEGIN ATOMIC
|  DELETE FROM t
|    RETURNING old.a,
|      old.b;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS SETOF t BEGIN ATOMIC UPDATE t x SET a = 1 RETURNING WITH (NEW AS "N e") "N e".*; END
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
|  RETURNS SETOF t
|  LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t AS x SET a = 1
|    RETURNING WITH (NEW AS "N e") "N e".a,
|      "N e".b;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS SETOF t
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t AS x SET a = 1
|    RETURNING WITH (NEW AS "N e") "N e".a,
|      "N e".b;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  RETURNS SETOF t
|  LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t AS x SET a = 1
|    RETURNING WITH (NEW AS "N e") "N e".a,
|      "N e".b;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS t BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old; END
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
|  RETURNS t
|  LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING old.*::t AS old;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS t
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING old.*::t AS old;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  RETURNS t
|  LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING old.*::t AS old;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC INSERT INTO t VALUES (1) RETURNING WITH (OLD AS old, NEW AS new) new.a; END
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
|  INSERT INTO t (a)
|    VALUES (1)
|    RETURNING new.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| BEGIN ATOMIC
|  INSERT INTO t (a)
|    VALUES (1)
|    RETURNING new.a;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  INSERT INTO t (a)
|    VALUES (1)
|    RETURNING new.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC INSERT INTO t VALUES (1) ON CONFLICT DO NOTHING RETURNING old.a; END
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
|  INSERT INTO t (a)
|    VALUES (1) ON CONFLICT DO NOTHING
|    RETURNING old.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| BEGIN ATOMIC
|  INSERT INTO t (a)
|    VALUES (1) ON CONFLICT DO NOTHING
|    RETURNING old.a;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  INSERT INTO t (a)
|    VALUES (1) ON CONFLICT DO NOTHING
|    RETURNING old.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE RETURNING WITH (OLD AS o) o.a; END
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
|  MERGE INTO t
|     USING u
|     ON (t.a = u.a)
|     WHEN MATCHED
|      THEN DELETE
|    RETURNING WITH (OLD AS o) o.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| BEGIN ATOMIC
|  MERGE INTO t
|     USING u
|     ON (t.a = u.a)
|     WHEN MATCHED
|      THEN DELETE
|    RETURNING WITH (OLD AS o) o.a;
| END;
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  MERGE INTO t
|     USING u
|     ON (t.a = u.a)
|     WHEN MATCHED
|      THEN DELETE
|    RETURNING WITH (OLD AS o) o.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT VALUES (u.a) RETURNING old.a, new.a; END
< error
| 42P13 return type mismatch in function declared to return integer
| detail: Final statement must return exactly one column.
| where: SQL function "f"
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
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS text
| LANGUAGE sql
| BEGIN ATOMIC
|  MERGE INTO t
|     USING u old
|     ON (t.a = old.a)
|     WHEN MATCHED
|      THEN UPDATE SET b = 'q'::text
|    RETURNING old.c;
| END;
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
| 42712 table name "u" specified more than once
| position: 219
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (NEW AS old) old.a; END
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
|  UPDATE t SET a = 1
|    RETURNING WITH (NEW AS old) old.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING WITH (NEW AS old) old.a;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  UPDATE t SET a = 1
|    RETURNING WITH (NEW AS old) old.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (OLD AS "select") "select".b; END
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
|    RETURNING WITH (OLD AS "select") "select".b;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS text
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING WITH (OLD AS "select") "select".b;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|    RETURNING WITH (OLD AS "select") "select".b;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING (SELECT old.a); END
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
|  UPDATE t SET a = 1
|    RETURNING ( SELECT old.a) AS a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING ( SELECT old.a) AS a;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  UPDATE t SET a = 1
|    RETURNING ( SELECT old.a) AS a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS SETOF int BEGIN ATOMIC WITH x AS (UPDATE t SET a = 1 RETURNING old.a) SELECT * FROM x; END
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
|  RETURNS SETOF integer
|  LANGUAGE sql
| BEGIN ATOMIC
|  WITH x AS (
|           UPDATE t SET a = 1
|            RETURNING old.a
|          )
|   SELECT x.a
|     FROM x;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS SETOF integer
| LANGUAGE sql
| BEGIN ATOMIC
|  WITH x AS (
|           UPDATE t SET a = 1
|            RETURNING old.a
|          )
|   SELECT x.a
|     FROM x;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|  RETURNS SETOF integer
|  LANGUAGE sql
| BEGIN ATOMIC
|  WITH x AS (
|           UPDATE t SET a = 1
|            RETURNING old.a
|          )
|   SELECT x.a
|     FROM x;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old.a; END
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
|    RETURNING old.a;
| END
|
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS text
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING old.a;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
|    RETURNING old.a;
| END
|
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
| CREATE TABLE "public"."old" (
|     "a" integer,
|     "x" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS text
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE old SET a = 1
|    RETURNING old.x;
| END;
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t AS old SET a = 1
|    RETURNING old.a;
| END;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS text
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|     FROM u new
|    RETURNING new.c;
| END;
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."old"()
| RETURNS SETOF t
| LANGUAGE sql
| AS $$SELECT * FROM t$$;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS text
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE u SET a = 0
|     FROM old() old(a, b)
|    RETURNING old.b;
| END;
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
| 42712 table name "old" specified more than once
| position: 264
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
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS text
| LANGUAGE sql
| BEGIN ATOMIC
|  UPDATE u SET a = 0
|     FROM (t x
|       JOIN t y USING (b) AS old)
|    RETURNING x.b;
| END;
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
| 42712 table name "old" specified more than once
| position: 215
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS o, OLD AS p) o.a; END
< error
| 42601 OLD cannot be specified multiple times
| position: 184
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (NEW AS o, NEW AS p) o.a; END
< error
| 42601 NEW cannot be specified multiple times
| position: 184
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS o, NEW AS o) o.a; END
< error
| 42712 table name "o" specified more than once
| position: 184
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS t) t.a; END
< error
| 42712 table name "t" specified more than once
| position: 174
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t AS x RETURNING WITH (OLD AS x) x.a; END
< error
| 42712 table name "x" specified more than once
| position: 179
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t USING u RETURNING WITH (NEW AS u) u.a; END
< error
| 42712 table name "u" specified more than once
| position: 182
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE TABLE old (a int, x text); CREATE FUNCTION f() RETURNS text BEGIN ATOMIC UPDATE old SET a = 1 RETURNING WITH (NEW AS old) old.x; END
< error
| 42712 table name "old" specified more than once
| position: 216
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC DELETE FROM t RETURNING WITH (OLD AS new) new.a, old.a; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 193
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (OLD AS o) old.a; END
< error
| 42P01 missing FROM-clause entry for table "old"
| position: 189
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
| 42703 column old.z does not exist
| position: 173
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT VALUES (u.a) RETURNING old.a, new.a; END; CREATE FUNCTION g() RETURNS int BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old.a, new.a; END
< error
| 42P13 return type mismatch in function declared to return integer
| detail: Final statement must return exactly one column.
| where: SQL function "f"
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'UPDATE t SET a = 1 RETURNING old.a'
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| AS $$UPDATE t SET a = 1 RETURNING old.a$$;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int LANGUAGE sql AS 'UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a'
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE sql
| AS $$UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a$$;
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE FUNCTION f() RETURNS int LANGUAGE plpgsql AS $$ DECLARE x int; BEGIN UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a INTO x; RETURN x; END $$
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE FUNCTION "public"."f"()
| RETURNS integer
| LANGUAGE plpgsql
| AS $$ DECLARE x int; BEGIN UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a INTO x; RETURN x; END $$;
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; DO $$ DECLARE x int; BEGIN UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a INTO x; END $$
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; PREPARE p AS UPDATE t SET a = 1 RETURNING old.a, new.a; DEALLOCATE p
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; PREPARE p AS UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a; DEALLOCATE p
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t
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
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE VIEW w AS WITH x AS (UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a) SELECT * FROM x
< error
| 0A000 views must not contain data-modifying statements in WITH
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
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t;
| CREATE RULE "r" AS ON UPDATE TO "public"."v" DO INSTEAD UPDATE t SET a = new.a WHERE t.a = old.a RETURNING old.a, new.b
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
|     ON DELETE TO public.v DO INSTEAD  DELETE FROM t
|   WHERE (t.a = old.a)
|   RETURNING WITH (OLD AS o) o.a,
|     o.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t;
| CREATE RULE "r" AS ON DELETE TO "public"."v" DO INSTEAD DELETE FROM t WHERE t.a = old.a RETURNING WITH (OLD AS o) o.a, o.b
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
|     ON DELETE TO public.v DO INSTEAD  DELETE FROM t
|   WHERE (t.a = old.a)
|   RETURNING WITH (OLD AS o) o.a,
|     o.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS o) o.a, new.b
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
|   RETURNING WITH (OLD AS o) o.a,
|     new.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t;
| CREATE RULE "r" AS ON UPDATE TO "public"."v" DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS o) o.a, new.b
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
|   RETURNING WITH (OLD AS o) o.a,
|     new.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS old) old.*
< error
| 42712 table name "old" specified more than once
| position: 181
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS new) new.a, new.b
< error
| 42712 table name "new" specified more than once
| position: 181
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD UPDATE t SET a = new.a RETURNING WITH (OLD AS o) o.a, o.a
< error
| 42P17 RETURNING list's entry 2 has different type from column "b"
| detail: RETURNING list entry has type integer, but column has type text.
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
|     ON INSERT TO public.v DO INSTEAD  INSERT INTO t (a, b)
|   VALUES (new.a, new.b)
|   RETURNING old.a,
|     old.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t;
| CREATE RULE "r" AS ON INSERT TO "public"."v" DO INSTEAD INSERT INTO t (a, b) VALUES (new.a, new.b) RETURNING old.a, old.b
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
|     ON INSERT TO public.v DO INSTEAD  INSERT INTO t (a, b)
|   VALUES (new.a, new.b)
|   RETURNING old.a,
|     old.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON INSERT TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) RETURNING new.*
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
|     ON INSERT TO public.v DO INSTEAD  INSERT INTO t (a, b)
|   VALUES (new.a, new.b)
|   RETURNING new.a,
|     new.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t;
| CREATE RULE "r" AS ON INSERT TO "public"."v" DO INSTEAD INSERT INTO t (a, b) VALUES (new.a, new.b) RETURNING new.a, new.b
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
|     ON INSERT TO public.v DO INSTEAD  INSERT INTO t (a, b)
|   VALUES (new.a, new.b)
|   RETURNING new.a,
|     new.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON INSERT TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) RETURNING WITH (NEW AS n) n.*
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
|     ON INSERT TO public.v DO INSTEAD  INSERT INTO t (a, b)
|   VALUES (new.a, new.b)
|   RETURNING WITH (NEW AS n) n.a,
|     n.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t;
| CREATE RULE "r" AS ON INSERT TO "public"."v" DO INSTEAD INSERT INTO t (a, b) VALUES (new.a, new.b) RETURNING WITH (NEW AS n) n.a, n.b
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
|     ON INSERT TO public.v DO INSTEAD  INSERT INTO t (a, b)
|   VALUES (new.a, new.b)
|   RETURNING WITH (NEW AS n) n.a,
|     n.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE t (a int, b text); CREATE TABLE u (a int, c text); CREATE VIEW v AS SELECT * FROM t; CREATE RULE r AS ON UPDATE TO v DO INSTEAD INSERT INTO t VALUES (new.a, new.b) ON CONFLICT DO NOTHING RETURNING old.a, new.b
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
|     ON UPDATE TO public.v DO INSTEAD  INSERT INTO t (a, b)
|   VALUES (new.a, new.b) ON CONFLICT DO NOTHING
|   RETURNING old.a,
|     new.b;
> exec
| DROP SCHEMA public CASCADE; DROP FOREIGN DATA WRAPPER IF EXISTS w CASCADE; CREATE SCHEMA public
< ok 0 -
> exec
| CREATE TABLE "public"."t" (
|     "a" integer,
|     "b" text
| );
| CREATE TABLE "public"."u" (
|     "a" integer,
|     "c" text
| );
| CREATE VIEW "public"."v" AS  SELECT a,
|     b
|    FROM t;
| CREATE RULE "r" AS ON UPDATE TO "public"."v" DO INSTEAD INSERT INTO t (a, b) VALUES (new.a, new.b) ON CONFLICT DO NOTHING RETURNING old.a, new.b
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
|     ON UPDATE TO public.v DO INSTEAD  INSERT INTO t (a, b)
|   VALUES (new.a, new.b) ON CONFLICT DO NOTHING
|   RETURNING old.a,
|     new.b;
