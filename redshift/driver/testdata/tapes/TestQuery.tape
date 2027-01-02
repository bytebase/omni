-- pin: driver aws:redshift:1.0.613398 sha256:f1824e4557437d8831eceb491cab0c5e11b6fcc467f56ebeec57a7e499bd035c 2027-01-02

== TestQuery driver#1
> query
| SELECT 1 AS n
< result
< column "n" "INT4" "int32"
< row
: int64 1
> query
| SELECT 1 AS n UNION ALL SELECT 2 LIMIT 1
< result
< column "n" "INT4" "int32"
< row
: int64 1
> exec
| CREATE TEMP TABLE omni_query_probe (a int)
< ok 0 -
> query
| EXPLAIN SELECT COUNT(*) FROM omni_query_probe
< result
< column "QUERY PLAN" "VARCHAR" "string"
< row
: string
| XN Aggregate  (cost=17.50..17.50 rows=1 width=0)
< row
: string
|   ->  XN Seq Scan on omni_query_probe  (cost=0.00..14.00 rows=1400 width=0)
