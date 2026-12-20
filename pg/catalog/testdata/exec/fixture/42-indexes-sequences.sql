-- Indexes and sequences (cases/indexes_sequences.tsv): a table with a
-- column for each core index access method's default operator classes and
-- for the operator lookups an exclusion constraint refuses, and a table
-- whose identity column owns a sequence ALTER SEQUENCE can name. Neither
-- depends on another fixture object.
CREATE TABLE rel.t_ix_types (a integer, b text, r int4range, p point, v tsvector, arr integer[], bx box, ch character(3), tm time);
CREATE TABLE rel.t_sq_identity (a integer GENERATED ALWAYS AS IDENTITY, b text);
