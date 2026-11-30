-- pin: default gvenzl/oracle-free:23.26.3-slim-faststart sha256:f5ff19033860d662c821cb04eb10483fa94f14f78eae252d054291ea07028093 23.26.3.0.0

== TestBackupCommentOnEngine default#1
> exec
| CREATE TABLE "A'B c" (id NUMBER)
< ok 0 0
> exec
| COMMENT ON TABLE "SYSTEM"."A'B c" IS 'task 1, source table (A''B c, A''B c)'
< ok 0 0
> query
| SELECT COMMENTS FROM ALL_TAB_COMMENTS WHERE OWNER = 'SYSTEM' AND TABLE_NAME = 'A''B c'
< result
< column "COMMENTS" "NCHAR" "string"
< row
: string
| task 1, source table (A'B c, A'B c)
