-- pin: clickhouse21 yandex/clickhouse-server:21.3.2.5 sha256:2be193e482cccbff87c225e97ddbfa191b2b500bc7f72157a0ae3d85161ce9df 21.3.2.5

== TestClickHouse21Literals clickhouse21#1
> query
| SELECT 'it\'s "q"' AS `a\`b\\c'"`
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
| it's "q"
> query
| SELECT 'back\\slash \\n \\0 \\x41 \\Z' AS `a\`b\\c'"`
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
| back\slash \n \0 \x41 \Z
> query
|q "SELECT 'line\nbreak\r\nend\r' AS `a\\`b\\\\c'\"`"
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
|q "line\nbreak\r\nend\r"
> query
| SELECT 'a\\
| b' AS `a\`b\\c'"`
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
| a\
| b
> query
|q "SELECT 'a\\\\\r\nb' AS `a\\`b\\\\c'\"`"
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
|q "a\\\r\nb"
> query
| SELECT 'trailing\\' AS `a\`b\\c'"`
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
| trailing\
> query
| SELECT 'é😀​' AS `a\`b\\c'"`
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
| é😀​
> query
| SELECT 'a\0b' AS `a\`b\\c'"`
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
|q "a\x00b"
> query
| SELECT '\xff\xfe\'' AS `a\`b\\c'"`
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
|q "\xff\xfe'"
> query
| SELECT '\x00\x27\x5c\xff\x0a' AS `a\`b\\c'"`
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
|q "\x00'\\\xff\n"
> query
| SELECT '' AS `a\`b\\c'"`
< result
< column "a`b\\c'\"" "String" "string"
< row
: string
|
