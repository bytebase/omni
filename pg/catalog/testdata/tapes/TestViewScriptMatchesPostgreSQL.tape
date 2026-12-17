-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestViewScriptMatchesPostgreSQL pg18#1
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
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS x, c AS y FROM t ORDER BY c LIMIT 1; ALTER VIEW _v RENAME COLUMN x TO c
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS c,
|     c AS y
|    FROM t
|   ORDER BY t.c
|  LIMIT 1;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS x, c AS y FROM t GROUP BY a, c ORDER BY c; ALTER VIEW _v RENAME COLUMN x TO c
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS c,
|     c AS y
|    FROM t
|   GROUP BY a, c
|   ORDER BY t.c;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS c, c AS y FROM t ORDER BY t.c; ALTER VIEW _v RENAME COLUMN c TO q
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS q,
|     c AS y
|    FROM t
|   ORDER BY c;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS x, c AS y FROM t ORDER BY c + 1; ALTER VIEW _v RENAME COLUMN x TO c
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS c,
|     c AS y
|    FROM t
|   ORDER BY (c + 1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS (SELECT a AS x, c AS y FROM t ORDER BY c LIMIT 1) UNION ALL SELECT a, c FROM t; ALTER VIEW _v RENAME COLUMN x TO c
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
| ( SELECT t.a AS c,
|     t.c AS y
|    FROM t
|   ORDER BY t.c
|  LIMIT 1)
| UNION ALL
|  SELECT t.a AS c,
|     t.c AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT q.x FROM (SELECT a AS x, c AS y FROM t ORDER BY c LIMIT 1) q; ALTER VIEW _v RENAME COLUMN x TO c
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT x AS c
|    FROM ( SELECT t.a AS x,
|             t.c AS y
|            FROM t
|           ORDER BY t.c
|          LIMIT 1) q;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v (c, y) AS SELECT a, c FROM t ORDER BY t.c
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS c,
|     c AS y
|    FROM t
|   ORDER BY t.c;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE pg_class (custom int); SET search_path = public, pg_catalog; CREATE VIEW _v AS SELECT custom FROM pg_class
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT custom
|    FROM pg_class;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE pg_class (custom int); SET search_path = public, pg_catalog; CREATE VIEW _v AS SELECT relname FROM pg_class
< error
| 42703 column "relname" does not exist
| position: 100
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE pg_class (custom int); SET search_path = public, pg_catalog; CREATE VIEW _v AS SELECT relname FROM pg_catalog.pg_class
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT relname
|    FROM pg_catalog.pg_class;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE public.pg_class (custom int); CREATE VIEW _v AS SELECT custom FROM pg_class
< error
| 42703 column "custom" does not exist
| position: 69
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE public.pg_class (custom int); CREATE VIEW _v AS SELECT relname FROM pg_class
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT relname
|    FROM pg_class;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE public.pg_class (custom int); CREATE VIEW _v AS SELECT custom FROM public.pg_class
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT custom
|    FROM public.pg_class;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE public.pg_class (custom int); SET search_path = pg_catalog, public; CREATE VIEW public._v AS SELECT custom FROM pg_class
< error
| 42703 column "custom" does not exist
| position: 114
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE public.pg_class (custom int); SET search_path = public, pg_catalog; CREATE VIEW _v AS SELECT custom FROM pg_class; SET search_path = public
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT custom
|    FROM public.pg_class;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEMP TABLE pg_class (tmp int); CREATE VIEW _v AS SELECT tmp FROM pg_class
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT tmp
|    FROM pg_class;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TEMP TABLE pg_class (tmp int); CREATE VIEW _v AS SELECT relname FROM pg_class
< error
| 42703 column "relname" does not exist
| position: 64
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE public.tables (zz int); SET search_path = information_schema, public; CREATE VIEW public._v AS SELECT table_name FROM tables
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT table_name
|    FROM tables;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE public.tables (zz int); SET search_path = information_schema, public; CREATE VIEW public._v AS SELECT zz FROM tables
< error
| 42703 column "zz" does not exist
| position: 116
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE public.tables (zz int); SET search_path = public, information_schema; CREATE VIEW _v AS SELECT zz FROM tables
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT zz
|    FROM tables;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| SET search_path = public, information_schema; CREATE VIEW _v AS SELECT column_name FROM columns
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT column_name
|    FROM columns;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT column_name FROM columns
< error
| 42P01 relation "columns" does not exist
| position: 43
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT column_name FROM information_schema.columns
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT column_name
|    FROM information_schema.columns;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH m AS (MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE) SELECT 1 AS x
< error
| 0A000 views must not contain data-modifying statements in WITH
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH m AS (MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE RETURNING t.a) SELECT a FROM m
< error
| 0A000 views must not contain data-modifying statements in WITH
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH m AS (DELETE FROM t RETURNING a) SELECT a FROM m
< error
| 0A000 views must not contain data-modifying statements in WITH
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH m AS (INSERT INTO u VALUES (1) RETURNING a) SELECT a FROM m
< error
| 0A000 views must not contain data-modifying statements in WITH
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH m AS (UPDATE t SET a = 1 RETURNING a) SELECT a FROM m
< error
| 0A000 views must not contain data-modifying statements in WITH
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH m AS (INSERT INTO u VALUES (1)) SELECT * FROM m
< error
| 0A000 WITH query "m" does not have a RETURNING clause
| position: 70
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH m AS (DELETE FROM missing) SELECT 1 AS x
< error
| 42P01 relation "missing" does not exist
| position: 42
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW _v AS WITH m AS (MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE) SELECT 1 AS x
< error
| 0A000 materialized views must not use data-modifying statements in WITH
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE MATERIALIZED VIEW _v AS WITH m AS (INSERT INTO u VALUES (1) RETURNING a) SELECT a FROM m
< error
| 0A000 materialized views must not use data-modifying statements in WITH
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE _w AS WITH m AS (INSERT INTO u VALUES (1) RETURNING a) SELECT a FROM m; CREATE VIEW _v AS SELECT a FROM _w
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM _w;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TYPE public.box AS (a int); CREATE VIEW _v AS SELECT NULL::box AS b
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NULL::box AS b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TYPE public.box AS (a int); CREATE VIEW _v AS SELECT NULL::public.box AS b
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NULL::public.box AS b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TYPE public.box AS (a int); SET search_path = public, pg_catalog; CREATE VIEW _v AS SELECT NULL::box AS b
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NULL::box AS b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION public.eq(int, int) RETURNS boolean LANGUAGE sql AS 'SELECT true'; CREATE OPERATOR public.= (LEFTARG = int, RIGHTARG = int, FUNCTION = eq); CREATE VIEW _v AS SELECT a = c AS e FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a = c) AS e
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DOMAIN public.text AS int; CREATE TABLE _w (a text, b public.text); CREATE VIEW _v AS SELECT a || 'x' AS a, b + 1 AS b FROM _w
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a || 'x'::text) AS a,
|     ((b)::integer + 1) AS b
|    FROM _w;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE DOMAIN public.money AS int; DROP DOMAIN public.money; CREATE VIEW _v AS SELECT 1 AS x
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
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
| CREATE VIEW pg_temp.x AS SELECT 1 AS a; CREATE OPERATOR pg_temp.=== (LEFTARG = int, RIGHTARG = int, FUNCTION = int4eq); CREATE VIEW _v AS SELECT 1 === 1 AS b
< error
| 42883 operator does not exist: integer === integer
| position: 148
| hint: No operator matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW pg_temp.x AS SELECT 1 AS a; CREATE OPERATOR pg_temp.=== (LEFTARG = int, RIGHTARG = int, FUNCTION = int4eq); CREATE VIEW _v AS SELECT 1 OPERATOR(pg_temp.===) 1 AS b
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (1 OPERATOR(pg_temp.===) 1) AS b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE _w (a int, g int GENERATED ALWAYS AS (a * 2) STORED); CREATE VIEW _v AS SELECT g FROM _w WITH CHECK OPTION
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT g
|    FROM _w;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a + 1 AS x FROM t WITH CHECK OPTION
< error
| 0A000 WITH CHECK OPTION is supported only on automatically updatable views
| hint: Views that have no updatable columns are not automatically updatable.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ctid AS x FROM t WITH CHECK OPTION
< error
| 0A000 WITH CHECK OPTION is supported only on automatically updatable views
| hint: Views that have no updatable columns are not automatically updatable.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE SEQUENCE public.pg_class; CREATE VIEW _v AS SELECT 'pg_class'::regclass AS r; DROP SEQUENCE public.pg_class
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'pg_class'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE SEQUENCE public.pg_class; CREATE VIEW _v AS SELECT 'public.pg_class'::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'public.pg_class'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE SEQUENCE public.pg_class; SET search_path = public, pg_catalog; CREATE VIEW _v AS SELECT 'pg_class'::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'pg_class'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE SEQUENCE public.pg_class; CREATE VIEW _v AS SELECT 'public.pg_class'::regclass AS r; ALTER SEQUENCE public.pg_class RENAME TO pg_classes
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'pg_classes'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE TABLE _w (a int); CREATE INDEX pg_class ON _w (a); CREATE VIEW _v AS SELECT 'pg_class'::regclass AS r, 'public.pg_class'::regclass AS s
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'pg_class'::regclass AS r,
|     'public.pg_class'::regclass AS s;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE SEQUENCE public.pg_class; CREATE VIEW _v AS SELECT relname FROM pg_class
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT relname
|    FROM pg_class;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'pg_class_oid_index'::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'pg_class_oid_index'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE INDEX pg_class_oid_index ON t (a); CREATE VIEW _v AS SELECT 'pg_class_oid_index'::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'pg_class_oid_index'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'pg_toast.pg_toast_1255'::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'pg_toast.pg_toast_1255'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'information_schema.columns'::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef(oid) FROM pg_catalog.pg_class WHERE relname = '_v'
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'information_schema.columns'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'nope'::regclass AS r
< error
| 42P01 relation "nope" does not exist
| position: 26
> exec
| ROLLBACK
< ok 0 -
