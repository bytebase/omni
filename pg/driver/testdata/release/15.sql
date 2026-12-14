-- What PostgreSQL 15 added: NULLS NOT DISTINCT keys and indexes, a view's
-- security_invoker, ON DELETE SET NULL of a column list, unlogged
-- sequences, and a numeric of negative scale.
CREATE SCHEMA r15;
CREATE TABLE r15.keys (a int, b int, CONSTRAINT keys_ab UNIQUE NULLS NOT DISTINCT (a, b));
CREATE UNIQUE INDEX keys_b ON r15.keys (b) NULLS NOT DISTINCT;
CREATE VIEW r15.invoker WITH (security_invoker = true) AS SELECT a FROM r15.keys;
CREATE TABLE r15.parent (id int PRIMARY KEY, tenant int, UNIQUE (tenant, id));
CREATE TABLE r15.child (
    id int, tenant int, parent_id int,
    CONSTRAINT child_parent_fk FOREIGN KEY (tenant, parent_id) REFERENCES r15.parent (tenant, id) ON DELETE SET NULL (parent_id)
);
CREATE UNLOGGED SEQUENCE r15.useq;
CREATE TABLE r15.money (amount numeric(5, -2));
