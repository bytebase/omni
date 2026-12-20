-- Extensions (cases/extensions.tsv): CREATE EXTENSION, ALTER EXTENSION
-- UPDATE, ADD and DROP, and SET SCHEMA. Every contrib extension but
-- postgres_fdw and file_fdw is this file's. What it makes lives in ext and
-- ext_dest; it depends on nothing of another file, and nothing of another
-- file depends on it.
CREATE SCHEMA ext;

-- The schema SET SCHEMA moves an extension to.
CREATE SCHEMA ext_dest;

-- The representative extension: nothing depends on it and no case alters it.
CREATE EXTENSION tablefunc SCHEMA ext;

-- An extension at an old version, which ALTER EXTENSION UPDATE moves on:
-- hstore has an install script for 1.4 and update scripts from it on every
-- release.
CREATE EXTENSION hstore SCHEMA ext VERSION '1.4';

-- A relocatable extension whose members all live in its schema, which SET
-- SCHEMA moves.
CREATE EXTENSION fuzzystrmatch SCHEMA ext;

-- The extension ADD adds objects to and DROP drops its members from: seg
-- has a type, functions, operators, an operator class and its family.
CREATE EXTENSION seg SCHEMA ext;
