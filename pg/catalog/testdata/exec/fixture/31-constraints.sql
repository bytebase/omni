-- Constraints: the tables ADD, VALIDATE and DROP CONSTRAINT act on, each
-- holding the constraints its cases name, and the foreign keys' targets.
-- Every constraint is named, so a case can name it (rel.t_check.ck_a).

-- A foreign key's target, referenced by its primary key; t_fk and
-- t_not_valid reference it, so dropping its key meets their foreign keys.
CREATE TABLE rel.t_fk_pk_target (a integer PRIMARY KEY, b text);

-- One table for each kind of constraint a DROP CONSTRAINT drops.
CREATE TABLE rel.t_check (a integer, b text, CONSTRAINT ck_a CHECK (a > 0));
CREATE TABLE rel.t_unique (a integer, b text, CONSTRAINT uq_a UNIQUE (a));
CREATE TABLE rel.t_pk (a integer, b text, CONSTRAINT pk_a PRIMARY KEY (a));
CREATE TABLE rel.t_exclude (a integer, b text, CONSTRAINT ex_a EXCLUDE (a WITH =));
CREATE TABLE rel.t_fk (a integer, b text, CONSTRAINT fk_a FOREIGN KEY (a) REFERENCES rel.t_fk_pk_target (a));

-- Constraints added NOT VALID, which VALIDATE CONSTRAINT checks.
CREATE TABLE rel.t_not_valid (a integer, b text);
ALTER TABLE rel.t_not_valid ADD CONSTRAINT ck_a CHECK (a > 0) NOT VALID;
ALTER TABLE rel.t_not_valid ADD CONSTRAINT fk_a FOREIGN KEY (a) REFERENCES rel.t_fk_pk_target (a) NOT VALID;

-- An inheritance tree whose child inherits a CHECK constraint, valid and
-- not.
CREATE TABLE rel.t_check_parent (a integer, b text, CONSTRAINT ck_a CHECK (a > 0));
CREATE TABLE rel.t_check_child () INHERITS (rel.t_check_parent);
ALTER TABLE rel.t_check_parent ADD CONSTRAINT ck_nv CHECK (a < 1000) NOT VALID;

-- A partitioned table whose partition inherits a CHECK constraint and a
-- foreign key.
CREATE TABLE rel.t_check_partitioned (a integer, b text, k integer, CONSTRAINT ck_a CHECK (a > 0),
  CONSTRAINT fk_a FOREIGN KEY (a) REFERENCES rel.t_fk_pk_target (a)) PARTITION BY RANGE (k);
CREATE TABLE rel.t_check_partition PARTITION OF rel.t_check_partitioned FOR VALUES FROM (0) TO (100);

-- A foreign table's CHECK constraint.
CREATE FOREIGN TABLE rel.ft_check (a integer, b text, CONSTRAINT ck_a CHECK (a > 0)) SERVER srv_plain;
ALTER FOREIGN TABLE rel.ft_check ADD CONSTRAINT ck_nv CHECK (a < 1000) NOT VALID;
