CREATE CATALOG `workspace`;
CREATE SCHEMA `workspace`.`omni_dump`;
CREATE SCHEMA `workspace`.`omni_dump_z`;
--
-- FUNCTION structure for `workspace`.`omni_dump_z`.`z_mask`
--
CREATE FUNCTION `workspace`.`omni_dump_z`.`z_mask`(
  `label` STRING COMMENT 'it\'s')
RETURNS STRING
DETERMINISTIC
COMMENT 'hides; "it"'
RETURN IF(is_account_group_member('all'), label, '*');
--
-- MANAGED TABLE structure for `workspace`.`omni_dump`.`lookup`
--
CREATE TABLE `workspace`.`omni_dump`.`lookup` (
  `id` INT NOT NULL,
  `label` STRING COLLATE UTF8_BINARY NOT NULL COMMENT 'it\'s a "label"',
  `amount` DECIMAL(12,2),
  `flag` BOOLEAN,
  `seen` TIMESTAMP,
  `payload` BINARY,
  `parts` STRUCT<`a`: INT, `b`: ARRAY<STRING COLLATE UTF8_BINARY>>,
  CONSTRAINT `lookup_pk` PRIMARY KEY (`id`))
USING DELTA
COMMENT 'a synced comment'
CLUSTER BY AUTO
TBLPROPERTIES (
  'delta.checkpoint.writeStatsAsJson' = 'false',
  'delta.checkpoint.writeStatsAsStruct' = 'true',
  'delta.checkpointPolicy' = 'v2',
  'delta.enableDeletionVectors' = 'true',
  'delta.enableInCommitTimestamps' = 'true',
  'delta.enableRowTracking' = 'true',
  'delta.feature.appendOnly' = 'supported',
  'delta.feature.deletionVectors' = 'supported',
  'delta.feature.inCommitTimestamp' = 'supported',
  'delta.feature.invariants' = 'supported',
  'delta.feature.rowTracking' = 'supported',
  'delta.feature.v2Checkpoint' = 'supported',
  'delta.parquet.compression.codec' = 'zstd',
  'delta.parquet.format.version' = '2.12.0',
  'delta.parquet.format.version.afe.internal' = '2.12.0');
--
-- FUNCTION structure for `workspace`.`omni_dump_z`.`z_filter`
--
CREATE FUNCTION `workspace`.`omni_dump_z`.`z_filter`(
  `id` INT)
RETURNS BOOLEAN
DETERMINISTIC
RETURN EXISTS (SELECT 1 FROM `workspace`.`omni_dump`.`lookup` l WHERE l.id = z_filter.id);
--
-- MANAGED TABLE structure for `workspace`.`omni_dump`.`a_masked`
--
CREATE TABLE `workspace`.`omni_dump`.`a_masked` (
  `id` INT,
  `label` STRING COLLATE UTF8_BINARY MASK `workspace`.`omni_dump_z`.`z_mask`)
USING DELTA
WITH ROW FILTER `workspace`.`omni_dump_z`.`z_filter` ON (`id`)
CLUSTER BY AUTO
TBLPROPERTIES (
  'delta.checkpoint.writeStatsAsJson' = 'false',
  'delta.checkpoint.writeStatsAsStruct' = 'true',
  'delta.checkpointPolicy' = 'v2',
  'delta.enableDeletionVectors' = 'true',
  'delta.enableInCommitTimestamps' = 'true',
  'delta.enableRowTracking' = 'true',
  'delta.feature.appendOnly' = 'supported',
  'delta.feature.deletionVectors' = 'supported',
  'delta.feature.inCommitTimestamp' = 'supported',
  'delta.feature.invariants' = 'supported',
  'delta.feature.rowTracking' = 'supported',
  'delta.feature.v2Checkpoint' = 'supported',
  'delta.parquet.compression.codec' = 'zstd',
  'delta.parquet.format.version' = '2.12.0',
  'delta.parquet.format.version.afe.internal' = '2.12.0');
--
-- MANAGED TABLE structure for `workspace`.`omni_dump`.`clone`
--
CREATE TABLE `workspace`.`omni_dump`.`clone` (
  `id` INT NOT NULL,
  `label` STRING COLLATE UTF8_BINARY NOT NULL COMMENT 'it\'s a "label"',
  `amount` DECIMAL(12,2),
  `flag` BOOLEAN,
  `seen` TIMESTAMP,
  `payload` BINARY,
  `parts` STRUCT<`a`: INT, `b`: ARRAY<STRING COLLATE UTF8_BINARY>>,
  CONSTRAINT `clone_pk` PRIMARY KEY (`id`))
USING DELTA
CLUSTER BY AUTO
TBLPROPERTIES (
  'delta.checkpoint.writeStatsAsJson' = 'false',
  'delta.checkpoint.writeStatsAsStruct' = 'true',
  'delta.checkpointPolicy' = 'v2',
  'delta.enableDeletionVectors' = 'true',
  'delta.enableInCommitTimestamps' = 'true',
  'delta.enableRowTracking' = 'true',
  'delta.feature.appendOnly' = 'supported',
  'delta.feature.deletionVectors' = 'supported',
  'delta.feature.inCommitTimestamp' = 'supported',
  'delta.feature.invariants' = 'supported',
  'delta.feature.rowTracking' = 'supported',
  'delta.feature.v2Checkpoint' = 'supported',
  'delta.parquet.compression.codec' = 'zstd',
  'delta.parquet.format.version' = '2.12.0',
  'delta.parquet.format.version.afe.internal' = '2.12.0');
--
-- MANAGED TABLE structure for `workspace`.`omni_dump`.`clus-tered`
--
CREATE TABLE `workspace`.`omni_dump`.`clus-tered` (
  `a` INT,
  `b` STRING COLLATE UTF8_BINARY)
USING DELTA
CLUSTER BY (`a`)
TBLPROPERTIES (
  'delta.checkpoint.writeStatsAsJson' = 'false',
  'delta.checkpoint.writeStatsAsStruct' = 'true',
  'delta.checkpointPolicy' = 'v2',
  'delta.enableDeletionVectors' = 'true',
  'delta.enableInCommitTimestamps' = 'true',
  'delta.enableRowTracking' = 'true',
  'delta.feature.appendOnly' = 'supported',
  'delta.feature.deletionVectors' = 'supported',
  'delta.feature.inCommitTimestamp' = 'supported',
  'delta.feature.invariants' = 'supported',
  'delta.feature.rowTracking' = 'supported',
  'delta.feature.v2Checkpoint' = 'supported',
  'delta.parquet.compression.codec' = 'zstd',
  'delta.parquet.format.version' = '2.12.0',
  'delta.parquet.format.version.afe.internal' = '2.12.0');
--
-- MANAGED TABLE structure for `workspace`.`omni_dump`.`event_log_a84faf6b_6cc0_4ebf_a27f_0c25069d81f6`
--
CREATE TABLE `workspace`.`omni_dump`.`event_log_a84faf6b_6cc0_4ebf_a27f_0c25069d81f6` (
  `id` STRING COLLATE UTF8_BINARY,
  `sequence` STRUCT<`data_plane_id`: STRUCT<`instance`: STRING COLLATE UTF8_BINARY, `seq_no`: BIGINT>, `control_plane_seq_no`: BIGINT>,
  `origin` STRUCT<`cloud`: STRING COLLATE UTF8_BINARY, `region`: STRING COLLATE UTF8_BINARY, `org_id`: BIGINT, `user_id`: BIGINT, `pipeline_id`: STRING COLLATE UTF8_BINARY, `pipeline_type`: STRING COLLATE UTF8_BINARY, `pipeline_name`: STRING COLLATE UTF8_BINARY, `cluster_id`: STRING COLLATE UTF8_BINARY, `update_id`: STRING COLLATE UTF8_BINARY, `maintenance_id`: STRING COLLATE UTF8_BINARY, `table_id`: STRING COLLATE UTF8_BINARY, `table_name`: STRING COLLATE UTF8_BINARY, `flow_id`: STRING COLLATE UTF8_BINARY, `flow_name`: STRING COLLATE UTF8_BINARY, `batch_id`: BIGINT, `request_id`: STRING COLLATE UTF8_BINARY, `uc_resource_id`: STRING COLLATE UTF8_BINARY, `dataset_name`: STRING COLLATE UTF8_BINARY, `sink_name`: STRING COLLATE UTF8_BINARY, `catalog_name`: STRING COLLATE UTF8_BINARY, `schema_name`: STRING COLLATE UTF8_BINARY, `materialization_name`: STRING COLLATE UTF8_BINARY, `operation_id`: STRING COLLATE UTF8_BINARY, `flow_attempt_id`: STRING COLLATE UTF8_BINARY, `source_name`: STRING COLLATE UTF8_BINARY, `uc_table_id`: STRING COLLATE UTF8_BINARY, `ingestion_source_type`: STRING COLLATE UTF8_BINARY, `uc_parent_table_id`: STRING COLLATE UTF8_BINARY, `spark_connect_session_id`: STRING COLLATE UTF8_BINARY, `spark_connect_operation_id`: STRING COLLATE UTF8_BINARY, `ingestion_source_connection_name`: STRING COLLATE UTF8_BINARY, `ingestion_source_catalog_name`: STRING COLLATE UTF8_BINARY, `ingestion_source_schema_name`: STRING COLLATE UTF8_BINARY, `ingestion_source_table_name`: STRING COLLATE UTF8_BINARY, `ingestion_source_table_version`: STRING COLLATE UTF8_BINARY>,
  `timestamp` TIMESTAMP,
  `message` STRING COLLATE UTF8_BINARY,
  `level` STRING COLLATE UTF8_BINARY,
  `maturity_level` STRING COLLATE UTF8_BINARY,
  `error` STRUCT<`fatal`: BOOLEAN, `exceptions`: ARRAY<STRUCT<`class_name`: STRING COLLATE UTF8_BINARY, `message`: STRING COLLATE UTF8_BINARY, `stack`: ARRAY<STRUCT<`declaring_class`: STRING COLLATE UTF8_BINARY, `method_name`: STRING COLLATE UTF8_BINARY, `file_name`: STRING COLLATE UTF8_BINARY, `line_number`: BIGINT>>>>>,
  `details` STRING COLLATE UTF8_BINARY,
  `event_type` STRING COLLATE UTF8_BINARY)
USING DELTA
TBLPROPERTIES (
  'delta.enableDeletionVectors' = 'true',
  'delta.feature.appendOnly' = 'supported',
  'delta.feature.deletionVectors' = 'supported',
  'delta.feature.invariants' = 'supported',
  'delta.minReaderVersion' = '3',
  'delta.minWriterVersion' = '7',
  'delta.parquet.compression.codec' = 'zstd');
--
-- MANAGED TABLE structure for `workspace`.`omni_dump`.`facts`
--
CREATE TABLE `workspace`.`omni_dump`.`facts` (
  `id` BIGINT GENERATED ALWAYS AS IDENTITY (START WITH 1 INCREMENT BY 1),
  `lookup_id` INT,
  `parent_id` BIGINT,
  `region` STRING COLLATE UTF8_BINARY DEFAULT 'eu',
  `seen` TIMESTAMP,
  `day` DATE GENERATED ALWAYS AS ( CAST(seen AS DATE) ))
USING DELTA
PARTITIONED BY (`day`)
TBLPROPERTIES (
  'delta.checkpoint.writeStatsAsJson' = 'false',
  'delta.checkpoint.writeStatsAsStruct' = 'true',
  'delta.checkpointPolicy' = 'v2',
  'delta.constraints.positive' = 'lookup_id > 0',
  'delta.enableDeletionVectors' = 'true',
  'delta.enableInCommitTimestamps' = 'true',
  'delta.enableRowTracking' = 'true',
  'delta.feature.allowColumnDefaults' = 'supported',
  'delta.feature.appendOnly' = 'supported',
  'delta.feature.checkConstraints' = 'supported',
  'delta.feature.deletionVectors' = 'supported',
  'delta.feature.domainMetadata' = 'supported',
  'delta.feature.generatedColumns' = 'supported',
  'delta.feature.identityColumns' = 'supported',
  'delta.feature.inCommitTimestamp' = 'supported',
  'delta.feature.invariants' = 'supported',
  'delta.feature.rowTracking' = 'supported',
  'delta.feature.v2Checkpoint' = 'supported',
  'delta.minReaderVersion' = '3',
  'delta.minWriterVersion' = '7',
  'delta.parquet.compression.codec' = 'zstd',
  'delta.parquet.format.version' = '2.12.0',
  'delta.parquet.format.version.afe.internal' = '2.12.0',
  'omni.note' = 'a;b');
--
-- MANAGED TABLE structure for `workspace`.`omni_dump`.`iceberg`
--
CREATE TABLE `workspace`.`omni_dump`.`iceberg` (
  `a` INT NOT NULL COMMENT 'c',
  `b` STRING COLLATE UTF8_BINARY,
  `c` DATE)
USING ICEBERG
COMMENT 'ice'
CLUSTER BY (`a`)
TBLPROPERTIES (
  'delta.enableDeletionVectors' = 'false',
  'delta.enableRowTracking' = 'false',
  'omni.note' = 'i');
--
-- MANAGED TABLE structure for `workspace`.`omni_dump_z`.`parent`
--
CREATE TABLE `workspace`.`omni_dump_z`.`parent` (
  `id` BIGINT NOT NULL,
  `region` STRING COLLATE UTF8_BINARY NOT NULL,
  CONSTRAINT `parent_pk` PRIMARY KEY (`id`, `region`))
USING DELTA
TBLPROPERTIES (
  'delta.checkpoint.writeStatsAsJson' = 'false',
  'delta.checkpoint.writeStatsAsStruct' = 'true',
  'delta.enableDeletionVectors' = 'true',
  'delta.enableRowTracking' = 'true',
  'delta.feature.appendOnly' = 'supported',
  'delta.feature.deletionVectors' = 'supported',
  'delta.feature.domainMetadata' = 'supported',
  'delta.feature.invariants' = 'supported',
  'delta.feature.rowTracking' = 'supported',
  'delta.minReaderVersion' = '3',
  'delta.minWriterVersion' = '7',
  'delta.parquet.compression.codec' = 'zstd',
  'delta.parquet.format.version' = '2.12.0',
  'delta.parquet.format.version.afe.internal' = '2.12.0');
--
-- FOREIGN KEYS of `workspace`.`omni_dump`.`facts`
--
ALTER TABLE `workspace`.`omni_dump`.`facts` ADD CONSTRAINT `facts_parent` FOREIGN KEY (`parent_id`, `region`) REFERENCES `workspace`.`omni_dump_z`.`parent` (`id`, `region`);
ALTER TABLE `workspace`.`omni_dump`.`facts` ADD CONSTRAINT `facts_lookup` FOREIGN KEY (`lookup_id`) REFERENCES `workspace`.`omni_dump`.`lookup` (`id`);
--
-- FUNCTION structure for `workspace`.`omni_dump`.`f_chosen`
--
CREATE FUNCTION `workspace`.`omni_dump`.`f_chosen`()
RETURNS DOUBLE
DETERMINISTIC
RETURN rand();
--
-- VIEW structure for `workspace`.`omni_dump_z`.`recent`
--
CREATE VIEW `workspace`.`omni_dump_z`.`recent` (
  `id` COMMENT 'the fact',
  `lookup_id`)
COMMENT 'recent facts'
TBLPROPERTIES (
  'omni.note' = 'v')
WITH SCHEMA COMPENSATION
AS SELECT id, lookup_id FROM `workspace`.`omni_dump`.`facts` WHERE id > 0;
--
-- VIEW structure for `workspace`.`omni_dump`.`a_recent`
--
CREATE VIEW `workspace`.`omni_dump`.`a_recent` (
  `id` COMMENT 'the fact',
  `label` COMMENT 'it\'s a "label"')
WITH SCHEMA COMPENSATION
AS SELECT r.id, l.label FROM `workspace`.`omni_dump_z`.`recent` r JOIN `workspace`.`omni_dump`.`lookup` l ON l.id = r.lookup_id;
--
-- FUNCTION structure for `workspace`.`omni_dump`.`f_rows`
--
CREATE FUNCTION `workspace`.`omni_dump`.`f_rows`(
  `top` INT DEFAULT 5,
  `names` ARRAY<STRING> DEFAULT array('a'))
RETURNS TABLE (
  `id` BIGINT COMMENT 'the fact',
  `la bel` STRING)
DETERMINISTIC
RETURN SELECT id, label FROM `workspace`.`omni_dump`.`a_recent` LIMIT 5;
--
-- FUNCTION structure for `workspace`.`omni_dump`.`f_count`
--
CREATE FUNCTION `workspace`.`omni_dump`.`f_count`()
RETURNS BIGINT
DETERMINISTIC
DEFAULT COLLATION UTF8_LCASE
RETURN SELECT count(*) FROM `workspace`.`omni_dump`.`f_rows`(1) WHERE `la bel` = 'A';
--
-- FUNCTION structure for `workspace`.`omni_dump`.`f_parts`
--
CREATE FUNCTION `workspace`.`omni_dump`.`f_parts`(
  `parts` STRUCT<`a b`: INT COMMENT 'x', `c`: STRING COLLATE UNICODE>)
RETURNS STRUCT<`a b`: INT>
DETERMINISTIC
RETURN named_struct('a b', parts.`a b`);
--
-- FUNCTION structure for `workspace`.`omni_dump`.`f_session`
--
CREATE FUNCTION `workspace`.`omni_dump`.`f_session`(
  `a` INT DEFAULT abs(-1))
RETURNS STRING
DETERMINISTIC
RETURN (SELECT max(region) FROM `workspace`.`omni_dump_z`.`parent` WHERE id > a) || `workspace`.`omni_dump_z`.`z_mask`('x');
--
-- FUNCTION structure for `workspace`.`omni_dump`.`p_rows`
--
CREATE FUNCTION `workspace`.`omni_dump`.`p_rows`(
  `n` INT)
RETURNS TABLE (
  `a` INT,
  `b` STRING)
LANGUAGE PYTHON
HANDLER 'Rows'
NOT DETERMINISTIC
AS $$
class Rows:
  def eval(self, n):
    for i in range(n):
      yield i, str(i)
$$;
--
-- FUNCTION structure for `workspace`.`omni_dump`.`p_scalar`
--
CREATE FUNCTION `workspace`.`omni_dump`.`p_scalar`(
  `a` STRING)
RETURNS STRING
LANGUAGE PYTHON
NOT DETERMINISTIC
AS $body$
return a + '$$' + "\n;"  # it's
$body$;
--
-- PROCEDURE structure for `workspace`.`omni_dump`.`r_definer`
--
CREATE PROCEDURE `workspace`.`omni_dump`.`r_definer`(
  `a` INT DEFAULT 1)
LANGUAGE SQL
SQL SECURITY DEFINER
AS BEGIN
  INSERT INTO `workspace`.`omni_dump`.`a_masked` SELECT id, label FROM `workspace`.`omni_dump`.`lookup` WHERE id = a;
  SELECT `workspace`.`omni_dump`.`f_count`();
END;
--
-- PROCEDURE structure for `workspace`.`omni_dump`.`r_invoker`
--
CREATE PROCEDURE `workspace`.`omni_dump`.`r_invoker`(
  `a` INT,
  INOUT `b` STRING,
  OUT `c` BIGINT)
LANGUAGE SQL
SQL SECURITY INVOKER
COMMENT 'it\'s'
AS BEGIN
  -- the caller's names
  SET c = (SELECT count(*) FROM lookup) + a;
END;
--
-- FUNCTION structure for `workspace`.`omni_dump_z`.`z_keep`
--
CREATE FUNCTION `workspace`.`omni_dump_z`.`z_keep`(
  `id` BIGINT,
  `tag` STRING)
RETURNS BOOLEAN
DETERMINISTIC
RETURN id > 0 OR tag = 'k';
--
-- FUNCTION structure for `workspace`.`omni_dump_z`.`z_mask_with`
--
CREATE FUNCTION `workspace`.`omni_dump_z`.`z_mask_with`(
  `label` STRING,
  `id` BIGINT,
  `tag` STRING)
RETURNS STRING
DETERMINISTIC
RETURN IF(id > 0, label, tag);
--
-- VIEW structure for `workspace`.`omni_dump`.`a_calls`
--
CREATE VIEW `workspace`.`omni_dump`.`a_calls` (
  `facts`,
  `id`)
WITH SCHEMA COMPENSATION
AS SELECT `workspace`.`omni_dump`.`f_count`() AS facts, abs(r.id) AS id FROM `workspace`.`omni_dump`.`f_rows`() r;
--
-- VIEW structure for `workspace`.`omni_dump`.`a_cte`
--
CREATE VIEW `workspace`.`omni_dump`.`a_cte` (
  `id`,
  `label` COMMENT 'it\'s a "label"')
WITH SCHEMA COMPENSATION
AS WITH parent AS (SELECT * FROM `workspace`.`omni_dump_z`.`parent`)
  SELECT parent.id, omni_dump.lookup.label FROM parent JOIN `workspace`.`omni_dump`.`lookup` ON omni_dump.lookup.id = parent.id;
--
-- VIEW structure for `workspace`.`omni_dump`.`a_metric`
--
CREATE VIEW `workspace`.`omni_dump`.`a_metric` (
  `lookup_id`,
  `facts`)
WITH METRICS
LANGUAGE YAML
AS $$
version: 0.1
source: omni_dump_z.recent
dimensions:
  - name: lookup_id
    expr: lookup_id
measures:
  - name: facts
    expr: count(1)
$$;
--
-- VIEW structure for `workspace`.`omni_dump`.`a_metric_quoted`
--
CREATE VIEW `workspace`.`omni_dump`.`a_metric_quoted` (
  `tag`,
  `facts`)
WITH METRICS
LANGUAGE YAML
AS $body$
version: 0.1
source: omni_dump_z.recent
dimensions:
  - name: tag
    expr: concat('$$', lookup_id)
measures:
  - name: facts
    expr: count(1)
$body$;
--
-- VIEW structure for `workspace`.`omni_dump`.`a_session`
--
CREATE VIEW `workspace`.`omni_dump`.`a_session` (
  `id` COMMENT 'the fact')
WITH SCHEMA COMPENSATION
AS SELECT recent.id FROM `workspace`.`omni_dump_z`.`recent` JOIN `workspace`.`omni_dump_z`.`parent` USING (id);
--
-- MATERIALIZED VIEW structure for `workspace`.`omni_dump`.`a_stream`
--
CREATE STREAMING TABLE `workspace`.`omni_dump`.`a_stream` (
  `id` BIGINT,
  `region` STRING COLLATE UTF8_BINARY,
  CONSTRAINT `positive` EXPECT (id > 0) ON VIOLATION DROP ROW)
AS SELECT id, region FROM STREAM `workspace`.`omni_dump_z`.`parent`;
--
-- MATERIALIZED VIEW structure for `workspace`.`omni_dump`.`b_totals`
--
CREATE MATERIALIZED VIEW `workspace`.`omni_dump`.`b_totals` (
  `lookup_id` INT,
  `total` BIGINT)
COMMENT 'totals'
AS SELECT lookup_id, COUNT(*) AS total FROM `workspace`.`omni_dump_z`.`recent` GROUP BY lookup_id;
--
-- VIEW structure for `workspace`.`omni_dump`.`a_totals`
--
CREATE VIEW `workspace`.`omni_dump`.`a_totals` (
  `total`)
WITH SCHEMA COMPENSATION
AS SELECT total FROM `workspace`.`omni_dump`.`b_totals`;
--
-- MATERIALIZED VIEW structure for `workspace`.`omni_dump`.`m_cron`
--
CREATE MATERIALIZED VIEW `workspace`.`omni_dump`.`m_cron` (
  `a-b` BIGINT,
  `order` STRING COLLATE UTF8_BINARY)
CLUSTER BY AUTO
SCHEDULE CRON '0 0 0 1 1 ? 2099' AT TIME ZONE 'America/Los_Angeles'
REFRESH POLICY INCREMENTAL
AS SELECT id AS `a-b`, region AS `order` FROM `workspace`.`omni_dump_z`.`parent`;
--
-- MATERIALIZED VIEW structure for `workspace`.`omni_dump`.`m_every`
--
CREATE MATERIALIZED VIEW `workspace`.`omni_dump`.`m_every` (
  `id` BIGINT NOT NULL COMMENT 'it\'s \\ "x"',
  `region` STRING COLLATE UTF8_BINARY MASK `workspace`.`omni_dump_z`.`z_mask_with` USING COLUMNS (`id`, 'k'),
  CONSTRAINT `m_every_pk` PRIMARY KEY (`id`) RELY,
  CONSTRAINT `m_every_parent` FOREIGN KEY (`id`, `region`) REFERENCES `workspace`.`omni_dump_z`.`parent` (`id`, `region`))
COMMENT 'it\'s'
WITH ROW FILTER `workspace`.`omni_dump_z`.`z_keep` ON (`id`, 'k')
CLUSTER BY (`id`)
TBLPROPERTIES (
  'omni.note' = 'it\'s \\')
SCHEDULE EVERY 8 WEEKS
AS SELECT id, region FROM `workspace`.`omni_dump_z`.`parent`;
--
-- MATERIALIZED VIEW structure for `workspace`.`omni_dump`.`m_updated`
--
CREATE MATERIALIZED VIEW `workspace`.`omni_dump`.`m_updated` (
  `id` BIGINT,
  `a b` STRING COLLATE UTF8_BINARY,
  `tag` STRING COLLATE UTF8_LCASE,
  `parts` STRUCT<`c d`: BIGINT>)
PARTITIONED BY (`a b`)
DEFAULT COLLATION UTF8_LCASE
TBLPROPERTIES (
  'delta.columnMapping.mode' = 'name')
TRIGGER ON UPDATE AT MOST EVERY INTERVAL 604800 SECOND
AS SELECT id, region AS `a b`, 'x' AS tag, named_struct('c d', id) AS parts FROM `workspace`.`omni_dump_z`.`parent`;
--
-- MATERIALIZED VIEW structure for `workspace`.`omni_dump`.`s_every`
--
CREATE STREAMING TABLE `workspace`.`omni_dump`.`s_every` (
  `id` BIGINT NOT NULL COMMENT 'x',
  `region` STRING COLLATE UTF8_BINARY DEFAULT 'q' MASK `workspace`.`omni_dump_z`.`z_mask`,
  CONSTRAINT `po sitive` EXPECT (id > 0) ON VIOLATION FAIL UPDATE,
  CONSTRAINT `named` EXPECT (NOT (region = ')')),
  CONSTRAINT `s_every_pk` PRIMARY KEY (`id`))
COMMENT 'cc'
WITH ROW FILTER `workspace`.`omni_dump_z`.`z_keep` ON (`id`, 'k')
CLUSTER BY (`region`)
TBLPROPERTIES (
  'omni.note' = 'v')
SCHEDULE EVERY 8 WEEKS
AS SELECT id, region FROM STREAM `workspace`.`omni_dump_z`.`parent`;
--
-- MATERIALIZED VIEW structure for `workspace`.`omni_dump`.`s_updated`
--
CREATE STREAMING TABLE `workspace`.`omni_dump`.`s_updated` (
  `id` BIGINT,
  `region` STRING COLLATE UTF8_BINARY)
PARTITIONED BY (`region`)
TRIGGER ON UPDATE
AS SELECT id, region FROM STREAM `workspace`.`omni_dump_z`.`parent`;
