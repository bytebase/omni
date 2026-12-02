-- pin: default apache/hive:4.0.1 sha256:5194161ef50b80875f937dff04936df047cbe894e9727ab8f0606349345b1bd3 rel/release-4.0.1

== TestQueryLimit default#1
> exec
| CREATE EXTERNAL TABLE ext_users (id INT COMMENT 'the id', name STRING) ROW FORMAT DELIMITED FIELDS TERMINATED BY ',' STORED AS TEXTFILE LOCATION '/tmp/omni/ext_users'
< ok - -
> exec
| CREATE TABLE orders (id BIGINT, amount DECIMAL(10,2), note STRING COMMENT 'a note') STORED AS PARQUET
< ok - -
> exec
| ALTER TABLE orders SET TBLPROPERTIES('EXTERNAL'='FALSE')
< ok - -
> exec
| INSERT INTO orders VALUES (1, 1.5, 'n1')
< ok - -
> exec
| CREATE TABLE events (id INT, body STRING) PARTITIONED BY (dt STRING) STORED AS PARQUET
< ok - -
> exec
| ALTER TABLE events SET TBLPROPERTIES('EXTERNAL'='FALSE')
< ok - -
> exec
| ALTER TABLE events ADD PARTITION (dt='2024-01-01')
< ok - -
> exec
| INSERT INTO events PARTITION (dt='2024-01-01') VALUES (1, 'x'), (2, 'y')
< ok - -
> exec
| CREATE VIEW v_users AS SELECT id, name FROM ext_users
< ok - -
> exec
| USE `omni_query_limit`
< ok - -
> query
| SELECT id, body FROM events
< result
< column "id" "INT"
< column "body" "STRING"
< row
: int64 1
: string
| x
< row
: int64 2
: string
| y
> query
| EXPLAIN SELECT id, body FROM events
< result
< column "Explain" "STRING"
< row
: string
| STAGE DEPENDENCIES:
< row
: string
|   Stage-0 is a root stage
< row
: string
|
< row
: string
| STAGE PLANS:
< row
: string
|   Stage: Stage-0
< row
: string
|     Fetch Operator
< row
: string
|       limit: -1
< row
: string
|       Processor Tree:
< row
: string
|         TableScan
< row
: string
|           alias: events
< row
: string
|           Statistics: Num rows: 2 Data size: 178 Basic stats: COMPLETE Column stats: COMPLETE
< row
: string
|           Select Operator
< row
: string
|             expressions: id (type: int), body (type: string)
< row
: string
|             outputColumnNames: _col0, _col1
< row
: string
|             Statistics: Num rows: 2 Data size: 178 Basic stats: COMPLETE Column stats: COMPLETE
< row
: string
|             ListSink
< row
: string
|
> query ^
< result
< column "Explain" "STRING"
< row
: string
| STAGE DEPENDENCIES:
< row
: string
|   Stage-0 is a root stage
< row
: string
|
< row
: string
| STAGE PLANS:
< row
: string
|   Stage: Stage-0
< row
: string
|     Fetch Operator
< row
: string
|       limit: -1
< row
: string
|       Processor Tree:
< row
: string
|         TableScan
< row
: string
|           alias: events
< row
: string
|           Statistics: Num rows: 2 Data size: 178 Basic stats: COMPLETE Column stats: COMPLETE
< row
: string
|           Select Operator
< row
: string
|             expressions: id (type: int), body (type: string)
< row
: string
|             outputColumnNames: _col0, _col1
< row
: string
|             Statistics: Num rows: 2 Data size: 178 Basic stats: COMPLETE Column stats: COMPLETE
< row
: string
|             ListSink
< row
: string
|
