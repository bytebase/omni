-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestBackupCommentOnEngine default#1
> query
| SELECT DATABASE()
< result
< column "DATABASE()" "VARCHAR"
< row
: bytes
| omni_testbackupcommentonengine
> exec
| DROP TABLE IF EXISTS `a'b"c``d\`
< ok 0 0
> exec
| CREATE TABLE `a'b"c``d\` (id INT)
< ok 0 0
> exec
| ALTER TABLE `omni_testbackupcommentonengine`.`a'b"c``d\` COMMENT = 'task 1, source table (a''b"c`d\\, a''b"c`d\\)'
< ok 0 0
> query
| SELECT TABLE_COMMENT FROM information_schema.TABLES WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = ?
: string
| a'b"c`d\
< result
< column "TABLE_COMMENT" "VARCHAR" "string"
< row
: bytes
| task 1, source table (a'b"c`d\, a'b"c`d\)
