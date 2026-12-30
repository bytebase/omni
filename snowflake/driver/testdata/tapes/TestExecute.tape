-- pin: driver snowflake:10.44.109 sha256:a5227a98d20b6fee41e18d53026b6f745d7476271f629040882bd51f6e3b87ec 2026-12-29

== TestExecute driver#1
> begin
< ok
> exec
| CREATE TABLE PUBLIC.omni_execute_probe (A INT)
< ok - -
> commit
< ok
> begin
< ok
> exec
| INSERT INTO PUBLIC.omni_execute_probe VALUES (1), (2)
< ok 2 -1
> commit
< ok
> begin
< ok
> exec
| INSERT INTO PUBLIC.omni_execute_probe VALUES (3);
< ok 1 -1
> exec
|  INSERT INTO PUBLIC.omni_execute_probe VALUES ('not an int')
< error
| 100038 (22018) "DML operation to table PUBLIC.OMNI_EXECUTE_PROBE failed on column A with error: Numeric value 'not an int' is not recognized"
> rollback
< ok
> exec
| USE SCHEMA PUBLIC
< ok - -
> query
| SELECT COUNT(*) AS C FROM PUBLIC.omni_execute_probe
< result
< column "C" "FIXED" "int64" precision 18 scale 0
< row
: string
| 2
> exec
| USE SCHEMA PUBLIC
< ok - -
> exec
| DROP TABLE IF EXISTS PUBLIC.omni_execute_probe
< ok - -
