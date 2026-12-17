-- pin: driver aws:redshift:1.0.635772 sha256:d52b22abd5f58830a760f22ee7720abe0274e99ad3797535a919aa4e75e1d9bc 2026-12-17

== TestExecute driver#1
> begin
< ok
> exec
| CREATE TEMP TABLE omni_execute_probe (a int)
< ok 0 -
> commit
< ok
> begin
< ok
> exec
| INSERT INTO omni_execute_probe VALUES (1), (2)
< ok 2 -
> commit
< ok
> begin
< ok
> exec
| INSERT INTO omni_execute_probe VALUES (3);
< ok 1 -
> exec
|  INSERT INTO omni_execute_probe VALUES ('not an int')
< error
| 22P02 invalid input syntax for integer: "not an int"
> rollback
< ok
> query
| SELECT COUNT(*) FROM omni_execute_probe
< result
< column "count" "INT8" "int64"
< row
: int64 2
