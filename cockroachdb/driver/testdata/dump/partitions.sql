-- Partitioned by a column that does not begin the key, which only this setting
-- lets a session create.
SET experimental_enable_implicit_column_partitioning = true;
CREATE TABLE app.parted_all (id INT8 PRIMARY KEY, region STRING NOT NULL, n INT8, INDEX (n), UNIQUE (n))
    PARTITION ALL BY LIST (region) (PARTITION eu VALUES IN ('eu'), PARTITION rest VALUES IN (DEFAULT));
CREATE TABLE app.parted_index (id INT8 PRIMARY KEY, region STRING NOT NULL, n INT8,
    INDEX parted_index_n_idx (n) PARTITION BY LIST (region) (PARTITION eu VALUES IN ('eu')));
CREATE TABLE app.parted_keyless (n INT8) PARTITION ALL BY RANGE (n) (PARTITION low VALUES FROM (MINVALUE) TO (100));
