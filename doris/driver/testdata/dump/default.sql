--
-- Table structure for `aggregate_keys`
--
CREATE TABLE `aggregate_keys` (
  `k` int NOT NULL,
  `s` int SUM NULL,
  `m` int MAX NULL,
  `r` varchar(10) REPLACE NULL
) ENGINE=OLAP
AGGREGATE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 2
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `aggregate_types`
--
CREATE TABLE `aggregate_types` (
  `k` int NOT NULL,
  `h` hll HLL_UNION NOT NULL,
  `b` bitmap BITMAP_UNION NOT NULL DEFAULT BITMAP_EMPTY,
  `q` quantile_state QUANTILE_UNION NOT NULL,
  `r` int REPLACE_IF_NOT_NULL NULL DEFAULT "1"
) ENGINE=OLAP
AGGREGATE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `auto_partitions`
--
CREATE TABLE `auto_partitions` (
  `d` date NOT NULL,
  `v` int NULL
) ENGINE=OLAP
DUPLICATE KEY(`d`)
AUTO PARTITION BY RANGE (date_trunc(`d`, 'day')) ()
DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `automatic_lists`
--
CREATE TABLE `automatic_lists` (
  `r` varchar(10) NOT NULL,
  `v` int NULL
) ENGINE=OLAP
DUPLICATE KEY(`r`)
AUTO PARTITION BY LIST (`r`) ()
DISTRIBUTED BY HASH(`r`) BUCKETS 1
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `column_lists`
--
CREATE TABLE `column_lists` (
  `a` int NOT NULL,
  `r` varchar(10) NOT NULL
) ENGINE=OLAP
DUPLICATE KEY(`a`)
PARTITION BY LIST (`a`, `r`) (
  PARTITION `p1` VALUES IN (("1", "x"),("2", "y z"))
)
DISTRIBUTED BY HASH(`a`) BUCKETS 2
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `column_shapes`
--
CREATE TABLE `column_shapes` (
  `k` int NOT NULL,
  `quoted_null` varchar(50) NULL DEFAULT "NULL",
  `quoted_now` varchar(50) NULL DEFAULT "CURRENT_TIMESTAMP",
  `quoted_call` varchar(50) NULL DEFAULT "uuid()",
  `today` date NULL DEFAULT CURRENT_DATE,
  `empty` varchar(50) NULL DEFAULT "",
  `escaped` varchar(20) NULL DEFAULT 'a\'b\\c"d',
  `nested` struct<a:int,b:array<text>> NULL,
  `pairs` map<int,text> NULL,
  `amount` decimal(38,9) NULL DEFAULT "1.5",
  `large` largeint NULL DEFAULT "1",
  `flag` boolean NULL DEFAULT "true",
  `body` text NULL,
  `doc` variant NULL,
  `order` int NULL COMMENT "ab\"c''
d",
  INDEX `body_words` (`body`) USING INVERTED PROPERTIES("lower_case" = "true", "parser" = "english", "support_phrase" = "true") COMMENT "ic\"x''y"
) ENGINE=OLAP
DUPLICATE KEY(`k`)
COMMENT "it''s \"a\" \\ table"
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "bloom_filter_columns" = "quoted_null",
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `commented_default`
--
CREATE TABLE `commented_default` (
  `k` int NOT NULL,
  `v` varchar(20) NULL DEFAULT 'q"q' COMMENT "a \"default\"",
  `w` varchar(20) NULL DEFAULT "plain" COMMENT "late",
  `x` varchar(40) NULL DEFAULT 'a" COMMENT "b',
  `y` varchar(40) NULL DEFAULT "it's \"q\"",
  `z` varchar(40) NULL DEFAULT "back\\slash",
  `b` varchar(40) NULL DEFAULT 'it''s "b"',
  `d` varchar(40) NULL DEFAULT "it's ""d""",
  `n` varchar(60) NULL DEFAULT "one
COMMENT 'Ann's table'
two"
) ENGINE=OLAP
DUPLICATE KEY(`k`)
COMMENT "Ann's table"
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `default_lists`
--
CREATE TABLE `default_lists` (
  `a` int NOT NULL
) ENGINE=OLAP
DUPLICATE KEY(`a`)
PARTITION BY LIST (`a`) (
  PARTITION `other`,
  PARTITION `p1` VALUES IN ("1")
)
DISTRIBUTED BY HASH(`a`) BUCKETS 2
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `duplicate_keys`
--
CREATE TABLE `duplicate_keys` (
  `k` int NOT NULL COMMENT "key column",
  `v` varchar(20) NULL COMMENT "a value",
  `d` datetime NULL,
  `w` int AS ((`k` + 1)) NULL,
  INDEX `duplicate_keys_v` (`v`) USING INVERTED
) ENGINE=OLAP
DUPLICATE KEY(`k`)
COMMENT "duplicate key table"
DISTRIBUTED BY HASH(`k`) BUCKETS 3
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `dynamic_partitions`
--
CREATE TABLE `dynamic_partitions` (
  `d` date NOT NULL,
  `v` int NULL
) ENGINE=OLAP
UNIQUE KEY(`d`)
PARTITION BY RANGE(`d`) (
  PARTITION `p20261231` VALUES [('2026-12-31'), ('2027-01-01')),
  PARTITION `p20270101` VALUES [('2027-01-01'), ('2027-01-02')),
  PARTITION `p20270102` VALUES [('2027-01-02'), ('2027-01-03'))
)
DISTRIBUTED BY HASH(`d`) BUCKETS AUTO
PROPERTIES (
  "disable_auto_compaction" = "false",
  "dynamic_partition.buckets" = "2",
  "dynamic_partition.create_history_partition" = "false",
  "dynamic_partition.enable" = "true",
  "dynamic_partition.end" = "2",
  "dynamic_partition.history_partition_num" = "-1",
  "dynamic_partition.hot_partition_num" = "0",
  "dynamic_partition.prefix" = "p",
  "dynamic_partition.replication_allocation" = "tag.location.default: 1",
  "dynamic_partition.reserved_history_periods" = "NULL",
  "dynamic_partition.start" = "-2",
  "dynamic_partition.storage_policy" = "",
  "dynamic_partition.time_unit" = "DAY",
  "dynamic_partition.time_zone" = "Etc/UTC",
  "enable_mow_light_delete" = "false",
  "enable_single_replica_compaction" = "false",
  "enable_unique_key_merge_on_write" = "true",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `identities`
--
CREATE TABLE `identities` (
  `k` bigint NOT NULL AUTO_INCREMENT(100),
  `stamped` datetime(3) NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
  `updated` datetime NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=OLAP
UNIQUE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_mow_light_delete" = "false",
  "enable_single_replica_compaction" = "false",
  "enable_unique_key_merge_on_write" = "true",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `list_partitions`
--
CREATE TABLE `list_partitions` (
  `k` int NOT NULL,
  `v` int NULL
) ENGINE=OLAP
DUPLICATE KEY(`k`)
PARTITION BY LIST (`k`) (
  PARTITION `p1` VALUES IN ("1","2"),
  PARTITION `p2` VALUES IN ("3")
)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `materialized_view_base`
--
CREATE TABLE `materialized_view_base` (
  `k` int NOT NULL,
  `v` int NULL
) ENGINE=OLAP
DUPLICATE KEY(`k`)
DISTRIBUTED BY RANDOM BUCKETS 2
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `open_range`
--
CREATE TABLE `open_range` (
  `d` date NOT NULL,
  `k` int NOT NULL
) ENGINE=OLAP
DUPLICATE KEY(`d`, `k`)
PARTITION BY RANGE(`d`, `k`) (
  PARTITION `p0` VALUES [('0000-01-01', "-2147483648"), ('2025-01-01', "5")),
  PARTITION `p1` VALUES [('2025-01-01', "5"), (MAXVALUE, MAXVALUE))
)
DISTRIBUTED BY HASH(`d`) BUCKETS 2
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `select_mv_base`
--
CREATE TABLE `select_mv_base` (
  `k` int NOT NULL,
  `v` int NULL
) ENGINE=OLAP
DUPLICATE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `sync_mv_base`
--
CREATE TABLE `sync_mv_base` (
  `k` int NOT NULL,
  `v` int NULL
) ENGINE=OLAP
DUPLICATE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

--
-- Table structure for `unique_keys`
--
CREATE TABLE `unique_keys` (
  `k` int NOT NULL,
  `v` int NULL,
  `g` bigint NOT NULL AUTO_INCREMENT(1)
) ENGINE=OLAP
UNIQUE KEY(`k`)
DISTRIBUTED BY HASH(`k`) BUCKETS 2
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_mow_light_delete" = "false",
  "enable_single_replica_compaction" = "false",
  "enable_unique_key_merge_on_write" = "true",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
);

CREATE MATERIALIZED VIEW `select` AS SELECT k, max(v) AS m FROM select_mv_base GROUP BY k;

CREATE MATERIALIZED VIEW `smv_total` AS SELECT k, sum(v) AS s FROM sync_mv_base GROUP BY k;

--
-- Function structure for alias_abs(int)
--
CREATE ALIAS FUNCTION alias_abs(int) WITH PARAMETER(a) AS abs(`a`);

--
-- View structure for `af_function_view`
--
CREATE VIEW `af_function_view` (`k`)
AS SELECT `omni_dump_corpus`.`alias_abs`(`internal`.`omni_dump_corpus`.`materialized_view_base`.`k`) AS `k` FROM `internal`.`omni_dump_corpus`.`materialized_view_base`;

--
-- View structure for `commented_view`
--
CREATE VIEW `commented_view` (`a` COMMENT "it''s \"a\" \\ key", `b`)
COMMENT "a \"view\""
AS SELECT `internal`.`omni_dump_corpus`.`duplicate_keys`.`k` AS `a`, concat(`internal`.`omni_dump_corpus`.`duplicate_keys`.`v`, 'q''x\\y') AS `b` FROM `internal`.`omni_dump_corpus`.`duplicate_keys`;

--
-- View structure for `cyc_parent`
--
CREATE VIEW `cyc_parent` (`k`)
AS WITH `cyc_child` AS (SELECT 1 AS `k`) SELECT `cyc_child`.`k` AS `k` FROM cyc_child;

--
-- Materialized view structure for `partitioned_mv`
--
CREATE MATERIALIZED VIEW `partitioned_mv` (`d` COMMENT "the \"day\"", `v`)
BUILD DEFERRED REFRESH AUTO ON SCHEDULE EVERY 1 DAY STARTS "2030-01-01 00:00:00"
DUPLICATE KEY(`d`)
COMMENT "REFRESH \"nothing\""
PARTITION BY (`d`)
DISTRIBUTED BY RANDOM BUCKETS 2
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
)
AS SELECT `internal`.`omni_dump_corpus`.`dynamic_partitions`.`d`, `internal`.`omni_dump_corpus`.`dynamic_partitions`.`v` FROM `internal`.`omni_dump_corpus`.`dynamic_partitions`;

--
-- Materialized view structure for `z_parent_mv`
--
CREATE MATERIALIZED VIEW `z_parent_mv` (`k`, `s`)
BUILD DEFERRED REFRESH COMPLETE ON MANUAL
DUPLICATE KEY(`k`, `s`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
)
AS SELECT `internal`.`omni_dump_corpus`.`materialized_view_base`.`k`, sum(`internal`.`omni_dump_corpus`.`materialized_view_base`.`v`) AS `s` FROM `internal`.`omni_dump_corpus`.`materialized_view_base` GROUP BY `internal`.`omni_dump_corpus`.`materialized_view_base`.`k`;

--
-- View structure for `z_parent_view`
--
CREATE VIEW `z_parent_view` (`k`, `v`)
AS SELECT `internal`.`omni_dump_corpus`.`materialized_view_base`.`k` AS `k`, `internal`.`omni_dump_corpus`.`materialized_view_base`.`v` AS `v` FROM `internal`.`omni_dump_corpus`.`materialized_view_base`;

--
-- Materialized view structure for `a_child_mv`
--
CREATE MATERIALIZED VIEW `a_child_mv` (`k`, `s2`)
BUILD DEFERRED REFRESH COMPLETE ON MANUAL
DUPLICATE KEY(`k`, `s2`)
DISTRIBUTED BY HASH(`k`) BUCKETS 1
PROPERTIES (
  "disable_auto_compaction" = "false",
  "enable_single_replica_compaction" = "false",
  "group_commit_data_bytes" = "134217728",
  "group_commit_interval_ms" = "10000",
  "inverted_index_storage_format" = "V2",
  "is_being_synced" = "false",
  "light_schema_change" = "true",
  "min_load_replica_num" = "-1",
  "replication_allocation" = "tag.location.default: 1",
  "storage_format" = "V2",
  "storage_medium" = "hdd"
)
AS SELECT `internal`.`omni_dump_corpus`.`z_parent_mv`.`k`, sum(`internal`.`omni_dump_corpus`.`z_parent_mv`.`s`) AS `s2` FROM `internal`.`omni_dump_corpus`.`z_parent_mv` GROUP BY `internal`.`omni_dump_corpus`.`z_parent_mv`.`k`;

--
-- View structure for `a_child_view`
--
CREATE VIEW `a_child_view` (`k`)
AS SELECT `internal`.`omni_dump_corpus`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_corpus`.`z_parent_view`;

--
-- View structure for `aa_union_view`
--
CREATE VIEW `aa_union_view` (`k`)
AS SELECT `internal`.`omni_dump_corpus`.`z_parent_view`.`k` AS `k` FROM `internal`.`omni_dump_corpus`.`z_parent_view` UNION ALL SELECT `internal`.`omni_dump_corpus`.`z_parent_view`.`k` FROM `internal`.`omni_dump_corpus`.`z_parent_view`;

--
-- View structure for `ab_cte_view`
--
CREATE VIEW `ab_cte_view` (`k`)
AS WITH `c` AS (SELECT `internal`.`omni_dump_corpus`.`z_parent_view`.`k` FROM `internal`.`omni_dump_corpus`.`z_parent_view`) SELECT `c`.`k` AS `k` FROM c;

--
-- View structure for `ac_subquery_view`
--
CREATE VIEW `ac_subquery_view` (`k`)
AS SELECT (SELECT max(k) FROM `internal`.`omni_dump_corpus`.`z_parent_view`) AS `k`;

--
-- View structure for `b_mv_view`
--
CREATE VIEW `b_mv_view` (`k`, `s`)
AS SELECT `internal`.`omni_dump_corpus`.`z_parent_mv`.`k` AS `k`, `internal`.`omni_dump_corpus`.`z_parent_mv`.`s` AS `s` FROM `internal`.`omni_dump_corpus`.`z_parent_mv`;

--
-- View structure for `cyc_child`
--
CREATE VIEW `cyc_child` (`k`)
AS SELECT `internal`.`omni_dump_corpus`.`cyc_parent`.`k` AS `k` FROM `internal`.`omni_dump_corpus`.`cyc_parent`;

--
-- Procedure structure for `PROC_WITH_BODY`
--
DELIMITER ;;
CREATE PROCEDURE proc_with_body(IN a INT) COMMENT 'doris procedure'
BEGIN
	SET @first = a + 1;
	SET @second = @first * 2;
END;;
DELIMITER ;

