-- Partitions: a table and a foreign table ready to attach to
-- rel.t_partitioned, a partitioned table of each other strategy with a
-- partition, one with a default partition, and a partitioned index built ON
-- ONLY its table, which its partition's index can be attached to.
CREATE TABLE rel.t_attach (a integer, b text, k integer);
CREATE FOREIGN TABLE rel.ft_attach (a integer, b text, k integer) SERVER srv_plain;

CREATE TABLE rel.t_list_parted (a integer, b text, k integer) PARTITION BY LIST (k);
CREATE TABLE rel.t_list_part PARTITION OF rel.t_list_parted FOR VALUES IN (1, 2);

CREATE TABLE rel.t_hash_parted (a integer, b text, k integer) PARTITION BY HASH (k);
CREATE TABLE rel.t_hash_part PARTITION OF rel.t_hash_parted FOR VALUES WITH (MODULUS 4, REMAINDER 0);

CREATE TABLE rel.t_default_parted (a integer, b text, k integer) PARTITION BY RANGE (k);
CREATE TABLE rel.t_default_parted_1 PARTITION OF rel.t_default_parted FOR VALUES FROM (0) TO (100);
CREATE TABLE rel.t_default_part PARTITION OF rel.t_default_parted DEFAULT;

-- Built after the partition, the ON ONLY index is invalid until the
-- partition's index is attached.
CREATE TABLE rel.t_pidx_parted (a integer, b text, k integer) PARTITION BY RANGE (k);
CREATE TABLE rel.t_pidx_part PARTITION OF rel.t_pidx_parted FOR VALUES FROM (0) TO (100);
CREATE INDEX i_pidx_part ON rel.t_pidx_part (a);
CREATE INDEX pi_only ON ONLY rel.t_pidx_parted (a);
-- A table partitioned by a composite type, whose bound values are row
-- expressions, and a table ready to attach to it. The type is their own:
-- a column of ty.ty_comp would refuse ALTER TYPE ty.ty_comp's cases.
CREATE TYPE ty.ty_comp_key AS (a integer, b text);
CREATE TABLE rel.t_comp_parted (c ty.ty_comp_key, k integer) PARTITION BY LIST (c);
CREATE TABLE rel.t_comp_attach (c ty.ty_comp_key, k integer);
