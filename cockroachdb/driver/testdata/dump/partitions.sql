-- What TestDump adds to corpus.sql: partitions, which 24.1 creates only with an
-- enterprise license.
CREATE TABLE app.parted (
    region STRING,
    id INT8,
    PRIMARY KEY (region, id),
    INDEX parted_id_idx (id) PARTITION BY RANGE (id) (PARTITION low VALUES FROM (MINVALUE) TO (100))
) PARTITION BY LIST (region) (
    PARTITION eu VALUES IN ('eu') PARTITION BY RANGE (id) (PARTITION eu_low VALUES FROM (MINVALUE) TO (100)),
    PARTITION rest VALUES IN (DEFAULT)
) WITH (exclude_data_from_backup = true);
