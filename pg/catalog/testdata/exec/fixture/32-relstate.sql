-- Relation state: the constraints ALTER CONSTRAINT names. An index or a
-- constraint only one case needs is built by that case's setup.

-- What this file's foreign keys reference, so that no existing object
-- gains a dependent.
CREATE TABLE rel.t_fk_referenced (a integer PRIMARY KEY);

-- A foreign key and a check constraint on a plain table.
CREATE TABLE rel.t_fk_source (a integer, b text,
    CONSTRAINT fk_a FOREIGN KEY (a) REFERENCES rel.t_fk_referenced (a),
    CONSTRAINT ck_a CHECK (a > 0));

-- A foreign key on a partitioned table, which its partition holds as a
-- constraint derived from it.
CREATE TABLE rel.t_fk_partitioned (a integer, b text, k integer,
    CONSTRAINT fk_a FOREIGN KEY (a) REFERENCES rel.t_fk_referenced (a))
    PARTITION BY RANGE (k);
CREATE TABLE rel.t_fk_partition PARTITION OF rel.t_fk_partitioned FOR VALUES FROM (0) TO (100);

-- A named NOT NULL constraint, a pg_constraint row from 18.
CREATE TABLE rel.t_not_null (a integer CONSTRAINT nn_a NOT NULL, b text);
