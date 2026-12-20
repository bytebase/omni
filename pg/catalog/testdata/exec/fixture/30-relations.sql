-- Relations: one representative of each kind, each with the columns a and
-- b where the kind has columns, and the objects a precondition needs. No
-- object carries a dependent another case would meet: a dependent is built
-- by the case that asks about it.
CREATE TABLE rel.t_plain (a integer, b text);

CREATE TABLE rel.t_partitioned (a integer, b text, k integer) PARTITION BY RANGE (k);
CREATE TABLE rel.t_partition PARTITION OF rel.t_partitioned FOR VALUES FROM (0) TO (100);

CREATE TABLE rel.t_inh_parent (a integer, b text);
CREATE TABLE rel.t_inh_child () INHERITS (rel.t_inh_parent);

CREATE TABLE rel.t_typed OF ty.ty_comp;

CREATE TABLE rel.t_view_base (a integer, b text);
CREATE VIEW rel.v_plain AS SELECT a, b FROM rel.t_view_base;

CREATE TABLE rel.t_mv_base (a integer, b text);
CREATE MATERIALIZED VIEW rel.mv_plain AS SELECT a, b FROM rel.t_mv_base;

CREATE SEQUENCE rel.seq_plain;

CREATE TABLE rel.t_index_base (a integer, b text);
CREATE INDEX i_plain ON rel.t_index_base (a);

CREATE TABLE rel.t_pindex_base (a integer, b text, k integer) PARTITION BY RANGE (k);
CREATE INDEX pi_plain ON rel.t_pindex_base (a);

CREATE FOREIGN DATA WRAPPER fdw_plain;
CREATE SERVER srv_plain FOREIGN DATA WRAPPER fdw_plain;
CREATE FOREIGN TABLE rel.ft_plain (a integer, b text) SERVER srv_plain;

-- A foreign key's target: a and b are unique, c is not.
CREATE TABLE rel.t_fk_target (a integer UNIQUE, b text UNIQUE, c integer);

-- A column with a default.
CREATE TABLE rel.t_default (a integer, b text DEFAULT 'x');

-- What name resolution finds instead.
CREATE TABLE shadow.t_plain (a integer, b text);
CREATE TABLE nameres.pg_class (a integer, b text);
