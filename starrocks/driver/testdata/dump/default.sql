--
-- Table structure for `aggregate_keys`
--
CREATE TABLE `aggregate_keys` (
  `k` int(11) NOT NULL,
  `s` int(11) SUM NULL,
  `m` int(11) MAX NULL,
  `r` varchar(10) REPLACE NULL
) ENGINE=OLAP
AGGREGATE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 2
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `aggregate_types`
--
CREATE TABLE `aggregate_types` (
  `k` int(11) NOT NULL,
  `h` hll HLL_UNION NULL,
  `b` bitmap BITMAP_UNION NULL,
  `p` percentile PERCENTILE_UNION NULL,
  `r` int(11) REPLACE_IF_NOT_NULL NULL
) ENGINE=OLAP
AGGREGATE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `automatic_lists`
--
CREATE TABLE `automatic_lists` (
  `r` varchar(10) NOT NULL,
  `d` date NOT NULL
) ENGINE=OLAP
DUPLICATE KEY(`r`)
PARTITION BY (`r`,`d`)
DISTRIBUTED BY HASH(`r`) BUCKETS 1
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `column_lists`
--
CREATE TABLE `column_lists` (
  `a` int(11) NOT NULL,
  `r` varchar(10) NOT NULL
) ENGINE=OLAP
DUPLICATE KEY(`a`)
PARTITION BY LIST(`a`,`r`) (
  PARTITION `p1` VALUES IN (('1', 'x'), ('2', 'y"z'))
)
DISTRIBUTED BY HASH(`a`) BUCKETS 2
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `column_shapes`
--
CREATE TABLE `column_shapes` (
  `k` int(11) NOT NULL,
  `quoted_null` varchar(50) NULL DEFAULT "NULL",
  `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP",
  `quoted_call` varchar(50) NULL DEFAULT "uuid()",
  `call` varchar(50) NULL DEFAULT (uuid()),
  `now` datetime NULL DEFAULT CURRENT_TIMESTAMP,
  `empty` varchar(50) NULL DEFAULT "",
  `escaped` varchar(20) NULL DEFAULT "a'b\\c\"d",
  `nested` struct<a int(11), b array<varchar(65533)>> NULL,
  `pairs` map<int(11),varchar(65533)> NULL,
  `amount` decimal(38, 9) NULL DEFAULT "1.5",
  `large` largeint(40) NULL,
  `raw` varbinary NULL,
  `flag` boolean NULL DEFAULT "true",
  `order` int(11) NULL COMMENT "a\\b\"c
d"
) ENGINE=OLAP
DUPLICATE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `duplicate_keys`
--
CREATE TABLE `duplicate_keys` (
  `k` int(11) NOT NULL COMMENT "key column",
  `v` varchar(20) NULL COMMENT "a value",
  `d` datetime NULL,
  `w` bigint(20) NULL AS `k` + 1,
  INDEX `duplicate_keys_v` (`v`) USING NGRAMBF("bloom_filter_fpp" = "0.05", "case_sensitive" = "true", "gram_num" = "2")
) ENGINE=OLAP
DUPLICATE KEY(`k`)
COMMENT "duplicate key table"
DISTRIBUTED BY HASH(`k`) BUCKETS 3
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `dynamic_partitions`
--
CREATE TABLE `dynamic_partitions` (
  `d` date NOT NULL,
  `v` int(11) NULL
) ENGINE=OLAP
UNIQUE KEY(`d`)
PARTITION BY RANGE(`d`) (
  PARTITION `p20261230` VALUES [("2026-12-30"), ("2026-12-31")),
  PARTITION `p20261231` VALUES [("2026-12-31"), ("2027-01-01")),
  PARTITION `p20270101` VALUES [("2027-01-01"), ("2027-01-02"))
)
DISTRIBUTED BY HASH(`d`)
PROPERTIES (
  "compression" = "LZ4",
  "dynamic_partition.buckets" = "2",
  "dynamic_partition.enable" = "true",
  "dynamic_partition.end" = "2",
  "dynamic_partition.history_partition_num" = "0",
  "dynamic_partition.prefix" = "p",
  "dynamic_partition.start" = "-2",
  "dynamic_partition.time_unit" = "DAY",
  "dynamic_partition.time_zone" = "Etc/UTC",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `expression_partitions`
--
CREATE TABLE `expression_partitions` (
  `d` date NOT NULL,
  `k` int(11) NULL
) ENGINE=OLAP
DUPLICATE KEY(`d`)
PARTITION BY date_trunc('month', d)
DISTRIBUTED BY HASH(`d`) BUCKETS 1
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `external_mysql`
--
CREATE EXTERNAL TABLE `external_mysql` (
  `a` int(11) NULL,
  `b` varchar(20) NULL
) ENGINE=MYSQL
COMMENT "elsewhere"
PROPERTIES (
  "database" = "d",
  "host" = "h",
  "password" = "",
  "port" = "3306",
  "table" = "t",
  "user" = "u"
);

--
-- Table structure for `list_partitions`
--
CREATE TABLE `list_partitions` (
  `k` int(11) NOT NULL,
  `v` int(11) NULL
) ENGINE=OLAP
DUPLICATE KEY(`k`)
PARTITION BY LIST(`k`) (
  PARTITION `p1` VALUES IN ('1', '2'),
  PARTITION `p2` VALUES IN ('3')
)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `materialized_view_base`
--
CREATE TABLE `materialized_view_base` (
  `k` int(11) NOT NULL,
  `v` int(11) NULL
) ENGINE=OLAP
DUPLICATE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `no_ranges`
--
CREATE TABLE `no_ranges` (
  `d` date NOT NULL
) ENGINE=OLAP
DUPLICATE KEY(`d`)
PARTITION BY RANGE(`d`) ()
DISTRIBUTED BY HASH(`d`) BUCKETS 2
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `open_range`
--
CREATE TABLE `open_range` (
  `d` date NOT NULL
) ENGINE=OLAP
DUPLICATE KEY(`d`)
PARTITION BY RANGE(`d`) (
  PARTITION `p0` VALUES [("0000-01-01"), ("2025-01-01")),
  PARTITION `p1` VALUES [("2025-01-01"), (MAXVALUE))
)
DISTRIBUTED BY HASH(`d`) BUCKETS 2
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `primary_keys`
--
CREATE TABLE `primary_keys` (
  `a` int(11) NOT NULL,
  `b` int(11) NOT NULL,
  `c` int(11) NULL,
  `doubled` bigint(20) NULL AS a * 2 COMMENT "g",
  `label` varchar(65533) NULL AS concat('x"y', CAST(a AS VARCHAR(65533))),
  INDEX `primary_keys_b` (`b`) USING BITMAP COMMENT "ic\"x"
) ENGINE=OLAP
PRIMARY KEY(`a`, `b`)
DISTRIBUTED BY HASH(`a`) BUCKETS 2
ORDER BY(`c`, `b`)
PROPERTIES (
  "compression" = "LZ4",
  "enable_persistent_index" = "true",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `random_buckets`
--
CREATE TABLE `random_buckets` (
  `k` int(11) NULL
) ENGINE=OLAP
DUPLICATE KEY(`k`)
DISTRIBUTED BY RANDOM
PROPERTIES (
  "bucket_size" = "4294967296",
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1",
  "storage_medium" = "HDD"
);

--
-- Table structure for `range_partitions`
--
CREATE TABLE `range_partitions` (
  `d` date NOT NULL,
  `v` int(11) NULL
) ENGINE=OLAP
DUPLICATE KEY(`d`)
PARTITION BY RANGE(`d`) (
  PARTITION `p2025` VALUES [("2025-01-01"), ("2026-01-01")),
  PARTITION `p2026` VALUES [("2026-01-01"), ("2027-01-01"))
)
DISTRIBUTED BY HASH(`d`) BUCKETS 1
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- Table structure for `unique_keys`
--
CREATE TABLE `unique_keys` (
  `k` int(11) NOT NULL,
  `v` int(11) NULL,
  `g` bigint(20) NOT NULL AUTO_INCREMENT
) ENGINE=OLAP
UNIQUE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 2
PROPERTIES (
  "compression" = "LZ4",
  "fast_schema_evolution" = "true",
  "replicated_storage" = "true",
  "replication_num" = "1"
);

--
-- View structure for `cyc_parent`
--
CREATE VIEW `cyc_parent` (`k`) SECURITY NONE AS WITH `cyc_child` (`k`) AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k`
FROM `cyc_child`;

--
-- Materialized view structure for `indexed_mv`
--
CREATE MATERIALIZED VIEW `indexed_mv` (`d`, `w` COMMENT "a word", INDEX `by_day` (`d`) USING BITMAP COMMENT "days", INDEX `by_word` (`w`) USING NGRAMBF)
DISTRIBUTED BY RANDOM
REFRESH DEFERRED MANUAL
PROPERTIES (
  "replicated_storage" = "true",
  "replication_num" = "1",
  "storage_medium" = "HDD"
)
AS SELECT `open_range`.`d`, CAST(`open_range`.`d` AS VARCHAR(20)) AS `w`
FROM `omni_dump_corpus`.`open_range`;

--
-- View structure for `invoker_view`
--
CREATE VIEW `invoker_view` (`a` COMMENT "it's \"a\" \\ key", `b`)
COMMENT "reads as its \"reader\"" SECURITY INVOKER AS SELECT `omni_dump_corpus`.`duplicate_keys`.`k`, concat(`omni_dump_corpus`.`duplicate_keys`.`v`, 'q\'x\\y') AS `concat(v, 'q\'x\\y')`
FROM `omni_dump_corpus`.`duplicate_keys`;

--
-- Materialized view structure for `partitioned_mv`
--
CREATE MATERIALIZED VIEW `partitioned_mv` (`d`)
COMMENT "
REFRESH NOTHING"
PARTITION BY (date_trunc('month', `d`))
DISTRIBUTED BY RANDOM
ORDER BY(`d`)
REFRESH DEFERRED MANUAL
PROPERTIES (
  "replicated_storage" = "true",
  "replication_num" = "1",
  "storage_medium" = "HDD"
)
AS SELECT `open_range`.`d`
FROM `omni_dump_corpus`.`open_range`;

--
-- Materialized view structure for `scheduled_mv`
--
CREATE MATERIALIZED VIEW `scheduled_mv` (`k`, `m`)
COMMENT "refreshed daily"
DISTRIBUTED BY HASH(`k`) BUCKETS 1
REFRESH ASYNC START("2030-01-01 00:00:00") EVERY(INTERVAL 1 DAY)
PROPERTIES (
  "replicated_storage" = "true",
  "replication_num" = "1",
  "storage_medium" = "HDD"
)
AS SELECT `materialized_view_base`.`k`, max(`materialized_view_base`.`v`) AS `m`
FROM `omni_dump_corpus`.`materialized_view_base`
GROUP BY `materialized_view_base`.`k`;

--
-- Materialized view structure for `z_parent_mv`
--
CREATE MATERIALIZED VIEW `z_parent_mv` (`k`, `s`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
REFRESH MANUAL
PROPERTIES (
  "replicated_storage" = "true",
  "replication_num" = "1",
  "storage_medium" = "HDD"
)
AS SELECT `materialized_view_base`.`k`, sum(`materialized_view_base`.`v`) AS `s`
FROM `omni_dump_corpus`.`materialized_view_base`
GROUP BY `materialized_view_base`.`k`;

--
-- View structure for `z_parent_view`
--
CREATE VIEW `z_parent_view` (`k`, `v`) SECURITY NONE AS SELECT `omni_dump_corpus`.`materialized_view_base`.`k`, `omni_dump_corpus`.`materialized_view_base`.`v`
FROM `omni_dump_corpus`.`materialized_view_base`;

--
-- Materialized view structure for `a_child_mv`
--
CREATE MATERIALIZED VIEW `a_child_mv` (`k`, `s2`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
REFRESH MANUAL
PROPERTIES (
  "replicated_storage" = "true",
  "replication_num" = "1",
  "storage_medium" = "HDD"
)
AS SELECT `z_parent_mv`.`k`, sum(`z_parent_mv`.`s`) AS `s2`
FROM `omni_dump_corpus`.`z_parent_mv`
GROUP BY `z_parent_mv`.`k`;

--
-- View structure for `a_child_view`
--
CREATE VIEW `a_child_view` (`k`) SECURITY NONE AS SELECT `omni_dump_corpus`.`z_parent_view`.`k`
FROM `omni_dump_corpus`.`z_parent_view`;

--
-- View structure for `aa_union_view`
--
CREATE VIEW `aa_union_view` (`k`) SECURITY NONE AS (SELECT `omni_dump_corpus`.`z_parent_view`.`k`
FROM `omni_dump_corpus`.`z_parent_view`) UNION ALL (SELECT `omni_dump_corpus`.`z_parent_view`.`k`
FROM `omni_dump_corpus`.`z_parent_view`);

--
-- View structure for `ab_cte_view`
--
CREATE VIEW `ab_cte_view` (`k`) SECURITY NONE AS WITH `c` (`k`) AS (SELECT `omni_dump_corpus`.`z_parent_view`.`k`
FROM `omni_dump_corpus`.`z_parent_view`) SELECT `c`.`k`
FROM `c`;

--
-- View structure for `ac_subquery_view`
--
CREATE VIEW `ac_subquery_view` (`k`) SECURITY NONE AS SELECT (SELECT max(`omni_dump_corpus`.`z_parent_view`.`k`) AS `max(k)`
FROM `omni_dump_corpus`.`z_parent_view`) AS `k`;

--
-- View structure for `b_mv_view`
--
CREATE VIEW `b_mv_view` (`k`, `s`) SECURITY NONE AS SELECT `omni_dump_corpus`.`z_parent_mv`.`k`, `omni_dump_corpus`.`z_parent_mv`.`s`
FROM `omni_dump_corpus`.`z_parent_mv`;

--
-- View structure for `cyc_child`
--
CREATE VIEW `cyc_child` (`k`) SECURITY NONE AS SELECT `omni_dump_corpus`.`cyc_parent`.`k`
FROM `omni_dump_corpus`.`cyc_parent`;

--
-- Materialized view structure for `mv_on_view`
--
CREATE MATERIALIZED VIEW `mv_on_view` (`k`, `s`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
REFRESH MANUAL
PROPERTIES (
  "replicated_storage" = "true",
  "replication_num" = "1",
  "storage_medium" = "HDD"
)
AS SELECT `z_parent_view`.`k`, sum(`z_parent_view`.`v`) AS `s`
FROM `omni_dump_corpus`.`z_parent_view`
GROUP BY `z_parent_view`.`k`;

