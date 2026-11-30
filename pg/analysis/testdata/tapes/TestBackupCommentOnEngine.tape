-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12

== TestBackupCommentOnEngine default#1
> exec
| CREATE SCHEMA "a'b""c\"; CREATE TABLE "a'b""c\"."a'b""c\" (id INT)
< ok 0 -
> exec
| COMMENT ON TABLE "a'b""c\"."a'b""c\" IS E'task 1, source table (a''b"c\\, a''b"c\\)'
< ok 0 -
> query
| SELECT obj_description($1::regclass, 'pg_class')
: string
| "a'b""c\"."a'b""c\"
< result
< column "obj_description" "TEXT"
< row
: string
| task 1, source table (a'b"c\, a'b"c\)
