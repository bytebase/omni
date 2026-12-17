-- pin: driver snowflake:10.44.101 sha256:cf1763077b9417053bf6b822532d55eaff4ff21199cb3d89c5801ed0883ece12 2026-12-17

== TestQuery driver#1
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT 1 AS N
< result
< column "N" "FIXED" "int64" precision 1 scale 0
< row
: string
| 1
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT 1 AS N UNION ALL SELECT 2 LIMIT 1
| ;
< result
< column "N" "FIXED" "int64" precision 1 scale 0
< row
: string
| 1
> exec
| USE SCHEMA PUBLIC
< ok - -
> exec
| CREATE TEMPORARY TABLE omni_query_probe (A INT)
< ok - -
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| EXPLAIN SELECT * FROM omni_query_probe
< result
< column "step" "FIXED" "int64" precision 9 scale 0
< column "id" "FIXED" "int64" precision 9 scale 0
< column "parentOperators" "TEXT" "string"
< column "operation" "TEXT" "string"
< column "objects" "TEXT" "string"
< column "alias" "TEXT" "string"
< column "expressions" "TEXT" "string"
< column "partitionsTotal" "FIXED" "string" precision 38 scale 0
< column "partitionsAssigned" "FIXED" "string" precision 38 scale 0
< column "bytesAssigned" "FIXED" "string" precision 38 scale 0
< row
: null
: null
: null
: string
| GlobalStats
: null
: null
: null
: string
| 0
: string
| 0
: string
| 0
< row
: string
| 1
: string
| 0
: null
: string
| Result
: null
: null
: string
| OMNI_QUERY_PROBE.A
: null
: null
: null
< row
: string
| 1
: string
| 1
: string
| [0]
: string
| TableScan
: string
| OMNI_RECORD.PUBLIC.OMNI_QUERY_PROBE
: null
: string
| A
: string
| 0
: string
| 0
: string
| 0
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT * FROM omni_no_such_table
< error
| 002003 (42S02) "SQL compilation error:\nObject 'OMNI_NO_SUCH_TABLE' does not exist or not authorized. Your primary role OMNI_ROLE or one of your secondary roles must have at least one privilege granted on TABLE OMNI_NO_SUCH_TABLE."
