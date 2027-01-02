CREATE TABLE customers (
  id INT64 NOT NULL OPTIONS (description = 'the "id"\nline two \\ back'),
  name STRING(50) DEFAULT 'x',
  price NUMERIC(10, 2) DEFAULT 1.5,
  tags ARRAY<STRING>,
  addr STRUCT<street STRING NOT NULL OPTIONS (description = 'st'), zips ARRAY<STRUCT<zip STRING COLLATE 'und:ci'>>> OPTIONS (description = 'nested'),
  ci STRING COLLATE 'und:ci',
  created TIMESTAMP DEFAULT CURRENT_TIMESTAMP() NOT NULL,
  `select` DATE,
  PRIMARY KEY (id) NOT ENFORCED
)
PARTITION BY TIMESTAMP_TRUNC(created, MONTH)
CLUSTER BY id, name
OPTIONS (description = 'it\'s a "table"', labels = [('env', 'dev')], partition_expiration_days = 30, require_partition_filter = TRUE);

-- a_child sorts before the table its key names.
CREATE TABLE a_child (
  id INT64,
  customer_id INT64,
  FOREIGN KEY (customer_id) REFERENCES customers (id) NOT ENFORCED,
  CONSTRAINT named FOREIGN KEY (id) REFERENCES customers (id) NOT ENFORCED
);

CREATE TABLE collated (a STRING, b STRING COLLATE '') DEFAULT COLLATE 'und:ci';

CREATE TABLE ingested (a INT64) PARTITION BY DATE(_PARTITIONTIME);

CREATE TABLE `odd name-1` (`a b` INT64 OPTIONS (description = 'd'), r RANGE<DATE>, n NUMERIC(10, 2) OPTIONS (rounding_mode = 'ROUND_HALF_EVEN'))
PARTITION BY RANGE_BUCKET(`a b`, GENERATE_ARRAY(0, 100, 10));

CREATE TABLE searched (a STRING, `b c` STRING);
CREATE SEARCH INDEX some_columns ON searched (a OPTIONS (index_granularity = 'COLUMN'), `b c`) OPTIONS (data_types = ['STRING']);

CREATE TABLE all_searched (a STRING, j JSON);
CREATE SEARCH INDEX every_column ON all_searched (ALL COLUMNS) OPTIONS (analyzer = 'NO_OP_ANALYZER');

CREATE EXTERNAL TABLE states (name STRING, post_abbr STRING)
OPTIONS (format = 'CSV', uris = ['gs://cloud-samples-data/bigquery/us-states/us-states.csv'], skip_leading_rows = 1);

CREATE FUNCTION add_one(x INT64) RETURNS INT64 OPTIONS (description = 'd') AS (x + 1);
CREATE FUNCTION js(x FLOAT64) RETURNS FLOAT64 LANGUAGE js AS r"""
  return x * 2; // "quoted"
""";
-- a_ratio sorts before the function it calls.
CREATE FUNCTION a_ratio(x ANY TYPE, y ANY TYPE) AS (omni_dump.add_one(x) / y);
CREATE TABLE FUNCTION children(customer INT64) AS SELECT * FROM omni_dump.a_child WHERE customer_id = customer;

CREATE MATERIALIZED VIEW counts CLUSTER BY customer_id OPTIONS (description = 'm', refresh_interval_minutes = 60)
AS SELECT customer_id, COUNT(*) AS n FROM omni_dump.a_child GROUP BY customer_id;

CREATE VIEW z_view (id OPTIONS (description = 'the id'), price) OPTIONS (description = 'v', labels = [('v', '1')])
AS SELECT omni_dump.add_one(id), price FROM omni_dump.customers WHERE created > '2020-01-01';
-- b_view sorts before the view it reads.
CREATE VIEW b_view AS SELECT z.id, c.n FROM omni_dump.z_view AS z, omni_dump.counts AS c;

CREATE PROCEDURE proc(IN a INT64, OUT b INT64) BEGIN SET b = omni_dump.add_one(a); END;
CREATE PROCEDURE a_caller() BEGIN DECLARE b INT64; CALL omni_dump.proc(1, b); END;
