CREATE CATALOG `workspace`;
CREATE SCHEMA `workspace`.`omni_dump`;
CREATE SCHEMA `workspace`.`omni_dump_z`;
--
-- MANAGED TABLE structure for `workspace`.`omni_dump`.`clus-tered`
--
CREATE TABLE workspace.omni_dump.`clus-tered` (
  a INT,
  b STRING COLLATE UTF8_BINARY)
USING delta
CLUSTER BY (a)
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
CREATE TABLE workspace.omni_dump.facts (
  id BIGINT GENERATED ALWAYS AS IDENTITY (START WITH 1 INCREMENT BY 1),
  lookup_id INT,
  parent_id BIGINT,
  region STRING COLLATE UTF8_BINARY DEFAULT 'eu',
  seen TIMESTAMP,
  day DATE GENERATED ALWAYS AS ( CAST(seen AS DATE) ))
USING delta
PARTITIONED BY (day)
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
-- MANAGED TABLE structure for `workspace`.`omni_dump`.`lookup`
--
CREATE TABLE workspace.omni_dump.lookup (
  id INT NOT NULL,
  label STRING COLLATE UTF8_BINARY NOT NULL COMMENT 'it\'s a "label"',
  amount DECIMAL(12,2),
  flag BOOLEAN,
  seen TIMESTAMP,
  payload BINARY,
  parts STRUCT<a: INT, b: ARRAY<STRING COLLATE UTF8_BINARY>>,
  CONSTRAINT `lookup_pk` PRIMARY KEY (`id`))
USING delta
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
-- MANAGED TABLE structure for `workspace`.`omni_dump_z`.`parent`
--
CREATE TABLE workspace.omni_dump_z.parent (
  id BIGINT NOT NULL,
  region STRING COLLATE UTF8_BINARY NOT NULL,
  CONSTRAINT `parent_pk` PRIMARY KEY (`id`, `region`))
USING delta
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
-- VIEW structure for `workspace`.`omni_dump`.`a_cte`
--
CREATE VIEW `workspace`.`omni_dump`.`a_cte` (
  id,
  label COMMENT 'it\'s a "label"')
WITH SCHEMA COMPENSATION
AS WITH parent AS (SELECT * FROM `workspace`.`omni_dump_z`.`parent`)
  SELECT parent.id, omni_dump.lookup.label FROM parent JOIN `workspace`.`omni_dump`.`lookup` ON omni_dump.lookup.id = parent.id;
--
-- VIEW structure for `workspace`.`omni_dump_z`.`recent`
--
CREATE VIEW `workspace`.`omni_dump_z`.`recent` (
  id COMMENT 'the fact',
  lookup_id)
COMMENT 'recent facts'
TBLPROPERTIES (
  'omni.note' = 'v')
WITH SCHEMA COMPENSATION
AS SELECT id, lookup_id FROM `workspace`.`omni_dump`.`facts` WHERE id > 0;
--
-- VIEW structure for `workspace`.`omni_dump`.`a_recent`
--
CREATE VIEW `workspace`.`omni_dump`.`a_recent` (
  id COMMENT 'the fact',
  label COMMENT 'it\'s a "label"')
WITH SCHEMA COMPENSATION
AS SELECT r.id, l.label FROM `workspace`.`omni_dump_z`.`recent` r JOIN `workspace`.`omni_dump`.`lookup` l ON l.id = r.lookup_id;
--
-- VIEW structure for `workspace`.`omni_dump`.`a_session`
--
CREATE VIEW `workspace`.`omni_dump`.`a_session` (
  id COMMENT 'the fact')
WITH SCHEMA COMPENSATION
AS SELECT recent.id FROM `workspace`.`omni_dump_z`.`recent` JOIN `workspace`.`omni_dump_z`.`parent` USING (id);
--
-- MATERIALIZED VIEW structure for `workspace`.`omni_dump`.`b_totals`
--
CREATE MATERIALIZED VIEW `workspace`.`omni_dump`.`b_totals` (
  lookup_id INT,
  total BIGINT)
COMMENT 'totals'
AS SELECT lookup_id, COUNT(*) AS total FROM omni_dump_z.recent GROUP BY lookup_id;
--
-- VIEW structure for `workspace`.`omni_dump`.`a_totals`
--
CREATE VIEW `workspace`.`omni_dump`.`a_totals` (
  total)
WITH SCHEMA COMPENSATION
AS SELECT total FROM `workspace`.`omni_dump`.`b_totals`;
