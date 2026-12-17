-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestBodyTextMatchesPostgreSQL pg18#1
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
| -- What the statements of body_text.txt and rule_text.txt read and change,
| -- beside the tables of view_text.sql.
| CREATE TABLE log (a int, b text);
| CREATE TABLE ident (id int GENERATED ALWAYS AS IDENTITY, n int);
| CREATE TABLE comp (arr int[], cp addr, cps addr[], j jsonb, m mood, dm posint);
| CREATE UNIQUE INDEX u_lower ON u (lower(b)) WHERE z > 0;
| CREATE VIEW v1 AS SELECT a FROM t;
| CREATE MATERIALIZED VIEW mv AS SELECT a FROM t;
| CREATE FUNCTION fu(int) RETURNS int LANGUAGE sql AS 'SELECT $1';
| CREATE FUNCTION s2.fq(int) RETURNS int LANGUAGE sql AS 'SELECT $1';
| CREATE TABLE gen (a int, g int GENERATED ALWAYS AS (a * 2) STORED);
| CREATE VIEW va AS SELECT count(*) AS n FROM t;
| CREATE VIEW vi AS SELECT count(*) AS n FROM t;
| CREATE RULE vi_ins AS ON INSERT TO vi DO INSTEAD NOTHING;
| CREATE FUNCTION "Fu"(a int, b int DEFAULT 2) RETURNS int LANGUAGE sql AS 'SELECT $1 + $2';
| CREATE AGGREGATE s2.agg(int) (SFUNC = int4pl, STYPE = int, INITCOND = '0');
| CREATE VIEW v_sum AS SELECT a + 1 AS x FROM u;
| CREATE VIEW v_none AS SELECT FROM u;
| CREATE VIEW v_over AS SELECT * FROM v_sum;
| CREATE VIEW v_dist AS SELECT DISTINCT a FROM u;
| CREATE VIEW v_gen AS SELECT g FROM gen;
|
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t VALUES (1, 'x'); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a, b)
|    VALUES (1, 'x'::text);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t VALUES (p, q, 3); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a, b, c)
|    VALUES (_f.p, _f.q, 3);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a, b) VALUES (p, q); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a, b)
|    VALUES (_f.p, _f.q);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (b, a) VALUES (DEFAULT, 1 + 2); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (b, a)
|    VALUES (DEFAULT, (1 + 2));
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a, b) VALUES (1, 'x'), (2, DEFAULT), (p, q); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a, b) VALUES (1,'x'::text), (2,DEFAULT), (_f.p,_f.q);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t DEFAULT VALUES; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t DEFAULT VALUES;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t AS x (a) VALUES (1) RETURNING x.a, b; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t AS x (a)
|    VALUES (1)
|    RETURNING x.a,
|      x.b;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t SELECT * FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a, b, c, d, j, x, ts, f, arr)  SELECT t_1.a,
|              t_1.b,
|              t_1.c,
|              t_1.d,
|              t_1.j,
|              t_1.x,
|              t_1.ts,
|              t_1.f,
|              t_1.arr
|             FROM t t_1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a, b) SELECT a, b FROM u WHERE z > p; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a, b)  SELECT u.a,
|              u.b
|             FROM u
|            WHERE (u.z > _f.p);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a, b) SELECT 1, 'x'; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a, b)  SELECT 1,
|              'x';
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a, b) SELECT a, 'lit' FROM u ORDER BY a LIMIT 3; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a, b)  SELECT u.a,
|              'lit'
|             FROM u
|            ORDER BY u.a
|           LIMIT 3;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) SELECT a FROM u UNION SELECT c FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a)  SELECT u.a
|             FROM u
|          UNION
|           SELECT t_1.c
|             FROM t t_1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a, b) (VALUES (1, 'a') ORDER BY 1); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a, b)  VALUES (1,'a'::text)
|            ORDER BY "*VALUES*".column1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) WITH w AS (SELECT a FROM u) SELECT a FROM w; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a)  WITH w AS (
|                   SELECT u.a
|                     FROM u
|                  )
|           SELECT w.a
|             FROM w;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH w AS (SELECT a FROM u) INSERT INTO t (a) SELECT a FROM w; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  WITH w AS (
|           SELECT u.a
|             FROM u
|          )
|   INSERT INTO t (a)  SELECT w.a
|             FROM w;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH w AS (DELETE FROM t RETURNING a, b) INSERT INTO u (a, b) SELECT a, b FROM w RETURNING *; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  WITH w AS (
|           DELETE FROM t
|            RETURNING t.a,
|              t.b
|          )
|   INSERT INTO u (a, b)  SELECT w.a,
|              w.b
|             FROM w
|    RETURNING u.a,
|      u.b,
|      u.z;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH w AS (SELECT 1 AS n), x AS (INSERT INTO t (a) SELECT n FROM w RETURNING a) SELECT * FROM x; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  WITH w AS (
|           SELECT 1 AS n
|          ), x AS (
|           INSERT INTO t (a)  SELECT w.n
|                     FROM w
|            RETURNING t.a
|          )
|   SELECT x.a
|     FROM x;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH w AS (UPDATE t SET a = 1 RETURNING *) SELECT w.a, count(*) FROM w GROUP BY w.a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  WITH w AS (
|           UPDATE t SET a = 1
|            RETURNING t.a,
|              t.b,
|              t.c,
|              t.d,
|              t.j,
|              t.x,
|              t.ts,
|              t.f,
|              t.arr
|          )
|   SELECT w.a,
|      count(*) AS count
|     FROM w
|    GROUP BY w.a;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH w(k) AS (INSERT INTO u (a) VALUES (1) RETURNING a) DELETE FROM t USING w WHERE t.a = w.k; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  WITH w(k) AS (
|           INSERT INTO u (a)
|            VALUES (1)
|            RETURNING u.a
|          )
|   DELETE FROM t
|     USING w
|    WHERE (t.a = w.k);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH w AS (DELETE FROM t) SELECT 1; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  WITH w AS (
|           DELETE FROM t
|          )
|   SELECT 1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH w AS (DELETE FROM t) SELECT * FROM w; END
< error
| 0A000 WITH query "w" does not have a RETURNING clause
| position: 101
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT * FROM (WITH w AS (DELETE FROM t RETURNING a) SELECT a FROM w) s; END
< error
| 0A000 WITH clause containing a data-modifying statement must be at the top level
| position: 81
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a, d) VALUES (1, 2.5) ON CONFLICT DO NOTHING; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a, d)
|    VALUES (1, 2.5) ON CONFLICT DO NOTHING;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (a) DO NOTHING; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u (a, b)
|    VALUES (1, 'x'::text) ON CONFLICT(a) DO NOTHING;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (a) DO UPDATE SET b = excluded.b; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u (a, b)
|    VALUES (1, 'x'::text) ON CONFLICT(a) DO UPDATE SET b = excluded.b;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (a) DO UPDATE SET b = excluded.b || u.b, z = z + 1 WHERE u.z > excluded.z; END
< error
| 42702 column reference "z" is ambiguous
| position: 155
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (a) DO UPDATE SET (b, z) = (excluded.b, 1); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u (a, b)
|    VALUES (1, 'x'::text) ON CONFLICT(a) DO UPDATE SET b = excluded.b, z = 1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (a) DO UPDATE SET (b, z) = (SELECT b, a FROM t LIMIT 1); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u (a, b)
|    VALUES (1, 'x'::text) ON CONFLICT(a) DO UPDATE SET (b, z) = ( SELECT t.b,
|              t.a
|             FROM t
|           LIMIT 1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u AS k (a, b) VALUES (1, 'x') ON CONFLICT (b) DO UPDATE SET z = k.z + excluded.z RETURNING k.*; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u AS k (a, b)
|    VALUES (1, 'x'::text) ON CONFLICT(b) DO UPDATE SET z = (k.z + excluded.z)
|    RETURNING k.a,
|      k.b,
|      k.z;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT ON CONSTRAINT u_pkey DO NOTHING; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u (a, b)
|    VALUES (1, 'x'::text) ON CONFLICT ON CONSTRAINT u_pkey DO NOTHING;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT ON CONSTRAINT u_nope DO NOTHING; END
< error
| 42704 constraint "u_nope" for table "u" does not exist
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (lower(b)) WHERE z > 0 DO NOTHING; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u (a, b)
|    VALUES (1, 'x'::text) ON CONFLICT(lower(b))
|    WHERE (z > 0) DO NOTHING;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT ((z + 1)) DO NOTHING; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u (a, b)
|    VALUES (1, 'x'::text) ON CONFLICT(((z + 1))) DO NOTHING;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (b COLLATE "C" text_pattern_ops) DO NOTHING; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u (a, b)
|    VALUES (1, 'x'::text) ON CONFLICT(b COLLATE "C" text_pattern_ops) DO NOTHING;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (b text_ops) DO NOTHING; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u (a, b)
|    VALUES (1, 'x'::text) ON CONFLICT(b) DO NOTHING;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT DO UPDATE SET b = 'x'; END
< error
| 42601 ON CONFLICT DO UPDATE requires inference specification or constraint name
| position: 98
| hint: For example, ON CONFLICT (column_name).
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (nope) DO NOTHING; END
< error
| 42703 column "nope" does not exist
| position: 110
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (a) DO UPDATE SET b = a; END
< error
| 42702 column reference "a" is ambiguous
| position: 132
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a, b) VALUES (1, 'x') ON CONFLICT (a) DO UPDATE SET a = DEFAULT, b = nope; END
< error
| 42703 column "nope" does not exist
| position: 145
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a) SELECT a FROM t ON CONFLICT (a) DO UPDATE SET z = excluded.a RETURNING a, z; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO u (a)  SELECT t.a
|             FROM t ON CONFLICT(a) DO UPDATE SET z = excluded.a
|    RETURNING u.a,
|      u.z;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO ident VALUES (1, 2); END
< error
| 428C9 cannot insert a non-DEFAULT value into column "id"
| detail: Column "id" is an identity column defined as GENERATED ALWAYS.
| hint: Use OVERRIDING SYSTEM VALUE to override.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO ident OVERRIDING SYSTEM VALUE VALUES (1, 2); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO ident (id, n) OVERRIDING SYSTEM VALUE
|    VALUES (1, 2);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO ident OVERRIDING USER VALUE SELECT a, c FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO ident (id, n) OVERRIDING USER VALUE  SELECT t.a,
|              t.c
|             FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO comp (arr[1], arr[2]) VALUES (1, 2); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO comp (arr[1], arr[2])
|    VALUES (1, 2);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO comp (cp.street, cp.num) VALUES ('s', 3); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO comp (cp.street, cp.num)
|    VALUES ('s'::text, 3);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO comp (cp.street, arr[1:2], cps[2].num) VALUES ('s', '{1,2}', 4), ('r', '{3,4}', 5); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO comp (cp.street, arr[1:2], cps[2].num) VALUES ('s'::text,'{1,2}'::integer[],4), ('r'::text,'{3,4}'::integer[],5);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO comp (cp) VALUES (ROW('s', 1)), (NULL); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO comp (cp) VALUES (ROW('s'::text, 1)), (NULL::addr);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO comp (cp) VALUES (('s', 1)::addr); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO comp (cp)
|    VALUES (ROW('s'::text, 1)::addr);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO comp (j) VALUES ('{"a": 1}'); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO comp (j)
|    VALUES ('{"a": 1}'::jsonb);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO comp (m) VALUES ('happy'); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO comp (m)
|    VALUES ('happy'::mood);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO comp (m) VALUES ('nope'); END
< error
| 22P02 invalid input value for enum mood: "nope"
| position: 90
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO comp (dm) VALUES (3); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO comp (dm)
|    VALUES (3);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a, a) VALUES (1, 2); END
< error
| 42701 column "a" specified more than once
| position: 79
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (nope) VALUES (1); END
< error
| 42703 column "nope" of relation "t" does not exist
| position: 76
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (ctid) VALUES ('(0,1)'); END
< error
| 42703 column "ctid" of relation "t" does not exist
| position: 76
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (1, 2); END
< error
| 42601 INSERT has more expressions than target columns
| position: 90
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a, b) VALUES (1); END
< error
| 42601 INSERT has more target columns than expressions
| position: 79
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES ('x'); END
< error
| 22P02 invalid input syntax for type integer: "x"
| position: 87
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES ('1'); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a)
|    VALUES (1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (now()); END
< error
| 42804 column "a" is of type integer but expression is of type timestamp with time zone
| position: 87
| hint: You will need to rewrite or cast the expression.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (1.6); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a)
|    VALUES (1.6);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) SELECT now(); END
< error
| 42804 column "a" is of type integer but expression is of type timestamp with time zone
| position: 86
| hint: You will need to rewrite or cast the expression.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (a); END
< error
| 42703 column "a" does not exist
| position: 87
| detail: There is a column named "a" in table "t", but it cannot be referenced from this part of the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (sum(1)); END
< error
| 42803 aggregate functions are not allowed in VALUES
| position: 87
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (generate_series(1, 2)); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a)
|    VALUES (generate_series(1, 2));
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (generate_series(1, 2)), (3); END
< error
| 0A000 set-returning functions are not allowed in VALUES
| position: 87
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES ((SELECT max(a) FROM u)); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a)
|    VALUES (( SELECT max(u.a) AS max
|             FROM u));
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (1), (2, 3); END
< error
| 42601 VALUES lists must all be the same length
| position: 92
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (b) VALUES (1); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (b)
|    VALUES (1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (d) VALUES (p); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (d)
|    VALUES (_f.p);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO v1 (a) VALUES (1); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO v1 (a)
|    VALUES (1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO s2.t (q) VALUES ('x') RETURNING s2.t.q; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO s2.t (q)
|    VALUES ('x'::text)
|    RETURNING t.q;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO "Mixed" ("Col", "select") VALUES (1, 'x') RETURNING "Col" AS "Out"; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO "Mixed" ("Col", "select")
|    VALUES (1, 'x'::text)
|    RETURNING "Mixed"."Col" AS "Out";
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (1) RETURNING a, a + 1, a + 1 AS n, b AS c, t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a)
|    VALUES (1)
|    RETURNING t.a,
|      (t.a + 1),
|      (t.a + 1) AS n,
|      t.b AS c,
|      t.*::t AS t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (1), (2) RETURNING a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a) VALUES (1), (2)
|    RETURNING t.a;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (1) RETURNING *; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a)
|    VALUES (1)
|    RETURNING t.a,
|      t.b,
|      t.c,
|      t.d,
|      t.j,
|      t.x,
|      t.ts,
|      t.f,
|      t.arr;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (1) RETURNING u.a; END
< error
| 42P01 missing FROM-clause entry for table "u"
| position: 100
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (1) RETURNING count(*); END
< error
| 42803 aggregate functions are not allowed in RETURNING
| position: 100
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) VALUES (1) RETURNING (SELECT max(z) FROM u WHERE u.a = t.a); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a)
|    VALUES (1)
|    RETURNING ( SELECT max(u.z) AS max
|             FROM u
|            WHERE (u.a = t.a)) AS max;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = p WHERE b = q; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = _f.p
|    WHERE (t.b = _f.q);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = a + 1, b = DEFAULT, d = 2; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = (t.a + 1), b = DEFAULT, d = 2;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE ONLY t SET a = 1; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE ONLY t SET a = 1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t AS x SET a = x.c WHERE x.a IS NULL; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t AS x SET a = x.c
|    WHERE (x.a IS NULL);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t x SET a = t.a; END
< error
| 42P01 invalid reference to FROM-clause entry for table "t"
| position: 80
| hint: Perhaps you meant to reference the table alias "x".
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET (a, b) = (1, 'x'); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1, b = 'x'::text;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET (a, b) = ROW(1, DEFAULT); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1, b = DEFAULT;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET (a, b) = (SELECT z, b FROM u WHERE u.a = t.a); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET (a, b) = ( SELECT u.z,
|              u.b
|             FROM u
|            WHERE (u.a = t.a));
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET (a, b) = (SELECT z, b FROM u WHERE u.a = t.a), c = 3, (d, f) = (SELECT 1, 2); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET (a, b) = ( SELECT u.z,
|              u.b
|             FROM u
|            WHERE (u.a = t.a)), c = 3, (d, f) = ( SELECT 1,
|              2);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET (a) = (SELECT 1); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET (a) = ( SELECT 1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET (a, b) = (SELECT 1); END
< error
| 42601 number of columns does not match number of values
| position: 83
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET (a, b) = (1, 2, 3); END
< error
| 42601 number of columns does not match number of values
| position: 83
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET (a, b) = (c, b); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = t.c, b = t.b;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = u.z FROM u WHERE u.a = t.a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = u.z
|     FROM u
|    WHERE (u.a = t.a);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = u.z FROM u JOIN s2.t t2 ON t2.a = u.a WHERE t2.a = t.a RETURNING t.*, u.b; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = u.z
|     FROM (u
|       JOIN s2.t t2 ON ((t2.a = u.a)))
|    WHERE (t2.a = t.a)
|    RETURNING t.a,
|      t.b,
|      t.c,
|      t.d,
|      t.j,
|      t.x,
|      t.ts,
|      t.f,
|      t.arr,
|      u.b;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = s.n FROM (SELECT count(*) AS n FROM u) s; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = s.n
|     FROM ( SELECT count(*) AS n
|             FROM u) s;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 FROM t; END
< error
| 42712 table name "t" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 FROM t t2 WHERE t2.a = t.a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|     FROM t t2
|    WHERE (t2.a = t.a);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 FROM LATERAL (SELECT t.a) s; END
< error
| 42P10 invalid reference to FROM-clause entry for table "t"
| position: 101
| hint: There is an entry for table "t", but it cannot be referenced from this part of the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 FROM u, LATERAL (SELECT u.a AS k) s WHERE s.k = t.a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|     FROM u,
|      LATERAL ( SELECT u.a AS k) s
|    WHERE (s.k = t.a);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = b; END
< error
| 42804 column "a" is of type integer but expression is of type text
| position: 78
| hint: You will need to rewrite or cast the expression.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = a FROM u; END
< error
| 42702 column reference "a" is ambiguous
| position: 78
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET b = z FROM u WHERE a = 1; END
< error
| 42702 column reference "a" is ambiguous
| position: 93
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET nope = 1; END
< error
| 42703 column "nope" of relation "t" does not exist
| position: 74
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET t.a = 1; END
< error
| 42703 column "t" of relation "t" does not exist
| position: 74
| hint: SET target columns cannot be qualified with the relation name.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 'x'; END
< error
| 22P02 invalid input syntax for type integer: "x"
| position: 78
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = true; END
< error
| 42804 column "a" is of type integer but expression is of type boolean
| position: 78
| hint: You will need to rewrite or cast the expression.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 WHERE a; END
< error
| 42804 argument of WHERE must be type boolean, not type integer
| position: 86
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 WHERE count(*) > 0; END
< error
| 42803 aggregate functions are not allowed in WHERE
| position: 86
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = count(*); END
< error
| 42803 aggregate functions are not allowed in UPDATE
| position: 78
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = generate_series(1, 2); END
< error
| 0A000 set-returning functions are not allowed in UPDATE
| position: 78
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET arr[1] = 5, arr[2:3] = '{1,2}', arr[:2] = '{3}'; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET arr[1] = 5, arr[2:3] = '{1,2}'::integer[], arr[:2] = '{3}'::integer[];
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE comp SET cp.num = 5, cps[1].street = 's', cp.street = 't'; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE comp SET cp.num = 5, cps[1].street = 's'::text, cp.street = 't'::text;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE comp SET cp.nope = 5; END
< error
| 42703 cannot assign to field "nope" of column "cp" because there is no such column in data type addr
| position: 77
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE comp SET cp = NULL, cp.num = 3; END
< error
| 42601 multiple assignments to same column "cp"
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a[1] = 5; END
< error
| 42804 cannot subscript type integer because it does not support subscripting
| position: 74
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a.x = 5; END
< error
| 42804 cannot assign to field "x" of column "a" because its type integer is not a composite type
| position: 74
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET j['k'] = '1', j['a']['b'] = '2'; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET j['k'::text] = '1'::jsonb, j['a'::text]['b'::text] = '2'::jsonb;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1, a = 2; END
< error
| 42601 multiple assignments to same column "a"
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 RETURNING a, old.a, new.a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING t.a,
|      old.a,
|      new.a;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old.*, new.*; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING old.a,
|      old.b,
|      old.c,
|      old.d,
|      old.j,
|      old.x,
|      old.ts,
|      old.f,
|      old.arr,
|      new.a,
|      new.b,
|      new.c,
|      new.d,
|      new.j,
|      new.x,
|      new.ts,
|      new.f,
|      new.arr;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (OLD AS o, NEW AS n) o.a, n.a, *; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING WITH (OLD AS o, NEW AS n) o.a,
|      n.a,
|      t.a,
|      t.b,
|      t.c,
|      t.d,
|      t.j,
|      t.x,
|      t.ts,
|      t.f,
|      t.arr;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (OLD AS o) o.a, new.b; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING WITH (OLD AS o) o.a,
|      new.b;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 RETURNING WITH (OLD AS new) new.a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING WITH (OLD AS new) new.a;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 RETURNING old, new AS r; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING old.*::t AS old,
|      new.*::t AS r;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 FROM u old WHERE old.a = t.a RETURNING old.b; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|     FROM u old
|    WHERE (old.a = t.a)
|    RETURNING old.b;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t old SET a = 1 RETURNING old.a, new.a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t AS old SET a = 1
|    RETURNING old.a,
|      new.a;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 RETURNING (SELECT old.a + new.a); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING ( SELECT (old.a + new.a));
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 RETURNING tableoid, ctid, old.ctid; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    RETURNING t.tableoid,
|      t.ctid,
|      old.ctid;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE v1 SET a = 1; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE v1 SET a = 1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE mv SET a = 1; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE mv SET a = 1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE sq SET last_value = 1; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE sq SET last_value = 1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE nope SET a = 1; END
< error
| 42P01 relation "nope" does not exist
| position: 68
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = (SELECT max(a) FROM u WHERE u.b = t.b) WHERE EXISTS (SELECT 1 FROM u WHERE u.a = t.a); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = ( SELECT max(u.a) AS max
|             FROM u
|            WHERE (u.b = t.b))
|    WHERE (EXISTS ( SELECT 1
|             FROM u
|            WHERE (u.a = t.a)));
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = CASE WHEN a > 1 THEN 2 ELSE 3 END, b = COALESCE(b, q, 'none'); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a =
|          CASE
|              WHEN (t.a > 1) THEN 2
|              ELSE 3
|          END, b = COALESCE(t.b, _f.q, 'none'::text);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 WHERE CURRENT OF cur; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET a = 1
|    WHERE CURRENT OF cur;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM ONLY t WHERE a = 1; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM ONLY t
|    WHERE (t.a = 1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM t x WHERE x.a = p RETURNING *; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM t AS x
|    WHERE (x.a = _f.p)
|    RETURNING x.a,
|      x.b,
|      x.c,
|      x.d,
|      x.j,
|      x.x,
|      x.ts,
|      x.f,
|      x.arr;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM t USING u WHERE t.a = u.a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM t
|     USING u
|    WHERE (t.a = u.a);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM t USING u, s2.t s WHERE t.a = u.a AND s.a = u.a RETURNING u.*; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM t
|     USING u,
|      s2.t s
|    WHERE ((t.a = u.a) AND (s.a = u.a))
|    RETURNING u.a,
|      u.b,
|      u.z;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM t USING t WHERE true; END
< error
| 42712 table name "t" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM t USING u LEFT JOIN s2.t s ON s.a = u.a WHERE t.a = u.a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM t
|     USING (u
|       LEFT JOIN s2.t s ON ((s.a = u.a)))
|    WHERE (t.a = u.a);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM t WHERE a IN (SELECT a FROM u); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM t
|    WHERE (t.a IN ( SELECT u.a
|             FROM u));
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM t WHERE nope = 1; END
< error
| 42703 column "nope" does not exist
| position: 81
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM t RETURNING old.a, new.a; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM t
|    RETURNING old.a,
|      new.a;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM t WHERE ctid = '(0,1)'; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM t
|    WHERE (t.ctid = '(0,1)'::tid);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH RECURSIVE r(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM r WHERE n < 5) DELETE FROM t USING r WHERE a = r.n; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  WITH RECURSIVE r(n) AS (
|           SELECT 1 AS "?column?"
|          UNION ALL
|           SELECT (r_1.n + 1)
|             FROM r r_1
|            WHERE (r_1.n < 5)
|          )
|   DELETE FROM t
|     USING r
|    WHERE (t.a = r.n);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO t
|     USING u
|     ON (t.a = u.a)
|     WHEN MATCHED
|      THEN DELETE;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN UPDATE SET b = u.b, c = t.c + 1 WHEN NOT MATCHED THEN INSERT (a, b) VALUES (u.a, u.b); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO t
|     USING u
|     ON (t.a = u.a)
|     WHEN MATCHED
|      THEN UPDATE SET b = u.b, c = (t.c + 1)
|     WHEN NOT MATCHED
|      THEN INSERT (a, b)
|       VALUES (u.a, u.b);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t AS x USING (SELECT a, b FROM u) s ON x.a = s.a WHEN MATCHED AND x.c > 1 THEN DO NOTHING WHEN MATCHED THEN UPDATE SET (b, c) = (s.b, 2) WHEN NOT MATCHED AND s.a > 0 THEN INSERT VALUES (s.a); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO t AS x
|     USING ( SELECT u.a,
|              u.b
|             FROM u) s
|     ON (x.a = s.a)
|     WHEN MATCHED
|      AND (x.c > 1)
|      THEN DO NOTHING
|     WHEN MATCHED
|      THEN UPDATE SET b = s.b, c = 2
|     WHEN NOT MATCHED
|      AND (s.a > 0)
|      THEN INSERT (a)
|       VALUES (s.a);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED BY SOURCE THEN DELETE WHEN NOT MATCHED BY TARGET THEN INSERT (a) VALUES (DEFAULT); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO t
|     USING u
|     ON (t.a = u.a)
|     WHEN NOT MATCHED BY SOURCE
|      THEN DELETE
|     WHEN NOT MATCHED BY TARGET
|      THEN INSERT (a)
|       VALUES (DEFAULT);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT DEFAULT VALUES; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO t
|     USING u
|     ON (t.a = u.a)
|     WHEN NOT MATCHED
|      THEN INSERT DEFAULT VALUES;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED BY SOURCE THEN UPDATE SET b = u.b; END
< error
| 42P01 invalid reference to FROM-clause entry for table "u"
| position: 142
| detail: There is an entry for table "u", but it cannot be referenced from this part of the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN NOT MATCHED THEN INSERT (a) VALUES (t.a); END
< error
| 42P01 invalid reference to FROM-clause entry for table "t"
| position: 136
| detail: There is an entry for table "t", but it cannot be referenced from this part of the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE WHEN MATCHED THEN DO NOTHING; END
< error
| 42601 unreachable WHEN clause specified after unconditional WHEN clause
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON a = 1 WHEN MATCHED THEN DELETE; END
< error
| 42702 column reference "a" is ambiguous
| position: 85
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING t ON true WHEN MATCHED THEN DELETE; END
< error
| 42712 name "t" specified more than once
| detail: The name is used both as MERGE target table and data source.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO ONLY t USING ONLY t t2 ON t.a = t2.a WHEN MATCHED THEN DELETE; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO ONLY t
|     USING ONLY t t2
|     ON (t.a = t2.a)
|     WHEN MATCHED
|      THEN DELETE;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN UPDATE SET b = u.b RETURNING merge_action(), t.*, u.b; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO t
|     USING u
|     ON (t.a = u.a)
|     WHEN MATCHED
|      THEN UPDATE SET b = u.b
|    RETURNING MERGE_ACTION() AS "merge_action",
|      t.a,
|      t.b,
|      t.c,
|      t.d,
|      t.j,
|      t.x,
|      t.ts,
|      t.f,
|      t.arr,
|      u.b;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN UPDATE SET b = u.b RETURNING *; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO t
|     USING u
|     ON (t.a = u.a)
|     WHEN MATCHED
|      THEN UPDATE SET b = u.b
|    RETURNING u.a,
|      u.b,
|      u.z,
|      t.a,
|      t.b,
|      t.c,
|      t.d,
|      t.j,
|      t.x,
|      t.ts,
|      t.f,
|      t.arr;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE RETURNING old.a, new.a, (SELECT merge_action()); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO t
|     USING u
|     ON (t.a = u.a)
|     WHEN MATCHED
|      THEN DELETE
|    RETURNING old.a,
|      new.a,
|      ( SELECT MERGE_ACTION() AS "merge_action") AS "merge_action";
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO ident USING u ON ident.id = u.a WHEN NOT MATCHED THEN INSERT (id, n) OVERRIDING SYSTEM VALUE VALUES (u.a, 1); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO ident
|     USING u
|     ON (ident.id = u.a)
|     WHEN NOT MATCHED
|      THEN INSERT (id, n) OVERRIDING SYSTEM VALUE
|       VALUES (u.a, 1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH w AS (SELECT a FROM u) MERGE INTO t USING w ON t.a = w.a WHEN MATCHED THEN DELETE; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  WITH w AS (
|           SELECT u.a
|             FROM u
|          )
|   MERGE INTO t
|     USING w
|     ON (t.a = w.a)
|     WHEN MATCHED
|      THEN DELETE;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH m AS (MERGE INTO t USING u ON t.a = u.a WHEN MATCHED THEN DELETE RETURNING t.a) SELECT * FROM m; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  WITH m AS (
|           MERGE INTO t
|             USING u
|             ON (t.a = u.a)
|             WHEN MATCHED
|              THEN DELETE
|            RETURNING t.a
|          )
|   SELECT m.a
|     FROM m;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO v1 USING u ON v1.a = u.a WHEN MATCHED THEN DELETE; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO v1
|     USING u
|     ON (v1.a = u.a)
|     WHEN MATCHED
|      THEN DELETE;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO mv USING u ON mv.a = u.a WHEN MATCHED THEN DELETE; END
< error
| 0A000 cannot execute MERGE on relation "mv"
| detail: This operation is not supported for materialized views.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET a = 1 RETURNING merge_action(); END
< error
| 42601 MERGE_ACTION() can only be used in the RETURNING list of a MERGE command
| position: 90
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT p, q; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT p AS p,
|      q AS q;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT p + 1 AS n; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT (p + 1) AS n;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT a FROM t WHERE a = p; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT t.a
|     FROM t
|    WHERE (t.a = _f.p);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT t.a, _f.p FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT t.a,
|      _f.p AS p
|     FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT $1, $2 || 'x'; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT p,
|      (q || 'x'::text);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT (SELECT p), (SELECT a FROM t LIMIT p); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT ( SELECT p AS p) AS p,
|      ( SELECT t.a
|             FROM t
|           LIMIT _f.p) AS a;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT p FROM (SELECT 1) s; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT _f.p AS p
|     FROM ( SELECT 1 AS "?column?") s;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT relname, relkind FROM pg_class WHERE oid = 'pg_class'::regclass; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT pg_class.relname,
|      pg_class.relkind
|     FROM pg_class
|    WHERE (pg_class.oid = ('pg_class'::regclass)::oid);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT c.relname, n.nspname FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE c.relkind IN ('r', 'v'); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT c.relname,
|      n.nspname
|     FROM (pg_class c
|       JOIN pg_namespace n ON ((n.oid = c.relnamespace)))
|    WHERE (c.relkind = ANY (ARRAY['r'::"char", 'v'::"char"]));
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT * FROM pg_am; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT pg_am.oid,
|      pg_am.amname,
|      pg_am.amhandler,
|      pg_am.amtype
|     FROM pg_am;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT count(*) FROM information_schema.tables; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT count(*) AS count
|     FROM information_schema.tables;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT nope FROM pg_class; END
< error
| 42703 column "nope" does not exist
| position: 68
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT unnest(conkey) FROM pg_constraint WHERE conrelid = p::oid; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT unnest(pg_constraint.conkey) AS unnest
|     FROM pg_constraint
|    WHERE (pg_constraint.conrelid = (_f.p)::oid);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT nextval('sq'), nextval('sq'::regclass), currval('public.sq'); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT nextval('sq'::regclass) AS nextval,
|      nextval('sq'::regclass) AS nextval,
|      currval('sq'::regclass) AS currval;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT nextval('nope'); END
< error
| 42P01 relation "nope" does not exist
| position: 76
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT 'x'::text, NULL, 1 AS one, 'y'; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT 'x'::text AS text,
|      NULL::text,
|      1 AS one,
|      'y'::text;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT public.fu(a) FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT fu(t.a) AS fu
|     FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT s2.fq(1), fu(p); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT s2.fq(1) AS fq,
|      fu(p) AS fu;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT 1 INTO x; END
< error
| 42601 SELECT ... INTO is not allowed here
| position: 75
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO pg_class (relname) VALUES ('x'); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO pg_class (relname)
|    VALUES ('x'::name);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO gen VALUES (1, 2); END
< error
| 428C9 cannot insert a non-DEFAULT value into column "g"
| detail: Column "g" is a generated column.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO gen VALUES (1, DEFAULT); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO gen (a, g)
|    VALUES (1, DEFAULT);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO gen VALUES (1, DEFAULT), (2, DEFAULT); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO gen (a, g) VALUES (1,DEFAULT), (2,DEFAULT);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO gen VALUES (1, DEFAULT), (2, 3); END
< error
| 428C9 cannot insert a non-DEFAULT value into column "g"
| detail: Column "g" is a generated column.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO gen SELECT 1, 2; END
< error
| 428C9 cannot insert a non-DEFAULT value into column "g"
| detail: Column "g" is a generated column.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO gen (a) SELECT 1; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO gen (a)  SELECT 1;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE gen SET g = 1; END
< error
| 428C9 column "g" can only be updated to DEFAULT
| detail: Column "g" is a generated column.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE gen SET g = DEFAULT; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE gen SET g = DEFAULT;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE ident SET id = 5; END
< error
| 428C9 column "id" can only be updated to DEFAULT
| detail: Column "id" is an identity column defined as GENERATED ALWAYS.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE ident SET id = DEFAULT; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE ident SET id = DEFAULT;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO ident VALUES (DEFAULT, 1); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO ident (id, n)
|    VALUES (DEFAULT, 1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO ident (n) VALUES (1); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO ident (n)
|    VALUES (1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO ident OVERRIDING USER VALUE VALUES (1, 2); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO ident (id, n) OVERRIDING USER VALUE
|    VALUES (1, 2);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO ident SELECT 1, 2; END
< error
| 428C9 cannot insert a non-DEFAULT value into column "id"
| detail: Column "id" is an identity column defined as GENERATED ALWAYS.
| hint: Use OVERRIDING SYSTEM VALUE to override.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO va VALUES (1); END
< error
| 55000 cannot insert into view "va"
| detail: Views that return aggregate functions are not automatically updatable.
| hint: To enable inserting into the view, provide an INSTEAD OF INSERT trigger or an unconditional ON INSERT DO INSTEAD rule.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE va SET n = 1; END
< error
| 55000 cannot update view "va"
| detail: Views that return aggregate functions are not automatically updatable.
| hint: To enable updating the view, provide an INSTEAD OF UPDATE trigger or an unconditional ON UPDATE DO INSTEAD rule.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM va; END
< error
| 55000 cannot delete from view "va"
| detail: Views that return aggregate functions are not automatically updatable.
| hint: To enable deleting from the view, provide an INSTEAD OF DELETE trigger or an unconditional ON DELETE DO INSTEAD rule.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO vi VALUES (1); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO vi (n)
|    VALUES (1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE vi SET n = 1; END
< error
| 55000 cannot update view "vi"
| detail: Views that return aggregate functions are not automatically updatable.
| hint: To enable updating the view, provide an INSTEAD OF UPDATE trigger or an unconditional ON UPDATE DO INSTEAD rule.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH w AS (INSERT INTO gen VALUES (1, 2) RETURNING a) SELECT * FROM w; END
< error
| 428C9 cannot insert a non-DEFAULT value into column "g"
| detail: Column "g" is a generated column.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO gen USING u ON gen.a = u.a WHEN MATCHED THEN UPDATE SET g = 1; END
< error
| 428C9 column "g" can only be updated to DEFAULT
| detail: Column "g" is a generated column.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO va USING u ON va.n = u.a WHEN MATCHED THEN DELETE; END
< error
| 55000 cannot delete from view "va"
| detail: Views that return aggregate functions are not automatically updatable.
| hint: To enable deleting from the view using MERGE, provide an INSTEAD OF DELETE trigger.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO v1 (a) VALUES (1) ON CONFLICT DO NOTHING; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO v1 (a)
|    VALUES (1) ON CONFLICT DO NOTHING;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT "Fu"(1), "Fu"(b => 3, a => p), public."Fu"(p, VARIADIC NULL); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT "Fu"(1) AS "Fu",
|      "Fu"(b => 3, a => p) AS "Fu",
|      "Fu"(p, NULL::integer) AS "Fu";
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT "Fu"(b => 3, a => p); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT "Fu"(b => 3, a => p) AS "Fu";
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT s2.agg(a), count(DISTINCT b) FILTER (WHERE a > p) FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT s2.agg(t.a) AS agg,
|      count(DISTINCT t.b) FILTER (WHERE (t.a > _f.p)) AS count
|     FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT s2.agg(a) OVER (PARTITION BY b) FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT s2.agg(t.a) OVER (PARTITION BY t.b) AS agg
|     FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT p IS NULL, q || p::text, -p, (p + 1) * 2, p BETWEEN 1 AND 2, p = ANY (ARRAY[1, 2]); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT (p IS NULL),
|      (q || (p)::text),
|      (- p),
|      ((p + 1) * 2),
|      ((p >= 1) AND (p <= 2)),
|      (p = ANY (ARRAY[1, 2]));
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT CASE p WHEN 1 THEN q ELSE 'z' END; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT
|          CASE p
|              WHEN 1 THEN q
|              ELSE 'z'::text
|          END AS "case";
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT a FROM t WHERE b = q UNION ALL SELECT p ORDER BY 1 LIMIT p; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT t.a
|     FROM t
|    WHERE (t.b = _f.q)
|  UNION ALL
|   SELECT _f.p AS p
|   ORDER BY 1
|  LIMIT _f.p;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT a FROM t WHERE (a, b) IN (SELECT a, b FROM u); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT t.a
|     FROM t
|    WHERE ((t.a, t.b) IN ( SELECT u.a,
|              u.b
|             FROM u));
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT * FROM generate_series(1, p) g; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT g.g
|     FROM generate_series(1, _f.p) g(g);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT * FROM generate_series(1, p) WITH ORDINALITY AS g(x, y); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT g.x,
|      g.y
|     FROM generate_series(1, _f.p) WITH ORDINALITY g(x, y);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT * FROM t WHERE a = (SELECT max(u.a) FROM u WHERE u.b = t.b AND u.z = p) FOR UPDATE; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT t.a,
|      t.b,
|      t.c,
|      t.d,
|      t.j,
|      t.x,
|      t.ts,
|      t.f,
|      t.arr
|     FROM t
|    WHERE (t.a = ( SELECT max(u.a) AS max
|             FROM u
|            WHERE ((u.b = t.b) AND (u.z = _f.p))))
|   FOR UPDATE OF t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT j ->> 'a', j['a'], j['a']['b'], arr[1], arr[p], arr[1:p] FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT (t.j ->> 'a'::text),
|      t.j['a'::text] AS j,
|      t.j['a'::text]['b'::text] AS j,
|      t.arr[1] AS arr,
|      t.arr[_f.p] AS arr,
|      t.arr[1:_f.p] AS arr
|     FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT a[1] FROM t; END
< error
| 42804 cannot subscript type integer because it does not support subscripting
| position: 68
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT arr['x'] FROM t; END
< error
| 22P02 invalid input syntax for type integer: "x"
| position: 72
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT (cp).num, (cps[1]).street, cps[1].num FROM comp; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT (comp.cp).num AS num,
|      comp.cps[1].street AS street,
|      comp.cps[1].num AS num
|     FROM comp;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT (cp).nope FROM comp; END
< error
| 42703 column "nope" not found in data type addr
| position: 69
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT ROW(1, 'x')::addr, (ROW(1, 'x')::addr).street, ROW(1, 2) = ROW(p, 3); END
< error
| 22P02 invalid input syntax for type integer: "x"
| position: 75
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT x.* FROM comp, LATERAL unnest(cps) x; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT x.street,
|      x.num
|     FROM comp,
|      LATERAL unnest(comp.cps) x(street, num);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT EXISTS (SELECT 1 FROM u WHERE u.a = p), ARRAY(SELECT a FROM u ORDER BY a); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT (EXISTS ( SELECT 1
|             FROM u
|            WHERE (u.a = _f.p))) AS "exists",
|      ARRAY( SELECT u.a
|             FROM u
|            ORDER BY u.a) AS "array";
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT count(*) FROM t GROUP BY ROLLUP (a, b) HAVING count(*) > p; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT count(*) AS count
|     FROM t
|    GROUP BY ROLLUP(t.a, t.b)
|   HAVING (count(*) > _f.p);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT DISTINCT ON (a) a, b FROM t ORDER BY a, b DESC; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT DISTINCT ON (t.a) t.a,
|      t.b
|     FROM t
|    ORDER BY t.a, t.b DESC;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT row_number() OVER w, sum(a) OVER (w ROWS 2 PRECEDING) FROM t WINDOW w AS (PARTITION BY b ORDER BY a); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT row_number() OVER w AS row_number,
|      sum(t.a) OVER (w ROWS 2 PRECEDING) AS sum
|     FROM t
|    WINDOW w AS (PARTITION BY t.b ORDER BY t.a);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT now()::date, current_date, interval '1 day' * p; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT (now())::date AS now,
|      CURRENT_DATE AS "current_date",
|      ('1 day'::interval * (p)::double precision);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT t FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT t.*::t AS t
|     FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT t.*::text FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT (t.*)::text AS t
|     FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT t::text FROM t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT (t.*)::text AS t
|     FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT _f.q FROM (SELECT 1 AS q) s; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT _f.q AS q
|     FROM ( SELECT 1 AS q) s;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT q FROM (SELECT 1 AS q) s; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT s.q
|     FROM ( SELECT 1 AS q) s;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT _f.nope; END
< error
| 42P01 missing FROM-clause entry for table "_f"
| position: 68
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT nope; END
< error
| 42703 column "nope" does not exist
| position: 68
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT nope(1); END
< error
| 42883 function nope(integer) does not exist
| position: 68
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT $3; END
< error
| 42P02 there is no parameter $3
| position: 68
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC VALUES (1, p), (2, 3); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  VALUES (1,_f.p), (2,3);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC VALUES (p); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  VALUES (_f.p);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC TABLE t; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT t.a,
|      t.b,
|      t.c,
|      t.d,
|      t.j,
|      t.x,
|      t.ts,
|      t.f,
|      t.arr
|     FROM t;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  SELECT;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE t SET arr[1:2][3] = '{1}', arr[1][2] = 5; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE t SET arr[1:2][1:3] = '{1}'::integer[], arr[1][2] = 5;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE comp SET cps[1:2] = NULL, arr[1.6] = 2; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  UPDATE comp SET cps[1:2] = NULL::addr[], arr[1.6] = 2;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE comp SET cps[1].num[2] = 1; END
< error
| 42804 cannot subscript type integer because it does not support subscripting
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC SELECT (string_to_array(q, ','))[p], ($2)[1]; END
< error
| 42804 cannot subscript type text because it does not support subscripting
| position: 99
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a) VALUES (1) ON CONFLICT (a DESC) DO NOTHING; END
< error
| 42P10 ASC/DESC is not allowed in ON CONFLICT clause
| position: 102
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO u (a) VALUES (1) ON CONFLICT (a NULLS FIRST) DO NOTHING; END
< error
| 42P10 NULLS FIRST/LAST is not allowed in ON CONFLICT clause
| position: 102
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO comp (dm) VALUES ('3'), (NULL); END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO comp (dm) VALUES (3), (NULL::integer);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO t (a) SELECT '5'; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO t (a)  SELECT '5';
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM v_sum; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM v_sum;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM v_none; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM v_none;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM v_over WHERE x > 1; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM v_over
|    WHERE (v_over.x > 1);
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM v_dist; END
< error
| 55000 cannot delete from view "v_dist"
| detail: Views containing DISTINCT are not automatically updatable.
| hint: To enable deleting from the view, provide an INSTEAD OF DELETE trigger or an unconditional ON DELETE DO INSTEAD rule.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC UPDATE v_sum SET x = 1; END
< error
| 55000 cannot update view "v_sum"
| detail: Views that have no updatable columns are not automatically updatable.
| hint: To enable updating the view, provide an INSTEAD OF UPDATE trigger or an unconditional ON UPDATE DO INSTEAD rule.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO v_sum VALUES (1); END
< error
| 55000 cannot insert into view "v_sum"
| detail: Views that have no updatable columns are not automatically updatable.
| hint: To enable inserting into the view, provide an INSTEAD OF INSERT trigger or an unconditional ON INSERT DO INSTEAD rule.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO v_sum DEFAULT VALUES; END
< error
| 55000 cannot insert into view "v_sum"
| detail: Views that have no updatable columns are not automatically updatable.
| hint: To enable inserting into the view, provide an INSTEAD OF INSERT trigger or an unconditional ON INSERT DO INSTEAD rule.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC WITH d AS (DELETE FROM v_sum RETURNING x) SELECT x FROM d; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  WITH d AS (
|           DELETE FROM v_sum
|            RETURNING v_sum.x
|          )
|   SELECT d.x
|     FROM d;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO v_sum USING u ON v_sum.x = u.a WHEN MATCHED THEN DELETE; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO v_sum
|     USING u
|     ON (v_sum.x = u.a)
|     WHEN MATCHED
|      THEN DELETE;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO v_sum USING u ON v_sum.x = u.a WHEN MATCHED THEN DO NOTHING; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO v_sum
|     USING u
|     ON (v_sum.x = u.a)
|     WHEN MATCHED
|      THEN DO NOTHING;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO v_sum USING u ON v_sum.x = u.a WHEN NOT MATCHED THEN INSERT VALUES (1); END
< error
| 55000 cannot insert into view "v_sum"
| detail: Views that have no updatable columns are not automatically updatable.
| hint: To enable inserting into the view using MERGE, provide an INSTEAD OF INSERT trigger.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO v_sum USING u ON v_sum.x = u.a WHEN MATCHED THEN UPDATE SET x = 1; END
< error
| 55000 cannot update view "v_sum"
| detail: Views that have no updatable columns are not automatically updatable.
| hint: To enable updating the view using MERGE, provide an INSTEAD OF UPDATE trigger.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO v_dist USING u ON v_dist.a = u.a WHEN MATCHED THEN DELETE; END
< error
| 55000 cannot delete from view "v_dist"
| detail: Views containing DISTINCT are not automatically updatable.
| hint: To enable deleting from the view using MERGE, provide an INSTEAD OF DELETE trigger.
| where: SQL function "_f"
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC MERGE INTO v_dist USING u ON v_dist.a = u.a WHEN MATCHED THEN DO NOTHING; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  MERGE INTO v_dist
|     USING u
|     ON (v_dist.a = u.a)
|     WHEN MATCHED
|      THEN DO NOTHING;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC INSERT INTO v_gen DEFAULT VALUES; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  INSERT INTO v_gen DEFAULT VALUES;
| END
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE FUNCTION _f(p int, q text) RETURNS void BEGIN ATOMIC DELETE FROM v_gen; END
< ok 0 -
> query
| SELECT pg_get_function_sqlbody('_f'::regproc)
< result
< column "pg_get_function_sqlbody" "TEXT"
< row
: string
| BEGIN ATOMIC
|  DELETE FROM v_gen;
| END
> exec
| ROLLBACK
< ok 0 -
