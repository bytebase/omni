-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestCTECycleOracle default#1
> exec
| PREPARE omni_parses_stmt FROM ?
: string
| WITH RECURSIVE c(n, m) AS (SELECT 1, 2 UNION ALL SELECT n+1, m FROM c WHERE n<3) CYCLE n, m RESTRICT, d AS (SELECT * FROM c) SELECT * FROM d
< ok 0 0
> exec ^
: string
| WITH RECURSIVE c(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM c WHERE n<3) CYCLE n RESTRICT SELECT * FROM c
< ok 0 0
> exec ^
: string
| WITH c(n) AS (SELECT 1) CYCLE n RESTRICT SELECT * FROM c
< error
| 1064 42000 …near 'CYCLE n RESTRICT SELECT * FROM c' at line 1
> exec ^
: string
| WITH RECURSIVE c(n) AS (SELECT 1) CYCLE n SELECT * FROM c
< error
| 1064 42000 …near 'SELECT * FROM c' at line 1
> exec ^
: string
| WITH RECURSIVE c(n) AS (SELECT 1) CYCLE RESTRICT SELECT * FROM c
< error
| 1064 42000 …near 'RESTRICT SELECT * FROM c' at line 1
> exec ^
: string
| WITH RECURSIVE c(n) AS (SELECT 1) CYCLE n, RESTRICT SELECT * FROM c
< error
| 1064 42000 …near 'RESTRICT SELECT * FROM c' at line 1
