-- What PostgreSQL 16 added: SQL/JSON's IS JSON and constructors, any_value,
-- numeric literals with underscores and in hexadecimal, an ICU collation's
-- rules, SYSTEM_USER, and a column's STORAGE in CREATE TABLE.
CREATE SCHEMA r16;
CREATE TABLE r16.j (id int PRIMARY KEY, doc text CHECK (doc IS JSON OBJECT), n int DEFAULT 1_000, h int DEFAULT 0x1F);
CREATE VIEW r16.jv AS SELECT id, JSON_OBJECT('id' VALUE id) AS o, JSON_ARRAY(id, n) AS arr FROM r16.j;
CREATE VIEW r16.anyv AS SELECT n, any_value(id) AS some_id FROM r16.j GROUP BY n;
CREATE COLLATION r16.tailored (provider = icu, locale = 'und', rules = '&V << w <<< W');
CREATE TABLE r16.st (a text STORAGE EXTERNAL COLLATE r16.tailored);
CREATE VIEW r16.sysuser AS SELECT SYSTEM_USER AS u;
