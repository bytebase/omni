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
  id BIGINT,
  region STRING COLLATE UTF8_BINARY,
  CONSTRAINT positive EXPECT (id > 0) ON VIOLATION DROP ROW)
AS SELECT id, region FROM STREAM `workspace`.`omni_dump_z`.`parent`;
--
-- MATERIALIZED VIEW structure for `workspace`.`omni_dump`.`b_totals`
--
CREATE MATERIALIZED VIEW `workspace`.`omni_dump`.`b_totals` (
  lookup_id INT,
  total BIGINT)
COMMENT 'totals'
AS SELECT lookup_id, COUNT(*) AS total FROM `workspace`.`omni_dump_z`.`recent` GROUP BY lookup_id;
--
-- VIEW structure for `workspace`.`omni_dump`.`a_totals`
--
CREATE VIEW `workspace`.`omni_dump`.`a_totals` (
  `total`)
WITH SCHEMA COMPENSATION
AS SELECT total FROM `workspace`.`omni_dump`.`b_totals`;
