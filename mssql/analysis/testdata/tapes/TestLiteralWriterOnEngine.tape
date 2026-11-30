-- pin: default mcr.microsoft.com/mssql/server:2022-CU27-GDR1-ubuntu-22.04 sha256:cf8f0ab2ebe61feec2eed2629061a07d247f791c2a8ddda74a4ac9f06a291718 16.0.4305.5

== TestLiteralWriterOnEngine default#1
> query
| SELECT N'it''s "q"' AS "a""b]c'"
< result
< column "a\"b]c'" "NVARCHAR"
< row
: string
| it's "q"
> query
| SELECT N'back\slash \n \0 \x41 \Z' AS "a""b]c'"
< result
< column "a\"b]c'" "NVARCHAR"
< row
: string
| back\slash \n \0 \x41 \Z
> query
|q "SELECT N'line\nbreak\r\nend\r' AS \"a\"\"b]c'\""
< result
< column "a\"b]c'" "NVARCHAR"
< row
: string
|q "line\nbreak\r\nend\r"
> query
| SELECT N'a\\
|
| b' AS "a""b]c'"
< result
< column "a\"b]c'" "NVARCHAR"
< row
: string
| a\
| b
> query
|q "SELECT N'a\\\\\r\n\r\nb' AS \"a\"\"b]c'\""
< result
< column "a\"b]c'" "NVARCHAR"
< row
: string
|q "a\\\r\nb"
> query
| SELECT N'trailing\' AS "a""b]c'"
< result
< column "a\"b]c'" "NVARCHAR"
< row
: string
| trailing\
> query
| SELECT N'é😀​' AS "a""b]c'"
< result
< column "a\"b]c'" "NVARCHAR"
< row
: string
| é😀​
> query
|q "SELECT N'a\x00b' AS \"a\"\"b]c'\""
< result
< column "a\"b]c'" "NVARCHAR"
< row
: string
|q "a\x00b"
> query
| SELECT 0x00275cff0a AS "a""b]c'"
< result
< column "a\"b]c'" "VARBINARY"
< row
: bytes
|q "\x00'\\\xff\n"
> query
| SELECT 0x AS "a""b]c'"
< result
< column "a\"b]c'" "VARBINARY"
< row
: bytes
|
