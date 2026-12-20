-- Constraints PostgreSQL 18 adds: named not-null constraints, temporal keys
-- (WITHOUT OVERLAPS and PERIOD) and NOT ENFORCED constraints.

-- A not-null constraint added NOT VALID, which VALIDATE CONSTRAINT checks.
-- The one DROP CONSTRAINT drops, rel.t_not_null's nn_a, is in 32-relstate.sql.
CREATE TABLE rel.t_nn_not_valid (a integer, b text);
ALTER TABLE rel.t_nn_not_valid ADD CONSTRAINT nn_a NOT NULL a NOT VALID;

-- A temporal primary key, which a foreign key with PERIOD references, and
-- a table with the same columns to reference it from.
CREATE TABLE rel.t_temporal (id int4range, valid_at daterange, CONSTRAINT t_temporal_pk PRIMARY KEY (id, valid_at WITHOUT OVERLAPS));
CREATE TABLE rel.t_temporal_ref (id int4range, valid_at daterange);

-- Constraints that are NOT ENFORCED, which VALIDATE CONSTRAINT refuses.
CREATE TABLE rel.t_not_enforced (a integer, b text, CONSTRAINT ck_a CHECK (a > 0) NOT ENFORCED,
  CONSTRAINT fk_a FOREIGN KEY (a) REFERENCES rel.t_fk_pk_target (a) NOT ENFORCED);
