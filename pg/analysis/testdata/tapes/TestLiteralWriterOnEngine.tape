-- pin: default postgres:17.12-alpine sha256:34261f594522cf41dfcb76aefd42b9d201098b0e6b23c9c68733f169e4218b6f REL_17_12

== TestLiteralWriterOnEngine default#1
> query
| SELECT 'it''s "q"' AS "a""b'c\"
< result
< column "a\"b'c\\" "TEXT"
< row
: string
| it's "q"
> query
| SELECT E'back\\slash \\n \\0 \\x41 \\Z' AS "a""b'c\"
< result
< column "a\"b'c\\" "TEXT"
< row
: string
| back\slash \n \0 \x41 \Z
> query
|q "SELECT 'line\nbreak\r\nend\r' AS \"a\"\"b'c\\\""
< result
< column "a\"b'c\\" "TEXT"
< row
: string
|q "line\nbreak\r\nend\r"
> query
| SELECT E'a\\
| b' AS "a""b'c\"
< result
< column "a\"b'c\\" "TEXT"
< row
: string
| a\
| b
> query
|q "SELECT E'a\\\\\r\nb' AS \"a\"\"b'c\\\""
< result
< column "a\"b'c\\" "TEXT"
< row
: string
|q "a\\\r\nb"
> query
| SELECT E'trailing\\' AS "a""b'c\"
< result
< column "a\"b'c\\" "TEXT"
< row
: string
| trailing\
> query
| SELECT 'é😀​' AS "a""b'c\"
< result
< column "a\"b'c\\" "TEXT"
< row
: string
| é😀​
> query
| SELECT decode('00275cff0a', 'hex') AS "a""b'c\"
< result
< column "a\"b'c\\" "BYTEA"
< row
: bytes
|q "\x00'\\\xff\n"
> query
| SELECT decode('', 'hex') AS "a""b'c\"
< result
< column "a\"b'c\\" "BYTEA"
< row
: bytes
|
