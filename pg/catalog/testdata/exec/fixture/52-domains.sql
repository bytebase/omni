-- Domains: the states ALTER DOMAIN's cases change and CREATE DOMAIN's name
-- collides with. Every domain here is over a built-in type and nothing of
-- the fixture depends on it, so no existing object gains a dependent.

-- A domain with a default, which DROP DEFAULT drops.
CREATE DOMAIN ty.d_dm_default AS integer DEFAULT 1;

-- A NOT NULL domain, which DROP NOT NULL changes. From 17 its not-null
-- constraint is a pg_constraint row named nn_dm; before 17 the name is
-- dropped and only pg_type.typnotnull holds it.
CREATE DOMAIN ty.d_dm_not_null AS integer CONSTRAINT nn_dm NOT NULL;

-- A domain with a check constraint, which DROP CONSTRAINT drops, and its
-- namesake in shadow without one, which name resolution finds first.
CREATE DOMAIN ty.d_dm_checked AS integer CONSTRAINT ck_dm CHECK (VALUE > 0);
CREATE DOMAIN shadow.d_dm_checked AS integer;

-- A domain with a check constraint added NOT VALID, which VALIDATE
-- CONSTRAINT validates.
CREATE DOMAIN ty.d_dm_not_valid AS integer;
ALTER DOMAIN ty.d_dm_not_valid ADD CONSTRAINT ck_dm_not_valid CHECK (VALUE > 0) NOT VALID;

-- The domain a created domain's name collides with (swaps.tsv), and so its
-- array type _d_dm_taken, which CREATE DOMAIN renames out of the way.
CREATE DOMAIN ty.d_dm_taken AS integer;

-- A domain over a composite type of this file's own, whose default SET
-- DEFAULT coerces a row to.
CREATE TYPE ty.ty_dm_pair AS (a integer, b text);
CREATE DOMAIN ty.d_dm_pair AS ty.ty_dm_pair;
