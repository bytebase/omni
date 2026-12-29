-- pin: default mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46

== TestOuterIntoOracle default#1
> exec
| PREPARE omni_db_option_stmt FROM ?
: string
| (SELECT 1) INTO @v
< ok 0 0
> exec ^
: string
| ((SELECT 1)) ORDER BY 1 LIMIT 1 INTO @v
< ok 0 0
> exec ^
: string
| WITH c AS (SELECT 1) (SELECT * FROM c) INTO @v
< ok 0 0
> exec ^
: string
| (SELECT 1) UNION (SELECT 2) LIMIT 1 INTO @v
< ok 0 0
> exec ^
: string
| (SELECT 1) INTO @v FOR UPDATE
< ok 0 0
> exec ^
: string
| (SELECT 1) FOR UPDATE INTO @v
< ok 0 0
> exec ^
: string
| (SELECT 1) INTO @v INTO @w
< error
| 1064 42000 …near 'INTO @w' at line 1
> exec ^
: string
| INSERT INTO t (SELECT 1) INTO @v
< error
| 1064 42000 …near 'INTO @v' at line 1
> exec ^
: string
| SELECT * FROM ((SELECT 1) INTO @v) t
< error
| 1248 42000 Every derived table must have its own alias
> exec ^
: string
| SELECT * FROM ((SELECT 1) INTO @v) t
| ; SELECT FROM
< error
| 1248 42000 Every derived table must have its own alias
> exec ^
: string
| (SELECT 1) INTO
< error
| 1064 42000 …near '' at line 1
