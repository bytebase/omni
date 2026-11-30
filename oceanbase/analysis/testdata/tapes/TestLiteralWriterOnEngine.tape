-- pin: default oceanbase/oceanbase-ce:4.3.5.6-106000012026040916 sha256:31086a6900c21c479c2bcd942b6a28c53b17a51f4e9b9eb8eafcc596adfcd2e3 v4.3.5_CE_BP6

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
