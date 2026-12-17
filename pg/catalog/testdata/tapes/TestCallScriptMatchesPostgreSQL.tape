-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestCallScriptMatchesPostgreSQL pg18#1
> exec
| -- The tables and types the queries of view_text.txt read.
| CREATE TYPE mood AS ENUM ('happy','sad');
| CREATE DOMAIN posint AS int CHECK (VALUE > 0);
| CREATE DOMAIN lsn_d AS text;
| CREATE TYPE addr AS (street text, num int);
| CREATE SEQUENCE sq;
| CREATE TABLE lt (i2 smallint, i4 int, i8 bigint, n numeric, n2 numeric(5,2), f4 real, f8 double precision, b boolean, t text, vc varchar(3), c char(3), d date, ti time, tz timetz, ts timestamp, tsz timestamptz, iv interval, u uuid, j json, jb jsonb, ip inet, cd cidr, mac macaddr, bi bit(3), vb varbit, by bytea, ia int[], ta text[], m mood, dm posint, r int4range, cp addr, o oid, rc regclass, mo money, p point, x xml, nm name, ch "char", l lsn_d, tsq tsquery, tsv tsvector);
| CREATE TABLE t(a int, b text, c int, d numeric(10,2), j jsonb, x xml, ts timestamptz, f float8, arr int[]);
| CREATE TABLE tc() INHERITS (t);
| CREATE TABLE u(a int PRIMARY KEY, b text UNIQUE, z int);
| CREATE SCHEMA s2;
| CREATE TABLE s2.t(a int, q text);
| CREATE TABLE "Mixed"("Col" int, "select" text);
| CREATE TABLE geo(bx box, ls lseg);
| CREATE TABLE ta OF addr;
| CREATE FUNCTION ft(t) RETURNS int LANGUAGE sql AS 'SELECT $1.a';
|
< ok 0 -
> exec
| -- The functions the views of call_script.txt call.
| CREATE SCHEMA s1;
| CREATE FUNCTION s1.f(int) RETURNS int IMMUTABLE LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION s2.f(int) RETURNS text IMMUTABLE LANGUAGE sql AS 'SELECT ''a''::text';
| CREATE FUNCTION s2.f(bigint) RETURNS bigint IMMUTABLE LANGUAGE sql AS 'SELECT 1::bigint';
| CREATE FUNCTION public.g(numeric) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION s1.g(int) RETURNS text LANGUAGE sql AS 'SELECT ''a''::text';
| CREATE FUNCTION public.lower(text) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION public.lower(mood) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION public.count() RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION public.vv(VARIADIC int[]) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION s1.vv(int, int) RETURNS text LANGUAGE sql AS 'SELECT ''a''::text';
| CREATE FUNCTION s1.n(p int, q int DEFAULT 1) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION s2.n(q int, p int) RETURNS text LANGUAGE sql AS 'SELECT ''a''::text';
| CREATE FUNCTION s1.rowf(t) RETURNS int LANGUAGE sql AS 'SELECT 1';
| CREATE FUNCTION s2.rowf(t) RETURNS text LANGUAGE sql AS 'SELECT ''a''::text';
| CREATE PROCEDURE s1.p(int) LANGUAGE sql AS 'SELECT 1';
| CREATE AGGREGATE s1.total(int) (SFUNC = int4pl, STYPE = int);
| CREATE AGGREGATE s2.total(int) (SFUNC = int84pl, STYPE = bigint, INITCOND = 0);
|
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.f(a) AS x, s2.f(a) AS y FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s1.f(a) AS x,
|     s2.f(a) AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT f(a) AS x FROM t
< error
| 42883 function f(integer) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s3.f(a) AS x FROM t
< error
| 3F000 schema "s3" does not exist
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT public.f(a) AS x FROM t
< error
| 42883 function public.f(integer) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s2.f(a::bigint) AS x, s2.f(1::smallint) AS y FROM t
< error
| 42725 function s2.f(smallint) is not unique
| position: 48
| hint: Could not choose a best candidate function. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.f('1') AS x FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s1.f(1) AS x
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s2.f('1') AS x FROM t
< error
| 42725 function s2.f(unknown) is not unique
| position: 26
| hint: Could not choose a best candidate function. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.lower(b) AS x FROM t
< error
| 42883 function s1.lower(text) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT public.now() AS x
< error
| 42883 function public.now() does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT lower(b) AS l, public.lower(b) AS p FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT lower(b) AS l,
|     public.lower(b) AS p
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT lower(m) AS l FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT lower(m) AS l
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = public, pg_catalog; CREATE VIEW _v AS SELECT lower(b) AS l, pg_catalog.lower(b) AS p FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT lower(b) AS l,
|     pg_catalog.lower(b) AS p
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = public, pg_catalog; CREATE VIEW _v AS SELECT lower(b) AS l, pg_catalog.lower(b) AS p FROM t; SET search_path = public
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT public.lower(b) AS l,
|     lower(b) AS p
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = public, s1, s2; CREATE VIEW _v AS SELECT f(a) AS x, f(a::bigint) AS y FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT f(a) AS x,
|     f((a)::bigint) AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = public, s2, s1; CREATE VIEW _v AS SELECT f(a) AS x, f(a::bigint) AS y FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT f(a) AS x,
|     f((a)::bigint) AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = public, s2, s1; CREATE VIEW _v AS SELECT f(a) AS x, f(a::bigint) AS y FROM t; SET search_path = public
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s2.f(a) AS x,
|     s2.f((a)::bigint) AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = public, s1; CREATE VIEW _v AS SELECT g(a) AS x, g(d) AS y FROM t; SET search_path = public
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s1.g(a) AS x,
|     g(d) AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = public, s1; CREATE VIEW _v AS SELECT vv(1, 2) AS x; SET search_path = public
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT vv(VARIADIC ARRAY[1, 2]) AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = s1, public; CREATE VIEW public._v AS SELECT vv(1, 2) AS x; SET search_path = public
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s1.vv(1, 2) AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.vv(1, 2) AS x, public.vv(1, 2) AS y
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s1.vv(1, 2) AS x,
|     vv(VARIADIC ARRAY[1, 2]) AS y;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.vv(1, 2, 3) AS x
< error
| 42883 function s1.vv(integer, integer, integer) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.n(q => 1, p => 2) AS x, s2.n(q => 1, p => 2) AS y
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s1.n(q => 1, p => 2) AS x,
|     s2.n(q => 1, p => 2) AS y;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.n(1) AS x
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s1.n(1) AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s2.n(1) AS x
< error
| 42883 function s2.n(integer) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT public.count(*) AS x FROM t
< error
| 42809 public.count(*) specified, but public.count is not an aggregate function
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.count(*) AS x FROM t
< error
| 42883 function s1.count() does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s3.count(*) AS x FROM t
< error
| 3F000 schema "s3" does not exist
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT pg_catalog.count(*) AS x, count(*) AS y, public.count() AS z FROM t GROUP BY public.count()
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT count(*) AS x,
|     count(*) AS y,
|     public.count() AS z
|    FROM t
|   GROUP BY (public.count());
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.sum(a) AS x FROM t
< error
| 42883 function s1.sum(integer) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.total(a) AS x, s2.total(a) AS y FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s1.total(a) AS x,
|     s2.total(a) AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s2.total(a) OVER (ORDER BY c) AS x FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s2.total(a) OVER (ORDER BY c) AS x
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT total(a) AS x FROM t
< error
| 42883 function total(integer) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT pg_catalog.sum(a) AS x, pg_catalog.row_number() OVER () AS y FROM t GROUP BY a
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) AS x,
|     row_number() OVER () AS y
|    FROM t
|   GROUP BY a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.int4(b) AS x FROM t
< error
| 42883 function s1.int4(text) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT pg_catalog.int4(b) AS x FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b)::integer AS x
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT public.mood('sad') AS x
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'sad'::mood AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.mood('sad') AS x
< error
| 42883 function s1.mood(unknown) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM s2.f(1) x
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT x
|    FROM s2.f(1) x(x);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM s1.f(1) x, s2.f(1) y
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT x.x,
|     y.y
|    FROM s1.f(1) x(x),
|     s2.f(1) y(y);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM f(1) x
< error
| 42883 function f(integer) does not exist
| position: 33
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s1.f(s2.f(1)::int) AS x
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s1.f((s2.f(1))::integer) AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT public.t.a, s1.rowf(t) AS r, s2.rowf(t) AS q FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     s1.rowf(t.*) AS r,
|     s2.rowf(t.*) AS q
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT pg_temp.f(1) AS x
< error
| 3F000 schema "pg_temp" does not exist
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS x FROM t TABLESAMPLE s1.bernoulli (1)
< error
| 42704 tablesample method s1.bernoulli does not exist
| position: 52
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS x FROM t TABLESAMPLE pg_catalog.bernoulli (1)
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS x
|    FROM t TABLESAMPLE bernoulli (1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER FUNCTION s2.f(int) RENAME TO f2; CREATE VIEW _v AS SELECT s2.f2(a) AS y FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s2.f2(a) AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s2.f(a) AS y FROM t; ALTER FUNCTION s2.f(int) RENAME TO f2
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s2.f2(a) AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s2.f(a) AS y FROM t; ALTER FUNCTION s2.f(int) SET SCHEMA public
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT f(a) AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s2.f(a) AS y FROM t; DROP FUNCTION s2.f(int)
< error
| 2BP01 cannot drop function s2.f(integer) because other objects depend on it
| detail: view _v depends on function s2.f(integer)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s2.f(a) AS y FROM t; DROP FUNCTION s1.f(int)
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s2.f(a) AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE INDEX i ON t (s2.f(a)); CREATE VIEW _v AS SELECT 1 AS x; DROP FUNCTION s1.f(int)
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 1 AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TABLE t ADD CHECK (s1.f(a) > 0); CREATE VIEW _v AS SELECT 1 AS x; DROP FUNCTION s2.f(int)
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 1 AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TABLE t ADD CHECK (f(a) > 0); CREATE VIEW _v AS SELECT 1 AS x
< error
| 42883 function f(integer) does not exist
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| ALTER TABLE t ALTER a SET DEFAULT s1.f(1); CREATE VIEW _v AS SELECT 1 AS x; DROP FUNCTION s1.f(int)
< error
| 2BP01 cannot drop function s1.f(integer) because other objects depend on it
| detail: default value for column a of table t depends on function s1.f(integer)\ndefault value for column a of table tc depends on function s1.f(integer)
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION s1.tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN new; END'; CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION tf()
< error
| 42883 function tf() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION s1.tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN new; END'; CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION s2.tf()
< error
| 42883 function s2.tf() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION s1.tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN new; END'; CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION s3.tf()
< error
| 3F000 schema "s3" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION s1.tf() RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE FUNCTION s2.tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN new; END'; SET search_path = public, s1, s2; CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION tf()
< error
| 42P17 function tf must return type trigger
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION s1.tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN new; END'; CREATE FUNCTION s2.tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN new; END'; SET search_path = public, s2, s1; CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION tf(); CREATE VIEW _v AS SELECT 1 AS x; DROP FUNCTION s1.tf()
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 1 AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION s1.tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN new; END'; CREATE FUNCTION s2.tf() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN RETURN new; END'; SET search_path = public, s2, s1; CREATE TRIGGER g BEFORE INSERT ON t FOR EACH ROW EXECUTE FUNCTION tf(); DROP FUNCTION s2.tf()
< error
| 2BP01 cannot drop function tf() because other objects depend on it
| detail: trigger g on table t depends on function tf()
| hint: Use DROP ... CASCADE to drop the dependent objects too.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION s1.ef() RETURNS event_trigger LANGUAGE plpgsql AS 'BEGIN END'; CREATE EVENT TRIGGER g ON ddl_command_end EXECUTE FUNCTION ef()
< error
| 42883 function ef() does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION s1.ef() RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE EVENT TRIGGER g ON ddl_command_end EXECUTE FUNCTION s1.ef()
< error
| 42P17 function s1.ef must return type event_trigger
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION s1.c(mood) RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE FUNCTION s2.c(mood) RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE CAST (mood AS int) WITH FUNCTION s2.c(mood); CREATE VIEW _v AS SELECT m::int AS x FROM lt; DROP FUNCTION s1.c(mood)
< ok 0 -
> query
| SELECT pg_get_viewdef('public._v'::regclass)
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (m)::integer AS x
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION s1.c(mood) RETURNS int LANGUAGE sql AS 'SELECT 1'; CREATE CAST (mood AS int) WITH FUNCTION c(mood)
< error
| 42883 function c(mood) does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CALL p(1)
< error
| 42883 procedure p(integer) does not exist
| position: 6
| hint: No procedure matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CALL s2.p(1)
< error
| 42883 procedure s2.p(integer) does not exist
| position: 6
| hint: No procedure matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CALL s3.p(1)
< error
| 3F000 schema "s3" does not exist
| position: 6
> exec
| ROLLBACK
< ok 0 -
