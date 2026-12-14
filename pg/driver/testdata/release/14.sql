-- What PostgreSQL 14 added: multiranges, a column's compression, SQL-standard
-- function bodies (RETURN and BEGIN ATOMIC), a procedure's OUT parameters,
-- SEARCH and CYCLE in a recursive query, and jsonb subscripts. A line ending
-- in "omni cannot load: releaseGaps" holds what omni's catalog cannot load
-- from the synced metadata, so a migration to it refuses as a whole; the
-- migration also runs to the corpus without those lines.
CREATE SCHEMA r14;
CREATE TYPE r14.floatr AS RANGE (subtype = float8, multirange_type_name = r14.floatmr);
CREATE TABLE r14.spans (id int PRIMARY KEY, ranges int4multirange DEFAULT '{}', payload text COMPRESSION pglz, big text COMPRESSION lz4);
CREATE TABLE r14.floats (id int, during r14.floatmr); -- omni cannot load: releaseGaps
CREATE FUNCTION r14.twice(i int) RETURNS int LANGUAGE sql IMMUTABLE RETURN i * 2;
CREATE FUNCTION r14.pair(i int, OUT a int, OUT b int) LANGUAGE sql BEGIN ATOMIC SELECT i, r14.twice(i); END; -- omni cannot load: releaseGaps
CREATE PROCEDURE r14.split(IN i int, OUT a int) LANGUAGE plpgsql AS $$ BEGIN a := i; END $$;
CREATE VIEW r14.tree AS WITH RECURSIVE t(n) AS (SELECT 1 UNION ALL SELECT n + 1 FROM t WHERE n < 5) SEARCH DEPTH FIRST BY n SET ord CYCLE n SET is_cycle USING path SELECT n, is_cycle FROM t ORDER BY ord; -- omni cannot load: releaseGaps
CREATE VIEW r14.subscripted AS SELECT id, ('{"a": 1}'::jsonb)['a'] AS a FROM r14.spans;
