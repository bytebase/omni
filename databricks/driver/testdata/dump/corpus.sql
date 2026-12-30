-- The schemas TestDumpRestores creates, dumps, drops and restores. Names run
-- against what they depend on, so a script in name order would fail.
CREATE SCHEMA omni_dump;
CREATE SCHEMA omni_dump_z;

CREATE TABLE omni_dump_z.parent (id BIGINT NOT NULL, region STRING NOT NULL, CONSTRAINT parent_pk PRIMARY KEY (id, region));
CREATE TABLE omni_dump.lookup (
  id INT NOT NULL,
  label STRING NOT NULL COMMENT 'it''s a "label"',
  amount DECIMAL(12, 2),
  flag BOOLEAN,
  seen TIMESTAMP,
  payload BINARY,
  parts STRUCT<a: INT, b: ARRAY<STRING>>,
  CONSTRAINT lookup_pk PRIMARY KEY (id)
) COMMENT 'a synced comment';
CREATE TABLE omni_dump.facts (
  id BIGINT GENERATED ALWAYS AS IDENTITY,
  lookup_id INT,
  parent_id BIGINT,
  region STRING DEFAULT 'eu',
  seen TIMESTAMP,
  day DATE GENERATED ALWAYS AS (CAST(seen AS DATE)),
  CONSTRAINT facts_lookup FOREIGN KEY (lookup_id) REFERENCES omni_dump.lookup (id),
  CONSTRAINT facts_parent FOREIGN KEY (parent_id, region) REFERENCES omni_dump_z.parent (id, region)
) PARTITIONED BY (day) TBLPROPERTIES ('delta.feature.allowColumnDefaults' = 'supported', 'omni.note' = 'a;b');
ALTER TABLE omni_dump.facts ADD CONSTRAINT positive CHECK (lookup_id > 0);
CREATE TABLE omni_dump.`clus-tered` (a INT, b STRING) CLUSTER BY (a);

CREATE VIEW omni_dump_z.recent (id COMMENT 'the fact', lookup_id) COMMENT 'recent facts' TBLPROPERTIES ('omni.note' = 'v')
  AS SELECT id, lookup_id FROM omni_dump.facts WHERE id > 0;
CREATE VIEW omni_dump.a_recent AS SELECT r.id, l.label FROM omni_dump_z.recent r JOIN omni_dump.lookup l ON l.id = r.lookup_id;
CREATE MATERIALIZED VIEW omni_dump.b_totals COMMENT 'totals' AS SELECT lookup_id, COUNT(*) AS total FROM omni_dump_z.recent GROUP BY lookup_id;
CREATE VIEW omni_dump.a_totals AS SELECT total FROM omni_dump.b_totals;
CREATE VIEW omni_dump.a_cte AS WITH parent AS (SELECT * FROM omni_dump_z.parent)
  SELECT parent.id, omni_dump.lookup.label FROM parent JOIN omni_dump.lookup ON omni_dump.lookup.id = parent.id;

CREATE TABLE omni_dump.iceberg (a INT NOT NULL COMMENT 'c', b STRING, c DATE) USING ICEBERG CLUSTER BY (a) COMMENT 'ice'
  TBLPROPERTIES ('omni.note' = 'i', 'delta.enableDeletionVectors' = 'false', 'delta.enableRowTracking' = 'false');
CREATE TABLE omni_dump.clone SHALLOW CLONE omni_dump.lookup;
CREATE VIEW omni_dump.a_metric WITH METRICS LANGUAGE YAML AS $$
version: 0.1
source: omni_dump_z.recent
dimensions:
  - name: lookup_id
    expr: lookup_id
measures:
  - name: facts
    expr: count(1)
$$;
CREATE STREAMING TABLE omni_dump.a_stream (CONSTRAINT positive EXPECT (id > 0) ON VIOLATION DROP ROW) AS SELECT id, region FROM STREAM omni_dump_z.parent;
