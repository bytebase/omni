-- pin: driver snowflake:10.44.101 sha256:cf1763077b9417053bf6b822532d55eaff4ff21199cb3d89c5801ed0883ece12 2026-12-17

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
