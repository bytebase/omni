-- pin: pg18 postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestRuleTextMatchesPostgreSQL pg18#1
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
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log VALUES (new.a, new.b)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO log (a, b)
|   VALUES (new.a, new.b);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO INSTEAD NOTHING
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO INSTEAD NOTHING;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON UPDATE TO t DO ALSO NOTHING
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON UPDATE TO t DO NOTHING;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO NOTIFY ch
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO
|  NOTIFY ch;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO NOTIFY ch, 'it''s'
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO
|  NOTIFY ch, 'it''s';
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON UPDATE TO t WHERE old.a <> new.a DO ALSO INSERT INTO log (a, b) VALUES (old.a, new.b)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON UPDATE TO t
|    WHERE old.a <> new.a DO  INSERT INTO log (a, b)
|   VALUES (old.a, new.b);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON UPDATE TO t WHERE old.a IS DISTINCT FROM new.a AND (new.b = 'x' OR old.b LIKE 'y%') DO INSTEAD UPDATE u SET z = new.a WHERE u.a = old.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON UPDATE TO t
|    WHERE old.a IS DISTINCT FROM new.a AND (new.b = 'x'::text OR old.b ~~ 'y%'::text) DO INSTEAD  UPDATE u SET z = new.a
|   WHERE u.a = old.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON DELETE TO t DO ALSO (DELETE FROM u WHERE u.a = old.a; INSERT INTO log SELECT old.a, old.b)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON DELETE TO t DO ( DELETE FROM u
|   WHERE u.a = old.a;
|  INSERT INTO log (a, b)  SELECT old.a,
|             old.b;
| );
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON DELETE TO t DO ALSO DELETE FROM u USING log l WHERE l.a = old.a AND l.a = u.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON DELETE TO t DO  DELETE FROM u
|    USING log l
|   WHERE l.a = old.a AND l.a = u.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log SELECT new.a, u.b FROM u WHERE u.a = new.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO log (a, b)  SELECT new.a,
|             u.b
|            FROM u
|           WHERE u.a = new.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log (a) VALUES (new.a), (new.c)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO log (a) VALUES (new.a), (new.c);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log (a) SELECT new.a UNION ALL SELECT new.c
< error
| 42P10 UNION/INTERSECT/EXCEPT member statement cannot refer to other relations of same query level
| position: 69
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log (a) SELECT a FROM u UNION ALL SELECT c FROM t
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO log (a)  SELECT u.a
|            FROM u
|         UNION ALL
|          SELECT t.c
|            FROM t;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO UPDATE u SET (b, z) = (SELECT new.b, new.a) WHERE a = new.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  UPDATE u SET (b, z) = ( SELECT new.b,
|             new.a)
|   WHERE u.a = new.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO UPDATE u SET z = l.a FROM log l WHERE l.a = new.a AND u.a = l.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  UPDATE u SET z = l.a
|    FROM log l
|   WHERE l.a = new.a AND u.a = l.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT new.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  SELECT new.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT * FROM u WHERE u.a = new.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  SELECT u.a,
|     u.b,
|     u.z
|    FROM u
|   WHERE u.a = new.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT new
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  SELECT new.*::t AS new;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT new.*
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  SELECT new.a,
|     new.b,
|     new.c,
|     new.d,
|     new.j,
|     new.x,
|     new.ts,
|     new.f,
|     new.arr;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT (SELECT max(a) FROM u WHERE u.z = new.a)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  SELECT ( SELECT max(u.a) AS max
|            FROM u
|           WHERE u.z = new.a) AS max;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT * FROM (SELECT new.a AS k) s
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  SELECT s.k
|    FROM ( SELECT new.a AS k) s;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT * FROM u JOIN log ON log.a = new.a
< error
| 42P01 invalid reference to FROM-clause entry for table "new"
| position: 78
| detail: There is an entry for table "new", but it cannot be referenced from this part of the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO WITH w AS (SELECT 1 AS k) INSERT INTO log (a) SELECT k FROM w
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  WITH w AS (
|          SELECT 1 AS k
|         )
|  INSERT INTO log (a)  SELECT w.k
|            FROM w;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log (a) WITH w AS (SELECT 1 AS k) SELECT k FROM w
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO log (a)  WITH w AS (
|                  SELECT 1 AS k
|                 )
|          SELECT w.k
|            FROM w;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO u (a) VALUES (new.a) ON CONFLICT (a) DO UPDATE SET z = excluded.z + 1
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO u (a)
|   VALUES (new.a) ON CONFLICT(a) DO UPDATE SET z = excluded.z + 1;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO u (a) VALUES (new.a) ON CONFLICT (a) DO UPDATE SET z = new.a
< error
| 42P01 invalid reference to FROM-clause entry for table "new"
| position: 109
| detail: There is an entry for table "new", but it cannot be referenced from this part of the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log (a) VALUES (a)
< error
| 42703 column "a" does not exist
| position: 70
| detail: There are columns named "a", but they are in tables that cannot be referenced from this part of the query.
| hint: Try using a table-qualified name.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log (a) VALUES (old.a)
< error
| 42P17 ON INSERT rule cannot use OLD
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON DELETE TO t DO ALSO INSERT INTO log (a) VALUES (new.a)
< error
| 42P17 ON DELETE rule cannot use NEW
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t WHERE a > 1 DO ALSO NOTHING
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t
|    WHERE new.a > 1 DO NOTHING;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t WHERE new.a > 1 DO ALSO NOTHING
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t
|    WHERE new.a > 1 DO NOTHING;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t WHERE old.a > 1 DO ALSO NOTHING
< error
| 42P01 invalid reference to FROM-clause entry for table "old"
| position: 40
| detail: There is an entry for table "old", but it cannot be referenced from this part of the query.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON UPDATE TO t WHERE a > 1 DO ALSO NOTHING
< error
| 42702 column reference "a" is ambiguous
| position: 40
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t WHERE new.a DO ALSO NOTHING
< error
| 42804 argument of WHERE must be type boolean, not type integer
| position: 40
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t WHERE new.a > (SELECT max(a) FROM u) DO INSTEAD NOTHING
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t
|    WHERE new.a > (( SELECT max(u.a) AS max
|            FROM u)) DO INSTEAD NOTHING;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t WHERE count(*) > 1 DO ALSO NOTHING
< error
| 42803 aggregate functions are not allowed in WHERE
| position: 40
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t WHERE new.a > 1 DO NOTIFY ch
< error
| 42P17 rules with WHERE conditions can only have SELECT, INSERT, UPDATE, or DELETE actions
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t WHERE new.a > 1 DO ALSO SELECT 1 UNION SELECT 2
< error
| 0A000 conditional UNION/INTERSECT/EXCEPT statements are not implemented
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t WHERE new IS NOT NULL DO INSTEAD NOTHING
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t
|    WHERE new.* IS NOT NULL DO INSTEAD NOTHING;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO v1 DO INSTEAD INSERT INTO t (a) VALUES (new.a) RETURNING a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO v1 DO INSTEAD  INSERT INTO t (a)
|   VALUES (new.a)
|   RETURNING t.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO v1 DO INSTEAD INSERT INTO t (a) VALUES (new.a) RETURNING t.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO v1 DO INSTEAD  INSERT INTO t (a)
|   VALUES (new.a)
|   RETURNING t.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO v1 DO INSTEAD INSERT INTO t (a) VALUES (new.a) RETURNING b
< error
| 42P17 RETURNING list's entry 1 has different type from column "a"
| detail: RETURNING list entry has type text, but column has type integer.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO v1 DO INSTEAD INSERT INTO t (a) VALUES (new.a) RETURNING a, b
< error
| 42P17 RETURNING list has too many entries
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO v1 DO INSTEAD INSERT INTO t (a) VALUES (new.a) RETURNING new.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO v1 DO INSTEAD  INSERT INTO t (a)
|   VALUES (new.a)
|   RETURNING new.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON UPDATE TO v1 DO INSTEAD UPDATE t SET a = new.a WHERE t.a = old.a RETURNING t.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON UPDATE TO v1 DO INSTEAD  UPDATE t SET a = new.a
|   WHERE t.a = old.a
|   RETURNING t.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON UPDATE TO v1 DO INSTEAD UPDATE t SET a = new.a WHERE t.a = old.a RETURNING WITH (OLD AS o) o.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON UPDATE TO v1 DO INSTEAD  UPDATE t SET a = new.a
|   WHERE t.a = old.a
|   RETURNING WITH (OLD AS o) o.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON DELETE TO v1 DO INSTEAD DELETE FROM t WHERE t.a = old.a RETURNING old.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON DELETE TO v1 DO INSTEAD  DELETE FROM t
|   WHERE t.a = old.a
|   RETURNING old.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON DELETE TO v1 DO ALSO DELETE FROM t WHERE t.a = old.a RETURNING t.a
< error
| 0A000 RETURNING lists are not supported in non-INSTEAD rules
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO INSTEAD UPDATE t SET a = new.a WHERE t.a = new.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO INSTEAD  UPDATE t SET a = new.a
|   WHERE t.a = new.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO INSTEAD UPDATE t SET a = a + new.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO INSTEAD  UPDATE t SET a = t.a + new.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON UPDATE TO t DO INSTEAD DELETE FROM t WHERE a = old.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON UPDATE TO t DO INSTEAD  DELETE FROM t
|   WHERE t.a = old.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO MERGE INTO u USING log ON u.a = log.a WHEN MATCHED THEN DELETE
< error
| 42601 syntax error at or near "MERGE"
| position: 42
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO DELETE FROM u AS new
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  DELETE FROM u AS new_1;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO UPDATE u new SET z = 1
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  UPDATE u AS new_1 SET z = 1;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT * FROM u old
< error
| 42712 table name "old" specified more than once
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT max(new.a) FROM u
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  SELECT max(new.a) AS max
|    FROM u;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT new.nope
< error
| 42703 column new.nope does not exist
| position: 49
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO nope VALUES (1)
< error
| 42P01 relation "nope" does not exist
| position: 54
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO "Mixed" WHERE new."Col" > 1 DO ALSO INSERT INTO log (a, b) VALUES (new."Col", new."select")
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO "Mixed"
|    WHERE new."Col" > 1 DO  INSERT INTO log (a, b)
|   VALUES (new."Col", new."select");
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO s2.t DO ALSO INSERT INTO s2.t SELECT * FROM t
< error
| 42601 INSERT has more expressions than target columns
| position: 69
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON SELECT TO t DO INSTEAD SELECT 1
< error
| 42809 relation "t" cannot have ON SELECT rules
| detail: This operation is not supported for tables.
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO mv DO NOTHING
< error
| 0A000 rules on materialized views are not supported
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log (a, b) VALUES (nextval('sq'), current_user)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO log (a, b)
|   VALUES (nextval('sq'::regclass), CURRENT_USER);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log (a, b) VALUES (fu(new.a), s2.fq(new.a)::text)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO log (a, b)
|   VALUES (fu(new.a), s2.fq(new.a)::text);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log (a) VALUES ((new.arr)[1])
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO log (a)
|   VALUES (new.arr[1]);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO comp DO ALSO INSERT INTO log (a, b) VALUES ((new.cp).num, (new.cp).street)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO comp DO  INSERT INTO log (a, b)
|   VALUES ((new.cp).num, (new.cp).street);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO (SELECT 1; SELECT 2; NOTIFY x)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO ( SELECT 1 AS "?column?";
|  SELECT 2 AS "?column?";
|
|  NOTIFY x;
| );
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO gen VALUES (1, 2)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO gen (a, g)
|   VALUES (1, 2);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO UPDATE u SET z = 1, z = 2
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  UPDATE u SET z = 1, z = 2;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON UPDATE TO va DO INSTEAD INSERT INTO va VALUES (1)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON UPDATE TO va DO INSTEAD  INSERT INTO va (n)
|   VALUES (1);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO va DO INSTEAD SELECT s2.agg(new.n::int) FROM u
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO va DO INSTEAD  SELECT s2.agg(new.n::integer) AS agg
|    FROM u;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT c.relname FROM pg_class c WHERE c.relname = new.b
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  SELECT c.relname
|    FROM pg_class c
|   WHERE c.relname = new.b;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO UPDATE u SET z = 1 FROM (SELECT new.a AS k) s WHERE s.k = u.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  UPDATE u SET z = 1
|    FROM ( SELECT new.a AS k) s
|   WHERE s.k = u.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO UPDATE u SET z = 1 FROM LATERAL (SELECT new.a AS k) s WHERE s.k = u.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  UPDATE u SET z = 1
|    FROM LATERAL ( SELECT new.a AS k) s
|   WHERE s.k = u.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO SELECT * FROM t WHERE t.a = new.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  SELECT t.a,
|     t.b,
|     t.c,
|     t.d,
|     t.j,
|     t.x,
|     t.ts,
|     t.f,
|     t.arr
|    FROM t
|   WHERE t.a = new.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO t (a) VALUES (new.a) RETURNING *
< error
| 0A000 RETURNING lists are not supported in non-INSTEAD rules
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO INSERT INTO log AS l (a) VALUES (new.a)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  INSERT INTO log AS l (a)
|   VALUES (new.a);
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO UPDATE log l SET a = new.a, b = l.b || new.b WHERE l.a = new.a
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  UPDATE log AS l SET a = new.a, b = l.b || new.b
|   WHERE l.a = new.a;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON UPDATE TO t DO ALSO UPDATE u SET a = new.a WHERE u.a = old.a AND EXISTS (SELECT 1 FROM log WHERE log.a = old.a AND log.b = new.b)
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON UPDATE TO t DO  UPDATE u SET a = new.a
|   WHERE u.a = old.a AND (EXISTS ( SELECT 1
|            FROM log
|           WHERE log.a = old.a AND log.b = new.b));
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON UPDATE TO t WHERE new.b IN (SELECT b FROM u WHERE u.a = old.a) DO ALSO NOTHING
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON UPDATE TO t
|    WHERE (new.b IN ( SELECT u.b
|            FROM u
|           WHERE u.a = old.a)) DO NOTHING;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO WITH RECURSIVE x(a) AS (SELECT 1 UNION ALL SELECT a + 1 FROM x) SEARCH DEPTH FIRST BY a SET o CYCLE a SET c USING p INSERT INTO log (a) SELECT a FROM x WHERE a = new.a AND NOT c ORDER BY o
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  WITH RECURSIVE x(a) AS (
|          SELECT 1 AS "?column?"
|         UNION ALL
|          SELECT x.a + 1
|            FROM x
|         ) SEARCH DEPTH FIRST BY a SET o CYCLE a SET c USING p
|  INSERT INTO log (a)  SELECT x.a
|            FROM x
|           WHERE x.a = new.a AND NOT x.c
|           ORDER BY x.o;
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO WITH w AS (INSERT INTO log (a) SELECT new.a RETURNING a) SELECT * FROM w
< error
| 0A000 cannot refer to NEW within WITH query
> exec
| ROLLBACK
< ok 0 -
> exec
| BEGIN
< ok 0 -
> exec
| CREATE RULE _r AS ON INSERT TO t DO ALSO WITH w AS (INSERT INTO log (a) SELECT 1 RETURNING a) SELECT * FROM w
< ok 0 -
> query
| SELECT pg_get_ruledef(oid, true) FROM pg_rewrite WHERE rulename = '_r'
< result
< column "pg_get_ruledef" "TEXT"
< row
: string
| CREATE RULE _r AS
|     ON INSERT TO t DO  WITH w AS (
|          INSERT INTO log (a)  SELECT 1
|           RETURNING log.a
|         )
|  SELECT w.a
|    FROM w;
> exec
| ROLLBACK
< ok 0 -
