-- The tables and types the queries of view_text.txt read.
CREATE TYPE mood AS ENUM ('happy','sad');
CREATE DOMAIN posint AS int CHECK (VALUE > 0);
CREATE DOMAIN lsn_d AS text;
CREATE TYPE addr AS (street text, num int);
CREATE SEQUENCE sq;
CREATE TABLE lt (i2 smallint, i4 int, i8 bigint, n numeric, n2 numeric(5,2), f4 real, f8 double precision, b boolean, t text, vc varchar(3), c char(3), d date, ti time, tz timetz, ts timestamp, tsz timestamptz, iv interval, u uuid, j json, jb jsonb, ip inet, cd cidr, mac macaddr, bi bit(3), vb varbit, by bytea, ia int[], ta text[], m mood, dm posint, r int4range, cp addr, o oid, rc regclass, mo money, p point, x xml, nm name, ch "char", l lsn_d, tsq tsquery, tsv tsvector);
CREATE TABLE t(a int, b text, c int, d numeric(10,2), j jsonb, x xml, ts timestamptz, f float8, arr int[]);
CREATE TABLE tc() INHERITS (t);
CREATE TABLE u(a int PRIMARY KEY, b text UNIQUE, z int);
CREATE SCHEMA s2;
CREATE TABLE s2.t(a int, q text);
CREATE TABLE "Mixed"("Col" int, "select" text);
CREATE TABLE geo(bx box, ls lseg);
CREATE TABLE ta OF addr;
CREATE FUNCTION ft(t) RETURNS int LANGUAGE sql AS 'SELECT $1.a';
