-- CREATE TABLE ... PARTITION BY and PARTITION OF (create_partitions.tsv): a
-- parent of each strategy keyed on more than one column, with a partition; a
-- parent keyed on expressions with a collation and an operator class; and a
-- parent carrying what a partition inherits: a default, a not-null, a check,
-- a unique key, a foreign key, an index and a row trigger. None depends on
-- an object of another fixture file: the foreign key's target and the
-- trigger function are their own.
CREATE TABLE rel.t_cp_range (a integer, b text, k integer) PARTITION BY RANGE (a, k);
CREATE TABLE rel.t_cp_range_1 PARTITION OF rel.t_cp_range FOR VALUES FROM (0, 0) TO (10, 0);

CREATE TABLE rel.t_cp_list (a integer, b text, k integer) PARTITION BY LIST (b);
CREATE TABLE rel.t_cp_list_1 PARTITION OF rel.t_cp_list FOR VALUES IN ('x', NULL);

CREATE TABLE rel.t_cp_hash (a integer, b text, k integer) PARTITION BY HASH (a, b);
CREATE TABLE rel.t_cp_hash_1 PARTITION OF rel.t_cp_hash FOR VALUES WITH (MODULUS 4, REMAINDER 0);

CREATE TABLE rel.t_cp_expr (a integer, b text, k integer)
    PARTITION BY RANGE ((a + k), lower(b) COLLATE "C" text_pattern_ops);

CREATE FUNCTION fn.f_cp_trigger() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RETURN NEW; END $$;
CREATE TABLE rel.t_cp_fk_target (a integer PRIMARY KEY);
CREATE TABLE rel.t_cp_parent (a integer NOT NULL DEFAULT 1, b text, k integer,
    CONSTRAINT ck_cp_b CHECK (b <> ''),
    CONSTRAINT uq_cp_ak UNIQUE (a, k),
    CONSTRAINT fk_cp_a FOREIGN KEY (a) REFERENCES rel.t_cp_fk_target (a))
    PARTITION BY RANGE (k);
CREATE INDEX i_cp_parent_b ON rel.t_cp_parent (b) WHERE b IS NOT NULL;
CREATE TRIGGER trg_cp_parent AFTER INSERT ON rel.t_cp_parent
    FOR EACH ROW WHEN (NEW.a > 0) EXECUTE FUNCTION fn.f_cp_trigger();
