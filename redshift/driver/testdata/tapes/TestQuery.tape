-- pin: driver aws:redshift:1.0.635772 sha256:d52b22abd5f58830a760f22ee7720abe0274e99ad3797535a919aa4e75e1d9bc 2026-12-17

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
