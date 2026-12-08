-- pin: parser postgres:18.7-alpine sha256:75dcac3dfb1cd01ca3536910bbc84128759362f8b118bf8c55b38a94f68f3b73 REL_18_7

== TestParenOracleHarness parser#1
> exec
| CREATE TABLE T (a int, b int, x int, y int, doc xml)
< ok 0 -
> exec
| CREATE TABLE U (a int, b int, x int, y int)
< ok 0 -
> exec
| CREATE TABLE V (a int, b int)
< ok 0 -
> exec
| CREATE TABLE W (a int, b int)
< ok 0 -
> exec
| CREATE TABLE foo (a int)
< ok 0 -
> exec
| CREATE FUNCTION probe_f(i int) RETURNS int LANGUAGE sql AS 'SELECT $1'
< ok 0 -
> exec
| CREATE FUNCTION probe_g(i int) RETURNS int LANGUAGE sql AS 'SELECT $1'
< ok 0 -
> begin
< ok
> exec
| SELECT * FROM (T JOIN U ON TRUE)
< ok 0 -
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM (T JOIN U ON TRUE)
< ok 0 -
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM (SELECT 1)
< ok 1 -
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM (SELECT 1)
< ok 1 -
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM ()
< error
| 42601 syntax error at or near ")"
| position: 16
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM ()
< error
| 42601 syntax error at or near ")"
| position: 16
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM (T)
< error
| 42601 syntax error at or near ")"
| position: 17
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM (T)
< error
| 42601 syntax error at or near ")"
| position: 17
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM ((T JOIN U ON TRUE) JOIN V ON TRUE)
< ok 0 -
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM ((T JOIN U ON TRUE) JOIN V ON TRUE)
< ok 0 -
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM T
< ok 0 -
> rollback
< ok
> begin
< ok
> exec
| SELECT * FROM T
< ok 0 -
> rollback
< ok
