-- pin: default apache/hive:4.0.1 sha256:5194161ef50b80875f937dff04936df047cbe894e9727ab8f0606349345b1bd3 rel/release-4.0.1

== TestSessionUsableAfterAFailedStatement default#1
> exec
| USE `default`
< ok - -
> query
| SELECT * FROM omni_no_such_table
< error
| 10001
| Error while compiling statement: FAILED: SemanticException [Error 10001]: Line 1:14 Table not found 'omni_no_such_table'
> exec
| SELECT 1
< ok - -
> query
| SELECT current_database() AS db
< result
< column "db" "STRING"
< row
: string
| default
