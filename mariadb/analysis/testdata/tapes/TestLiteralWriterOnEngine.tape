-- pin: default mariadb:11.8.8 sha256:24e76fcec8c003a0362d0dd53f4806e7e79458d7fdeaf47437760e19496f5a9c mariadb-11.8.8

== TestLiteralWriterOnEngine default#1
> query
| SELECT 'it''s "q"' AS `a``b'c"d\`
< result
< column "a`b'c\"d\\" "VARCHAR" "string"
< row
: bytes
| it's "q"
> query
| SELECT 'back\\slash \\n \\0 \\x41 \\Z' AS `a``b'c"d\`
< result
< column "a`b'c\"d\\" "VARCHAR" "string"
< row
: bytes
| back\slash \n \0 \x41 \Z
> query
| SELECT 'line\nbreak\r\nend\r' AS `a``b'c"d\`
< result
< column "a`b'c\"d\\" "VARCHAR" "string"
< row
: bytes
|q "line\nbreak\r\nend\r"
> query
| SELECT 'a\\\nb' AS `a``b'c"d\`
< result
< column "a`b'c\"d\\" "VARCHAR" "string"
< row
: bytes
| a\
| b
> query
| SELECT 'a\\\r\nb' AS `a``b'c"d\`
< result
< column "a`b'c\"d\\" "VARCHAR" "string"
< row
: bytes
|q "a\\\r\nb"
> query
| SELECT 'trailing\\' AS `a``b'c"d\`
< result
< column "a`b'c\"d\\" "VARCHAR" "string"
< row
: bytes
| trailing\
> query
| SELECT 'é😀​' AS `a``b'c"d\`
< result
< column "a`b'c\"d\\" "VARCHAR" "string"
< row
: bytes
| é😀​
> query
| SELECT 'a\0b\Z' AS `a``b'c"d\`
< result
< column "a`b'c\"d\\" "VARCHAR" "string"
< row
: bytes
|q "a\x00b\x1a"
> query
| SELECT X'00275cff0a' AS `a``b'c"d\`
< result
< column "a`b'c\"d\\" "VARBINARY" "[]uint8"
< row
: bytes
|q "\x00'\\\xff\n"
> query
| SELECT X'' AS `a``b'c"d\`
< result
< column "a`b'c\"d\\" "VARBINARY" "[]uint8"
< row
: bytes
|
