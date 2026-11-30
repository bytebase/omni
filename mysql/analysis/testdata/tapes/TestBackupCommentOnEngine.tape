-- pin: default mysql:8.0.46 sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b mysql-8.0.46

== TestBackupCommentOnEngine default#1
> exec
| CREATE TABLE `a'b"c``d\` (id INT)
< ok 0 0
> exec
| ALTER TABLE `test`.`a'b"c``d\` COMMENT = 'task 1, source table (a''b"c`d\\, a''b"c`d\\)'
< ok 0 0
> query
| SELECT TABLE_COMMENT FROM information_schema.TABLES WHERE TABLE_SCHEMA = 'test' AND TABLE_NAME = ?
: string
| a'b"c`d\
< result
< column "TABLE_COMMENT" "VARCHAR"
< row
: bytes
| task 1, source table (a'b"c`d\, a'b"c`d\)
