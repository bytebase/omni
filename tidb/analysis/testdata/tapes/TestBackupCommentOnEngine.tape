-- pin: default pingcap/tidb:v8.5.5 sha256:f2178ff6cd26f190c64a92cf867148ec6ee6fa31e214cc402bfbbb6bf5f70f26 v8.5.5

== TestBackupCommentOnEngine default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR" "string"
< row
: bytes
| omni_t_tidb_analysis_backup_comment
> exec
| DROP TABLE IF EXISTS `a'b"c``d\`
< ok 0 0
> exec
| CREATE TABLE `a'b"c``d\` (id INT)
< ok 0 0
> exec
| ALTER TABLE `omni_t_tidb_analysis_backup_comment`.`a'b"c``d\` COMMENT = 'task 1, source table (a''b"c`d\\, a''b"c`d\\)'
< ok 0 0
> query
| SELECT TABLE_COMMENT FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?
: string
| a'b"c`d\
< result
< column "TABLE_COMMENT" "VARCHAR"
< row
: bytes
| task 1, source table (a'b"c`d\, a'b"c`d\)
