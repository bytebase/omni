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
CREATE VIEW omni_dump.a_metric_quoted WITH METRICS LANGUAGE YAML AS $body$
version: 0.1
source: omni_dump_z.recent
dimensions:
  - name: tag
    expr: concat('$$', lookup_id)
measures:
  - name: facts
    expr: count(1)
$body$;

-- Routines: what masks a table comes before it, and what reads one after.
CREATE FUNCTION omni_dump_z.z_mask(label STRING COMMENT 'it''s') RETURNS STRING COMMENT 'hides; "it"' RETURN IF(is_account_group_member('all'), label, '*');
CREATE FUNCTION omni_dump_z.z_filter(id INT) RETURNS BOOLEAN RETURN EXISTS (SELECT 1 FROM omni_dump.lookup l WHERE l.id = z_filter.id);
CREATE TABLE omni_dump.a_masked (id INT, label STRING MASK omni_dump_z.z_mask) WITH ROW FILTER omni_dump_z.z_filter ON (id);
CREATE FUNCTION omni_dump.f_rows(top INT DEFAULT 5, names ARRAY<STRING> DEFAULT array('a')) RETURNS TABLE (id BIGINT COMMENT 'the fact', `la bel` STRING) RETURN SELECT id, label FROM omni_dump.a_recent LIMIT 5;
CREATE FUNCTION omni_dump.f_count() RETURNS BIGINT DEFAULT COLLATION UTF8_LCASE RETURN SELECT count(*) FROM omni_dump.f_rows(1) WHERE `la bel` = 'A';
CREATE FUNCTION omni_dump.f_chosen() RETURNS DOUBLE DETERMINISTIC RETURN rand() -- once
;
CREATE FUNCTION omni_dump.f_parts(parts STRUCT<`a b`: INT COMMENT 'x', c: STRING COLLATE UNICODE>) RETURNS STRUCT<`a b`: INT> RETURN named_struct('a b', parts.`a b`);
CREATE FUNCTION omni_dump.p_scalar(a STRING) RETURNS STRING LANGUAGE PYTHON AS $body$
return a + '$$' + "\n;"  # it's
$body$;
CREATE FUNCTION omni_dump.p_rows(n INT) RETURNS TABLE (a INT, b STRING) LANGUAGE PYTHON HANDLER 'Rows' AS $$
class Rows:
  def eval(self, n):
    for i in range(n):
      yield i, str(i)
$$;
CREATE VIEW omni_dump.a_calls AS SELECT omni_dump.f_count() AS facts, abs(r.id) AS id FROM omni_dump.f_rows() r;
CREATE PROCEDURE omni_dump.r_invoker(a INT, INOUT b STRING, OUT c BIGINT) LANGUAGE SQL SQL SECURITY INVOKER COMMENT 'it''s' AS BEGIN
  -- the caller's names
  SET c = (SELECT count(*) FROM lookup) + a;
END;
CREATE PROCEDURE omni_dump.r_definer(a INT DEFAULT 1) LANGUAGE SQL SQL SECURITY DEFINER AS BEGIN
  INSERT INTO omni_dump.a_masked SELECT id, label FROM omni_dump.lookup WHERE id = a;
  SELECT omni_dump.f_count();
END;

-- The clauses of a materialized view and a streaming table, which no listing
-- states whole.
CREATE FUNCTION omni_dump_z.z_mask_with(label STRING, id BIGINT, tag STRING) RETURNS STRING RETURN IF(id > 0, label, tag);
CREATE FUNCTION omni_dump_z.z_keep(id BIGINT, tag STRING) RETURNS BOOLEAN RETURN id > 0 OR tag = 'k';
CREATE MATERIALIZED VIEW omni_dump.m_every (id BIGINT NOT NULL COMMENT 'it\'s \\ "x"', region STRING MASK omni_dump_z.z_mask_with USING COLUMNS (id, 'k'), CONSTRAINT m_every_pk PRIMARY KEY (id) RELY, CONSTRAINT m_every_parent FOREIGN KEY (id, region) REFERENCES omni_dump_z.parent (id, region))
  SCHEDULE EVERY 8 WEEKS CLUSTER BY (id) COMMENT 'it\'s' TBLPROPERTIES ('omni.note' = 'it\'s \\') WITH ROW FILTER omni_dump_z.z_keep ON (id, 'k') AS SELECT id, region FROM omni_dump_z.parent;
CREATE MATERIALIZED VIEW omni_dump.m_cron SCHEDULE CRON '0 0 0 1 1 ? 2099' AT TIME ZONE 'America/Los_Angeles' CLUSTER BY AUTO REFRESH POLICY INCREMENTAL AS SELECT id AS `a-b`, region AS `order` FROM omni_dump_z.parent;
CREATE MATERIALIZED VIEW omni_dump.m_updated PARTITIONED BY (`a b`) DEFAULT COLLATION UTF8_LCASE TRIGGER ON UPDATE AT MOST EVERY INTERVAL 7 DAY TBLPROPERTIES ('delta.columnMapping.mode' = 'name') AS SELECT id, region AS `a b`, 'x' AS tag, named_struct('c d', id) AS parts FROM omni_dump_z.parent;
CREATE STREAMING TABLE omni_dump.s_every (id BIGINT NOT NULL COMMENT 'x', region STRING DEFAULT 'q' MASK omni_dump_z.z_mask, CONSTRAINT `po sitive` EXPECT (id > 0) ON VIOLATION FAIL UPDATE, CONSTRAINT named EXPECT (region != ')'), CONSTRAINT s_every_pk PRIMARY KEY (id))
  SCHEDULE EVERY 8 WEEKS CLUSTER BY (region) COMMENT 'cc' TBLPROPERTIES ('omni.note' = 'v') WITH ROW FILTER omni_dump_z.z_keep ON (id, 'k') AS SELECT id, region FROM STREAM omni_dump_z.parent;
CREATE STREAMING TABLE omni_dump.s_updated PARTITIONED BY (region) TRIGGER ON UPDATE AS SELECT id, region FROM STREAM omni_dump_z.parent;
