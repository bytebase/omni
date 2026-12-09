-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestSQLStandardBodyLineageMatchesPostgres pg18#1
> exec
|
| CREATE TABLE t (id int, email text, ssn text);
| CREATE TABLE o (id int, amt numeric);
| CREATE FUNCTION atomic_select() RETURNS TABLE(a int, b text) LANGUAGE sql
|     BEGIN ATOMIC SELECT id, email FROM t WHERE ssn <> ''; END;
| CREATE FUNCTION atomic_two(x int) RETURNS TABLE(a numeric) LANGUAGE sql
|     BEGIN ATOMIC INSERT INTO o (id) VALUES (x); SELECT o.amt FROM o JOIN t USING (id); END;
| CREATE FUNCTION atomic_return() RETURNS text LANGUAGE sql
|     BEGIN ATOMIC RETURN (SELECT email FROM t WHERE id = 1); END;
| CREATE FUNCTION return_scalar() RETURNS text LANGUAGE sql
|     RETURN (SELECT ssn FROM t LIMIT 1);
|
< ok 0 -
> exec
| SET search_path = ''
< ok 0 -
> query
| SELECT p.proname, pg_catalog.pg_get_functiondef(p.oid)
| 		FROM pg_catalog.pg_proc p WHERE p.pronamespace = 'public'::pg_catalog.regnamespace ORDER BY 1
< result
< column "proname" "NAME"
< column "pg_get_functiondef" "TEXT"
< row
: string
| atomic_return
: string
| CREATE OR REPLACE FUNCTION public.atomic_return()
|  RETURNS text
|  LANGUAGE sql
| BEGIN ATOMIC
|  RETURN ( SELECT t.email
|             FROM public.t
|            WHERE (t.id = 1));
| END
|
< row
: string
| atomic_select
: string
| CREATE OR REPLACE FUNCTION public.atomic_select()
|  RETURNS TABLE(a integer, b text)
|  LANGUAGE sql
| BEGIN ATOMIC
|  SELECT t.id,
|      t.email
|     FROM public.t
|    WHERE (t.ssn <> ''::text);
| END
|
< row
: string
| atomic_two
: string
| CREATE OR REPLACE FUNCTION public.atomic_two(x integer)
|  RETURNS TABLE(a numeric)
|  LANGUAGE sql
| BEGIN ATOMIC
|  INSERT INTO public.o (id)
|    VALUES (atomic_two.x);
|  SELECT o.amt
|     FROM (public.o
|       JOIN public.t USING (id));
| END
|
< row
: string
| return_scalar
: string
| CREATE OR REPLACE FUNCTION public.return_scalar()
|  RETURNS text
|  LANGUAGE sql
| RETURN (SELECT t.ssn FROM public.t LIMIT 1)
|
> query
| SELECT p.proname, c.relname, a.attname
| 		FROM pg_catalog.pg_depend d
| 		JOIN pg_catalog.pg_proc p ON p.oid = d.objid
| 		JOIN pg_catalog.pg_class c ON c.oid = d.refobjid
| 		JOIN pg_catalog.pg_attribute a ON a.attrelid = d.refobjid AND a.attnum = d.refobjsubid
| 		WHERE d.classid = 'pg_catalog.pg_proc'::pg_catalog.regclass AND d.refclassid = 'pg_catalog.pg_class'::pg_catalog.regclass
| 			AND p.pronamespace = 'public'::pg_catalog.regnamespace
< result
< column "proname" "NAME"
< column "relname" "NAME"
< column "attname" "NAME"
< row
: string
| return_scalar
: string
| t
: string
| ssn
< row
: string
| atomic_return
: string
| t
: string
| email
< row
: string
| atomic_return
: string
| t
: string
| id
< row
: string
| atomic_two
: string
| t
: string
| id
< row
: string
| atomic_select
: string
| t
: string
| ssn
< row
: string
| atomic_select
: string
| t
: string
| email
< row
: string
| atomic_select
: string
| t
: string
| id
< row
: string
| atomic_two
: string
| o
: string
| amt
< row
: string
| atomic_two
: string
| o
: string
| id
