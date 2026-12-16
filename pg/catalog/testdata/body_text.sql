-- What the statements of body_text.txt and rule_text.txt read and change,
-- beside the tables of view_text.sql.
CREATE TABLE log (a int, b text);
CREATE TABLE ident (id int GENERATED ALWAYS AS IDENTITY, n int);
CREATE TABLE comp (arr int[], cp addr, cps addr[], j jsonb, m mood, dm posint);
CREATE UNIQUE INDEX u_lower ON u (lower(b)) WHERE z > 0;
CREATE VIEW v1 AS SELECT a FROM t;
CREATE MATERIALIZED VIEW mv AS SELECT a FROM t;
CREATE FUNCTION fu(int) RETURNS int LANGUAGE sql AS 'SELECT $1';
CREATE FUNCTION s2.fq(int) RETURNS int LANGUAGE sql AS 'SELECT $1';
CREATE TABLE gen (a int, g int GENERATED ALWAYS AS (a * 2) STORED);
CREATE VIEW va AS SELECT count(*) AS n FROM t;
CREATE VIEW vi AS SELECT count(*) AS n FROM t;
CREATE RULE vi_ins AS ON INSERT TO vi DO INSTEAD NOTHING;
CREATE FUNCTION "Fu"(a int, b int DEFAULT 2) RETURNS int LANGUAGE sql AS 'SELECT $1 + $2';
CREATE AGGREGATE s2.agg(int) (SFUNC = int4pl, STYPE = int, INITCOND = '0');
CREATE VIEW v_sum AS SELECT a + 1 AS x FROM u;
CREATE VIEW v_none AS SELECT FROM u;
CREATE VIEW v_over AS SELECT * FROM v_sum;
CREATE VIEW v_dist AS SELECT DISTINCT a FROM u;
CREATE VIEW v_gen AS SELECT g FROM gen;
