-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12

== TestViewTextMatchesPostgreSQL default#1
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
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS CURRENT ROW EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS CURRENT ROW EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS CURRENT ROW EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS CURRENT ROW EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS CURRENT ROW EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS CURRENT ROW EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS CURRENT ROW EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS 1 PRECEDING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS 1 PRECEDING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS 1 PRECEDING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS 1 PRECEDING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS 1 PRECEDING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS 1 PRECEDING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS 1 PRECEDING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS 1 PRECEDING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND 1 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a ROWS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE CURRENT ROW EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE CURRENT ROW EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE CURRENT ROW EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE CURRENT ROW EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE CURRENT ROW EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE CURRENT ROW EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE CURRENT ROW EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE 1 PRECEDING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE 1 PRECEDING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE 1 PRECEDING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE 1 PRECEDING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE 1 PRECEDING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE 1 PRECEDING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE 1 PRECEDING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE 1 PRECEDING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND 1 FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND 1 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND 1 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 FOLLOWING AND 2 FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 FOLLOWING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN 1 FOLLOWING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS CURRENT ROW EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS CURRENT ROW EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS CURRENT ROW EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS CURRENT ROW EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS CURRENT ROW EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS CURRENT ROW EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS CURRENT ROW EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS 1 PRECEDING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS 1 PRECEDING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS 1 PRECEDING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS 1 PRECEDING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS 1 PRECEDING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS 1 PRECEDING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS 1 PRECEDING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS 1 PRECEDING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND 2 FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 FOLLOWING AND 2 FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 FOLLOWING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 FOLLOWING AND 2 FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE GROUP) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE TIES) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE NO OTHERS) AS s FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING) AS s
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a ROWS UNBOUNDED PRECEDING);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a ROWS CURRENT ROW EXCLUDE GROUP)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a ROWS CURRENT ROW EXCLUDE GROUP);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a ROWS 1 PRECEDING EXCLUDE NO OTHERS)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a ROWS 1 PRECEDING);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a ROWS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE TIES)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE TIES);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a ROWS BETWEEN 1 PRECEDING AND CURRENT ROW);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE GROUP)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a ROWS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE GROUP);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING EXCLUDE NO OTHERS)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a ROWS BETWEEN 1 FOLLOWING AND 2 FOLLOWING);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING EXCLUDE CURRENT ROW)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a RANGE UNBOUNDED PRECEDING EXCLUDE CURRENT ROW);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a RANGE CURRENT ROW EXCLUDE TIES)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a RANGE CURRENT ROW EXCLUDE TIES);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE GROUP)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE GROUP);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING EXCLUDE NO OTHERS)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND 2 FOLLOWING);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE TIES)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE TIES);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a RANGE BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING EXCLUDE GROUP)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a GROUPS UNBOUNDED PRECEDING EXCLUDE GROUP);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a GROUPS CURRENT ROW EXCLUDE NO OTHERS)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a GROUPS CURRENT ROW);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND CURRENT ROW EXCLUDE CURRENT ROW);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE TIES)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN UNBOUNDED PRECEDING AND UNBOUNDED FOLLOWING EXCLUDE TIES);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND 1 FOLLOWING);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE GROUP)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN 1 PRECEDING AND CURRENT ROW EXCLUDE GROUP);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING EXCLUDE NO OTHERS)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN 2 PRECEDING AND 1 PRECEDING);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w AS s FROM t WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w AS s
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a GROUPS BETWEEN CURRENT ROW AND UNBOUNDED FOLLOWING EXCLUDE CURRENT ROW);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w, sum(c) OVER (w ORDER BY a) FROM t WINDOW w AS (PARTITION BY c)
< error
| 42701 column "sum" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (w), avg(a) OVER (w ROWS CURRENT ROW) FROM t WINDOW w AS (PARTITION BY c ORDER BY a)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (w) AS sum,
|     avg(a) OVER (w ROWS CURRENT ROW) AS avg
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT rank() OVER (ORDER BY a DESC, c NULLS FIRST) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT rank() OVER (ORDER BY a DESC, c NULLS FIRST) AS rank
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) FILTER (WHERE c > 1) OVER (ORDER BY a) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) FILTER (WHERE (c > 1)) OVER (ORDER BY a) AS sum
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER w2 FROM t WINDOW w AS (PARTITION BY c), w2 AS (w ORDER BY a)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER w2 AS sum
|    FROM t
|   WINDOW w AS (PARTITION BY c), w2 AS (w ORDER BY a);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM ONLY t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM ONLY t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM ONLY t x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM ONLY t x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM ONLY (t)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM ONLY t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t *
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x.a FROM ONLY t x JOIN ONLY u USING (a)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT x.a
|    FROM (ONLY t x
|      JOIN ONLY u USING (a));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM ONLY t TABLESAMPLE bernoulli (5)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM ONLY t TABLESAMPLE bernoulli (5);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM t TABLESAMPLE system (10) REPEATABLE (1)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b,
|     c,
|     d,
|     j,
|     x,
|     ts,
|     f,
|     arr
|    FROM t TABLESAMPLE system (10) REPEATABLE (1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM t x TABLESAMPLE system (10.5)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b,
|     c,
|     d,
|     j,
|     x,
|     ts,
|     f,
|     arr
|    FROM t x TABLESAMPLE system (10.5);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, count(*) FROM t GROUP BY DISTINCT ROLLUP (a, c), ROLLUP (a, b)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     count(*) AS count
|    FROM t
|   GROUP BY DISTINCT ROLLUP(a, c), ROLLUP(a, b);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t GROUP BY DISTINCT a
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   GROUP BY DISTINCT a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, c, count(*) FROM t GROUP BY GROUPING SETS ((a, c), a, ())
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     c,
|     count(*) AS count
|    FROM t
|   GROUP BY GROUPING SETS ((a, c), (a), ());
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, c FROM t GROUP BY CUBE (a, c)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     c
|    FROM t
|   GROUP BY CUBE(a, c);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, c, b FROM t GROUP BY ROLLUP ((a, c), b)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     c,
|     b
|    FROM t
|   GROUP BY ROLLUP((a, c), b);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t GROUP BY GROUPING SETS (a, ROLLUP (c, b), CUBE (d))
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   GROUP BY GROUPING SETS ((a), ROLLUP(c, b), CUBE(d));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, GROUPING(a, c) FROM t GROUP BY a, CUBE (c)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     GROUPING(a, c) AS "grouping"
|    FROM t
|   GROUP BY a, CUBE(c);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t GROUP BY a, ()
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   GROUP BY a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT count(*) FROM t GROUP BY ()
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT count(*) AS count
|    FROM t
|   GROUP BY ();
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a FETCH FIRST 3 ROWS WITH TIES
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY a
|  FETCH FIRST (3) ROWS WITH TIES;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a FETCH FIRST ROW WITH TIES
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY a
|  FETCH FIRST (1) ROWS WITH TIES;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a FETCH FIRST ROW ONLY
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY a
|  LIMIT 1;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a FETCH FIRST (1 + 2) ROWS WITH TIES
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY a
|  FETCH FIRST ((1 + 2)) ROWS WITH TIES;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a OFFSET 2 ROWS FETCH NEXT 3 ROWS WITH TIES
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY a
|  OFFSET 2
|  FETCH FIRST (3) ROWS WITH TIES;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a LIMIT 3 OFFSET 2
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY a
|  OFFSET 2
|  LIMIT 3;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a LIMIT ALL
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY a
|  LIMIT ALL;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a LIMIT NULL
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY a
|  LIMIT ALL;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a OFFSET 2
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY a
|  OFFSET 2;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a LIMIT 1 + 1
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY a
|  LIMIT (1 + 1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY a USING <
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY a USING >
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY a DESC;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY a USING > NULLS LAST
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY a DESC NULLS LAST;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY a USING < NULLS FIRST
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY a NULLS FIRST;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY b USING ~<~
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY b USING ~<~ NULLS LAST;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY b USING ~>~
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY b USING ~>~ NULLS FIRST;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY b USING ~>~ NULLS LAST
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY b USING ~>~ NULLS LAST;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY a USING OPERATOR(pg_catalog.>)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY a DESC;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY a DESC NULLS LAST
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY a DESC NULLS LAST;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY a ASC NULLS FIRST
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY a NULLS FIRST;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY a + c DESC
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY (a + c) DESC;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY 1 DESC
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY a DESC;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t ORDER BY b COLLATE "C"
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM t
|   ORDER BY (b COLLATE "C");
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT array_agg(a ORDER BY a USING >) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT array_agg(a ORDER BY a DESC) AS array_agg
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT string_agg(b, ',' ORDER BY b USING ~<~) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT string_agg(b, ','::text ORDER BY b USING ~<~ NULLS LAST) AS string_agg
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT rank() OVER (ORDER BY b USING ~>~) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT rank() OVER (ORDER BY b USING ~>~ NULLS FIRST) AS rank
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT ON (a) a, b FROM t ORDER BY a USING >, b
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT ON (a) a,
|     b
|    FROM t
|   ORDER BY a DESC, b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT array_agg(DISTINCT a ORDER BY a DESC) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT array_agg(DISTINCT a ORDER BY a DESC) AS array_agg
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT percentile_cont(0.5) WITHIN GROUP (ORDER BY f DESC) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT percentile_cont((0.5)::double precision) WITHIN GROUP (ORDER BY f DESC) AS percentile_cont
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT mode() WITHIN GROUP (ORDER BY a) FILTER (WHERE a > 1) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT mode() WITHIN GROUP (ORDER BY a) FILTER (WHERE (a > 1)) AS mode
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a) AS (SELECT 1 UNION ALL SELECT a + 1 FROM x) SEARCH DEPTH FIRST BY a SET o SELECT * FROM x
< error
| 42P16 column "o" has pseudo-type record[]
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a, b) AS (SELECT a, c FROM t UNION ALL SELECT x.a, t.c FROM x JOIN t ON t.a = x.b) SEARCH DEPTH FIRST BY a SET o SELECT * FROM x
< error
| 42P16 column "o" has pseudo-type record[]
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a) AS (SELECT 1 UNION ALL SELECT a + 1 FROM x) SEARCH BREADTH FIRST BY a SET o SELECT a, o FROM x
< error
| 42P16 column "o" has pseudo-type record
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a, b) AS (SELECT a, c FROM t UNION ALL SELECT x.a, t.c FROM x JOIN t ON t.a = x.b) SEARCH BREADTH FIRST BY a SET o SELECT a, o FROM x
< error
| 42P16 column "o" has pseudo-type record
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a, b) AS (SELECT a, c FROM t UNION ALL SELECT x.a, t.c FROM x JOIN t ON t.a = x.b) SEARCH BREADTH FIRST BY a, b SET "Ord" SELECT * FROM x
< error
| 42P16 column "Ord" has pseudo-type record
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a) AS (SELECT 1 UNION ALL SELECT a + 1 FROM x) CYCLE a SET c USING p SELECT * FROM x
< error
| 42P16 column "p" has pseudo-type record[]
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a, b) AS (SELECT a, c FROM t UNION ALL SELECT x.a, t.c FROM x JOIN t ON t.a = x.b) CYCLE a SET c USING p SELECT * FROM x
< error
| 42P16 column "p" has pseudo-type record[]
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a, b) AS (SELECT a, c FROM t UNION ALL SELECT x.a, t.c FROM x JOIN t ON t.a = x.b) CYCLE a, b SET c USING p SELECT a, c, p FROM x
< error
| 42P16 column "p" has pseudo-type record[]
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a) AS (SELECT 1 UNION ALL SELECT a + 1 FROM x) CYCLE a SET c TO 'Y' DEFAULT 'N' USING p SELECT * FROM x
< error
| 42P16 column "p" has pseudo-type record[]
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a, b) AS (SELECT a, c FROM t UNION ALL SELECT x.a, t.c FROM x JOIN t ON t.a = x.b) CYCLE a SET c TO 'Y' DEFAULT 'N' USING p SELECT * FROM x
< error
| 42P16 column "p" has pseudo-type record[]
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a) AS (SELECT 1 UNION ALL SELECT a + 1 FROM x) CYCLE a SET c TO 1 DEFAULT 0 USING p SELECT c FROM x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  WITH RECURSIVE x(a) AS (
|          SELECT 1 AS "?column?"
|         UNION ALL
|          SELECT (x_1.a + 1)
|            FROM x x_1
|         ) CYCLE a SET c TO 1 DEFAULT 0 USING p
|  SELECT c
|    FROM x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a, b) AS (SELECT a, c FROM t UNION ALL SELECT x.a, t.c FROM x JOIN t ON t.a = x.b) CYCLE a SET c TO 1 DEFAULT 0 USING p SELECT c FROM x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  WITH RECURSIVE x(a, b) AS (
|          SELECT t.a,
|             t.c
|            FROM t
|         UNION ALL
|          SELECT x_1.a,
|             t.c
|            FROM (x x_1
|              JOIN t ON ((t.a = x_1.b)))
|         ) CYCLE a SET c TO 1 DEFAULT 0 USING p
|  SELECT c
|    FROM x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a) AS (SELECT 1 UNION ALL SELECT a + 1 FROM x) SEARCH DEPTH FIRST BY a SET o CYCLE a SET c USING p SELECT * FROM x
< error
| 42P16 column "o" has pseudo-type record[]
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a, b) AS (SELECT a, c FROM t UNION ALL SELECT x.a, t.c FROM x JOIN t ON t.a = x.b) SEARCH DEPTH FIRST BY a SET o CYCLE a SET c USING p SELECT * FROM x
< error
| 42P16 column "o" has pseudo-type record[]
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH x AS MATERIALIZED (SELECT 1 AS a) SELECT * FROM x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  WITH x AS MATERIALIZED (
|          SELECT 1 AS a
|         )
|  SELECT a
|    FROM x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH x AS NOT MATERIALIZED (SELECT 1 AS a) SELECT * FROM x y
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  WITH x AS NOT MATERIALIZED (
|          SELECT 1 AS a
|         )
|  SELECT a
|    FROM x y;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH x(q) AS (SELECT a FROM t), y AS (SELECT q FROM x) SELECT x.q, y.q AS z FROM x, y
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  WITH x(q) AS (
|          SELECT t.a
|            FROM t
|         ), y AS (
|          SELECT x_1.q
|            FROM x x_1
|         )
|  SELECT x.q,
|     y.q AS z
|    FROM x,
|     y;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE(j, '$."a"' RETURNING int ) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_VALUE(j, '$."a"' RETURNING integer) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE(j, '$."a"' RETURNING int DEFAULT 1 ON EMPTY) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_VALUE(j, '$."a"' RETURNING integer DEFAULT 1 ON EMPTY) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE(j, '$."a"' RETURNING int DEFAULT 1 ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_VALUE(j, '$."a"' RETURNING integer DEFAULT 1 ON ERROR) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE(j, '$."a"' RETURNING int NULL ON EMPTY) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_VALUE(j, '$."a"' RETURNING integer) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE(j, '$."a"' RETURNING int NULL ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_VALUE(j, '$."a"' RETURNING integer) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE(j, '$."a"' RETURNING int ERROR ON EMPTY) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_VALUE(j, '$."a"' RETURNING integer ERROR ON EMPTY) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE(j, '$."a"' RETURNING int ERROR ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_VALUE(j, '$."a"' RETURNING integer ERROR ON ERROR) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE(j, '$."a"' RETURNING int DEFAULT 0 ON EMPTY ERROR ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_VALUE(j, '$."a"' RETURNING integer DEFAULT 0 ON EMPTY ERROR ON ERROR) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE(j, '$."a"' RETURNING int DEFAULT a ON EMPTY) AS v FROM t
< error
| 42804 can only specify a constant, non-aggregate function, or operator expression for DEFAULT
| position: 70
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' EMPTY ARRAY ON EMPTY) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING jsonb WITHOUT WRAPPER KEEP QUOTES EMPTY ARRAY ON EMPTY) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' EMPTY OBJECT ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING jsonb WITHOUT WRAPPER KEEP QUOTES EMPTY OBJECT ON ERROR) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' EMPTY ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING jsonb WITHOUT WRAPPER KEEP QUOTES EMPTY ARRAY ON ERROR) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' WITH WRAPPER) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING jsonb WITH UNCONDITIONAL WRAPPER KEEP QUOTES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' WITH CONDITIONAL WRAPPER) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING jsonb WITH CONDITIONAL WRAPPER KEEP QUOTES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' WITHOUT WRAPPER) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING jsonb WITHOUT WRAPPER KEEP QUOTES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' OMIT QUOTES) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING jsonb WITHOUT WRAPPER OMIT QUOTES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' KEEP QUOTES) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING jsonb WITHOUT WRAPPER KEEP QUOTES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' OMIT QUOTES ON SCALAR STRING) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING jsonb WITHOUT WRAPPER OMIT QUOTES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' DEFAULT '{}' ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING jsonb WITHOUT WRAPPER KEEP QUOTES DEFAULT '{}'::jsonb ON ERROR) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' RETURNING text) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING text WITHOUT WRAPPER KEEP QUOTES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(j, '$."a"' RETURNING text FORMAT JSON) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(j, '$."a"' RETURNING text WITHOUT WRAPPER KEEP QUOTES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_EXISTS(j, '$."a"' TRUE ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_EXISTS(j, '$."a"' TRUE ON ERROR) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_EXISTS(j, '$."a"' FALSE ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_EXISTS(j, '$."a"') AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_EXISTS(j, '$."a"' UNKNOWN ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_EXISTS(j, '$."a"' UNKNOWN ON ERROR) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_EXISTS(j, '$."a"' ERROR ON ERROR) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_EXISTS(j, '$."a"' ERROR ON ERROR) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_EXISTS(j, '$."a"' ) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_EXISTS(j, '$."a"') AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_EXISTS(j, '$."a"?(@ > $"k")' PASSING a AS k) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_EXISTS(j, '$."a"?(@ > $"k")' PASSING a AS k) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE(j, '$."a"' PASSING a AS k, b AS "K2" RETURNING text) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_VALUE(j, '$."a"' PASSING a AS k, b AS "K2" RETURNING text) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(b, '$') AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(b, '$' RETURNING jsonb WITHOUT WRAPPER KEEP QUOTES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_QUERY(b FORMAT JSON, '$') AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_QUERY(b FORMAT JSON, '$' RETURNING jsonb WITHOUT WRAPPER KEEP QUOTES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_VALUE('{}', '$."x"') AS v
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_VALUE('{}'::text, '$."x"' RETURNING text) AS v;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_OBJECT(b: a) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_OBJECT(b : a RETURNING json) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_OBJECT(b VALUE a, 'k' VALUE c NULL ON NULL WITH UNIQUE KEYS RETURNING jsonb) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_OBJECT(b : a, 'k' : c WITH UNIQUE KEYS RETURNING jsonb) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_OBJECT(b: a ABSENT ON NULL) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_OBJECT(b : a ABSENT ON NULL RETURNING json) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAY(a, c) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_ARRAY(a, c RETURNING json) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAY(a, c NULL ON NULL RETURNING jsonb) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_ARRAY(a, c NULL ON NULL RETURNING jsonb) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAY(SELECT a FROM t) AS v
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT JSON_ARRAYAGG(q.a RETURNING json) AS "json_arrayagg"
|            FROM ( SELECT t.a
|                    FROM t) q(a)) AS v;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAY(SELECT a FROM t RETURNING jsonb) AS v
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT JSON_ARRAYAGG(q.a RETURNING jsonb) AS "json_arrayagg"
|            FROM ( SELECT t.a
|                    FROM t) q(a)) AS v;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAY(b FORMAT JSON) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_ARRAY(b FORMAT JSON RETURNING json) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_OBJECTAGG(b: a) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_OBJECTAGG(b : a RETURNING json) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_OBJECTAGG(b: a ABSENT ON NULL WITH UNIQUE RETURNING jsonb) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_OBJECTAGG(b : a ABSENT ON NULL WITH UNIQUE KEYS RETURNING jsonb) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAYAGG(a) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_ARRAYAGG(a RETURNING json) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAYAGG(a ORDER BY a DESC NULL ON NULL RETURNING jsonb) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_ARRAYAGG(a ORDER BY a DESC NULL ON NULL RETURNING jsonb) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAYAGG(a) FILTER (WHERE a > 1) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_ARRAYAGG(a RETURNING json) FILTER (WHERE (a > 1)) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAYAGG(a) OVER (PARTITION BY c) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_ARRAYAGG(a RETURNING json) OVER (PARTITION BY c) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON(b) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON(b) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON(b WITH UNIQUE KEYS) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON(b WITH UNIQUE KEYS) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_SCALAR(a) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_SCALAR(a) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_SERIALIZE(j) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_SERIALIZE(j RETURNING text) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_SERIALIZE(j RETURNING bytea) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT JSON_SERIALIZE(j RETURNING bytea) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b IS JSON, b IS NOT JSON OBJECT, b IS JSON ARRAY WITH UNIQUE KEYS, b IS JSON SCALAR FROM t
< error
| 42701 column "?column?" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (a int PATH '$."a"')) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.a
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 a integer PATH '$."a"'
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (a int)) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.a
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 a integer PATH '$."a"'
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (a int FORMAT JSON PATH '$."a"')) jt
< error
| 0A000 cannot use JSON format with non-string output types
| position: 75
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (b text PATH '$."b"' WITH WRAPPER)) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.b
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 b text FORMAT JSON PATH '$."b"' WITH UNCONDITIONAL WRAPPER KEEP QUOTES
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (b jsonb FORMAT JSON PATH '$' OMIT QUOTES)) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.b
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 b jsonb PATH '$' WITHOUT WRAPPER OMIT QUOTES
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (n FOR ORDINALITY)) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.n
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 n FOR ORDINALITY
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (e bool EXISTS PATH '$."e"')) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.e
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 e boolean EXISTS PATH '$."e"'
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (e int EXISTS PATH '$."e"' TRUE ON ERROR)) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.e
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 e integer EXISTS PATH '$."e"' TRUE ON ERROR
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (a int PATH '$."a"' DEFAULT 1 ON EMPTY)) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.a
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 a integer PATH '$."a"' DEFAULT 1 ON EMPTY
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (a int PATH '$."a"' DEFAULT 1 ON EMPTY ERROR ON ERROR)) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.a
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 a integer PATH '$."a"' DEFAULT 1 ON EMPTY ERROR ON ERROR
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (a int PATH '$."a"' NULL ON ERROR)) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.a
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 a integer PATH '$."a"'
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (a int, NESTED PATH '$."x"[*]' COLUMNS (c int, NESTED '$."z"' AS zz COLUMNS (w text)))) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.a,
|     jt.c,
|     jt.w
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 a integer PATH '$."a"',
|                 NESTED PATH '$."x"[*]' AS json_table_path_1
|                 COLUMNS (
|                     c integer PATH '$."c"',
|                     NESTED PATH '$."z"' AS zz
|                     COLUMNS (
|                         w text PATH '$."w"'
|                     )
|                 )
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (a int, NESTED PATH '$."x"[*]' AS p1 COLUMNS (c int), NESTED PATH '$."y"[*]' COLUMNS (d text PATH '$'))) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.a,
|     jt.c,
|     jt.d
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 a integer PATH '$."a"',
|                 NESTED PATH '$."x"[*]' AS p1
|                 COLUMNS (
|                     c integer PATH '$."c"'
|                 ),
|                 NESTED PATH '$."y"[*]' AS json_table_path_1
|                 COLUMNS (
|                     d text PATH '$'
|                 )
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS ("Mixed" varchar(10))) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt."Mixed"
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 "Mixed" character varying(10) PATH '$."Mixed"'
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.* FROM t, JSON_TABLE(j, '$[*]' COLUMNS (v numeric(5,2) PATH '$."v"')) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.v
|    FROM t,
|     LATERAL JSON_TABLE(
|             t.j, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 v numeric(5,2) PATH '$."v"'
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM JSON_TABLE('[1]'::jsonb, '$[*]' AS root COLUMNS (a int)) AS jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM JSON_TABLE(
|             '[1]'::jsonb, '$[*]' AS root
|             COLUMNS (
|                 a integer PATH '$."a"'
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM JSON_TABLE('[1]', '$[*]?(@ > $"k")' PASSING 1 AS k COLUMNS (a int PATH '$')) jt(z)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT z
|    FROM JSON_TABLE(
|             '[1]'::text, '$[*]?(@ > $"k")' AS json_table_path_0
|             PASSING
|                 1 AS k
|             COLUMNS (
|                 a integer PATH '$'
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM JSON_TABLE('[1]', '$[*]' COLUMNS (a int PATH '$') ERROR ON ERROR) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM JSON_TABLE(
|             '[1]'::text, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 a integer PATH '$'
|             ) ERROR ON ERROR
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM JSON_TABLE('[1]', '$[*]' COLUMNS (a int PATH '$') EMPTY ON ERROR) jt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM JSON_TABLE(
|             '[1]'::text, '$[*]' AS json_table_path_0
|             COLUMNS (
|                 a integer PATH '$'
|             )
|         ) jt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jt.a, t.a AS ta FROM t LEFT JOIN JSON_TABLE(t.j, '$' COLUMNS (a int)) jt ON true
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jt.a,
|     t.a AS ta
|    FROM (t
|      LEFT JOIN LATERAL JSON_TABLE(
|             t.j, '$' AS json_table_path_0
|             COLUMNS (
|                 a integer PATH '$."a"'
|             )
|         ) jt ON (true));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLPARSE(DOCUMENT b) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLPARSE(DOCUMENT b STRIP WHITESPACE) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLPARSE(CONTENT b PRESERVE WHITESPACE) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLPARSE(CONTENT b PRESERVE WHITESPACE) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLPARSE(CONTENT b STRIP WHITESPACE) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLPARSE(CONTENT b STRIP WHITESPACE) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLSERIALIZE(CONTENT x AS text) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLSERIALIZE(CONTENT x AS text NO INDENT) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLSERIALIZE(DOCUMENT x AS varchar(10) INDENT) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (XMLSERIALIZE(DOCUMENT x AS character varying(10) INDENT))::character varying(10) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLSERIALIZE(CONTENT x AS text NO INDENT) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLSERIALIZE(CONTENT x AS text NO INDENT) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLELEMENT(NAME foo, XMLATTRIBUTES(a AS "Aa", b), x) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLELEMENT(NAME foo, XMLATTRIBUTES(a AS "Aa", b AS b), x) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLFOREST(a, b AS q) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLFOREST(a AS a, b AS q) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLROOT(x, VERSION '1.0', STANDALONE YES) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLROOT(x, VERSION '1.0'::text, STANDALONE YES) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLROOT(x, VERSION NO VALUE, STANDALONE NO VALUE) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLROOT(x, VERSION NO VALUE, STANDALONE NO VALUE) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLPI(NAME php, b) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLPI(NAME php, b) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLCONCAT(x, x) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLCONCAT(x, x) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x IS DOCUMENT, x IS NOT DOCUMENT FROM t
< error
| 42701 column "?column?" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM t, XMLTABLE('/r' PASSING x COLUMNS a1 int PATH '@a' DEFAULT 0 NOT NULL, n FOR ORDINALITY, b1 text) xt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a,
|     t.b,
|     t.c,
|     t.d,
|     t.j,
|     t.x,
|     t.ts,
|     t.f,
|     t.arr,
|     xt.a1,
|     xt.n,
|     xt.b1
|    FROM t,
|     LATERAL XMLTABLE(('/r'::text) PASSING (t.x) COLUMNS a1 integer DEFAULT (0) PATH ('@a'::text) NOT NULL, n FOR ORDINALITY, b1 text) xt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLEXISTS('//a' PASSING BY REF x) AS v FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLEXISTS(('//a'::text) PASSING (x)) AS v
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t FOR UPDATE OF t NOWAIT
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|  FOR UPDATE OF t NOWAIT;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.a FROM t, u FOR NO KEY UPDATE OF t SKIP LOCKED FOR SHARE OF u
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM t,
|     u
|  FOR NO KEY UPDATE OF t SKIP LOCKED
|  FOR SHARE OF u;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t UNION SELECT a FROM u ORDER BY 1 LIMIT 2
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM t
| UNION
|  SELECT u.a
|    FROM u
|   ORDER BY 1
|  LIMIT 2;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS (SELECT a FROM t ORDER BY a LIMIT 1) UNION ALL (SELECT a FROM u ORDER BY a DESC LIMIT 1)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
| ( SELECT t.a
|    FROM t
|   ORDER BY t.a
|  LIMIT 1)
| UNION ALL
| ( SELECT u.a
|    FROM u
|   ORDER BY u.a DESC
|  LIMIT 1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t EXCEPT ALL SELECT a FROM u INTERSECT SELECT c FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM t
| EXCEPT ALL (
|          SELECT u.a
|            FROM u
|         INTERSECT
|          SELECT t.c AS a
|            FROM t
| );
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS VALUES (1, 'a'), (2, 'b') ORDER BY 1 DESC LIMIT 1
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  VALUES (1,'a'::text), (2,'b'::text)
|   ORDER BY column1 DESC
|  LIMIT 1;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM (VALUES (1, 'x')) v(a, b)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM ( VALUES (1,'x'::text)) v(a, b);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (t).a, t FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     t.*::t AS t
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.* FROM t x JOIN t USING (a)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a,
|     t.b,
|     t.c,
|     t.d,
|     t.j,
|     t.x,
|     t.ts,
|     t.f,
|     t.arr
|    FROM (t x
|      JOIN t USING (a));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM t NATURAL JOIN u
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a,
|     t.b,
|     t.c,
|     t.d,
|     t.j,
|     t.x,
|     t.ts,
|     t.f,
|     t.arr,
|     u.z
|    FROM (t
|      JOIN u USING (a, b));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM t FULL JOIN u USING (a)
< error
| 42701 column "b" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM t JOIN u USING (a, b) AS ju
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a,
|     t.b,
|     t.c,
|     t.d,
|     t.j,
|     t.x,
|     t.ts,
|     t.f,
|     t.arr,
|     u.z
|    FROM (t
|      JOIN u USING (a, b) AS ju);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ju.a FROM t JOIN u USING (a) AS ju
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM (t
|      JOIN u USING (a) AS ju);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM (t CROSS JOIN u) AS q(a1, b1)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT q.a1,
|     q.b1,
|     q.c,
|     q.d,
|     q.j,
|     q.x,
|     q.ts,
|     q.f,
|     q.arr,
|     q.a,
|     q.b,
|     q.z
|    FROM (t
|      CROSS JOIN u) q(a1, b1, c, d, j, x, ts, f, arr, a, b, z);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM s2.t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     q
|    FROM s2.t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.a, s2t.q FROM t, s2.t s2t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a,
|     s2t.q
|    FROM t,
|     s2.t s2t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT "Col", "select" FROM "Mixed"
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT "Col",
|     "select"
|    FROM "Mixed";
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[1], arr[1:2], arr[:2], arr[2:], (ARRAY[a, c])[1] FROM t
< error
| 42701 column "arr" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IS DISTINCT FROM c, a BETWEEN SYMMETRIC 1 AND c, a NOT BETWEEN 1 AND 2, b LIKE 'x%' ESCAPE '!', b NOT ILIKE 'y', b SIMILAR TO 'z', b ~ 'r' FROM t
< error
| 42701 column "?column?" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IN (1, 2), a NOT IN (SELECT a FROM u), a = ANY (arr), a > ALL (SELECT a FROM u), EXISTS (SELECT 1), ARRAY(SELECT a FROM u) FROM t
< error
| 42701 column "?column?" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) = (1, 2), (a, c) < (1, 2), ROW(a, b) IS NULL, (a, c) IN (SELECT a, z FROM u), ROW(1) FROM t
< error
| 42701 column "?column?" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE WHEN a > 1 THEN 'x' ELSE b END, CASE a WHEN 1 THEN 2 END, COALESCE(a, 0), NULLIF(a, 1), GREATEST(a, c), LEAST(a, 1) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE
|             WHEN (a > 1) THEN 'x'::text
|             ELSE b
|         END AS b,
|         CASE a
|             WHEN 1 THEN 2
|             ELSE NULL::integer
|         END AS "case",
|     COALESCE(a, 0) AS "coalesce",
|     NULLIF(a, 1) AS "nullif",
|     GREATEST(a, c) AS "greatest",
|     LEAST(a, 1) AS "least"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_DATE, CURRENT_TIMESTAMP(3), LOCALTIME, CURRENT_USER, SESSION_USER, CURRENT_SCHEMA, CURRENT_CATALOG
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_DATE AS "current_date",
|     CURRENT_TIMESTAMP(3) AS "current_timestamp",
|     LOCALTIME AS "localtime",
|     CURRENT_USER AS "current_user",
|     SESSION_USER AS "session_user",
|     CURRENT_SCHEMA AS "current_schema",
|     CURRENT_CATALOG AS "current_catalog";
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT EXTRACT(year FROM ts), ts AT TIME ZONE 'UTC', OVERLAY(b PLACING 'x' FROM 1 FOR 2), POSITION('a' IN b), SUBSTRING(b FROM 1 FOR 2), SUBSTRING(b FROM 'x'), TRIM(BOTH 'x' FROM b), TRIM(LEADING FROM b), COLLATION FOR (b), NORMALIZE(b, NFC), b IS NORMALIZED FROM t
< error
| 42701 column "substring" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts::date, a::text, a::bigint, 'x'::varchar(3), '1'::int, 1.5::numeric(5,1), CAST(a AS numeric(5,2)), INTERVAL '1' DAY, INTERVAL '1 day'(3), B'101', X'1F', -1, - a, + a, NULL::int, TRUE, 'a''b', E'a\\b' FROM t
< error
| 42601 syntax error at or near "("
| position: 161
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM generate_series(1, 3) WITH ORDINALITY g(n, o)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT n,
|     o
|    FROM generate_series(1, 3) WITH ORDINALITY g(n, o);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM ROWS FROM (generate_series(1, 2), generate_series(1, 3)) AS r(a, b)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM ROWS FROM(generate_series(1, 2), generate_series(1, 3)) r(a, b);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM json_to_recordset('[]') AS z(a int, b text COLLATE "C")
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b
|    FROM json_to_recordset('[]'::json) z(a integer, b text COLLATE "C");
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.a, l.* FROM t, LATERAL (SELECT u.a AS ua FROM u WHERE u.a = t.a) l
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a,
|     l.ua
|    FROM t,
|     LATERAL ( SELECT u.a AS ua
|            FROM u
|           WHERE (u.a = t.a)) l;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (SELECT max(u.a) FROM u WHERE u.z = t.c) AS m FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT max(u.a) AS max
|            FROM u
|           WHERE (u.z = t.c)) AS m
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b COLLATE "C" || 'x' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((b COLLATE "C") || 'x'::text) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NOT (a > 1 AND (c < 2 OR b IS NULL)), (a > 1) IS NOT TRUE, (a > 1) IS UNKNOWN FROM t
< error
| 42701 column "?column?" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT make_interval(days => a), make_interval(0, 0, 0, a) FROM t
< error
| 42701 column "make_interval" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT concat(VARIADIC ARRAY['a', 'b']), num_nulls(VARIADIC ARRAY[1, NULL])
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT concat(VARIADIC ARRAY['a'::text, 'b'::text]) AS concat,
|     num_nulls(VARIADIC ARRAY[1, NULL::integer]) AS num_nulls;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a OPERATOR(pg_catalog.+) c FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a + c) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT unnest(arr) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT unnest(arr) AS unnest
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT u.b, count(*) FROM u GROUP BY u.a
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT b,
|     count(*) AS count
|    FROM u
|   GROUP BY a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS "Upper", b AS "group" FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS "Upper",
|     b AS "group"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 1 WHERE false
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 1 AS "?column?"
|   WHERE false;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT a, b FROM t ORDER BY b
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT a,
|     b
|    FROM t
|   ORDER BY b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT pg_typeof(a), a::regclass, 't'::regclass, nextval('sq') FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT pg_typeof(a) AS pg_typeof,
|     (a)::regclass AS a,
|     't'::regclass AS regclass,
|     nextval('sq'::regclass) AS nextval
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT EXTRACT(year FROM ts) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT EXTRACT(year FROM ts) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts AT TIME ZONE 'UTC' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ts AT TIME ZONE 'UTC'::text) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT OVERLAY(b PLACING 'x' FROM 1 FOR 2) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT OVERLAY(b PLACING 'x'::text FROM 1 FOR 2) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT POSITION('a' IN b) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT POSITION(('a'::text) IN (b)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT SUBSTRING(b FROM 1 FOR 2) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT SUBSTRING(b FROM 1 FOR 2) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT SUBSTRING(b FROM 'x') AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT "substring"(b, 'x'::text) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT SUBSTRING(b SIMILAR 'x' ESCAPE '#') AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT SUBSTRING(b SIMILAR 'x'::text ESCAPE '#'::text) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT TRIM(BOTH 'x' FROM b) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT TRIM(BOTH 'x'::text FROM b) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT TRIM(LEADING FROM b) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT TRIM(LEADING FROM b) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT TRIM(b) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT TRIM(BOTH FROM b) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT COLLATION FOR (b) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT COLLATION FOR (b) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NORMALIZE(b, NFC) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NORMALIZE(b, NFC) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NORMALIZE(b) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NORMALIZE(b) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b IS NORMALIZED AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b IS NORMALIZED) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b IS NFD NORMALIZED AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b IS NFD NORMALIZED) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (ts, ts) OVERLAPS (ts, ts) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((ts, ts) OVERLAPS (ts, ts)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts::date AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ts)::date AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a::text AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a)::text AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a::bigint AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a)::bigint AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'x'::varchar(3) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'x'::character varying(3) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '1'::int AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 1 AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CAST(a AS numeric(5,2)) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a)::numeric(5,2) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT INTERVAL '1 day'(3) AS r FROM t
< error
| 42601 syntax error at or near "("
| position: 42
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT B'101' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '101'::"bit" AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT X'1F' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '00011111'::"bit" AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT -1 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '-1'::integer AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT - a AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (- a) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT + a AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (+ a) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NULL::int AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NULL::integer AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT TRUE AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT true AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'a''b' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'a''b'::text AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT E'a\\b' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'a\b'::text AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 's'::char(3) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 's'::character(3) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b::char(3) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b)::character(3) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b::bpchar AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b)::bpchar AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IS DISTINCT FROM c AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a IS DISTINCT FROM c) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IS NOT DISTINCT FROM c AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NOT (a IS DISTINCT FROM c)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a BETWEEN SYMMETRIC 1 AND c AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (((a >= 1) AND (a <= c)) OR ((a >= c) AND (a <= 1))) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a NOT BETWEEN 1 AND 2 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a < 1) OR (a > 2)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b LIKE 'x%' ESCAPE '!' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b ~~ like_escape('x%'::text, '!'::text)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b NOT ILIKE 'y' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b !~~* 'y'::text) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b SIMILAR TO 'z' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b ~ similar_to_escape('z'::text)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b ~ 'r' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b ~ 'r'::text) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IN (1, 2) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a = ANY (ARRAY[1, 2])) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a NOT IN (1, 2) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a <> ALL (ARRAY[1, 2])) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IN (1) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a = 1) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a NOT IN (SELECT a FROM u) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NOT (a IN ( SELECT u.a
|            FROM u))) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a = ANY (arr) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a = ANY (arr)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a > ALL (SELECT a FROM u) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a > ALL ( SELECT u.a
|            FROM u)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a = ANY (ARRAY[1, 2]) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a = ANY (ARRAY[1, 2])) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT EXISTS (SELECT 1) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (EXISTS ( SELECT 1)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY(SELECT a FROM u) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY( SELECT u.a
|            FROM u) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) = (1, 2) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a = 1) AND (c = 2)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) < (1, 2) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ROW(a, c) < ROW(1, 2)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) IS NULL AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ROW(a, c) IS NULL) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ROW(a, b) IS NOT NULL AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ROW(a, b) IS NOT NULL) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) IN (SELECT a, z FROM u) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a, c) IN ( SELECT u.a,
|             u.z
|            FROM u)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) IN ((1, 2), (3, 4)) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (((a = 1) AND (c = 2)) OR ((a = 3) AND (c = 4))) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE WHEN a > 1 THEN 'x' ELSE b END AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE
|             WHEN (a > 1) THEN 'x'::text
|             ELSE b
|         END AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE a WHEN 1 THEN 2 END AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE a
|             WHEN 1 THEN 2
|             ELSE NULL::integer
|         END AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE WHEN a > 1 THEN 1 ELSE 2.5 END AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE
|             WHEN (a > 1) THEN (1)::numeric
|             ELSE 2.5
|         END AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE WHEN true THEN 'a' ELSE 'b'::text END AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE
|             WHEN true THEN 'a'::text
|             ELSE 'b'::text
|         END AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT COALESCE(a, 0) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT COALESCE(a, 0) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT COALESCE(a, d) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT COALESCE((a)::numeric, d) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NULLIF(a, 1) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NULLIF(a, 1) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NULLIF(a, d) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NULLIF((a)::numeric, d) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT GREATEST(a, c) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT GREATEST(a, c) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT LEAST(a, d) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT LEAST((a)::numeric, d) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_DATE AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_DATE AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_TIMESTAMP(3) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_TIMESTAMP(3) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_TIMESTAMP AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_TIMESTAMP AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT LOCALTIME AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT LOCALTIME AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT LOCALTIMESTAMP(2) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT LOCALTIMESTAMP(2) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_USER AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_USER AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_ROLE AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_ROLE AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT USER AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT USER AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT SESSION_USER AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT SESSION_USER AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_SCHEMA AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_SCHEMA AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_CATALOG AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_CATALOG AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[1] AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[1] AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[1:2] AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[1:2] AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[:2] AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[:2] AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[2:] AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[2:] AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[:] AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[:] AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (ARRAY[a, c])[1] AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ARRAY[a, c])[1] AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY[a, d] AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY[(a)::numeric, d] AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY[[1, 2], [3, 4]] AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY[ARRAY[1, 2], ARRAY[3, 4]] AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY[]::int[] AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY[]::integer[] AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '{1,2}'::int[] AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '{1,2}'::integer[] AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b COLLATE "C" AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b COLLATE "C") AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b COLLATE "C" || 'x' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((b COLLATE "C") || 'x'::text) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a OPERATOR(pg_catalog.+) c AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a + c) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NOT (a > 1 AND (c < 2 OR b IS NULL)) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NOT ((a > 1) AND ((c < 2) OR (b IS NULL)))) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a > 1) IS NOT TRUE AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a > 1) IS NOT TRUE) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a > 1) IS UNKNOWN AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a > 1) IS UNKNOWN) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NOT a > 1 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NOT (a > 1)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT make_interval(days => a) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT make_interval(days => a) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT make_interval(0, 0, 0, a) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT make_interval(0, 0, 0, a) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT concat(VARIADIC ARRAY['a', 'b']) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT concat(VARIADIC ARRAY['a'::text, 'b'::text]) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT num_nulls(1, NULL) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT num_nulls(1, NULL::unknown) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT format('%s', a) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT format('%s'::text, a) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a::regclass AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a)::regclass AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 't'::regclass AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 't'::regclass AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT nextval('sq') AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT nextval('sq'::regclass) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT nextval('sq'::regclass) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT nextval('sq'::regclass) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (t).a AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.*::text AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (t.*)::text AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts + '1 day' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ts + '1 day'::interval) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT date_trunc('day', ts) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT date_trunc('day'::text, ts) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j -> 'a' ->> 'b' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((j -> 'a'::text) ->> 'b'::text) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j #>> '{a,b}' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (j #>> '{a,b}'::text[]) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j ? 'a' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (j ? 'a'::text) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT f ^ 2 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (f ^ (2)::double precision) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a / 2.0 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a)::numeric / 2.0) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a % 2 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a % 2) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT @ a AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (@ a) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a !~~ 'x' AS r FROM t
< error
| 42883 operator does not exist: integer !~~ unknown
| position: 28
| hint: No operator matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a + c * 2 - 1 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a + (c * 2)) - 1) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a + c) * 2 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a + c) * 2) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a - (c - 1) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a - (c - 1)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a = c = true AS r FROM t
< error
| 42601 syntax error at or near "="
| position: 32
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b || a AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b || a) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT lower(b) = 'x' AND upper(b) = 'Y' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((lower(b) = 'x'::text) AND (upper(b) = 'Y'::text)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT generate_series(1, a) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT generate_series(1, a) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT random() AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT random() AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '1'::"char" AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '1'::"char" AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts::timestamp(3) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ts)::timestamp(3) without time zone AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 1 = 1 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (1 = 1) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 1::smallint AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (1)::smallint AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 10000000000 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '10000000000'::bigint AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 1.10 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 1.10 AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'x' 'y' AS r FROM t
< error
| 42601 syntax error at or near "'y'"
| position: 30
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT $$d$$ AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'd'::text AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT U&'\0041' AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'A'::text AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT EXTRACT(year FROM ts) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT EXTRACT(year FROM ts) AS "extract"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts AT TIME ZONE 'UTC' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ts AT TIME ZONE 'UTC'::text) AS timezone
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT OVERLAY(b PLACING 'x' FROM 1 FOR 2) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT OVERLAY(b PLACING 'x'::text FROM 1 FOR 2) AS "overlay"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT POSITION('a' IN b) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT POSITION(('a'::text) IN (b)) AS "position"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT SUBSTRING(b FROM 1 FOR 2) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT SUBSTRING(b FROM 1 FOR 2) AS "substring"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT SUBSTRING(b FROM 'x') FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT "substring"(b, 'x'::text) AS "substring"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT SUBSTRING(b SIMILAR 'x' ESCAPE '#') FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT SUBSTRING(b SIMILAR 'x'::text ESCAPE '#'::text) AS "substring"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT TRIM(BOTH 'x' FROM b) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT TRIM(BOTH 'x'::text FROM b) AS btrim
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT TRIM(LEADING FROM b) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT TRIM(LEADING FROM b) AS ltrim
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT TRIM(b) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT TRIM(BOTH FROM b) AS btrim
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT COLLATION FOR (b) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT COLLATION FOR (b) AS pg_collation_for
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NORMALIZE(b, NFC) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NORMALIZE(b, NFC) AS "normalize"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NORMALIZE(b) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NORMALIZE(b) AS "normalize"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b IS NORMALIZED FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b IS NORMALIZED) AS is_normalized
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b IS NFD NORMALIZED FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b IS NFD NORMALIZED) AS is_normalized
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (ts, ts) OVERLAPS (ts, ts) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((ts, ts) OVERLAPS (ts, ts)) AS "overlaps"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts::date FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ts)::date AS ts
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a::text FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a)::text AS a
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a::bigint FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a)::bigint AS a
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'x'::varchar(3) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'x'::character varying(3) AS "varchar"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '1'::int FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 1 AS int4
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CAST(a AS numeric(5,2)) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a)::numeric(5,2) AS a
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT INTERVAL '1 day'(3) FROM t
< error
| 42601 syntax error at or near "("
| position: 42
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT B'101' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '101'::"bit" AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT X'1F' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '00011111'::"bit" AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT -1 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '-1'::integer AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT - a FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (- a) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT + a FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (+ a) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NULL::int FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NULL::integer AS int4
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT TRUE FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT true AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'a''b' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'a''b'::text AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT E'a\\b' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'a\b'::text AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 's'::char(3) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 's'::character(3) AS bpchar
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b::char(3) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b)::character(3) AS b
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b::bpchar FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b)::bpchar AS b
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IS DISTINCT FROM c FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a IS DISTINCT FROM c) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IS NOT DISTINCT FROM c FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NOT (a IS DISTINCT FROM c)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a BETWEEN SYMMETRIC 1 AND c FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (((a >= 1) AND (a <= c)) OR ((a >= c) AND (a <= 1))) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a NOT BETWEEN 1 AND 2 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a < 1) OR (a > 2)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b LIKE 'x%' ESCAPE '!' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b ~~ like_escape('x%'::text, '!'::text)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b NOT ILIKE 'y' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b !~~* 'y'::text) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b SIMILAR TO 'z' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b ~ similar_to_escape('z'::text)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b ~ 'r' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b ~ 'r'::text) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IN (1, 2) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a = ANY (ARRAY[1, 2])) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a NOT IN (1, 2) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a <> ALL (ARRAY[1, 2])) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IN (1) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a = 1) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a NOT IN (SELECT a FROM u) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NOT (a IN ( SELECT u.a
|            FROM u))) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a = ANY (arr) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a = ANY (arr)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a > ALL (SELECT a FROM u) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a > ALL ( SELECT u.a
|            FROM u)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a = ANY (ARRAY[1, 2]) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a = ANY (ARRAY[1, 2])) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT EXISTS (SELECT 1) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (EXISTS ( SELECT 1)) AS "exists"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY(SELECT a FROM u) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY( SELECT u.a
|            FROM u) AS "array"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) = (1, 2) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a = 1) AND (c = 2)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) < (1, 2) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ROW(a, c) < ROW(1, 2)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) IS NULL FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ROW(a, c) IS NULL) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ROW(a, b) IS NOT NULL FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ROW(a, b) IS NOT NULL) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) IN (SELECT a, z FROM u) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a, c) IN ( SELECT u.a,
|             u.z
|            FROM u)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) IN ((1, 2), (3, 4)) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (((a = 1) AND (c = 2)) OR ((a = 3) AND (c = 4))) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE WHEN a > 1 THEN 'x' ELSE b END FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE
|             WHEN (a > 1) THEN 'x'::text
|             ELSE b
|         END AS b
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE a WHEN 1 THEN 2 END FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE a
|             WHEN 1 THEN 2
|             ELSE NULL::integer
|         END AS "case"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE WHEN a > 1 THEN 1 ELSE 2.5 END FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE
|             WHEN (a > 1) THEN (1)::numeric
|             ELSE 2.5
|         END AS "case"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE WHEN true THEN 'a' ELSE 'b'::text END FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE
|             WHEN true THEN 'a'::text
|             ELSE 'b'::text
|         END AS "case"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT COALESCE(a, 0) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT COALESCE(a, 0) AS "coalesce"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT COALESCE(a, d) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT COALESCE((a)::numeric, d) AS "coalesce"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NULLIF(a, 1) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NULLIF(a, 1) AS "nullif"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NULLIF(a, d) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NULLIF((a)::numeric, d) AS "nullif"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT GREATEST(a, c) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT GREATEST(a, c) AS "greatest"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT LEAST(a, d) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT LEAST((a)::numeric, d) AS "least"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_DATE FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_DATE AS "current_date"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_TIMESTAMP(3) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_TIMESTAMP(3) AS "current_timestamp"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_TIMESTAMP FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_TIMESTAMP AS "current_timestamp"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT LOCALTIME FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT LOCALTIME AS "localtime"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT LOCALTIMESTAMP(2) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT LOCALTIMESTAMP(2) AS "localtimestamp"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_USER FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_USER AS "current_user"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_ROLE FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_ROLE AS "current_role"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT USER FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT USER AS "user"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT SESSION_USER FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT SESSION_USER AS "session_user"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_SCHEMA FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_SCHEMA AS "current_schema"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CURRENT_CATALOG FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT CURRENT_CATALOG AS "current_catalog"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[1] FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[1] AS arr
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[1:2] FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[1:2] AS arr
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[:2] FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[:2] AS arr
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[2:] FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[2:] AS arr
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[:] FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[:] AS arr
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (ARRAY[a, c])[1] FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ARRAY[a, c])[1] AS "array"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY[a, d] FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY[(a)::numeric, d] AS "array"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY[[1, 2], [3, 4]] FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY[ARRAY[1, 2], ARRAY[3, 4]] AS "array"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY[]::int[] FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY[]::integer[] AS "array"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '{1,2}'::int[] FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '{1,2}'::integer[] AS int4
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b COLLATE "C" FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b COLLATE "C") AS b
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NOT (a > 1 AND (c < 2 OR b IS NULL)) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NOT ((a > 1) AND ((c < 2) OR (b IS NULL)))) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a > 1) IS NOT TRUE FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a > 1) IS NOT TRUE) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a > 1) IS UNKNOWN FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a > 1) IS UNKNOWN) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NOT a > 1 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NOT (a > 1)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT make_interval(days => a) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT make_interval(days => a) AS make_interval
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT make_interval(0, 0, 0, a) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT make_interval(0, 0, 0, a) AS make_interval
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT concat(VARIADIC ARRAY['a', 'b']) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT concat(VARIADIC ARRAY['a'::text, 'b'::text]) AS concat
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT num_nulls(1, NULL) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT num_nulls(1, NULL::unknown) AS num_nulls
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT format('%s', a) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT format('%s'::text, a) AS format
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a::regclass FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a)::regclass AS a
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 't'::regclass FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 't'::regclass AS regclass
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT nextval('sq') FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT nextval('sq'::regclass) AS nextval
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT nextval('sq'::regclass) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT nextval('sq'::regclass) AS nextval
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (t).a FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.*::text FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (t.*)::text AS t
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts + '1 day' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ts + '1 day'::interval) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT date_trunc('day', ts) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT date_trunc('day'::text, ts) AS date_trunc
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j -> 'a' ->> 'b' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((j -> 'a'::text) ->> 'b'::text) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j #>> '{a,b}' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (j #>> '{a,b}'::text[]) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j ? 'a' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (j ? 'a'::text) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT f ^ 2 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (f ^ (2)::double precision) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a / 2.0 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a)::numeric / 2.0) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a % 2 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a % 2) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT @ a FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (@ a) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a !~~ 'x' FROM t
< error
| 42883 operator does not exist: integer !~~ unknown
| position: 28
| hint: No operator matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a + c * 2 - 1 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a + (c * 2)) - 1) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a + c) * 2 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a + c) * 2) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a - (c - 1) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a - (c - 1)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a = c = true FROM t
< error
| 42601 syntax error at or near "="
| position: 32
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b || a FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (b || a) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT lower(b) = 'x' AND upper(b) = 'Y' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((lower(b) = 'x'::text) AND (upper(b) = 'Y'::text)) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT generate_series(1, a) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT generate_series(1, a) AS generate_series
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT random() FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT random() AS random
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '1'::"char" FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '1'::"char" AS "char"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts::timestamp(3) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ts)::timestamp(3) without time zone AS ts
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 1 = 1 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (1 = 1) AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 1::smallint FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (1)::smallint AS int2
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 10000000000 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '10000000000'::bigint AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 1.10 FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 1.10 AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'x' 'y' FROM t
< error
| 42601 syntax error at or near "'y'"
| position: 30
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT $$d$$ FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'd'::text AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT U&'\0041' FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'A'::text AS "?column?"
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT upper(b) AS b FROM t GROUP BY b
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT upper(b) AS b
|    FROM t
|   GROUP BY b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS z, c AS a FROM t GROUP BY a, z
< error
| 42803 column "t.c" must appear in the GROUP BY clause or be used in an aggregate function
| position: 34
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a + 1 AS x FROM t GROUP BY x
< error
| 42883 could not identify an equality operator for type xml
| position: 53
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a + 1 AS a FROM t ORDER BY a
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a + 1) AS a
|    FROM t
|   ORDER BY (a + 1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b, 1 AS x FROM t ORDER BY x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT b,
|     1 AS x
|    FROM t
|   ORDER BY 1::integer;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b, 2 AS x FROM t ORDER BY x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT b,
|     2 AS x
|    FROM t
|   ORDER BY 2::integer;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b, 'k' AS x FROM t ORDER BY x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT b,
|     'k'::text AS x
|    FROM t
|   ORDER BY 'k'::text;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b, 1 AS x FROM t GROUP BY x, b
< error
| 42883 could not identify an equality operator for type xml
| position: 52
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b, 2 AS x FROM t GROUP BY 1, 2
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT b,
|     2 AS x
|    FROM t
|   GROUP BY b, 2::integer;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT rank() OVER (ORDER BY 1) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT rank() OVER (ORDER BY 1::integer) AS rank
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS b, rank() OVER (ORDER BY b) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS b,
|     rank() OVER (ORDER BY t.b) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT rank() OVER (PARTITION BY a + 1 ORDER BY lower(b) DESC NULLS LAST) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT rank() OVER (PARTITION BY (a + 1) ORDER BY (lower(b)) DESC NULLS LAST) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT rank() OVER w AS r FROM t WINDOW w AS (ORDER BY a), v AS (PARTITION BY c)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT rank() OVER w AS r
|    FROM t
|   WINDOW w AS (ORDER BY a), v AS (PARTITION BY c);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (w ROWS 1 PRECEDING) AS r FROM t WINDOW w AS (PARTITION BY c ORDER BY a)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (w ROWS 1 PRECEDING) AS r
|    FROM t
|   WINDOW w AS (PARTITION BY c ORDER BY a);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (w RANGE CURRENT ROW) AS r FROM t WINDOW w AS (ORDER BY a ROWS 1 PRECEDING)
< error
| 42P20 cannot copy window "w" because it has a frame clause
| position: 38
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (w PARTITION BY c) AS r FROM t WINDOW w AS (ORDER BY a)
< error
| 42P20 cannot override PARTITION BY clause of window "w"
| position: 38
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (w ORDER BY c) AS r FROM t WINDOW w AS (ORDER BY a)
< error
| 42P20 cannot override ORDER BY clause of window "w"
| position: 38
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (PARTITION BY c), avg(a) OVER (PARTITION BY c), max(a) OVER (PARTITION BY b) FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (PARTITION BY c) AS sum,
|     avg(a) OVER (PARTITION BY c) AS avg,
|     max(a) OVER (PARTITION BY b) AS max
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (ORDER BY ts RANGE BETWEEN '1 day' PRECEDING AND CURRENT ROW) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (ORDER BY ts RANGE BETWEEN '1 day'::interval PRECEDING AND CURRENT ROW) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (ORDER BY d RANGE BETWEEN 1.5 PRECEDING AND 2 FOLLOWING) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (ORDER BY d RANGE BETWEEN 1.5 PRECEDING AND 2 FOLLOWING) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (ORDER BY a ROWS a PRECEDING) AS r FROM t
< error
| 42P10 argument of ROWS must not contain variables
| position: 55
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (ORDER BY a ROWS 'x' PRECEDING) AS r FROM t
< error
| 22P02 invalid input syntax for type bigint: "x"
| position: 55
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) OVER (ORDER BY a ROWS (1 + 1) PRECEDING) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) OVER (ORDER BY a ROWS (1 + 1) PRECEDING) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY rank() OVER (ORDER BY c)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   ORDER BY (rank() OVER (ORDER BY c));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(sum(a)) OVER (ORDER BY c) AS r FROM t GROUP BY c
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(sum(a)) OVER (ORDER BY c) AS r
|    FROM t
|   GROUP BY c;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH x AS (SELECT 1 AS a) SELECT a FROM x UNION SELECT a FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  WITH x AS (
|          SELECT 1 AS a
|         )
|  SELECT x.a
|    FROM x
| UNION
|  SELECT t.a
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH x AS (SELECT 1 AS a) SELECT a FROM x UNION ALL SELECT a FROM t ORDER BY a DESC LIMIT 3 OFFSET 1
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  WITH x AS (
|          SELECT 1 AS a
|         )
|  SELECT x.a
|    FROM x
| UNION ALL
|  SELECT t.a
|    FROM t
|   ORDER BY 1 DESC
|  OFFSET 1
|  LIMIT 3;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH x AS (SELECT a FROM t UNION SELECT a FROM u ORDER BY 1) SELECT * FROM x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  WITH x AS (
|          SELECT t.a
|            FROM t
|         UNION
|          SELECT u.a
|            FROM u
|   ORDER BY 1
|         )
|  SELECT a
|    FROM x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS (WITH x AS (SELECT 1 AS a) SELECT a FROM x) UNION SELECT a FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
| ( WITH x AS (
|          SELECT 1 AS a
|         )
|  SELECT x.a
|    FROM x)
| UNION
|  SELECT t.a
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t UNION (SELECT a FROM u UNION ALL SELECT c FROM t)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM t
| UNION (
|          SELECT u.a
|            FROM u
|         UNION ALL
|          SELECT t.c AS a
|            FROM t
| );
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS (SELECT a FROM t UNION SELECT a FROM u LIMIT 1) UNION ALL SELECT c FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
| ( SELECT t.a
|    FROM t
| UNION
|  SELECT u.a
|    FROM u
|  LIMIT 1)
| UNION ALL
|  SELECT t.c AS a
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS (SELECT a FROM t UNION ALL SELECT a FROM u) EXCEPT SELECT c FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
| (
|          SELECT t.a
|            FROM t
|         UNION ALL
|          SELECT u.a
|            FROM u
| ) EXCEPT
|  SELECT t.c AS a
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t UNION SELECT a FROM u UNION SELECT c FROM t ORDER BY a
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM t
| UNION
|  SELECT u.a
|    FROM u
| UNION
|  SELECT t.c AS a
|    FROM t
|   ORDER BY 1;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, b FROM t UNION SELECT a, b FROM u ORDER BY b, 1 DESC
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a,
|     t.b
|    FROM t
| UNION
|  SELECT u.a,
|     u.b
|    FROM u
|   ORDER BY 2, 1 DESC;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t UNION SELECT a FROM u ORDER BY a + 1
< error
| 0A000 invalid UNION/INTERSECT/EXCEPT ORDER BY clause
| position: 66
| detail: Only result column names can be used, not expressions or functions.
| hint: Add the expression/function to every SELECT, or move the UNION into a FROM clause.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t UNION SELECT a FROM u ORDER BY t.a
< error
| 42P01 missing FROM-clause entry for table "t"
| position: 66
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t UNION SELECT a FROM u ORDER BY z
< error
| 42703 column "z" does not exist
| position: 66
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t UNION SELECT a FROM u ORDER BY 3
< error
| 42P10 ORDER BY position 3 is not in select list
| position: 66
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t UNION SELECT a FROM u FETCH FIRST 2 ROWS ONLY
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM t
| UNION
|  SELECT u.a
|    FROM u
|  LIMIT 2;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t UNION SELECT a FROM u ORDER BY 1 FETCH FIRST 2 ROWS WITH TIES
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM t
| UNION
|  SELECT u.a
|    FROM u
|   ORDER BY 1
|  FETCH FIRST (2) ROWS WITH TIES;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 1 AS x UNION SELECT 2.5 ORDER BY x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 1 AS x
| UNION
|  SELECT 2.5 AS x
|   ORDER BY 1;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'a' AS x UNION SELECT 'b' ORDER BY 1
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'a'::text AS x
| UNION
|  SELECT 'b'::text AS x
|   ORDER BY 1;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NULL AS x UNION SELECT 1
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT NULL::integer AS x
| UNION
|  SELECT 1 AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'a' AS x UNION SELECT b FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'a'::text AS x
| UNION
|  SELECT t.b AS x
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM (SELECT a FROM t UNION SELECT a FROM u ORDER BY 1 LIMIT 1) s
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM ( SELECT t.a
|            FROM t
|         UNION
|          SELECT u.a
|            FROM u
|   ORDER BY 1
|  LIMIT 1) s;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM (SELECT 'x' AS k, NULL AS n) s
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT k,
|     n
|    FROM ( SELECT 'x'::text AS k,
|             NULL::text AS n) s;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (SELECT 'x') AS r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT 'x'::text) AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (SELECT a FROM u ORDER BY z DESC LIMIT 1) AS r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT u.a
|            FROM u
|           ORDER BY u.z DESC
|          LIMIT 1) AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t WHERE a IN (SELECT a FROM u UNION SELECT c FROM t ORDER BY 1 LIMIT 5)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   WHERE (a IN ( SELECT u.a
|            FROM u
|         UNION
|          SELECT t_1.c
|            FROM t t_1
|   ORDER BY 1
|  LIMIT 5));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, count(*) FROM t GROUP BY (a)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     count(*) AS count
|    FROM t
|   GROUP BY a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, c FROM t GROUP BY (a, c)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     c
|    FROM t
|   GROUP BY a, c;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, c FROM t GROUP BY ROLLUP (a, (c, b))
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     c
|    FROM t
|   GROUP BY ROLLUP(a, (c, b));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, c FROM t GROUP BY a, GROUPING SETS ((a, c), ())
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     c
|    FROM t
|   GROUP BY a, GROUPING SETS ((a, c), ());
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, c FROM t GROUP BY GROUPING SETS (GROUPING SETS (a, c), CUBE (a, c))
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     c
|    FROM t
|   GROUP BY GROUPING SETS ((a), (c), CUBE(a, c));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a, c FROM t GROUP BY GROUPING SETS ((a), (a, c)), ROLLUP (b)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     c
|    FROM t
|   GROUP BY GROUPING SETS ((a), (a, c)), ROLLUP(b);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a + 1 AS x FROM t GROUP BY CUBE (a + 1)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a + 1) AS x
|    FROM t
|   GROUP BY CUBE((a + 1));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT lower(b) AS x, GROUPING(lower(b)) AS g FROM t GROUP BY ROLLUP (lower(b))
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT lower(b) AS x,
|     GROUPING(lower(b)) AS g
|    FROM t
|   GROUP BY ROLLUP((lower(b)));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT count(*) FILTER (WHERE a > 1) AS r FROM t GROUP BY GROUPING SETS (())
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT count(*) FILTER (WHERE (a > 1)) AS r
|    FROM t
|   GROUP BY GROUPING SETS (());
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT ON (c, a) a, c FROM t ORDER BY c, a DESC, b
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT ON (c, a) a,
|     c
|    FROM t
|   ORDER BY c, a DESC, b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT ON (1) a, c FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT ON (a) a,
|     c
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT a FROM t ORDER BY a DESC LIMIT 1
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT a
|    FROM t
|   ORDER BY a DESC
|  LIMIT 1;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT a + 1 AS x FROM t ORDER BY a + 1
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT (a + 1) AS x
|    FROM t
|   ORDER BY (a + 1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY 2
< error
| 42P10 ORDER BY position 2 is not in select list
| position: 44
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY 'x'
< error
| 42601 non-integer constant in ORDER BY
| position: 44
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY NULL
< error
| 42601 non-integer constant in ORDER BY
| position: 44
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS x, c AS x FROM (SELECT a, c FROM t) s ORDER BY x
< error
| 42702 ORDER BY "x" is ambiguous
| position: 78
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t GROUP BY 5
< error
| 42P10 GROUP BY position 5 is not in select list
| position: 44
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j FROM t ORDER BY j
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT j
|    FROM t
|   ORDER BY j;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x FROM t ORDER BY x
< error
| 42883 could not identify an ordering operator for type xml
| position: 44
| hint: Use an explicit ordering operator or modify the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x FROM t GROUP BY x
< error
| 42883 could not identify an equality operator for type xml
| position: 44
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a USING +
< error
| 42809 operator + is not a valid ordering operator
| position: 52
| hint: Ordering operators must be "<" or ">" members of btree operator families.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY a USING =
< error
| 42809 operator = is not a valid ordering operator
| position: 52
| hint: Ordering operators must be "<" or ">" members of btree operator families.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY b USING <<<
< error
| 42883 operator does not exist: text <<< text
| position: 52
| hint: No operator matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t LIMIT 1 + 1
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|  LIMIT (1 + 1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t LIMIT (SELECT 1)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|  LIMIT ( SELECT 1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t LIMIT '3'
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|  LIMIT '3'::bigint;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t LIMIT 1.5
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|  LIMIT 1.5;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t LIMIT a
< error
| 42P10 argument of LIMIT must not contain variables
| position: 41
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t FETCH FIRST 1 ROW WITH TIES
< error
| 42601 WITH TIES cannot be specified without ORDER BY clause
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM t, unnest(arr) e
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a,
|     t.b,
|     t.c,
|     t.d,
|     t.j,
|     t.x,
|     t.ts,
|     t.f,
|     t.arr,
|     e.e
|    FROM t,
|     LATERAL unnest(t.arr) e(e);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM t, LATERAL unnest(arr) e
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a,
|     t.b,
|     t.c,
|     t.d,
|     t.j,
|     t.x,
|     t.ts,
|     t.f,
|     t.arr,
|     e.e
|    FROM t,
|     LATERAL unnest(t.arr) e(e);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM unnest(ARRAY[1, 2], ARRAY['a', 'b']) AS z(p, q)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT p,
|     q
|    FROM UNNEST(ARRAY[1, 2], ARRAY['a'::text, 'b'::text]) z(p, q);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM t LEFT JOIN u USING (a) WHERE u.b IS NULL
< error
| 42701 column "b" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM t RIGHT JOIN u ON t.a = u.a AND t.c > 1
< error
| 42701 column "a" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x1.a FROM t x1 JOIN t x2 ON x1.a = x2.a JOIN u ON u.a = x2.c
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT x1.a
|    FROM ((t x1
|      JOIN t x2 ON ((x1.a = x2.a)))
|      JOIN u ON ((u.a = x2.c)));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x1.a FROM t x1 JOIN (t x2 JOIN u ON u.a = x2.c) ON x1.a = x2.a
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT x1.a
|    FROM (t x1
|      JOIN (t x2
|      JOIN u ON ((u.a = x2.c))) ON ((x1.a = x2.a)));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM ((SELECT a FROM t)) s
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM ( SELECT t.a
|            FROM t) s;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT q.* FROM (SELECT a, c FROM t) q(x, y)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT x,
|     y
|    FROM ( SELECT t.a,
|             t.c
|            FROM t) q(x, y);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.a FROM t t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM ONLY t UNION SELECT a FROM ONLY u
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM ONLY t
| UNION
|  SELECT u.a
|    FROM ONLY u;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (SELECT max(a) FROM ONLY t x WHERE x.c = t.c) AS m FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT max(x.a) AS max
|            FROM ONLY t x
|           WHERE (x.c = t.c)) AS m
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT rank(1) WITHIN GROUP (ORDER BY a DESC) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT rank(1) WITHIN GROUP (ORDER BY a DESC) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT count(DISTINCT a) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT count(DISTINCT a) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT array_agg(a ORDER BY c DESC, a) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT array_agg(a ORDER BY c DESC, a) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT string_agg(b, ',') AS r FROM t HAVING count(*) > 1
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT string_agg(b, ','::text) AS r
|    FROM t
|  HAVING (count(*) > 1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT sum(a) AS r FROM t HAVING sum(a) > 1
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT sum(a) AS r
|    FROM t
|  HAVING (sum(a) > 1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE WHEN count(*) > 1 THEN max(b) END AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE
|             WHEN (count(*) > 1) THEN max(b)
|             ELSE NULL::text
|         END AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS VALUES (1), (2) UNION SELECT a FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  VALUES (1), (2)
| UNION
|  SELECT t.a AS column1
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS TABLE t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b,
|     c,
|     d,
|     j,
|     x,
|     ts,
|     f,
|     arr
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS TABLE ONLY t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b,
|     c,
|     d,
|     j,
|     x,
|     ts,
|     f,
|     arr
|    FROM ONLY t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM (TABLE u) s
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a,
|     b,
|     z
|    FROM ( SELECT u.a,
|             u.b,
|             u.z
|            FROM u) s;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t WHERE ctid = '(0,1)'
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   WHERE (ctid = '(0,1)'::tid);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT tableoid::regclass AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (tableoid)::regclass AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS b FROM t ORDER BY t.b
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS b
|    FROM t
|   ORDER BY t.b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a AS b, b AS a FROM t ORDER BY t.a, t.b
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a AS b,
|     b AS a
|    FROM t
|   ORDER BY t.a, t.b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a < ANY (SELECT a FROM u) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a < ANY ( SELECT u.a
|            FROM u)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a = ALL (SELECT a FROM u) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a = ALL ( SELECT u.a
|            FROM u)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) = (SELECT a, z FROM u LIMIT 1) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a, c) = ( SELECT u.a,
|             u.z
|            FROM u
|          LIMIT 1)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) NOT IN (SELECT a, z FROM u) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NOT ((a, c) IN ( SELECT u.a,
|             u.z
|            FROM u))) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IS DISTINCT FROM NULL AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a IS NOT NULL) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (a, c) IS DISTINCT FROM (1, 2) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a IS DISTINCT FROM 1) OR (c IS DISTINCT FROM 2)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a NOT IN (1, c, 3) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a <> ALL (ARRAY[1, 3])) AND (a <> c)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IN (c, d) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((a = c) OR ((a)::numeric = d)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a NOT BETWEEN SYMMETRIC 5 AND 1 AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (((a < 5) OR (a > 1)) AND ((a < 1) OR (a > 5))) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b FROM lt ORDER BY b
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT b
|    FROM lt
|   ORDER BY b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b FROM lt GROUP BY b
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT b
|    FROM lt
|   GROUP BY b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT b FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT b
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT bi FROM lt ORDER BY bi
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT bi
|    FROM lt
|   ORDER BY bi;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT bi FROM lt GROUP BY bi
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT bi
|    FROM lt
|   GROUP BY bi;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT bi FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT bi
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT by FROM lt ORDER BY by
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT by
|    FROM lt
|   ORDER BY by;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT by FROM lt GROUP BY by
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT by
|    FROM lt
|   GROUP BY by;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT by FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT by
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT c FROM lt ORDER BY c
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT c
|    FROM lt
|   ORDER BY c;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT c FROM lt GROUP BY c
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT c
|    FROM lt
|   GROUP BY c;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT c FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT c
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT cd FROM lt ORDER BY cd
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT cd
|    FROM lt
|   ORDER BY cd;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT cd FROM lt GROUP BY cd
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT cd
|    FROM lt
|   GROUP BY cd;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT cd FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT cd
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ch FROM lt ORDER BY ch
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ch
|    FROM lt
|   ORDER BY ch;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ch FROM lt GROUP BY ch
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ch
|    FROM lt
|   GROUP BY ch;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT ch FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT ch
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT cp FROM lt ORDER BY cp
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT cp
|    FROM lt
|   ORDER BY cp;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT cp FROM lt GROUP BY cp
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT cp
|    FROM lt
|   GROUP BY cp;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT cp FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT cp
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT d FROM lt ORDER BY d
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT d
|    FROM lt
|   ORDER BY d;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT d FROM lt GROUP BY d
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT d
|    FROM lt
|   GROUP BY d;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT d FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT d
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT dm FROM lt ORDER BY dm
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT dm
|    FROM lt
|   ORDER BY dm;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT dm FROM lt GROUP BY dm
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT dm
|    FROM lt
|   GROUP BY dm;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT dm FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT dm
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT f4 FROM lt ORDER BY f4
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT f4
|    FROM lt
|   ORDER BY f4;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT f4 FROM lt GROUP BY f4
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT f4
|    FROM lt
|   GROUP BY f4;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT f4 FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT f4
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT f8 FROM lt ORDER BY f8
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT f8
|    FROM lt
|   ORDER BY f8;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT f8 FROM lt GROUP BY f8
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT f8
|    FROM lt
|   GROUP BY f8;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT f8 FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT f8
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT i2 FROM lt ORDER BY i2
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT i2
|    FROM lt
|   ORDER BY i2;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT i2 FROM lt GROUP BY i2
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT i2
|    FROM lt
|   GROUP BY i2;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT i2 FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT i2
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT i4 FROM lt ORDER BY i4
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT i4
|    FROM lt
|   ORDER BY i4;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT i4 FROM lt GROUP BY i4
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT i4
|    FROM lt
|   GROUP BY i4;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT i4 FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT i4
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT i8 FROM lt ORDER BY i8
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT i8
|    FROM lt
|   ORDER BY i8;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT i8 FROM lt GROUP BY i8
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT i8
|    FROM lt
|   GROUP BY i8;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT i8 FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT i8
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ia FROM lt ORDER BY ia
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ia
|    FROM lt
|   ORDER BY ia;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ia FROM lt GROUP BY ia
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ia
|    FROM lt
|   GROUP BY ia;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT ia FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT ia
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ip FROM lt ORDER BY ip
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ip
|    FROM lt
|   ORDER BY ip;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ip FROM lt GROUP BY ip
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ip
|    FROM lt
|   GROUP BY ip;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT ip FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT ip
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT iv FROM lt ORDER BY iv
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT iv
|    FROM lt
|   ORDER BY iv;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT iv FROM lt GROUP BY iv
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT iv
|    FROM lt
|   GROUP BY iv;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT iv FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT iv
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j FROM lt ORDER BY j
< error
| 42883 could not identify an ordering operator for type json
| position: 45
| hint: Use an explicit ordering operator or modify the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j FROM lt GROUP BY j
< error
| 42883 could not identify an equality operator for type json
| position: 45
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT j FROM lt
< error
| 42883 could not identify an equality operator for type json
| position: 35
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jb FROM lt ORDER BY jb
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jb
|    FROM lt
|   ORDER BY jb;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT jb FROM lt GROUP BY jb
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT jb
|    FROM lt
|   GROUP BY jb;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT jb FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT jb
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT l FROM lt ORDER BY l
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT l
|    FROM lt
|   ORDER BY l;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT l FROM lt GROUP BY l
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT l
|    FROM lt
|   GROUP BY l;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT l FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT l
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT m FROM lt ORDER BY m
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT m
|    FROM lt
|   ORDER BY m;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT m FROM lt GROUP BY m
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT m
|    FROM lt
|   GROUP BY m;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT m FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT m
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT mac FROM lt ORDER BY mac
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT mac
|    FROM lt
|   ORDER BY mac;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT mac FROM lt GROUP BY mac
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT mac
|    FROM lt
|   GROUP BY mac;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT mac FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT mac
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT mo FROM lt ORDER BY mo
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT mo
|    FROM lt
|   ORDER BY mo;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT mo FROM lt GROUP BY mo
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT mo
|    FROM lt
|   GROUP BY mo;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT mo FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT mo
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT n FROM lt ORDER BY n
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT n
|    FROM lt
|   ORDER BY n;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT n FROM lt GROUP BY n
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT n
|    FROM lt
|   GROUP BY n;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT n FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT n
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT n2 FROM lt ORDER BY n2
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT n2
|    FROM lt
|   ORDER BY n2;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT n2 FROM lt GROUP BY n2
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT n2
|    FROM lt
|   GROUP BY n2;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT n2 FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT n2
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT nm FROM lt ORDER BY nm
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT nm
|    FROM lt
|   ORDER BY nm;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT nm FROM lt GROUP BY nm
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT nm
|    FROM lt
|   GROUP BY nm;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT nm FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT nm
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT o FROM lt ORDER BY o
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT o
|    FROM lt
|   ORDER BY o;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT o FROM lt GROUP BY o
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT o
|    FROM lt
|   GROUP BY o;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT o FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT o
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT p FROM lt ORDER BY p
< error
| 42883 could not identify an ordering operator for type point
| position: 45
| hint: Use an explicit ordering operator or modify the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT p FROM lt GROUP BY p
< error
| 42883 could not identify an equality operator for type point
| position: 45
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT p FROM lt
< error
| 42883 could not identify an equality operator for type point
| position: 35
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT r FROM lt ORDER BY r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT r
|    FROM lt
|   ORDER BY r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT r FROM lt GROUP BY r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT r
|    FROM lt
|   GROUP BY r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT r FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT r
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT rc FROM lt ORDER BY rc
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT rc
|    FROM lt
|   ORDER BY rc;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT rc FROM lt GROUP BY rc
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT rc
|    FROM lt
|   GROUP BY rc;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT rc FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT rc
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t FROM lt ORDER BY t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t
|    FROM lt
|   ORDER BY t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t FROM lt GROUP BY t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t
|    FROM lt
|   GROUP BY t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT t FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT t
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ta FROM lt ORDER BY ta
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ta
|    FROM lt
|   ORDER BY ta;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ta FROM lt GROUP BY ta
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ta
|    FROM lt
|   GROUP BY ta;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT ta FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT ta
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ti FROM lt ORDER BY ti
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ti
|    FROM lt
|   ORDER BY ti;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ti FROM lt GROUP BY ti
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ti
|    FROM lt
|   GROUP BY ti;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT ti FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT ti
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts FROM lt ORDER BY ts
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ts
|    FROM lt
|   ORDER BY ts;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ts FROM lt GROUP BY ts
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ts
|    FROM lt
|   GROUP BY ts;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT ts FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT ts
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT tsq FROM lt ORDER BY tsq
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT tsq
|    FROM lt
|   ORDER BY tsq;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT tsq FROM lt GROUP BY tsq
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT tsq
|    FROM lt
|   GROUP BY tsq;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT tsq FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT tsq
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT tsv FROM lt ORDER BY tsv
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT tsv
|    FROM lt
|   ORDER BY tsv;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT tsv FROM lt GROUP BY tsv
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT tsv
|    FROM lt
|   GROUP BY tsv;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT tsv FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT tsv
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT tsz FROM lt ORDER BY tsz
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT tsz
|    FROM lt
|   ORDER BY tsz;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT tsz FROM lt GROUP BY tsz
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT tsz
|    FROM lt
|   GROUP BY tsz;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT tsz FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT tsz
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT tz FROM lt ORDER BY tz
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT tz
|    FROM lt
|   ORDER BY tz;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT tz FROM lt GROUP BY tz
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT tz
|    FROM lt
|   GROUP BY tz;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT tz FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT tz
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT u FROM lt ORDER BY u
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT u
|    FROM lt
|   ORDER BY u;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT u FROM lt GROUP BY u
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT u
|    FROM lt
|   GROUP BY u;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT u FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT u
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT vb FROM lt ORDER BY vb
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT vb
|    FROM lt
|   ORDER BY vb;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT vb FROM lt GROUP BY vb
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT vb
|    FROM lt
|   GROUP BY vb;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT vb FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT vb
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT vc FROM lt ORDER BY vc
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT vc
|    FROM lt
|   ORDER BY vc;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT vc FROM lt GROUP BY vc
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT vc
|    FROM lt
|   GROUP BY vc;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT vc FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT DISTINCT vc
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x FROM lt ORDER BY x
< error
| 42883 could not identify an ordering operator for type xml
| position: 45
| hint: Use an explicit ordering operator or modify the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x FROM lt GROUP BY x
< error
| 42883 could not identify an equality operator for type xml
| position: 45
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT x FROM lt
< error
| 42883 could not identify an equality operator for type xml
| position: 35
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t WHERE EXISTS (SELECT 1 FROM u t WHERE t.z = c)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   WHERE (EXISTS ( SELECT 1
|            FROM u t_1
|           WHERE (t_1.z = t.c)));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (SELECT max(t.a) FROM t WHERE t.c = u.z) AS m, t.a FROM t, u
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT max(t_1.a) AS max
|            FROM t t_1
|           WHERE (t_1.c = u.z)) AS m,
|     t.a
|    FROM t,
|     u;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.a, s2t.q FROM t JOIN s2.t s2t ON s2t.a = t.a
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a,
|     s2t.q
|    FROM (t
|      JOIN s2.t s2t ON ((s2t.a = t.a)));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (SELECT s.a FROM (SELECT a FROM u) s WHERE s.a = t.a) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT s.a
|            FROM ( SELECT u.a
|                    FROM u) s
|           WHERE (s.a = t.a)) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (SELECT count(*) FROM (SELECT 1 FROM u WHERE u.a = t.a) q) AS r FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT count(*) AS count
|            FROM ( SELECT 1 AS "?column?"
|                    FROM u
|                   WHERE (u.a = t.a)) q) AS r
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE WHEN (SELECT (SELECT (SELECT (SELECT 1 FROM u ORDER BY 1 LIMIT 1) FROM u LIMIT 1) FROM u LIMIT 1) FROM u LIMIT 1) = 1 THEN 1 END AS r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE
|             WHEN (( SELECT ( SELECT ( SELECT ( SELECT 1
|                                        FROM u u_3
|                                       ORDER BY 1::integer
|                                      LIMIT 1)
|                                FROM u u_2
|                              LIMIT 1)
|                        FROM u u_1
|                      LIMIT 1)
|                FROM u
|              LIMIT 1) = 1) THEN 1
|             ELSE NULL::integer
|         END AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM (SELECT * FROM (SELECT * FROM (SELECT * FROM (SELECT * FROM (SELECT a FROM t ORDER BY a) a1) a2) a3) a4) a5
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM ( SELECT a4.a
|            FROM ( SELECT a3.a
|                    FROM ( SELECT a2.a
|                            FROM ( SELECT a1.a
|                                    FROM ( SELECT t.a
|    FROM t
|   ORDER BY t.a) a1) a2) a3) a4) a5;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM (SELECT a FROM t) s JOIN LATERAL (SELECT u.z FROM u WHERE u.a = s.a ORDER BY u.z LIMIT 1) l ON true
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s.a,
|     l.z
|    FROM (( SELECT t.a
|            FROM t) s
|      JOIN LATERAL ( SELECT u.z
|            FROM u
|           WHERE (u.a = s.a)
|           ORDER BY u.z
|          LIMIT 1) l ON (true));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t WHERE a IN (SELECT a FROM u UNION SELECT c FROM t WHERE c > 1)
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|   WHERE (a IN ( SELECT u.a
|            FROM u
|         UNION
|          SELECT t_1.c
|            FROM t t_1
|           WHERE (t_1.c > 1)));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM generate_series(1, 2) t, t t2
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.t,
|     t2.a,
|     t2.b,
|     t2.c,
|     t2.d,
|     t2.j,
|     t2.x,
|     t2.ts,
|     t2.f,
|     t2.arr
|    FROM generate_series(1, 2) t(t),
|     t t2;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT DISTINCT ON (x) a FROM t
< error
| 42883 could not identify an equality operator for type xml
| position: 39
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT count(DISTINCT x) AS r FROM t
< error
| 42883 could not identify an equality operator for type xml
| position: 41
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x FROM t UNION SELECT x FROM t
< error
| 42883 could not identify an equality operator for type xml
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x FROM t UNION ALL SELECT x FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.x
|    FROM t
| UNION ALL
|  SELECT t.x
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT rank() OVER (ORDER BY x) AS r FROM t
< error
| 42883 could not identify an ordering operator for type xml
| position: 48
| hint: Use an explicit ordering operator or modify the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT rank() OVER (PARTITION BY p) AS r FROM lt
< error
| 42883 could not identify an equality operator for type point
| position: 52
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY xmin
< error
| 42883 could not identify an ordering operator for type xid
| position: 44
| hint: Use an explicit ordering operator or modify the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT count(*) AS n FROM t GROUP BY xmin
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT count(*) AS n
|    FROM t
|   GROUP BY xmin;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t ORDER BY t
< error
| 42883 could not identify an ordering operator for type t
| position: 44
| hint: Use an explicit ordering operator or modify the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (SELECT a FROM t LIMIT 1 FOR UPDATE OF t) AS x FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT t_1.a
|            FROM t t_1
|          LIMIT 1
|          FOR UPDATE OF t_1) AS x
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t t_1 FOR SHARE OF t_1 SKIP LOCKED
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t t_1
|  FOR SHARE OF t_1 SKIP LOCKED;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ROW(1, NULL) IS DISTINCT FROM NULL AS x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ROW(1, NULL::unknown) IS DISTINCT FROM NULL) AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ROW(1, NULL) IS NOT DISTINCT FROM NULL AS x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ROW(1, NULL::unknown) IS NOT DISTINCT FROM NULL) AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t IS DISTINCT FROM NULL AS x FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (t.* IS DISTINCT FROM NULL) AS x
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ROW(1, NULL) IS NOT NULL AS x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ROW(1, NULL::unknown) IS NOT NULL) AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a IS DISTINCT FROM NULL AS x FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (a IS NOT NULL) AS x
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT EXTRACT('%9' FROM ts) AS n FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT EXTRACT("%9" FROM ts) AS n
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT * FROM JSON_TABLE('[1]', '$[*]' COLUMNS (json_table_path_0 int PATH '$')) jt
< error
| 42712 duplicate JSON_TABLE column or path name: json_table_path_0
| position: 67
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ROW() IN (SELECT) AS x
< error
| 0A000 cannot compare rows of zero length
| position: 32
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAY(SELECT) AS x
< error
| 42601 subquery must return only one column
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAY(SELECT a, c FROM t) AS x
< error
| 42601 subquery must return only one column
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAY(SELECT JSON_ARRAY(SELECT JSON_ARRAY(SELECT 1))) AS x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT JSON_ARRAYAGG(q.a RETURNING json) AS "json_arrayagg"
|            FROM ( SELECT ( SELECT JSON_ARRAYAGG(q_1.a RETURNING json) AS "json_arrayagg"
|                            FROM ( SELECT ( SELECT JSON_ARRAYAGG(q_2.a RETURNING json) AS "json_arrayagg"
|    FROM ( SELECT 1 AS "?column?") q_2(a)) AS "json_array") q_1(a)) AS "json_array") q(a)) AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a) AS (SELECT 1 UNION ALL SELECT a + 1 FROM x) CYCLE a SET c USING p SELECT a, c FROM x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  WITH RECURSIVE x(a) AS (
|          SELECT 1 AS "?column?"
|         UNION ALL
|          SELECT (x_1.a + 1)
|            FROM x x_1
|         ) CYCLE a SET c USING p
|  SELECT a,
|     c
|    FROM x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS WITH RECURSIVE x(a) AS (SELECT 1 UNION ALL SELECT a + 1 FROM x) SEARCH BREADTH FIRST BY a SET o CYCLE a SET c USING p SELECT a, NOT c AS d FROM x ORDER BY o
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  WITH RECURSIVE x(a) AS (
|          SELECT 1 AS "?column?"
|         UNION ALL
|          SELECT (x_1.a + 1)
|            FROM x x_1
|         ) SEARCH BREADTH FIRST BY a SET o CYCLE a SET c USING p
|  SELECT a,
|     (NOT c) AS d
|    FROM x
|   ORDER BY o;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY[1, 'NaN']::float8[] AS a
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY[(1)::double precision, 'NaN'::double precision] AS a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY['abc', 'de']::varchar(2)[] AS a
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY['abc'::character varying(2), 'de'::character varying(2)] AS a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY[[1, 2], [3, 4]] AS a, array_length(ARRAY[[1, 2], [3, 4]], 2) AS n
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY[ARRAY[1, 2], ARRAY[3, 4]] AS a,
|     array_length(ARRAY[ARRAY[1, 2], ARRAY[3, 4]], 2) AS n;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY[ia, ia] AS a, ARRAY[ARRAY[i4], ARRAY[i8]] AS b, ARRAY[[i4], [i2]]::bigint[] AS c FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ARRAY[ia, ia] AS a,
|     ARRAY[(ARRAY[i4])::bigint[], ARRAY[i8]] AS b,
|     ARRAY[ARRAY[(i4)::bigint], ARRAY[(i2)::bigint]] AS c
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT p[0] AS x FROM lt ORDER BY p[1]
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT p[0] AS x
|    FROM lt
|   ORDER BY p[1];
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT bx[0] AS c, (bx[0])[1] AS y, ls[1] AS e FROM geo
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT bx[0] AS c,
|     (bx[0])[1] AS y,
|     ls[1] AS e
|    FROM geo;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ia[1:2][3] AS s, (ia[1:2])[1] AS e, ia[2][1:3] AS f FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ia[1:2][1:3] AS s,
|     (ia[1:2])[1] AS e,
|     ia[1:2][1:3] AS f
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT x IS DOCUMENT AS d FROM lt WHERE x IS NOT DOCUMENT
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (x IS DOCUMENT) AS d
|    FROM lt
|   WHERE (NOT (x IS DOCUMENT));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ia || i4 AS a, ia || ia AS b, i4 || ia AS c, ia || i8 AS d FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ia || i4) AS a,
|     (ia || ia) AS b,
|     (i4 || ia) AS c,
|     ((ia)::bigint[] || i8) AS d
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ia || t AS a FROM lt
< error
| 42883 operator does not exist: integer[] || text
| position: 29
| hint: No operator matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'x'::char AS a, CAST('ab' AS char) AS b, char 'xy' AS c, bit '101' AS d, '1'::bit AS e
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 'x'::character(1) AS a,
|     'ab'::character(1) AS b,
|     'xy'::bpchar AS c,
|     '101'::"bit" AS d,
|     '1'::bit(1) AS e;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t::char AS a, c::character AS b, 'jk'::text::char AS e FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (t)::character(1) AS a,
|     (c)::character(1) AS b,
|     ('jk'::text)::character(1) AS e
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '<a/>' IS DOCUMENT AS d, XMLCONCAT('<a/>', x) AS c, XMLPI(NAME php, i4) AS p, XMLROOT('<a/>', VERSION '1.0') AS r, XMLPARSE(DOCUMENT i4) AS q FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ('<a/>'::xml IS DOCUMENT) AS d,
|     XMLCONCAT('<a/>'::xml, x) AS c,
|     XMLPI(NAME php, (i4)::text) AS p,
|     XMLROOT('<a/>'::xml, VERSION '1.0'::text) AS r,
|     XMLPARSE(DOCUMENT (i4)::text STRIP WHITESPACE) AS q
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLROOT(x, VERSION NO VALUE) AS r, XMLROOT(x, VERSION t, STANDALONE NO) AS s FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT XMLROOT(x, VERSION NO VALUE) AS r,
|     XMLROOT(x, VERSION t, STANDALONE NO) AS s
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT i4 IS DOCUMENT AS d FROM lt
< error
| 42804 argument of IS DOCUMENT must be type xml, not type integer
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT XMLCONCAT(x, t) AS c FROM lt
< error
| 42804 argument of XMLCONCAT must be type xml, not type text
| position: 39
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ARRAY[NULL::integer]::date[] AS a
< error
| 42846 cannot cast type integer to date
| position: 32
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NULL::integer::date AS a
< error
| 42846 cannot cast type integer to date
| position: 39
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NULL::integer::bigint AS a, ARRAY[NULL::integer]::bigint[] AS b, NULL::text::date AS c, NULL::varchar(3)::varchar(2) AS d, NULL::integer::posint AS e, ARRAY[NULL]::date[] AS f
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NULL::integer)::bigint AS a,
|     ARRAY[(NULL::integer)::bigint] AS b,
|     (NULL::text)::date AS c,
|     (NULL::character varying(3))::character varying(2) AS d,
|     (NULL::integer)::posint AS e,
|     ARRAY[NULL::date] AS f;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT tc::t AS r, (tc::t).a AS a, NULL::tc::t AS n, ft(tc) AS f FROM tc
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (tc.*)::t AS r,
|     ((tc.*)::t).a AS a,
|     (NULL::tc)::t AS n,
|     ft((tc.*)::t) AS f
|    FROM tc;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ta::addr AS r FROM ta
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ta.*)::addr AS r
|    FROM ta;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t::tc AS r FROM t
< error
| 42846 cannot cast type t to tc
| position: 27
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (cp).street AS s, (NULL::addr).num AS n, ('(a,1)'::addr).num AS m FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (cp).street AS s,
|     (NULL::addr).num AS n,
|     ('(a,1)'::addr).num AS m
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM t FOR UPDATE
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT a
|    FROM t
|  FOR UPDATE OF t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.a FROM t JOIN u ON u.a = t.a FOR SHARE NOWAIT
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM (t
|      JOIN u ON ((u.a = t.a)))
|  FOR SHARE OF t NOWAIT
|  FOR SHARE OF u NOWAIT;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT s.a, u.z FROM (SELECT a FROM t) s, u FOR UPDATE SKIP LOCKED
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT s.a,
|     u.z
|    FROM ( SELECT t.a
|            FROM t) s,
|     u
|  FOR UPDATE OF s SKIP LOCKED
|  FOR UPDATE OF u SKIP LOCKED;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.a FROM t, u FOR UPDATE OF t, u FOR SHARE OF t NOWAIT
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM t,
|     u
|  FOR UPDATE OF t NOWAIT
|  FOR UPDATE OF u;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT t.a FROM t, generate_series(1, 2) g FOR UPDATE
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT t.a
|    FROM t,
|     generate_series(1, 2) g(g)
|  FOR UPDATE OF t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 1 AS x FOR UPDATE
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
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
| CREATE VIEW _v AS SELECT a[1] AS x FROM t
< error
| 42804 cannot subscript type integer because it does not support subscripting
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT b[1] AS x FROM t
< error
| 42804 cannot subscript type text because it does not support subscripting
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT last_value AS x FROM sq
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT last_value AS x
|    FROM sq;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[1][2], arr[1:2][3], arr[:2], arr[1:][2:3], (arr[1:2])[1] FROM t
< error
| 42701 column "arr" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j['a']['b'], j['a'][1], j[a], j['a':'b'] FROM t
< error
| 42804 jsonb subscript does not support slices
| position: 62
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT j['a']['b'] AS x, j['a'][1] AS y, j[a] AS z FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT j['a'::text]['b'::text] AS x,
|     j['a'::text][1] AS y,
|     j[a] AS z
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT (ARRAY[1, 2])[1] AS x, (string_to_array(b, ','))[a] AS y FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (ARRAY[1, 2])[1] AS x,
|     (string_to_array(b, ','::text))[a] AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT arr[1.6] AS x FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT arr[1.6] AS x
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT indkey[0] AS x FROM pg_index
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT indkey[0] AS x
|    FROM pg_index;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT JSON_ARRAY(SELECT a FROM t UNION SELECT c FROM t) AS x
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ( SELECT JSON_ARRAYAGG(q.a RETURNING json) AS "json_arrayagg"
|            FROM ( SELECT t.a
|                    FROM t
|                 UNION
|                  SELECT t.c
|                    FROM t) q(a)) AS x;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT posint('3') AS x, posint(a) AS y, lsn_d(b) AS z FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (3)::posint AS x,
|     (a)::posint AS y,
|     (b)::lsn_d AS z
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT date('2020-01-01') AS x, text(5) AS y, text('a') AS z, name('n') AS n, bool('t') AS b, varchar(b) AS v FROM t
< error
| 42601 syntax error at or near "b"
| position: 121
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT int4(d) AS x, int8(a) AS y, float8(a) AS z, numeric(a) AS n, text(a) AS t, oid(a) AS o FROM t
< error
| 42601 syntax error at or near "AS"
| position: 81
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT mood('happy') AS x, mood(b) AS y, text(m) AS z FROM lt, t
< error
| 42702 column reference "b" is ambiguous
| position: 51
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT mood('nope') AS x
< error
| 22P02 invalid input value for enum mood: "nope"
| position: 31
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT addr('(a,1)') AS x
< error
| 42883 function addr(unknown) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT text(t) AS x FROM t
< error
| 42883 function text(t) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT pg_catalog.date(ts) AS x, pg_catalog.text(a) AS y FROM t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT date(ts) AS x,
|     (a)::text AS y
|    FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT int4range('[1,2)') AS x, regclass('t') AS y
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '[1,2)'::int4range AS x,
|     't'::regclass AS y;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT posint(1, 2) AS x
< error
| 42883 function posint(integer, integer) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT nosuch(1) AS x
< error
| 42883 function nosuch(integer) does not exist
| position: 26
| hint: No function matches the given name and argument types. You might need to add explicit type casts.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '3'::posint AS x, NULL::posint AS y, 'v'::lsn_d AS z, CAST('4' AS posint) + 1 AS w
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (3)::posint AS x,
|     (NULL::integer)::posint AS y,
|     ('v'::text)::lsn_d AS z,
|     (((4)::posint)::integer + 1) AS w;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT dm = '3' AS x, l = 'v' AS y FROM lt
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT ((dm)::integer = 3) AS x,
|     ((l)::text = 'v'::text) AS y
|    FROM lt;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT CASE WHEN a = 1 THEN dm ELSE '3' END AS x, COALESCE(dm, '3') AS y FROM lt, t
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT
|         CASE
|             WHEN (t.a = 1) THEN (lt.dm)::integer
|             ELSE 3
|         END AS x,
|     COALESCE((lt.dm)::integer, 3) AS y
|    FROM lt,
|     t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT NULL::int::text AS x, NULL::varchar(3) AS y, NULL::numeric(5,2) AS z
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT (NULL::integer)::text AS x,
|     NULL::character varying(3) AS y,
|     NULL::numeric(5,2) AS z;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT a FROM otherdb.public.t
< error
| 0A000 cross-database references are not implemented: "otherdb.public.t"
| position: 33
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ' public . t '::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 't'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ' T '::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 't'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ' "Mixed" '::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '"Mixed"'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'public. "Mixed"'::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT '"Mixed"'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 't q'::regclass AS r
< error
| 42602 invalid name syntax
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ''::regclass AS r
< error
| 42602 invalid name syntax
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '  '::regclass AS r
< error
| 42602 invalid name syntax
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 't.'::regclass AS r
< error
| 42602 invalid name syntax
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '.t'::regclass AS r
< error
| 42602 invalid name syntax
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '""'::regclass AS r
< error
| 42P01 relation "" does not exist
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '"t'::regclass AS r
< error
| 42602 invalid name syntax
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '"t"x'::regclass AS r
< error
| 42602 invalid name syntax
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'a.b.c.d'::regclass AS r
< error
| 42601 improper relation name (too many dotted names): a.b.c.d
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ' - '::regclass AS r
< error
| 42P01 relation "-" does not exist
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT ' 12 '::regclass AS r
< error
| 42P01 relation "12" does not exist
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 't"a"'::regclass AS r
< error
| 42P01 relation "t"a"" does not exist
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT '1a'::regclass AS r
< error
| 42P01 relation "1a" does not exist
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'other.public.t'::regclass AS r
< error
| 0A000 cross-database references are not implemented: "other.public.t"
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 's2 .t'::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 's2.t'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT 'TÉ'::regclass AS r
< error
| 42P01 relation "tÉ" does not exist
| position: 26
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT E'\tpublic\n.\tt\n'::regclass AS r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT 't'::regclass AS r;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE VIEW _v AS SELECT nextval(' public . sq ') AS r
< ok 0 -
> query
| SELECT pg_get_viewdef('_v')
< result
< column "pg_get_viewdef" "TEXT"
< row
: string
|  SELECT nextval('sq'::regclass) AS r;
> exec
| ROLLBACK
< ok 0 -
