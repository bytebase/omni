-- pin: driver aws:redshift:1.0.613398 sha256:f1824e4557437d8831eceb491cab0c5e11b6fcc467f56ebeec57a7e499bd035c 2027-01-02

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
